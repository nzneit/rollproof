package main

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func validReviewerReplyJSON() string {
	return `{
  "walkthrough": [
    {"step": 1, "action": "Read overview", "where": "docs/page.md:1"}
  ],
  "outcome": "reached the goal on paper",
  "stopped_at": "",
  "findings": [
    {
      "file": "docs/page.md",
      "line": 3,
      "quote": "Run the setup command before continuing",
      "problem": "unclear",
      "claim": "The page does not state which command to run",
      "evidence": [{"file": "docs/other.md", "line": 2}],
      "severity": "friction",
      "ask": "Name the exact command to run"
    }
  ],
  "also_raises": [],
  "no_findings_reason": ""
}`
}

func mustReplace(t *testing.T, src, oldVal, newVal string) string {
	t.Helper()
	if !strings.Contains(src, oldVal) {
		t.Fatalf("test fixture bug: %q not found in source JSON", oldVal)
	}
	return strings.Replace(src, oldVal, newVal, 1)
}

func TestDecodeReviewerReply_StrictJSON(t *testing.T) {
	t.Run("accepts valid baseline and blank quotes", func(t *testing.T) {
		got, err := DecodeReviewerReply([]byte(validReviewerReplyJSON()), 1, nil)
		if err != nil {
			t.Fatalf("unexpected error on valid reply: %v", err)
		}
		if got.Outcome != "reached the goal on paper" || len(got.Findings) != 1 || len(got.Walkthrough) != 1 {
			t.Fatalf("unexpected decoded reply: %+v", got)
		}

		for _, q := range []string{"", "   "} {
			withQuote := mustReplace(t, validReviewerReplyJSON(), `"Run the setup command before continuing"`, `"`+q+`"`)
			gotQ, err := DecodeReviewerReply([]byte(withQuote), 1, nil)
			if err != nil {
				t.Fatalf("quote %q should be accepted by Check 1 (handled by quote rule): %v", q, err)
			}
			if gotQ.Findings[0].Quote != q {
				t.Fatalf("quote = %q, want %q", gotQ.Findings[0].Quote, q)
			}
		}
	})

	cases := []struct {
		name string
		turn int
		raw  string
	}{
		{name: "null root", turn: 1, raw: `null`},
		{name: "array root", turn: 1, raw: `[]`},
		{name: "empty input", turn: 1, raw: ``},
		{name: "trailing token", turn: 1, raw: validReviewerReplyJSON() + `{}`},
		{name: "unknown root field", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"no_findings_reason": ""`, `"no_findings_reason": "", "extra": 1`)},
		{name: "unknown walkthrough field", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"where": "docs/page.md:1"`, `"where": "docs/page.md:1", "extra": true`)},
		{name: "unknown finding field", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"ask": "Name the exact command to run"`, `"ask": "Name the exact command to run", "kind": "gap"`)},
		{name: "unknown evidence field", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"line": 2`, `"line": 2, "note": "x"`)},
		{name: "wrong-case Outcome", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"outcome":`, `"Outcome":`)},
		{name: "wrong-case Finding File", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"file": "docs/page.md"`, `"File": "docs/page.md"`)},
		{name: "duplicate root key", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"outcome": "reached the goal on paper",`, `"outcome": "reached the goal on paper", "outcome": "stopped",`)},
		{name: "duplicate finding key", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"line": 3,`, `"line": 3, "line": 4,`)},
		{name: "missing line", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"line": 3,`, ``)},
		{name: "missing stopped_at", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"stopped_at": "",`, ``)},
		{name: "missing no_findings_reason", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `,`+"\n"+`  "no_findings_reason": ""`, ``)},
		{name: "missing walkthrough step", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"step": 1, `, ``)},
		{name: "missing quote", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"quote": "Run the setup command before continuing",`, ``)},
		{name: "null outcome", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"reached the goal on paper"`, `null`)},
		{name: "null stopped_at", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"stopped_at": ""`, `"stopped_at": null`)},
		{name: "null no_findings_reason", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"no_findings_reason": ""`, `"no_findings_reason": null`)},
		{name: "null quote", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"Run the setup command before continuing"`, `null`)},
		{name: "null walkthrough step", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"step": 1`, `"step": null`)},
		{name: "null finding line", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"line": 3`, `"line": null`)},
		{name: "fractional line", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"line": 3`, `"line": 3.5`)},
		{name: "fractional step", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"step": 1`, `"step": 1.0`)},
		{name: "null walkthrough slice", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"walkthrough": [`+"\n"+`    {"step": 1, "action": "Read overview", "where": "docs/page.md:1"}`+"\n"+`  ]`, `"walkthrough": null`)},
		{name: "omitted walkthrough on turn 2", turn: 2, raw: mustReplace(t, validReviewerReplyJSON(), `"walkthrough": [`+"\n"+`    {"step": 1, "action": "Read overview", "where": "docs/page.md:1"}`+"\n"+`  ],`+"\n", ``)},
		{name: "null walkthrough on turn 2", turn: 2, raw: mustReplace(t, validReviewerReplyJSON(), `"walkthrough": [`+"\n"+`    {"step": 1, "action": "Read overview", "where": "docs/page.md:1"}`+"\n"+`  ]`, `"walkthrough": null`)},
		{name: "null findings slice", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"findings": [`+"\n"+`    {`+"\n"+`      "file": "docs/page.md",`+"\n"+`      "line": 3,`+"\n"+`      "quote": "Run the setup command before continuing",`+"\n"+`      "problem": "unclear",`+"\n"+`      "claim": "The page does not state which command to run",`+"\n"+`      "evidence": [{"file": "docs/other.md", "line": 2}],`+"\n"+`      "severity": "friction",`+"\n"+`      "ask": "Name the exact command to run"`+"\n"+`    }`+"\n"+`  ]`, `"findings": null`)},
		{name: "omitted also_raises", turn: 2, raw: mustReplace(t, validReviewerReplyJSON(), `"also_raises": [],`+"\n", ``)},
		{name: "null also_raises", turn: 2, raw: mustReplace(t, validReviewerReplyJSON(), `"also_raises": []`, `"also_raises": null`)},
		{name: "omitted evidence", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"evidence": [{"file": "docs/other.md", "line": 2}],`+"\n", ``)},
		{name: "null evidence", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `[{"file": "docs/other.md", "line": 2}]`, `null`)},
		{name: "null element in walkthrough", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `{"step": 1, "action": "Read overview", "where": "docs/page.md:1"}`, `null`)},
		{name: "null element in findings", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `{`+"\n"+`      "file": "docs/page.md",`+"\n"+`      "line": 3,`+"\n"+`      "quote": "Run the setup command before continuing",`+"\n"+`      "problem": "unclear",`+"\n"+`      "claim": "The page does not state which command to run",`+"\n"+`      "evidence": [{"file": "docs/other.md", "line": 2}],`+"\n"+`      "severity": "friction",`+"\n"+`      "ask": "Name the exact command to run"`+"\n"+`    }`, `null`)},
		{name: "null element in also_raises", turn: 2, raw: mustReplace(t, validReviewerReplyJSON(), `"also_raises": []`, `"also_raises": [null]`)},
		{name: "null element in evidence", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `{"file": "docs/other.md", "line": 2}`, `null`)},
		{name: "whitespace stopped_at when stopped", turn: 1, raw: mustReplace(t, mustReplace(t, validReviewerReplyJSON(), `"reached the goal on paper"`, `"stopped"`), `"stopped_at": ""`, `"stopped_at": "   "`)},
		{name: "whitespace no_findings_reason when empty findings", turn: 1, raw: `{
  "walkthrough": [{"step": 1, "action": "Read", "where": "docs/page.md:1"}],
  "outcome": "reached the goal on paper",
  "stopped_at": "",
  "findings": [],
  "also_raises": [],
  "no_findings_reason": " \t\n "
}`},
		{name: "whitespace finding file", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"file": "docs/page.md"`, `"file": "   "`)},
		{name: "whitespace finding claim", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"The page does not state which command to run"`, `" \t "`)},
		{name: "whitespace finding ask", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"Name the exact command to run"`, `"   "`)},
		{name: "whitespace walkthrough action", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"Read overview"`, `"   "`)},
		{name: "whitespace walkthrough where", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"docs/page.md:1"`, `" \n "`)},
		{name: "whitespace evidence file", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"docs/other.md"`, `"   "`)},
		{name: "evidence line less than 1", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"line": 2`, `"line": 0`)},
		{name: "finding line less than 1", turn: 1, raw: mustReplace(t, validReviewerReplyJSON(), `"line": 3`, `"line": 0`)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeReviewerReply([]byte(tc.raw), tc.turn, map[string]struct{}{"f1": {}}); err == nil {
				t.Fatalf("expected error for case %q, got nil", tc.name)
			}
		})
	}
}

