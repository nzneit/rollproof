package main

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// RedactedEmail is the placeholder written in place of any observed account email.
const RedactedEmail = "<account-email>"

// EmailSources records account email observations from local config and session context.
type EmailSources struct {
	ConfigEmail  string
	SessionEmail string
	AllObserved  []string
	Match        bool
	Detail       string
}

// Redactor replaces observed account emails case-insensitively across raw and JSON-escaped text.
type Redactor struct {
	re *regexp.Regexp
}

// ReadConfigEmail reads and normalises oauthAccount.emailAddress from <homeDir>/.claude.json.
func ReadConfigEmail(homeDir string) (string, error) {
	if strings.TrimSpace(homeDir) == "" {
		return "", errors.New("home directory must not be empty")
	}
	path := filepath.Join(homeDir, ".claude.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	var cfg struct {
		OAuthAccount *struct {
			EmailAddress *string `json:"emailAddress"`
		} `json:"oauthAccount"`
	}
	if err := json.Unmarshal(data, &cfg, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true)); err != nil {
		return "", fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.OAuthAccount == nil || cfg.OAuthAccount.EmailAddress == nil {
		return "", fmt.Errorf("oauthAccount.emailAddress missing in %s", path)
	}
	email := strings.ToLower(strings.TrimSpace(*cfg.OAuthAccount.EmailAddress))
	if email == "" {
		return "", fmt.Errorf("oauthAccount.emailAddress is empty in %s", path)
	}
	return email, nil
}

const (
	leadingEmailWrappers  = "<([\"'`"
	trailingEmailWrappers = ".,;:!?)]>\"'`"
)

// ExtractSessionEmail reads attachment.context.userEmail across session_context entries.
// Each non-empty userEmail field may be a bare address or prose wrapping an email; it always
// returns every valid observed email even when entries disagree or another entry is malformed.
func ExtractSessionEmail(allEntries []map[string]any) (string, []string, error) {
	var observed []string
	seenExact := make(map[string]bool)
	distinctFold := make(map[string]bool)
	hasMalformed := false

	for _, entry := range allEntries {
		raw, ok := sessionContextUserEmail(entry)
		if !ok {
			continue
		}
		emails := extractEmailsFromText(raw)
		if len(emails) == 0 {
			hasMalformed = true
			continue
		}
		for _, email := range emails {
			if !seenExact[email] {
				seenExact[email] = true
				observed = append(observed, email)
			}
			distinctFold[strings.ToLower(email)] = true
		}
	}

	if len(distinctFold) > 1 {
		return "", observed, fmt.Errorf("session_context userEmail contains %d distinct emails", len(distinctFold))
	}
	if hasMalformed {
		return "", observed, errors.New("a session_context userEmail entry contains no valid email address")
	}
	if len(observed) == 0 {
		return "", nil, errors.New("no session_context userEmail found in transcript")
	}
	return strings.ToLower(observed[0]), observed, nil
}

func extractEmailsFromText(text string) []string {
	var emails []string
	for field := range strings.FieldsSeq(text) {
		tok := strings.TrimLeft(field, leadingEmailWrappers)
		tok = strings.TrimRight(tok, trailingEmailWrappers)
		if isValidEmailToken(tok) {
			emails = append(emails, tok)
		}
	}
	return emails
}

func isValidEmailToken(tok string) bool {
	local, domain, ok := strings.Cut(tok, "@")
	if !ok || local == "" || domain == "" {
		return false
	}
	if strings.Contains(domain, "@") || !strings.Contains(domain, ".") {
		return false
	}
	return !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".") && !strings.Contains(domain, "..")
}

func sessionContextUserEmail(entry map[string]any) (string, bool) {
	if stringField(entry, "type") != "attachment" {
		return "", false
	}
	att := mapField(entry, "attachment")
	if stringField(att, "type") != "session_context" {
		return "", false
	}
	ctx := mapField(att, "context")
	trimmed := strings.TrimSpace(stringField(ctx, "userEmail"))
	if trimmed == "" {
		return "", false
	}
	return trimmed, true
}

