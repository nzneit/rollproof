package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReadConfigEmail(t *testing.T) {
	t.Parallel()

	t.Run("valid trimmed lowercase", func(t *testing.T) {
		t.Parallel()
		home := t.TempDir()
		cfg := `{"oauthAccount":{"emailAddress":"  Tester+Work@Example.Invalid \n"},"other":123}`
		if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte(cfg), 0o600); err != nil {
			t.Fatalf("write .claude.json: %v", err)
		}

		got, err := ReadConfigEmail(home)
		if err != nil {
			t.Fatalf("ReadConfigEmail() error = %v", err)
		}
		if got != "tester+work@example.invalid" {
			t.Fatalf("ReadConfigEmail() = %q, want %q", got, "tester+work@example.invalid")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		t.Parallel()
		if _, err := ReadConfigEmail(t.TempDir()); err == nil {
			t.Fatal("ReadConfigEmail() expected error for missing file, got nil")
		}
	})

	t.Run("empty homeDir", func(t *testing.T) {
		t.Parallel()
		if _, err := ReadConfigEmail(""); err == nil {
			t.Fatal("ReadConfigEmail(\"\") expected error, got nil")
		}
	})

	badConfigs := []struct {
		name string
		body string
	}{
		{name: "invalid JSON", body: `{"oauthAccount":`},
		{name: "missing oauthAccount", body: `{"other":true}`},
		{name: "null oauthAccount", body: `{"oauthAccount":null}`},
		{name: "missing emailAddress", body: `{"oauthAccount":{"accountUuid":"abc"}}`},
		{name: "null emailAddress", body: `{"oauthAccount":{"emailAddress":null}}`},
		{name: "non-string emailAddress", body: `{"oauthAccount":{"emailAddress":42}}`},
		{name: "empty emailAddress", body: `{"oauthAccount":{"emailAddress":"   \t "}}`},
	}

	for _, tc := range badConfigs {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			home := t.TempDir()
			if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte(tc.body), 0o600); err != nil {
				t.Fatalf("write .claude.json: %v", err)
			}
			if got, err := ReadConfigEmail(home); err == nil {
				t.Fatalf("ReadConfigEmail() = %q, want error for %s", got, tc.name)
			}
		})
	}
}

func TestExtractSessionEmail(t *testing.T) {
	t.Parallel()

	sessionCtxEntry := func(email any) map[string]any {
		return map[string]any{
			"type": "attachment",
			"attachment": map[string]any{
				"type": "session_context",
				"context": map[string]any{
					"userEmail": email,
				},
			},
		}
	}

	t.Run("turn 1 session_context survives resumed turns without it", func(t *testing.T) {
		t.Parallel()
		entries := []map[string]any{
			sessionCtxEntry("  Tester@Example.Invalid "),
			{"type": "attachment", "attachment": map[string]any{"type": "date"}},
			{"type": "user", "message": map[string]any{"content": "turn 1"}},
			{"type": "assistant", "message": map[string]any{"model": "claude-sonnet-5-5"}},
			{"type": "user", "message": map[string]any{"content": "turn 2"}},
		}

		email, observed, err := ExtractSessionEmail(entries)
		if err != nil {
			t.Fatalf("ExtractSessionEmail() error = %v", err)
		}
		if email != "tester@example.invalid" {
			t.Fatalf("email = %q, want %q", email, "tester@example.invalid")
		}
		if len(observed) == 0 || !strings.EqualFold(observed[0], "tester@example.invalid") {
			t.Fatalf("observed = %v, want tester@example.invalid", observed)
		}
	})

	t.Run("agrees case-insensitively", func(t *testing.T) {
		t.Parallel()
		entries := []map[string]any{
			sessionCtxEntry("Tester@Example.Invalid"),
			sessionCtxEntry("tester@example.invalid"),
		}

		email, observed, err := ExtractSessionEmail(entries)
		if err != nil {
			t.Fatalf("ExtractSessionEmail() error = %v", err)
		}
		if email != "tester@example.invalid" {
			t.Fatalf("email = %q, want %q", email, "tester@example.invalid")
		}
		if len(observed) == 0 {
			t.Fatalf("observed = %v, want non-empty", observed)
		}
	})

	t.Run("missing session_context or empty email fails", func(t *testing.T) {
		t.Parallel()
		entries := []map[string]any{
			{"type": "attachment", "attachment": map[string]any{"type": "environment"}},
			sessionCtxEntry("   "),
		}

		email, observed, err := ExtractSessionEmail(entries)
		if err == nil {
			t.Fatalf("ExtractSessionEmail() = (%q, %v, nil), want error", email, observed)
		}
		if email != "" {
			t.Fatalf("email = %q, want empty on error", email)
		}
		if len(observed) != 0 {
			t.Fatalf("observed = %v, want empty", observed)
		}
	})

	t.Run("disagreement fails and returns all observed emails without leaking in error", func(t *testing.T) {
		t.Parallel()
		entries := []map[string]any{
			sessionCtxEntry("alice@example.invalid"),
			sessionCtxEntry("bob@example.invalid"),
			sessionCtxEntry("carol@example.invalid"),
		}

		email, observed, err := ExtractSessionEmail(entries)
		if err == nil {
			t.Fatalf("ExtractSessionEmail() = (%q, %v, nil), want error on disagreement", email, observed)
		}
		if email != "" {
			t.Fatalf("email = %q, want empty on disagreement", email)
		}
		for _, want := range []string{"alice@example.invalid", "bob@example.invalid", "carol@example.invalid"} {
			if !containsFold(observed, want) {
				t.Fatalf("observed = %v, missing %q", observed, want)
			}
			if strings.Contains(strings.ToLower(err.Error()), want) {
				t.Fatalf("err.Error() leaked email %q: %v", want, err)
			}
		}
	})
}

