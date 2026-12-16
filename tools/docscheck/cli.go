// Package main implements the docscheck command.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// DefaultGoal is the resolved goal used when --goal is omitted.
const DefaultGoal = "Use this page for what it says it is for."

// DefaultMaxUSD is the default run cost cap in USD.
const DefaultMaxUSD = 3.0

// MinMaxUSD is the minimum allowed --max-usd value (turn 1's cap).
const MinMaxUSD = 1.50

const claudeVersionTimeout = 10 * time.Second

// DefaultCards is the default ordered list of card turns after turn 1.
var DefaultCards = []string{"platform", "actions", "security"}

// KnownCards lists all built-in persona card slugs.
var KnownCards = []string{"solo", "actions", "kafka", "platform", "sre", "security"}

var excludedPrefixes = []string{"docs/plans", "docs/specs", "docs/proofs", "tools/docscheck"}

// Options holds the validated CLI flags and pre-flight metadata for one run.
type Options struct {
	Page           string
	Commit         string
	ResolvedCommit string
	Goal           string
	OutDir         string
	RepoRoot       string
	CLIVersion     string
	Cards          []string
	MaxUSD         float64
	DirtyTracked   bool
	DirtyWarning   string
}

// UsageError indicates a CLI usage or pre-run environment failure that exits 1
// without creating a run folder.
type UsageError struct {
	Msg string
}

// Error returns the human-readable usage or pre-flight error message.
func (e *UsageError) Error() string {
	if e == nil {
		return ""
	}
	return e.Msg
}

// ParseArgs parses and validates CLI flags and the single positional <page> argument.
func ParseArgs(args []string, knownCards []string) (Options, error) {
	fs := flag.NewFlagSet("docscheck", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		commit   string
		cardsRaw string
		goal     string
		outDir   string
		maxUSD   float64
	)
	fs.StringVar(&commit, "commit", "HEAD", "commit whose page and code the run reads")
	fs.StringVar(&cardsRaw, "cards", strings.Join(DefaultCards, ","), "turns after the plain pass: card slugs, again, or none")
	fs.StringVar(&goal, "goal", "", "what the reader wants from the page")
	fs.StringVar(&outDir, "out", "", "folder that receives each run folder")
	fs.Float64Var(&maxUSD, "max-usd", DefaultMaxUSD, "cost limit in USD")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return Options{}, &UsageError{Msg: "usage: docscheck [flags] <page>"}
		}
		return Options{}, &UsageError{Msg: err.Error()}
	}

	var goalSet, outSet bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "goal":
			goalSet = true
		case "out":
			outSet = true
		}
	})

	pos := fs.Args()
	if len(pos) == 0 {
		return Options{}, &UsageError{Msg: "expected 1 <page> argument, got 0"}
	}
	if len(pos) > 1 {
		return Options{}, &UsageError{Msg: fmt.Sprintf("expected 1 <page> argument, got %d: %s", len(pos), strings.Join(pos, ", "))}
	}

	page, err := normalisePage(pos[0])
	if err != nil {
		return Options{}, err
	}
	cards, err := parseCards(cardsRaw, knownCards)
	if err != nil {
		return Options{}, err
	}
	if math.IsNaN(maxUSD) || math.IsInf(maxUSD, 0) || maxUSD < MinMaxUSD {
		return Options{}, &UsageError{Msg: fmt.Sprintf("invalid --max-usd %v: must be finite and >= %.2f", maxUSD, MinMaxUSD)}
	}
	if strings.TrimSpace(commit) == "" || strings.HasPrefix(commit, "-") {
		return Options{}, &UsageError{Msg: fmt.Sprintf("invalid --commit %q", commit)}
	}
	if outSet && outDir == "" {
		return Options{}, &UsageError{Msg: "--out must not be empty"}
	}
	if goalSet && strings.TrimSpace(goal) == "" {
		return Options{}, &UsageError{Msg: "--goal must not be empty"}
	}
	if !goalSet {
		goal = DefaultGoal
	}

	return Options{
		Page:   page,
		Commit: commit,
		Goal:   goal,
		OutDir: outDir,
		Cards:  cards,
		MaxUSD: maxUSD,
	}, nil
}

