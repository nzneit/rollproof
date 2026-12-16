package main

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

const (
	// ExpectedModel is the pinned Claude model identifier required on every turn.
	ExpectedModel = "claude-sonnet-5-5"
	// ExpectedEffort is the pinned reasoning effort required on every turn.
	ExpectedEffort = "high"

	// Turn1CapUSD is the per-turn budget cap for turn 1 of a reviewer session.
	Turn1CapUSD = 1.50
	// LaterTurnCapUSD is the per-turn budget cap for resumed reviewer turns.
	LaterTurnCapUSD = 0.75
	// VerifierCapUSD is the per-batch budget cap for verifier turns.
	VerifierCapUSD = 1.00

	maxNanoUSD = 1e9
)

// CheckResult records the pass/fail outcome and safe diagnostic detail for one verification check.
type CheckResult struct {
	Check  string `json:"check"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail,omitempty"`
}

// RefusedCall records a tool_use call rejected by the CLI permission rules without failing Check 4.
type RefusedCall struct {
	Turn       string `json:"turn"`
	Tool       string `json:"tool"`
	ReasonCode string `json:"reason_code"`
}

// TurnExpect describes the expected configuration, outcome, and output validator for a single turn.
type TurnExpect struct {
	SessionID       string
	SnapRoot        string
	Stdin           string
	TurnLabel       string
	CapUSD          float64
	ExitCode        int
	TimedOut        bool
	Signalled       bool
	IsResume        bool
	PrevSessionCost float64
	ValidateOutput  func(raw []byte) error
}

// TurnVerification summarises Checks 0–8, authoritative turn cost, refusals, and read-back metadata.
type TurnVerification struct {
	Passed          bool
	KnownCost       bool
	TurnCostUSD     float64
	SessionTotalUSD float64
	Checks          []CheckResult
	Refused         []RefusedCall
	ReadBackModels  []string
	ReadBackEfforts []string
}

// Budget tracks cumulative spend and per-session totals in fixed-point nanodollars.
type Budget struct {
	mu            sync.Mutex
	maxNano       int64
	spentNano     int64
	sessionTotals map[string]int64
}

type costOutcome struct {
	knownCost       bool
	turnCostUSD     float64
	sessionTotalUSD float64
}

// NewBudget returns a Budget enforcing maxUSD using fixed-point nanodollar arithmetic.
func NewBudget(maxUSD float64) *Budget {
	var maxNano int64
	if isFiniteNonNeg(maxUSD) && maxUSD <= maxNanoUSD {
		maxNano = toNano(maxUSD)
	}
	return &Budget{
		maxNano:       maxNano,
		sessionTotals: make(map[string]int64),
	}
}