func TestDecodeReviewerReply_TurnConstraints(t *testing.T) {
	makeFinding := func(i int, problem, severity string) Finding {
		return Finding{
			File:     "docs/page.md",
			Line:     i + 1,
			Quote:    "Example quoted text from page",
			Problem:  problem,
			Claim:    "Claim text",
			Evidence: []FileLine{},
			Severity: severity,
			Ask:      "Fix this",
		}
	}
	encodeReply := func(t *testing.T, r ReviewerReply) []byte {
		t.Helper()
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatalf("marshal test reply: %v", err)
		}
		return b
	}
	baseReply := func(nFindings int) ReviewerReply {
		findings := make([]Finding, nFindings)
		for i := range nFindings {
			findings[i] = makeFinding(i, "unclear", "friction")
		}
		noReason := ""
		if nFindings == 0 {
			noReason = "Nothing else to add"
		}
		return ReviewerReply{
			Walkthrough:      []WalkthroughStep{{Step: 1, Action: "Read", Where: "docs/page.md:1"}},
			Outcome:          "reached the goal on paper",
			StoppedAt:        "",
			Findings:         findings,
			AlsoRaises:       []string{},
			NoFindingsReason: noReason,
		}
	}

	if _, err := DecodeReviewerReply(encodeReply(t, baseReply(1)), 0, nil); err == nil {
		t.Fatal("expected error for turn 0")
	}

	// Turn 1: empty walkthrough fails, non-empty also_raises fails, 15 passes, 16 fails.
	rEmptyWalk := baseReply(1)
	rEmptyWalk.Walkthrough = []WalkthroughStep{}
	if _, err := DecodeReviewerReply(encodeReply(t, rEmptyWalk), 1, nil); err == nil {
		t.Fatal("turn 1 with empty walkthrough should fail")
	}
	if _, err := DecodeReviewerReply(encodeReply(t, rEmptyWalk), 2, nil); err != nil {
		t.Fatalf("turn 2 with empty walkthrough should pass: %v", err)
	}

	rAlsoOn1 := baseReply(1)
	rAlsoOn1.AlsoRaises = []string{"f1"}
	if _, err := DecodeReviewerReply(encodeReply(t, rAlsoOn1), 1, map[string]struct{}{"f1": {}}); err == nil {
		t.Fatal("turn 1 with non-empty also_raises should fail")
	}

	if _, err := DecodeReviewerReply(encodeReply(t, baseReply(15)), 1, nil); err != nil {
		t.Fatalf("turn 1 with 15 findings should pass: %v", err)
	}
	if _, err := DecodeReviewerReply(encodeReply(t, baseReply(16)), 1, nil); err == nil {
		t.Fatal("turn 1 with 16 findings should fail")
	}

	// Turn 2+: 8 passes, 9 fails, also_raises uniqueness and membership.
	if _, err := DecodeReviewerReply(encodeReply(t, baseReply(8)), 2, nil); err != nil {
		t.Fatalf("turn 2 with 8 findings should pass: %v", err)
	}
	if _, err := DecodeReviewerReply(encodeReply(t, baseReply(9)), 2, nil); err == nil {
		t.Fatal("turn 2 with 9 findings should fail")
	}

	allowed := map[string]struct{}{"f1": {}, "f2": {}}
	rAlsoValid := baseReply(0)
	rAlsoValid.Walkthrough = []WalkthroughStep{}
	rAlsoValid.AlsoRaises = []string{"f1", "f2"}
	if _, err := DecodeReviewerReply(encodeReply(t, rAlsoValid), 2, allowed); err != nil {
		t.Fatalf("turn 2 with valid also_raises should pass: %v", err)
	}

	rAlsoDup := baseReply(0)
	rAlsoDup.AlsoRaises = []string{"f1", "f1"}
	if _, err := DecodeReviewerReply(encodeReply(t, rAlsoDup), 2, allowed); err == nil {
		t.Fatal("duplicate ID in also_raises should fail")
	}

	rAlsoUnknown := baseReply(0)
	rAlsoUnknown.AlsoRaises = []string{"f99"}
	if _, err := DecodeReviewerReply(encodeReply(t, rAlsoUnknown), 2, allowed); err == nil {
		t.Fatal("unknown ID in also_raises should fail")
	}

	// Outcome vs stopped_at.
	rGoalNonEmpty := baseReply(1)
	rGoalNonEmpty.StoppedAt = "step 2"
	if _, err := DecodeReviewerReply(encodeReply(t, rGoalNonEmpty), 1, nil); err == nil {
		t.Fatal("reached the goal on paper with non-empty stopped_at should fail")
	}
	for _, out := range []string{"stopped", "gave up"} {
		rStopped := baseReply(1)
		rStopped.Outcome = out
		rStopped.StoppedAt = "step 2"
		if _, err := DecodeReviewerReply(encodeReply(t, rStopped), 1, nil); err != nil {
			t.Fatalf("outcome %q with non-empty stopped_at should pass: %v", out, err)
		}
		rStopped.StoppedAt = ""
		if _, err := DecodeReviewerReply(encodeReply(t, rStopped), 1, nil); err == nil {
			t.Fatalf("outcome %q with empty stopped_at should fail", out)
		}
	}
	rBadOutcome := baseReply(1)
	rBadOutcome.Outcome = "completed"
	if _, err := DecodeReviewerReply(encodeReply(t, rBadOutcome), 1, nil); err == nil {
		t.Fatal("invalid outcome enum should fail")
	}

	// Findings vs no_findings_reason.
	rEmptyNoReason := baseReply(0)
	rEmptyNoReason.NoFindingsReason = ""
	if _, err := DecodeReviewerReply(encodeReply(t, rEmptyNoReason), 1, nil); err == nil {
		t.Fatal("empty findings with empty no_findings_reason should fail")
	}
	rFindingsWithReason := baseReply(1)
	rFindingsWithReason.NoFindingsReason = "should be empty"
	if _, err := DecodeReviewerReply(encodeReply(t, rFindingsWithReason), 1, nil); err == nil {
		t.Fatal("non-empty findings with non-empty no_findings_reason should fail")
	}

	// Problem and severity enums.
	for _, p := range []string{"missing", "unclear", "wrong", "contradicts", "blocks my situation"} {
		r := baseReply(1)
		r.Findings[0].Problem = p
		if _, err := DecodeReviewerReply(encodeReply(t, r), 1, nil); err != nil {
			t.Fatalf("problem %q should pass: %v", p, err)
		}
	}
	rBadProb := baseReply(1)
	rBadProb.Findings[0].Problem = "typo"
	if _, err := DecodeReviewerReply(encodeReply(t, rBadProb), 1, nil); err == nil {
		t.Fatal("invalid problem enum should fail")
	}

	for _, sev := range []string{"blocker", "risky guess", "friction", "polish"} {
		r := baseReply(1)
		r.Findings[0].Severity = sev
		if _, err := DecodeReviewerReply(encodeReply(t, r), 1, nil); err != nil {
			t.Fatalf("severity %q should pass: %v", sev, err)
		}
	}
	rBadSev := baseReply(1)
	rBadSev.Findings[0].Severity = "critical"
	if _, err := DecodeReviewerReply(encodeReply(t, rBadSev), 1, nil); err == nil {
		t.Fatal("invalid severity enum should fail")
	}
}