func TestCompareEmailSources(t *testing.T) {
	t.Parallel()

	t.Run("matches case-insensitively", func(t *testing.T) {
		t.Parallel()
		got := CompareEmailSources("tester@example.invalid", nil, "Tester@Example.Invalid", []string{"Tester@Example.Invalid"}, nil)
		if !got.Match {
			t.Fatalf("Match = false (detail=%q), want true", got.Detail)
		}
		if got.ConfigEmail != "tester@example.invalid" || got.SessionEmail != "tester@example.invalid" {
			t.Fatalf("got ConfigEmail=%q SessionEmail=%q", got.ConfigEmail, got.SessionEmail)
		}
		if len(got.AllObserved) == 0 || !containsFold(got.AllObserved, "tester@example.invalid") {
			t.Fatalf("AllObserved = %v, want tester@example.invalid", got.AllObserved)
		}
	})

	t.Run("missing config fails match while keeping session observed", func(t *testing.T) {
		t.Parallel()
		got := CompareEmailSources("", errors.New("missing"), "session@example.invalid", []string{"session@example.invalid"}, nil)
		if got.Match {
			t.Fatal("Match = true, want false on missing config")
		}
		if !containsFold(got.AllObserved, "session@example.invalid") {
			t.Fatalf("AllObserved = %v, want session@example.invalid", got.AllObserved)
		}
		if strings.Contains(strings.ToLower(got.Detail), "session@example.invalid") {
			t.Fatalf("Detail leaked email: %q", got.Detail)
		}
	})

	t.Run("missing or disagreeing session fails match while keeping all observed", func(t *testing.T) {
		t.Parallel()
		got := CompareEmailSources(
			"cfg@example.invalid",
			nil,
			"",
			[]string{"sess1@example.invalid", "sess2@example.invalid"},
			errors.New("disagreement"),
		)
		if got.Match {
			t.Fatal("Match = true, want false on session error")
		}
		for _, want := range []string{"cfg@example.invalid", "sess1@example.invalid", "sess2@example.invalid"} {
			if !containsFold(got.AllObserved, want) {
				t.Fatalf("AllObserved = %v, missing %q", got.AllObserved, want)
			}
			if strings.Contains(strings.ToLower(got.Detail), want) {
				t.Fatalf("Detail leaked email %q: %q", want, got.Detail)
			}
		}
	})

	t.Run("mismatch fails match while keeping both emails", func(t *testing.T) {
		t.Parallel()
		got := CompareEmailSources(
			"alice@example.invalid",
			nil,
			"bob@example.invalid",
			[]string{"bob@example.invalid"},
			nil,
		)
		if got.Match {
			t.Fatal("Match = true, want false on mismatch")
		}
		for _, want := range []string{"alice@example.invalid", "bob@example.invalid"} {
			if !containsFold(got.AllObserved, want) {
				t.Fatalf("AllObserved = %v, missing %q", got.AllObserved, want)
			}
			if strings.Contains(strings.ToLower(got.Detail), want) {
				t.Fatalf("Detail leaked email %q: %q", want, got.Detail)
			}
		}
	})

	t.Run("both empty without error fails match", func(t *testing.T) {
		t.Parallel()
		got := CompareEmailSources("", nil, "", nil, nil)
		if got.Match {
			t.Fatal("Match = true, want false when both emails empty")
		}
	})

	t.Run("both errors fails match", func(t *testing.T) {
		t.Parallel()
		got := CompareEmailSources("", errors.New("no config"), "", nil, errors.New("no session"))
		if got.Match || got.Detail == "" {
			t.Fatalf("got = %+v, want Match=false and non-empty Detail", got)
		}
	})
}

