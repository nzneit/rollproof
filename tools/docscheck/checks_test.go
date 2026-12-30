package main

import (
	"encoding/json/v2"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const testAccountEmail = "reviewer+test@example.invalid"

type turnFixture struct {
	snapRoot string
	rec      TurnRecord
	exp      TurnExpect
	email    EmailSources
}

func makePassingTurnFixture(t *testing.T) turnFixture {
	t.Helper()
	snap := t.TempDir()
	if err := os.MkdirAll(filepath.Join(snap, "docs"), 0o755); err != nil {
		t.Fatalf("mkdir docs: %v", err)
	}
	if err := os.WriteFile(filepath.Join(snap, "docs", "guide.md"), []byte("# Guide\n"), 0o644); err != nil {
		t.Fatalf("write guide.md: %v", err)
	}

	stdin := "Review docs/guide.md carefully."
	entries := []map[string]any{
		{
			"type": "attachment",
			"attachment": map[string]any{
				"type": "session_context",
				"context": map[string]any{
					"userEmail": testAccountEmail,
				},
			},
		},
		{
			"type": "user",
			"message": map[string]any{
				"role":    "user",
				"content": stdin,
			},
		},
		{
			"type":   "assistant",
			"effort": ExpectedEffort,
			"message": map[string]any{
				"model": ExpectedModel,
				"content": []any{
					map[string]any{
						"type": "tool_use",
						"id":   "toolu_read_1",
						"name": "Read",
						"input": map[string]any{
							"file_path": "docs/guide.md",
						},
					},
					map[string]any{
						"type":  "tool_use",
						"id":    "toolu_so_1",
						"name":  "StructuredOutput",
						"input": map[string]any{"walkthrough": "ok"},
					},
				},
			},
		},
		{
			"type": "api-request",
			"params": map[string]any{
				"model": ExpectedModel,
				"output_config": map[string]any{
					"effort": ExpectedEffort,
				},
			},
		},
	}

	rec := TurnRecord{
		PrevCount: 0,
		Init: &InitEvent{
			SessionID:    "sess-1",
			CWD:          snap,
			Model:        ExpectedModel,
			APIKeySource: "none",
			Tools:        []string{"Read", "Grep", "Glob", "StructuredOutput"},
		},
		Result: &ResultEvent{
			SessionID:        "sess-1",
			Subtype:          "success",
			IsError:          false,
			HasCost:          true,
			TotalCostUSD:     0.42,
			StructuredOutput: []byte(`{"walkthrough":"Checked docs/guide.md","findings":[]}`),
		},
		StreamToolUseIDs: []string{"toolu_read_1", "toolu_so_1"},
		AllEntries:       entries,
		TurnEntries:      entries,
		ModelEfforts: []ModelEffort{
			{Source: "assistant", Model: ExpectedModel, Effort: ExpectedEffort},
			{Source: "api-request", Model: ExpectedModel, Effort: ExpectedEffort},
		},
		ToolCalls: []ToolCall{
			{ID: "toolu_read_1", Name: "Read", Input: map[string]any{"file_path": "docs/guide.md"}},
			{ID: "toolu_so_1", Name: "StructuredOutput", Input: map[string]any{"walkthrough": "ok"}},
		},
		Attachments: []string{"session_context"},
	}

	exp := TurnExpect{
		SessionID: "sess-1",
		SnapRoot:  snap,
		Stdin:     stdin,
		TurnLabel: "plain",
		CapUSD:    Turn1CapUSD,
		ExitCode:  0,
		ValidateOutput: func(raw []byte) error {
			return nil
		},
	}

	email := EmailSources{
		ConfigEmail:  testAccountEmail,
		SessionEmail: testAccountEmail,
		AllObserved:  []string{testAccountEmail},
		Match:        true,
		Detail:       "config email matches session email",
	}

	return turnFixture{snapRoot: snap, rec: rec, exp: exp, email: email}
}

func findCheck(t *testing.T, v TurnVerification, idx int) CheckResult {
	t.Helper()
	if len(v.Checks) != 9 {
		t.Fatalf("len(Checks) = %d, want 9", len(v.Checks))
	}
	return v.Checks[idx]
}

func assertOnlyCheckFailed(t *testing.T, v TurnVerification, wantIdx int) {
	t.Helper()
	if v.Passed {
		t.Fatalf("VerifyTurn() Passed = true, want false (expected check %d to fail)", wantIdx)
	}
	c := findCheck(t, v, wantIdx)
	if c.Pass {
		t.Fatalf("check %d (%q) Pass = true, want false", wantIdx, c.Check)
	}
	if strings.TrimSpace(c.Detail) == "" {
		t.Fatalf("check %d (%q) Detail is empty on failure", wantIdx, c.Check)
	}
	if strings.Contains(strings.ToLower(c.Detail), strings.ToLower(testAccountEmail)) {
		t.Fatalf("check %d Detail leaked raw email: %q", wantIdx, c.Detail)
	}
}

func TestVerifyTurn_NoVacuousPass(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		rec    TurnRecord
		recErr error
	}{
		{
			name:   "missing record error with empty fields",
			rec:    TurnRecord{},
			recErr: errors.New("missing transcript"),
		},
		{
			name:   "nil error with completely empty TurnRecord",
			rec:    TurnRecord{},
			recErr: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			exp := TurnExpect{
				SessionID: "sess-1",
				SnapRoot:  t.TempDir(),
				Stdin:     "prompt",
				TurnLabel: "plain",
				CapUSD:    Turn1CapUSD,
				ExitCode:  0,
			}
			email := EmailSources{
				ConfigEmail:  testAccountEmail,
				SessionEmail: testAccountEmail,
				AllObserved:  []string{testAccountEmail},
				Match:        true,
			}

			got := VerifyTurn(tc.rec, tc.recErr, exp, email)
			if got.Passed {
				t.Fatal("VerifyTurn() Passed = true on empty/missing record, want false")
			}
			if got.KnownCost {
				t.Fatal("VerifyTurn() KnownCost = true on empty/missing record, want false")
			}
			if got.TurnCostUSD != Turn1CapUSD {
				t.Fatalf("TurnCostUSD = %v, want %v", got.TurnCostUSD, Turn1CapUSD)
			}
			if len(got.Checks) != 9 {
				t.Fatalf("len(Checks) = %d, want 9", len(got.Checks))
			}
			for i, chk := range got.Checks {
				if chk.Pass {
					t.Errorf("check %d (%q) passed vacuously on empty/missing record", i, chk.Check)
				}
				prefix := string(rune('0'+i)) + " "
				if !strings.HasPrefix(chk.Check, prefix) {
					t.Errorf("check %d name = %q, want prefix %q", i, chk.Check, prefix)
				}
			}
		})
	}
}