// IsExcludedPath reports whether rel lies within a path excluded from snapshots.
func IsExcludedPath(rel string) bool {
	clean := path.Clean(rel)
	for _, prefix := range excludedPrefixes {
		if clean == prefix || strings.HasPrefix(clean, prefix+"/") {
			return true
		}
	}
	return slices.ContainsFunc(strings.Split(clean, "/"), func(seg string) bool {
		return seg == "AGENTS.md" || seg == "CLAUDE.md"
	})
}

// ResolvePreflight verifies git repository state, committed page type,
// claude CLI availability, and output folder writability without mutating disk.
func ResolvePreflight(ctx context.Context, opts Options, repoDir string) (Options, error) {
	if repoDir == "" {
		repoDir = "."
	}
	absRepoDir, err := filepath.Abs(repoDir)
	if err != nil {
		return Options{}, &UsageError{Msg: fmt.Sprintf("cannot resolve directory %q: %v", repoDir, err)}
	}

	repoRoot, err := resolveRepoRoot(ctx, absRepoDir)
	if err != nil {
		return Options{}, err
	}
	resolvedCommit, err := resolveCommitSHA(ctx, repoRoot, opts.Commit)
	if err != nil {
		return Options{}, err
	}
	headSHA, err := resolveCommitSHA(ctx, repoRoot, "HEAD")
	if err != nil {
		return Options{}, err
	}

	opts.RepoRoot = repoRoot
	opts.ResolvedCommit = resolvedCommit
	opts.DirtyTracked = false
	opts.DirtyWarning = ""

	if resolvedCommit == headSHA {
		dirtyTracked, dirtyWarning, statusErr := inspectGitStatus(ctx, repoRoot, opts.Page)
		if statusErr != nil {
			return Options{}, statusErr
		}
		opts.DirtyTracked = dirtyTracked
		opts.DirtyWarning = dirtyWarning
	}

	if err := verifyRegularFileAtCommit(ctx, repoRoot, resolvedCommit, opts.Page); err != nil {
		return Options{}, err
	}
	cliVersion, err := readClaudeVersion(ctx)
	if err != nil {
		return Options{}, err
	}
	opts.CLIVersion = cliVersion

	outDir, err := resolveOutDir(ctx, opts.OutDir, repoRoot, absRepoDir)
	if err != nil {
		return Options{}, err
	}
	if err := probeWritable(outDir); err != nil {
		return Options{}, err
	}
	opts.OutDir = outDir
	return opts, nil
}

func normalisePage(raw string) (string, error) {
	if raw == "" || strings.HasPrefix(raw, "/") {
		return "", &UsageError{Msg: fmt.Sprintf("invalid page path %q: must be relative to repository root", raw)}
	}
	if slices.Contains(strings.Split(raw, "/"), "..") {
		return "", &UsageError{Msg: fmt.Sprintf("invalid page path %q: must not contain '..' segments", raw)}
	}
	clean := path.Clean(raw)
	if clean == "" || clean == "." || clean == ".." || strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "../") {
		return "", &UsageError{Msg: fmt.Sprintf("invalid page path %q", raw)}
	}
	if IsExcludedPath(clean) {
		return "", &UsageError{Msg: fmt.Sprintf("page path %q is excluded from checks", clean)}
	}
	return clean, nil
}

func parseCards(raw string, knownCards []string) ([]string, error) {
	if raw == "" {
		return nil, &UsageError{Msg: "--cards must not be empty"}
	}
	if raw == "none" {
		return []string{}, nil
	}
	allowed := make(map[string]bool, len(knownCards))
	for _, card := range knownCards {
		allowed[card] = true
	}
	parts := strings.Split(raw, ",")
	seen := make(map[string]bool, len(parts))
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if err := validateCardPart(part, allowed, seen); err != nil {
			return nil, err
		}
		out = append(out, part)
	}
	return out, nil
}