func makeVerifierTestSnapshot(t *testing.T) (string, *SnapshotFiles) {
	t.Helper()
	root := t.TempDir()
	docsDir := filepath.Join(root, "docs")
	if err := os.MkdirAll(docsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "page.md"), []byte("line1\nline2\nline3\nline4\nline5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "other.md"), []byte("other1\nother2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "bin.dat"), []byte{0x01, 0x00, 0x02}, 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := OpenSnapshotFiles(root)
	if err != nil {
		t.Fatalf("OpenSnapshotFiles: %v", err)
	}
	return root, files
}

func TestDecodeVerifierReply_StrictAndBidirectional(t *testing.T) {
	snapRoot, files := makeVerifierTestSnapshot(t)

	validSingle := `{
  "verdicts": [
    {
      "id": "v-1",
      "truth": "true",
      "truth_evidence": [{"file": "docs/page.md", "line": 2}],
      "useful": true,
      "not_useful_reason": "none",
      "same_as": null
    }
  ]
}`

	t.Run("rejects nil files and structural violations", func(t *testing.T) {
		if _, err := DecodeVerifierReply([]byte(validSingle), []string{"v-1"}, nil, nil); err == nil {
			t.Fatal("expected error when files is nil")
		}
		if _, err := DecodeVerifierReply([]byte(validSingle), []string{}, nil, files); err == nil {
			t.Fatal("expected error when batchOrder is empty")
		}

		badCases := []struct {
			name string
			raw  string
		}{
			{name: "bare array", raw: `[{"id":"v-1","truth":"true","truth_evidence":[{"file":"docs/page.md","line":1}],"useful":true,"not_useful_reason":"none","same_as":null}]`},
			{name: "null root", raw: `null`},
			{name: "unknown root field", raw: mustReplace(t, validSingle, `"verdicts":`, `"extra":1,"verdicts":`)},
			{name: "unknown verdict field", raw: mustReplace(t, validSingle, `"same_as": null`, `"same_as": null, "extra": 1`)},
			{name: "unknown truth_evidence field", raw: mustReplace(t, validSingle, `"line": 2`, `"line": 2, "x": 1`)},
			{name: "wrong-case Verdicts", raw: mustReplace(t, validSingle, `"verdicts":`, `"Verdicts":`)},
			{name: "wrong-case ID", raw: mustReplace(t, validSingle, `"id":`, `"ID":`)},
			{name: "duplicate root key", raw: `{"verdicts": [], "verdicts": []}`},
			{name: "duplicate verdict key", raw: mustReplace(t, validSingle, `"truth": "true",`, `"truth": "true", "truth": "false",`)},
			{name: "verdicts null", raw: `{"verdicts": null}`},
			{name: "verdicts omitted", raw: `{}`},
			{name: "null verdict element", raw: `{"verdicts": [null]}`},
			{name: "omitted same_as", raw: mustReplace(t, validSingle, `,`+"\n"+`      "same_as": null`, ``)},
			{name: "numeric same_as", raw: mustReplace(t, validSingle, `"same_as": null`, `"same_as": 123`)},
			{name: "boolean same_as", raw: mustReplace(t, validSingle, `"same_as": null`, `"same_as": true`)},
			{name: "omitted useful", raw: mustReplace(t, validSingle, `"useful": true,`+"\n", ``)},
			{name: "null useful", raw: mustReplace(t, validSingle, `"useful": true`, `"useful": null`)},
			{name: "null truth_evidence on unverifiable", raw: `{"verdicts":[{"id":"v-1","truth":"unverifiable","truth_evidence":null,"useful":false,"not_useful_reason":"unverifiable","same_as":null}]}`},
			{name: "omitted truth_evidence on unverifiable", raw: `{"verdicts":[{"id":"v-1","truth":"unverifiable","useful":false,"not_useful_reason":"unverifiable","same_as":null}]}`},
			{name: "null truth_evidence element", raw: mustReplace(t, validSingle, `{"file": "docs/page.md", "line": 2}`, `null`)},
		}
		for _, tc := range badCases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := DecodeVerifierReply([]byte(tc.raw), []string{"v-1"}, nil, files); err == nil {
					t.Fatalf("expected error for %q, got nil", tc.name)
				}
			})
		}
	})

	t.Run("batch coverage missing extra duplicate", func(t *testing.T) {
		if _, err := DecodeVerifierReply([]byte(validSingle), []string{""}, nil, files); err == nil {
			t.Fatal("empty batchOrder ID should fail")
		}
		if _, err := DecodeVerifierReply([]byte(validSingle), []string{"v-1", "v-1"}, nil, files); err == nil {
			t.Fatal("duplicate batchOrder ID should fail")
		}
		if _, err := DecodeVerifierReply([]byte(`{"verdicts":[]}`), []string{"v-1"}, nil, files); err == nil {
			t.Fatal("missing verdict should fail")
		}
		extra := `{"verdicts":[
			{"id":"v-1","truth":"true","truth_evidence":[{"file":"docs/page.md","line":1}],"useful":true,"not_useful_reason":"none","same_as":null},
			{"id":"v-2","truth":"true","truth_evidence":[{"file":"docs/page.md","line":1}],"useful":true,"not_useful_reason":"none","same_as":null}
		]}`
		if _, err := DecodeVerifierReply([]byte(extra), []string{"v-1"}, nil, files); err == nil {
			t.Fatal("extra verdict should fail")
		}
		wrongID := mustReplace(t, validSingle, `"v-1"`, `"v-99"`)
		if _, err := DecodeVerifierReply([]byte(wrongID), []string{"v-1"}, nil, files); err == nil {
			t.Fatal("unexpected verdict id should fail")
		}
		dup := `{"verdicts":[
			{"id":"v-1","truth":"true","truth_evidence":[{"file":"docs/page.md","line":1}],"useful":true,"not_useful_reason":"none","same_as":null},
			{"id":"v-1","truth":"true","truth_evidence":[{"file":"docs/page.md","line":1}],"useful":true,"not_useful_reason":"none","same_as":null}
		]}`
		if _, err := DecodeVerifierReply([]byte(dup), []string{"v-1", "v-2"}, nil, files); err == nil {
			t.Fatal("duplicate verdict id should fail")
		}
	})

	t.Run("bidirectional truth and usefulness matrix", func(t *testing.T) {
		allReasons := []string{
			"none", "generic advice", "out of scope", "limit already stated",
			"style only", "setup artifact", "false", "unverifiable",
		}
		allowed := map[string]map[bool]map[string]bool{
			"true": {
				true:  {"none": true},
				false: {"generic advice": true, "out of scope": true, "limit already stated": true, "style only": true},
			},
			"false": {
				false: {"false": true},
			},
			"unverifiable": {
				false: {"unverifiable": true, "setup artifact": true},
			},
		}

		for _, truth := range []string{"true", "false", "unverifiable"} {
			for _, useful := range []bool{true, false} {
				for _, reason := range allReasons {
					ev := `[{"file":"docs/page.md","line":1}]`
					if truth == "unverifiable" {
						ev = `[]`
					}
					usefulStr := "false"
					if useful {
						usefulStr = "true"
					}
					raw := `{"verdicts":[{"id":"v-1","truth":"` + truth + `","truth_evidence":` + ev + `,"useful":` + usefulStr + `,"not_useful_reason":"` + reason + `","same_as":null}]}`
					_, err := DecodeVerifierReply([]byte(raw), []string{"v-1"}, nil, files)
					wantPass := allowed[truth][useful][reason]
					if wantPass && err != nil {
						t.Errorf("truth=%q useful=%v reason=%q: unexpected fail: %v", truth, useful, reason, err)
					}
					if !wantPass && err == nil {
						t.Errorf("truth=%q useful=%v reason=%q: expected fail, got nil", truth, useful, reason)
					}
				}
			}
		}

		// Unknown enum values.
		badTruth := mustReplace(t, validSingle, `"truth": "true"`, `"truth": "maybe"`)
		if _, err := DecodeVerifierReply([]byte(badTruth), []string{"v-1"}, nil, files); err == nil {
			t.Fatal("unknown truth enum should fail")
		}
		badReason := mustReplace(t, validSingle, `"not_useful_reason": "none"`, `"not_useful_reason": "duplicate"`)
		if _, err := DecodeVerifierReply([]byte(badReason), []string{"v-1"}, nil, files); err == nil {
			t.Fatal("unknown not_useful_reason enum should fail")
		}
	})

	t.Run("truth_evidence cardinality validation and normalisation", func(t *testing.T) {
		emptyTrue := mustReplace(t, validSingle, `[{"file": "docs/page.md", "line": 2}]`, `[]`)
		if _, err := DecodeVerifierReply([]byte(emptyTrue), []string{"v-1"}, nil, files); err == nil {
			t.Fatal("truth=true with empty truth_evidence should fail")
		}
		emptyFalse := `{"verdicts":[{"id":"v-1","truth":"false","truth_evidence":[],"useful":false,"not_useful_reason":"false","same_as":null}]}`
		if _, err := DecodeVerifierReply([]byte(emptyFalse), []string{"v-1"}, nil, files); err == nil {
			t.Fatal("truth=false with empty truth_evidence should fail")
		}

		validUnverifNonEmpty := `{"verdicts":[{"id":"v-1","truth":"unverifiable","truth_evidence":[{"file":"./docs/page.md","line":2}],"useful":false,"not_useful_reason":"unverifiable","same_as":null}]}`
		res, err := DecodeVerifierReply([]byte(validUnverifNonEmpty), []string{"v-1"}, nil, files)
		if err != nil {
			t.Fatalf("unverifiable with valid non-empty truth_evidence should pass: %v", err)
		}
		if res.Verdicts[0].TruthEvidence[0].File != "docs/page.md" {
			t.Fatalf("normalised file = %q, want docs/page.md", res.Verdicts[0].TruthEvidence[0].File)
		}

		absValid := mustReplace(t, validSingle, `"docs/page.md"`, `"`+filepath.ToSlash(filepath.Join(snapRoot, "docs", "page.md"))+`"`)
		resAbs, err := DecodeVerifierReply([]byte(absValid), []string{"v-1"}, nil, files)
		if err != nil {
			t.Fatalf("absolute path inside snapshot should pass and normalise: %v", err)
		}
		if resAbs.Verdicts[0].TruthEvidence[0].File != "docs/page.md" {
			t.Fatalf("normalised abs file = %q, want docs/page.md", resAbs.Verdicts[0].TruthEvidence[0].File)
		}

		invalidEvidence := []string{
			`{"file":"docs/missing.md","line":1}`,
			`{"file":"bin.dat","line":1}`,
			`{"file":"docs/page.md:2","line":2}`,
			`{"file":"~/secret","line":1}`,
			`{"file":"../escape.md","line":1}`,
			`{"file":"docs","line":1}`,
			`{"file":"docs/page.md","line":99}`,
			`{"file":"docs/page.md","line":0}`,
		}
		for _, ev := range invalidEvidence {
			raw := `{"verdicts":[{"id":"v-1","truth":"unverifiable","truth_evidence":[` + ev + `],"useful":false,"not_useful_reason":"unverifiable","same_as":null}]}`
			if _, err := DecodeVerifierReply([]byte(raw), []string{"v-1"}, nil, files); err == nil {
				t.Errorf("invalid truth_evidence %s should fail", ev)
			}
		}
	})

	t.Run("same_as out-of-batchOrder and multi-hop across batches", func(t *testing.T) {
		// Out-of-order array: v-2 appears before v-1 while batchOrder is ["v-1", "v-2"].
		reverseOrder := `{"verdicts":[
			{"id":"v-2","truth":"true","truth_evidence":[{"file":"docs/other.md","line":1}],"useful":true,"not_useful_reason":"none","same_as":"v-1"},
			{"id":"v-1","truth":"true","truth_evidence":[{"file":"docs/page.md","line":1}],"useful":true,"not_useful_reason":"none","same_as":null}
		]}`
		got, err := DecodeVerifierReply([]byte(reverseOrder), []string{"v-1", "v-2"}, nil, files)
		if err != nil {
			t.Fatalf("out-of-batchOrder same_as to earlier batchOrder ID should pass: %v", err)
		}
		if len(got.Verdicts) != 2 || got.Verdicts[0].ID != "v-2" || got.Verdicts[1].ID != "v-1" {
			t.Fatalf("expected reply order preserved [v-2, v-1], got %+v", got.Verdicts)
		}
		if got.Verdicts[0].SameAs == nil || *got.Verdicts[0].SameAs != "v-1" {
			t.Fatalf("expected v-2 same_as == v-1, got %+v", got.Verdicts[0].SameAs)
		}

		// Multi-hop chain across batches: batch1 v-2 -> v-1; batch2 v-3 -> v-2.
		prior := map[string]Verdict{
			"v-1": {ID: "v-1", Truth: "true"},
			"v-2": {ID: "v-2", Truth: "true", SameAs: new("v-1")},
		}
		batch2 := `{"verdicts":[
			{"id":"v-4","truth":"true","truth_evidence":[{"file":"docs/page.md","line":2}],"useful":true,"not_useful_reason":"none","same_as":"v-3"},
			{"id":"v-3","truth":"true","truth_evidence":[{"file":"docs/page.md","line":2}],"useful":true,"not_useful_reason":"none","same_as":"v-2"}
		]}`
		if _, err := DecodeVerifierReply([]byte(batch2), []string{"v-3", "v-4"}, prior, files); err != nil {
			t.Fatalf("multi-hop same_as across priorVerdicts and current batch should pass: %v", err)
		}

		// Self-reference fails.
		selfRef := mustReplace(t, validSingle, `"same_as": null`, `"same_as": "v-1"`)
		if _, err := DecodeVerifierReply([]byte(selfRef), []string{"v-1"}, nil, files); err == nil {
			t.Fatal("self-reference same_as should fail")
		}

		// Forward reference in batchOrder fails even when v-2 appears first in JSON array.
		forwardRef := `{"verdicts":[
			{"id":"v-2","truth":"true","truth_evidence":[{"file":"docs/other.md","line":1}],"useful":true,"not_useful_reason":"none","same_as":null},
			{"id":"v-1","truth":"true","truth_evidence":[{"file":"docs/page.md","line":1}],"useful":true,"not_useful_reason":"none","same_as":"v-2"}
		]}`
		if _, err := DecodeVerifierReply([]byte(forwardRef), []string{"v-1", "v-2"}, nil, files); err == nil {
			t.Fatal("forward reference in batchOrder should fail regardless of JSON array order")
		}

		// Unknown ID fails.
		unknownRef := mustReplace(t, validSingle, `"same_as": null`, `"same_as": "v-999"`)
		if _, err := DecodeVerifierReply([]byte(unknownRef), []string{"v-1"}, prior, files); err == nil {
			t.Fatal("unknown same_as ID should fail")
		}

		// Empty string same_as fails.
		emptyRef := mustReplace(t, validSingle, `"same_as": null`, `"same_as": ""`)
		if _, err := DecodeVerifierReply([]byte(emptyRef), []string{"v-1"}, prior, files); err == nil {
			t.Fatal("empty same_as string should fail")
		}

		// Differing truth in same batch fails.
		diffBatchTruth := `{"verdicts":[
			{"id":"v-1","truth":"true","truth_evidence":[{"file":"docs/page.md","line":1}],"useful":true,"not_useful_reason":"none","same_as":null},
			{"id":"v-2","truth":"false","truth_evidence":[{"file":"docs/other.md","line":1}],"useful":false,"not_useful_reason":"false","same_as":"v-1"}
		]}`
		if _, err := DecodeVerifierReply([]byte(diffBatchTruth), []string{"v-1", "v-2"}, nil, files); err == nil {
			t.Fatal("same_as with differing truth in same batch should fail")
		}

		// Differing truth against priorVerdicts fails.
		diffPriorTruth := `{"verdicts":[
			{"id":"v-3","truth":"false","truth_evidence":[{"file":"docs/other.md","line":1}],"useful":false,"not_useful_reason":"false","same_as":"v-1"}
		]}`
		if _, err := DecodeVerifierReply([]byte(diffPriorTruth), []string{"v-3"}, prior, files); err == nil {
			t.Fatal("same_as with differing truth against priorVerdicts should fail")
		}
	})
}

