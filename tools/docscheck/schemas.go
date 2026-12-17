package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	turn1MaxFindings = 15
	laterMaxFindings = 8
)

var (
	validOutcomes = []string{
		"reached the goal on paper",
		"stopped",
		"gave up",
	}
	validProblems = []string{
		"missing",
		"unclear",
		"wrong",
		"contradicts",
		"blocks my situation",
	}
	validSeverities = []string{
		"blocker",
		"risky guess",
		"friction",
		"polish",
	}
	validTruths = []string{
		"true",
		"false",
		"unverifiable",
	}
	validNotUsefulReasons = []string{
		"none",
		"generic advice",
		"out of scope",
		"limit already stated",
		"style only",
		"setup artifact",
		"false",
		"unverifiable",
	}
)

// FileLine identifies a 1-based line within a repository file.
type FileLine struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

// WalkthroughStep records one step of the reviewer's paper walkthrough.
type WalkthroughStep struct {
	Step   int    `json:"step"`
	Action string `json:"action"`
	Where  string `json:"where"`
}

// Finding represents a single documentation issue raised by the reviewer.
type Finding struct {
	File     string     `json:"file"`
	Line     int        `json:"line"`
	Quote    string     `json:"quote"`
	Problem  string     `json:"problem"`
	Claim    string     `json:"claim"`
	Evidence []FileLine `json:"evidence"`
	Severity string     `json:"severity"`
	Ask      string     `json:"ask"`
}

// ReviewerReply holds the validated structured output of one reviewer turn.
type ReviewerReply struct {
	Walkthrough      []WalkthroughStep `json:"walkthrough"`
	Outcome          string            `json:"outcome"`
	StoppedAt        string            `json:"stopped_at"`
	Findings         []Finding         `json:"findings"`
	AlsoRaises       []string          `json:"also_raises"`
	NoFindingsReason string            `json:"no_findings_reason"`
}

// Verdict holds the validated verifier judgement for one finding.
type Verdict struct {
	ID              string     `json:"id"`
	Truth           string     `json:"truth"`
	TruthEvidence   []FileLine `json:"truth_evidence"`
	Useful          bool       `json:"useful"`
	NotUsefulReason string     `json:"not_useful_reason"`
	SameAs          *string    `json:"same_as"`
}

// VerifierReply holds the validated structured output of one verifier batch.
type VerifierReply struct {
	Verdicts []Verdict `json:"verdicts"`
}

// PriorFindingSummary summarises an earlier quote-passing finding for later reviewer turns.
type PriorFindingSummary struct {
	ID    string `json:"id"`
	File  string `json:"file"`
	Line  int    `json:"line"`
	Claim string `json:"claim"`
}

// VerifierInputItem carries one blinded finding and its surrounding excerpt to the verifier.
type VerifierInputItem struct {
	ID       string     `json:"id"`
	File     string     `json:"file"`
	Line     int        `json:"line"`
	Quote    string     `json:"quote"`
	Problem  string     `json:"problem"`
	Claim    string     `json:"claim"`
	Evidence []FileLine `json:"evidence"`
	Excerpt  string     `json:"excerpt"`
}

type jsonSchemaNode struct {
	Type                 any                       `json:"type,omitempty"`
	AdditionalProperties *bool                     `json:"additionalProperties,omitempty"`
	Required             []string                  `json:"required,omitempty"`
	Properties           map[string]jsonSchemaNode `json:"properties,omitempty"`
	Items                *jsonSchemaNode           `json:"items,omitempty"`
	Enum                 []string                  `json:"enum,omitempty"`
	Minimum              *int                      `json:"minimum,omitempty"`
	MaxItems             *int                      `json:"maxItems,omitempty"`
}

