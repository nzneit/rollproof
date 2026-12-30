package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	t.Run("defaults with normalised page", func(t *testing.T) {
		opts, err := ParseArgs([]string{"./docs/first-run.md"}, KnownCards)
		if err != nil {
			t.Fatalf("ParseArgs returned unexpected error: %v", err)
		}
		if opts.Page != "docs/first-run.md" {
			t.Errorf("Page = %q, want %q", opts.Page, "docs/first-run.md")
		}
		if opts.Commit != "HEAD" {
			t.Errorf("Commit = %q, want %q", opts.Commit, "HEAD")
		}
		if opts.Goal != DefaultGoal {
			t.Errorf("Goal = %q, want %q", opts.Goal, DefaultGoal)
		}
		if opts.OutDir != "" {
			t.Errorf("OutDir = %q, want empty", opts.OutDir)
		}
		if opts.MaxUSD != DefaultMaxUSD {
			t.Errorf("MaxUSD = %v, want %v", opts.MaxUSD, DefaultMaxUSD)
		}
		wantCards := []string{"platform", "actions", "security"}
		if !slices.Equal(opts.Cards, wantCards) {
			t.Errorf("Cards = %v, want %v", opts.Cards, wantCards)
		}
	})

	t.Run("accepts double-dot inside filename", func(t *testing.T) {
		opts, err := ParseArgs([]string{"docs/a..b.md"}, KnownCards)
		if err != nil {
			t.Fatalf("ParseArgs returned unexpected error: %v", err)
		}
		if opts.Page != "docs/a..b.md" {
			t.Errorf("Page = %q, want %q", opts.Page, "docs/a..b.md")
		}
	})

	t.Run("positional args and flag errors", func(t *testing.T) {
		cases := []struct {
			name      string
			args      []string
			wantNames []string
		}{
			{name: "0 args", args: []string{}},
			{name: "0 args after flags", args: []string{"--cards", "none"}},
			{
				name:      "2 positional args",
				args:      []string{"docs/a.md", "docs/b.md"},
				wantNames: []string{"docs/a.md", "docs/b.md"},
			},
			{
				name:      "flag after page",
				args:      []string{"docs/a.md", "--cards", "none"},
				wantNames: []string{"docs/a.md", "--cards", "none"},
			},
			{name: "unknown flag", args: []string{"--nope", "docs/a.md"}},
			{name: "short help", args: []string{"-h"}},
			{name: "long help", args: []string{"--help"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := ParseArgs(tc.args, KnownCards)
				msg := requireUsageError(t, err)
				for _, name := range tc.wantNames {
					if !strings.Contains(msg, name) {
						t.Errorf("UsageError %q does not name positional arg %q", msg, name)
					}
				}
			})
		}
	})

	t.Run("page validation rejections", func(t *testing.T) {
		badPages := []string{
			"",
			".",
			"..",
			"/abs/path.md",
			"../outside.md",
			"docs/a/../../outside.md",
			"docs/a/../../../outside.md",
			"docs/plans/x.md",
			"docs/specs/x.md",
			"docs/proofs/x.md",
			"tools/docscheck/cli.go",
			"AGENTS.md",
			"sub/CLAUDE.md",
		}
		for _, page := range badPages {
			t.Run("reject_"+page, func(t *testing.T) {
				_, err := ParseArgs([]string{page}, KnownCards)
				requireUsageError(t, err)
			})
		}
	})

	t.Run("cards grammar", func(t *testing.T) {
		valid := []struct {
			flag string
			want []string
		}{
			{flag: "none", want: []string{}},
			{flag: "again,again,again", want: []string{"again", "again", "again"}},
			{flag: "platform,again,actions", want: []string{"platform", "again", "actions"}},
			{flag: "solo,kafka,sre", want: []string{"solo", "kafka", "sre"}},
		}
		for _, tc := range valid {
			t.Run("accept_"+tc.flag, func(t *testing.T) {
				opts, err := ParseArgs([]string{"--cards", tc.flag, "docs/a.md"}, KnownCards)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if opts.Cards == nil {
					t.Fatalf("Cards slice is nil, want non-nil slice %v", tc.want)
				}
				if !slices.Equal(opts.Cards, tc.want) {
					t.Errorf("Cards = %v, want %v", opts.Cards, tc.want)
				}
			})
		}

		invalid := []string{
			"",
			",platform",
			"platform,",
			"platform,,actions",
			"none,platform",
			"platform,none",
			"none,none",
			"platform,platform",
			"unknown",
		}
		for _, raw := range invalid {
			t.Run("reject_"+raw, func(t *testing.T) {
				_, err := ParseArgs([]string{"--cards", raw, "docs/a.md"}, KnownCards)
				requireUsageError(t, err)
			})
		}

		t.Run("respects knownCards parameter", func(t *testing.T) {
			_, err := ParseArgs([]string{"--cards", "platform", "docs/a.md"}, []string{"solo"})
			requireUsageError(t, err)
		})
	})

	t.Run("max-usd grammar", func(t *testing.T) {
		opts, err := ParseArgs([]string{"--max-usd", "1.50", "docs/a.md"}, KnownCards)
		if err != nil {
			t.Fatalf("unexpected error for 1.50: %v", err)
		}
		if opts.MaxUSD != MinMaxUSD {
			t.Errorf("MaxUSD = %v, want %v", opts.MaxUSD, MinMaxUSD)
		}

		for _, raw := range []string{"1.49", "NaN", "+Inf", "-Inf", "-1", "abc"} {
			t.Run("reject_"+raw, func(t *testing.T) {
				_, err := ParseArgs([]string{"--max-usd", raw, "docs/a.md"}, KnownCards)
				requireUsageError(t, err)
			})
		}
	})

	t.Run("commit grammar", func(t *testing.T) {
		opts, err := ParseArgs([]string{"--commit", "c6b95b9", "docs/a.md"}, KnownCards)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if opts.Commit != "c6b95b9" {
			t.Errorf("Commit = %q, want %q", opts.Commit, "c6b95b9")
		}

		for _, raw := range []string{"", "   ", "--all", "-foo"} {
			t.Run("reject_"+raw, func(t *testing.T) {
				_, err := ParseArgs([]string{"--commit", raw, "docs/a.md"}, KnownCards)
				requireUsageError(t, err)
			})
		}
	})

	t.Run("out flag", func(t *testing.T) {
		opts, err := ParseArgs([]string{"--out", "./work/out", "docs/a.md"}, KnownCards)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if opts.OutDir != "./work/out" {
			t.Errorf("OutDir = %q, want %q", opts.OutDir, "./work/out")
		}

		_, err = ParseArgs([]string{"--out", "", "docs/a.md"}, KnownCards)
		requireUsageError(t, err)
	})

	t.Run("goal flag", func(t *testing.T) {
		const rawGoal = "  Follow the steps verbatim.  "
		opts, err := ParseArgs([]string{"--goal", rawGoal, "docs/a.md"}, KnownCards)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if opts.Goal != rawGoal {
			t.Errorf("Goal = %q, want %q", opts.Goal, rawGoal)
		}

		for _, raw := range []string{"", "   \t\n  "} {
			_, err := ParseArgs([]string{"--goal", raw, "docs/a.md"}, KnownCards)
			requireUsageError(t, err)
		}
	})
}

