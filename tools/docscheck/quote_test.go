package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func writeQuoteTestFile(t *testing.T, root, rel string, content []byte) string {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", filepath.Dir(full), err)
	}
	if err := os.WriteFile(full, content, 0o644); err != nil {
		t.Fatalf("WriteFile(%q): %v", full, err)
	}
	return full
}

func buildNumberedLines(n int, overrides map[int]string) string {
	lines := make([]string, n)
	for i := range n {
		lineNum := i + 1
		if text, ok := overrides[lineNum]; ok {
			lines[i] = text
		} else {
			lines[i] = fmt.Sprintf("filler line %d with enough words for quotes", lineNum)
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func TestCheckQuote_WindowAndExactness(t *testing.T) {
	snapRoot := t.TempDir()
	docBody := buildNumberedLines(205, map[int]string{
		189: "window start one eighty nine",
		190: "line one ninety alpha",
		191: "First\u00a0line   with   NBSP",
		192: "Run `rollproof verify` in your Cluster before Deployment.",
		193: "Third\tline\twith\ttabs",
		194: "line one ninety four",
		195: "window end one ninety five",
		196: "outside window one ninety six",
	})
	writeQuoteTestFile(t, snapRoot, "docs/p.md", []byte(docBody))

	// >64 KiB single line to verify no bufio.Scanner 64 KiB token limit.
	hugePrefix := strings.Repeat("x", 70*1024)
	writeQuoteTestFile(t, snapRoot, "docs/large.md", []byte(hugePrefix+" large file trailing four words\n"))

	sf, err := OpenSnapshotFiles(snapRoot)
	if err != nil {
		t.Fatalf("OpenSnapshotFiles: %v", err)
	}

	targetQuote := "Run `rollproof verify` in your Cluster before Deployment."

	cases := []struct {
		name     string
		file     string
		line     int
		quote    string
		want     QuoteVerdict
		wantFile string
	}{
		{
			name:     "exact line match",
			file:     "docs/p.md",
			line:     192,
			quote:    targetQuote,
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "minus 3 lines",
			file:     "docs/p.md",
			line:     189,
			quote:    targetQuote,
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "plus 3 lines",
			file:     "docs/p.md",
			line:     195,
			quote:    targetQuote,
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "minus 4 lines is not-near",
			file:     "docs/p.md",
			line:     188,
			quote:    targetQuote,
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "plus 4 lines is not-near",
			file:     "docs/p.md",
			line:     196,
			quote:    targetQuote,
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "case sensitive fails when uppercased",
			file:     "docs/p.md",
			line:     192,
			quote:    "Run `rollproof verify` in your CLUSTER before Deployment.",
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "markdown preserving fails when backticks stripped",
			file:     "docs/p.md",
			line:     192,
			quote:    "Run rollproof verify in your Cluster before Deployment.",
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "multiline quote with NBSP and collapsed Unicode whitespace inside 7-line window",
			file:     "docs/p.md",
			line:     192,
			quote:    "First line with\u00a0NBSP\nRun `rollproof verify` in your Cluster before Deployment.\nThird line with tabs",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "multiline quote spanning full 7-line window passes",
			file:     "docs/p.md",
			line:     192,
			quote:    "window start one eighty nine line one ninety alpha First line with NBSP Run `rollproof verify` in your Cluster before Deployment. Third line with tabs line one ninety four window end one ninety five",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "multiline quote exceeding 7-line window fails not-near",
			file:     "docs/p.md",
			line:     192,
			quote:    "window end one ninety five outside window one ninety six",
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "large line over 64 KiB loads and matches",
			file:     "docs/large.md",
			line:     1,
			quote:    "large file trailing four words",
			want:     QuoteFound,
			wantFile: "docs/large.md",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verdict, normFile := sf.CheckQuote(tc.file, tc.line, tc.quote)
			if verdict != tc.want || normFile != tc.wantFile {
				t.Errorf("CheckQuote(%q, %d, %q) = (%q, %q), want (%q, %q)",
					tc.file, tc.line, tc.quote, verdict, normFile, tc.want, tc.wantFile)
			}
		})
	}
}

func TestCheckQuote_PrefixesAndPaths(t *testing.T) {
	base := t.TempDir()
	realParent := filepath.Join(base, "real")
	snapRoot := filepath.Join(realParent, "repo")
	linkParent := filepath.Join(base, "link")
	if err := os.MkdirAll(snapRoot, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.Symlink(realParent, linkParent); err != nil {
		t.Fatalf("Symlink parent: %v", err)
	}

	outsideFile := filepath.Join(realParent, "outside.md")
	if err := os.WriteFile(outsideFile, []byte("outside secret four words here\n"), 0o644); err != nil {
		t.Fatalf("WriteFile outside: %v", err)
	}

	docLines := buildNumberedLines(200, map[int]string{
		10:  "alpha beta gamma delta",
		12:  "12 foo bar baz qux",
		14:  "a b c",
		15:  "12 alpha beta gamma delta",
		16:  "12\tline with literal tab prefix in file",
		190: "line one hundred and ninety",
		191: "line one hundred and ninety one",
		192: "Exact quote on line one ninety two.",
		193: "Followed by line one ninety three.",
	})
	absDoc := writeQuoteTestFile(t, snapRoot, "docs/p.md", []byte(docLines))
	symlinkAbsDoc := filepath.Join(linkParent, "repo", "docs", "p.md")

	// 0-byte empty file.
	writeQuoteTestFile(t, snapRoot, "docs/empty.md", []byte{})

	// Binary file: NUL at byte 8191 (index 8191 of 8192 bytes).
	bin8191 := bytes.Repeat([]byte("a"), 8192)
	bin8191[8191] = 0
	writeQuoteTestFile(t, snapRoot, "docs/bin8191.bin", bin8191)

	// Text file: NUL at byte 8192 (the 8193rd byte) must be accepted as text.
	text8192 := append(bytes.Repeat([]byte("b"), 8192), 0)
	text8192 = append(text8192, []byte("\nvalid text after byte 8192\n")...)
	writeQuoteTestFile(t, snapRoot, "docs/text8192.txt", text8192)

	// Non-UTF8 text file (no NUL in first 8192 bytes) loads without error.
	nonUTF8 := []byte("\xff\xfe non utf8 text with four words\n")
	writeQuoteTestFile(t, snapRoot, "docs/nonutf8.txt", nonUTF8)

	// Symlink inside snapshot pointing outside snapshot must not be indexed or resolvable.
	if err := os.Symlink(outsideFile, filepath.Join(snapRoot, "docs", "escape-link.md")); err != nil {
		t.Fatalf("Symlink escape: %v", err)
	}

	// Nested directory path normalises to forward-slash repo-relative path.
	writeQuoteTestFile(t, snapRoot, "docs/sub/nested.md", []byte("nested directory file four words\n"))

	sf, err := OpenSnapshotFiles(snapRoot)
	if err != nil {
		t.Fatalf("OpenSnapshotFiles: %v", err)
	}
	sfViaLink, err := OpenSnapshotFiles(filepath.Join(linkParent, "repo"))
	if err != nil {
		t.Fatalf("OpenSnapshotFiles via symlinked parent: %v", err)
	}

	lineCount, ok := sf.LineCount("docs/p.md")
	if !ok || lineCount != 200 {
		t.Fatalf("LineCount(docs/p.md) = (%d, %v), want (200, true)", lineCount, ok)
	}

	cases := []struct {
		name     string
		sf       *SnapshotFiles
		file     string
		line     int
		quote    string
		want     QuoteVerdict
		wantFile string
	}{
		{
			name:     "strips tab read prefix",
			sf:       sf,
			file:     "docs/p.md",
			line:     192,
			quote:    "192\tExact quote on line one ninety two.",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "strips arrow read prefix with leading spaces",
			sf:       sf,
			file:     "docs/p.md",
			line:     192,
			quote:    "   192→Exact quote on line one ninety two.",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "strips multiline mixed tab and arrow read prefixes",
			sf:       sf,
			file:     "docs/p.md",
			line:     192,
			quote:    "   192→Exact quote on line one ninety two.\n193\tFollowed by line one ninety three.",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "does not strip digits followed by space without tab or arrow (positive match)",
			sf:       sf,
			file:     "docs/p.md",
			line:     12,
			quote:    "12 foo bar baz qux",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "does not strip digits followed by space without tab or arrow (negative proof)",
			sf:       sf,
			file:     "docs/p.md",
			line:     10,
			quote:    "12 alpha beta gamma delta",
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "does not strip digits followed by space before word count check",
			sf:       sf,
			file:     "docs/p.md",
			line:     14,
			quote:    "12 a b c",
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "accepts repo-relative nested path",
			sf:       sf,
			file:     "./docs/sub/nested.md",
			line:     1,
			quote:    "nested directory file four words",
			want:     QuoteFound,
			wantFile: "docs/sub/nested.md",
		},
		{
			name:     "rejects NUL byte in file path",
			sf:       sf,
			file:     "docs/p.md\x00",
			line:     1,
			quote:    "valid four word quote text",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "accepts repo-relative path",
			sf:       sf,
			file:     "docs/p.md",
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "accepts dot-slash path",
			sf:       sf,
			file:     "./docs/p.md",
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "accepts absolute snapshot path",
			sf:       sf,
			file:     absDoc,
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "accepts symlinked parent directory path",
			sf:       sf,
			file:     symlinkAbsDoc,
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "accepts real path when snapshot opened via symlinked parent",
			sf:       sfViaLink,
			file:     absDoc,
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "accepts dot-slash path with matching :N suffix",
			sf:       sf,
			file:     "./docs/p.md:192",
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "accepts path with :A-B range suffix",
			sf:       sf,
			file:     "docs/p.md:190-195",
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "single :N suffix mismatch returns not-near",
			sf:       sf,
			file:     "docs/p.md:190",
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "huge :N integer overflow returns not-near",
			sf:       sf,
			file:     "docs/p.md:99999999999999999999999",
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "line 0 is out of range (not-near)",
			sf:       sf,
			file:     "docs/p.md",
			line:     0,
			quote:    "filler line 1 with enough words",
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "lineCount + 1 is out of range (not-near)",
			sf:       sf,
			file:     "docs/p.md",
			line:     lineCount + 1,
			quote:    "filler line 200 with enough words",
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "rejects empty path",
			sf:       sf,
			file:     "",
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "rejects bare :12 suffix",
			sf:       sf,
			file:     ":12",
			line:     12,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "rejects dot path",
			sf:       sf,
			file:     ".",
			line:     1,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "rejects tilde path",
			sf:       sf,
			file:     "~/docs/p.md",
			line:     192,
			quote:    "Exact quote on line one ninety two.",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "rejects escaping path",
			sf:       sf,
			file:     "../outside.md",
			line:     1,
			quote:    "outside secret four words here",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "rejects /etc/hosts",
			sf:       sf,
			file:     "/etc/hosts",
			line:     1,
			quote:    "valid four word quote text",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "rejects existing file outside snapshot",
			sf:       sf,
			file:     outsideFile,
			line:     1,
			quote:    "outside secret four words here",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "rejects symlink inside snapshot pointing outside",
			sf:       sf,
			file:     "docs/escape-link.md",
			line:     1,
			quote:    "outside secret four words here",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "rejects directory",
			sf:       sf,
			file:     "docs",
			line:     1,
			quote:    "valid four word quote text",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "rejects missing file",
			sf:       sf,
			file:     "docs/missing.md",
			line:     1,
			quote:    "valid four word quote text",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "rejects binary file with NUL at byte 8191",
			sf:       sf,
			file:     "docs/bin8191.bin",
			line:     1,
			quote:    "valid four word quote text",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "accepts text file with NUL at byte 8192 (8193rd byte)",
			sf:       sf,
			file:     "docs/text8192.txt",
			line:     2,
			quote:    "valid text after byte 8192",
			want:     QuoteFound,
			wantFile: "docs/text8192.txt",
		},
		{
			name:     "accepts non-UTF8 text file without NUL in first 8192 bytes",
			sf:       sf,
			file:     "docs/nonutf8.txt",
			line:     1,
			quote:    "non utf8 text with four words",
			want:     QuoteFound,
			wantFile: "docs/nonutf8.txt",
		},
		{
			name:     "precedence: no-text before no-file",
			sf:       sf,
			file:     "docs/nonexistent.md",
			line:     1,
			quote:    "| --- |",
			want:     QuoteNoText,
			wantFile: "",
		},
		{
			name:     "precedence: too-short before no-file",
			sf:       sf,
			file:     "docs/nonexistent.md",
			line:     1,
			quote:    "short",
			want:     QuoteTooShort,
			wantFile: "",
		},
		{
			name:     "precedence: no-file before :N mismatch",
			sf:       sf,
			file:     "missing.md:190",
			line:     192,
			quote:    "valid four word quote text",
			want:     QuoteNoFile,
			wantFile: "",
		},
		{
			name:     "empty file returns not-near at line 1",
			sf:       sf,
			file:     "docs/empty.md",
			line:     1,
			quote:    "valid four word quote text",
			want:     QuoteNotNear,
			wantFile: "",
		},
		{
			name:     "nil SnapshotFiles returns no-file",
			sf:       nil,
			file:     "docs/p.md",
			line:     1,
			quote:    "valid four word quote text",
			want:     QuoteNoFile,
			wantFile: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verdict, normFile := tc.sf.CheckQuote(tc.file, tc.line, tc.quote)
			if verdict != tc.want || normFile != tc.wantFile {
				t.Errorf("CheckQuote(%q, %d, %q) = (%q, %q), want (%q, %q)",
					tc.file, tc.line, tc.quote, verdict, normFile, tc.want, tc.wantFile)
			}
		})
	}

	// Verify 0-byte empty file helpers and binary exclusion in LineCount/ValidateEvidencePath/Excerpt.
	if gotN, gotOK := sf.LineCount("docs/empty.md"); !gotOK || gotN != 0 {
		t.Errorf("LineCount(empty.md) = (%d, %v), want (0, true)", gotN, gotOK)
	}
	if _, err := sf.ValidateEvidencePath("docs/empty.md", 1); err == nil {
		t.Error("ValidateEvidencePath(empty.md, 1) = nil, want error")
	}
	if got := sf.Excerpt("docs/empty.md", 1, 10); got != "" {
		t.Errorf("Excerpt(empty.md, 1, 10) = %q, want empty", got)
	}
	if gotN, gotOK := sf.LineCount("docs/bin8191.bin"); gotOK || gotN != 0 {
		t.Errorf("LineCount(bin8191.bin) = (%d, %v), want (0, false)", gotN, gotOK)
	}
	var nilSF *SnapshotFiles
	if gotN, gotOK := nilSF.LineCount("docs/p.md"); gotOK || gotN != 0 {
		t.Errorf("nil.LineCount = (%d, %v), want (0, false)", gotN, gotOK)
	}
}

func TestCheckQuote_TextAndLengthAndReviewFocus4(t *testing.T) {
	snapRoot := t.TempDir()
	docBody := strings.Join([]string{
		"a fail",
		"alpha beta gammab",          // 3 words, 17 runes
		"alpha beta gamma123",        // 3 words, 19 runes
		"alpha beta gamma1234",       // 3 words, 20 runes
		"seventeen-char-wd xy 28chk", // 3 words, 26 runes
		"prefix_word middle_wd endwd28",
		"a b c d",
		"ééé ááá óóóóó", // 3 words, 13 runes, 24 UTF-8 bytes
		"① ② ③ ④",       // Unicode numbers (\p{N})
	}, "\n") + "\n"
	writeQuoteTestFile(t, snapRoot, "docs/p.md", []byte(docBody))

	// Review Focus #4: CRLF line endings and no trailing newline.
	crlfNoTrailing := "first crlf line\r\nsecond crlf line\r\nthird crlf line\r\nfourth crlf line without newline"
	writeQuoteTestFile(t, snapRoot, "docs/crlf.md", []byte(crlfNoTrailing))
	writeQuoteTestFile(t, snapRoot, "docs/single_nl.md", []byte("\n"))
	writeQuoteTestFile(t, snapRoot, "docs/single_crlf.md", []byte("\r\n"))

	sf, err := OpenSnapshotFiles(snapRoot)
	if err != nil {
		t.Fatalf("OpenSnapshotFiles: %v", err)
	}

	if n, ok := sf.LineCount("docs/crlf.md"); !ok || n != 4 {
		t.Fatalf("LineCount(docs/crlf.md) = (%d, %v), want (4, true)", n, ok)
	}
	if n, ok := sf.LineCount("docs/single_nl.md"); !ok || n != 1 {
		t.Fatalf("LineCount(docs/single_nl.md) = (%d, %v), want (1, true)", n, ok)
	}
	if n, ok := sf.LineCount("docs/single_crlf.md"); !ok || n != 1 {
		t.Fatalf("LineCount(docs/single_crlf.md) = (%d, %v), want (1, true)", n, ok)
	}

	cases := []struct {
		name     string
		file     string
		line     int
		quote    string
		want     QuoteVerdict
		wantFile string
	}{
		{
			name:     "markdown table separator has no letter or digit",
			file:     "docs/p.md",
			line:     1,
			quote:    "| --- |",
			want:     QuoteNoText,
			wantFile: "",
		},
		{
			name:     "read prefix only leaves empty text",
			file:     "docs/p.md",
			line:     1,
			quote:    "192→",
			want:     QuoteNoText,
			wantFile: "",
		},
		{
			name:     "a fail is too short",
			file:     "docs/p.md",
			line:     1,
			quote:    "a fail",
			want:     QuoteTooShort,
			wantFile: "",
		},
		{
			name:     "3 words 17 runes is too short",
			file:     "docs/p.md",
			line:     2,
			quote:    "alpha beta gammab",
			want:     QuoteTooShort,
			wantFile: "",
		},
		{
			name:     "3 words 19 runes is too short",
			file:     "docs/p.md",
			line:     3,
			quote:    "alpha beta gamma123",
			want:     QuoteTooShort,
			wantFile: "",
		},
		{
			name:     "3 words 20 runes passes",
			file:     "docs/p.md",
			line:     4,
			quote:    "alpha beta gamma1234",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "3 words 28 runes passes",
			file:     "docs/p.md",
			line:     6,
			quote:    "prefix_word middle_wd endwd2",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "4 words 7 runes passes",
			file:     "docs/p.md",
			line:     7,
			quote:    "a b c d",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "Review Focus #4: 3-word multibyte UTF-8 >=20 bytes but <20 runes is too-short",
			file:     "docs/p.md",
			line:     8,
			quote:    "ééé ááá óóóóó",
			want:     QuoteTooShort,
			wantFile: "",
		},
		{
			name:     "unicode numbers count as letter or digit",
			file:     "docs/p.md",
			line:     9,
			quote:    "① ② ③ ④",
			want:     QuoteFound,
			wantFile: "docs/p.md",
		},
		{
			name:     "Review Focus #4: CRLF multiline quote without trailing newline",
			file:     "docs/crlf.md",
			line:     3,
			quote:    "second crlf line\r\nthird crlf line\r\nfourth crlf line without newline",
			want:     QuoteFound,
			wantFile: "docs/crlf.md",
		},
	}

	const utf8Short = "ééé ááá óóóóó"
	if len(utf8Short) < 20 || utf8.RuneCountInString(utf8Short) >= 20 {
		t.Fatalf("test fixture invariant violated: bytes=%d runes=%d", len(utf8Short), utf8.RuneCountInString(utf8Short))
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verdict, normFile := sf.CheckQuote(tc.file, tc.line, tc.quote)
			if verdict != tc.want || normFile != tc.wantFile {
				t.Errorf("CheckQuote(%q, %d, %q) = (%q, %q), want (%q, %q)",
					tc.file, tc.line, tc.quote, verdict, normFile, tc.want, tc.wantFile)
			}
		})
	}
}

