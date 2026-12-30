package main

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestParseJSONLFile_2MBLineAndCount(t *testing.T) {
	t.Parallel()

	t.Run("missing file count returns 0 without error", func(t *testing.T) {
		t.Parallel()
		missing := filepath.Join(t.TempDir(), "missing.jsonl")
		cnt, err := CountJSONLLines(missing)
		if err != nil {
			t.Fatalf("CountJSONLLines(missing) error = %v", err)
		}
		if cnt != 0 {
			t.Fatalf("CountJSONLLines(missing) = %d, want 0", cnt)
		}
		if _, err := ParseJSONLFile(missing); err == nil {
			t.Fatal("ParseJSONLFile(missing) expected error, got nil")
		}
		if _, err := CountJSONLLines(""); err == nil {
			t.Fatal("CountJSONLLines(\"\") expected error, got nil")
		}
		if _, err := ParseJSONLFile(""); err == nil {
			t.Fatal("ParseJSONLFile(\"\") expected error, got nil")
		}
	})

	t.Run("2MB line without length cap", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		p := filepath.Join(dir, "big.jsonl")
		big := strings.Repeat("x", 2*1024*1024+123)
		line := `{"type":"tool_result","payload":"` + big + `"}`
		if err := os.WriteFile(p, []byte(line), 0o600); err != nil {
			t.Fatalf("write big.jsonl: %v", err)
		}

		cnt, err := CountJSONLLines(p)
		if err != nil {
			t.Fatalf("CountJSONLLines(big) error = %v", err)
		}
		if cnt != 1 {
			t.Fatalf("CountJSONLLines(big) = %d, want 1", cnt)
		}

		entries, err := ParseJSONLFile(p)
		if err != nil {
			t.Fatalf("ParseJSONLFile(big) error = %v", err)
		}
		if len(entries) != 1 {
			t.Fatalf("len(entries) = %d, want 1", len(entries))
		}
		if got, _ := entries[0]["payload"].(string); len(got) != len(big) {
			t.Fatalf("payload len = %d, want %d", len(got), len(big))
		}
	})

	t.Run("blank lines CRLF missing trailing newline duplicate names invalid UTF-8", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		p := filepath.Join(dir, "mixed.jsonl")
		raw := []byte(
			"\r\n" +
				`{"type":"user","k":1,"k":2}` + "\r\n" +
				"   \t  \n" +
				"{\"type\":\"assistant\",\"snippet\":\"bad-\xff-utf8\"}" + "\n" +
				"\n" +
				`{"type":"result"}`,
		)
		if err := os.WriteFile(p, raw, 0o600); err != nil {
			t.Fatalf("write mixed.jsonl: %v", err)
		}

		cnt, err := CountJSONLLines(p)
		if err != nil {
			t.Fatalf("CountJSONLLines() error = %v", err)
		}
		entries, err := ParseJSONLFile(p)
		if err != nil {
			t.Fatalf("ParseJSONLFile() error = %v", err)
		}
		if cnt != len(entries) || cnt != 3 {
			t.Fatalf("cnt=%d len(entries)=%d, want both 3", cnt, len(entries))
		}
		if entries[0]["k"] != float64(2) {
			t.Fatalf("duplicate key k = %v, want 2", entries[0]["k"])
		}
	})

	t.Run("malformed tail line returns valid prefix alongside error", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		p := filepath.Join(dir, "tail.jsonl")
		content := strings.Join([]string{
			`{"type":"attachment","attachment":{"type":"session_context","context":{"userEmail":"tester@example.invalid"}}}`,
			`{"type":"user","message":{"content":"hi"}}`,
			`{"type":"assistant","truncated":`,
		}, "\n")
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatalf("write tail.jsonl: %v", err)
		}

		entries, err := ParseJSONLFile(p)
		if err == nil {
			t.Fatal("ParseJSONLFile(tail) expected error, got nil")
		}
		if len(entries) != 2 {
			t.Fatalf("len(entries) = %d, want 2 valid prefix entries", len(entries))
		}
		email, _, emailErr := ExtractSessionEmail(entries)
		if emailErr != nil || email != "tester@example.invalid" {
			t.Fatalf("ExtractSessionEmail(prefix) = (%q, %v), want tester@example.invalid", email, emailErr)
		}

		nonObj := writeTempJSONL(t, []string{
			`{"type":"user"}`,
			`null`,
		})
		prefix, err := ParseJSONLFile(nonObj)
		if err == nil || len(prefix) != 1 {
			t.Fatalf("ParseJSONLFile(null) = (%d, %v), want 1 prefix + error", len(prefix), err)
		}
	})
}