// ReviewerJSONSchema returns the strict JSON Schema string for a reviewer turn with at most maxFindings findings.
func ReviewerJSONSchema(maxFindings int) string {
	maxItems := max(0, maxFindings)
	noExtra := false
	minLine := 1

	fileLineSchema := fileLineJSONSchema(&noExtra, &minLine)
	walkthroughItem := jsonSchemaNode{
		Type:                 "object",
		AdditionalProperties: &noExtra,
		Required:             []string{"step", "action", "where"},
		Properties: map[string]jsonSchemaNode{
			"step":   {Type: "integer"},
			"action": {Type: "string"},
			"where":  {Type: "string"},
		},
	}
	findingItem := jsonSchemaNode{
		Type:                 "object",
		AdditionalProperties: &noExtra,
		Required:             []string{"file", "line", "quote", "problem", "claim", "evidence", "severity", "ask"},
		Properties: map[string]jsonSchemaNode{
			"file":     {Type: "string"},
			"line":     {Type: "integer", Minimum: &minLine},
			"quote":    {Type: "string"},
			"problem":  {Type: "string", Enum: validProblems},
			"claim":    {Type: "string"},
			"evidence": {Type: "array", Items: &fileLineSchema},
			"severity": {Type: "string", Enum: validSeverities},
			"ask":      {Type: "string"},
		},
	}
	root := jsonSchemaNode{
		Type:                 "object",
		AdditionalProperties: &noExtra,
		Required:             []string{"walkthrough", "outcome", "stopped_at", "findings", "also_raises", "no_findings_reason"},
		Properties: map[string]jsonSchemaNode{
			"walkthrough":        {Type: "array", Items: &walkthroughItem},
			"outcome":            {Type: "string", Enum: validOutcomes},
			"stopped_at":         {Type: "string"},
			"findings":           {Type: "array", MaxItems: &maxItems, Items: &findingItem},
			"also_raises":        {Type: "array", Items: &jsonSchemaNode{Type: "string"}},
			"no_findings_reason": {Type: "string"},
		},
	}
	return marshalSchemaNode(root)
}

// VerifierJSONSchema returns the strict JSON Schema string for a verifier batch reply.
func VerifierJSONSchema() string {
	noExtra := false
	minLine := 1

	fileLineSchema := fileLineJSONSchema(&noExtra, &minLine)
	verdictItem := jsonSchemaNode{
		Type:                 "object",
		AdditionalProperties: &noExtra,
		Required:             []string{"id", "truth", "truth_evidence", "useful", "not_useful_reason", "same_as"},
		Properties: map[string]jsonSchemaNode{
			"id":                {Type: "string"},
			"truth":             {Type: "string", Enum: validTruths},
			"truth_evidence":    {Type: "array", Items: &fileLineSchema},
			"useful":            {Type: "boolean"},
			"not_useful_reason": {Type: "string", Enum: validNotUsefulReasons},
			"same_as":           {Type: []string{"string", "null"}},
		},
	}
	root := jsonSchemaNode{
		Type:                 "object",
		AdditionalProperties: &noExtra,
		Required:             []string{"verdicts"},
		Properties: map[string]jsonSchemaNode{
			"verdicts": {Type: "array", Items: &verdictItem},
		},
	}
	return marshalSchemaNode(root)
}

func fileLineJSONSchema(noExtra *bool, minLine *int) jsonSchemaNode {
	return jsonSchemaNode{
		Type:                 "object",
		AdditionalProperties: noExtra,
		Required:             []string{"file", "line"},
		Properties: map[string]jsonSchemaNode{
			"file": {Type: "string"},
			"line": {Type: "integer", Minimum: minLine},
		},
	}
}

func marshalSchemaNode(node jsonSchemaNode) string {
	data, err := json.Marshal(node, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		panic(fmt.Sprintf("marshal json schema: %v", err))
	}
	return string(data)
}

type rawFileLine struct {
	File *string `json:"file"`
	Line *int    `json:"line"`
}

type rawWalkthroughStep struct {
	Step   *int    `json:"step"`
	Action *string `json:"action"`
	Where  *string `json:"where"`
}

type rawFinding struct {
	File     *string        `json:"file"`
	Line     *int           `json:"line"`
	Quote    *string        `json:"quote"`
	Problem  *string        `json:"problem"`
	Claim    *string        `json:"claim"`
	Evidence []*rawFileLine `json:"evidence"`
	Severity *string        `json:"severity"`
	Ask      *string        `json:"ask"`
}

type rawReviewerReply struct {
	Walkthrough      []*rawWalkthroughStep `json:"walkthrough"`
	Outcome          *string               `json:"outcome"`
	StoppedAt        *string               `json:"stopped_at"`
	Findings         []*rawFinding         `json:"findings"`
	AlsoRaises       []*string             `json:"also_raises"`
	NoFindingsReason *string               `json:"no_findings_reason"`
}

type nullableString struct {
	present bool
	value   *string
}

