package main

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	fakeClaudeEnv         = "RPDC_FAKE_CLAUDE"
	fakeClaudeScenarioEnv = "RPDC_FAKE_CLAUDE_SCENARIO"
)

func TestMain(m *testing.M) {
	if os.Getenv(fakeClaudeEnv) == "1" {
		os.Exit(runFakeClaude(os.Args[1:]))
	}
	os.Exit(m.Run())
}

type fakeClaudeScenario struct {
	Version     string           `json:"version,omitempty"`
	VersionExit int              `json:"version_exit,omitempty"`
	VersionErr  string           `json:"version_err,omitempty"`
	HomeDir     string           `json:"home_dir,omitempty"`
	Email       string           `json:"email,omitempty"`
	Turns       []fakeClaudeTurn `json:"turns"`
}

type fakeToolCall struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Input      map[string]any `json:"input"`
	Refused    bool           `json:"refused,omitempty"`
	ReasonCode string         `json:"reason_code,omitempty"`
}

type fakeDynamicVerifier struct {
	CrossBatchSameAs bool   `json:"cross_batch_same_as,omitempty"`
	SameAsSecond     bool   `json:"same_as_second,omitempty"`
	FailVerdictRule  bool   `json:"fail_verdict_rule,omitempty"`
	EvidenceFile     string `json:"evidence_file,omitempty"`
	EvidenceLine     int    `json:"evidence_line,omitempty"`
}

type fakeClaudeTurn struct {
	ExitCode            int                  `json:"exit_code,omitempty"`
	APIKeySource        string               `json:"api_key_source,omitempty"`
	Model               string               `json:"model,omitempty"`
	Effort              string               `json:"effort,omitempty"`
	Tools               []string             `json:"tools,omitempty"`
	InitCWD             string               `json:"init_cwd,omitempty"`
	ResultSubtype       string               `json:"result_subtype,omitempty"`
	IsError             bool                 `json:"is_error,omitempty"`
	OmitResult          bool                 `json:"omit_result,omitempty"`
	OmitCost            bool                 `json:"omit_cost,omitempty"`
	InvalidCost         bool                 `json:"invalid_cost,omitempty"`
	TotalCostUSD        float64              `json:"total_cost_usd"`
	NullStructured      bool                 `json:"null_structured,omitempty"`
	StructuredOutput    jsontext.Value       `json:"structured_output,omitempty"`
	DynamicVerifier     *fakeDynamicVerifier `json:"dynamic_verifier,omitempty"`
	SkipTranscript      bool                 `json:"skip_transcript,omitempty"`
	DuplicateTranscript bool                 `json:"duplicate_transcript,omitempty"`
	OmitSessionContext  bool                 `json:"omit_session_context,omitempty"`
	ForceSessionContext bool                 `json:"force_session_context,omitempty"`
	SessionEmail        string               `json:"session_email,omitempty"`
	OmitUserEntry       bool                 `json:"omit_user_entry,omitempty"`
	ExtraAttachments    []string             `json:"extra_attachments,omitempty"`
	ExtraTranscriptRaw  []string             `json:"extra_transcript_raw,omitempty"`
	ExtraStreamRaw      []string             `json:"extra_stream_raw,omitempty"`
	ToolCalls           []fakeToolCall       `json:"tool_calls,omitempty"`
	ReadyFile           string               `json:"ready_file,omitempty"`
	HangSeconds         int                  `json:"hang_seconds,omitempty"`
	Stderr              string               `json:"stderr,omitempty"`
}

type fakeInvocation struct {
	Argv      []string `json:"argv"`
	CWD       string   `json:"cwd"`
	Stdin     string   `json:"stdin"`
	SessionID string   `json:"session_id"`
	Resume    bool     `json:"resume"`
}

func runFakeClaude(args []string) int {
	scenarioPath := os.Getenv(fakeClaudeScenarioEnv)
	scenario, err := loadFakeScenario(scenarioPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fake claude load scenario: %v\n", err)
		return 1
	}
	if slices.Contains(args, "--version") {
		return handleFakeVersion(scenario)
	}
	stdinBytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fake claude read stdin: %v\n", err)
		return 1
	}
	sessionID, isResume := parseFakeSessionFlag(args)
	cwd, _ := os.Getwd()
	_ = appendFakeInvocation(scenarioPath, fakeInvocation{
		Argv:      args,
		CWD:       cwd,
		Stdin:     string(stdinBytes),
		SessionID: sessionID,
		Resume:    isResume,
	})
	idx, err := nextFakeTurnIndex(scenarioPath)
	if err != nil || idx >= len(scenario.Turns) {
		fmt.Fprintf(os.Stderr, "fake claude unexpected turn %d (have %d): %v\n", idx, len(scenario.Turns), err)
		return 1
	}
	return executeFakeTurn(scenarioPath, scenario, scenario.Turns[idx], sessionID, isResume, cwd, string(stdinBytes))
}

func loadFakeScenario(path string) (fakeClaudeScenario, error) {
	if path == "" {
		return fakeClaudeScenario{Version: "2.1.0 (Claude Code)"}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fakeClaudeScenario{}, err
	}
	var s fakeClaudeScenario
	if err := json.Unmarshal(data, &s); err != nil {
		return fakeClaudeScenario{}, err
	}
	if s.Version == "" && s.VersionExit == 0 {
		s.Version = "2.1.0 (Claude Code)"
	}
	return s, nil
}

func handleFakeVersion(s fakeClaudeScenario) int {
	if s.VersionErr != "" {
		fmt.Fprintln(os.Stderr, s.VersionErr)
	}
	if s.VersionExit != 0 {
		return s.VersionExit
	}
	if s.Version != "" {
		fmt.Println(s.Version)
	}
	return 0
}

func parseFakeSessionFlag(args []string) (string, bool) {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--session-id" {
			return args[i+1], false
		}
		if args[i] == "--resume" {
			return args[i+1], true
		}
	}
	return "", false
}

func appendFakeInvocation(scenarioPath string, inv fakeInvocation) error {
	if scenarioPath == "" {
		return nil
	}
	line, err := json.Marshal(inv)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(scenarioPath+".invocations.jsonl", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	_, err = f.Write(append(line, '\n'))
	return err
}

func nextFakeTurnIndex(scenarioPath string) (int, error) {
	countPath := scenarioPath + ".count"
	raw, err := os.ReadFile(countPath)
	idx := 0
	if err == nil {
		idx, _ = strconv.Atoi(strings.TrimSpace(string(raw)))
	} else if !errors.Is(err, fs.ErrNotExist) {
		return 0, err
	}
	if err := os.WriteFile(countPath, []byte(strconv.Itoa(idx+1)), 0o644); err != nil {
		return 0, err
	}
	return idx, nil
}

func executeFakeTurn(scenarioPath string, scenario fakeClaudeScenario, step fakeClaudeTurn, sessionID string, isResume bool, cwd, stdin string) int {
	if step.HangSeconds > 0 {
		hangFakeTurn(step)
	}
	if !step.SkipTranscript {
		if err := writeFakeTranscript(scenario, step, sessionID, isResume, stdin); err != nil {
			fmt.Fprintf(os.Stderr, "fake claude transcript: %v\n", err)
			return 1
		}
	}
	if err := emitFakeStream(scenarioPath, step, sessionID, cwd, stdin); err != nil {
		fmt.Fprintf(os.Stderr, "fake claude stream: %v\n", err)
		return 1
	}
	if step.Stderr != "" {
		fmt.Fprint(os.Stderr, step.Stderr)
	}
	return step.ExitCode
}

func hangFakeTurn(step fakeClaudeTurn) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cmd := exec.CommandContext(ctx, "sleep", strconv.Itoa(step.HangSeconds))
	if err := cmd.Start(); err != nil {
		return
	}
	if step.ReadyFile != "" {
		tmp := step.ReadyFile + ".tmp"
		_ = os.WriteFile(tmp, []byte(fmt.Sprintf("PGID=%d\n", os.Getpid())), 0o644)
		_ = os.Rename(tmp, step.ReadyFile)
	}
	_ = cmd.Wait()
}

func writeFakeTranscript(scenario fakeClaudeScenario, step fakeClaudeTurn, sessionID string, isResume bool, stdin string) error {
	home := scenario.HomeDir
	if home == "" {
		home = os.Getenv("HOME")
	}
	lines := buildFakeTranscriptLines(scenario, step, isResume, stdin)
	if err := appendLinesToFile(filepath.Join(home, ".claude", "projects", "snap-proj", sessionID+".jsonl"), lines); err != nil {
		return err
	}
	if step.DuplicateTranscript {
		return appendLinesToFile(filepath.Join(home, ".claude", "projects", "snap-proj-dup", sessionID+".jsonl"), lines)
	}
	return nil
}

func buildFakeTranscriptLines(scenario fakeClaudeScenario, step fakeClaudeTurn, isResume bool, stdin string) []string {
	model, effort := stepModelAndEffort(step)
	var lines []string
	if (!isResume && !step.OmitSessionContext) || step.ForceSessionContext {
		email := step.SessionEmail
		if email == "" {
			email = scenario.Email
		}
		lines = append(lines, mustMarshalLine(map[string]any{
			"type": "attachment",
			"attachment": map[string]any{
				"type":    "session_context",
				"context": map[string]any{"userEmail": email},
			},
		}))
	}
	if !step.OmitUserEntry {
		lines = append(lines, mustMarshalLine(map[string]any{
			"type":    "user",
			"message": map[string]any{"role": "user", "content": stdin},
		}))
	}
	for _, att := range step.ExtraAttachments {
		lines = append(lines, mustMarshalLine(map[string]any{
			"type":       "attachment",
			"attachment": map[string]any{"type": att},
		}))
	}
	lines = append(lines, step.ExtraTranscriptRaw...)
	lines = append(lines, mustMarshalLine(buildFakeAssistantEntry(model, effort, step.ToolCalls)))
	lines = append(lines, buildFakeRefusalLines(step.ToolCalls)...)
	lines = append(lines, mustMarshalLine(map[string]any{
		"type": "api-request",
		"params": map[string]any{
			"model":         model,
			"output_config": map[string]any{"effort": effort},
		},
	}))
	return lines
}