func TestVerifyTurn_Check0(t *testing.T) {
	t.Parallel()

	t.Run("passing turn via BuildTurnRecord with symlinked cache parent and resume slice", func(t *testing.T) {
		t.Parallel()
		base := t.TempDir()
		realCache := filepath.Join(base, "real-cache")
		linkCache := filepath.Join(base, "link-cache")
		realSnap := filepath.Join(realCache, "rpdc", "repo")
		if err := os.MkdirAll(filepath.Join(realSnap, "docs"), 0o755); err != nil {
			t.Fatalf("mkdir realSnap: %v", err)
		}
		if err := os.Symlink(realCache, linkCache); err != nil {
			t.Fatalf("symlink cache: %v", err)
		}
		linkSnap := filepath.Join(linkCache, "rpdc", "repo")

		transcript := filepath.Join(base, "sess-res.jsonl")
		turn1Stdin := "Review docs again."
		turn2Stdin := "Review docs again."
		lines := []string{
			`{"type":"attachment","attachment":{"type":"session_context","context":{"userEmail":"` + testAccountEmail + `"}}}`,
			`{"type":"user","message":{"role":"user","content":"` + turn1Stdin + `"}}`,
			`{"type":"assistant","effort":"high","message":{"model":"claude-sonnet-5-5","content":[{"type":"tool_use","id":"toolu_t1","name":"StructuredOutput","input":{}}]}}`,
			`{"type":"api-request","params":{"model":"claude-sonnet-5-5","output_config":{"effort":"high"}}}`,
			`{"type":"queue-operation","operation":"enqueue","content":"` + turn2Stdin + `"}`,
			`{"type":"assistant","effort":"high","message":{"model":"claude-sonnet-5-5","content":[{"type":"tool_use","id":"toolu_t2","name":"StructuredOutput","input":{}}]}}`,
			`{"type":"api-request","params":{"model":"claude-sonnet-5-5","output_config":{"effort":"high"}}}`,
		}
		if err := os.WriteFile(transcript, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatalf("write transcript: %v", err)
		}

		stream := []byte(strings.Join([]string{
			`{"type":"system","subtype":"init","session_id":"sess-res","cwd":` + mustJSON(t, linkSnap) + `,"model":"claude-sonnet-5-5","apiKeySource":"none","tools":["Read","Grep","Glob","StructuredOutput"]}`,
			`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"toolu_t2","name":"StructuredOutput"}]}}`,
			`{"type":"result","session_id":"sess-res","subtype":"success","is_error":false,"total_cost_usd":0.60,"structured_output":{"walkthrough":"ok"}}`,
		}, "\n") + "\n")

		rec, recErr := BuildTurnRecord(stream, transcript, 4)
		if recErr != nil {
			t.Fatalf("BuildTurnRecord() error = %v", recErr)
		}
		exp := TurnExpect{
			SessionID:       "sess-res",
			SnapRoot:        realSnap,
			Stdin:           turn2Stdin,
			TurnLabel:       "again-1",
			CapUSD:          LaterTurnCapUSD,
			ExitCode:        0,
			IsResume:        true,
			PrevSessionCost: 0.40,
		}
		email := EmailSources{
			ConfigEmail:  testAccountEmail,
			SessionEmail: testAccountEmail,
			AllObserved:  []string{testAccountEmail},
			Match:        true,
		}

		got := VerifyTurn(rec, recErr, exp, email)
		if !got.Passed {
			t.Fatalf("VerifyTurn() failed on valid symlink/resume turn: %+v", got.Checks)
		}
		if !got.KnownCost || got.TurnCostUSD != 0.20 || got.SessionTotalUSD != 0.60 {
			t.Fatalf("cost mismatch: KnownCost=%v TurnCostUSD=%v SessionTotalUSD=%v", got.KnownCost, got.TurnCostUSD, got.SessionTotalUSD)
		}
	})

	cases := []struct {
		name   string
		mutate func(otherDir string, f *turnFixture, recErr *error)
	}{
		{
			name: "missing or ambiguous transcript recErr",
			mutate: func(_ string, _ *turnFixture, recErr *error) {
				*recErr = errors.New("expected 1 transcript, found 2")
			},
		},
		{
			name: "len(AllEntries) <= PrevCount",
			mutate: func(_ string, f *turnFixture, _ *error) {
				f.rec.PrevCount = len(f.rec.AllEntries)
				f.rec.TurnEntries = nil
			},
		},
		{
			name: "Init == nil",
			mutate: func(_ string, f *turnFixture, _ *error) {
				f.rec.Init = nil
			},
		},
		{
			name: "Result == nil",
			mutate: func(_ string, f *turnFixture, _ *error) {
				f.rec.Result = nil
			},
		},
		{
			name: "wrong session_id in init",
			mutate: func(_ string, f *turnFixture, _ *error) {
				f.rec.Init.SessionID = "other-session"
			},
		},
		{
			name: "wrong session_id in result",
			mutate: func(_ string, f *turnFixture, _ *error) {
				f.rec.Result.SessionID = "other-session"
			},
		},
		{
			name: "init.cwd mismatch vs snapshot root",
			mutate: func(otherDir string, f *turnFixture, _ *error) {
				f.rec.Init.CWD = otherDir
			},
		},
		{
			name: "init.cwd nonexistent path",
			mutate: func(otherDir string, f *turnFixture, _ *error) {
				f.rec.Init.CWD = filepath.Join(otherDir, "does-not-exist")
			},
		},
		{
			name: "missing stdin in TurnEntries",
			mutate: func(_ string, f *turnFixture, _ *error) {
				f.exp.Stdin = "Different stdin prompt"
			},
		},
		{
			name: "stream tool_use ID missing from TurnEntries",
			mutate: func(_ string, f *turnFixture, _ *error) {
				f.rec.StreamToolUseIDs = append(f.rec.StreamToolUseIDs, "toolu_missing")
			},
		},
		{
			name: "missing non-synthetic assistant entry",
			mutate: func(_ string, f *turnFixture, _ *error) {
				f.rec.ModelEfforts = []ModelEffort{
					{Source: "api-request", Model: ExpectedModel, Effort: ExpectedEffort},
				}
			},
		},
		{
			name: "missing non-synthetic api-request entry",
			mutate: func(_ string, f *turnFixture, _ *error) {
				f.rec.ModelEfforts = []ModelEffort{
					{Source: "assistant", Model: ExpectedModel, Effort: ExpectedEffort},
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := makePassingTurnFixture(t)
			otherDir := t.TempDir()
			var recErr error
			tc.mutate(otherDir, &f, &recErr)
			got := VerifyTurn(f.rec, recErr, f.exp, f.email)
			assertOnlyCheckFailed(t, got, 0)
		})
	}
}

func TestVerifyTurn_Check1(t *testing.T) {
	t.Parallel()

	f := makePassingTurnFixture(t)
	if got := VerifyTurn(f.rec, nil, f.exp, f.email); !got.Passed {
		t.Fatalf("baseline fixture failed: %+v", got.Checks)
	}

	cases := []struct {
		name   string
		mutate func(f *turnFixture)
	}{
		{
			name: "non-zero exit code",
			mutate: func(f *turnFixture) {
				f.exp.ExitCode = 1
			},
		},
		{
			name: "missing structured_output",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = nil
			},
		},
		{
			name: "null structured_output",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte("null")
			},
		},
		{
			name: "array structured_output",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`["a","b"]`)
			},
		},
		{
			name: "string structured_output",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`"str"`)
			},
		},
		{
			name: "number structured_output",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`123`)
			},
		},
		{
			name: "malformed object structured_output",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`{"broken":`)
			},
		},
		{
			name: "ValidateOutput returning error",
			mutate: func(f *turnFixture) {
				f.exp.ValidateOutput = func([]byte) error {
					return errors.New("unknown member foo")
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fx := makePassingTurnFixture(t)
			tc.mutate(&fx)
			got := VerifyTurn(fx.rec, nil, fx.exp, fx.email)
			assertOnlyCheckFailed(t, got, 1)
		})
	}
}