func (n *nullableString) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	switch dec.PeekKind() {
	case 'n':
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		n.present = true
		n.value = nil
		return nil
	case '"':
		var s string
		if err := json.UnmarshalDecode(dec, &s); err != nil {
			return err
		}
		n.present = true
		n.value = &s
		return nil
	default:
		tok, err := dec.ReadToken()
		if err != nil {
			return err
		}
		return fmt.Errorf("expected string or null, got %v", tok.Kind())
	}
}

type rawVerdict struct {
	ID              *string        `json:"id"`
	Truth           *string        `json:"truth"`
	TruthEvidence   []*rawFileLine `json:"truth_evidence"`
	Useful          *bool          `json:"useful"`
	NotUsefulReason *string        `json:"not_useful_reason"`
	SameAs          nullableString `json:"same_as"`
}

type rawVerifierReply struct {
	Verdicts []*rawVerdict `json:"verdicts"`
}

// DecodeReviewerReply strictly decodes and validates a reviewer turn's structured JSON output.
func DecodeReviewerReply(raw []byte, turn int, allowedAlsoRaises map[string]struct{}) (ReviewerReply, error) {
	if turn < 1 {
		return ReviewerReply{}, fmt.Errorf("reviewer turn must be >= 1, got %d", turn)
	}
	var dto *rawReviewerReply
	if err := json.Unmarshal(raw, &dto, json.RejectUnknownMembers(true)); err != nil {
		return ReviewerReply{}, fmt.Errorf("decode reviewer reply: %w", err)
	}
	if err := validateReviewerPresence(dto); err != nil {
		return ReviewerReply{}, err
	}
	walkthrough, err := validateWalkthrough(dto.Walkthrough)
	if err != nil {
		return ReviewerReply{}, err
	}
	findings, err := validateFindings(dto.Findings)
	if err != nil {
		return ReviewerReply{}, err
	}
	alsoRaises, err := validateReviewerTurnRules(turn, walkthrough, findings, dto.AlsoRaises, allowedAlsoRaises)
	if err != nil {
		return ReviewerReply{}, err
	}
	if err := validateReviewerOutcomeAndReasons(*dto.Outcome, *dto.StoppedAt, len(findings), *dto.NoFindingsReason); err != nil {
		return ReviewerReply{}, err
	}
	return ReviewerReply{
		Walkthrough:      walkthrough,
		Outcome:          *dto.Outcome,
		StoppedAt:        *dto.StoppedAt,
		Findings:         findings,
		AlsoRaises:       alsoRaises,
		NoFindingsReason: *dto.NoFindingsReason,
	}, nil
}

func validateReviewerPresence(dto *rawReviewerReply) error {
	if dto == nil {
		return errors.New("reviewer reply must be a JSON object")
	}
	if dto.Walkthrough == nil || dto.Outcome == nil || dto.StoppedAt == nil ||
		dto.Findings == nil || dto.AlsoRaises == nil || dto.NoFindingsReason == nil {
		return errors.New("reviewer reply missing required non-null top-level field")
	}
	return nil
}

func validateWalkthrough(rawSteps []*rawWalkthroughStep) ([]WalkthroughStep, error) {
	steps := make([]WalkthroughStep, 0, len(rawSteps))
	for i, s := range rawSteps {
		if s == nil || s.Step == nil || s.Action == nil || s.Where == nil {
			return nil, fmt.Errorf("walkthrough[%d] missing required field", i)
		}
		if strings.TrimSpace(*s.Action) == "" {
			return nil, fmt.Errorf("walkthrough[%d].action must not be blank", i)
		}
		if strings.TrimSpace(*s.Where) == "" {
			return nil, fmt.Errorf("walkthrough[%d].where must not be blank", i)
		}
		steps = append(steps, WalkthroughStep{
			Step:   *s.Step,
			Action: *s.Action,
			Where:  *s.Where,
		})
	}
	return steps, nil
}

func validateFindings(rawFindings []*rawFinding) ([]Finding, error) {
	findings := make([]Finding, 0, len(rawFindings))
	for i, rf := range rawFindings {
		f, err := validateFinding(i, rf)
		if err != nil {
			return nil, err
		}
		findings = append(findings, f)
	}
	return findings, nil
}