func TestJSONSchemasValidJSON(t *testing.T) {
	mustMap := func(t *testing.T, v any, label string) map[string]any {
		t.Helper()
		m, ok := v.(map[string]any)
		if !ok {
			t.Fatalf("%s is %T, want object", label, v)
		}
		return m
	}
	mustSlice := func(t *testing.T, v any, label string) []any {
		t.Helper()
		s, ok := v.([]any)
		if !ok {
			t.Fatalf("%s is %T, want array", label, v)
		}
		return s
	}
	assertStrictObject := func(t *testing.T, obj map[string]any, label string, wantRequired ...string) map[string]any {
		t.Helper()
		if obj["type"] != "object" {
			t.Errorf("%s type = %v, want object", label, obj["type"])
		}
		if ap, ok := obj["additionalProperties"].(bool); !ok || ap {
			t.Errorf("%s additionalProperties = %v, want false", label, obj["additionalProperties"])
		}
		reqRaw := mustSlice(t, obj["required"], label+".required")
		var gotReq []string
		for _, r := range reqRaw {
			s, ok := r.(string)
			if !ok {
				t.Fatalf("%s required entry is %T, want string", label, r)
			}
			gotReq = append(gotReq, s)
		}
		for _, w := range wantRequired {
			if !slices.Contains(gotReq, w) {
				t.Errorf("%s required %v missing %q", label, gotReq, w)
			}
		}
		props := mustMap(t, obj["properties"], label+".properties")
		if len(gotReq) != len(props) {
			t.Errorf("%s required count %d != properties count %d", label, len(gotReq), len(props))
		}
		return props
	}
	assertEnum := func(t *testing.T, prop map[string]any, label string, want ...string) {
		t.Helper()
		enumRaw := mustSlice(t, prop["enum"], label+".enum")
		var got []string
		for _, e := range enumRaw {
			s, ok := e.(string)
			if !ok {
				t.Fatalf("%s enum entry is %T, want string", label, e)
			}
			got = append(got, s)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s enum = %v, want %v", label, got, want)
		}
	}

	for _, maxFindings := range []int{15, 8} {
		var root map[string]any
		if err := json.Unmarshal([]byte(ReviewerJSONSchema(maxFindings)), &root); err != nil {
			t.Fatalf("ReviewerJSONSchema(%d) invalid JSON: %v", maxFindings, err)
		}
		props := assertStrictObject(t, root, "reviewer.root", "walkthrough", "outcome", "stopped_at", "findings", "also_raises", "no_findings_reason")
		assertEnum(t, mustMap(t, props["outcome"], "outcome"), "outcome", "reached the goal on paper", "stopped", "gave up")

		walkthrough := mustMap(t, props["walkthrough"], "walkthrough")
		walkItem := mustMap(t, walkthrough["items"], "walkthrough.items")
		assertStrictObject(t, walkItem, "walkthrough.item", "step", "action", "where")

		findings := mustMap(t, props["findings"], "findings")
		if maxItems, ok := findings["maxItems"].(float64); !ok || int(maxItems) != maxFindings {
			t.Errorf("findings.maxItems = %v, want %d", findings["maxItems"], maxFindings)
		}
		findingItem := mustMap(t, findings["items"], "findings.items")
		fProps := assertStrictObject(t, findingItem, "finding", "file", "line", "quote", "problem", "claim", "evidence", "severity", "ask")
		if minLine, ok := mustMap(t, fProps["line"], "finding.line")["minimum"].(float64); !ok || minLine != 1 {
			t.Errorf("finding.line minimum = %v, want 1", mustMap(t, fProps["line"], "finding.line")["minimum"])
		}
		assertEnum(t, mustMap(t, fProps["problem"], "problem"), "problem", "missing", "unclear", "wrong", "contradicts", "blocks my situation")
		assertEnum(t, mustMap(t, fProps["severity"], "severity"), "severity", "blocker", "risky guess", "friction", "polish")

		evItem := mustMap(t, mustMap(t, fProps["evidence"], "evidence")["items"], "evidence.items")
		evProps := assertStrictObject(t, evItem, "evidence", "file", "line")
		if minLine, ok := mustMap(t, evProps["line"], "evidence.line")["minimum"].(float64); !ok || minLine != 1 {
			t.Errorf("evidence.line minimum = %v, want 1", mustMap(t, evProps["line"], "evidence.line")["minimum"])
		}
	}

	var vRoot map[string]any
	if err := json.Unmarshal([]byte(VerifierJSONSchema()), &vRoot); err != nil {
		t.Fatalf("VerifierJSONSchema() invalid JSON: %v", err)
	}
	vProps := assertStrictObject(t, vRoot, "verifier.root", "verdicts")
	verdicts := mustMap(t, vProps["verdicts"], "verdicts")
	verdictItem := mustMap(t, verdicts["items"], "verdicts.items")
	verProps := assertStrictObject(t, verdictItem, "verdict", "id", "truth", "truth_evidence", "useful", "not_useful_reason", "same_as")
	assertEnum(t, mustMap(t, verProps["truth"], "truth"), "truth", "true", "false", "unverifiable")
	assertEnum(t, mustMap(t, verProps["not_useful_reason"], "not_useful_reason"), "not_useful_reason",
		"none", "generic advice", "out of scope", "limit already stated", "style only", "setup artifact", "false", "unverifiable")

	sameAs := mustMap(t, verProps["same_as"], "same_as")
	sameAsTypes := mustSlice(t, sameAs["type"], "same_as.type")
	if len(sameAsTypes) != 2 || sameAsTypes[0] != "string" || sameAsTypes[1] != "null" {
		t.Errorf("same_as type = %v, want [string null]", sameAsTypes)
	}

	teItem := mustMap(t, mustMap(t, verProps["truth_evidence"], "truth_evidence")["items"], "truth_evidence.items")
	teProps := assertStrictObject(t, teItem, "truth_evidence", "file", "line")
	if minLine, ok := mustMap(t, teProps["line"], "truth_evidence.line")["minimum"].(float64); !ok || minLine != 1 {
		t.Errorf("truth_evidence.line minimum = %v, want 1", mustMap(t, teProps["line"], "truth_evidence.line")["minimum"])
	}
}