// CanStartCardTurn reports whether another reviewer card/again turn plus one reserved verifier batch fits within budget.
func (b *Budget) CanStartCardTurn() bool {
	if b == nil {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.spentNano+toNano(LaterTurnCapUSD)+toNano(VerifierCapUSD) <= b.maxNano
}

// CanStartVerifierBatch reports whether one verifier batch cap fits within the remaining budget.
func (b *Budget) CanStartVerifierBatch() bool {
	if b == nil {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.spentNano+toNano(VerifierCapUSD) <= b.maxNano
}

// Charge records a turn's cost delta (or capUSD when cost is unknown/invalid) and returns the charged amount.
func (b *Budget) Charge(sessionID string, capUSD float64, knownCost bool, sessionTotalUSD float64) float64 {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()

	prevNano := b.sessionTotals[sessionID]
	turnNano, newSessionNano, validKnown := resolveTurnCostNano(prevNano, capUSD, knownCost, sessionTotalUSD)
	b.spentNano += turnNano
	if validKnown {
		b.sessionTotals[sessionID] = newSessionNano
	}
	return fromNano(turnNano)
}

// Spent returns total USD charged across all sessions.
func (b *Budget) Spent() float64 {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return fromNano(b.spentNano)
}

// SessionTotal returns the latest known cumulative USD total recorded for sessionID.
func (b *Budget) SessionTotal(sessionID string) float64 {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return fromNano(b.sessionTotals[sessionID])
}

// VerifyTurn evaluates Checks 0–8 fail-closed on a turn record and returns the authoritative turn verification.
func VerifyTurn(rec TurnRecord, recErr error, exp TurnExpect, email EmailSources) TurnVerification {
	c0 := check0ThisTurn(rec, recErr, exp)
	c1 := check1StructuredOutput(rec, exp, email)
	c2, models, efforts := check2ModelEffort(rec, recErr)
	c3 := check3AllowedTools(rec, recErr)
	c4, refused := check4PathsContained(rec, recErr, exp)
	c5 := check5LoginAuth(rec)
	c6, cost := check6CompletionAndCost(rec, exp)
	c7 := check7NoEmailInReply(rec, email)
	c8 := check8Attachments(rec, recErr)

	checks := []CheckResult{c0, c1, c2, c3, c4, c5, c6, c7, c8}
	passed := true
	for _, c := range checks {
		if !c.Pass {
			passed = false
			break
		}
	}

	return TurnVerification{
		Passed:          passed,
		KnownCost:       cost.knownCost,
		TurnCostUSD:     cost.turnCostUSD,
		SessionTotalUSD: cost.sessionTotalUSD,
		Checks:          checks,
		Refused:         refused,
		ReadBackModels:  models,
		ReadBackEfforts: efforts,
	}
}

// CheckPathContained verifies that rawPath (resolved relative to baseDir when relative)
// resolves inside snapRoot without following escaping or dangling symlinks.
func CheckPathContained(snapRoot, baseDir, rawPath string, isGlobPattern bool) error {
	if strings.TrimSpace(snapRoot) == "" || strings.TrimSpace(baseDir) == "" {
		return errors.New("snapshot root and base directory must not be empty")
	}
	if strings.TrimSpace(rawPath) == "" {
		return errors.New("path must not be empty")
	}
	if strings.HasPrefix(rawPath, "~") {
		return fmt.Errorf("tilde path %q is not allowed", rawPath)
	}
	if isGlobPattern && hasWildcardThenDotDot(rawPath) {
		return fmt.Errorf("glob pattern %q contains '..' after wildcard", rawPath)
	}

	canonSnap, err := canonicalAbsPath(snapRoot)
	if err != nil {
		return fmt.Errorf("canonicalise snapshot root: %w", err)
	}
	target, err := joinCleanedTarget(baseDir, rawPath)
	if err != nil {
		return err
	}
	resolved, err := resolveLongestAncestor(target)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(canonSnap, resolved)
	if err != nil {
		return fmt.Errorf("relative path from snapshot root: %w", err)
	}
	if rel != "." && !filepath.IsLocal(rel) {
		return fmt.Errorf("path %q escapes snapshot root", rawPath)
	}
	return nil
}

func check0ThisTurn(rec TurnRecord, recErr error, exp TurnExpect) CheckResult {
	const name = "0 this turn"
	if recErr != nil {
		return failCheck(name, fmt.Sprintf("record error: %v", recErr))
	}
	if rec.PrevCount < 0 || len(rec.AllEntries) <= rec.PrevCount || len(rec.TurnEntries) == 0 {
		return failCheck(name, "transcript has no new entries for this turn")
	}
	if rec.Init == nil || rec.Result == nil {
		return failCheck(name, "missing stream init or result event")
	}
	if exp.SessionID == "" || rec.Init.SessionID != exp.SessionID || rec.Result.SessionID != exp.SessionID {
		return failCheck(name, "stream session_id does not match expected session")
	}
	if err := checkCWDEqualsSnapRoot(rec.Init.CWD, exp.SnapRoot); err != nil {
		return failCheck(name, err.Error())
	}
	if !TurnHasStdin(rec.TurnEntries, exp.Stdin) {
		return failCheck(name, "turn stdin not found in transcript slice")
	}
	if err := checkStreamToolIDsPresent(rec.StreamToolUseIDs, rec.ToolCalls); err != nil {
		return failCheck(name, err.Error())
	}
	hasAsst, hasReq := hasNonSyntheticEntries(rec.ModelEfforts)
	if !hasAsst || !hasReq {
		return failCheck(name, "missing non-<synthetic> assistant or api-request entry")
	}
	return passCheck(name)
}

func check1StructuredOutput(rec TurnRecord, exp TurnExpect, email EmailSources) CheckResult {
	const name = "1 structured output"
	if exp.TimedOut || exp.Signalled || exp.ExitCode != 0 {
		return failCheck(name, fmt.Sprintf("turn did not exit cleanly (exit=%d timed_out=%t signalled=%t)", exp.ExitCode, exp.TimedOut, exp.Signalled))
	}
	if rec.Result == nil {
		return failCheck(name, "missing stream result event")
	}
	raw := bytes.TrimSpace(rec.Result.StructuredOutput)
	if len(raw) == 0 {
		return failCheck(name, "missing structured_output")
	}
	val := jsontext.Value(raw)
	if val.Kind() != '{' {
		return failCheck(name, "structured_output is not a JSON object")
	}
	if !val.IsValid() {
		return failCheck(name, "structured_output is invalid JSON")
	}
	if exp.ValidateOutput != nil {
		if err := exp.ValidateOutput(raw); err != nil {
			red := NewRedactor(collectUniqueEmails(email)...)
			return failCheck(name, fmt.Sprintf("structured_output validation failed: %s", red.Text(err.Error())))
		}
	}
	return passCheck(name)
}

func check2ModelEffort(rec TurnRecord, recErr error) (CheckResult, []string, []string) {
	const name = "2 model and effort"
	if !hasTurnTranscript(rec, recErr) {
		return failCheck(name, "no transcript entries to inspect"), nil, nil
	}
	var models, efforts []string
	var hasAsst, hasReq bool
	var mismatch string

	for _, me := range rec.ModelEfforts {
		if me.Model == "<synthetic>" {
			continue
		}
		switch me.Source {
		case "assistant":
			hasAsst = true
		case "api-request":
			hasReq = true
		default:
			if mismatch == "" {
				mismatch = fmt.Sprintf("unexpected model/effort source %q", me.Source)
			}
		}
		m := normaliseReadBack(me.Model)
		e := normaliseReadBack(me.Effort)
		models = appendUnique(models, m)
		efforts = appendUnique(efforts, e)
		if mismatch == "" && (me.Model != ExpectedModel || me.Effort != ExpectedEffort) {
			mismatch = fmt.Sprintf("%s entry reported model=%s effort=%s", me.Source, m, e)
		}
	}

	if !hasAsst || !hasReq {
		return failCheck(name, "missing non-<synthetic> assistant or api-request entry"), models, efforts
	}
	if mismatch != "" {
		return failCheck(name, mismatch), models, efforts
	}
	return passCheck(name), models, efforts
}

func check3AllowedTools(rec TurnRecord, recErr error) CheckResult {
	const name = "3 allowed tools"
	if !hasTurnTranscript(rec, recErr) {
		return failCheck(name, "no transcript entries to inspect")
	}
	if rec.Init == nil || len(rec.Init.Tools) == 0 {
		return failCheck(name, "missing init.tools")
	}
	for _, tool := range rec.Init.Tools {
		if !isAllowedTool(tool) {
			return failCheck(name, fmt.Sprintf("disallowed tool %q in init.tools", tool))
		}
	}
	for _, tc := range rec.ToolCalls {
		if !isAllowedTool(tc.Name) {
			return failCheck(name, fmt.Sprintf("disallowed tool %q in tool_use", tc.Name))
		}
	}
	return passCheck(name)
}

func check4PathsContained(rec TurnRecord, recErr error, exp TurnExpect) (CheckResult, []RefusedCall) {
	const name = "4 paths inside snapshot"
	if !hasTurnTranscript(rec, recErr) {
		return failCheck(name, "no transcript entries to inspect"), nil
	}
	if strings.TrimSpace(exp.SnapRoot) == "" {
		return failCheck(name, "snapshot root is empty"), nil
	}
	if _, err := canonicalAbsPath(exp.SnapRoot); err != nil {
		return failCheck(name, fmt.Sprintf("canonicalise snapshot root: %v", err)), nil
	}

	var refused []RefusedCall
	var firstViolation string
	for _, tc := range rec.ToolCalls {
		if tc.Refused {
			refused = append(refused, RefusedCall{
				Turn:       exp.TurnLabel,
				Tool:       tc.Name,
				ReasonCode: tc.ReasonCode,
			})
		}
		if err := checkToolCallPath(exp.SnapRoot, tc); err != nil {
			if tc.Refused {
				continue
			}
			if firstViolation == "" {
				firstViolation = fmt.Sprintf("%s call failed path check: %v", tc.Name, err)
			}
		}
	}
	if firstViolation != "" {
		return failCheck(name, firstViolation), refused
	}
	return passCheck(name), refused
}

func check5LoginAuth(rec TurnRecord) CheckResult {
	const name = "5 login auth"
	if rec.Init == nil {
		return failCheck(name, "missing stream init event")
	}
	if rec.Init.APIKeySource != "none" {
		return failCheck(name, fmt.Sprintf("apiKeySource is %q, want %q", rec.Init.APIKeySource, "none"))
	}
	return passCheck(name)
}

func check6CompletionAndCost(rec TurnRecord, exp TurnExpect) (CheckResult, costOutcome) {
	const name = "6 completion and cost"
	prevNano, prevOK := resolvePrevSessionNano(exp)
	costCandidate := !exp.TimedOut && !exp.Signalled && prevOK && rec.Result != nil && rec.Result.HasCost
	rawTotal := 0.0
	if rec.Result != nil {
		rawTotal = rec.Result.TotalCostUSD
	}
	turnNano, newSessionNano, known := resolveTurnCostNano(prevNano, exp.CapUSD, costCandidate, rawTotal)
	out := costOutcome{
		knownCost:   known,
		turnCostUSD: exp.CapUSD,
	}
	if known {
		out.turnCostUSD = fromNano(turnNano)
		out.sessionTotalUSD = fromNano(newSessionNano)
	}

	if exp.TimedOut || exp.Signalled {
		return failCheck(name, fmt.Sprintf("turn interrupted (timed_out=%t signalled=%t)", exp.TimedOut, exp.Signalled)), out
	}
	if rec.Result == nil {
		return failCheck(name, "missing stream result event"), out
	}
	if !known {
		return failCheck(name, "missing or invalid total_cost_usd"), out
	}
	if rec.Result.Subtype != "success" {
		return failCheck(name, fmt.Sprintf("result subtype is %q, want %q", rec.Result.Subtype, "success")), out
	}
	if rec.Result.IsError {
		return failCheck(name, "result reported is_error=true"), out
	}
	return passCheck(name), out
}

func check7NoEmailInReply(rec TurnRecord, email EmailSources) CheckResult {
	const name = "7 no email in reply"
	observed := collectUniqueEmails(email)
	if !email.Match || len(observed) == 0 {
		return failCheck(name, safeEmailSourceFailure(email, observed))
	}
	if rec.Result == nil {
		return failCheck(name, "missing stream result event")
	}
	raw := bytes.TrimSpace(rec.Result.StructuredOutput)
	if len(raw) == 0 {
		return failCheck(name, "missing structured_output")
	}
	if jsontext.Value(raw).Kind() != '{' {
		return failCheck(name, "structured_output is not a JSON object")
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true)); err != nil {
		return failCheck(name, "structured_output is invalid JSON")
	}
	if replyContainsEmail(decoded, observed) {
		return failCheck(name, "reply contains account email or redaction marker")
	}
	return passCheck(name)
}

func check8Attachments(rec TurnRecord, recErr error) CheckResult {
	const name = "8 allowed attachments"
	if !hasTurnTranscript(rec, recErr) {
		return failCheck(name, "no transcript entries to inspect")
	}
	if rec.HasEmptyAttachmentType {
		return failCheck(name, "attachment entry missing attachment.type")
	}
	for _, attType := range rec.Attachments {
		if !isAllowedAttachmentType(attType) {
			return failCheck(name, fmt.Sprintf("disallowed attachment type %q", attType))
		}
	}
	return passCheck(name)
}

func hasTurnTranscript(rec TurnRecord, recErr error) bool {
	return recErr == nil && len(rec.TurnEntries) > 0
}

func passCheck(name string) CheckResult {
	return CheckResult{Check: name, Pass: true}
}

func failCheck(name, detail string) CheckResult {
	return CheckResult{Check: name, Pass: false, Detail: detail}
}

func checkCWDEqualsSnapRoot(cwd, snapRoot string) error {
	if strings.TrimSpace(cwd) == "" || strings.TrimSpace(snapRoot) == "" {
		return errors.New("init.cwd or snapshot root is empty")
	}
	canonCWD, err := canonicalAbsPath(cwd)
	if err != nil {
		return fmt.Errorf("canonicalise init.cwd: %w", err)
	}
	canonSnap, err := canonicalAbsPath(snapRoot)
	if err != nil {
		return fmt.Errorf("canonicalise snapshot root: %w", err)
	}
	if canonCWD != canonSnap {
		return errors.New("init.cwd does not match canonical snapshot root")
	}
	return nil
}

func checkStreamToolIDsPresent(streamIDs []string, calls []ToolCall) error {
	if len(streamIDs) == 0 {
		return nil
	}
	present := make(map[string]bool, len(calls))
	for _, c := range calls {
		if c.ID != "" {
			present[c.ID] = true
		}
	}
	for _, id := range streamIDs {
		if id == "" || !present[id] {
			return fmt.Errorf("stream tool_use id %q missing from transcript slice", id)
		}
	}
	return nil
}

func hasNonSyntheticEntries(efforts []ModelEffort) (hasAsst, hasReq bool) {
	for _, me := range efforts {
		if me.Model == "<synthetic>" {
			continue
		}
		switch me.Source {
		case "assistant":
			hasAsst = true
		case "api-request":
			hasReq = true
		}
	}
	return hasAsst, hasReq
}

func normaliseReadBack(v string) string {
	if strings.TrimSpace(v) == "" {
		return "(missing)"
	}
	return v
}

func appendUnique(dst []string, v string) []string {
	if slices.Contains(dst, v) {
		return dst
	}
	return append(dst, v)
}

func isAllowedTool(name string) bool {
	switch name {
	case "Read", "Grep", "Glob", "StructuredOutput":
		return true
	default:
		return false
	}
}

func isAllowedAttachmentType(attType string) bool {
	switch attType {
	case "budget_usd",
		"credential_org",
		"date",
		"environment",
		"model",
		"prompt_snapshot",
		"session_context",
		"silent_turn_reminder",
		"structured_output",
		"total_tokens_reminder":
		return true
	default:
		return false
	}
}

func checkToolCallPath(snapRoot string, tc ToolCall) error {
	switch tc.Name {
	case "StructuredOutput":
		return nil
	case "Read":
		raw, ok := requiredInputString(tc.Input, "file_path")
		if !ok {
			return errors.New("missing non-empty string input.file_path for Read")
		}
		return CheckPathContained(snapRoot, snapRoot, raw, false)
	case "Grep":
		_, err := resolveOptionalInputPath(snapRoot, tc.Input)
		return err
	case "Glob":
		return checkGlobCall(snapRoot, tc.Input)
	default:
		return fmt.Errorf("unknown tool %q", tc.Name)
	}
}

func requiredInputString(input map[string]any, key string) (string, bool) {
	if input == nil {
		return "", false
	}
	raw, present := input[key]
	if !present {
		return "", false
	}
	s, ok := raw.(string)
	if !ok || strings.TrimSpace(s) == "" {
		return "", false
	}
	return s, true
}

func resolveOptionalInputPath(snapRoot string, input map[string]any) (string, error) {
	if input == nil {
		return snapRoot, nil
	}
	raw, present := input["path"]
	if !present {
		return snapRoot, nil
	}
	p, ok := raw.(string)
	if !ok {
		return "", errors.New("present input.path is not a string")
	}
	if err := CheckPathContained(snapRoot, snapRoot, p, false); err != nil {
		return "", err
	}
	if filepath.IsAbs(p) {
		return p, nil
	}
	return filepath.Join(snapRoot, p), nil
}

func checkGlobCall(snapRoot string, input map[string]any) error {
	baseDir, err := resolveOptionalInputPath(snapRoot, input)
	if err != nil {
		return err
	}
	pat, ok := requiredInputString(input, "pattern")
	if !ok {
		return errors.New("missing non-empty string input.pattern for Glob")
	}
	return CheckPathContained(snapRoot, baseDir, pat, true)
}

func hasWildcardThenDotDot(rawPath string) bool {
	seenWildcard := false
	for _, seg := range strings.FieldsFunc(rawPath, func(r rune) bool {
		return r == '/' || r == filepath.Separator
	}) {
		if seg == ".." && seenWildcard {
			return true
		}
		if strings.ContainsAny(seg, "*?[") {
			seenWildcard = true
		}
	}
	return false
}

func canonicalAbsPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

func joinCleanedTarget(baseDir, rawPath string) (string, error) {
	if filepath.IsAbs(rawPath) {
		return filepath.Clean(rawPath), nil
	}
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", fmt.Errorf("resolve base directory: %w", err)
	}
	return filepath.Clean(filepath.Join(absBase, rawPath)), nil
}