func validateCardPart(part string, allowed, seen map[string]bool) error {
	if part == "" {
		return &UsageError{Msg: "--cards must not contain empty segments"}
	}
	if part == "none" {
		return &UsageError{Msg: `--cards "none" cannot be combined with other entries`}
	}
	if part == "again" {
		return nil
	}
	if !allowed[part] {
		return &UsageError{Msg: fmt.Sprintf("unknown card %q", part)}
	}
	if seen[part] {
		return &UsageError{Msg: fmt.Sprintf("duplicate card %q", part)}
	}
	seen[part] = true
	return nil
}

func resolveRepoRoot(ctx context.Context, repoDir string) (string, error) {
	out, err := gitStdout(ctx, repoDir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", &UsageError{Msg: fmt.Sprintf("not a git work tree at %q: %v", repoDir, err)}
	}
	root := strings.TrimSpace(string(out))
	canon, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", &UsageError{Msg: fmt.Sprintf("cannot canonicalise repository root %q: %v", root, err)}
	}
	return canon, nil
}

func resolveCommitSHA(ctx context.Context, repoRoot, ref string) (string, error) {
	out, err := gitStdout(ctx, repoRoot, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", &UsageError{Msg: fmt.Sprintf("invalid commit %q: %v", ref, err)}
	}
	return strings.TrimSpace(string(out)), nil
}

func inspectGitStatus(ctx context.Context, repoRoot, page string) (bool, string, error) {
	out, err := gitStdout(ctx, repoRoot, "status", "--porcelain=v1", "-z", "-uall")
	if err != nil {
		return false, "", &UsageError{Msg: fmt.Sprintf("cannot inspect git status: %v", err)}
	}
	records := bytes.Split(out, []byte{0})
	dirtyTracked := false
	for i := 0; i < len(records); i++ {
		rec := records[i]
		if len(rec) == 0 {
			continue
		}
		if len(rec) < 4 || rec[2] != ' ' {
			return false, "", &UsageError{Msg: fmt.Sprintf("unexpected git status entry %q", string(rec))}
		}
		xy := string(rec[:2])
		if string(rec[3:]) == page {
			return false, "", &UsageError{Msg: fmt.Sprintf("commit the page first: %q has uncommitted changes", page)}
		}
		if strings.ContainsAny(xy, "RC") {
			if i+1 >= len(records) {
				return false, "", &UsageError{Msg: "truncated git status rename entry"}
			}
			i++
			if string(records[i]) == page {
				return false, "", &UsageError{Msg: fmt.Sprintf("commit the page first: %q has uncommitted changes", page)}
			}
		}
		if xy != "??" {
			dirtyTracked = true
		}
	}
	if dirtyTracked {
		return true, "warning: working tree has uncommitted changes to other tracked files; checking committed snapshot only", nil
	}
	return false, "", nil
}

func verifyRegularFileAtCommit(ctx context.Context, repoRoot, sha, page string) error {
	out, err := gitStdout(ctx, repoRoot, "--literal-pathspecs", "ls-tree", "--full-tree", "-z", sha, "--", page)
	if err != nil {
		return &UsageError{Msg: fmt.Sprintf("cannot inspect %q at commit %s: %v", page, sha, err)}
	}
	trimmed := bytes.TrimSuffix(out, []byte{0})
	if len(trimmed) == 0 {
		return &UsageError{Msg: fmt.Sprintf("page %q does not exist at commit %s", page, sha)}
	}
	entries := bytes.Split(trimmed, []byte{0})
	if len(entries) != 1 {
		return &UsageError{Msg: fmt.Sprintf("page %q is not a regular file at commit %s", page, sha)}
	}
	meta, entryPath, ok := strings.Cut(string(entries[0]), "\t")
	if !ok || entryPath != page {
		return &UsageError{Msg: fmt.Sprintf("page %q is not a regular file at commit %s", page, sha)}
	}
	fields := strings.Fields(meta)
	if len(fields) != 3 || fields[1] != "blob" || (fields[0] != "100644" && fields[0] != "100755") {
		return &UsageError{Msg: fmt.Sprintf("page %q is not a regular file at commit %s (%s)", page, sha, meta)}
	}
	return nil
}