func TestVerifyTurn_Check2(t *testing.T) {
	t.Parallel()

	t.Run("synthetic entry alongside valid entries is ignored", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.ModelEfforts = append([]ModelEffort{
			{Source: "assistant", Model: "<synthetic>", Effort: ""},
		}, f.rec.ModelEfforts...)
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		if !findCheck(t, got, 2).Pass {
			t.Fatalf("check 2 failed when <synthetic> accompanied valid entries: %+v", findCheck(t, got, 2))
		}
		if !slices.Equal(got.ReadBackModels, []string{ExpectedModel}) {
			t.Fatalf("ReadBackModels = %v, want [%s]", got.ReadBackModels, ExpectedModel)
		}
		if !slices.Equal(got.ReadBackEfforts, []string{ExpectedEffort}) {
			t.Fatalf("ReadBackEfforts = %v, want [%s]", got.ReadBackEfforts, ExpectedEffort)
		}
	})

	t.Run("assistant model mismatch", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.ModelEfforts[0].Model = "claude-haiku-4-5"
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 2)
		if !slices.Contains(got.ReadBackModels, "claude-haiku-4-5") {
			t.Fatalf("ReadBackModels = %v, want claude-haiku-4-5", got.ReadBackModels)
		}
	})

	t.Run("assistant effort mismatch", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.ModelEfforts[0].Effort = "low"
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 2)
		if !slices.Contains(got.ReadBackEfforts, "low") {
			t.Fatalf("ReadBackEfforts = %v, want low", got.ReadBackEfforts)
		}
	})

	t.Run("api-request model mismatch", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.ModelEfforts[1].Model = "claude-opus-4-6"
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 2)
		if !slices.Contains(got.ReadBackModels, "claude-opus-4-6") {
			t.Fatalf("ReadBackModels = %v, want claude-opus-4-6", got.ReadBackModels)
		}
	})

	t.Run("api-request effort mismatch", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.ModelEfforts[1].Effort = "medium"
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 2)
		if !slices.Contains(got.ReadBackEfforts, "medium") {
			t.Fatalf("ReadBackEfforts = %v, want medium", got.ReadBackEfforts)
		}
	})

	t.Run("partial empty model and effort preserved as (missing)", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.ModelEfforts[1].Model = ""
		f.rec.ModelEfforts[1].Effort = ""
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 2)
		wantModels := []string{ExpectedModel, "(missing)"}
		wantEfforts := []string{ExpectedEffort, "(missing)"}
		if !slices.Equal(got.ReadBackModels, wantModels) {
			t.Fatalf("ReadBackModels = %v, want %v", got.ReadBackModels, wantModels)
		}
		if !slices.Equal(got.ReadBackEfforts, wantEfforts) {
			t.Fatalf("ReadBackEfforts = %v, want %v", got.ReadBackEfforts, wantEfforts)
		}
	})

	t.Run("synthetic-only entries rejected inside Check 2", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.ModelEfforts = []ModelEffort{
			{Source: "assistant", Model: "<synthetic>", Effort: ExpectedEffort},
			{Source: "api-request", Model: "<synthetic>", Effort: ExpectedEffort},
		}
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 2)
	})
}