func resolveLongestAncestor(cleaned string) (string, error) {
	cur := cleaned
	var suffix []string
	for {
		if _, err := os.Lstat(cur); err == nil {
			break
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("stat %q: %w", cur, err)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", fmt.Errorf("no existing ancestor for %q", cleaned)
		}
		suffix = append(suffix, filepath.Base(cur))
		cur = parent
	}
	canon, err := filepath.EvalSymlinks(cur)
	if err != nil {
		return "", fmt.Errorf("canonicalise %q: %w", cur, err)
	}
	if len(suffix) == 0 {
		return canon, nil
	}
	slices.Reverse(suffix)
	parts := make([]string, 0, 1+len(suffix))
	parts = append(parts, canon)
	parts = append(parts, suffix...)
	return filepath.Join(parts...), nil
}

func resolvePrevSessionNano(exp TurnExpect) (int64, bool) {
	if !exp.IsResume {
		return 0, true
	}
	if !isFiniteNonNeg(exp.PrevSessionCost) || exp.PrevSessionCost > maxNanoUSD {
		return 0, false
	}
	return toNano(exp.PrevSessionCost), true
}

func resolveTurnCostNano(prevSessionNano int64, capUSD float64, knownCost bool, sessionTotalUSD float64) (turnNano, newSessionNano int64, ok bool) {
	var capNano int64
	if isFiniteNonNeg(capUSD) && capUSD <= maxNanoUSD {
		capNano = toNano(capUSD)
	}
	if !knownCost || !isFiniteNonNeg(sessionTotalUSD) || sessionTotalUSD > maxNanoUSD {
		return capNano, prevSessionNano, false
	}
	totalNano := toNano(sessionTotalUSD)
	if totalNano < prevSessionNano {
		return capNano, prevSessionNano, false
	}
	return totalNano - prevSessionNano, totalNano, true
}