func TestFindTranscript(t *testing.T) {
	t.Parallel()

	t.Run("0 matches returns error", func(t *testing.T) {
		t.Parallel()
		home := t.TempDir()
		if err := os.MkdirAll(filepath.Join(home, ".claude", "projects", "proj-a"), 0o755); err != nil {
			t.Fatal(err)
		}
		if got, err := FindTranscript(home, "sess-1"); err == nil {
			t.Fatalf("FindTranscript() = %q, want error for 0 matches", got)
		}
	})

	t.Run("2 matches across sibling project dirs returns error", func(t *testing.T) {
		t.Parallel()
		home := t.TempDir()
		for _, proj := range []string{"proj-a", "proj-b"} {
			dir := filepath.Join(home, ".claude", "projects", proj)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "sess-1.jsonl"), []byte("{}\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := FindTranscript(home, "sess-1"); err == nil {
			t.Fatalf("FindTranscript() = %q, want error for 2 matches", got)
		}
	})

	t.Run("empty or wildcard sessionID rejected", func(t *testing.T) {
		t.Parallel()
		home := t.TempDir()
		dir := filepath.Join(home, ".claude", "projects", "proj-a")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "sess-1.jsonl"), []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		for _, badID := range []string{"", "   ", "*", "sess-*", "sess-?", "sess-[1]", "../sess-1", "proj-a/sess-1", ".", ".."} {
			if got, err := FindTranscript(home, badID); err == nil {
				t.Errorf("FindTranscript(%q) = %q, want error", badID, got)
			}
		}
		if _, err := FindTranscript("", "sess-1"); err == nil {
			t.Fatal("FindTranscript(\"\", \"sess-1\") expected error")
		}
		dirMatchHome := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dirMatchHome, ".claude", "projects", "proj-a", "sess-dir.jsonl"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := FindTranscript(dirMatchHome, "sess-dir"); err == nil {
			t.Fatal("FindTranscript() expected error when match is a directory")
		}
	})

	t.Run("1 match returns exact path", func(t *testing.T) {
		t.Parallel()
		home := t.TempDir()
		dir := filepath.Join(home, ".claude", "projects", "proj-a")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(dir, "sess-1.jsonl")
		if err := os.WriteFile(want, []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := FindTranscript(home, "sess-1")
		if err != nil {
			t.Fatalf("FindTranscript() error = %v", err)
		}
		if got != want {
			t.Fatalf("FindTranscript() = %q, want %q", got, want)
		}
	})
}