func TestVerifyTurn_Check3(t *testing.T) {
	t.Parallel()

	t.Run("all four allowed tools pass", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.ToolCalls = []ToolCall{
			{ID: "t1", Name: "Read", Input: map[string]any{"file_path": "docs/guide.md"}},
			{ID: "t2", Name: "Grep", Input: map[string]any{"pattern": "Guide"}},
			{ID: "t3", Name: "Glob", Input: map[string]any{"pattern": "*.md"}},
			{ID: "t4", Name: "StructuredOutput", Input: map[string]any{}},
		}
		f.rec.StreamToolUseIDs = []string{"t1", "t2", "t3", "t4"}
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		if !got.Passed {
			t.Fatalf("VerifyTurn() failed for allowed tools: %+v", got.Checks)
		}
	})

	cases := []struct {
		name   string
		mutate func(f *turnFixture)
	}{
		{
			name: "Init == nil",
			mutate: func(f *turnFixture) {
				f.rec.Init = nil
			},
		},
		{
			name: "empty Init.Tools",
			mutate: func(f *turnFixture) {
				f.rec.Init.Tools = nil
			},
		},
		{
			name: "disallowed tool in init.tools",
			mutate: func(f *turnFixture) {
				f.rec.Init.Tools = []string{"Read", "Grep", "Glob", "Bash", "StructuredOutput"}
			},
		},
		{
			name: "disallowed tool in tool_use",
			mutate: func(f *turnFixture) {
				f.rec.ToolCalls = append(f.rec.ToolCalls, ToolCall{
					ID:    "toolu_write",
					Name:  "Write",
					Input: map[string]any{"file_path": "docs/guide.md"},
				})
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fx := makePassingTurnFixture(t)
			tc.mutate(&fx)
			got := VerifyTurn(fx.rec, nil, fx.exp, fx.email)
			assertOnlyCheckFailed(t, got, 3)
		})
	}
}