func TestValidateEvidencePath(t *testing.T) {
	base := t.TempDir()
	realParent := filepath.Join(base, "real")
	snapRoot := filepath.Join(realParent, "repo")
	linkParent := filepath.Join(base, "link")
	if err := os.MkdirAll(snapRoot, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.Symlink(realParent, linkParent); err != nil {
		t.Fatalf("Symlink: %v", err)
	}
	outsideFile := filepath.Join(realParent, "outside.md")
	if err := os.WriteFile(outsideFile, []byte("outside\n"), 0o644); err != nil {
		t.Fatalf("WriteFile outside: %v", err)
	}

	absDoc := writeQuoteTestFile(t, snapRoot, "docs/p.md", []byte("one\ntwo\nthree\n"))
	writeQuoteTestFile(t, snapRoot, "docs/bin.dat", []byte{0, 1, 2, 3})

	sf, err := OpenSnapshotFiles(snapRoot)
	if err != nil {
		t.Fatalf("OpenSnapshotFiles: %v", err)
	}

	valid := []struct {
		name string
		file string
		line int
		want string
	}{
		{"repo-relative", "docs/p.md", 1, "docs/p.md"},
		{"dot-slash", "./docs/p.md", 2, "docs/p.md"},
		{"absolute snapshot path", absDoc, 3, "docs/p.md"},
		{"symlinked parent", filepath.Join(linkParent, "repo", "docs", "p.md"), 2, "docs/p.md"},
	}
	for _, tc := range valid {
		t.Run("accepts "+tc.name, func(t *testing.T) {
			got, err := sf.ValidateEvidencePath(tc.file, tc.line)
			if err != nil {
				t.Fatalf("ValidateEvidencePath(%q, %d) unexpected error: %v", tc.file, tc.line, err)
			}
			if got != tc.want {
				t.Errorf("ValidateEvidencePath(%q, %d) = %q, want %q", tc.file, tc.line, got, tc.want)
			}
		})
	}

	invalid := []struct {
		name string
		sf   *SnapshotFiles
		file string
		line int
	}{
		{"nil receiver", nil, "docs/p.md", 1},
		{"empty path", sf, "", 1},
		{"whitespace path", sf, "   ", 1},
		{"single line suffix :12", sf, "docs/p.md:12", 1},
		{"range suffix :10-12", sf, "docs/p.md:10-12", 1},
		{"tilde path", sf, "~/docs/p.md", 1},
		{"escaping relative path", sf, "../outside.md", 1},
		{"outside absolute path", sf, outsideFile, 1},
		{"binary file", sf, "docs/bin.dat", 1},
		{"directory", sf, "docs", 1},
		{"dot", sf, ".", 1},
		{"missing file", sf, "docs/missing.md", 1},
		{"line 0", sf, "docs/p.md", 0},
		{"line > lineCount", sf, "docs/p.md", 4},
	}
	for _, tc := range invalid {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			got, err := tc.sf.ValidateEvidencePath(tc.file, tc.line)
			if err == nil {
				t.Errorf("ValidateEvidencePath(%q, %d) = %q, nil; want error", tc.file, tc.line, got)
			}
			if got != "" {
				t.Errorf("ValidateEvidencePath(%q, %d) returned non-empty normFile %q on error", tc.file, tc.line, got)
			}
		})
	}
}