func validateFinding(idx int, rf *rawFinding) (Finding, error) {
	if err := validateFindingScalars(idx, rf); err != nil {
		return Finding{}, err
	}
	if !slices.Contains(validProblems, *rf.Problem) {
		return Finding{}, fmt.Errorf("findings[%d].problem %q is invalid", idx, *rf.Problem)
	}
	if !slices.Contains(validSeverities, *rf.Severity) {
		return Finding{}, fmt.Errorf("findings[%d].severity %q is invalid", idx, *rf.Severity)
	}
	evidence, err := validateFindingEvidence(idx, rf.Evidence)
	if err != nil {
		return Finding{}, err
	}
	return Finding{
		File:     *rf.File,
		Line:     *rf.Line,
		Quote:    *rf.Quote,
		Problem:  *rf.Problem,
		Claim:    *rf.Claim,
		Evidence: evidence,
		Severity: *rf.Severity,
		Ask:      *rf.Ask,
	}, nil
}

func validateFindingScalars(idx int, rf *rawFinding) error {
	if rf == nil || rf.File == nil || rf.Line == nil || rf.Quote == nil ||
		rf.Problem == nil || rf.Claim == nil || rf.Evidence == nil || rf.Severity == nil || rf.Ask == nil {
		return fmt.Errorf("findings[%d] missing required field", idx)
	}
	if strings.TrimSpace(*rf.File) == "" || strings.TrimSpace(*rf.Claim) == "" || strings.TrimSpace(*rf.Ask) == "" {
		return fmt.Errorf("findings[%d] file, claim, and ask must not be blank", idx)
	}
	if *rf.Line < 1 {
		return fmt.Errorf("findings[%d].line must be >= 1, got %d", idx, *rf.Line)
	}
	return nil
}

func validateFindingEvidence(findingIdx int, rawEvidence []*rawFileLine) ([]FileLine, error) {
	out := make([]FileLine, 0, len(rawEvidence))
	for i, ev := range rawEvidence {
		if ev == nil || ev.File == nil || ev.Line == nil {
			return nil, fmt.Errorf("findings[%d].evidence[%d] missing required field", findingIdx, i)
		}
		if strings.TrimSpace(*ev.File) == "" {
			return nil, fmt.Errorf("findings[%d].evidence[%d].file must not be blank", findingIdx, i)
		}
		if *ev.Line < 1 {
			return nil, fmt.Errorf("findings[%d].evidence[%d].line must be >= 1, got %d", findingIdx, i, *ev.Line)
		}
		out = append(out, FileLine{File: *ev.File, Line: *ev.Line})
	}
	return out, nil
}

func validateReviewerTurnRules(
	turn int,
	walkthrough []WalkthroughStep,
	findings []Finding,
	rawAlsoRaises []*string,
	allowed map[string]struct{},
) ([]string, error) {
	if turn == 1 {
		if len(walkthrough) == 0 {
			return nil, errors.New("turn 1 requires non-empty walkthrough")
		}
		if len(findings) > turn1MaxFindings {
			return nil, fmt.Errorf("turn 1 allows at most %d findings, got %d", turn1MaxFindings, len(findings))
		}
		if len(rawAlsoRaises) > 0 {
			return nil, errors.New("turn 1 must have empty also_raises")
		}
		return []string{}, nil
	}
	if len(findings) > laterMaxFindings {
		return nil, fmt.Errorf("turn %d allows at most %d findings, got %d", turn, laterMaxFindings, len(findings))
	}
	return validateAlsoRaises(rawAlsoRaises, allowed)
}