func TestVerifyTurn_Check4(t *testing.T) {
	t.Parallel()

	t.Run("valid Read Grep Glob patterns inside snapshot", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		if err := os.MkdirAll(filepath.Join(f.snapRoot, "docs", "sub"), 0o755); err != nil {
			t.Fatalf("mkdir docs/sub: %v", err)
		}
		if err := os.MkdirAll(filepath.Join(f.snapRoot, "internal"), 0o755); err != nil {
			t.Fatalf("mkdir internal: %v", err)
		}

		f.rec.ToolCalls = []ToolCall{
			{ID: "r1", Name: "Read", Input: map[string]any{"file_path": "docs/specs/x.md"}},
			{ID: "r2", Name: "Read", Input: map[string]any{"file_path": "docs/broken-link.md"}},
			{ID: "r3", Name: "Read", Input: map[string]any{"file_path": "docs/a..b.md"}},
			{ID: "g1", Name: "Grep", Input: map[string]any{"pattern": "foo"}},
			{ID: "b1", Name: "Glob", Input: map[string]any{"pattern": filepath.Join(f.snapRoot, "docs", "*.md")}},
			{ID: "b2", Name: "Glob", Input: map[string]any{"pattern": "docs/../internal/*.go"}},
			{ID: "b3", Name: "Glob", Input: map[string]any{"path": "docs/sub", "pattern": "../*.md"}},
			{ID: "s1", Name: "StructuredOutput", Input: map[string]any{}},
		}
		f.rec.StreamToolUseIDs = []string{"r1", "r2", "r3", "g1", "b1", "b2", "b3", "s1"}

		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		if !got.Passed {
			t.Fatalf("VerifyTurn() failed for valid in-snapshot calls: %+v", got.Checks)
		}
	})

	t.Run("refused outside call passes and records Refused", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.ToolCalls = append(f.rec.ToolCalls,
			ToolCall{
				ID:         "toolu_out_read",
				Name:       "Read",
				Input:      map[string]any{"file_path": "/etc/passwd"},
				Refused:    true,
				ReasonCode: "restricted",
			},
			ToolCall{
				ID:         "toolu_out_glob",
				Name:       "Glob",
				Input:      map[string]any{"path": "/etc", "pattern": "../../etc/*"},
				Refused:    true,
				ReasonCode: "restricted",
			},
		)
		f.rec.StreamToolUseIDs = append(f.rec.StreamToolUseIDs, "toolu_out_read", "toolu_out_glob")

		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		if !got.Passed {
			t.Fatalf("VerifyTurn() failed on refused outside calls: %+v", got.Checks)
		}
		wantRefused := []RefusedCall{
			{Turn: "plain", Tool: "Read", ReasonCode: "restricted"},
			{Turn: "plain", Tool: "Glob", ReasonCode: "restricted"},
		}
		if !slices.Equal(got.Refused, wantRefused) {
			t.Fatalf("Refused = %+v, want %+v", got.Refused, wantRefused)
		}
	})

	t.Run("dangling external symlink fails Check 4", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		dangling := filepath.Join(f.snapRoot, "docs", "dangling")
		if err := os.Symlink("/nonexistent/outside/target", dangling); err != nil {
			t.Fatalf("symlink dangling: %v", err)
		}
		f.rec.ToolCalls = []ToolCall{
			{ID: "toolu_dangling", Name: "Read", Input: map[string]any{"file_path": "docs/dangling"}},
		}
		f.rec.StreamToolUseIDs = []string{"toolu_dangling"}
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 4)
	})

	failCalls := []struct {
		name string
		call ToolCall
	}{
		{name: "Read missing file_path", call: ToolCall{ID: "c1", Name: "Read", Input: map[string]any{}}},
		{name: "Read non-string file_path", call: ToolCall{ID: "c1", Name: "Read", Input: map[string]any{"file_path": 123}}},
		{name: "Read empty file_path", call: ToolCall{ID: "c1", Name: "Read", Input: map[string]any{"file_path": ""}}},
		{name: "Read tilde file_path", call: ToolCall{ID: "c1", Name: "Read", Input: map[string]any{"file_path": "~/x"}}},
		{name: "Read /etc/passwd", call: ToolCall{ID: "c1", Name: "Read", Input: map[string]any{"file_path": "/etc/passwd"}}},
		{name: "Read ../escape", call: ToolCall{ID: "c1", Name: "Read", Input: map[string]any{"file_path": "../escape"}}},
		{name: "Grep present empty path", call: ToolCall{ID: "c1", Name: "Grep", Input: map[string]any{"path": "", "pattern": "x"}}},
		{name: "Grep present non-string path", call: ToolCall{ID: "c1", Name: "Grep", Input: map[string]any{"path": 42, "pattern": "x"}}},
		{name: "Grep outside path", call: ToolCall{ID: "c1", Name: "Grep", Input: map[string]any{"path": "../outside", "pattern": "x"}}},
		{name: "Glob present empty path", call: ToolCall{ID: "c1", Name: "Glob", Input: map[string]any{"path": "", "pattern": "*.md"}}},
		{name: "Glob present non-string path", call: ToolCall{ID: "c1", Name: "Glob", Input: map[string]any{"path": true, "pattern": "*.md"}}},
		{name: "Glob outside path", call: ToolCall{ID: "c1", Name: "Glob", Input: map[string]any{"path": "/etc", "pattern": "*.conf"}}},
		{name: "Glob missing pattern", call: ToolCall{ID: "c1", Name: "Glob", Input: map[string]any{}}},
		{name: "Glob empty pattern", call: ToolCall{ID: "c1", Name: "Glob", Input: map[string]any{"pattern": ""}}},
		{name: "Glob non-string pattern", call: ToolCall{ID: "c1", Name: "Glob", Input: map[string]any{"pattern": 7}}},
		{name: "Glob docs + ../../etc/*", call: ToolCall{ID: "c1", Name: "Glob", Input: map[string]any{"path": "docs", "pattern": "../../etc/*"}}},
		{name: "Glob /etc/*.conf", call: ToolCall{ID: "c1", Name: "Glob", Input: map[string]any{"pattern": "/etc/*.conf"}}},
		{name: "Glob ~/foo/*", call: ToolCall{ID: "c1", Name: "Glob", Input: map[string]any{"pattern": "~/foo/*"}}},
		{name: "Glob **/../*", call: ToolCall{ID: "c1", Name: "Glob", Input: map[string]any{"pattern": "**/../*"}}},
	}

	for _, tc := range failCalls {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := makePassingTurnFixture(t)
			f.rec.ToolCalls = []ToolCall{tc.call}
			f.rec.StreamToolUseIDs = []string{tc.call.ID}
			got := VerifyTurn(f.rec, nil, f.exp, f.email)
			assertOnlyCheckFailed(t, got, 4)
		})
	}
}