func TestExcerpt(t *testing.T) {
	base := t.TempDir()

	// OpenSnapshotFiles error cases: empty, missing, non-dir.
	if _, err := OpenSnapshotFiles(""); err == nil {
		t.Error("OpenSnapshotFiles(\"\") = nil, want error")
	}
	if _, err := OpenSnapshotFiles(filepath.Join(base, "missing")); err == nil {
		t.Error("OpenSnapshotFiles(missing) = nil, want error")
	}
	regularFile := filepath.Join(base, "not-a-dir.txt")
	if err := os.WriteFile(regularFile, []byte("hi\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := OpenSnapshotFiles(regularFile); err == nil {
		t.Error("OpenSnapshotFiles(regular file) = nil, want error")
	}

	if os.Geteuid() != 0 {
		unreadableRoot := filepath.Join(base, "unreadable-snap")
		unreadableFile := writeQuoteTestFile(t, unreadableRoot, "secret.md", []byte("secret\n"))
		if err := os.Chmod(unreadableFile, 0o000); err != nil {
			t.Fatalf("Chmod unreadable: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chmod(unreadableFile, 0o644)
		})
		if _, err := OpenSnapshotFiles(unreadableRoot); err == nil {
			t.Error("OpenSnapshotFiles with unreadable file = nil, want error")
		}
	}

	roSnap := filepath.Join(base, "ro-snap")
	writeQuoteTestFile(t, roSnap, "docs/ro.md", []byte("read only snapshot file words\n"))
	roFile := filepath.Join(roSnap, "docs", "ro.md")
	roDocsDir := filepath.Join(roSnap, "docs")
	if err := os.Chmod(roFile, 0o444); err != nil {
		t.Fatalf("Chmod ro file: %v", err)
	}
	if err := os.Chmod(roDocsDir, 0o555); err != nil {
		t.Fatalf("Chmod ro dir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(roDocsDir, 0o755)
		_ = os.Chmod(roFile, 0o644)
	})
	roSF, err := OpenSnapshotFiles(roSnap)
	if err != nil {
		t.Fatalf("OpenSnapshotFiles on read-only snapshot: %v", err)
	}
	if v, nf := roSF.CheckQuote("docs/ro.md", 1, "read only snapshot file words"); v != QuoteFound || nf != "docs/ro.md" {
		t.Errorf("CheckQuote on read-only snapshot = (%q, %q), want (found, docs/ro.md)", v, nf)
	}

	snapRoot := filepath.Join(base, "snap")
	lines25 := make([]string, 25)
	for i := range 25 {
		lines25[i] = fmt.Sprintf("line-%02d", i+1)
	}
	writeQuoteTestFile(t, snapRoot, "docs/long.md", []byte(strings.Join(lines25, "\n")+"\n"))
	writeQuoteTestFile(t, snapRoot, "docs/short.md", []byte("one\ntwo\nthree\nfour\nfive\n"))
	writeQuoteTestFile(t, snapRoot, "docs/crlf.md", []byte("alpha\r\nbeta\r\ngamma\r\n"))

	sf, err := OpenSnapshotFiles(snapRoot)
	if err != nil {
		t.Fatalf("OpenSnapshotFiles: %v", err)
	}

	t.Run("clamped at start line 1", func(t *testing.T) {
		got := sf.Excerpt("docs/long.md", 1, 10)
		want := "1\tline-01\n2\tline-02\n3\tline-03\n4\tline-04\n5\tline-05\n6\tline-06\n7\tline-07\n8\tline-08\n9\tline-09\n10\tline-10\n11\tline-11"
		if got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("clamped at end lineCount", func(t *testing.T) {
		got := sf.Excerpt("docs/long.md", 25, 10)
		want := "15\tline-15\n16\tline-16\n17\tline-17\n18\tline-18\n19\tline-19\n20\tline-20\n21\tline-21\n22\tline-22\n23\tline-23\n24\tline-24\n25\tline-25"
		if got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("middle full radius 10 gives 21 lines", func(t *testing.T) {
		got := sf.Excerpt("docs/long.md", 13, 10)
		split := strings.Split(got, "\n")
		if len(split) != 21 {
			t.Fatalf("len = %d, want 21 (%q)", len(split), got)
		}
		if split[0] != "3\tline-03" || split[20] != "23\tline-23" {
			t.Errorf("bounds = (%q, %q), want (\"3\\tline-03\", \"23\\tline-23\")", split[0], split[20])
		}
	})

	t.Run("short file fewer than 21 lines", func(t *testing.T) {
		got := sf.Excerpt("docs/short.md", 3, 10)
		want := "1\tone\n2\ttwo\n3\tthree\n4\tfour\n5\tfive"
		if got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("CRLF lines stripped of carriage return", func(t *testing.T) {
		got := sf.Excerpt("docs/crlf.md", 2, 10)
		if strings.Contains(got, "\r") {
			t.Errorf("excerpt contains \\r: %q", got)
		}
		want := "1\talpha\n2\tbeta\n3\tgamma"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("missing normFile or nil receiver or negative radius returns empty", func(t *testing.T) {
		if got := sf.Excerpt("docs/missing.md", 1, 10); got != "" {
			t.Errorf("missing file excerpt = %q, want empty", got)
		}
		if got := sf.Excerpt("./docs/long.md", 1, 10); got != "" {
			t.Errorf("unnormalised path excerpt = %q, want empty", got)
		}
		if got := sf.Excerpt("docs/long.md", 5, -1); got != "" {
			t.Errorf("negative radius excerpt = %q, want empty", got)
		}
		if got := sf.Excerpt("docs/long.md", 50, 10); got != "" {
			t.Errorf("out-of-range line excerpt = %q, want empty", got)
		}
		var nilSF *SnapshotFiles
		if got := nilSF.Excerpt("docs/long.md", 1, 10); got != "" {
			t.Errorf("nil receiver excerpt = %q, want empty", got)
		}
	})
}