func readClaudeVersion(ctx context.Context) (string, error) {
	subCtx, cancel := context.WithTimeout(ctx, claudeVersionTimeout)
	defer cancel()

	cmd := exec.CommandContext(subCtx, "claude", "--version")
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return "", &UsageError{Msg: fmt.Sprintf("claude --version failed: %v: %s", err, strings.TrimSpace(string(exitErr.Stderr)))}
		}
		return "", &UsageError{Msg: fmt.Sprintf("claude --version failed: %v", err)}
	}
	version := strings.TrimSpace(string(out))
	if version == "" {
		return "", &UsageError{Msg: "claude --version returned empty output"}
	}
	return version, nil
}

func resolveOutDir(ctx context.Context, rawOut, repoRoot, absRepoDir string) (string, error) {
	if rawOut == "" {
		out, err := gitStdout(ctx, repoRoot, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err != nil {
			return "", &UsageError{Msg: fmt.Sprintf("cannot determine git common directory: %v", err)}
		}
		commonDir := strings.TrimSpace(string(out))
		canonCommon, err := filepath.EvalSymlinks(commonDir)
		if err != nil {
			return "", &UsageError{Msg: fmt.Sprintf("cannot canonicalise git common directory %q: %v", commonDir, err)}
		}
		cloneRoot := canonCommon
		if filepath.Base(canonCommon) == ".git" {
			cloneRoot = filepath.Dir(canonCommon)
		}
		return filepath.Join(filepath.Dir(cloneRoot), "rollproof-work", "docs-check"), nil
	}
	if !filepath.IsAbs(rawOut) {
		return filepath.Join(absRepoDir, rawOut), nil
	}
	return filepath.Clean(rawOut), nil
}

func probeWritable(outDir string) error {
	if linfo, err := os.Lstat(outDir); err == nil && linfo.Mode()&os.ModeSymlink != 0 {
		if _, statErr := os.Stat(outDir); errors.Is(statErr, fs.ErrNotExist) {
			return &UsageError{Msg: fmt.Sprintf("output path %q is a broken symlink", outDir)}
		}
	}
	cur := outDir
	for {
		info, err := os.Stat(cur)
		if err == nil {
			if !info.IsDir() {
				return &UsageError{Msg: fmt.Sprintf("output path %q is not a directory", cur)}
			}
			return probeCreateTemp(cur, outDir)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return &UsageError{Msg: fmt.Sprintf("cannot access output path %q: %v", outDir, err)}
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return &UsageError{Msg: fmt.Sprintf("cannot find existing ancestor for output path %q", outDir)}
		}
		cur = parent
	}
}

func probeCreateTemp(dir, outDir string) error {
	f, err := os.CreateTemp(dir, ".docscheck-probe-*")
	if err != nil {
		return &UsageError{Msg: fmt.Sprintf("output directory %q is not writable: %v", outDir, err)}
	}
	name := f.Name()
	closeErr := f.Close()
	removeErr := os.Remove(name)
	if closeErr != nil {
		return &UsageError{Msg: fmt.Sprintf("cannot probe output directory %q: %v", outDir, closeErr)}
	}
	if removeErr != nil {
		return &UsageError{Msg: fmt.Sprintf("cannot remove probe file in %q: %v", outDir, removeErr)}
	}
	return nil
}

func gitStdout(ctx context.Context, dir string, args ...string) ([]byte, error) {
	fullArgs := append([]string{"-C", dir}, args...)
	cmd := exec.CommandContext(ctx, "git", fullArgs...)
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, err
	}
	return out, nil
}
