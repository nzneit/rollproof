package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const binaryProbeBytes = 8192

var fileLineSuffixRe = regexp.MustCompile(`:([0-9]+)(?:-([0-9]+))?$`)

// QuoteVerdict classifies the result of verifying a finding's quote against the snapshot.
type QuoteVerdict string

const (
	// QuoteFound indicates the quote matches within ±3 lines of the cited line.
	QuoteFound QuoteVerdict = "found"
	// QuoteNoText indicates the quote holds no Unicode letter or digit after prefix stripping.
	QuoteNoText QuoteVerdict = "no-text"
	// QuoteTooShort indicates the quote has fewer than 4 words and fewer than 20 runes.
	QuoteTooShort QuoteVerdict = "too-short"
	// QuoteNoFile indicates the cited path does not resolve to a regular text file in the snapshot.
	QuoteNoFile QuoteVerdict = "no-file"
	// QuoteNotNear indicates a line/suffix mismatch, out-of-range line, or missing ±3 window match.
	QuoteNotNear QuoteVerdict = "not-near"
)

// SnapshotFiles holds the regular non-binary files loaded from a snapshot directory.
type SnapshotFiles struct {
	root  string
	files map[string][]string
}

type fileSuffix struct {
	base      string
	hasSuffix bool
	hasSingle bool
	singleOK  bool
	single    int
}

