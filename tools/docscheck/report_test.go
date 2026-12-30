package main

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func makeTestFinding(id string, turn int, lens, file string, line int, severity, claim, ask string) TrackedFinding {
	return TrackedFinding{
		ID:   id,
		Turn: turn,
		Lens: lens,
		Finding: Finding{
			File:     file,
			Line:     line,
			Quote:    "Verbatim documentation quote that is definitely long enough",
			Problem:  "unclear",
			Claim:    claim,
			Evidence: []FileLine{{File: file, Line: line}},
			Severity: severity,
			Ask:      ask,
		},
	}
}

func TestBuildVerifierBatches_BlindingGroupingAndReviewFocus3(t *testing.T) {
	t.Run("handles zero findings cleanly", func(t *testing.T) {
		got := BuildVerifierBatches(nil, nil, 99)
		if got.Seed != 99 {
			t.Fatalf("Seed = %d, want 99", got.Seed)
		}
		if len(got.CanonToBlind) != 0 || len(got.BlindToCanon) != 0 || len(got.Batches) != 0 {
			t.Fatalf("expected empty maps and batches for 0 findings, got %+v", got)
		}
	})

	t.Run("deterministic blinding, symmetric maps, excerpts, and 35+10 packing boundary", func(t *testing.T) {
		snapDir := t.TempDir()
		var lines []string
		for i := 1; i <= 40; i++ {
			lines = append(lines, "line content for documentation testing number "+string(rune('A'+(i%26))))
		}
		if err := os.MkdirAll(filepath.Join(snapDir, "docs"), 0o755); err != nil {
			t.Fatalf("mkdir docs: %v", err)
		}
		content := strings.Join(lines, "\n") + "\n"
		if err := os.WriteFile(filepath.Join(snapDir, "docs", "a.md"), []byte(content), 0o644); err != nil {
			t.Fatalf("write docs/a.md: %v", err)
		}
		if err := os.WriteFile(filepath.Join(snapDir, "docs", "b.md"), []byte(content), 0o644); err != nil {
			t.Fatalf("write docs/b.md: %v", err)
		}
		files, err := OpenSnapshotFiles(snapDir)
		if err != nil {
			t.Fatalf("OpenSnapshotFiles: %v", err)
		}

		// 35 findings on docs/a.md:15 and 10 findings on docs/b.md:20 -> 2 batches (35 and 10, neither split).
		var input []TrackedFinding
		for i := 1; i <= 35; i++ {
			f := makeTestFinding("f"+itoa(i), (i%3)+1, "plain", "docs/a.md", 15, "friction", "Claim A"+itoa(i), "Ask A")
			input = append(input, f)
		}
		for i := 36; i <= 45; i++ {
			f := makeTestFinding("f"+itoa(i), 2, "platform", "docs/b.md", 20, "blocker", "Claim B"+itoa(i), "Ask B")
			input = append(input, f)
		}

		const seed uint64 = 0x123456789abcdef0
		run1 := BuildVerifierBatches(input, files, seed)
		run2 := BuildVerifierBatches(input, files, seed)

		if !slices.EqualFunc(run1.Batches, run2.Batches, func(a, b []VerifierInputItem) bool {
			return slices.EqualFunc(a, b, func(x, y VerifierInputItem) bool {
				return x.ID == y.ID && x.File == y.File && x.Line == y.Line && x.Claim == y.Claim && x.Excerpt == y.Excerpt
			})
		}) {
			t.Fatalf("BuildVerifierBatches not deterministic across identical seed runs")
		}
		if len(run1.CanonToBlind) != 45 || len(run1.BlindToCanon) != 45 {
			t.Fatalf("map sizes = %d / %d, want 45 / 45", len(run1.CanonToBlind), len(run1.BlindToCanon))
		}

		idPattern := regexp.MustCompile(`^v-[0-9a-f]{8}$`)
		for canon, blind := range run1.CanonToBlind {
			if !idPattern.MatchString(blind) {
				t.Fatalf("blind ID %q does not match ^v-[0-9a-f]{8}$", blind)
			}
			if back := run1.BlindToCanon[blind]; back != canon {
				t.Fatalf("BlindToCanon[%q] = %q, want %q", blind, back, canon)
			}
			if run2.CanonToBlind[canon] != blind {
				t.Fatalf("non-deterministic blind ID for %q: %q vs %q", canon, blind, run2.CanonToBlind[canon])
			}
		}

		if len(run1.Batches) != 2 {
			t.Fatalf("len(Batches) = %d, want 2 (packing 35 + 10 without splitting)", len(run1.Batches))
		}
		sizes := []int{len(run1.Batches[0]), len(run1.Batches[1])}
		slices.Sort(sizes)
		if !slices.Equal(sizes, []int{10, 35}) {
			t.Fatalf("batch sizes = %v, want [10 35]", sizes)
		}

		// Verify each batch holds homogeneous intact groups and ±10 excerpts.
		for bi, batch := range run1.Batches {
			firstLoc := FileLine{File: batch[0].File, Line: batch[0].Line}
			for _, item := range batch {
				if item.File != firstLoc.File || item.Line != firstLoc.Line {
					t.Fatalf("batch %d mixed groups: got (%s:%d), want (%s:%d)", bi, item.File, item.Line, firstLoc.File, firstLoc.Line)
				}
				wantExcerpt := files.Excerpt(item.File, item.Line, 10)
				if item.Excerpt != wantExcerpt {
					t.Fatalf("item %s Excerpt mismatch:\ngot:\n%s\nwant:\n%s", item.ID, item.Excerpt, wantExcerpt)
				}
			}
		}

		// Different seed should alter blinding IDs.
		run3 := BuildVerifierBatches(input, files, seed+1)
		if run3.CanonToBlind["f1"] == run1.CanonToBlind["f1"] {
			t.Fatalf("different seed produced identical blind ID for f1: %q", run3.CanonToBlind["f1"])
		}
	})

	t.Run("Review Focus #3: single group of 45 splits cleanly into 40 and 5", func(t *testing.T) {
		var input []TrackedFinding
		for i := 1; i <= 45; i++ {
			input = append(input, makeTestFinding("f"+itoa(i), 1, "plain", "docs/same.md", 12, "friction", "Same-line claim "+itoa(i), "Ask"))
		}
		got := BuildVerifierBatches(input, nil, 7)
		if len(got.Batches) != 2 {
			t.Fatalf("len(Batches) = %d, want 2", len(got.Batches))
		}
		if len(got.Batches[0]) != 40 || len(got.Batches[1]) != 5 {
			t.Fatalf("batch lengths = [%d, %d], want [40, 5]", len(got.Batches[0]), len(got.Batches[1]))
		}
		seen := make(map[string]bool)
		for _, batch := range got.Batches {
			if len(batch) > MaxVerifierBatchSize {
				t.Fatalf("batch exceeded MaxVerifierBatchSize: %d", len(batch))
			}
			for _, item := range batch {
				if seen[item.ID] {
					t.Fatalf("duplicate blinded ID %q across batches", item.ID)
				}
				seen[item.ID] = true
			}
		}
		if len(seen) != 45 {
			t.Fatalf("seen %d items across batches, want 45", len(seen))
		}
	})

	t.Run("packs small groups together and flushes before oversized group", func(t *testing.T) {
		var input []TrackedFinding
		for i := 1; i <= 5; i++ {
			input = append(input, makeTestFinding("f"+itoa(i), 1, "plain", "docs/small1.md", 1, "friction", "S1", "A"))
		}
		for i := 6; i <= 15; i++ {
			input = append(input, makeTestFinding("f"+itoa(i), 1, "plain", "docs/small2.md", 2, "friction", "S2", "A"))
		}
		for i := 16; i <= 60; i++ {
			input = append(input, makeTestFinding("f"+itoa(i), 1, "plain", "docs/big.md", 3, "friction", "Big", "A"))
		}
		got := BuildVerifierBatches(input, nil, 3)
		total := 0
		for _, b := range got.Batches {
			if len(b) == 0 || len(b) > MaxVerifierBatchSize {
				t.Fatalf("invalid batch size %d", len(b))
			}
			total += len(b)
		}
		if total != 60 {
			t.Fatalf("total items = %d, want 60", total)
		}
	})
}