func TestIsExcludedPath(t *testing.T) {
	wantTrue := []string{
		"docs/plans",
		"docs/plans/a.md",
		"docs/specs/x",
		"docs/proofs/x",
		"tools/docscheck",
		"tools/docscheck/a.go",
		"AGENTS.md",
		"CLAUDE.md",
		"nested/dir/AGENTS.md",
		"a/b/CLAUDE.md",
		"AGENTS.md/x.md",
	}
	for _, p := range wantTrue {
		if !IsExcludedPath(p) {
			t.Errorf("IsExcludedPath(%q) = false, want true", p)
		}
	}

	wantFalse := []string{
		"docs/first-run.md",
		"docs/message-systems.md",
		"docs/a..b.md",
		"docs/plans-other/x.md",
		"MY_AGENTS.md",
	}
	for _, p := range wantFalse {
		if IsExcludedPath(p) {
			t.Errorf("IsExcludedPath(%q) = true, want false", p)
		}
	}
}

func TestResolvePreflight(t *testing.T) {
	base := canonicalTempDir(t)
	mainRepo := filepath.Join(base, "repo")
	initTestRepo(t, mainRepo)

	writeFileTest(t, filepath.Join(mainRepo, "docs", "first-run.md"), "# First Run\nStep 1\n")
	writeFileTest(t, filepath.Join(mainRepo, "README.md"), "# Readme\n")
	commitAllTest(t, mainRepo, "initial commit")

	writeFileTest(t, filepath.Join(mainRepo, "docs", "second.md"), "# Second\n")
	if err := os.WriteFile(filepath.Join(mainRepo, "docs", "exec.md"), []byte("# Exec\n"), 0o755); err != nil {
		t.Fatalf("write exec.md: %v", err)
	}
	if err := os.Symlink("first-run.md", filepath.Join(mainRepo, "docs", "link.md")); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}
	commitAllTest(t, mainRepo, "second commit")
	headSHA := gitOutputTest(t, mainRepo, "rev-parse", "HEAD")

	linkedWT := filepath.Join(base, "linked-wt")
	runGitTest(t, mainRepo, "worktree", "add", linkedWT, "-b", "wt-branch")

	bareRepo := filepath.Join(base, "bare.git")
	runGitTest(t, base, "clone", "--bare", mainRepo, bareRepo)
	bareWT := filepath.Join(base, "bare-wt")
	runGitTest(t, bareRepo, "worktree", "add", bareWT, "main")

	wantDefaultOut := filepath.Join(base, "rollproof-work", "docs-check")

	t.Run("valid page from main clone, linked worktree, and bare worktree", func(t *testing.T) {
		installClaudeStub(t, "#!/bin/sh\nprintf '2.1.341 (Claude Code)\\n'\n")

		for _, tc := range []struct {
			name    string
			repoDir string
		}{
			{name: "main clone", repoDir: mainRepo},
			{name: "linked worktree", repoDir: linkedWT},
			{name: "bare repo worktree", repoDir: bareWT},
		} {
			t.Run(tc.name, func(t *testing.T) {
				opts := parseOK(t, "docs/first-run.md")
				got, err := ResolvePreflight(t.Context(), opts, tc.repoDir)
				if err != nil {
					t.Fatalf("ResolvePreflight failed: %v", err)
				}
				if len(got.ResolvedCommit) != 40 || got.ResolvedCommit != headSHA {
					t.Errorf("ResolvedCommit = %q (len %d), want %q", got.ResolvedCommit, len(got.ResolvedCommit), headSHA)
				}
				if got.RepoRoot != tc.repoDir {
					t.Errorf("RepoRoot = %q, want %q", got.RepoRoot, tc.repoDir)
				}
				if got.CLIVersion != "2.1.341 (Claude Code)" {
					t.Errorf("CLIVersion = %q, want %q", got.CLIVersion, "2.1.341 (Claude Code)")
				}
				if got.OutDir != wantDefaultOut {
					t.Errorf("OutDir = %q, want %q", got.OutDir, wantDefaultOut)
				}
				if got.DirtyTracked || got.DirtyWarning != "" {
					t.Errorf("unexpected dirty flags: DirtyTracked=%v DirtyWarning=%q", got.DirtyTracked, got.DirtyWarning)
				}
			})
		}
	})

	t.Run("explicit writable out overrides default and resolves relative to repoDir", func(t *testing.T) {
		installClaudeStub(t, "#!/bin/sh\nprintf '2.1.341 (Claude Code)\\n'\n")

		absOut := filepath.Join(base, "custom-out")
		opts := parseOK(t, "--out", absOut, "docs/first-run.md")
		got, err := ResolvePreflight(t.Context(), opts, mainRepo)
		if err != nil {
			t.Fatalf("ResolvePreflight failed: %v", err)
		}
		if got.OutDir != absOut {
			t.Errorf("OutDir = %q, want %q", got.OutDir, absOut)
		}

		subDir := filepath.Join(mainRepo, "docs")
		relOpts := parseOK(t, "--out", "../rel-out/nested", "docs/first-run.md")
		gotRel, err := ResolvePreflight(t.Context(), relOpts, subDir)
		if err != nil {
			t.Fatalf("ResolvePreflight failed for relative --out: %v", err)
		}
		wantRel := filepath.Join(mainRepo, "rel-out", "nested")
		if gotRel.OutDir != wantRel {
			t.Errorf("OutDir = %q, want %q", gotRel.OutDir, wantRel)
		}
		if _, statErr := os.Stat(filepath.Join(mainRepo, "rel-out")); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("ResolvePreflight created non-existent OutDir parent: statErr=%v", statErr)
		}
	})

	t.Run("missing, directory, and symlink pages at commit", func(t *testing.T) {
		installClaudeStub(t, "#!/bin/sh\nprintf '2.1.341 (Claude Code)\\n'\n")

		for _, page := range []string{"docs/missing.md", "docs", "docs/link.md"} {
			t.Run(page, func(t *testing.T) {
				opts := parseOK(t, page)
				_, err := ResolvePreflight(t.Context(), opts, mainRepo)
				requireUsageError(t, err)
			})
		}

		t.Run("executable regular file 100755 succeeds", func(t *testing.T) {
			opts := parseOK(t, "docs/exec.md")
			got, err := ResolvePreflight(t.Context(), opts, mainRepo)
			if err != nil {
				t.Fatalf("ResolvePreflight failed for 100755 file: %v", err)
			}
			if got.Page != "docs/exec.md" {
				t.Errorf("Page = %q, want %q", got.Page, "docs/exec.md")
			}
		})
	})

	t.Run("non-git repoDir", func(t *testing.T) {
		installClaudeStub(t, "#!/bin/sh\nprintf '2.1.341 (Claude Code)\\n'\n")
		nonGit := canonicalTempDir(t)
		_, err := ResolvePreflight(t.Context(), parseOK(t, "docs/first-run.md"), nonGit)
		requireUsageError(t, err)
	})

	t.Run("invalid commit", func(t *testing.T) {
		installClaudeStub(t, "#!/bin/sh\nprintf '2.1.341 (Claude Code)\\n'\n")

		opts := parseOK(t, "--commit", "not-a-ref", "docs/first-run.md")
		_, err := ResolvePreflight(t.Context(), opts, mainRepo)
		requireUsageError(t, err)
	})

	t.Run("uncommitted page at HEAD", func(t *testing.T) {
		installClaudeStub(t, "#!/bin/sh\nprintf '2.1.341 (Claude Code)\\n'\n")

		setupScratchWT := func(t *testing.T, name string) string {
			t.Helper()
			wt := filepath.Join(base, "wt-"+name)
			runGitTest(t, mainRepo, "worktree", "add", "--detach", wt, "HEAD")
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				runGitWithCtxTest(t, ctx, mainRepo, "worktree", "remove", "--force", wt)
			})
			return wt
		}

		t.Run("untracked in new subdirectory", func(t *testing.T) {
			wt := setupScratchWT(t, "untracked-subdir")
			writeFileTest(t, filepath.Join(wt, "docs", "newdir", "p.md"), "new\n")
			_, err := ResolvePreflight(t.Context(), parseOK(t, "docs/newdir/p.md"), wt)
			msg := requireUsageError(t, err)
			if !strings.Contains(msg, "commit the page first") {
				t.Errorf("err = %q, want substring %q", msg, "commit the page first")
			}
		})

		t.Run("newly staged", func(t *testing.T) {
			wt := setupScratchWT(t, "newly-staged")
			writeFileTest(t, filepath.Join(wt, "docs", "staged.md"), "staged\n")
			runGitTest(t, wt, "add", "docs/staged.md")
			_, err := ResolvePreflight(t.Context(), parseOK(t, "docs/staged.md"), wt)
			msg := requireUsageError(t, err)
			if !strings.Contains(msg, "commit the page first") {
				t.Errorf("err = %q, want substring %q", msg, "commit the page first")
			}
		})

		t.Run("modified", func(t *testing.T) {
			wt := setupScratchWT(t, "modified")
			writeFileTest(t, filepath.Join(wt, "docs", "first-run.md"), "edited\n")
			_, err := ResolvePreflight(t.Context(), parseOK(t, "docs/first-run.md"), wt)
			msg := requireUsageError(t, err)
			if !strings.Contains(msg, "commit the page first") {
				t.Errorf("err = %q, want substring %q", msg, "commit the page first")
			}
		})

		t.Run("deleted", func(t *testing.T) {
			wt := setupScratchWT(t, "deleted")
			if err := os.Remove(filepath.Join(wt, "docs", "first-run.md")); err != nil {
				t.Fatalf("remove failed: %v", err)
			}
			_, err := ResolvePreflight(t.Context(), parseOK(t, "docs/first-run.md"), wt)
			msg := requireUsageError(t, err)
			if !strings.Contains(msg, "commit the page first") {
				t.Errorf("err = %q, want substring %q", msg, "commit the page first")
			}
		})

		t.Run("staged rename rejects both old and new paths", func(t *testing.T) {
			wt := setupScratchWT(t, "renamed")
			runGitTest(t, wt, "mv", "docs/first-run.md", "docs/renamed.md")
			for _, page := range []string{"docs/first-run.md", "docs/renamed.md"} {
				_, err := ResolvePreflight(t.Context(), parseOK(t, page), wt)
				msg := requireUsageError(t, err)
				if !strings.Contains(msg, "commit the page first") {
					t.Errorf("page %q err = %q, want substring %q", page, msg, "commit the page first")
				}
			}
		})
	})

	t.Run("dirty working tree warnings and non-HEAD commit", func(t *testing.T) {
		installClaudeStub(t, "#!/bin/sh\nprintf '2.1.341 (Claude Code)\\n'\n")

		wt := filepath.Join(base, "wt-dirty")
		runGitTest(t, mainRepo, "worktree", "add", "--detach", wt, "HEAD")
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			runGitWithCtxTest(t, ctx, mainRepo, "worktree", "remove", "--force", wt)
		})

		// Untracked other file -> no dirty warning.
		writeFileTest(t, filepath.Join(wt, "notes.txt"), "untracked\n")
		gotUntracked, err := ResolvePreflight(t.Context(), parseOK(t, "docs/first-run.md"), wt)
		if err != nil {
			t.Fatalf("unexpected error with untracked other file: %v", err)
		}
		if gotUntracked.DirtyTracked || gotUntracked.DirtyWarning != "" {
			t.Errorf("untracked other file set dirty fields: %+v", gotUntracked)
		}

		// Modified other tracked file -> DirtyTracked true + non-empty warning.
		writeFileTest(t, filepath.Join(wt, "README.md"), "# Modified Readme\n")
		gotDirty, err := ResolvePreflight(t.Context(), parseOK(t, "docs/first-run.md"), wt)
		if err != nil {
			t.Fatalf("unexpected error with dirty other tracked file: %v", err)
		}
		if !gotDirty.DirtyTracked || gotDirty.DirtyWarning == "" {
			t.Errorf("expected DirtyTracked=true and non-empty DirtyWarning, got %+v", gotDirty)
		}

		// Dirty working tree including modified <page>, but --commit HEAD~1 -> clean check.
		writeFileTest(t, filepath.Join(wt, "docs", "first-run.md"), "dirty page in wt\n")
		gotOld, err := ResolvePreflight(t.Context(), parseOK(t, "--commit", "HEAD~1", "docs/first-run.md"), wt)
		if err != nil {
			t.Fatalf("unexpected error with --commit HEAD~1: %v", err)
		}
		if gotOld.DirtyTracked || gotOld.DirtyWarning != "" {
			t.Errorf("--commit HEAD~1 should clear dirty state, got %+v", gotOld)
		}
	})

	t.Run("claude binary failures", func(t *testing.T) {
		t.Run("missing from PATH", func(t *testing.T) {
			installOnlyGitOnPATH(t)
			_, err := ResolvePreflight(t.Context(), parseOK(t, "docs/first-run.md"), mainRepo)
			requireUsageError(t, err)
		})

		t.Run("non-zero exit", func(t *testing.T) {
			installClaudeStub(t, "#!/bin/sh\nexit 1\n")
			_, err := ResolvePreflight(t.Context(), parseOK(t, "docs/first-run.md"), mainRepo)
			requireUsageError(t, err)
		})

		t.Run("empty or whitespace stdout", func(t *testing.T) {
			installClaudeStub(t, "#!/bin/sh\nprintf '   \\n'\n")
			_, err := ResolvePreflight(t.Context(), parseOK(t, "docs/first-run.md"), mainRepo)
			requireUsageError(t, err)
		})
	})

	t.Run("out writability errors leave no files behind", func(t *testing.T) {
		installClaudeStub(t, "#!/bin/sh\nprintf '2.1.341 (Claude Code)\\n'\n")

		t.Run("existing regular file child ENOTDIR", func(t *testing.T) {
			regFile := filepath.Join(base, "regular-file")
			writeFileTest(t, regFile, "not a dir\n")
			_, err := ResolvePreflight(t.Context(), parseOK(t, "--out", filepath.Join(regFile, "child"), "docs/first-run.md"), mainRepo)
			requireUsageError(t, err)
		})

		t.Run("existing regular file as out", func(t *testing.T) {
			regFile := filepath.Join(base, "regular-file-out")
			writeFileTest(t, regFile, "not a dir\n")
			_, err := ResolvePreflight(t.Context(), parseOK(t, "--out", regFile, "docs/first-run.md"), mainRepo)
			requireUsageError(t, err)
		})

		t.Run("broken symlink as out", func(t *testing.T) {
			broken := filepath.Join(base, "broken-out")
			if err := os.Symlink(filepath.Join(base, "missing-target"), broken); err != nil {
				t.Fatalf("symlink failed: %v", err)
			}
			_, err := ResolvePreflight(t.Context(), parseOK(t, "--out", broken, "docs/first-run.md"), mainRepo)
			msg := requireUsageError(t, err)
			if !strings.Contains(msg, "broken symlink") {
				t.Errorf("err = %q, want substring %q", msg, "broken symlink")
			}
		})

		t.Run("broken symlink ancestor", func(t *testing.T) {
			broken := filepath.Join(base, "broken-ancestor")
			if err := os.Symlink(filepath.Join(base, "missing-target"), broken); err != nil {
				t.Fatalf("symlink failed: %v", err)
			}
			_, err := ResolvePreflight(t.Context(), parseOK(t, "--out", filepath.Join(broken, "child", "grandchild"), "docs/first-run.md"), mainRepo)
			msg := requireUsageError(t, err)
			if !strings.Contains(msg, "broken symlink") {
				t.Errorf("err = %q, want substring %q", msg, "broken symlink")
			}
		})

		if os.Geteuid() != 0 {
			t.Run("unwritable parent dir", func(t *testing.T) {
				roParent := filepath.Join(base, "ro-parent")
				if err := os.MkdirAll(roParent, 0o755); err != nil {
					t.Fatalf("mkdir failed: %v", err)
				}
				if err := os.Chmod(roParent, 0o555); err != nil {
					t.Fatalf("chmod failed: %v", err)
				}
				t.Cleanup(func() {
					if err := os.Chmod(roParent, 0o755); err != nil {
						t.Errorf("restore chmod failed: %v", err)
					}
				})

				_, err := ResolvePreflight(t.Context(), parseOK(t, "--out", filepath.Join(roParent, "child", "grandchild"), "docs/first-run.md"), mainRepo)
				requireUsageError(t, err)
				entries, readErr := os.ReadDir(roParent)
				if readErr != nil {
					t.Fatalf("ReadDir failed: %v", readErr)
				}
				if len(entries) != 0 {
					t.Errorf("expected no files/dirs created in %q, found %d", roParent, len(entries))
				}
			})

			t.Run("existing read-only out dir", func(t *testing.T) {
				roOut := filepath.Join(base, "ro-out")
				if err := os.MkdirAll(roOut, 0o755); err != nil {
					t.Fatalf("mkdir failed: %v", err)
				}
				if err := os.Chmod(roOut, 0o555); err != nil {
					t.Fatalf("chmod failed: %v", err)
				}
				t.Cleanup(func() {
					if err := os.Chmod(roOut, 0o755); err != nil {
						t.Errorf("restore chmod failed: %v", err)
					}
				})

				_, err := ResolvePreflight(t.Context(), parseOK(t, "--out", roOut, "docs/first-run.md"), mainRepo)
				requireUsageError(t, err)
				entries, readErr := os.ReadDir(roOut)
				if readErr != nil {
					t.Fatalf("ReadDir failed: %v", readErr)
				}
				if len(entries) != 0 {
					t.Errorf("expected no temp files left in %q, found %d", roOut, len(entries))
				}
			})
		}
	})
}