func stepModelAndEffort(step fakeClaudeTurn) (string, string) {
	model := step.Model
	if model == "" {
		model = ExpectedModel
	}
	effort := step.Effort
	if effort == "" {
		effort = ExpectedEffort
	}
	return model, effort
}

func buildFakeAssistantEntry(model, effort string, calls []fakeToolCall) map[string]any {
	blocks := make([]map[string]any, 0, len(calls))
	for _, tc := range calls {
		blocks = append(blocks, map[string]any{
			"type":  "tool_use",
			"id":    tc.ID,
			"name":  tc.Name,
			"input": tc.Input,
		})
	}
	return map[string]any{
		"type":   "assistant",
		"effort": effort,
		"message": map[string]any{
			"model":   model,
			"content": blocks,
		},
	}
}

func buildFakeRefusalLines(calls []fakeToolCall) []string {
	var lines []string
	for _, tc := range calls {
		if !tc.Refused {
			continue
		}
		lines = append(lines, mustMarshalLine(map[string]any{
			"type": "user",
			"permissionDecision": map[string]any{
				"decision":   "reject",
				"reasonCode": tc.ReasonCode,
			},
			"message": map[string]any{
				"role": "user",
				"content": []map[string]any{
					{"type": "tool_result", "tool_use_id": tc.ID, "is_error": true, "content": "rejected"},
				},
			},
		}))
	}
	return lines
}

func appendLinesToFile(path string, lines []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	_, err = io.WriteString(f, strings.Join(lines, "\n")+"\n")
	return err
}

func emitFakeStream(scenarioPath string, step fakeClaudeTurn, sessionID, cwd, stdin string) error {
	model, _ := stepModelAndEffort(step)
	initCWD := step.InitCWD
	if initCWD == "" {
		initCWD = cwd
	}
	apiKey := step.APIKeySource
	if apiKey == "" {
		apiKey = "none"
	}
	tools := step.Tools
	if tools == nil {
		tools = []string{"Read", "Grep", "Glob", "StructuredOutput"}
	}
	fmt.Println(mustMarshalLine(map[string]any{
		"type":         "system",
		"subtype":      "init",
		"session_id":   sessionID,
		"cwd":          initCWD,
		"model":        model,
		"apiKeySource": apiKey,
		"tools":        tools,
	}))
	if len(step.ToolCalls) > 0 {
		fmt.Println(mustMarshalLine(buildFakeAssistantEntry(model, "", step.ToolCalls)))
	}
	for _, raw := range step.ExtraStreamRaw {
		fmt.Println(raw)
	}
	if step.OmitResult {
		return nil
	}
	resLine, err := buildFakeResultLine(scenarioPath, step, sessionID, cwd, stdin)
	if err != nil {
		return err
	}
	fmt.Println(resLine)
	return nil
}

func buildFakeResultLine(scenarioPath string, step fakeClaudeTurn, sessionID, cwd, stdin string) (string, error) {
	subtype := step.ResultSubtype
	if subtype == "" {
		subtype = "success"
	}
	ev := map[string]any{
		"type":       "result",
		"session_id": sessionID,
		"subtype":    subtype,
		"is_error":   step.IsError,
	}
	if !step.OmitCost {
		if step.InvalidCost {
			ev["total_cost_usd"] = "invalid"
		} else {
			ev["total_cost_usd"] = step.TotalCostUSD
		}
	}
	so, err := resolveFakeStructuredOutput(scenarioPath, step, cwd, stdin)
	if err != nil {
		return "", err
	}
	if so != nil {
		ev["structured_output"] = so
	}
	return mustMarshalLine(ev), nil
}

func resolveFakeStructuredOutput(scenarioPath string, step fakeClaudeTurn, cwd, stdin string) (jsontext.Value, error) {
	if step.NullStructured {
		return jsontext.Value("null"), nil
	}
	if step.DynamicVerifier != nil {
		return buildDynamicVerifierOutput(scenarioPath, *step.DynamicVerifier, stdin)
	}
	if len(step.StructuredOutput) == 0 {
		return nil, nil
	}
	replaced := strings.ReplaceAll(string(step.StructuredOutput), "__SNAP__", cwd)
	return jsontext.Value(replaced), nil
}

func buildDynamicVerifierOutput(scenarioPath string, cfg fakeDynamicVerifier, stdin string) (jsontext.Value, error) {
	items, err := extractBatchItemsFromStdin(stdin)
	if err != nil {
		return nil, err
	}
	firstFile := scenarioPath + ".first_blind"
	priorIDBytes, _ := os.ReadFile(firstFile)
	priorID := strings.TrimSpace(string(priorIDBytes))
	if priorID == "" && len(items) > 0 {
		_ = os.WriteFile(firstFile, []byte(items[0].ID), 0o644)
	}

	verdicts := make([]Verdict, 0, len(items))
	for i, item := range items {
		verdicts = append(verdicts, buildOneDynamicVerdict(i, item, items, cfg, priorID))
	}
	raw, err := json.Marshal(VerifierReply{Verdicts: verdicts})
	return jsontext.Value(raw), err
}

func buildOneDynamicVerdict(idx int, item VerifierInputItem, items []VerifierInputItem, cfg fakeDynamicVerifier, priorBatchID string) Verdict {
	evFile, evLine := item.File, item.Line
	if cfg.EvidenceFile != "" {
		evFile, evLine = cfg.EvidenceFile, cfg.EvidenceLine
	}
	v := Verdict{
		ID:              item.ID,
		Truth:           "true",
		TruthEvidence:   []FileLine{{File: evFile, Line: evLine}},
		Useful:          true,
		NotUsefulReason: "none",
	}
	if cfg.FailVerdictRule && idx == 0 {
		v.Truth = "false"
		return v
	}
	if cfg.SameAsSecond && idx > 0 && item.File == items[idx-1].File && item.Line == items[idx-1].Line {
		id := items[idx-1].ID
		v.SameAs = &id
	}
	if cfg.CrossBatchSameAs && priorBatchID != "" && idx == 0 {
		id := priorBatchID
		v.SameAs = &id
	}
	return v
}

func extractBatchItemsFromStdin(stdin string) ([]VerifierInputItem, error) {
	const startMarker = "Findings to verify:\n"
	const endMarker = "\n\nVerify each finding above"
	_, afterStart, ok := strings.Cut(stdin, startMarker)
	if !ok {
		return nil, errors.New("verifier stdin missing Findings to verify marker")
	}
	rawJSON, _, ok := strings.Cut(afterStart, endMarker)
	if !ok {
		return nil, errors.New("verifier stdin missing trailing marker")
	}
	var items []VerifierInputItem
	if err := json.Unmarshal([]byte(rawJSON), &items); err != nil {
		return nil, err
	}
	return items, nil
}

func mustMarshalLine(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// --- Test fixtures and assertion helpers ---

type runnerEnv struct {
	repoDir      string
	homeDir      string
	cacheDir     string
	outDir       string
	scenarioPath string
}

func setupRunnerEnv(t *testing.T, email string) runnerEnv {
	t.Helper()
	base := canonicalTempDir(t)
	repoDir := filepath.Join(base, "repo")
	initTestRepo(t, repoDir)
	writeStandardRepoFiles(t, repoDir)
	commitAllTest(t, repoDir, "initial docs and spec")

	homeDir := filepath.Join(base, "home")
	cacheDir := filepath.Join(base, "cache")
	outDir := filepath.Join(base, "out")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		t.Fatalf("mkdir home: %v", err)
	}
	if email != "" {
		writeFileTest(t, filepath.Join(homeDir, ".claude.json"), mustMarshalLine(map[string]any{
			"oauthAccount": map[string]any{"emailAddress": email},
		}))
	}
	restoreWritableCleanup(t, filepath.Join(cacheDir, "rpdc", "repo"))

	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	scenarioPath := filepath.Join(base, "scenario.json")
	installFakeClaudeBinary(t, scenarioPath)
	return runnerEnv{repoDir: repoDir, homeDir: homeDir, cacheDir: cacheDir, outDir: outDir, scenarioPath: scenarioPath}
}

func writeStandardRepoFiles(t *testing.T, repoDir string) {
	t.Helper()
	var lines []string
	for i := 1; i <= 25; i++ {
		lines = append(lines, fmt.Sprintf("Documentation line %02d explains how to configure the rollproof check clearly.", i))
	}
	writeFileTest(t, filepath.Join(repoDir, "docs", "page.md"), strings.Join(lines, "\n")+"\n")
	writeFileTest(t, filepath.Join(repoDir, "docs", "other.md"), "Other documentation line 1 mentions the workflow.\nOther line 2.\n")
	writeFileTest(t, filepath.Join(repoDir, "docs", "specs", "2026-11-13-rollproof-design.md"), strings.Join([]string{
		"## 14. Prior",
		"prior",
		"## 15. Not in the first release",
		"- Single-cluster proof only.",
		"## 16. Sources",
		"- None.",
	}, "\n")+"\n")
}