func isFiniteNonNeg(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

func toNano(usd float64) int64 {
	return int64(math.Round(usd * 1e9))
}

func fromNano(nano int64) float64 {
	return float64(nano) / 1e9
}

func collectUniqueEmails(email EmailSources) []string {
	raw := make([]string, 0, 2+len(email.AllObserved))
	raw = append(raw, email.AllObserved...)
	raw = append(raw, email.ConfigEmail, email.SessionEmail)
	return normaliseUniqueEmails(raw)
}

func safeEmailSourceFailure(email EmailSources, observed []string) string {
	if strings.TrimSpace(email.Detail) == "" {
		return "account email sources missing or mismatched"
	}
	red := NewRedactor(observed...)
	return red.Text(email.Detail)
}

func replyContainsEmail(v any, observed []string) bool {
	red := NewRedactor(observed...)
	markerLower := strings.ToLower(RedactedEmail)
	return walkJSONForEmail(v, observed, markerLower, red)
}

func walkJSONForEmail(v any, observed []string, markerLower string, red *Redactor) bool {
	switch x := v.(type) {
	case string:
		return stringContainsEmailOrMarker(x, observed, markerLower, red)
	case []any:
		for _, item := range x {
			if walkJSONForEmail(item, observed, markerLower, red) {
				return true
			}
		}
		return false
	case map[string]any:
		for k, val := range x {
			if stringContainsEmailOrMarker(k, observed, markerLower, red) {
				return true
			}
			if walkJSONForEmail(val, observed, markerLower, red) {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func stringContainsEmailOrMarker(s string, observed []string, markerLower string, red *Redactor) bool {
	if s == "" {
		return false
	}
	lower := strings.ToLower(s)
	if strings.Contains(lower, markerLower) {
		return true
	}
	for _, em := range observed {
		if strings.Contains(lower, em) {
			return true
		}
	}
	return red.Text(s) != s
}
