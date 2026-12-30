package main

import (
	"encoding/json/v2"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestReviewerPrompts(t *testing.T) {
	sys := ReviewerSystemPrompt()
	if strings.TrimSpace(sys) == "" {
		t.Fatal("ReviewerSystemPrompt() must not be empty")
	}

	requiredSnippets := []string{
		"paper only",
		"cannot run anything",
		"must not claim to have run anything",
		"quote",
		"docs/plans",
		"docs/specs",
		"docs/proofs",
		"operator",
		"walkthrough",
		"Turn 1",
		"Turn 2+",
		"15",
		"8",
		"also_raises",
		"stopped_at",
		"no_findings_reason",
	}
	for _, want := range requiredSnippets {
		if !strings.Contains(sys, want) {
			t.Errorf("ReviewerSystemPrompt() missing %q", want)
		}
	}

	forbiddenSpikeFields := []string{
		"kind",
		"what_i_did",
		"my_guess",
		"situation",
		"notice",
		"persona",
		"start_page",
	}
	for _, bad := range forbiddenSpikeFields {
		if strings.Contains(sys, bad) {
			t.Errorf("ReviewerSystemPrompt() must not contain spike-only field %q", bad)
		}
	}

	turn1 := ReviewerTurn1Stdin("docs/quickstart.md", "Install rollproof and verify a chart.")
	for _, want := range []string{"docs/quickstart.md", "Install rollproof and verify a chart."} {
		if !strings.Contains(turn1, want) {
			t.Errorf("ReviewerTurn1Stdin missing %q", want)
		}
	}

	card, err := LoadCard("platform")
	if err != nil {
		t.Fatalf("LoadCard(platform): %v", err)
	}
	prior := []PriorFindingSummary{
		{ID: "f1", File: "docs/quickstart.md", Line: 12, Claim: "Missing helm version constraint"},
		{ID: "f2", File: "docs/install.md", Line: 44, Claim: "Registry login flag is undocumented"},
	}

	cardStdin := ReviewerCardStdin(card, "Deploy via OCI chart.", prior)
	for _, want := range []string{
		"Deploy via OCI chart.",
		"Apply this in the situation on the card below.",
		card.Raw,
		"Read the page again as this reader.",
		"Name the earlier findings that this reader would also raise, by their ids.",
		"Report what this reader adds.",
		"A turn with nothing to add passes when it gives its reason.",
		"f1 (docs/quickstart.md:12): Missing helm version constraint",
		"f2 (docs/install.md:44): Registry login flag is undocumented",
	} {
		if !strings.Contains(cardStdin, want) {
			t.Errorf("ReviewerCardStdin missing %q", want)
		}
	}

	cardEmptyPrior := ReviewerCardStdin(card, "Deploy via OCI chart.", nil)
	if !strings.Contains(cardEmptyPrior, "(none)") {
		t.Errorf("ReviewerCardStdin with empty prior should contain (none), got:\n%s", cardEmptyPrior)
	}

	againStdin := ReviewerAgainStdin("Deploy via OCI chart.", prior)
	for _, want := range []string{
		"Read the page again, as the same new reader.",
		"Deploy via OCI chart.",
		"Name the earlier findings that this reader would also raise, by their ids.",
		"Report what this reader adds.",
		"A turn with nothing to add passes when it gives its reason.",
		"f1 (docs/quickstart.md:12): Missing helm version constraint",
		"f2 (docs/install.md:44): Registry login flag is undocumented",
	} {
		if !strings.Contains(againStdin, want) {
			t.Errorf("ReviewerAgainStdin missing %q", want)
		}
	}

	againEmptyPrior := ReviewerAgainStdin("Deploy via OCI chart.", nil)
	if !strings.Contains(againEmptyPrior, "(none)") {
		t.Errorf("ReviewerAgainStdin with empty prior should contain (none), got:\n%s", againEmptyPrior)
	}
}

func TestVerifierPrompts(t *testing.T) {
	sys := VerifierSystemPrompt()
	if strings.TrimSpace(sys) == "" {
		t.Fatal("VerifierSystemPrompt() must not be empty")
	}

	requiredSnippets := []string{
		"The page does not say",
		"own line on the page",
		"The docs say",
		"nowhere",
		"behaves a certain way",
		"about the tool",
		"docs/plans",
		"docs/specs",
		"docs/proofs",
		"tools/docscheck",
		"AGENTS.md",
		"CLAUDE.md",
		"own repository",
		"setup artifact",
		"verdicts",
		"same_as",
		"truth_evidence",
		"not_useful_reason",
		"limit already stated",
	}
	for _, want := range requiredSnippets {
		if !strings.Contains(sys, want) {
			t.Errorf("VerifierSystemPrompt() missing %q", want)
		}
	}

	items := []VerifierInputItem{
		{
			ID:       "v-101",
			File:     "docs/quickstart.md",
			Line:     15,
			Quote:    "Run rollproof check against your chart",
			Problem:  "missing",
			Claim:    "Does not document non-UTF8 output",
			Evidence: []FileLine{{File: "docs/reference.md", Line: 9}},
			Excerpt:  "14\tBefore\n15\tBad bytes: \xff\xfe here",
		},
	}
	sec15 := "## 15. Not in the first release\n- Multi-cluster federation is excluded."
	batch := VerifierBatchStdin("docs/quickstart.md", "Verify a chart.", sec15, items)

	for _, want := range []string{
		"docs/quickstart.md",
		"Verify a chart.",
		sec15,
		`"id": "v-101"`,
		`"file": "docs/quickstart.md"`,
		`"line": 15`,
		`"quote": "Run rollproof check against your chart"`,
		`"problem": "missing"`,
		`"claim": "Does not document non-UTF8 output"`,
		`"evidence"`,
		`"excerpt"`,
		"\ufffd\ufffd",
	} {
		if !strings.Contains(batch, want) {
			t.Errorf("VerifierBatchStdin missing %q in:\n%s", want, batch)
		}
	}
	if !utf8.ValidString(batch) {
		t.Errorf("VerifierBatchStdin must produce valid UTF-8 even with non-UTF8 excerpt")
	}

	for _, forbidden := range []string{"ask", "severity", "turn", "lens"} {
		if strings.Contains(strings.ToLower(batch), forbidden) {
			t.Errorf("VerifierBatchStdin must not leak %q in:\n%s", forbidden, batch)
		}
	}

	// Verify embedded JSON slice parses cleanly with lowercase keys.
	start := strings.Index(batch, "[")
	end := strings.LastIndex(batch, "]")
	if start < 0 || end <= start {
		t.Fatalf("could not locate JSON array in VerifierBatchStdin:\n%s", batch)
	}
	var parsed []map[string]any
	if err := json.Unmarshal([]byte(batch[start:end+1]), &parsed); err != nil {
		t.Fatalf("embedded JSON in VerifierBatchStdin invalid UTF-8/JSON: %v", err)
	}
	if len(parsed) != 1 {
		t.Fatalf("parsed %d items, want 1", len(parsed))
	}
	for _, key := range []string{"id", "file", "line", "quote", "problem", "claim", "evidence", "excerpt"} {
		if _, ok := parsed[0][key]; !ok {
			t.Errorf("parsed item missing key %q", key)
		}
	}
	if len(parsed[0]) != 8 {
		t.Errorf("parsed item has %d keys, want 8", len(parsed[0]))
	}
}