// OpenSnapshotFiles canonicalises snapRoot via filepath.EvalSymlinks and loads
// all non-binary regular files keyed by filepath.ToSlash(rel).
func OpenSnapshotFiles(snapRoot string) (*SnapshotFiles, error) {
	if snapRoot == "" {
		return nil, errors.New("snapshot root must not be empty")
	}
	canon, err := filepath.EvalSymlinks(snapRoot)
	if err != nil {
		return nil, fmt.Errorf("canonicalise snapshot root %q: %w", snapRoot, err)
	}
	info, err := os.Stat(canon)
	if err != nil {
		return nil, fmt.Errorf("stat snapshot root %q: %w", canon, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("snapshot root %q is not a directory", canon)
	}

	files := make(map[string][]string)
	err = filepath.WalkDir(canon, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.Type().IsRegular() {
			return nil
		}
		lines, isText, readErr := readSnapshotTextFile(p)
		if readErr != nil {
			return fmt.Errorf("read snapshot file %q: %w", p, readErr)
		}
		if !isText {
			return nil
		}
		rel, relErr := filepath.Rel(canon, p)
		if relErr != nil {
			return fmt.Errorf("relative path for %q: %w", p, relErr)
		}
		files[filepath.ToSlash(rel)] = lines
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &SnapshotFiles{root: canon, files: files}, nil
}

// CheckQuote applies spec §6 Steps 1-7 to verify quote at file:line and returns
// the verdict together with the clean repo-relative slash path when QuoteFound.
func (s *SnapshotFiles) CheckQuote(file string, line int, quote string) (QuoteVerdict, string) {
	norm, verdict := normaliseQuoteText(quote)
	if verdict != "" {
		return verdict, ""
	}
	if s == nil {
		return QuoteNoFile, ""
	}
	normFile, lines, verdict := s.resolveQuoteFile(file, line)
	if verdict != "" {
		return verdict, ""
	}
	if line < 1 || line > len(lines) {
		return QuoteNotNear, ""
	}
	start := max(0, line-4)
	end := min(len(lines), line+3)
	window := collapseWhitespace(strings.Join(lines[start:end], " "))
	if !strings.Contains(window, norm) {
		return QuoteNotNear, ""
	}
	return QuoteFound, normFile
}

// ValidateEvidencePath validates a verifier truth_evidence {file, line} pair
// against the snapshot text-file rules (spec §7) and returns the clean repo-relative slash path.
func (s *SnapshotFiles) ValidateEvidencePath(file string, line int) (string, error) {
	if s == nil {
		return "", errors.New("snapshot files not initialised")
	}
	trimmed := strings.TrimSpace(file)
	if trimmed == "" {
		return "", errors.New("evidence path must not be empty")
	}
	if strings.HasPrefix(trimmed, "~") {
		return "", fmt.Errorf("evidence path %q must not start with ~", file)
	}
	if sfx := parseFileSuffix(trimmed); sfx.hasSuffix {
		return "", fmt.Errorf("evidence path %q must not include a line suffix", file)
	}
	normFile, lines, ok := s.resolveTextFile(trimmed)
	if !ok {
		return "", fmt.Errorf("evidence path %q does not resolve to a text file in snapshot", file)
	}
	if line < 1 || line > len(lines) {
		return "", fmt.Errorf("evidence line %d out of range for %q (1..%d)", line, normFile, len(lines))
	}
	return normFile, nil
}

// Excerpt returns lines [max(1, line-radius), min(n, line+radius)] of normFile
// formatted as "<N>\t<text>", or "" when normFile is missing, empty, or radius < 0.
func (s *SnapshotFiles) Excerpt(normFile string, line, radius int) string {
	if s == nil || radius < 0 {
		return ""
	}
	lines, ok := s.files[normFile]
	if !ok || len(lines) == 0 {
		return ""
	}
	start := max(1, line-radius)
	end := min(len(lines), line+radius)
	if start > end {
		return ""
	}
	out := make([]string, 0, end-start+1)
	for ln := start; ln <= end; ln++ {
		out = append(out, fmt.Sprintf("%d\t%s", ln, lines[ln-1]))
	}
	return strings.Join(out, "\n")
}

// LineCount reports the line count of normFile and whether it is a loaded text file.
func (s *SnapshotFiles) LineCount(normFile string) (int, bool) {
	if s == nil {
		return 0, false
	}
	lines, ok := s.files[normFile]
	if !ok {
		return 0, false
	}
	return len(lines), true
}

func readSnapshotTextFile(path string) ([]string, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	if bytes.IndexByte(data[:min(len(data), binaryProbeBytes)], 0) >= 0 {
		return nil, false, nil
	}
	return splitLines(data), true, nil
}

func splitLines(data []byte) []string {
	lines := strings.Split(string(data), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return lines
}

func normaliseQuoteText(quote string) (string, QuoteVerdict) {
	norm := collapseWhitespace(stripReadPrefixes(quote))
	if !hasLetterOrDigit(norm) {
		return "", QuoteNoText
	}
	if len(strings.Fields(norm)) < 4 && utf8.RuneCountInString(norm) < 20 {
		return "", QuoteTooShort
	}
	return norm, ""
}

func stripReadPrefixes(quote string) string {
	lines := strings.Split(quote, "\n")
	for i, line := range lines {
		lines[i] = stripReadLinePrefix(line)
	}
	return strings.Join(lines, "\n")
}

func stripReadLinePrefix(line string) string {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	digitStart := i
	for i < len(line) && line[i] >= '0' && line[i] <= '9' {
		i++
	}
	if i == digitStart {
		return line
	}
	if strings.HasPrefix(line[i:], "\t") {
		return line[i+1:]
	}
	if strings.HasPrefix(line[i:], "→") {
		return line[i+len("→"):]
	}
	return line
}

func collapseWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func hasLetterOrDigit(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return true
		}
	}
	return false
}

func parseFileSuffix(raw string) fileSuffix {
	m := fileLineSuffixRe.FindStringSubmatchIndex(raw)
	if m == nil {
		return fileSuffix{base: raw}
	}
	base := raw[:m[0]]
	if m[4] >= 0 {
		return fileSuffix{base: base, hasSuffix: true}
	}
	n, err := strconv.Atoi(raw[m[2]:m[3]])
	if err != nil {
		return fileSuffix{base: base, hasSuffix: true, hasSingle: true, singleOK: false}
	}
	return fileSuffix{base: base, hasSuffix: true, hasSingle: true, singleOK: true, single: n}
}

func (s *SnapshotFiles) resolveQuoteFile(file string, line int) (string, []string, QuoteVerdict) {
	trimmed := strings.TrimSpace(file)
	if trimmed == "" || strings.HasPrefix(trimmed, "~") {
		return "", nil, QuoteNoFile
	}
	sfx := parseFileSuffix(trimmed)
	if sfx.base == "" || strings.HasPrefix(sfx.base, "~") {
		return "", nil, QuoteNoFile
	}
	normFile, lines, ok := s.resolveTextFile(sfx.base)
	if !ok {
		return "", nil, QuoteNoFile
	}
	if sfx.hasSingle && (!sfx.singleOK || sfx.single != line) {
		return "", nil, QuoteNotNear
	}
	return normFile, lines, ""
}

func (s *SnapshotFiles) resolveTextFile(cleanPath string) (string, []string, bool) {
	if cleanPath == "" || strings.HasPrefix(cleanPath, "~") || strings.ContainsRune(cleanPath, 0) {
		return "", nil, false
	}
	candidate := cleanPath
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(s.root, candidate)
	}
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", nil, false
	}
	rel, err := filepath.Rel(s.root, resolved)
	if err != nil {
		return "", nil, false
	}
	slashRel := filepath.ToSlash(rel)
	if slashRel == "." || slashRel == ".." || strings.HasPrefix(slashRel, "../") || strings.HasPrefix(slashRel, "/") {
		return "", nil, false
	}
	lines, ok := s.files[slashRel]
	if !ok {
		return "", nil, false
	}
	return slashRel, lines, true
}