func installFakeClaudeBinary(t *testing.T, scenarioPath string) {
	t.Helper()
	binDir := t.TempDir()
	for _, binName := range []string{"git", "sleep"} {
		resolved, err := exec.LookPath(binName)
		if err != nil {
			t.Fatalf("LookPath(%s): %v", binName, err)
		}
		if err := os.Symlink(resolved, filepath.Join(binDir, binName)); err != nil {
			t.Fatalf("symlink %s: %v", binName, err)
		}
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	wrapper := fmt.Sprintf("#!/bin/sh\n%s=1 exec %q \"$@\"\n", fakeClaudeEnv, exe)
	if err := os.WriteFile(filepath.Join(binDir, "claude"), []byte(wrapper), 0o755); err != nil {
		t.Fatalf("write claude wrapper: %v", err)
	}
	t.Setenv("PATH", binDir)
	t.Setenv(fakeClaudeScenarioEnv, scenarioPath)
}

func writeScenario(t *testing.T, env runnerEnv, s fakeClaudeScenario) {
	t.Helper()
	s.HomeDir = env.homeDir
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal scenario: %v", err)
	}
	if err := os.WriteFile(env.scenarioPath, data, 0o644); err != nil {
		t.Fatalf("write scenario: %v", err)
	}
}

func pageQuote(line int) string {
	return fmt.Sprintf("Documentation line %02d explains how to configure the rollproof check clearly.", line)
}

func makeFinding(file string, line int, claim string) Finding {
	return Finding{
		File:     file,
		Line:     line,
		Quote:    pageQuote(line),
		Problem:  "unclear",
		Claim:    claim,
		Evidence: []FileLine{{File: "docs/page.md", Line: line}},
		Severity: "blocker",
		Ask:      "Clarify this step.",
	}
}

func marshalReviewerReply(t *testing.T, r ReviewerReply) jsontext.Value {
	t.Helper()
	if r.Walkthrough == nil {
		r.Walkthrough = []WalkthroughStep{}
	}
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	if r.AlsoRaises == nil {
		r.AlsoRaises = []string{}
	}
	b, err := json.Marshal(r, json.FormatNilSliceAsNull(false))
	if err != nil {
		t.Fatalf("marshal ReviewerReply: %v", err)
	}
	return jsontext.Value(b)
}

func readInvocations(t *testing.T, env runnerEnv) []fakeInvocation {
	t.Helper()
	data, err := os.ReadFile(env.scenarioPath + ".invocations.jsonl")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatalf("read invocations: %v", err)
	}
	var out []fakeInvocation
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		var inv fakeInvocation
		if err := json.Unmarshal([]byte(line), &inv); err != nil {
			t.Fatalf("decode invocation: %v", err)
		}
		out = append(out, inv)
	}
	return out
}

func runDocscheck(t *testing.T, ctx context.Context, env runnerEnv, args ...string) (int, [3]string, string) {
	t.Helper()
	fullArgs := append([]string{"--out", env.outDir}, args...)
	var outBuf, errBuf bytes.Buffer
	code := runWithContext(ctx, fullArgs, env.repoDir, &outBuf, &errBuf)
	outStr := outBuf.String()
	var lines [3]string
	if outStr != "" {
		split := strings.Split(strings.TrimSuffix(outStr, "\n"), "\n")
		if len(split) != 3 {
			t.Fatalf("stdout must have exactly 3 lines on exit %d, got %d:\n%s", code, len(split), outStr)
		}
		copy(lines[:], split)
	}
	return code, lines, errBuf.String()
}

func readRunReport(t *testing.T, findingsPath string) (string, RunReport, string) {
	t.Helper()
	runDir := filepath.Dir(findingsPath)
	mdBytes, err := os.ReadFile(findingsPath)
	if err != nil {
		t.Fatalf("read findings.md: %v", err)
	}
	jsonBytes, err := os.ReadFile(filepath.Join(runDir, "run.json"))
	if err != nil {
		t.Fatalf("read run.json: %v", err)
	}
	var report RunReport
	if err := json.Unmarshal(jsonBytes, &report); err != nil {
		t.Fatalf("decode run.json: %v", err)
	}
	return runDir, report, string(mdBytes)
}

func assertNoEmailLeakInTree(t *testing.T, root string, forbidden ...string) {
	t.Helper()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		lower := strings.ToLower(string(data))
		for _, bad := range forbidden {
			if strings.Contains(lower, strings.ToLower(bad)) {
				t.Errorf("file %s leaked forbidden string %q", p, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %q for email leak check: %v", root, err)
	}
}

// --- Pinned Integration Tests ---

func TestRunner_HappyPathDefaultCards(t *testing.T) {
	const email = "dev+claude@example.invalid"
	env := setupRunnerEnv(t, email)

	turn1Reply := marshalReviewerReply(t, ReviewerReply{
		Walkthrough: []WalkthroughStep{{Step: 1, Action: "read page", Where: "docs/page.md:10"}},
		Outcome:     "stopped",
		StoppedAt:   "docs/page.md:10",
		Findings:    []Finding{makeFinding("./docs/page.md:10", 10, "Missing setup details")},
	})
	turn2Reply := marshalReviewerReply(t, ReviewerReply{
		Outcome:   "stopped",
		StoppedAt: "docs/page.md:10",
		Findings:  []Finding{makeFinding("__SNAP__/docs/page.md", 10, "Duplicate line 10 gap from platform card")},
	})
	turn3Reply := marshalReviewerReply(t, ReviewerReply{
		Outcome:          "reached the goal on paper",
		AlsoRaises:       []string{"f1"},
		NoFindingsReason: "nothing beyond f1",
	})
	turn4Reply := marshalReviewerReply(t, ReviewerReply{
		Outcome:   "stopped",
		StoppedAt: "docs/page.md:20",
		Findings: []Finding{
			makeFinding("docs/page.md", 20, "Security engine unclear"),
			{File: "docs/page.md", Line: 5, Quote: "short", Problem: "unclear", Claim: "Too short quote", Severity: "polish", Ask: "Fix"},
		},
	})

	writeScenario(t, env, fakeClaudeScenario{
		Email: email,
		Turns: []fakeClaudeTurn{
			{
				TotalCostUSD:     0.30,
				StructuredOutput: turn1Reply,
				ToolCalls:        []fakeToolCall{{ID: "t1", Name: "Read", Input: map[string]any{"file_path": "docs/page.md"}}},
			},
			{TotalCostUSD: 0.45, StructuredOutput: turn2Reply},
			{TotalCostUSD: 0.55, StructuredOutput: turn3Reply},
			{
				TotalCostUSD:     0.70,
				StructuredOutput: turn4Reply,
				ToolCalls:        []fakeToolCall{{ID: "t4r", Name: "Read", Input: map[string]any{"file_path": "/etc/passwd"}, Refused: true, ReasonCode: "outside_repo"}},
			},
			{
				TotalCostUSD:    0.25,
				DynamicVerifier: &fakeDynamicVerifier{SameAsSecond: true},
			},
		},
	})

	code, lines, errStr := runDocscheck(t, t.Context(), env, "docs/page.md")
	if code != 0 || errStr != "" {
		t.Fatalf("got exit=%d stderr=%q, want 0 and empty stderr (line1=%q)", code, errStr, lines[0])
	}
	if lines[0] != "verified" {
		t.Fatalf("stdout line 1 = %q, want verified", lines[0])
	}
	runDir, report, md := readRunReport(t, lines[2])
	if !report.Verified || len(report.TrackedFindings) != 3 || len(report.UnmergedVerdicts) != 3 {
		t.Fatalf("unexpected report summary: verified=%v findings=%d verdicts=%d", report.Verified, len(report.TrackedFindings), len(report.UnmergedVerdicts))
	}
	if len(report.Groups.ActOn) != 2 || len(report.Groups.QuoteNotFound) != 1 || len(report.Refusals) != 1 {
		t.Fatalf("unexpected groups/refusals: act_on=%d quote_fail=%d refusals=%d", len(report.Groups.ActOn), len(report.Groups.QuoteNotFound), len(report.Refusals))
	}
	for _, turnDir := range []string{"reviewer-1-plain", "reviewer-2-platform", "reviewer-3-actions", "reviewer-4-security", "verifier-1"} {
		if _, err := os.Stat(filepath.Join(runDir, "sessions", turnDir)); err != nil {
			t.Fatalf("missing session dir %s: %v", turnDir, err)
		}
	}
	invs := readInvocations(t, env)
	if len(invs) != 5 {
		t.Fatalf("expected 5 turn invocations, got %d", len(invs))
	}
	if !strings.Contains(invs[1].Stdin, "f1 (docs/page.md:10): Missing setup details") {
		t.Fatalf("Turn 2 PriorFindingSummary did not normalise ./docs/page.md:10:\n%s", invs[1].Stdin)
	}
	if !strings.Contains(invs[4].Stdin, "Documentation line 01") || !strings.Contains(invs[4].Stdin, `"file": "docs/page.md"`) {
		t.Fatalf("Verifier stdin missing normalised file or excerpt:\n%s", invs[4].Stdin)
	}
	if !strings.Contains(md, "1:plain, 2:platform, 3:actions") {
		t.Fatalf("findings.md missing merged turns label:\n%s", md)
	}
	assertNoEmailLeakInTree(t, runDir, "dev+claude", "example.invalid", `\u0040`, `\u002b`)
}

func TestRunner_CardsNoneAndAgain(t *testing.T) {
	t.Run("cards none runs Turn 1 and verifier only", func(t *testing.T) {
		env := setupRunnerEnv(t, "user@example.invalid")
		writeScenario(t, env, fakeClaudeScenario{
			Email: "user@example.invalid",
			Turns: []fakeClaudeTurn{
				{
					TotalCostUSD: 0.25,
					StructuredOutput: marshalReviewerReply(t, ReviewerReply{
						Walkthrough: []WalkthroughStep{{Step: 1, Action: "check", Where: "docs/page.md:5"}},
						Outcome:     "stopped",
						StoppedAt:   "docs/page.md:5",
						Findings:    []Finding{makeFinding("docs/page.md", 5, "Only turn 1 finding")},
					}),
				},
				{TotalCostUSD: 0.20, DynamicVerifier: &fakeDynamicVerifier{}},
			},
		})
		code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "none", "docs/page.md")
		if code != 0 || lines[0] != "verified" {
			t.Fatalf("exit=%d line1=%q, want 0 / verified", code, lines[0])
		}
		if len(readInvocations(t, env)) != 2 {
			t.Fatalf("expected 2 invocations (turn 1 + verifier), got %d", len(readInvocations(t, env)))
		}
	})

	t.Run("cards again,again,again handles identical stdin via prevCount slicing", func(t *testing.T) {
		env := setupRunnerEnv(t, "user@example.invalid")
		turn1 := marshalReviewerReply(t, ReviewerReply{
			Walkthrough: []WalkthroughStep{{Step: 1, Action: "check", Where: "docs/page.md:5"}},
			Outcome:     "stopped",
			StoppedAt:   "docs/page.md:5",
			Findings:    []Finding{makeFinding("docs/page.md", 5, "Shared finding across again turns")},
		})
		again := marshalReviewerReply(t, ReviewerReply{
			Outcome:          "stopped",
			StoppedAt:        "docs/page.md:5",
			AlsoRaises:       []string{"f1"},
			NoFindingsReason: "same issue",
		})
		writeScenario(t, env, fakeClaudeScenario{
			Email: "user@example.invalid",
			Turns: []fakeClaudeTurn{
				{TotalCostUSD: 0.20, StructuredOutput: turn1},
				{TotalCostUSD: 0.30, StructuredOutput: again},
				{TotalCostUSD: 0.40, StructuredOutput: again},
				{TotalCostUSD: 0.50, StructuredOutput: again},
				{TotalCostUSD: 0.20, DynamicVerifier: &fakeDynamicVerifier{}},
			},
		})
		code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "again,again,again", "docs/page.md")
		if code != 0 || lines[0] != "verified" {
			t.Fatalf("exit=%d line1=%q, want 0 / verified", code, lines[0])
		}
		invs := readInvocations(t, env)
		if invs[1].Stdin != invs[2].Stdin || invs[2].Stdin != invs[3].Stdin {
			t.Fatalf("expected identical stdin across again turns")
		}
		_, _, md := readRunReport(t, lines[2])
		if !strings.Contains(md, "1:plain, 2:again, 3:again, 4:again") {
			t.Fatalf("findings.md missing <turn>:again labels:\n%s", md)
		}
	})
}