func TestBuildTurnRecord_SlicingAndExtraction(t *testing.T) {
	t.Parallel()

	t.Run("slicing prevCount zero, positive, and beyond end", func(t *testing.T) {
		t.Parallel()
		p := writeTempJSONL(t, []string{
			`{"type":"attachment","attachment":{"type":"session_context","context":{"userEmail":"tester@example.invalid"}}}`,
			`{"type":"user","message":{"content":"again"}}`,
			`{"type":"assistant","effort":"high","message":{"model":"claude-sonnet-5-5"}}`,
			`{"type":"attachment","attachment":{"type":"date"}}`,
			`{"type":"user","message":{"content":"again"}}`,
		})
		stream := []byte(`{"type":"system","subtype":"init","session_id":"s1","cwd":"/snap","model":"claude-sonnet-5-5","apiKeySource":"none","tools":["Read"]}` + "\n" +
			`{"type":"result","session_id":"s1","subtype":"success","is_error":false,"total_cost_usd":0.12}` + "\n")

		rec0, err := BuildTurnRecord(stream, p, 0)
		if err != nil {
			t.Fatalf("BuildTurnRecord(prevCount=0) error = %v", err)
		}
		if len(rec0.AllEntries) != 5 || len(rec0.TurnEntries) != 5 {
			t.Fatalf("prevCount=0 got All=%d Turn=%d, want 5/5", len(rec0.AllEntries), len(rec0.TurnEntries))
		}
		if !slices.Equal(rec0.Attachments, []string{"session_context", "date"}) {
			t.Fatalf("Attachments = %v, want [session_context date]", rec0.Attachments)
		}

		rec3, err := BuildTurnRecord(stream, p, 3)
		if err != nil {
			t.Fatalf("BuildTurnRecord(prevCount=3) error = %v", err)
		}
		if len(rec3.AllEntries) != 5 || len(rec3.TurnEntries) != 2 {
			t.Fatalf("prevCount=3 got All=%d Turn=%d, want 5/2", len(rec3.AllEntries), len(rec3.TurnEntries))
		}
		if !slices.Equal(rec3.Attachments, []string{"date"}) {
			t.Fatalf("resumed Attachments = %v, want [date]", rec3.Attachments)
		}

		rec5, err := BuildTurnRecord(stream, p, 5)
		if err != nil {
			t.Fatalf("BuildTurnRecord(prevCount=5) error = %v", err)
		}
		if len(rec5.AllEntries) != 5 {
			t.Fatalf("len(AllEntries) = %d, want 5", len(rec5.AllEntries))
		}
		if rec5.TurnEntries != nil {
			t.Fatalf("TurnEntries = %v, want nil when len(AllEntries) <= prevCount", rec5.TurnEntries)
		}
	})

	t.Run("extracts init, result cost variants, raw StructuredOutput, and stream tool_use IDs", func(t *testing.T) {
		t.Parallel()
		stream := strings.Join([]string{
			`{"type":"system","subtype":"status","message":"ignored"}`,
			`{"type":"system","subtype":"init","session_id":"s1","cwd":"/snap","model":"claude-sonnet-5-5","apiKeySource":"none","tools":["Read","Grep","Glob","StructuredOutput"]}`,
			`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"tu_1","name":"Read","input":{"file_path":"a.md"}},{"type":"text","text":"ok"},{"type":"tool_use","id":"tu_2","name":"Glob","input":{}}]}}`,
			`{"type":"result","session_id":"s1","subtype":"success","is_error":false,"total_cost_usd":0,"structured_output":{"useful":true,"useful":false}}`,
		}, "\n")

		rec, err := BuildTurnRecord([]byte(stream), "", 0)
		if err != nil {
			t.Fatalf("BuildTurnRecord(transcriptPath=\"\") error = %v", err)
		}
		if rec.Init == nil || rec.Init.SessionID != "s1" || rec.Init.CWD != "/snap" || rec.Init.APIKeySource != "none" {
			t.Fatalf("Init = %+v", rec.Init)
		}
		if !slices.Equal(rec.Init.Tools, []string{"Read", "Grep", "Glob", "StructuredOutput"}) {
			t.Fatalf("Init.Tools = %v", rec.Init.Tools)
		}
		if !slices.Equal(rec.StreamToolUseIDs, []string{"tu_1", "tu_2"}) {
			t.Fatalf("StreamToolUseIDs = %v, want [tu_1 tu_2]", rec.StreamToolUseIDs)
		}
		if rec.Result == nil || !rec.Result.HasCost || rec.Result.TotalCostUSD != 0 || rec.Result.Subtype != "success" || rec.Result.IsError {
			t.Fatalf("Result = %+v", rec.Result)
		}
		wantRaw := `{"useful":true,"useful":false}`
		if string(rec.Result.StructuredOutput) != wantRaw {
			t.Fatalf("StructuredOutput = %q, want %q", string(rec.Result.StructuredOutput), wantRaw)
		}
		var strict map[string]any
		if err := json.Unmarshal(rec.Result.StructuredOutput, &strict); err == nil {
			t.Fatal("expected strict json.Unmarshal to reject preserved duplicate keys in StructuredOutput")
		}
	})

	t.Run("result cost absent, null, string vs zero and structured_output absent vs null", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name     string
			line     string
			hasCost  bool
			wantCost float64
			wantSO   string
			wantNil  bool
		}{
			{
				name:    "absent cost and absent structured_output",
				line:    `{"type":"result","session_id":"s1","subtype":"success","is_error":false}`,
				hasCost: false,
				wantNil: true,
			},
			{
				name:    "null cost and explicit null structured_output",
				line:    `{"type":"result","session_id":"s1","subtype":"success","is_error":false,"total_cost_usd":null,"structured_output":null}`,
				hasCost: false,
				wantSO:  "null",
			},
			{
				name:    "string cost",
				line:    `{"type":"result","session_id":"s1","subtype":"success","is_error":false,"total_cost_usd":"0.5"}`,
				hasCost: false,
				wantNil: true,
			},
			{
				name:     "zero cost",
				line:     `{"type":"result","session_id":"s1","subtype":"success","is_error":false,"total_cost_usd":0}`,
				hasCost:  true,
				wantCost: 0,
				wantNil:  true,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				rec, err := BuildTurnRecord([]byte(tc.line), "", 0)
				if err != nil {
					t.Fatalf("BuildTurnRecord() error = %v", err)
				}
				if rec.Result == nil {
					t.Fatal("Result = nil")
				}
				if rec.Result.HasCost != tc.hasCost || rec.Result.TotalCostUSD != tc.wantCost {
					t.Fatalf("HasCost=%v Cost=%v, want HasCost=%v Cost=%v", rec.Result.HasCost, rec.Result.TotalCostUSD, tc.hasCost, tc.wantCost)
				}
				if tc.wantNil && rec.Result.StructuredOutput != nil {
					t.Fatalf("StructuredOutput = %q, want nil", string(rec.Result.StructuredOutput))
				}
				if !tc.wantNil && string(rec.Result.StructuredOutput) != tc.wantSO {
					t.Fatalf("StructuredOutput = %q, want %q", string(rec.Result.StructuredOutput), tc.wantSO)
				}
			})
		}
	})

	t.Run("rejects >1 init or >1 result while populating AllEntries", func(t *testing.T) {
		t.Parallel()
		p := writeTempJSONL(t, []string{
			`{"type":"attachment","attachment":{"type":"session_context","context":{"userEmail":"tester@example.invalid"}}}`,
		})

		twoInits := strings.Join([]string{
			`{"type":"system","subtype":"init","session_id":"s1"}`,
			`{"type":"system","subtype":"init","session_id":"s2"}`,
			`{"type":"result","session_id":"s1","subtype":"success","is_error":false,"total_cost_usd":0.1}`,
		}, "\n")
		rec, err := BuildTurnRecord([]byte(twoInits), p, 0)
		if err == nil {
			t.Fatal("expected error for >1 init events")
		}
		if len(rec.AllEntries) != 1 {
			t.Fatalf("len(AllEntries) = %d, want 1", len(rec.AllEntries))
		}
		if rec.Result == nil || !rec.Result.HasCost || rec.Result.TotalCostUSD != 0.1 {
			t.Fatalf("Result = %+v, want preserved cost 0.1 even after >1 init", rec.Result)
		}

		twoResults := strings.Join([]string{
			`{"type":"system","subtype":"init","session_id":"s1"}`,
			`{"type":"result","session_id":"s1","subtype":"success","is_error":false,"total_cost_usd":0.1}`,
			`{"type":"result","session_id":"s1","subtype":"success","is_error":false,"total_cost_usd":0.2}`,
		}, "\n")
		rec, err = BuildTurnRecord([]byte(twoResults), p, 0)
		if err == nil {
			t.Fatal("expected error for >1 result events")
		}
		if len(rec.AllEntries) != 1 {
			t.Fatalf("len(AllEntries) = %d, want 1", len(rec.AllEntries))
		}
	})

	t.Run("malformed stream or truncated transcript tail still populates AllEntries", func(t *testing.T) {
		t.Parallel()
		validTranscript := writeTempJSONL(t, []string{
			`{"type":"attachment","attachment":{"type":"session_context","context":{"userEmail":"tester@example.invalid"}}}`,
		})
		rec, err := BuildTurnRecord([]byte("{not-json"), validTranscript, 0)
		if err == nil {
			t.Fatal("expected error for malformed stream")
		}
		if len(rec.AllEntries) != 1 {
			t.Fatalf("len(AllEntries) = %d, want 1", len(rec.AllEntries))
		}

		truncTranscript := writeTempJSONL(t, []string{
			`{"type":"attachment","attachment":{"type":"session_context","context":{"userEmail":"tester@example.invalid"}}}`,
			`{"type":"user","truncated":`,
		})
		validStream := []byte(`{"type":"result","session_id":"s1","subtype":"success","is_error":false,"total_cost_usd":0.1}`)
		rec2, err2 := BuildTurnRecord(validStream, truncTranscript, 0)
		if err2 == nil {
			t.Fatal("expected error for truncated transcript tail")
		}
		if len(rec2.AllEntries) != 1 || rec2.Result == nil || !rec2.Result.HasCost {
			t.Fatalf("got AllEntries=%d Result=%+v", len(rec2.AllEntries), rec2.Result)
		}

		badTypes := strings.Join([]string{
			`[1,2,3]`,
			`{"type":123}`,
			`{"type":"system","subtype":123}`,
			`{"type":"init","tools":"not-array"}`,
			`{"type":"result","is_error":"nope"}`,
			`{"type":"assistant","message":{"content":"plain-string"}}`,
			`{"type":"assistant","message":{"content":[123]}}`,
		}, "\n")
		if _, err := BuildTurnRecord([]byte(badTypes), "", -1); err == nil {
			t.Fatal("expected error for invalid stream types and negative prevCount")
		}
	})

	t.Run("model efforts skip synthetic and keep missing fields empty", func(t *testing.T) {
		t.Parallel()
		p := writeTempJSONL(t, []string{
			`{"type":"unknown-future-event","foo":"bar"}`,
			`{"type":"assistant","effort":"low","message":{"model":"<synthetic>"}}`,
			`{"type":"api-request","params":{"model":"<synthetic>","output_config":{"effort":"low"}}}`,
			`{"type":"assistant","effort":"high","message":{"model":"claude-sonnet-5-5"}}`,
			`{"type":"assistant","message":{}}`,
			`{"type":"api-request","params":{"model":"claude-sonnet-5-5","output_config":{"effort":"high"}}}`,
			`{"type":"api-request","params":{"model":"claude-sonnet-5-5"}}`,
		})

		rec, err := BuildTurnRecord(nil, p, 0)
		if err != nil {
			t.Fatalf("BuildTurnRecord() error = %v", err)
		}
		want := []ModelEffort{
			{Source: "assistant", Model: "claude-sonnet-5-5", Effort: "high"},
			{Source: "assistant", Model: "", Effort: ""},
			{Source: "api-request", Model: "claude-sonnet-5-5", Effort: "high"},
			{Source: "api-request", Model: "claude-sonnet-5-5", Effort: ""},
		}
		if !reflect.DeepEqual(rec.ModelEfforts, want) {
			t.Fatalf("ModelEfforts = %+v, want %+v", rec.ModelEfforts, want)
		}
	})

	t.Run("tool_calls and permissionDecision refusals", func(t *testing.T) {
		t.Parallel()
		p := writeTempJSONL(t, []string{
			// Earlier turn entry (index 0, excluded by prevCount=1)
			`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"old_tu","name":"Read","input":{"file_path":"old.md"}}]}}`,
			// Current turn entries:
			`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"tu_refused","name":"Read","input":{"file_path":"/etc/passwd"}},{"type":"tool_use","id":"tu_allowed","name":"Read","input":{"file_path":"README.md"}},{"type":"tool_use","id":"tu_noresult","name":"Glob","input":{"pattern":"*.md"}}]}}`,
			`{"type":"user","permissionDecision":{"decision":"reject","reasonCode":"sandbox_denied"},"message":{"content":[{"type":"tool_result","tool_use_id":"tu_refused","content":"denied"},{"type":"tool_result","tool_use_id":"old_tu","content":"ignored"}]}}`,
			`{"type":"user","permissionDecision":{"decision":"allow"},"message":{"content":[{"type":"tool_result","tool_use_id":"tu_allowed","content":"ok"}]}}`,
		})

		rec, err := BuildTurnRecord(nil, p, 1)
		if err != nil {
			t.Fatalf("BuildTurnRecord() error = %v", err)
		}
		want := []ToolCall{
			{
				ID:         "tu_refused",
				Name:       "Read",
				Input:      map[string]any{"file_path": "/etc/passwd"},
				Refused:    true,
				ReasonCode: "sandbox_denied",
			},
			{
				ID:      "tu_allowed",
				Name:    "Read",
				Input:   map[string]any{"file_path": "README.md"},
				Refused: false,
			},
			{
				ID:      "tu_noresult",
				Name:    "Glob",
				Input:   map[string]any{"pattern": "*.md"},
				Refused: false,
			},
		}
		if !reflect.DeepEqual(rec.ToolCalls, want) {
			t.Fatalf("ToolCalls = %+v, want %+v", rec.ToolCalls, want)
		}
	})

	t.Run("attachments and HasEmptyAttachmentType", func(t *testing.T) {
		t.Parallel()
		pValid := writeTempJSONL(t, []string{
			`{"type":"attachment","attachment":{"type":"session_context"}}`,
			`{"type":"attachment","attachment":{"type":"budget_usd"}}`,
		})
		recValid, err := BuildTurnRecord(nil, pValid, 0)
		if err != nil {
			t.Fatalf("BuildTurnRecord(valid) error = %v", err)
		}
		if recValid.HasEmptyAttachmentType {
			t.Fatal("HasEmptyAttachmentType = true, want false")
		}
		if !slices.Equal(recValid.Attachments, []string{"session_context", "budget_usd"}) {
			t.Fatalf("Attachments = %v", recValid.Attachments)
		}

		t.Run("preserves surrounding whitespace in attachment.type", func(t *testing.T) {
			t.Parallel()
			pSpace := writeTempJSONL(t, []string{
				`{"type":"attachment","attachment":{"type":" date "}}`,
			})
			recSpace, err := BuildTurnRecord(nil, pSpace, 0)
			if err != nil {
				t.Fatalf("BuildTurnRecord() error = %v", err)
			}
			if recSpace.HasEmptyAttachmentType {
				t.Fatal("HasEmptyAttachmentType = true, want false")
			}
			if !slices.Equal(recSpace.Attachments, []string{" date "}) {
				t.Fatalf("Attachments = %q, want [%q]", recSpace.Attachments, " date ")
			}
		})

		badFixtures := []struct {
			name string
			line string
		}{
			{name: "missing attachment object", line: `{"type":"attachment"}`},
			{name: "non-object attachment", line: `{"type":"attachment","attachment":"date"}`},
			{name: "missing attachment.type", line: `{"type":"attachment","attachment":{"foo":1}}`},
			{name: "non-string attachment.type", line: `{"type":"attachment","attachment":{"type":123}}`},
			{name: "empty attachment.type", line: `{"type":"attachment","attachment":{"type":"  "}}`},
		}
		for _, tc := range badFixtures {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				pBad := writeTempJSONL(t, []string{tc.line})
				recBad, err := BuildTurnRecord(nil, pBad, 0)
				if err != nil {
					t.Fatalf("BuildTurnRecord() error = %v", err)
				}
				if !recBad.HasEmptyAttachmentType {
					t.Fatalf("HasEmptyAttachmentType = false, want true for %s", tc.name)
				}
			})
		}
	})
}