func TestRedactor_CaseAndJSONEscapes_ReviewFocus1(t *testing.T) {
	t.Parallel()

	t.Run("nil and empty redactor", func(t *testing.T) {
		t.Parallel()
		var nilR *Redactor
		const sample = "hello tester@example.invalid"
		if got := nilR.Text(sample); got != sample {
			t.Fatalf("nil Redactor.Text = %q, want %q", got, sample)
		}
		emptyR := NewRedactor("", "   ")
		if got := emptyR.Text(sample); got != sample {
			t.Fatalf("empty Redactor.Text = %q, want %q", got, sample)
		}
	})

	t.Run("case-insensitive and literal regex metacharacters", func(t *testing.T) {
		t.Parallel()
		r := NewRedactor("  dev+claude@example.invalid  ")
		in := strings.Join([]string{
			"mixed=DEV+Claude@Example.Invalid",
			"quantifier_miss=devvvclaude@example.invalid",
			"missing_plus=declaude@example.invalid",
			"dot_miss=dev+claude@exampleXinvalid",
			"plain=tester@example.invalid",
		}, " ")
		got := r.Text(in)
		want := strings.Join([]string{
			"mixed=" + RedactedEmail,
			"quantifier_miss=devvvclaude@example.invalid",
			"missing_plus=declaude@example.invalid",
			"dot_miss=dev+claude@exampleXinvalid",
			"plain=tester@example.invalid",
		}, " ")
		if got != want {
			t.Fatalf("Text() = %q, want %q", got, want)
		}
	})

	t.Run("single and double JSON unicode escapes on any rune", func(t *testing.T) {
		t.Parallel()
		r := NewRedactor("dev+claude@example.invalid")
		cases := []string{
			`dev\u002bclaude\u0040example.invalid`,
			`dev\u002Bclaude\u0040example.invalid`,
			`d\u0065v\\u002bclaude\\u0040example.invalid`,
			`D\u0045V\u002bClaude\u0040Example\u002EInvalid`,
			`\\u0064\\u0045v\\u002bclaude\\u0040example\\u002einvalid`,
		}
		for _, tc := range cases {
			input := `{"msg":"prefix ` + tc + ` suffix"}`
			got := r.Text(input)
			want := `{"msg":"prefix ` + RedactedEmail + ` suffix"}`
			if got != want {
				t.Errorf("Text(%q) = %q, want %q", tc, got, want)
			}
		}

		// Supplementary-plane rune (> 0xFFFF) raw and UTF-16 surrogate pair escape.
		rSupp := NewRedactor("dev😀@example.invalid")
		for _, tc := range []string{
			"dev😀@example.invalid",
			`dev\ud83d\ude00@example.invalid`,
			`dev\\ud83d\\ude00\u0040example.invalid`,
		} {
			if got := rSupp.Text(tc); got != RedactedEmail {
				t.Errorf("Text(%q) = %q, want %q", tc, got, RedactedEmail)
			}
		}
	})

	t.Run("longest-first and multiple disagreeing emails", func(t *testing.T) {
		t.Parallel()
		sources := CompareEmailSources(
			"dev@example.invalid",
			nil,
			"",
			[]string{"dev@example.invalid.uk", "dev+claude@example.invalid", "claude@example.invalid"},
			errors.New("conflict"),
		)
		r := NewRedactor(sources.AllObserved...)
		in := "a=dev@example.invalid.uk b=dev+claude@example.invalid c=dev\\u0040example.invalid d=claude@example.invalid"
		got := r.Text(in)
		want := "a=" + RedactedEmail + " b=" + RedactedEmail + " c=" + RedactedEmail + " d=" + RedactedEmail
		if got != want {
			t.Fatalf("Text() = %q, want %q", got, want)
		}
	})
}

func containsFold(items []string, want string) bool {
	return slices.ContainsFunc(items, func(s string) bool {
		return strings.EqualFold(s, want)
	})
}