func TestRunner_ZeroFindingsSkipsVerifier(t *testing.T) {
	t.Run("0 findings with cards none exits 0 and skips verifier", func(t *testing.T) {
		env := setupRunnerEnv(t, "user@example.invalid")
		writeScenario(t, env, fakeClaudeScenario{
			Email: "user@example.invalid",
			Turns: []fakeClaudeTurn{
				{
					TotalCostUSD: 0.25,
					StructuredOutput: marshalReviewerReply(t, ReviewerReply{
						Walkthrough:      []WalkthroughStep{{Step: 1, Action: "read", Where: "docs/page.md:1"}},
						Outcome:          "reached the goal on paper",
						NoFindingsReason: "page is complete",
					}),
				},
			},
		})
		code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "none", "docs/page.md")
		if code != 0 || lines[0] != "verified" {
			t.Fatalf("exit=%d line1=%q", code, lines[0])
		}
		runDir, report, _ := readRunReport(t, lines[2])
		if report.VerifierRan || len(readInvocations(t, env)) != 1 {
			t.Fatalf("verifier should not have run: VerifierRan=%v invs=%d", report.VerifierRan, len(readInvocations(t, env)))
		}
		if matches, _ := filepath.Glob(filepath.Join(runDir, "sessions", "verifier-*")); len(matches) != 0 {
			t.Fatalf("unexpected verifier dirs: %v", matches)
		}
	})

	t.Run("Turn 1 zero findings then Turn 2 failure skips verifier and exits 2", func(t *testing.T) {
		env := setupRunnerEnv(t, "user@example.invalid")
		writeScenario(t, env, fakeClaudeScenario{
			Email: "user@example.invalid",
			Turns: []fakeClaudeTurn{
				{
					TotalCostUSD: 0.25,
					StructuredOutput: marshalReviewerReply(t, ReviewerReply{
						Walkthrough:      []WalkthroughStep{{Step: 1, Action: "read", Where: "docs/page.md:1"}},
						Outcome:          "reached the goal on paper",
						NoFindingsReason: "no issues on plain pass",
					}),
				},
				{
					TotalCostUSD: 0.35,
					Model:        "claude-haiku-4-5",
					StructuredOutput: marshalReviewerReply(t, ReviewerReply{
						Outcome:          "reached the goal on paper",
						NoFindingsReason: "none",
					}),
				},
			},
		})
		code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "platform", "docs/page.md")
		if code != 2 || !strings.HasPrefix(lines[0], "not verified:") {
			t.Fatalf("exit=%d line1=%q, want 2 / not verified", code, lines[0])
		}
		runDir, report, _ := readRunReport(t, lines[2])
		if report.Verified || report.VerifierRan {
			t.Fatalf("expected Verified=false and VerifierRan=false, got %v/%v", report.Verified, report.VerifierRan)
		}
		if matches, _ := filepath.Glob(filepath.Join(runDir, "sessions", "verifier-*")); len(matches) != 0 {
			t.Fatalf("unexpected verifier dirs: %v", matches)
		}
	})
}

func TestRunner_MultiBatchVerifierResume(t *testing.T) {
	env := setupRunnerEnv(t, "user@example.invalid")
	makeBatchFindings := func(offset, count int) []Finding {
		out := make([]Finding, 0, count)
		for i := range count {
			ln := ((offset + i) % 20) + 1
			out = append(out, makeFinding("docs/page.md", ln, fmt.Sprintf("Finding #%d", offset+i+1)))
		}
		return out
	}

	writeScenario(t, env, fakeClaudeScenario{
		Email: "user@example.invalid",
		Turns: []fakeClaudeTurn{
			{
				TotalCostUSD: 0.20,
				StructuredOutput: marshalReviewerReply(t, ReviewerReply{
					Walkthrough: []WalkthroughStep{{Step: 1, Action: "read", Where: "docs/page.md:1"}},
					Outcome:     "stopped",
					StoppedAt:   "docs/page.md:1",
					Findings:    makeBatchFindings(0, 15),
				}),
			},
			{TotalCostUSD: 0.35, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: makeBatchFindings(15, 8)})},
			{TotalCostUSD: 0.50, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: makeBatchFindings(23, 8)})},
			{TotalCostUSD: 0.65, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: makeBatchFindings(31, 8)})},
			{TotalCostUSD: 0.80, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: makeBatchFindings(39, 5)})},
			{TotalCostUSD: 0.20, DynamicVerifier: &fakeDynamicVerifier{}},
			{TotalCostUSD: 0.35, DynamicVerifier: &fakeDynamicVerifier{CrossBatchSameAs: true}},
		},
	})

	code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "solo,platform,actions,security", "docs/page.md")
	if code != 0 || lines[0] != "verified" {
		t.Fatalf("exit=%d line1=%q, want 0 / verified", code, lines[0])
	}
	runDir, report, _ := readRunReport(t, lines[2])
	if len(report.TrackedFindings) != 44 || len(report.UnmergedVerdicts) != 44 || len(report.Groups.ActOn) != 43 {
		t.Fatalf("expected 44 findings, 44 verdicts, 43 merged act_on; got %d/%d/%d", len(report.TrackedFindings), len(report.UnmergedVerdicts), len(report.Groups.ActOn))
	}
	invs := readInvocations(t, env)
	if len(invs) != 7 || invs[5].Resume || !invs[6].Resume || invs[5].SessionID != invs[6].SessionID {
		t.Fatalf("expected verifier batch 1 (--session-id) and batch 2 (--resume) sharing session, got %d invs", len(invs))
	}
	if _, err := os.Stat(filepath.Join(runDir, "sessions", "verifier-2")); err != nil {
		t.Fatalf("missing verifier-2 session dir: %v", err)
	}
}