func validateAlsoRaises(rawIDs []*string, allowed map[string]struct{}) ([]string, error) {
	out := make([]string, 0, len(rawIDs))
	seen := make(map[string]struct{}, len(rawIDs))
	for i, rawID := range rawIDs {
		if rawID == nil {
			return nil, fmt.Errorf("also_raises[%d] must not be null", i)
		}
		id := *rawID
		if _, ok := allowed[id]; !ok {
			return nil, fmt.Errorf("also_raises[%d] %q is not an allowed earlier finding ID", i, id)
		}
		if _, dup := seen[id]; dup {
			return nil, fmt.Errorf("also_raises contains duplicate ID %q", id)
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

func validateReviewerOutcomeAndReasons(outcome, stoppedAt string, nFindings int, noFindingsReason string) error {
	if !slices.Contains(validOutcomes, outcome) {
		return fmt.Errorf("invalid outcome %q", outcome)
	}
	if outcome == "reached the goal on paper" {
		if stoppedAt != "" {
			return errors.New("stopped_at must be empty when outcome is reached the goal on paper")
		}
	} else if strings.TrimSpace(stoppedAt) == "" {
		return fmt.Errorf("stopped_at must be non-empty when outcome is %q", outcome)
	}
	if nFindings == 0 {
		if strings.TrimSpace(noFindingsReason) == "" {
			return errors.New("no_findings_reason must be non-empty when findings is empty")
		}
	} else if noFindingsReason != "" {
		return errors.New("no_findings_reason must be empty when findings is non-empty")
	}
	return nil
}

// DecodeVerifierReply strictly decodes and validates one verifier batch reply in two passes.
func DecodeVerifierReply(
	raw []byte,
	batchOrder []string,
	priorVerdicts map[string]Verdict,
	files *SnapshotFiles,
) (VerifierReply, error) {
	if files == nil {
		return VerifierReply{}, errors.New("snapshot files must not be nil")
	}
	batchPos, err := buildBatchPositions(batchOrder)
	if err != nil {
		return VerifierReply{}, err
	}
	var dto *rawVerifierReply
	if err := json.Unmarshal(raw, &dto, json.RejectUnknownMembers(true)); err != nil {
		return VerifierReply{}, fmt.Errorf("decode verifier reply: %w", err)
	}
	if dto == nil || dto.Verdicts == nil {
		return VerifierReply{}, errors.New("verifier reply must be an object with non-null verdicts array")
	}
	if len(dto.Verdicts) != len(batchOrder) {
		return VerifierReply{}, fmt.Errorf("verifier returned %d verdicts, expected %d", len(dto.Verdicts), len(batchOrder))
	}

	verdicts, byID, err := validateVerifierPass1(dto.Verdicts, batchPos, files)
	if err != nil {
		return VerifierReply{}, err
	}
	if err := validateVerifierPass2(verdicts, batchPos, byID, priorVerdicts); err != nil {
		return VerifierReply{}, err
	}
	return VerifierReply{Verdicts: verdicts}, nil
}

func buildBatchPositions(batchOrder []string) (map[string]int, error) {
	if len(batchOrder) == 0 {
		return nil, errors.New("batch order must not be empty")
	}
	pos := make(map[string]int, len(batchOrder))
	for i, id := range batchOrder {
		if id == "" {
			return nil, fmt.Errorf("batchOrder[%d] must not be empty", i)
		}
		if _, dup := pos[id]; dup {
			return nil, fmt.Errorf("batchOrder contains duplicate ID %q", id)
		}
		pos[id] = i
	}
	return pos, nil
}

func validateVerifierPass1(
	rawVerdicts []*rawVerdict,
	batchPos map[string]int,
	files *SnapshotFiles,
) ([]Verdict, map[string]Verdict, error) {
	verdicts := make([]Verdict, 0, len(rawVerdicts))
	byID := make(map[string]Verdict, len(rawVerdicts))
	for i, rv := range rawVerdicts {
		v, err := validateVerdict(i, rv, batchPos, byID, files)
		if err != nil {
			return nil, nil, err
		}
		verdicts = append(verdicts, v)
		byID[v.ID] = v
	}
	return verdicts, byID, nil
}

func validateVerdict(
	idx int,
	rv *rawVerdict,
	batchPos map[string]int,
	seen map[string]Verdict,
	files *SnapshotFiles,
) (Verdict, error) {
	if err := validateVerdictPresence(idx, rv); err != nil {
		return Verdict{}, err
	}
	id := *rv.ID
	if _, inBatch := batchPos[id]; !inBatch {
		return Verdict{}, fmt.Errorf("verdict[%d] has unexpected ID %q", idx, id)
	}
	if _, dup := seen[id]; dup {
		return Verdict{}, fmt.Errorf("duplicate verdict for ID %q", id)
	}
	if err := validateVerdictMatrix(id, *rv.Truth, *rv.Useful, *rv.NotUsefulReason); err != nil {
		return Verdict{}, err
	}
	ev, err := validateTruthEvidence(id, *rv.Truth, rv.TruthEvidence, files)
	if err != nil {
		return Verdict{}, err
	}
	return Verdict{
		ID:              id,
		Truth:           *rv.Truth,
		TruthEvidence:   ev,
		Useful:          *rv.Useful,
		NotUsefulReason: *rv.NotUsefulReason,
		SameAs:          rv.SameAs.value,
	}, nil
}

func validateVerdictPresence(idx int, rv *rawVerdict) error {
	if rv == nil || rv.ID == nil || rv.Truth == nil || rv.TruthEvidence == nil ||
		rv.Useful == nil || rv.NotUsefulReason == nil || !rv.SameAs.present {
		return fmt.Errorf("verdict[%d] missing required field", idx)
	}
	return nil
}

func validateVerdictMatrix(id, truth string, useful bool, reason string) error {
	if !slices.Contains(validTruths, truth) {
		return fmt.Errorf("verdict %q has invalid truth %q", id, truth)
	}
	if !slices.Contains(validNotUsefulReasons, reason) {
		return fmt.Errorf("verdict %q has invalid not_useful_reason %q", id, reason)
	}
	if useful != (reason == "none") {
		return fmt.Errorf("verdict %q violates useful=%t <-> not_useful_reason=%q", id, useful, reason)
	}
	if (truth == "false") != (reason == "false") {
		return fmt.Errorf("verdict %q violates truth=%q <-> not_useful_reason=%q", id, truth, reason)
	}
	unverifReason := reason == "unverifiable" || reason == "setup artifact"
	if (truth == "unverifiable") != unverifReason {
		return fmt.Errorf("verdict %q violates truth=%q <-> not_useful_reason=%q", id, truth, reason)
	}
	return nil
}

func validateTruthEvidence(id, truth string, rawEv []*rawFileLine, files *SnapshotFiles) ([]FileLine, error) {
	if (truth == "true" || truth == "false") && len(rawEv) == 0 {
		return nil, fmt.Errorf("verdict %q with truth=%q requires non-empty truth_evidence", id, truth)
	}
	out := make([]FileLine, 0, len(rawEv))
	for i, ev := range rawEv {
		if ev == nil || ev.File == nil || ev.Line == nil {
			return nil, fmt.Errorf("verdict %q truth_evidence[%d] missing required field", id, i)
		}
		normFile, err := files.ValidateEvidencePath(*ev.File, *ev.Line)
		if err != nil {
			return nil, fmt.Errorf("verdict %q truth_evidence[%d]: %w", id, i, err)
		}
		out = append(out, FileLine{File: normFile, Line: *ev.Line})
	}
	return out, nil
}

func validateVerifierPass2(
	verdicts []Verdict,
	batchPos map[string]int,
	byID map[string]Verdict,
	priorVerdicts map[string]Verdict,
) error {
	for _, v := range verdicts {
		if err := validateSameAs(v, batchPos, byID, priorVerdicts); err != nil {
			return err
		}
	}
	return nil
}

func validateSameAs(
	v Verdict,
	batchPos map[string]int,
	byID map[string]Verdict,
	priorVerdicts map[string]Verdict,
) error {
	if v.SameAs == nil {
		return nil
	}
	target := *v.SameAs
	if target == "" {
		return fmt.Errorf("verdict %q has empty same_as target", v.ID)
	}
	if target == v.ID {
		return fmt.Errorf("verdict %q same_as cannot reference itself", v.ID)
	}
	targetTruth, err := resolveSameAsTargetTruth(v.ID, target, batchPos, byID, priorVerdicts)
	if err != nil {
		return err
	}
	if targetTruth != v.Truth {
		return fmt.Errorf("verdict %q (truth=%q) same_as %q (truth=%q) must share truth", v.ID, v.Truth, target, targetTruth)
	}
	return nil
}

func resolveSameAsTargetTruth(
	selfID, target string,
	batchPos map[string]int,
	byID map[string]Verdict,
	priorVerdicts map[string]Verdict,
) (string, error) {
	if targetPos, inBatch := batchPos[target]; inBatch {
		if targetPos >= batchPos[selfID] {
			return "", fmt.Errorf("verdict %q same_as %q is not earlier in batch order", selfID, target)
		}
		return byID[target].Truth, nil
	}
	if prior, inPrior := priorVerdicts[target]; inPrior {
		return prior.Truth, nil
	}
	return "", fmt.Errorf("verdict %q same_as references unknown finding %q", selfID, target)
}