// CompareEmailSources compares config and session emails and collects every observed address.
func CompareEmailSources(configEmail string, configErr error, sessionEmail string, sessionObserved []string, sessionErr error) EmailSources {
	all := collectObservedEmails(configEmail, sessionEmail, sessionObserved)
	var cfg, sess string
	if configErr == nil {
		cfg = strings.ToLower(strings.TrimSpace(configEmail))
	}
	if sessionErr == nil {
		sess = strings.ToLower(strings.TrimSpace(sessionEmail))
	}
	match, detail := evaluateEmailMatch(cfg, configErr, sess, sessionErr)
	return EmailSources{
		ConfigEmail:  cfg,
		SessionEmail: sess,
		AllObserved:  all,
		Match:        match,
		Detail:       detail,
	}
}

func collectObservedEmails(configEmail, sessionEmail string, sessionObserved []string) []string {
	candidates := make([]string, 0, 2+len(sessionObserved))
	candidates = append(candidates, configEmail, sessionEmail)
	candidates = append(candidates, sessionObserved...)

	var out []string
	seen := make(map[string]bool)
	for _, raw := range candidates {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, trimmed)
	}
	return out
}

func evaluateEmailMatch(cfg string, configErr error, sess string, sessionErr error) (bool, string) {
	switch {
	case configErr != nil && sessionErr != nil:
		return false, fmt.Sprintf("config email (%v) and session email (%v) unavailable", configErr, sessionErr)
	case configErr != nil:
		return false, fmt.Sprintf("config email unavailable: %v", configErr)
	case sessionErr != nil:
		return false, fmt.Sprintf("session email unavailable: %v", sessionErr)
	case cfg == "" || sess == "":
		return false, "config email or session email is empty"
	case !strings.EqualFold(cfg, sess):
		return false, "config email does not match session email"
	default:
		return true, "config email matches session email"
	}
}

// NewRedactor builds a Redactor that redacts every non-empty email longest-first.
func NewRedactor(emails ...string) *Redactor {
	unique := normaliseUniqueEmails(emails)
	if len(unique) == 0 {
		return &Redactor{}
	}
	slices.SortFunc(unique, func(a, b string) int {
		if c := cmp.Compare(utf8.RuneCountInString(b), utf8.RuneCountInString(a)); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	parts := make([]string, 0, len(unique))
	for _, email := range unique {
		parts = append(parts, buildEmailPattern(email))
	}
	re := regexp.MustCompile("(?i)(?:" + strings.Join(parts, "|") + ")")
	return &Redactor{re: re}
}

func normaliseUniqueEmails(emails []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, raw := range emails {
		norm := strings.ToLower(strings.TrimSpace(raw))
		if norm == "" || seen[norm] {
			continue
		}
		seen[norm] = true
		out = append(out, norm)
	}
	return out
}

func buildEmailPattern(email string) string {
	var b strings.Builder
	for _, r := range email {
		b.WriteString(buildRunePattern(r))
	}
	return b.String()
}

func buildRunePattern(r rune) string {
	raw := regexp.QuoteMeta(string(r))
	if r > 0xFFFF {
		r1, r2 := utf16.EncodeRune(r)
		return fmt.Sprintf(`(?:%s|\\{1,2}u%04x\\{1,2}u%04x)`, raw, r1, r2)
	}
	lo := unicode.ToLower(r)
	hi := unicode.ToUpper(r)
	if hi != lo && hi <= 0xFFFF {
		return fmt.Sprintf(`(?:%s|\\{1,2}u(?:%04x|%04x))`, raw, lo, hi)
	}
	return fmt.Sprintf(`(?:%s|\\{1,2}u%04x)`, raw, r)
}

// Text replaces every observed account email in s with RedactedEmail. It is nil-safe.
func (r *Redactor) Text(s string) string {
	if r == nil || r.re == nil || s == "" {
		return s
	}
	return r.re.ReplaceAllLiteralString(s, RedactedEmail)
}