func TestRemapVerdicts(t *testing.T) {
	blindToCanon := map[string]string{
		"v-11111111": "f1",
		"v-22222222": "f2",
	}

	origSameAs := "v-11111111"
	input := []Verdict{
		{
			ID:              "v-11111111",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/a.md", Line: 5}},
			Useful:          true,
			NotUsefulReason: "none",
			SameAs:          nil,
		},
		{
			ID:              "v-22222222",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/a.md", Line: 6}},
			Useful:          true,
			NotUsefulReason: "none",
			SameAs:          &origSameAs,
		},
	}

	got, err := RemapVerdicts(input, blindToCanon)
	if err != nil {
		t.Fatalf("RemapVerdicts unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if got[0].ID != "f1" || got[0].SameAs != nil {
		t.Fatalf("got[0] = %+v, want ID=f1 SameAs=nil", got[0])
	}
	if got[1].ID != "f2" || got[1].SameAs == nil || *got[1].SameAs != "f1" {
		t.Fatalf("got[1] = %+v, want ID=f2 SameAs=f1", got[1])
	}
	if got[1].SameAs == &origSameAs || origSameAs != "v-11111111" {
		t.Fatalf("RemapVerdicts mutated or aliased original SameAs pointer: origSameAs=%q", origSameAs)
	}
	if input[1].ID != "v-22222222" {
		t.Fatalf("RemapVerdicts mutated input[1].ID to %q", input[1].ID)
	}

	t.Run("rejects unknown blinded ID", func(t *testing.T) {
		_, err := RemapVerdicts([]Verdict{{ID: "v-deadbeef"}}, blindToCanon)
		if err == nil {
			t.Fatal("expected error for unknown blinded ID, got nil")
		}
	})

	t.Run("rejects unknown blinded same_as", func(t *testing.T) {
		badSame := "v-deadbeef"
		_, err := RemapVerdicts([]Verdict{{ID: "v-11111111", SameAs: &badSame}}, blindToCanon)
		if err == nil {
			t.Fatal("expected error for unknown blinded same_as, got nil")
		}
	})
}

func TestAssembleReport_ClusteringRankingAndReviewFocus2(t *testing.T) {
	// Review Focus #2 + best-member rules + all 5 groups ranking:
	// Cluster A (multi-hop f10 -> f2 -> f1):
	//   f1 (turn 1 plain, Group 2 true/not useful, blocker)
	//   f2 (turn 2 platform, Group 1 true/useful, polish, same_as f1) -> BEST via Group 1 > Group 2!
	//   f10 (turn 3 again, Group 1 true/useful, polish, same_as f2)
	//   Also f1 has AlsoRaisedBy [{2, "platform"}] so turn 2 counts ONCE and Turns is [1:plain, 2:platform, 3:again].
	f1 := makeTestFinding("f1", 1, "plain", "docs/z.md", 50, "blocker", "G2 blocker overridden by G1", "Ask f1")
	f1.AlsoRaisedBy = []TurnLens{{Turn: 2, Lens: "platform"}}
	f2 := makeTestFinding("f2", 2, "platform", "docs/b.md", 10, "polish", "G1 polish wins over G2", "Ask f2")
	f10 := makeTestFinding("f10", 3, "again", "docs/a.md", 5, "polish", "G1 multi-hop follower", "Ask f10")

	// Cluster B: Group 1 polish, 2 distinct turns, docs/c.md:1 (ranks before Cluster A? No, Cluster A has 3 turns > 2 turns!)
	f3 := makeTestFinding("f3", 1, "plain", "docs/a.md", 1, "polish", "G1 2 turns", "Ask f3")
	f3.AlsoRaisedBy = []TurnLens{{Turn: 4, Lens: "actions"}}

	// Numeric canonical ID tie-break in Group 1: f2_tie (ID "f2" vs "f10" -> wait let's test f4 vs f12 at same file/line/turn/severity)
	f12 := makeTestFinding("f12", 1, "plain", "docs/m.md", 7, "friction", "Numeric tie f12", "Ask 12")
	f4 := makeTestFinding("f4", 1, "plain", "docs/m.md", 7, "friction", "Numeric tie f4", "Ask 4")
	// Blocker in Group 1 beats friction/polish:
	f5 := makeTestFinding("f5", 2, "platform", "docs/y.md", 99, "blocker", "Top blocker", "Ask 5")

	// Group 2 (true, not useful): test NOT ranked by distinct-turn count!
	// f6: 3 turns, friction, docs/b.md:10
	// f7: 1 turn, friction, docs/a.md:10 -> beats f6 because file/line beats distinct-turn count in Group 2!
	f6 := makeTestFinding("f6", 1, "plain", "docs/b.md", 10, "friction", "G2 3-turn later file", "Ask 6")
	f6.AlsoRaisedBy = []TurnLens{{Turn: 2, Lens: "platform"}, {Turn: 3, Lens: "again"}}
	f7 := makeTestFinding("f7", 2, "platform", "docs/a.md", 10, "friction", "G2 1-turn earlier file", "Ask 7")

	// Group 3 (rejected: false and unverifiable):
	f8 := makeTestFinding("f8", 1, "plain", "docs/r.md", 20, "risky guess", "False claim", "Ask 8")
	f9 := makeTestFinding("f9", 2, "platform", "docs/r.md", 10, "risky guess", "Unverifiable setup artifact", "Ask 9")

	// Unverified (Group 4): f11 is NOT in canonVerdicts, even if it came from passed turns!
	f11 := makeTestFinding("f11", 3, "again", "docs/u.md", 4, "blocker", "Unverified blocker", "Ask 11")
	f11.AlsoRaisedBy = []TurnLens{{Turn: 1, Lens: "plain"}}
	f13 := makeTestFinding("f13", 1, "plain", "docs/u.md", 2, "blocker", "Unverified earlier line", "Ask 13")

	findings := []TrackedFinding{f1, f2, f10, f3, f12, f4, f5, f6, f7, f8, f9, f11, f13}

	canonVerdicts := map[string]Verdict{
		"f1": {
			ID:              "f1",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/z.md", Line: 50}, {File: "docs/a.md", Line: 1}},
			Useful:          false,
			NotUsefulReason: "style only",
		},
		"f2": {
			ID:              "f2",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/b.md", Line: 10}, {File: "docs/a.md", Line: 1}},
			Useful:          true,
			NotUsefulReason: "none",
			SameAs:          new("f1"),
		},
		"f10": {
			ID:              "f10",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/a.md", Line: 5}},
			Useful:          true,
			NotUsefulReason: "none",
			SameAs:          new("f2"),
		},
		"f3": {
			ID:              "f3",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/a.md", Line: 1}},
			Useful:          true,
			NotUsefulReason: "none",
		},
		"f12": {
			ID:              "f12",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/m.md", Line: 7}},
			Useful:          true,
			NotUsefulReason: "none",
		},
		"f4": {
			ID:              "f4",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/m.md", Line: 7}},
			Useful:          true,
			NotUsefulReason: "none",
		},
		"f5": {
			ID:              "f5",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/y.md", Line: 99}},
			Useful:          true,
			NotUsefulReason: "none",
		},
		"f6": {
			ID:              "f6",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/b.md", Line: 10}},
			Useful:          false,
			NotUsefulReason: "generic advice",
		},
		"f7": {
			ID:              "f7",
			Truth:           "true",
			TruthEvidence:   []FileLine{{File: "docs/a.md", Line: 10}},
			Useful:          false,
			NotUsefulReason: "out of scope",
		},
		"f8": {
			ID:              "f8",
			Truth:           "false",
			TruthEvidence:   []FileLine{{File: "docs/r.md", Line: 22}, {File: "docs/r.md", Line: 20}, {File: "docs/r.md", Line: 20}},
			Useful:          false,
			NotUsefulReason: "false",
		},
		"f9": {
			ID:              "f9",
			Truth:           "unverifiable",
			TruthEvidence:   nil,
			Useful:          false,
			NotUsefulReason: "setup artifact",
		},
	}

	unverified := []UnverifiedItem{
		{Tracked: f11, Turns: []TurnLens{{Turn: 3, Lens: "again"}}, Reason: "verifier batch 2 failed"},
		{Tracked: f13, Reason: "verifier batch 2 failed"},
	}
	quoteFailed := []QuoteFailedItem{
		{Turn: 2, Lens: "platform", Index: 1, Finding: f1.Finding, Code: QuoteNotNear},
		{Turn: 1, Lens: "plain", Index: 2, Finding: f2.Finding, Code: QuoteNoFile},
		{Turn: 1, Lens: "plain", Index: 0, Finding: f3.Finding, Code: QuoteNoText},
		{Turn: 2, Lens: "platform", Index: 0, Finding: f4.Finding, Code: QuoteTooShort},
	}

	got := AssembleReport(findings, canonVerdicts, unverified, quoteFailed)

	// Group 1 checks:
	// Expected order: f5 (blocker), f4 (friction, id f4), f12 (friction, id f12), cluster{f2,f1,f10} (polish, 3 turns), f3 (polish, 2 turns).
	if len(got.ActOn) != 5 {
		t.Fatalf("len(ActOn) = %d, want 5", len(got.ActOn))
	}
	wantActOnIDs := []string{"f5", "f4", "f12", "f2", "f3"}
	for i, wantID := range wantActOnIDs {
		if got.ActOn[i].Best.ID != wantID {
			t.Fatalf("ActOn[%d].Best.ID = %q, want %q", i, got.ActOn[i].Best.ID, wantID)
		}
	}

	clusterA := got.ActOn[3]
	wantTurnsA := []TurnLens{{Turn: 1, Lens: "plain"}, {Turn: 2, Lens: "platform"}, {Turn: 3, Lens: "again"}}
	if !slices.Equal(clusterA.Turns, wantTurnsA) {
		t.Fatalf("clusterA.Turns = %+v, want %+v", clusterA.Turns, wantTurnsA)
	}
	wantEvidenceA := []FileLine{
		{File: "docs/a.md", Line: 1},
		{File: "docs/a.md", Line: 5},
		{File: "docs/b.md", Line: 10},
		{File: "docs/z.md", Line: 50},
	}
	if !slices.Equal(clusterA.TruthEvidence, wantEvidenceA) {
		t.Fatalf("clusterA.TruthEvidence = %+v, want %+v", clusterA.TruthEvidence, wantEvidenceA)
	}

	// Best member tie-break numeric f2 < f10 inside same cluster when same group/severity/turn:
	f20 := makeTestFinding("f20", 1, "plain", "docs/same.md", 1, "friction", "First", "Ask")
	f3tie := makeTestFinding("f3tie_skip", 1, "plain", "docs/same.md", 2, "friction", "Second", "Ask")
	f3tie.ID = "f3"
	tieVerdicts := map[string]Verdict{
		"f20": {ID: "f20", Truth: "true", TruthEvidence: []FileLine{{File: "docs/same.md", Line: 1}}, Useful: true, NotUsefulReason: "none"},
		"f3":  {ID: "f3", Truth: "true", TruthEvidence: []FileLine{{File: "docs/same.md", Line: 2}}, Useful: true, NotUsefulReason: "none", SameAs: new("f20")},
	}
	tieGot := AssembleReport([]TrackedFinding{f20, f3tie}, tieVerdicts, nil, nil)
	if len(tieGot.ActOn) != 1 || tieGot.ActOn[0].Best.ID != "f3" {
		t.Fatalf("numeric tie-break best member = %+v, want f3 < f20", tieGot.ActOn)
	}

	// Group 2 checks: f7 (docs/a.md) before f6 (docs/b.md) despite f6 having 3 turns.
	if len(got.TrueNotUseful) != 2 || got.TrueNotUseful[0].Best.ID != "f7" || got.TrueNotUseful[1].Best.ID != "f6" {
		t.Fatalf("TrueNotUseful order = %+v, want [f7, f6]", got.TrueNotUseful)
	}

	// Group 3 checks: f9 (line 10) before f8 (line 20); f8 evidence deduplicated & sorted; f9 evidence empty non-nil.
	if len(got.Rejected) != 2 || got.Rejected[0].Best.ID != "f9" || got.Rejected[1].Best.ID != "f8" {
		t.Fatalf("Rejected order = %+v, want [f9, f8]", got.Rejected)
	}
	if got.Rejected[0].TruthEvidence == nil || len(got.Rejected[0].TruthEvidence) != 0 {
		t.Fatalf("Rejected[0].TruthEvidence = %#v, want non-nil empty slice", got.Rejected[0].TruthEvidence)
	}
	wantEv8 := []FileLine{{File: "docs/r.md", Line: 20}, {File: "docs/r.md", Line: 22}}
	if !slices.Equal(got.Rejected[1].TruthEvidence, wantEv8) {
		t.Fatalf("Rejected[1].TruthEvidence = %+v, want %+v", got.Rejected[1].TruthEvidence, wantEv8)
	}

	// Group 4 checks: f13 (line 2) before f11 (line 4); f11 Turns deduplicated & sorted [1:plain, 3:again].
	if len(got.NotVerified) != 2 || got.NotVerified[0].Tracked.ID != "f13" || got.NotVerified[1].Tracked.ID != "f11" {
		t.Fatalf("NotVerified order = %+v, want [f13, f11]", got.NotVerified)
	}
	wantTurns11 := []TurnLens{{Turn: 1, Lens: "plain"}, {Turn: 3, Lens: "again"}}
	if !slices.Equal(got.NotVerified[1].Turns, wantTurns11) {
		t.Fatalf("NotVerified[1].Turns = %+v, want %+v", got.NotVerified[1].Turns, wantTurns11)
	}

	// Group 5 checks: ordered by (Turn, Index).
	if len(got.QuoteNotFound) != 4 {
		t.Fatalf("len(QuoteNotFound) = %d, want 4", len(got.QuoteNotFound))
	}
	wantCodes := []QuoteVerdict{QuoteNoText, QuoteNoFile, QuoteTooShort, QuoteNotNear}
	for i, wantCode := range wantCodes {
		if got.QuoteNotFound[i].Code != wantCode {
			t.Fatalf("QuoteNotFound[%d].Code = %q, want %q", i, got.QuoteNotFound[i].Code, wantCode)
		}
	}

	// Additional edge cases: empty inputs, turn tie-break, unknown severity, non-f IDs, duplicate ID skip, empty lens override.
	emptyGot := AssembleReport(nil, nil, nil, nil)
	if emptyGot.ActOn == nil || emptyGot.TrueNotUseful == nil || emptyGot.Rejected == nil || emptyGot.NotVerified == nil || emptyGot.QuoteNotFound == nil {
		t.Fatalf("AssembleReport(nil...) returned nil slices: %+v", emptyGot)
	}
	fTurn2 := makeTestFinding("f1", 2, "platform", "docs/x.md", 5, "custom", "Turn 2", "Ask")
	fTurn1 := makeTestFinding("f9", 1, "plain", "docs/x.md", 5, "custom", "Turn 1", "Ask")
	fTurn1.AlsoRaisedBy = []TurnLens{{Turn: 3, Lens: ""}, {Turn: 3, Lens: "again"}}
	dupTurn1 := makeTestFinding("f9", 1, "plain", "docs/x.md", 5, "custom", "Dup ignored", "Ask")
	nonF := makeTestFinding("alt", 1, "plain", "docs/x.md", 5, "polish", "Alt ID", "Ask")
	edgeVerdicts := map[string]Verdict{
		"f1":  {ID: "f1", Truth: "true", TruthEvidence: []FileLine{{File: "docs/x.md", Line: 5}}, Useful: true, NotUsefulReason: "none"},
		"f9":  {ID: "f9", Truth: "true", TruthEvidence: []FileLine{{File: "docs/x.md", Line: 5}}, Useful: true, NotUsefulReason: "none", SameAs: new("f1")},
		"alt": {ID: "alt", Truth: "true", TruthEvidence: []FileLine{{File: "docs/x.md", Line: 5}}, Useful: true, NotUsefulReason: "none"},
	}
	edgeGot := AssembleReport([]TrackedFinding{fTurn2, fTurn1, dupTurn1, nonF}, edgeVerdicts, nil, nil)
	if len(edgeGot.ActOn) != 2 || edgeGot.ActOn[1].Best.ID != "f9" {
		t.Fatalf("expected f9 (turn 1) to beat f1 (turn 2) and sort after polish alt: %+v", edgeGot.ActOn)
	}
	wantEdgeTurns := []TurnLens{{Turn: 1, Lens: "plain"}, {Turn: 2, Lens: "platform"}, {Turn: 3, Lens: "again"}}
	if !slices.Equal(edgeGot.ActOn[1].Turns, wantEdgeTurns) {
		t.Fatalf("edgeGot.ActOn[1].Turns = %+v, want %+v", edgeGot.ActOn[1].Turns, wantEdgeTurns)
	}
}

func TestNextRunDir_SlugAndReviewFocus5(t *testing.T) {
	outDir := t.TempDir()
	// 2026-12-15 23:30:00 -0500 == 2026-12-16 04:30:00 UTC
	loc := time.FixedZone("EST", -5*3600)
	ts := time.Date(2026, 12, 15, 23, 30, 0, 0, loc)

	dir1, err := NextRunDir(outDir, "docs/message-systems.md", "abcdef0", ts)
	if err != nil {
		t.Fatalf("NextRunDir docs/message-systems.md: %v", err)
	}
	want1 := filepath.Join(outDir, "docs__message-systems", "2026-12-16-abcdef0-1")
	if dir1 != want1 {
		t.Fatalf("dir1 = %q, want %q", dir1, want1)
	}
	if info, statErr := os.Stat(dir1); statErr != nil || !info.IsDir() {
		t.Fatalf("expected created directory %q (statErr=%v)", dir1, statErr)
	}

	readmeDir, err := NextRunDir(outDir, "README.md", "1234567", ts)
	if err != nil {
		t.Fatalf("NextRunDir README.md: %v", err)
	}
	wantReadme := filepath.Join(outDir, "README", "2026-12-16-1234567-1")
	if readmeDir != wantReadme {
		t.Fatalf("readmeDir = %q, want %q", readmeDir, wantReadme)
	}

	// Review Focus #5: existing -2 and -10 (plus unrelated sibling folders) -> -11!
	slugDir := filepath.Join(outDir, "docs__message-systems")
	for _, sibling := range []string{
		"2026-12-16-abcdef0-2",
		"2026-12-16-abcdef0-10",
		"2026-12-16-abcdef0-tmp",
		"2026-12-16-abcdef0-0",
		"2026-12-16-9999999-99",
		"2026-12-15-abcdef0-88",
		"unrelated",
	} {
		if err := os.MkdirAll(filepath.Join(slugDir, sibling), 0o755); err != nil {
			t.Fatalf("mkdir sibling %q: %v", sibling, err)
		}
	}

	dir11, err := NextRunDir(outDir, "docs/message-systems.md", "abcdef0", ts)
	if err != nil {
		t.Fatalf("NextRunDir after -2 and -10: %v", err)
	}
	want11 := filepath.Join(slugDir, "2026-12-16-abcdef0-11")
	if dir11 != want11 {
		t.Fatalf("dir11 = %q, want %q (Review Focus #5 numeric max + 1)", dir11, want11)
	}

	for _, bad := range []struct {
		out, page, sha string
	}{
		{"", "README.md", "abcdef0"},
		{outDir, "", "abcdef0"},
		{outDir, "README.md", ""},
		{outDir, "README.md", "bad/sha"},
		{outDir, ".", "abcdef0"},
	} {
		if _, err := NextRunDir(bad.out, bad.page, bad.sha, ts); err == nil {
			t.Errorf("NextRunDir(%q, %q, %q) expected error, got nil", bad.out, bad.page, bad.sha)
		}
	}

	if os.Geteuid() != 0 {
		roOut := t.TempDir()
		roSlug := filepath.Join(roOut, "docs__message-systems")
		if err := os.MkdirAll(roSlug, 0o755); err != nil {
			t.Fatalf("mkdir roSlug: %v", err)
		}
		if err := os.Chmod(roSlug, 0o555); err != nil {
			t.Fatalf("chmod roSlug: %v", err)
		}
		t.Cleanup(func() {
			if err := os.Chmod(roSlug, 0o755); err != nil {
				t.Errorf("restore chmod roSlug: %v", err)
			}
		})
		if _, err := NextRunDir(roOut, "docs/message-systems.md", "abcdef0", ts); err == nil {
			t.Fatal("NextRunDir on read-only slugDir expected error, got nil")
		}
	}
}

func TestWriteRunOutputs(t *testing.T) {
	t.Run("verified full report with all 5 groups, refusals, dirty note, uniform read-back, and redaction", func(t *testing.T) {
		runDir := filepath.Join(t.TempDir(), "run1")
		email := "Dev+Claude@example.invalid"
		escapedEmail := `Dev\u002bClaude\u0040example.invalid`
		red := NewRedactor(email)

		f1 := makeTestFinding("f1", 1, "plain", "docs/page.md", 10, "blocker", "Claim mentioning "+email+" and invalid UTF-8 \xff\xfe", "Ask for "+email)
		f2 := makeTestFinding("f2", 2, "platform", "docs/page.md", 20, "friction", "True not useful claim", "Ask f2")
		f3 := makeTestFinding("f3", 2, "platform", "docs/page.md", 30, "polish", "False claim", "Ask f3")
		f4 := makeTestFinding("f4", 3, "again", "docs/page.md", 40, "risky guess", "Unverified claim with "+escapedEmail, "Ask f4")
		f5Raw := Finding{
			File:     "docs/missing.md",
			Line:     5,
			Quote:    "missing quote",
			Problem:  "wrong",
			Claim:    "Quote failure claim for " + email,
			Evidence: nil,
			Severity: "friction",
			Ask:      "Fix quote",
		}

		v1 := Verdict{ID: "f1", Truth: "true", TruthEvidence: []FileLine{{File: "docs/page.md", Line: 10}}, Useful: true, NotUsefulReason: "none"}
		v2 := Verdict{ID: "f2", Truth: "true", TruthEvidence: []FileLine{{File: "docs/page.md", Line: 20}}, Useful: false, NotUsefulReason: "limit already stated"}
		v3 := Verdict{ID: "f3", Truth: "false", TruthEvidence: []FileLine{{File: "docs/other.md", Line: 3}}, Useful: false, NotUsefulReason: "false"}

		groups := AssembleReport(
			[]TrackedFinding{f1, f2, f3, f4},
			map[string]Verdict{"f1": v1, "f2": v2, "f3": v3},
			[]UnverifiedItem{{Tracked: f4, Reason: "budget reached for " + email}},
			[]QuoteFailedItem{{Turn: 1, Lens: "plain", Index: 0, Finding: f5Raw, Code: QuoteNoFile}},
		)

		report := RunReport{
			Verified:       true,
			Failures:       nil,
			CLIVersion:     "claude 2.1.0",
			Page:           "docs/page.md",
			Commit:         "HEAD",
			ResolvedCommit: "abcdef0123456789abcdef0123456789abcdef01",
			Cards:          []string{"platform", "actions"},
			Goal:           "Check page for " + email,
			MaxUSD:         3.0,
			DirtyTracked:   true,
			DirtyNote:      "dirty tracked tree note mentioning " + email,
			TotalCostUSD:   1.2345,
			Turns: []TurnReport{
				{
					Label:           "reviewer-1-plain",
					Role:            "reviewer",
					Turn:            1,
					Lens:            "plain",
					Status:          "passed",
					KnownCost:       true,
					CostUSD:         0.50,
					ReadBackModels:  []string{ExpectedModel},
					ReadBackEfforts: []string{ExpectedEffort},
				},
				{
					Label:           "verifier-1",
					Role:            "verifier",
					Turn:            1,
					Status:          "passed",
					KnownCost:       true,
					CostUSD:         0.7345,
					ReadBackModels:  []string{ExpectedModel},
					ReadBackEfforts: []string{ExpectedEffort},
				},
			},
			VerifierRan:      true,
			VerifierSeed:     42,
			CanonToBlind:     map[string]string{"f1": "v-11111111"},
			Refusals:         []RefusedCall{{Turn: "reviewer-1-plain", Tool: "Read", ReasonCode: "outside_repo_" + email}},
			TrackedFindings:  []TrackedFinding{f1, f2, f3, f4},
			UnmergedVerdicts: map[string]Verdict{"f1": v1, "f2": v2, "f3": v3},
			Groups:           groups,
		}

		findingsPath, stdoutLines, err := WriteRunOutputs(runDir, report, red)
		if err != nil {
			t.Fatalf("WriteRunOutputs: %v", err)
		}
		if findingsPath != filepath.Join(runDir, "findings.md") {
			t.Fatalf("findingsPath = %q, want %q", findingsPath, filepath.Join(runDir, "findings.md"))
		}

		mdBytes, err := os.ReadFile(findingsPath)
		if err != nil {
			t.Fatalf("read findings.md: %v", err)
		}
		md := string(mdBytes)
		if !strings.HasPrefix(md, FindingsNoticeLine+"\n") {
			t.Fatalf("findings.md must open with exact FindingsNoticeLine, got:\n%s", md[:min(len(md), 200)])
		}
		for _, want := range []string{
			"verified",
			"dirty tracked tree note mentioning <account-email>",
			"outside_repo_<account-email>",
			"claude-sonnet-5-5",
			"high",
			"Act on these",
			"True, but not useful",
			"limit already stated",
			"False, unverifiable, or a setup artifact",
			"Not verified",
			"Quote not found",
			"no-file",
			"1:plain",
			"2:platform",
			"3:again",
			"docs/other.md:3",
			"Check page for <account-email>",
		} {
			if !strings.Contains(md, want) {
				t.Errorf("findings.md missing %q", want)
			}
		}

		jsonBytes, err := os.ReadFile(filepath.Join(runDir, "run.json"))
		if err != nil {
			t.Fatalf("read run.json: %v", err)
		}
		jsonStr := string(jsonBytes)
		if strings.Contains(jsonStr, `\u003c`) {
			t.Fatalf("run.json HTML-escaped '<' to \\u003c:\n%s", jsonStr)
		}
		if !strings.Contains(jsonStr, RedactedEmail) {
			t.Fatalf("run.json missing literal %s", RedactedEmail)
		}
		if !strings.Contains(jsonStr, `"verifier_seed": 42`) {
			t.Fatalf("run.json missing verifier_seed when VerifierRan=true:\n%s", jsonStr)
		}

		// Verify case-insensitive and escaped redaction across all outputs.
		for _, forbidden := range []string{"example.invalid", "dev+claude", `\u0040`, `\u002b`} {
			if strings.Contains(strings.ToLower(md), strings.ToLower(forbidden)) {
				t.Errorf("findings.md leaked %q", forbidden)
			}
			if strings.Contains(strings.ToLower(jsonStr), strings.ToLower(forbidden)) {
				t.Errorf("run.json leaked %q", forbidden)
			}
			for i, line := range stdoutLines {
				if strings.Contains(strings.ToLower(line), strings.ToLower(forbidden)) {
					t.Errorf("stdoutLines[%d] leaked %q", i, forbidden)
				}
			}
		}

		var decoded RunReport
		if err := json.Unmarshal(jsonBytes, &decoded); err != nil {
			t.Fatalf("decode run.json: %v", err)
		}
		if decoded.CLIVersion != "claude 2.1.0" || decoded.VerifierSeed != 42 || len(decoded.TrackedFindings) != 4 || len(decoded.UnmergedVerdicts) != 3 {
			t.Fatalf("decoded run.json fields mismatch: %+v", decoded)
		}
		if decoded.Failures == nil {
			t.Fatalf("decoded Failures is nil, expected empty slice from JSON []")
		}

		if stdoutLines[0] != "verified" {
			t.Fatalf("stdoutLines[0] = %q, want %q", stdoutLines[0], "verified")
		}
		if !strings.Contains(stdoutLines[1], "$1.2345") {
			t.Fatalf("stdoutLines[1] = %q, expected cost $1.2345", stdoutLines[1])
		}
		if stdoutLines[2] != findingsPath {
			t.Fatalf("stdoutLines[2] = %q, want %q", stdoutLines[2], findingsPath)
		}
	})

	t.Run("0-finding skipped-verifier failed-turn run omits verifier_seed, emits [] not null, skips unrun warnings, and collapses stdout newlines", func(t *testing.T) {
		runDir := filepath.Join(t.TempDir(), "run2")
		email := "ops.user@example.invalid"
		red := NewRedactor(email)

		report := RunReport{
			Verified:       false,
			Failures:       []string{"reviewer-2-platform failed:\r\ncheck 2 mismatch for " + email},
			CLIVersion:     "claude 2.1.0",
			Page:           "README.md",
			Commit:         "HEAD",
			ResolvedCommit: "1234567890abcdef1234567890abcdef12345678",
			Cards:          []string{},
			Goal:           DefaultGoal,
			MaxUSD:         3.0,
			TotalCostUSD:   0.40,
			Turns: []TurnReport{
				{
					Label:           "reviewer-1-plain",
					Role:            "reviewer",
					Turn:            1,
					Lens:            "plain",
					Status:          "passed",
					KnownCost:       true,
					CostUSD:         0.40,
					ReadBackModels:  []string{ExpectedModel},
					ReadBackEfforts: []string{ExpectedEffort},
				},
				{
					Label:           "reviewer-2-platform",
					Role:            "reviewer",
					Turn:            2,
					Lens:            "platform",
					Status:          "failed",
					KnownCost:       false,
					CostUSD:         0.75,
					ReadBackModels:  []string{"claude-haiku-4-5"},
					ReadBackEfforts: nil,
					Checks: []CheckResult{
						{Check: "2 model and effort", Pass: false, Detail: "wrong model for " + email},
					},
					Failure: "check 2 failed",
				},
				{
					Label:  "reviewer-3-actions",
					Role:   "reviewer",
					Turn:   3,
					Lens:   "actions",
					Status: "unrun",
				},
			},
			VerifierRan:  false,
			VerifierSeed: 999, // must be omitted when VerifierRan == false
		}

		findingsPath, stdoutLines, err := WriteRunOutputs(runDir, report, red)
		if err != nil {
			t.Fatalf("WriteRunOutputs: %v", err)
		}

		mdBytes, err := os.ReadFile(findingsPath)
		if err != nil {
			t.Fatalf("read findings.md: %v", err)
		}
		md := string(mdBytes)
		if !strings.Contains(md, "not verified:") {
			t.Fatalf("findings.md missing not verified status:\n%s", md)
		}
		if strings.Contains(md, "Check 4 refusals") || strings.Contains(md, "Refusals") {
			t.Fatalf("findings.md should omit refusals section when 0 refusals:\n%s", md)
		}
		if !strings.Contains(md, "claude-haiku-4-5") || !strings.Contains(md, "(missing)") {
			t.Fatalf("findings.md should call out mismatched model and (missing) effort on failed turn:\n%s", md)
		}
		if strings.Contains(md, "reviewer-3-actions: model=(missing)") {
			t.Fatalf("findings.md must skip Status==unrun turns from missing-entry warnings:\n%s", md)
		}
		if !strings.Contains(md, "wrong model for <account-email>") {
			t.Fatalf("findings.md did not include or redact CheckResult.Detail:\n%s", md)
		}

		jsonBytes, err := os.ReadFile(filepath.Join(runDir, "run.json"))
		if err != nil {
			t.Fatalf("read run.json: %v", err)
		}
		jsonStr := string(jsonBytes)
		if strings.Contains(jsonStr, `"verifier_seed"`) {
			t.Fatalf("run.json must omit verifier_seed when VerifierRan==false:\n%s", jsonStr)
		}
		if strings.Contains(jsonStr, ": null") {
			t.Fatalf("run.json must emit [] for empty slices, never null:\n%s", jsonStr)
		}
		if strings.Contains(strings.ToLower(jsonStr), "example.invalid") {
			t.Fatalf("run.json leaked email:\n%s", jsonStr)
		}

		if strings.ContainsAny(stdoutLines[0], "\r\n") {
			t.Fatalf("stdoutLines[0] must collapse \\r and \\n: %q", stdoutLines[0])
		}
		wantPrefix := "not verified: reviewer-2-platform failed: check 2 mismatch for <account-email>"
		if stdoutLines[0] != wantPrefix {
			t.Fatalf("stdoutLines[0] = %q, want %q", stdoutLines[0], wantPrefix)
		}
	})

	t.Run("handles multiline quotes, empty turns, fallback failure and dirty note, nil redactor, and empty runDir error", func(t *testing.T) {
		if _, _, err := WriteRunOutputs("   ", RunReport{}, nil); err == nil {
			t.Fatal("WriteRunOutputs with empty runDir expected error, got nil")
		}

		runDir := filepath.Join(t.TempDir(), "run3")
		f1 := makeTestFinding("f1", 1, "plain", "docs/p.md", 1, "blocker", "Multi-line quote finding", "Fix it")
		f1.Finding.Quote = "first line\r\nsecond line"
		fUnverif := makeTestFinding("f2", 1, "plain", "docs/p.md", 2, "polish", "Setup artifact claim", "Ignore")
		groups := AssembleReport(
			[]TrackedFinding{f1, fUnverif},
			map[string]Verdict{
				"f1": {ID: "f1", Truth: "true", Useful: true, NotUsefulReason: "none"},
				"f2": {ID: "f2", Truth: "unverifiable", Useful: false, NotUsefulReason: "setup artifact"},
			},
			nil,
			[]QuoteFailedItem{
				{Turn: 1, Lens: "plain", Index: 0, Finding: f1.Finding, Code: QuoteNoText},
				{Turn: 1, Lens: "plain", Index: 1, Finding: f1.Finding, Code: QuoteTooShort},
				{Turn: 1, Lens: "plain", Index: 2, Finding: f1.Finding, Code: QuoteNoFile},
				{Turn: 1, Lens: "plain", Index: 3, Finding: f1.Finding, Code: QuoteNotNear},
			},
		)
		report := RunReport{
			Verified:       false,
			CLIVersion:     "claude 2.1.0",
			Page:           "docs/p.md",
			Commit:         "HEAD",
			ResolvedCommit: "abc",
			DirtyTracked:   true,
			Groups:         groups,
		}
		findingsPath, stdoutLines, err := WriteRunOutputs(runDir, report, nil)
		if err != nil {
			t.Fatalf("WriteRunOutputs: %v", err)
		}
		mdBytes, err := os.ReadFile(findingsPath)
		if err != nil {
			t.Fatalf("read findings.md: %v", err)
		}
		md := string(mdBytes)
		for _, want := range []string{
			"not verified: verification failed",
			"working tree had uncommitted changes to other tracked files",
			"Model and effort: none (no turns ran)",
			"> first line",
			"> second line",
			"setup artifact",
			"no-text",
			"too-short",
			"no-file",
			"not-near",
		} {
			if !strings.Contains(md, want) {
				t.Errorf("findings.md missing %q", want)
			}
		}
		if stdoutLines[0] != "not verified: verification failed" {
			t.Fatalf("stdoutLines[0] = %q, want fallback message", stdoutLines[0])
		}

		// Also verify fallback failure text derived from failed TurnReport when Failures is empty.
		runDir4 := filepath.Join(t.TempDir(), "run4")
		_, stdoutLines4, err := WriteRunOutputs(runDir4, RunReport{
			Verified: false,
			Turns: []TurnReport{
				{Label: "reviewer-1-plain", Status: "failed", Failure: "timed out"},
			},
		}, nil)
		if err != nil {
			t.Fatalf("WriteRunOutputs run4: %v", err)
		}
		if stdoutLines4[0] != "not verified: reviewer-1-plain: timed out" {
			t.Fatalf("stdoutLines4[0] = %q, want turn failure fallback", stdoutLines4[0])
		}
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}