func requireUsageError(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("expected *UsageError, got nil")
	}
	var ue *UsageError
	if !errors.As(err, &ue) {
		t.Fatalf("expected *UsageError, got %T: %v", err, err)
	}
	if strings.TrimSpace(ue.Error()) == "" {
		t.Error("UsageError message is empty")
	}
	return ue.Error()
}

func parseOK(t *testing.T, args ...string) Options {
	t.Helper()
	opts, err := ParseArgs(args, KnownCards)
	if err != nil {
		t.Fatalf("ParseArgs(%v) failed: %v", args, err)
	}
	return opts
}

func canonicalTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	canon, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatalf("EvalSymlinks(%q) failed: %v", dir, err)
	}
	return canon
}

func initTestRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %q: %v", dir, err)
	}
	runGitTest(t, dir, "init", "-b", "main")
}

func writeFileTest(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %q: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %q: %v", path, err)
	}
}

func commitAllTest(t *testing.T, repoDir, msg string) {
	t.Helper()
	runGitTest(t, repoDir, "add", "-A")
	runGitTest(t, repoDir, "-c", "user.name=test", "-c", "user.email=test@example.invalid", "commit", "-m", msg)
}

func runGitTest(t *testing.T, dir string, args ...string) {
	t.Helper()
	runGitWithCtxTest(t, t.Context(), dir, args...)
}

func runGitWithCtxTest(t *testing.T, ctx context.Context, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %q failed: %v\n%s", args, dir, err, string(out))
	}
}

func gitOutputTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %q failed: %v\n%s", args, dir, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func installOnlyGitOnPATH(t *testing.T) string {
	t.Helper()
	gitBin, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("LookPath(git): %v", err)
	}
	binDir := t.TempDir()
	if err := os.Symlink(gitBin, filepath.Join(binDir, "git")); err != nil {
		t.Fatalf("symlink git: %v", err)
	}
	t.Setenv("PATH", binDir)
	return binDir
}

func installClaudeStub(t *testing.T, script string) {
	t.Helper()
	binDir := installOnlyGitOnPATH(t)
	stubPath := filepath.Join(binDir, "claude")
	if err := os.WriteFile(stubPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write claude stub: %v", err)
	}
}