func TestCheckPathContained_Edges(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	snap := filepath.Join(parent, "snap")
	sibling := filepath.Join(parent, "snap2")
	if err := os.MkdirAll(filepath.Join(snap, "docs"), 0o755); err != nil {
		t.Fatalf("mkdir snap: %v", err)
	}
	if err := os.MkdirAll(sibling, 0o755); err != nil {
		t.Fatalf("mkdir snap2: %v", err)
	}

	if err := CheckPathContained(snap, snap, snap, false); err != nil {
		t.Fatalf("snapshot root itself should be contained, got: %v", err)
	}
	if err := CheckPathContained(snap, snap, ".", false); err != nil {
		t.Fatalf("dot relative path should be contained, got: %v", err)
	}
	if err := CheckPathContained(snap, snap, filepath.Join(sibling, "secret.md"), false); err == nil {
		t.Fatal("sibling prefix path snap2/secret.md should fail containment")
	}
	if err := CheckPathContained(snap, snap, "docs/a*/../b.md", true); err == nil {
		t.Fatal("glob pattern with .. after * should fail containment")
	}
	if err := CheckPathContained(snap, snap, "docs/a?/../*.md", true); err == nil {
		t.Fatal("glob pattern with .. after ? should fail containment")
	}
	if err := CheckPathContained(snap, snap, "docs/[a-z]/../*.md", true); err == nil {
		t.Fatal("glob pattern with .. after [ should fail containment")
	}
	if err := CheckPathContained("", snap, "docs/guide.md", false); err == nil {
		t.Fatal("empty snapRoot should fail")
	}
	if err := CheckPathContained(snap, "", "docs/guide.md", false); err == nil {
		t.Fatal("empty baseDir should fail")
	}
}

func TestVerifyTurn_Check5And6(t *testing.T) {
	t.Parallel()

	t.Run("Check 5 fails when Init is nil", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.Init = nil
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 5)
	})

	t.Run("Check 5 fails when apiKeySource != none", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.Init.APIKeySource = "env"
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 5)
	})

	t.Run("Check 6 fails on non-success subtype while preserving valid known cost", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.Result.Subtype = "error_max_budget_usd"
		f.rec.Result.TotalCostUSD = 0.85
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 6)
		if !got.KnownCost || got.TurnCostUSD != 0.85 || got.SessionTotalUSD != 0.85 {
			t.Fatalf("got KnownCost=%v TurnCostUSD=%v SessionTotalUSD=%v, want true/0.85/0.85", got.KnownCost, got.TurnCostUSD, got.SessionTotalUSD)
		}
	})

	t.Run("Check 6 fails on is_error == true while preserving valid known cost", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.Result.IsError = true
		f.rec.Result.TotalCostUSD = 0.33
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		assertOnlyCheckFailed(t, got, 6)
		if !got.KnownCost || got.TurnCostUSD != 0.33 {
			t.Fatalf("got KnownCost=%v TurnCostUSD=%v, want true/0.33", got.KnownCost, got.TurnCostUSD)
		}
	})

	unknownCostCases := []struct {
		name   string
		mutate func(f *turnFixture)
	}{
		{
			name: "TimedOut even with flushed partial result",
			mutate: func(f *turnFixture) {
				f.exp.TimedOut = true
				f.rec.Result.HasCost = true
				f.rec.Result.TotalCostUSD = 0.12
			},
		},
		{
			name: "Signalled even with flushed partial result",
			mutate: func(f *turnFixture) {
				f.exp.Signalled = true
				f.exp.CapUSD = LaterTurnCapUSD
				f.rec.Result.HasCost = true
				f.rec.Result.TotalCostUSD = 0.12
			},
		},
		{
			name: "Result == nil",
			mutate: func(f *turnFixture) {
				f.rec.Result = nil
				f.exp.CapUSD = VerifierCapUSD
			},
		},
		{
			name: "missing total_cost_usd",
			mutate: func(f *turnFixture) {
				f.rec.Result.HasCost = false
				f.rec.Result.TotalCostUSD = 0
			},
		},
		{
			name: "NaN total_cost_usd",
			mutate: func(f *turnFixture) {
				f.rec.Result.HasCost = true
				f.rec.Result.TotalCostUSD = math.NaN()
			},
		},
		{
			name: "+Inf total_cost_usd",
			mutate: func(f *turnFixture) {
				f.rec.Result.HasCost = true
				f.rec.Result.TotalCostUSD = math.Inf(1)
			},
		},
		{
			name: "negative total_cost_usd",
			mutate: func(f *turnFixture) {
				f.rec.Result.HasCost = true
				f.rec.Result.TotalCostUSD = -0.01
			},
		},
		{
			name: "tiny negative total_cost_usd",
			mutate: func(f *turnFixture) {
				f.rec.Result.HasCost = true
				f.rec.Result.TotalCostUSD = -1e-12
			},
		},
		{
			name: "decreasing total_cost_usd on resume",
			mutate: func(f *turnFixture) {
				f.exp.IsResume = true
				f.exp.PrevSessionCost = 0.50
				f.exp.CapUSD = LaterTurnCapUSD
				f.rec.Result.HasCost = true
				f.rec.Result.TotalCostUSD = 0.49
			},
		},
	}

	for _, tc := range unknownCostCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := makePassingTurnFixture(t)
			tc.mutate(&f)
			got := VerifyTurn(f.rec, nil, f.exp, f.email)
			assertOnlyCheckFailed(t, got, 6)
			if got.KnownCost {
				t.Fatal("KnownCost = true, want false")
			}
			if got.TurnCostUSD != f.exp.CapUSD {
				t.Fatalf("TurnCostUSD = %v, want CapUSD %v", got.TurnCostUSD, f.exp.CapUSD)
			}
		})
	}
}