func TestTurnHasStdin(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		entries []map[string]any
		stdin   string
		want    bool
	}{
		{
			name: "matches string user entry trimmed",
			entries: []map[string]any{
				{"type": "user", "message": map[string]any{"content": "  review this page \n"}},
			},
			stdin: "\nreview this page\t",
			want:  true,
		},
		{
			name: "matches text-block array user entry",
			entries: []map[string]any{
				{"type": "user", "message": map[string]any{"content": []any{
					map[string]any{"type": "text", "text": "  review this page  "},
				}}},
			},
			stdin: "review this page",
			want:  true,
		},
		{
			name: "matches queue-operation enqueue entry",
			entries: []map[string]any{
				{"type": "queue-operation", "operation": "enqueue", "content": " review this page "},
			},
			stdin: "review this page",
			want:  true,
		},
		{
			name: "matches queue-operation enqueue entry via message.content",
			entries: []map[string]any{
				{"type": "queue-operation", "operation": "enqueue", "message": map[string]any{"content": " review this page "}},
			},
			stdin: "review this page",
			want:  true,
		},
		{
			name: "matches user entry with multiple text blocks",
			entries: []map[string]any{
				{"type": "user", "message": map[string]any{"content": []any{
					"ignored-non-map",
					map[string]any{"type": "text", "text": "review "},
					map[string]any{"type": "text", "text": "this page"},
				}}},
			},
			stdin: "review this page",
			want:  true,
		},
		{
			name: "ignores user entry with non-string non-array content",
			entries: []map[string]any{
				{"type": "user", "message": map[string]any{"content": 42}},
			},
			stdin: "42",
			want:  false,
		},
		{
			name: "ignores queue-operation dequeue entry",
			entries: []map[string]any{
				{"type": "queue-operation", "operation": "dequeue", "content": "review this page"},
			},
			stdin: "review this page",
			want:  false,
		},
		{
			name: "requires equality not substring",
			entries: []map[string]any{
				{"type": "user", "message": map[string]any{"content": "review this page please"}},
			},
			stdin: "review this page",
			want:  false,
		},
		{
			name: "rejects empty or whitespace stdin",
			entries: []map[string]any{
				{"type": "user", "message": map[string]any{"content": ""}},
				{"type": "queue-operation", "operation": "enqueue", "content": "   "},
			},
			stdin: "   ",
			want:  false,
		},
		{
			name: "ignores user entry containing tool_result block even with matching text block",
			entries: []map[string]any{
				{"type": "user", "message": map[string]any{"content": []any{
					map[string]any{"type": "tool_result", "tool_use_id": "tu_1", "content": "ok"},
					map[string]any{"type": "text", "text": "review this page"},
				}}},
			},
			stdin: "review this page",
			want:  false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := TurnHasStdin(tc.entries, tc.stdin); got != tc.want {
				t.Fatalf("TurnHasStdin() = %v, want %v", got, tc.want)
			}
		})
	}
}

func writeTempJSONL(t *testing.T, lines []string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "transcript.jsonl")
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp jsonl: %v", err)
	}
	return p
}