func TestRunner_FailClosedMatrix(t *testing.T) {
	t.Run("missing section 15 at commit", func(t *testing.T) {
		env := setupRunnerEnv(t, "user@example.invalid")
		writeFileTest(t, filepath.Join(env.repoDir, "docs", "specs", "2026-11-13-rollproof-design.md"), "# No section 15\n")
		commitAllTest(t, env.repoDir, "remove section 15")
		writeScenario(t, env, fakeClaudeScenario{Email: "user@example.invalid"})

		code, lines, _ := runDocscheck(t, t.Context(), env, "docs/page.md")
		if code != 2 || !strings.HasPrefix(lines[0], "not verified:") {
			t.Fatalf("exit=%d line1=%q", code, lines[0])
		}
		if len(readInvocations(t, env)) != 0 {
			t.Fatalf("expected 0 LLM invocations when section 15 missing")
		}
		_, report, _ := readRunReport(t, lines[2])
		if report.Verified {
			t.Fatalf("expected Verified=false")
		}
	})

	t.Run("missing transcript on Turn 2 charges stream delta cost or full cap", func(t *testing.T) {
		for _, omitResult := range []bool{false, true} {
			name := "with_valid_result"
			wantCost := 0.70 // 0.30 (turn1) + 0.25 (delta) + 0.15 (verifier)
			if omitResult {
				name = "without_valid_result"
				wantCost = 1.20 // 0.30 (turn1) + 0.75 (cap) + 0.15 (verifier)
			}
			t.Run(name, func(t *testing.T) {
				env := setupRunnerEnv(t, "user@example.invalid")
				writeScenario(t, env, fakeClaudeScenario{
					Email: "user@example.invalid",
					Turns: []fakeClaudeTurn{
						{TotalCostUSD: 0.30, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}}, Outcome: "stopped", StoppedAt: "docs/page.md:2", Findings: []Finding{makeFinding("docs/page.md", 2, "T1 issue")}})},
						{TotalCostUSD: 0.55, SkipTranscript: true, OmitResult: omitResult, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "reached the goal on paper", NoFindingsReason: "none"})},
						{TotalCostUSD: 0.15, DynamicVerifier: &fakeDynamicVerifier{}},
					},
				})
				code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "platform,actions", "docs/page.md")
				if code != 2 || !strings.HasPrefix(lines[0], "not verified:") {
					t.Fatalf("exit=%d line1=%q", code, lines[0])
				}
				runDir, report, _ := readRunReport(t, lines[2])
				if len(report.Groups.ActOn) != 1 || report.Turns[1].Checks[0].Pass {
					t.Fatalf("expected Turn 1 verified and Turn 2 Check 0 failed; act_on=%d c0=%v", len(report.Groups.ActOn), report.Turns[1].Checks[0])
				}
				if diff := report.TotalCostUSD - wantCost; diff < -1e-6 || diff > 1e-6 {
					t.Fatalf("TotalCostUSD = %.4f, want %.4f", report.TotalCostUSD, wantCost)
				}
				if _, err := os.Stat(filepath.Join(runDir, "sessions", "reviewer-2-platform", "checks.json")); err != nil {
					t.Fatalf("missing Turn 2 artifacts: %v", err)
				}
			})
		}
	})

	t.Run("Turn 1 failure cases omit findings and skip later turns and verifier", func(t *testing.T) {
		badQuote := Finding{File: "docs/page.md", Line: 2, Quote: "short", Problem: "unclear", Claim: "bad", Severity: "polish", Ask: "fix"}
		goodReply := marshalReviewerReply(t, ReviewerReply{
			Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}},
			Outcome:     "stopped",
			StoppedAt:   "docs/page.md:2",
			Findings:    []Finding{makeFinding("docs/page.md", 2, "Should be omitted")},
		})
		cases := []struct {
			name string
			turn fakeClaudeTurn
		}{
			{name: "Check 8 unlisted attachment", turn: fakeClaudeTurn{TotalCostUSD: 0.25, ExtraAttachments: []string{"claude_md"}, StructuredOutput: goodReply}},
			{name: "over 50pct quote failures", turn: fakeClaudeTurn{TotalCostUSD: 0.25, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}}, Outcome: "stopped", StoppedAt: "docs/page.md:2", Findings: []Finding{makeFinding("docs/page.md", 2, "pass"), badQuote, badQuote}})}},
			{name: "no known cost", turn: fakeClaudeTurn{OmitCost: true, StructuredOutput: goodReply}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				env := setupRunnerEnv(t, "user@example.invalid")
				writeScenario(t, env, fakeClaudeScenario{Email: "user@example.invalid", Turns: []fakeClaudeTurn{tc.turn}})
				code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "platform", "docs/page.md")
				if code != 2 || !strings.Contains(lines[0], "reviewer-2-platform") {
					t.Fatalf("exit=%d line1=%q, want 2 naming unrun turn", code, lines[0])
				}
				if len(readInvocations(t, env)) != 1 {
					t.Fatalf("expected only Turn 1 invoked, got %d", len(readInvocations(t, env)))
				}
				_, report, _ := readRunReport(t, lines[2])
				if len(report.Groups.ActOn)+len(report.Groups.NotVerified)+len(report.Groups.QuoteNotFound) != 0 {
					t.Fatalf("failed Turn 1 findings leaked into report groups: %+v", report.Groups)
				}
			})
		}
	})

	t.Run("Turn 2 failure cases omit Turn 2 findings and verify Turn 1", func(t *testing.T) {
		badQuote := Finding{File: "docs/page.md", Line: 4, Quote: "short", Problem: "unclear", Claim: "bad2", Severity: "polish", Ask: "fix"}
		turn1 := fakeClaudeTurn{TotalCostUSD: 0.30, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}}, Outcome: "stopped", StoppedAt: "docs/page.md:2", Findings: []Finding{makeFinding("docs/page.md", 2, "T1 survives")}})}
		turn2Reply := marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:4", AlsoRaises: []string{"f1"}, Findings: []Finding{makeFinding("docs/page.md", 4, "T2 omitted")}})

		cases := []struct {
			name  string
			turn2 fakeClaudeTurn
		}{
			{name: "Check 2 model mismatch", turn2: fakeClaudeTurn{TotalCostUSD: 0.40, Model: "claude-haiku-4-5", StructuredOutput: turn2Reply}},
			{name: "over 50pct quote failures", turn2: fakeClaudeTurn{TotalCostUSD: 0.40, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:4", AlsoRaises: []string{"f1"}, Findings: []Finding{makeFinding("docs/page.md", 4, "pass2"), badQuote, badQuote}})}},
			{name: "decreasing cost", turn2: fakeClaudeTurn{TotalCostUSD: 0.10, StructuredOutput: turn2Reply}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				env := setupRunnerEnv(t, "user@example.invalid")
				writeScenario(t, env, fakeClaudeScenario{
					Email: "user@example.invalid",
					Turns: []fakeClaudeTurn{turn1, tc.turn2, {TotalCostUSD: 0.20, DynamicVerifier: &fakeDynamicVerifier{}}},
				})
				code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "platform,actions", "docs/page.md")
				if code != 2 || !strings.Contains(lines[0], "reviewer-2-platform") || !strings.Contains(lines[0], "reviewer-3-actions") {
					t.Fatalf("exit=%d line1=%q, want failed Turn 2 and unrun Turn 3 named", code, lines[0])
				}
				if len(readInvocations(t, env)) != 3 {
					t.Fatalf("expected 3 invocations (Turn 1, Turn 2, Verifier), got %d", len(readInvocations(t, env)))
				}
				_, report, _ := readRunReport(t, lines[2])
				if len(report.Groups.ActOn) != 1 || len(report.Groups.ActOn[0].Turns) != 1 || len(report.Groups.QuoteNotFound) != 0 {
					t.Fatalf("Turn 2 leaked into verified groups or also_raises: %+v", report.Groups)
				}
			})
		}
	})

	t.Run("budget reservation stops before Turn 3 and still verifies Turn 1 and 2", func(t *testing.T) {
		env := setupRunnerEnv(t, "user@example.invalid")
		writeScenario(t, env, fakeClaudeScenario{
			Email: "user@example.invalid",
			Turns: []fakeClaudeTurn{
				{TotalCostUSD: 0.50, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}}, Outcome: "stopped", StoppedAt: "docs/page.md:2", Findings: []Finding{makeFinding("docs/page.md", 2, "T1")}})},
				{TotalCostUSD: 0.90, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:4", Findings: []Finding{makeFinding("docs/page.md", 4, "T2")}})},
				{TotalCostUSD: 0.25, DynamicVerifier: &fakeDynamicVerifier{}},
			},
		})
		code, lines, _ := runDocscheck(t, t.Context(), env, "--max-usd", "2.50", "--cards", "platform,actions,security", "docs/page.md")
		if code != 2 || !strings.Contains(lines[0], "reviewer-3-actions") || !strings.Contains(lines[0], "reviewer-4-security") {
			t.Fatalf("exit=%d line1=%q", code, lines[0])
		}
		_, report, _ := readRunReport(t, lines[2])
		if len(report.Groups.ActOn) != 2 || !report.VerifierRan {
			t.Fatalf("expected 2 verified findings and VerifierRan=true; got %d/%v", len(report.Groups.ActOn), report.VerifierRan)
		}
	})

	t.Run("verifier batch 1 rule break and batch 2 budget stop", func(t *testing.T) {
		var f42 []Finding
		for i := range 15 {
			f42 = append(f42, makeFinding("docs/page.md", (i%20)+1, fmt.Sprintf("A%d", i)))
		}
		make8 := func(off int) []Finding {
			var out []Finding
			for i := range 8 {
				out = append(out, makeFinding("docs/page.md", ((off+i)%20)+1, fmt.Sprintf("B%d", off+i)))
			}
			return out
		}

		t.Run("batch 1 rule break puts all findings in Group 4", func(t *testing.T) {
			env := setupRunnerEnv(t, "user@example.invalid")
			writeScenario(t, env, fakeClaudeScenario{
				Email: "user@example.invalid",
				Turns: []fakeClaudeTurn{
					{TotalCostUSD: 0.20, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:1"}}, Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: f42})},
					{TotalCostUSD: 0.30, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: make8(15)})},
					{TotalCostUSD: 0.40, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: make8(23)})},
					{TotalCostUSD: 0.50, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: make8(31)})},
					{TotalCostUSD: 0.60, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: make8(39)[:5]})},
					{TotalCostUSD: 0.20, DynamicVerifier: &fakeDynamicVerifier{FailVerdictRule: true}},
				},
			})
			code, lines, _ := runDocscheck(t, t.Context(), env, "--max-usd", "5", "--cards", "solo,platform,actions,security", "docs/page.md")
			if code != 2 || !strings.Contains(lines[0], "verifier-1") {
				t.Fatalf("exit=%d line1=%q", code, lines[0])
			}
			_, report, _ := readRunReport(t, lines[2])
			if len(report.Groups.ActOn) != 0 || len(report.Groups.NotVerified) != 44 {
				t.Fatalf("expected 0 ActOn and 44 NotVerified, got %d/%d", len(report.Groups.ActOn), len(report.Groups.NotVerified))
			}
		})

		t.Run("budget stops before batch 2", func(t *testing.T) {
			env := setupRunnerEnv(t, "user@example.invalid")
			writeScenario(t, env, fakeClaudeScenario{
				Email: "user@example.invalid",
				Turns: []fakeClaudeTurn{
					{TotalCostUSD: 0.20, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:1"}}, Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: f42})},
					{TotalCostUSD: 0.30, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: make8(15)})},
					{TotalCostUSD: 0.40, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: make8(23)})},
					{TotalCostUSD: 0.50, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: make8(31)})},
					{TotalCostUSD: 0.60, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "stopped", StoppedAt: "docs/page.md:1", Findings: make8(39)[:5]})},
					{TotalCostUSD: 0.90, DynamicVerifier: &fakeDynamicVerifier{}}, // spent = 0.60 + 0.90 = 1.50; max 2.40 => 1.50 + 1.00 = 2.50 > 2.40
				},
			})
			code, lines, _ := runDocscheck(t, t.Context(), env, "--max-usd", "2.40", "--cards", "solo,platform,actions,security", "docs/page.md")
			if code != 2 || !strings.Contains(lines[0], "verifier-2") {
				t.Fatalf("exit=%d line1=%q", code, lines[0])
			}
			_, report, _ := readRunReport(t, lines[2])
			if len(report.Groups.ActOn) == 0 || len(report.Groups.NotVerified) == 0 || len(report.Groups.ActOn)+len(report.Groups.NotVerified) != 44 {
				t.Fatalf("expected split verified + unverified totalling 44, got %d/%d", len(report.Groups.ActOn), len(report.Groups.NotVerified))
			}
		})
	})

	t.Run("Check 7 email mismatch missing config and later session redaction", func(t *testing.T) {
		t.Run("config vs session mismatch", func(t *testing.T) {
			env := setupRunnerEnv(t, "alice+cfg@example.invalid")
			writeScenario(t, env, fakeClaudeScenario{
				Email: "bob+sess@example.invalid",
				Turns: []fakeClaudeTurn{{TotalCostUSD: 0.25, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:1"}}, Outcome: "reached the goal on paper", NoFindingsReason: "ok"})}},
			})
			code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "none", "docs/page.md")
			if code != 2 || !strings.HasPrefix(lines[0], "not verified:") {
				t.Fatalf("exit=%d line1=%q", code, lines[0])
			}
			assertNoEmailLeakInTree(t, filepath.Dir(lines[2]), "alice+cfg", "bob+sess", "example.invalid")
		})

		t.Run("missing claude json", func(t *testing.T) {
			env := setupRunnerEnv(t, "")
			writeScenario(t, env, fakeClaudeScenario{
				Email: "onlysess@example.invalid",
				Turns: []fakeClaudeTurn{{TotalCostUSD: 0.25, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:1"}}, Outcome: "reached the goal on paper", NoFindingsReason: "ok"})}},
			})
			code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "none", "docs/page.md")
			if code != 2 || !strings.HasPrefix(lines[0], "not verified:") {
				t.Fatalf("exit=%d line1=%q", code, lines[0])
			}
			assertNoEmailLeakInTree(t, filepath.Dir(lines[2]), "onlysess", "example.invalid")
		})

		t.Run("later verifier session introduces new mismatched email retroactively redacted", func(t *testing.T) {
			env := setupRunnerEnv(t, "alice@example.invalid")
			writeScenario(t, env, fakeClaudeScenario{
				Email: "alice@example.invalid",
				Turns: []fakeClaudeTurn{
					{
						TotalCostUSD:       0.25,
						ExtraTranscriptRaw: []string{`{"type":"user","message":{"role":"user","content":"note mentioning charlie@example.invalid"}}`},
						StructuredOutput:   marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}}, Outcome: "stopped", StoppedAt: "docs/page.md:2", Findings: []Finding{makeFinding("docs/page.md", 2, "T1 issue")}}),
					},
					{TotalCostUSD: 0.20, SessionEmail: "charlie@example.invalid", DynamicVerifier: &fakeDynamicVerifier{}},
				},
			})
			code, lines, _ := runDocscheck(t, t.Context(), env, "--cards", "none", "docs/page.md")
			if code != 2 || !strings.Contains(lines[0], "verifier-1") {
				t.Fatalf("exit=%d line1=%q", code, lines[0])
			}
			assertNoEmailLeakInTree(t, filepath.Dir(lines[2]), "alice", "charlie", "example.invalid")
		})
	})

	t.Run("context cancel during Turn 2 and during verifier", func(t *testing.T) {
		t.Run("cancel during Turn 2 skips verifier and releases lock", func(t *testing.T) {
			env := setupRunnerEnv(t, "user@example.invalid")
			readyFile := filepath.Join(t.TempDir(), "ready")
			writeScenario(t, env, fakeClaudeScenario{
				Email: "user@example.invalid",
				Turns: []fakeClaudeTurn{
					{TotalCostUSD: 0.30, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}}, Outcome: "stopped", StoppedAt: "docs/page.md:2", Findings: []Finding{makeFinding("docs/page.md", 2, "T1 preserved")}})},
					{ReadyFile: readyFile, HangSeconds: 30},
				},
			})

			ctx, cancel := context.WithCancel(t.Context())
			t.Cleanup(cancel)

			type runRes struct {
				code  int
				lines [3]string
			}
			ch := make(chan runRes, 1)
			go func() {
				code, lines, _ := runDocscheck(t, ctx, env, "--cards", "platform,actions", "docs/page.md")
				ch <- runRes{code: code, lines: lines}
			}()

			pgid := waitForPGID(t, readyFile, 5*time.Second)
			t.Cleanup(func() { killProcessGroupIfAlive(t, pgid) })
			cancel()

			var res runRes
			select {
			case res = <-ch:
			case <-time.After(5 * time.Second):
				t.Fatal("runDocscheck did not exit promptly after context cancel")
			}
			waitForGroupESRCH(t, pgid, time.Second)
			if res.code != 2 || !strings.HasPrefix(res.lines[0], "not verified:") {
				t.Fatalf("exit=%d line1=%q", res.code, res.lines[0])
			}
			_, report, _ := readRunReport(t, res.lines[2])
			if report.VerifierRan || len(report.Groups.NotVerified) != 1 || report.TotalCostUSD != 1.05 {
				t.Fatalf("unexpected interrupt state: VerifierRan=%v NotVerified=%d Cost=%.2f", report.VerifierRan, len(report.Groups.NotVerified), report.TotalCostUSD)
			}
			lock, err := AcquireLock(env.cacheDir)
			if err != nil {
				t.Fatalf("lock still held after cancel: %v", err)
			}
			_ = lock.Release()
		})

		t.Run("cancel during verifier kills group and charges cap", func(t *testing.T) {
			env := setupRunnerEnv(t, "user@example.invalid")
			readyFile := filepath.Join(t.TempDir(), "ready-v")
			writeScenario(t, env, fakeClaudeScenario{
				Email: "user@example.invalid",
				Turns: []fakeClaudeTurn{
					{TotalCostUSD: 0.30, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}}, Outcome: "stopped", StoppedAt: "docs/page.md:2", Findings: []Finding{makeFinding("docs/page.md", 2, "T1 preserved")}})},
					{ReadyFile: readyFile, HangSeconds: 30},
				},
			})

			ctx, cancel := context.WithCancel(t.Context())
			t.Cleanup(cancel)

			type runRes struct {
				code  int
				lines [3]string
			}
			ch := make(chan runRes, 1)
			go func() {
				code, lines, _ := runDocscheck(t, ctx, env, "--cards", "none", "docs/page.md")
				ch <- runRes{code: code, lines: lines}
			}()

			pgid := waitForPGID(t, readyFile, 5*time.Second)
			t.Cleanup(func() { killProcessGroupIfAlive(t, pgid) })
			cancel()

			var res runRes
			select {
			case res = <-ch:
			case <-time.After(5 * time.Second):
				t.Fatal("runDocscheck did not exit promptly after verifier cancel")
			}
			waitForGroupESRCH(t, pgid, time.Second)
			if res.code != 2 || !strings.HasPrefix(res.lines[0], "not verified:") {
				t.Fatalf("exit=%d line1=%q", res.code, res.lines[0])
			}
			_, report, _ := readRunReport(t, res.lines[2])
			if len(report.Groups.NotVerified) != 1 || report.TotalCostUSD != 1.30 {
				t.Fatalf("unexpected verifier interrupt state: NotVerified=%d Cost=%.2f", len(report.Groups.NotVerified), report.TotalCostUSD)
			}
		})

		t.Run("cancel right after Turn 1 finishes under cards none fails closed", func(t *testing.T) {
			cases := []struct {
				name      string
				turn      fakeClaudeTurn
				wantUnver int
			}{
				{
					name: "with_findings",
					turn: fakeClaudeTurn{
						TotalCostUSD: 0.30,
						StructuredOutput: marshalReviewerReply(t, ReviewerReply{
							Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}},
							Outcome:     "stopped",
							StoppedAt:   "docs/page.md:2",
							Findings:    []Finding{makeFinding("docs/page.md", 2, "T1 unverified")},
						}),
					},
					wantUnver: 1,
				},
				{
					name: "zero_findings",
					turn: fakeClaudeTurn{
						TotalCostUSD: 0.25,
						StructuredOutput: marshalReviewerReply(t, ReviewerReply{
							Walkthrough:      []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}},
							Outcome:          "reached the goal on paper",
							NoFindingsReason: "page looked complete",
						}),
					},
					wantUnver: 0,
				},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					env := setupRunnerEnv(t, "user@example.invalid")
					writeScenario(t, env, fakeClaudeScenario{
						Email: "user@example.invalid",
						Turns: []fakeClaudeTurn{tc.turn},
					})

					rEnv, err := prepareRunEnvironment(t.Context(), []string{"--out", env.outDir, "--cards", "none", "docs/page.md"}, env.repoDir)
					if err != nil {
						t.Fatalf("prepareRunEnvironment: %v", err)
					}
					defer func() { _ = rEnv.lock.Release() }()

					rc := newRunContext(rEnv)
					snapRoot, snapFiles, section15, err := prepareSnapshotAndLimits(t.Context(), rEnv.opts, rEnv.cacheDir)
					if err != nil {
						t.Fatalf("prepareSnapshotAndLimits: %v", err)
					}
					rc.snapRoot = snapRoot
					rc.snapFiles = snapFiles
					rc.section15 = section15

					runReviewerStage(t.Context(), rc)

					ctx, cancel := context.WithCancel(t.Context())
					cancel()
					runVerifierStage(ctx, rc)

					var outBuf, errBuf bytes.Buffer
					code := finishRun(ctx, rc, &outBuf, &errBuf)
					lines := strings.Split(strings.TrimSuffix(outBuf.String(), "\n"), "\n")
					if code != 2 || !strings.HasPrefix(lines[0], "not verified: stopped by signal before verifier") {
						t.Fatalf("exit=%d line1=%q, want 2 / not verified: stopped by signal before verifier", code, lines[0])
					}
					_, report, _ := readRunReport(t, lines[2])
					if report.Verified || report.VerifierRan || len(report.Groups.NotVerified) != tc.wantUnver {
						t.Fatalf("unexpected report: verified=%v verifierRan=%v notVerified=%d", report.Verified, report.VerifierRan, len(report.Groups.NotVerified))
					}
				})
			}
		})

		t.Run("non-signal Turn 2 failure plus cancel before verifier records both", func(t *testing.T) {
			env := setupRunnerEnv(t, "user@example.invalid")
			writeScenario(t, env, fakeClaudeScenario{
				Email: "user@example.invalid",
				Turns: []fakeClaudeTurn{
					{TotalCostUSD: 0.30, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}}, Outcome: "stopped", StoppedAt: "docs/page.md:2", Findings: []Finding{makeFinding("docs/page.md", 2, "T1 kept")}})},
					{TotalCostUSD: 0.40, Model: "claude-haiku-4-5", StructuredOutput: marshalReviewerReply(t, ReviewerReply{Outcome: "reached the goal on paper", NoFindingsReason: "none"})},
				},
			})

			rEnv, err := prepareRunEnvironment(t.Context(), []string{"--out", env.outDir, "--cards", "platform", "docs/page.md"}, env.repoDir)
			if err != nil {
				t.Fatalf("prepareRunEnvironment: %v", err)
			}
			defer func() { _ = rEnv.lock.Release() }()

			rc := newRunContext(rEnv)
			snapRoot, snapFiles, section15, err := prepareSnapshotAndLimits(t.Context(), rEnv.opts, rEnv.cacheDir)
			if err != nil {
				t.Fatalf("prepareSnapshotAndLimits: %v", err)
			}
			rc.snapRoot = snapRoot
			rc.snapFiles = snapFiles
			rc.section15 = section15

			runReviewerStage(t.Context(), rc)

			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			runVerifierStage(ctx, rc)

			var outBuf, errBuf bytes.Buffer
			code := finishRun(ctx, rc, &outBuf, &errBuf)
			lines := strings.Split(strings.TrimSuffix(outBuf.String(), "\n"), "\n")
			if code != 2 || !strings.Contains(lines[0], "reviewer-2-platform") || !strings.Contains(lines[0], "stopped by signal before verifier") {
				t.Fatalf("exit=%d line1=%q, want both reviewer-2-platform failure and verifier signal notice", code, lines[0])
			}
			_, report, _ := readRunReport(t, lines[2])
			if report.Verified || report.VerifierRan || len(report.Groups.NotVerified) != 1 {
				t.Fatalf("unexpected report: verified=%v verifierRan=%v notVerified=%d", report.Verified, report.VerifierRan, len(report.Groups.NotVerified))
			}
		})

		t.Run("cancel after verifier stage still fails closed in finishRun", func(t *testing.T) {
			env := setupRunnerEnv(t, "user@example.invalid")
			writeScenario(t, env, fakeClaudeScenario{
				Email: "user@example.invalid",
				Turns: []fakeClaudeTurn{
					{
						TotalCostUSD: 0.25,
						StructuredOutput: marshalReviewerReply(t, ReviewerReply{
							Walkthrough:      []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}},
							Outcome:          "reached the goal on paper",
							NoFindingsReason: "none",
						}),
					},
				},
			})

			rEnv, err := prepareRunEnvironment(t.Context(), []string{"--out", env.outDir, "--cards", "none", "docs/page.md"}, env.repoDir)
			if err != nil {
				t.Fatalf("prepareRunEnvironment: %v", err)
			}
			defer func() { _ = rEnv.lock.Release() }()

			rc := newRunContext(rEnv)
			snapRoot, snapFiles, section15, err := prepareSnapshotAndLimits(t.Context(), rEnv.opts, rEnv.cacheDir)
			if err != nil {
				t.Fatalf("prepareSnapshotAndLimits: %v", err)
			}
			rc.snapRoot = snapRoot
			rc.snapFiles = snapFiles
			rc.section15 = section15

			runReviewerStage(t.Context(), rc)
			runVerifierStage(t.Context(), rc)

			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			var outBuf, errBuf bytes.Buffer
			code := finishRun(ctx, rc, &outBuf, &errBuf)
			lines := strings.Split(strings.TrimSuffix(outBuf.String(), "\n"), "\n")
			if code != 2 || !strings.HasPrefix(lines[0], "not verified: stopped by signal") {
				t.Fatalf("exit=%d line1=%q, want 2 / not verified: stopped by signal", code, lines[0])
			}
		})

		t.Run("post-wait cancel on failing turn preserves failure and signal notice", func(t *testing.T) {
			t.Run("reviewer check failure plus post-wait cancel keeps stopped by signal before verifier", func(t *testing.T) {
				env := setupRunnerEnv(t, "user@example.invalid")
				writeScenario(t, env, fakeClaudeScenario{
					Email: "user@example.invalid",
					Turns: []fakeClaudeTurn{
						{
							TotalCostUSD: 0.30,
							StructuredOutput: marshalReviewerReply(t, ReviewerReply{
								Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}},
								Outcome:     "stopped",
								StoppedAt:   "docs/page.md:2",
								Findings:    []Finding{makeFinding("docs/page.md", 2, "T1 kept")},
							}),
						},
					},
				})

				rEnv, err := prepareRunEnvironment(t.Context(), []string{"--out", env.outDir, "--cards", "none", "docs/page.md"}, env.repoDir)
				if err != nil {
					t.Fatalf("prepareRunEnvironment: %v", err)
				}
				defer func() { _ = rEnv.lock.Release() }()

				rc := newRunContext(rEnv)
				snapRoot, snapFiles, section15, err := prepareSnapshotAndLimits(t.Context(), rEnv.opts, rEnv.cacheDir)
				if err != nil {
					t.Fatalf("prepareSnapshotAndLimits: %v", err)
				}
				rc.snapRoot = snapRoot
				rc.snapFiles = snapFiles
				rc.section15 = section15

				runReviewerStage(t.Context(), rc)

				out := buildTurnOutcome(
					turnRequest{label: "reviewer-2-platform", role: "reviewer", turn: 2, lens: "platform"},
					LaunchResult{ExitCode: 0, Signalled: false},
					TurnVerification{
						Passed: false,
						Checks: []CheckResult{{Check: "2 model and effort", Pass: false, Detail: "model mismatch"}},
					},
					LaterTurnCapUSD,
					"",
					nil,
					true,
				)
				if !out.signalled || out.signalInFailure {
					t.Fatalf("unexpected outcome flags: signalled=%v signalInFailure=%v", out.signalled, out.signalInFailure)
				}
				if out.signalled {
					rc.interrupted = true
				}
				if out.signalInFailure {
					rc.signalRecorded = true
				}
				rc.turns = append(rc.turns, out.report)
				recordReviewerTurnFailure(rc, out.report.Label, out.report.Failure, nil)

				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				runVerifierStage(ctx, rc)

				var outBuf, errBuf bytes.Buffer
				code := finishRun(ctx, rc, &outBuf, &errBuf)
				lines := strings.Split(strings.TrimSuffix(outBuf.String(), "\n"), "\n")
				if code != 2 || !strings.Contains(lines[0], "2 model and effort") || !strings.Contains(lines[0], "stopped by signal before verifier") {
					t.Fatalf("exit=%d line1=%q, want both check failure and stopped by signal before verifier", code, lines[0])
				}
			})

			t.Run("executeTurn validation failure cancelling ctx plus failVerifierBatch keeps both", func(t *testing.T) {
				env := setupRunnerEnv(t, "user@example.invalid")
				writeScenario(t, env, fakeClaudeScenario{
					Email: "user@example.invalid",
					Turns: []fakeClaudeTurn{
						{
							TotalCostUSD: 0.30,
							StructuredOutput: marshalReviewerReply(t, ReviewerReply{
								Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}},
								Outcome:     "stopped",
								StoppedAt:   "docs/page.md:2",
								Findings:    []Finding{makeFinding("docs/page.md", 2, "T1 kept")},
							}),
						},
						{
							TotalCostUSD:     0.20,
							StructuredOutput: jsontext.Value(`{"verdicts":[]}`),
						},
					},
				})

				rEnv, err := prepareRunEnvironment(t.Context(), []string{"--out", env.outDir, "--cards", "none", "docs/page.md"}, env.repoDir)
				if err != nil {
					t.Fatalf("prepareRunEnvironment: %v", err)
				}
				defer func() { _ = rEnv.lock.Release() }()

				rc := newRunContext(rEnv)
				snapRoot, snapFiles, section15, err := prepareSnapshotAndLimits(t.Context(), rEnv.opts, rEnv.cacheDir)
				if err != nil {
					t.Fatalf("prepareSnapshotAndLimits: %v", err)
				}
				rc.snapRoot = snapRoot
				rc.snapFiles = snapFiles
				rc.section15 = section15

				runReviewerStage(t.Context(), rc)

				blinded := BuildVerifierBatches(rc.passedFindings, rc.snapFiles, 42)
				rc.verifierRan = true
				rc.verifierSeed = blinded.Seed
				rc.canonToBlind = blinded.CanonToBlind

				ctx, cancel := context.WithCancel(t.Context())
				out := executeTurn(ctx, rc, turnRequest{
					label: "verifier-1",
					role:  "verifier",
					turn:  1,
					dir:   filepath.Join(rc.env.runDir, "sessions", "verifier-1"),
					spec: TurnSpec{
						SnapRoot:     rc.snapRoot,
						SessionID:    "11111111-1111-4111-8111-111111111111",
						SystemPrompt: VerifierSystemPrompt(),
						Stdin:        VerifierBatchStdin(rc.env.opts.Page, rc.env.opts.Goal, rc.section15, blinded.Batches[0]),
						JSONSchema:   VerifierJSONSchema(),
						CapUSD:       VerifierCapUSD,
						Timeout:      DefaultTurnTimeout,
					},
					validate: func([]byte) ([]byte, error) {
						cancel()
						return nil, errors.New("bad verifier payload")
					},
				})
				if !out.signalled || out.signalInFailure || out.passed {
					t.Fatalf("unexpected executeTurn outcome: passed=%v signalled=%v signalInFailure=%v", out.passed, out.signalled, out.signalInFailure)
				}

				failVerifierBatch(rc, out, blinded, 0, "verifier-1")
				var outBuf, errBuf bytes.Buffer
				code := finishRun(ctx, rc, &outBuf, &errBuf)
				lines := strings.Split(strings.TrimSuffix(outBuf.String(), "\n"), "\n")
				if code != 2 || !strings.Contains(lines[0], "bad verifier payload") || !strings.Contains(lines[0], "stopped by signal") {
					t.Fatalf("exit=%d line1=%q, want both bad verifier payload and stopped by signal", code, lines[0])
				}
			})

			t.Run("RemapVerdicts failure after post-wait cancel keeps stopped by signal", func(t *testing.T) {
				env := setupRunnerEnv(t, "user@example.invalid")
				writeScenario(t, env, fakeClaudeScenario{
					Email: "user@example.invalid",
					Turns: []fakeClaudeTurn{
						{
							TotalCostUSD: 0.30,
							StructuredOutput: marshalReviewerReply(t, ReviewerReply{
								Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:2"}},
								Outcome:     "stopped",
								StoppedAt:   "docs/page.md:2",
								Findings:    []Finding{makeFinding("docs/page.md", 2, "T1 kept")},
							}),
						},
					},
				})

				rEnv, err := prepareRunEnvironment(t.Context(), []string{"--out", env.outDir, "--cards", "none", "docs/page.md"}, env.repoDir)
				if err != nil {
					t.Fatalf("prepareRunEnvironment: %v", err)
				}
				defer func() { _ = rEnv.lock.Release() }()

				rc := newRunContext(rEnv)
				snapRoot, snapFiles, section15, err := prepareSnapshotAndLimits(t.Context(), rEnv.opts, rEnv.cacheDir)
				if err != nil {
					t.Fatalf("prepareSnapshotAndLimits: %v", err)
				}
				rc.snapRoot = snapRoot
				rc.snapFiles = snapFiles
				rc.section15 = section15

				runReviewerStage(t.Context(), rc)
				blinded := BuildVerifierBatches(rc.passedFindings, rc.snapFiles, 42)
				rc.verifierRan = true
				rc.verifierSeed = blinded.Seed
				rc.canonToBlind = blinded.CanonToBlind

				out := buildTurnOutcome(
					turnRequest{label: "verifier-1", role: "verifier", turn: 1},
					LaunchResult{ExitCode: 0, Signalled: false},
					TurnVerification{Passed: true, KnownCost: true},
					0.20,
					"",
					nil,
					true,
				)
				out.report.Status = "failed"
				out.report.Failure = "unknown blinded ID"
				failVerifierBatch(rc, out, blinded, 0, "verifier-1")

				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				var outBuf, errBuf bytes.Buffer
				code := finishRun(ctx, rc, &outBuf, &errBuf)
				lines := strings.Split(strings.TrimSuffix(outBuf.String(), "\n"), "\n")
				if code != 2 || !strings.Contains(lines[0], "unknown blinded ID") || !strings.Contains(lines[0], "stopped by signal") {
					t.Fatalf("exit=%d line1=%q, want both remap error and stopped by signal", code, lines[0])
				}
			})
		})
	})
}