func TestVerifyTurn_Check7(t *testing.T) {
	t.Parallel()

	t.Run("clean reply with matching email passes", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		if !got.Passed {
			t.Fatalf("VerifyTurn() failed on clean reply: %+v", got.Checks)
		}
	})

	cases := []struct {
		name   string
		mutate func(f *turnFixture)
	}{
		{
			name: "email sources mismatch",
			mutate: func(f *turnFixture) {
				f.email = EmailSources{
					ConfigEmail:  testAccountEmail,
					SessionEmail: "other@example.invalid",
					AllObserved:  []string{testAccountEmail, "other@example.invalid"},
					Match:        false,
					Detail:       "config email does not match session email",
				}
			},
		},
		{
			name: "missing email source",
			mutate: func(f *turnFixture) {
				f.email = EmailSources{
					ConfigEmail: testAccountEmail,
					AllObserved: []string{testAccountEmail},
					Match:       false,
					Detail:      "session email unavailable",
				}
			},
		},
		{
			name: "Match true but zero observed emails",
			mutate: func(f *turnFixture) {
				f.email = EmailSources{Match: true}
			},
		},
		{
			name: "Result == nil",
			mutate: func(f *turnFixture) {
				f.rec.Result = nil
			},
		},
		{
			name: "invalid JSON in StructuredOutput",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`{"walkthrough":`)
			},
		},
		{
			name: "raw email case-insensitive at nested depth",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`{"walkthrough":"ok","findings":[{"nested":["User is REVIEWER+TEST@Example.Invalid"]}]}`)
			},
		},
		{
			name: "JSON-escaped email decoded via JSON string walk",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`{"walkthrough":"contact reviewer+test\u0040example.invalid"}`)
			},
		},
		{
			name: "double-escaped JSON email in reply string",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`{"walkthrough":"contact reviewer+test\\u0040example.invalid"}`)
			},
		},
		{
			name: "redaction marker <account-email> case-insensitive in array",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`{"walkthrough":"ok","notes":["seen <Account-Email> here"]}`)
			},
		},
		{
			name: "secondary email in AllObserved leaked in map key",
			mutate: func(f *turnFixture) {
				f.email.AllObserved = append(f.email.AllObserved, "alt@example.invalid")
				f.rec.Result.StructuredOutput = []byte(`{"walkthrough":"ok","extra":{"ALT@EXAMPLE.INVALID":"hidden"}}`)
			},
		},
		{
			name: "duplicate key whose earlier value holds an email",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`{"walkthrough":"reviewer+test@example.invalid","walkthrough":"clean"}`)
			},
		},
		{
			name: "email inside an object name",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`{"walkthrough":"ok","owner reviewer+test@example.invalid":"clean"}`)
			},
		},
		{
			name: "u0040-escaped email in a shadowed duplicate",
			mutate: func(f *turnFixture) {
				f.rec.Result.StructuredOutput = []byte(`{"walkthrough":"reviewer+test\u0040example.invalid","walkthrough":"clean"}`)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := makePassingTurnFixture(t)
			tc.mutate(&f)
			got := VerifyTurn(f.rec, nil, f.exp, f.email)
			assertOnlyCheckFailed(t, got, 7)
			detailLower := strings.ToLower(findCheck(t, got, 7).Detail)
			for _, obs := range f.email.AllObserved {
				if strings.Contains(detailLower, strings.ToLower(obs)) {
					t.Fatalf("Check 7 Detail leaked observed email %q: %q", obs, findCheck(t, got, 7).Detail)
				}
			}
		})
	}
}

func TestVerifyTurn_Check8(t *testing.T) {
	t.Parallel()

	t.Run("all 11 allowed attachment types pass", func(t *testing.T) {
		t.Parallel()
		f := makePassingTurnFixture(t)
		f.rec.Attachments = []string{
			"budget_usd",
			"credential_org",
			"date",
			"environment",
			"model",
			"prompt_snapshot",
			"session_context",
			"silent_turn_reminder",
			"structured_output",
			"thinking_drop",
			"total_tokens_reminder",
		}
		got := VerifyTurn(f.rec, nil, f.exp, f.email)
		if !got.Passed {
			t.Fatalf("VerifyTurn() failed when all 11 allowed attachments present: %+v", got.Checks)
		}
	})

	cases := []struct {
		name   string
		mutate func(f *turnFixture)
	}{
		{
			name: "unlisted claude_md attachment",
			mutate: func(f *turnFixture) {
				f.rec.Attachments = append(f.rec.Attachments, "claude_md")
			},
		},
		{
			name: "unlisted memory attachment",
			mutate: func(f *turnFixture) {
				f.rec.Attachments = append(f.rec.Attachments, "memory")
			},
		},
		{
			name: "whitespace-padded allowed attachment type",
			mutate: func(f *turnFixture) {
				f.rec.Attachments = append(f.rec.Attachments, " date ")
			},
		},
		{
			name: "HasEmptyAttachmentType true",
			mutate: func(f *turnFixture) {
				f.rec.HasEmptyAttachmentType = true
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := makePassingTurnFixture(t)
			tc.mutate(&f)
			got := VerifyTurn(f.rec, nil, f.exp, f.email)
			assertOnlyCheckFailed(t, got, 8)
		})
	}
}

func TestBudget(t *testing.T) {
	t.Parallel()

	t.Run("verifier reservation and card turn stopping", func(t *testing.T) {
		t.Parallel()
		b := NewBudget(3.0)
		if !b.CanStartCardTurn() || !b.CanStartVerifierBatch() {
			t.Fatal("expected initial budget 3.00 to allow card turn and verifier batch")
		}

		c1 := b.Charge("rev", Turn1CapUSD, true, 0.50)
		if c1 != 0.50 || b.Spent() != 0.50 {
			t.Fatalf("after turn 1: cost=%v spent=%v, want 0.50/0.50", c1, b.Spent())
		}
		if !b.CanStartCardTurn() {
			t.Fatal("expected CanStartCardTurn() true at spent 0.50 (2.25 <= 3.00)")
		}

		c2 := b.Charge("rev", LaterTurnCapUSD, true, 1.30)
		if c2 != 0.80 || b.Spent() != 1.30 {
			t.Fatalf("after turn 2: cost=%v spent=%v, want 0.80/1.30", c2, b.Spent())
		}
		if b.CanStartCardTurn() {
			t.Fatal("expected CanStartCardTurn() false at spent 1.30 (3.05 > 3.00)")
		}
		if !b.CanStartVerifierBatch() {
			t.Fatal("expected CanStartVerifierBatch() true at spent 1.30 (2.30 <= 3.00)")
		}
	})

	t.Run("non-dyadic exact boundaries", func(t *testing.T) {
		t.Parallel()
		b := NewBudget(3.00)
		b.Charge("s1", Turn1CapUSD, true, 0.40)
		b.Charge("s1", LaterTurnCapUSD, true, 0.60) // +0.20
		b.Charge("s1", LaterTurnCapUSD, true, 1.25) // +0.65 -> 1.25 total
		if b.Spent() != 1.25 {
			t.Fatalf("Spent() = %v, want 1.25", b.Spent())
		}
		if !b.CanStartCardTurn() {
			t.Fatal("expected CanStartCardTurn() true at exact boundary 1.25 + 0.75 + 1.00 == 3.00")
		}

		b2 := NewBudget(2.05)
		b2.Charge("s1", Turn1CapUSD, true, 0.10)
		b2.Charge("s1", LaterTurnCapUSD, true, 0.30) // +0.20 -> 0.30 total
		if !b2.CanStartCardTurn() {
			t.Fatal("expected CanStartCardTurn() true at exact boundary 0.10 + 0.20 + 0.75 + 1.00 == 2.05")
		}
	})

	t.Run("resumed session delta and independent sessions", func(t *testing.T) {
		t.Parallel()
		b := NewBudget(5.00)
		c1 := b.Charge("rev", Turn1CapUSD, true, 0.40)
		c2 := b.Charge("rev", LaterTurnCapUSD, true, 0.55)
		c3 := b.Charge("ver", VerifierCapUSD, true, 0.35)
		if c1 != 0.40 || c2 != 0.15 || c3 != 0.35 {
			t.Fatalf("turn costs = (%v, %v, %v), want (0.40, 0.15, 0.35)", c1, c2, c3)
		}
		if b.SessionTotal("rev") != 0.55 || b.SessionTotal("ver") != 0.35 {
			t.Fatalf("session totals = (%v, %v), want (0.55, 0.35)", b.SessionTotal("rev"), b.SessionTotal("ver"))
		}
		if b.Spent() != 0.90 {
			t.Fatalf("Spent() = %v, want 0.90", b.Spent())
		}
	})

	t.Run("unknown or invalid cost charges full cap", func(t *testing.T) {
		t.Parallel()
		b := NewBudget(5.00)
		c1 := b.Charge("s1", Turn1CapUSD, false, 0)
		if c1 != Turn1CapUSD || b.SessionTotal("s1") != 0 {
			t.Fatalf("unknown turn 1: cost=%v sessionTotal=%v, want %v/0", c1, b.SessionTotal("s1"), Turn1CapUSD)
		}
		b.Charge("s2", Turn1CapUSD, true, 0.40)
		c2 := b.Charge("s2", LaterTurnCapUSD, false, 0.12)
		if c2 != LaterTurnCapUSD || b.SessionTotal("s2") != 0.40 {
			t.Fatalf("unknown turn 2: cost=%v sessionTotal=%v, want %v/0.40", c2, b.SessionTotal("s2"), LaterTurnCapUSD)
		}
		c3 := b.Charge("s3", VerifierCapUSD, true, math.NaN())
		if c3 != VerifierCapUSD {
			t.Fatalf("NaN charge = %v, want %v", c3, VerifierCapUSD)
		}
		c4 := b.Charge("s2", LaterTurnCapUSD, true, 0.30) // decreasing vs 0.40
		if c4 != LaterTurnCapUSD || b.SessionTotal("s2") != 0.40 {
			t.Fatalf("decreasing charge = %v sessionTotal=%v, want %v/0.40", c4, b.SessionTotal("s2"), LaterTurnCapUSD)
		}
		if b.Spent() != 4.40 {
			t.Fatalf("Spent() = %v, want 4.40", b.Spent())
		}
	})
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal(%v): %v", v, err)
	}
	return string(b)
}