func TestRunner_DirtyTreeWarningOnStderr(t *testing.T) {
	env := setupRunnerEnv(t, "user@example.invalid")
	writeFileTest(t, filepath.Join(env.repoDir, "docs", "other.md"), "dirty modification\n")
	writeScenario(t, env, fakeClaudeScenario{
		Email: "user@example.invalid",
		Turns: []fakeClaudeTurn{
			{TotalCostUSD: 0.20, StructuredOutput: marshalReviewerReply(t, ReviewerReply{Walkthrough: []WalkthroughStep{{Step: 1, Action: "r", Where: "docs/page.md:1"}}, Outcome: "reached the goal on paper", NoFindingsReason: "clean"})},
		},
	})

	code, lines, errStr := runDocscheck(t, t.Context(), env, "--cards", "none", "docs/page.md")
	if code != 0 || lines[0] != "verified" || !strings.Contains(errStr, "uncommitted changes") {
		t.Fatalf("exit=%d line1=%q stderr=%q", code, lines[0], errStr)
	}
	_, report, md := readRunReport(t, lines[2])
	if !report.DirtyTracked || !strings.Contains(md, "Dirty tree:") {
		t.Fatalf("expected dirty-tree note recorded in run.json and findings.md")
	}
}

func TestRunner_UsageErrorsExit1(t *testing.T) {
	t.Run("bad flag via runMain directly", func(t *testing.T) {
		var outBuf, errBuf bytes.Buffer
		code := runMain([]string{"--unknown-flag", "docs/page.md"}, &outBuf, &errBuf)
		if code != 1 || outBuf.Len() != 0 || errBuf.Len() == 0 {
			t.Fatalf("code=%d out=%q err=%q, want 1 / empty / non-empty", code, outBuf.String(), errBuf.String())
		}
	})

	t.Run("uncommitted page via runMain with Chdir writes no run folder", func(t *testing.T) {
		env := setupRunnerEnv(t, "user@example.invalid")
		writeScenario(t, env, fakeClaudeScenario{Email: "user@example.invalid"})
		writeFileTest(t, filepath.Join(env.repoDir, "docs", "page.md"), "uncommitted edit\n")
		t.Chdir(env.repoDir)

		var outBuf, errBuf bytes.Buffer
		code := runMain([]string{"--out", env.outDir, "docs/page.md"}, &outBuf, &errBuf)
		if code != 1 || outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "commit the page first") {
			t.Fatalf("code=%d out=%q err=%q", code, outBuf.String(), errBuf.String())
		}
		if entries, _ := os.ReadDir(env.outDir); len(entries) != 0 {
			t.Fatalf("expected no run folder created on exit 1, found %v", entries)
		}
	})

	t.Run("lock held writes no run folder and exits 1", func(t *testing.T) {
		env := setupRunnerEnv(t, "user@example.invalid")
		writeScenario(t, env, fakeClaudeScenario{Email: "user@example.invalid"})
		lock, err := AcquireLock(env.cacheDir)
		if err != nil {
			t.Fatalf("AcquireLock: %v", err)
		}
		t.Cleanup(func() { _ = lock.Release() })

		var outBuf, errBuf bytes.Buffer
		code := runWithContext(t.Context(), []string{"--out", env.outDir, "docs/page.md"}, env.repoDir, &outBuf, &errBuf)
		if code != 1 || outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "holds lock") {
			t.Fatalf("code=%d out=%q err=%q", code, outBuf.String(), errBuf.String())
		}
		if entries, _ := os.ReadDir(env.outDir); len(entries) != 0 {
			t.Fatalf("expected no run folder created when lock held, found %v", entries)
		}
	})

	t.Run("missing claude on PATH writes no run folder and exits 1", func(t *testing.T) {
		env := setupRunnerEnv(t, "user@example.invalid")
		installOnlyGitOnPATH(t)

		var outBuf, errBuf bytes.Buffer
		code := runWithContext(t.Context(), []string{"--out", env.outDir, "docs/page.md"}, env.repoDir, &outBuf, &errBuf)
		if code != 1 || outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "claude") {
			t.Fatalf("code=%d out=%q err=%q", code, outBuf.String(), errBuf.String())
		}
		if entries, _ := os.ReadDir(env.outDir); len(entries) != 0 {
			t.Fatalf("expected no run folder created when claude missing, found %v", entries)
		}
	})

	t.Run("newUUIDv4 produces valid RFC 4122 v4 UUIDs", func(t *testing.T) {
		id1, err := newUUIDv4()
		if err != nil {
			t.Fatalf("newUUIDv4: %v", err)
		}
		id2, err := newUUIDv4()
		if err != nil {
			t.Fatalf("newUUIDv4: %v", err)
		}
		pat := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
		if !pat.MatchString(id1) || id1 == id2 {
			t.Fatalf("invalid or duplicate UUIDs: %q, %q", id1, id2)
		}
	})
}
