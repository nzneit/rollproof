package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const lockHelperEnv = "DOCSCHECK_TEST_LOCK_CACHE_DIR"

func TestHelperHoldLock(t *testing.T) {
	cacheDir := os.Getenv(lockHelperEnv)
	if cacheDir == "" {
		return
	}
	lock, err := AcquireLock(cacheDir)
	if err != nil {
		t.Fatalf("AcquireLock: %v", err)
	}
	t.Cleanup(func() {
		if relErr := lock.Release(); relErr != nil {
			t.Errorf("Release: %v", relErr)
		}
	})
	if _, err := fmt.Println("LOCKED"); err != nil {
		t.Fatalf("write LOCKED marker: %v", err)
	}
	for {
		time.Sleep(time.Second)
	}
}

func TestAcquireLock(t *testing.T) {
	t.Run("acquires lock, blocks second run, preserves file across idempotent release", func(t *testing.T) {
		var nilLock *Lock
		if err := nilLock.Release(); err != nil {
			t.Fatalf("nil Lock.Release() returned error: %v", err)
		}

		cacheDir := canonicalTempDir(t)
		lock, err := AcquireLock(cacheDir)
		if err != nil {
			t.Fatalf("AcquireLock failed: %v", err)
		}

		lockPath := filepath.Join(cacheDir, "rpdc", "lock")
		if _, statErr := os.Stat(lockPath); statErr != nil {
			t.Fatalf("lock file %q missing after AcquireLock: %v", lockPath, statErr)
		}

		_, err = AcquireLock(cacheDir)
		requireUsageError(t, err)

		if err := lock.Release(); err != nil {
			t.Fatalf("first Release() failed: %v", err)
		}
		if err := lock.Release(); err != nil {
			t.Fatalf("second Release() failed: %v", err)
		}
		if _, statErr := os.Stat(lockPath); statErr != nil {
			t.Fatalf("lock file %q should remain on disk after Release(): %v", lockPath, statErr)
		}

		reacquired, err := AcquireLock(cacheDir)
		if err != nil {
			t.Fatalf("AcquireLock after Release() failed: %v", err)
		}
		if err := reacquired.Release(); err != nil {
			t.Fatalf("reacquired Release() failed: %v", err)
		}
	})

	t.Run("empty or unwritable cacheDir returns UsageError", func(t *testing.T) {
		_, err := AcquireLock("")
		requireUsageError(t, err)

		base := canonicalTempDir(t)
		writeFileTest(t, filepath.Join(base, "rpdc"), "not a directory\n")
		_, err = AcquireLock(base)
		requireUsageError(t, err)

		if os.Geteuid() != 0 {
			roCache := filepath.Join(base, "ro-cache")
			if err := os.MkdirAll(roCache, 0o755); err != nil {
				t.Fatalf("mkdir ro-cache: %v", err)
			}
			if err := os.Chmod(roCache, 0o555); err != nil {
				t.Fatalf("chmod ro-cache: %v", err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(roCache, 0o755); err != nil {
					t.Errorf("restore ro-cache chmod: %v", err)
				}
			})
			_, err = AcquireLock(roCache)
			requireUsageError(t, err)
		}
	})

	t.Run("subprocess holding lock blocks AcquireLock and SIGKILL releases immediately", func(t *testing.T) {
		cacheDir := canonicalTempDir(t)
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestHelperHoldLock$")
		cmd.Env = append(os.Environ(), lockHelperEnv+"="+cacheDir)

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatalf("StdoutPipe: %v", err)
		}
		var stderr bytes.Buffer
		cmd.Stderr = &stderr

		if err := cmd.Start(); err != nil {
			t.Fatalf("start lock helper: %v", err)
		}
		waited := false
		t.Cleanup(func() {
			if !waited && cmd.Process != nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		})

		line, readErr := bufio.NewReader(stdout).ReadString('\n')
		if readErr != nil {
			t.Fatalf("read lock helper readiness: %v (stderr=%q)", readErr, stderr.String())
		}
		if strings.TrimSpace(line) != "LOCKED" {
			t.Fatalf("lock helper output = %q, want LOCKED (stderr=%q)", line, stderr.String())
		}

		_, err = AcquireLock(cacheDir)
		requireUsageError(t, err)

		if err := cmd.Process.Signal(syscall.SIGKILL); err != nil {
			t.Fatalf("SIGKILL lock helper: %v", err)
		}
		if waitErr := cmd.Wait(); waitErr == nil {
			t.Fatal("expected killed lock helper to exit with error")
		}
		waited = true

		lock, err := AcquireLock(cacheDir)
		if err != nil {
			t.Fatalf("AcquireLock immediately after SIGKILL failed: %v", err)
		}
		if err := lock.Release(); err != nil {
			t.Fatalf("Release after SIGKILL reacquire failed: %v", err)
		}
	})
}

func TestUnpackSnapshot(t *testing.T) {
	t.Run("unpacks through symlinked cacheDir, excludes sensitive paths, sets read-only, and refreshes cleanly", func(t *testing.T) {
		base := canonicalTempDir(t)
		repoDir := filepath.Join(base, "repo")
		initTestRepo(t, repoDir)

		writeFileTest(t, filepath.Join(repoDir, "README.md"), "# Rollproof\n")
		writeFileTest(t, filepath.Join(repoDir, "docs", "a..b.md"), "# Double Dot\n")
		writeFileTest(t, filepath.Join(repoDir, "docs", "file with spaces.md"), "# Spaces\n")
		writeFileTest(t, filepath.Join(repoDir, "docs", "plans", "p.md"), "plan\n")
		writeFileTest(t, filepath.Join(repoDir, "docs", "specs", "2026-11-13-rollproof-design.md"), "spec\n")
		writeFileTest(t, filepath.Join(repoDir, "docs", "proofs", "x.md"), "proof\n")
		writeFileTest(t, filepath.Join(repoDir, "tools", "docscheck", "x.go"), "package main\n")
		writeFileTest(t, filepath.Join(repoDir, "AGENTS.md"), "root agents\n")
		writeFileTest(t, filepath.Join(repoDir, "nested", "CLAUDE.md"), "nested claude\n")
		execPath := filepath.Join(repoDir, "scripts", "check.sh")
		writeFileTest(t, execPath, "#!/bin/sh\necho ok\n")
		if err := os.Chmod(execPath, 0o755); err != nil {
			t.Fatalf("chmod exec script: %v", err)
		}
		commitAllTest(t, repoDir, "commit 1")
		sha1 := gitOutputTest(t, repoDir, "rev-parse", "HEAD")

		realCacheParent := filepath.Join(base, "real-cache-parent")
		if err := os.MkdirAll(realCacheParent, 0o755); err != nil {
			t.Fatalf("mkdir realCacheParent: %v", err)
		}
		linkCacheParent := filepath.Join(base, "link-cache-parent")
		if err := os.Symlink(realCacheParent, linkCacheParent); err != nil {
			t.Fatalf("symlink cache parent: %v", err)
		}
		cacheDir := filepath.Join(linkCacheParent, "cache")
		wantSnapRoot := filepath.Join(realCacheParent, "cache", "rpdc", "repo")
		restoreWritableCleanup(t, wantSnapRoot)

		snapRoot, err := UnpackSnapshot(t.Context(), repoDir, sha1, cacheDir)
		if err != nil {
			t.Fatalf("UnpackSnapshot commit 1 failed: %v", err)
		}
		if snapRoot != wantSnapRoot {
			t.Fatalf("snapRoot = %q, want canonicalised %q", snapRoot, wantSnapRoot)
		}

		absentPaths := []string{
			".git",
			"AGENTS.md",
			filepath.Join("nested", "CLAUDE.md"),
			filepath.Join("docs", "plans"),
			filepath.Join("docs", "specs"),
			filepath.Join("docs", "proofs"),
			filepath.Join("tools", "docscheck"),
		}
		for _, rel := range absentPaths {
			if _, statErr := os.Lstat(filepath.Join(snapRoot, rel)); !errors.Is(statErr, fs.ErrNotExist) {
				t.Errorf("excluded path %q exists in snapshot: statErr=%v", rel, statErr)
			}
		}

		assertFileContent(t, filepath.Join(snapRoot, "README.md"), "# Rollproof\n")
		assertFileContent(t, filepath.Join(snapRoot, "docs", "a..b.md"), "# Double Dot\n")
		assertFileContent(t, filepath.Join(snapRoot, "docs", "file with spaces.md"), "# Spaces\n")

		gotFiles := countSnapshotRegularFilesAndAssertReadOnly(t, snapRoot)
		wantFiles := expectedIncludedFileCount(t, repoDir, sha1)
		if gotFiles != wantFiles {
			t.Errorf("snapshot regular file count = %d, want %d", gotFiles, wantFiles)
		}

		execInfo, err := os.Stat(filepath.Join(snapRoot, "scripts", "check.sh"))
		if err != nil {
			t.Fatalf("stat exec script: %v", err)
		}
		if execInfo.Mode().Perm()&0o111 == 0 {
			t.Errorf("executable script lost execute bit: mode=%o", execInfo.Mode().Perm())
		}
		readmeInfo, err := os.Stat(filepath.Join(snapRoot, "README.md"))
		if err != nil {
			t.Fatalf("stat README.md: %v", err)
		}
		if readmeInfo.Mode().Perm()&0o111 != 0 {
			t.Errorf("non-executable README.md gained execute bit: mode=%o", readmeInfo.Mode().Perm())
		}

		// Second unpack replaces previous read-only tree cleanly.
		if err := os.Remove(filepath.Join(repoDir, "docs", "a..b.md")); err != nil {
			t.Fatalf("remove docs/a..b.md: %v", err)
		}
		writeFileTest(t, filepath.Join(repoDir, "docs", "second.md"), "# Second\n")
		commitAllTest(t, repoDir, "commit 2")
		sha2 := gitOutputTest(t, repoDir, "rev-parse", "HEAD")

		snapRoot2, err := UnpackSnapshot(t.Context(), repoDir, sha2, cacheDir)
		if err != nil {
			t.Fatalf("UnpackSnapshot commit 2 failed: %v", err)
		}
		if snapRoot2 != wantSnapRoot {
			t.Fatalf("snapRoot2 = %q, want %q", snapRoot2, wantSnapRoot)
		}
		if _, statErr := os.Lstat(filepath.Join(snapRoot2, "docs", "a..b.md")); !errors.Is(statErr, fs.ErrNotExist) {
			t.Errorf("stale file docs/a..b.md still present after second unpack: %v", statErr)
		}
		assertFileContent(t, filepath.Join(snapRoot2, "docs", "second.md"), "# Second\n")
		if got := countSnapshotRegularFilesAndAssertReadOnly(t, snapRoot2); got != expectedIncludedFileCount(t, repoDir, sha2) {
			t.Errorf("second unpack file count = %d, want %d", got, expectedIncludedFileCount(t, repoDir, sha2))
		}
	})

	t.Run("commit with symlink, gitlink count mismatch, invalid SHA, or bad inputs returns non-UsageError and cleans up dest", func(t *testing.T) {
		base := canonicalTempDir(t)
		repoDir := filepath.Join(base, "repo")
		initTestRepo(t, repoDir)

		writeFileTest(t, filepath.Join(repoDir, "README.md"), "# Root\n")
		// Large blob after symlink entry exercises early pipe close without SIGPIPE deadlock.
		writeFileTest(t, filepath.Join(repoDir, "z-large.txt"), strings.Repeat("x", 256*1024))
		if err := os.Symlink("README.md", filepath.Join(repoDir, "a-link.md")); err != nil {
			t.Fatalf("symlink failed: %v", err)
		}
		commitAllTest(t, repoDir, "commit with symlink and large blob")
		symlinkSHA := gitOutputTest(t, repoDir, "rev-parse", "HEAD")

		cacheDir := filepath.Join(base, "cache")
		dest := filepath.Join(cacheDir, "rpdc", "repo")
		restoreWritableCleanup(t, dest)

		// Pre-existing regular file at dest is replaced cleanly before unpack fails.
		writeFileTest(t, dest, "stale regular file\n")

		_, err := UnpackSnapshot(t.Context(), repoDir, symlinkSHA, cacheDir)
		requireNonUsageError(t, err)
		if _, statErr := os.Lstat(dest); !errors.Is(statErr, fs.ErrNotExist) {
			t.Errorf("partial dest %q not cleaned up after symlink error: %v", dest, statErr)
		}

		// Commit containing a gitlink (160000) triggers regular-file count mismatch.
		if err := os.Remove(filepath.Join(repoDir, "a-link.md")); err != nil {
			t.Fatalf("remove a-link.md: %v", err)
		}
		runGitTest(t, repoDir, "rm", "--cached", "a-link.md")
		runGitTest(t, repoDir, "update-index", "--add", "--cacheinfo", "160000,"+symlinkSHA+",submod")
		runGitTest(t, repoDir, "-c", "user.name=test", "-c", "user.email=test@example.invalid", "commit", "-m", "commit with gitlink")
		gitlinkSHA := gitOutputTest(t, repoDir, "rev-parse", "HEAD")

		_, err = UnpackSnapshot(t.Context(), repoDir, gitlinkSHA, cacheDir)
		requireNonUsageError(t, err)
		if _, statErr := os.Lstat(dest); !errors.Is(statErr, fs.ErrNotExist) {
			t.Errorf("partial dest %q not cleaned up after count mismatch: %v", dest, statErr)
		}

		_, err = UnpackSnapshot(t.Context(), repoDir, "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef", cacheDir)
		requireNonUsageError(t, err)
		if _, statErr := os.Lstat(dest); !errors.Is(statErr, fs.ErrNotExist) {
			t.Errorf("partial dest %q not cleaned up after invalid SHA error: %v", dest, statErr)
		}

		for _, tc := range []struct {
			name  string
			repo  string
			sha   string
			cache string
		}{
			{name: "empty cacheDir", repo: repoDir, sha: gitlinkSHA, cache: ""},
			{name: "empty repoRoot", repo: "", sha: gitlinkSHA, cache: cacheDir},
			{name: "empty commitSHA", repo: repoDir, sha: "", cache: cacheDir},
			{name: "dash commitSHA", repo: repoDir, sha: "-HEAD", cache: cacheDir},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_, err := UnpackSnapshot(t.Context(), tc.repo, tc.sha, tc.cache)
				requireNonUsageError(t, err)
			})
		}
	})

	t.Run("rejects symlinked destination repo without deleting symlink target", func(t *testing.T) {
		base := canonicalTempDir(t)
		repoDir := filepath.Join(base, "repo")
		initTestRepo(t, repoDir)
		writeFileTest(t, filepath.Join(repoDir, "README.md"), "# Root\n")
		commitAllTest(t, repoDir, "init")
		sha := gitOutputTest(t, repoDir, "rev-parse", "HEAD")

		targetDir := filepath.Join(base, "precious-target")
		writeFileTest(t, filepath.Join(targetDir, "keep.txt"), "keep\n")

		cacheDir := filepath.Join(base, "cache")
		rpdcDir := filepath.Join(cacheDir, "rpdc")
		if err := os.MkdirAll(rpdcDir, 0o755); err != nil {
			t.Fatalf("mkdir rpdc: %v", err)
		}
		if err := os.Symlink(targetDir, filepath.Join(rpdcDir, "repo")); err != nil {
			t.Fatalf("symlink repo: %v", err)
		}

		_, err := UnpackSnapshot(t.Context(), repoDir, sha, cacheDir)
		requireNonUsageError(t, err)
		assertFileContent(t, filepath.Join(targetDir, "keep.txt"), "keep\n")
	})
}

func TestExtractTarSafe(t *testing.T) {
	t.Run("accepts PAX global/extended headers, double-dot filename, and out-of-order regular file", func(t *testing.T) {
		tarData := buildSyntheticTar(t, []tarEntrySpec{
			{hdr: &tar.Header{Name: "pax_global_header", Typeflag: tar.TypeXGlobalHeader, PAXRecords: map[string]string{"comment": "0123456789abcdef"}}},
			{hdr: &tar.Header{Name: "a..b.md", Typeflag: tar.TypeReg, Mode: 0o644}, body: "hello\n", paxRecords: map[string]string{"comment": "x"}},
			{hdr: &tar.Header{Name: "nested/dir/out-of-order.txt", Typeflag: tar.TypeReg, Mode: 0o755}, body: "world\n"},
			{hdr: &tar.Header{Name: "nested/dir/", Typeflag: tar.TypeDir, Mode: 0o755}},
			{hdr: &tar.Header{Name: "docs/plans/", Typeflag: tar.TypeDir, Mode: 0o755}},
			{hdr: &tar.Header{Name: "docs/plans/secret.md", Typeflag: tar.TypeReg, Mode: 0o644}, body: "skip\n"},
			{hdr: &tar.Header{Name: "AGENTS.md", Typeflag: tar.TypeReg, Mode: 0o644}, body: "skip\n"},
		})

		dest := canonicalTempDir(t)
		count, err := extractTarSafe(bytes.NewReader(tarData), dest)
		if err != nil {
			t.Fatalf("extractTarSafe failed: %v", err)
		}
		if count != 2 {
			t.Errorf("extracted count = %d, want 2", count)
		}
		assertFileContent(t, filepath.Join(dest, "a..b.md"), "hello\n")
		assertFileContent(t, filepath.Join(dest, "nested", "dir", "out-of-order.txt"), "world\n")
		if _, statErr := os.Lstat(filepath.Join(dest, "docs", "plans")); !errors.Is(statErr, fs.ErrNotExist) {
			t.Errorf("excluded dir docs/plans exists: %v", statErr)
		}
	})

	t.Run("rejects unsafe paths, types, duplicates, and truncated tar", func(t *testing.T) {
		cases := []struct {
			name string
			data []byte
		}{
			{name: "root slash dir", data: buildSingleRawTar(t, &tar.Header{Name: "/", Typeflag: tar.TypeDir, Mode: 0o755}, "")},
			{name: "dot dir", data: buildSingleRawTar(t, &tar.Header{Name: ".", Typeflag: tar.TypeDir, Mode: 0o755}, "")},
			{name: "dot reg", data: buildSingleRawTar(t, &tar.Header{Name: ".", Typeflag: tar.TypeReg, Mode: 0o644}, "x")},
			{name: "dot slash dir", data: buildSingleRawTar(t, &tar.Header{Name: "./", Typeflag: tar.TypeDir, Mode: 0o755}, "")},
			{name: "absolute path", data: buildSingleRawTar(t, &tar.Header{Name: "/etc/passwd", Typeflag: tar.TypeReg, Mode: 0o644}, "x")},
			{name: "leading dotdot escape", data: buildSingleRawTar(t, &tar.Header{Name: "../escape", Typeflag: tar.TypeReg, Mode: 0o644}, "x")},
			{name: "embedded dotdot", data: buildSingleRawTar(t, &tar.Header{Name: "a/../b", Typeflag: tar.TypeReg, Mode: 0o644}, "x")},
			{name: "excluded prefix with dotdot escape", data: buildSingleRawTar(t, &tar.Header{Name: "docs/plans/../secret", Typeflag: tar.TypeReg, Mode: 0o644}, "x")},
			{name: "trailing slash on TypeReg", data: buildTrailingSlashRegTar(t, "dir/")},
			{name: "dot slash dot dir", data: buildSingleRawTar(t, &tar.Header{Name: "./.", Typeflag: tar.TypeDir, Mode: 0o755}, "")},
			{
				name: "duplicate TypeReg entry",
				data: buildSyntheticTar(t, []tarEntrySpec{
					{hdr: &tar.Header{Name: "dup.md", Typeflag: tar.TypeReg, Mode: 0o644}, body: "one"},
					{hdr: &tar.Header{Name: "dup.md", Typeflag: tar.TypeReg, Mode: 0o644}, body: "two"},
				}),
			},
			{
				name: "TypeReg followed by TypeDir of same name",
				data: buildSyntheticTar(t, []tarEntrySpec{
					{hdr: &tar.Header{Name: "collide", Typeflag: tar.TypeReg, Mode: 0o644}, body: "one"},
					{hdr: &tar.Header{Name: "collide/", Typeflag: tar.TypeDir, Mode: 0o755}},
				}),
			},
			{name: "symlink", data: buildSingleRawTar(t, &tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "target", Mode: 0o777}, "")},
			{name: "symlink inside excluded dir", data: buildSingleRawTar(t, &tar.Header{Name: "docs/plans/link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd", Mode: 0o777}, "")},
			{name: "hardlink", data: buildSingleRawTar(t, &tar.Header{Name: "hard", Typeflag: tar.TypeLink, Linkname: "README.md", Mode: 0o644}, "")},
			{name: "fifo", data: buildSingleRawTar(t, &tar.Header{Name: "pipe", Typeflag: tar.TypeFifo, Mode: 0o644}, "")},
			{name: "char device", data: buildSingleRawTar(t, &tar.Header{Name: "chr", Typeflag: tar.TypeChar, Mode: 0o644, Devmajor: 1, Devminor: 3}, "")},
			{name: "block device", data: buildSingleRawTar(t, &tar.Header{Name: "blk", Typeflag: tar.TypeBlock, Mode: 0o644, Devmajor: 8, Devminor: 0}, "")},
			{
				name: "truncated tar stream",
				data: func() []byte {
					full := buildSyntheticTar(t, []tarEntrySpec{
						{hdr: &tar.Header{Name: "big.txt", Typeflag: tar.TypeReg, Mode: 0o644}, body: strings.Repeat("a", 600)},
					})
					return full[:700]
				}(),
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				dest := canonicalTempDir(t)
				_, err := extractTarSafe(bytes.NewReader(tc.data), dest)
				if err == nil {
					t.Fatalf("extractTarSafe unexpectedly succeeded for %s", tc.name)
				}
			})
		}
	})
}

func TestExtractSection15(t *testing.T) {
	base := canonicalTempDir(t)
	repoDir := filepath.Join(base, "repo")
	initTestRepo(t, repoDir)

	specRel := filepath.Join("docs", "specs", "2026-11-13-rollproof-design.md")
	specPath := filepath.Join(repoDir, specRel)

	// Commit 1: CRLF line endings, ### subheadings, and ## 16. Sources boundary.
	crlfDoc := strings.Join([]string{
		"## 14. Earlier",
		"ignored",
		"## 15. Not in the first release",
		"",
		"- Limit one.",
		"### Details",
		"- Sub-item.",
		"",
		"## 16. Sources",
		"- Should not appear.",
	}, "\r\n") + "\r\n"
	writeFileTest(t, specPath, crlfDoc)
	commitAllTest(t, repoDir, "section 15 with section 16 and CRLF")
	shaBounded := gitOutputTest(t, repoDir, "rev-parse", "HEAD")

	got, err := ExtractSection15(t.Context(), repoDir, shaBounded)
	if err != nil {
		t.Fatalf("ExtractSection15 bounded failed: %v", err)
	}
	wantBounded := strings.Join([]string{
		"## 15. Not in the first release",
		"",
		"- Limit one.",
		"### Details",
		"- Sub-item.",
	}, "\n")
	if got != wantBounded {
		t.Errorf("bounded Section 15 = %q, want %q", got, wantBounded)
	}

	// Commit 2: section 15 runs to EOF with no following ## heading.
	eofDoc := strings.Join([]string{
		"## 1. Intro",
		"intro",
		"## 15. Not in the first release",
		"",
		"- Last item.",
		"### Nested EOF",
		"- Trailing line.",
	}, "\n")
	writeFileTest(t, specPath, eofDoc)
	commitAllTest(t, repoDir, "section 15 to EOF")
	shaEOF := gitOutputTest(t, repoDir, "rev-parse", "HEAD")

	gotEOF, err := ExtractSection15(t.Context(), repoDir, shaEOF)
	if err != nil {
		t.Fatalf("ExtractSection15 EOF failed: %v", err)
	}
	wantEOF := strings.Join([]string{
		"## 15. Not in the first release",
		"",
		"- Last item.",
		"### Nested EOF",
		"- Trailing line.",
	}, "\n")
	if gotEOF != wantEOF {
		t.Errorf("EOF Section 15 = %q, want %q", gotEOF, wantEOF)
	}

	// Commit 3: heading missing (only near-match heading).
	writeFileTest(t, specPath, "## 15. Not in the first release extra\n- nope\n")
	commitAllTest(t, repoDir, "missing exact section 15 heading")
	shaNoHeading := gitOutputTest(t, repoDir, "rev-parse", "HEAD")

	_, err = ExtractSection15(t.Context(), repoDir, shaNoHeading)
	requireNonUsageError(t, err)

	// Commit 4: spec file deleted at commit.
	if err := os.Remove(specPath); err != nil {
		t.Fatalf("remove spec: %v", err)
	}
	writeFileTest(t, filepath.Join(repoDir, "README.md"), "still here\n")
	commitAllTest(t, repoDir, "delete spec")
	shaMissingFile := gitOutputTest(t, repoDir, "rev-parse", "HEAD")

	_, err = ExtractSection15(t.Context(), repoDir, shaMissingFile)
	requireNonUsageError(t, err)

	for _, tc := range []struct {
		name string
		repo string
		sha  string
	}{
		{name: "empty repoRoot", repo: "", sha: shaBounded},
		{name: "empty commitSHA", repo: repoDir, sha: ""},
		{name: "dash commitSHA", repo: repoDir, sha: "-HEAD"},
		{name: "invalid commitSHA", repo: repoDir, sha: "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ExtractSection15(t.Context(), tc.repo, tc.sha)
			requireNonUsageError(t, err)
		})
	}
}

type tarEntrySpec struct {
	hdr        *tar.Header
	body       string
	paxRecords map[string]string
}

func buildSyntheticTar(t *testing.T, entries []tarEntrySpec) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, entry := range entries {
		h := *entry.hdr
		if h.Typeflag == tar.TypeReg {
			h.Size = int64(len(entry.body))
		}
		if len(entry.paxRecords) > 0 {
			h.Format = tar.FormatPAX
			h.PAXRecords = entry.paxRecords
		}
		if err := tw.WriteHeader(&h); err != nil {
			t.Fatalf("WriteHeader(%q): %v", h.Name, err)
		}
		if h.Typeflag == tar.TypeReg && len(entry.body) > 0 {
			if _, err := tw.Write([]byte(entry.body)); err != nil {
				t.Fatalf("Write(%q): %v", h.Name, err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar Close: %v", err)
	}
	return buf.Bytes()
}

func buildSingleRawTar(t *testing.T, hdr *tar.Header, body string) []byte {
	t.Helper()
	return buildSyntheticTar(t, []tarEntrySpec{{hdr: hdr, body: body}})
}

func buildTrailingSlashRegTar(t *testing.T, name string) []byte {
	t.Helper()
	// tar.Writer forbids encoding TypeReg with a trailing slash, so build a TypeDir
	// block and patch its typeflag byte (156) and USTAR checksum (148..156) to TypeReg.
	raw := buildSingleRawTar(t, &tar.Header{Name: name, Typeflag: tar.TypeDir, Mode: 0o644}, "")
	raw[156] = tar.TypeReg
	for i := 148; i < 156; i++ {
		raw[i] = ' '
	}
	var sum int
	for _, b := range raw[:512] {
		sum += int(b)
	}
	copy(raw[148:156], fmt.Sprintf("%06o\x00 ", sum))
	return raw
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	if string(data) != want {
		t.Errorf("file %q = %q, want %q", path, string(data), want)
	}
}

func countSnapshotRegularFilesAndAssertReadOnly(t *testing.T, snapRoot string) int {
	t.Helper()
	count := 0
	err := filepath.WalkDir(snapRoot, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		if info.Mode().Perm()&0o222 != 0 {
			t.Errorf("path %q is writable: mode=%o", p, info.Mode().Perm())
		}
		if d.Type().IsRegular() {
			count++
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir(%q): %v", snapRoot, err)
	}
	return count
}

func expectedIncludedFileCount(t *testing.T, repoDir, sha string) int {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", "-C", repoDir, "ls-tree", "--full-tree", "-r", "-z", "--name-only", sha)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-tree: %v", err)
	}
	count := 0
	for entry := range bytes.SplitSeq(out, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		if !IsExcludedPath(string(entry)) {
			count++
		}
	}
	return count
}

func requireNonUsageError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected non-nil error, got nil")
	}
	if ue, ok := errors.AsType[*UsageError](err); ok {
		t.Fatalf("expected non-UsageError, got *UsageError: %v", ue)
	}
	if strings.TrimSpace(err.Error()) == "" {
		t.Error("error message is empty")
	}
}

func restoreWritableCleanup(t *testing.T, root string) {
	t.Helper()
	t.Cleanup(func() {
		if _, err := os.Lstat(root); errors.Is(err, fs.ErrNotExist) {
			return
		}
		walkErr := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			info, infoErr := d.Info()
			if infoErr != nil {
				return infoErr
			}
			perm := info.Mode().Perm() | 0o200
			if d.IsDir() {
				perm |= 0o700
			}
			return os.Chmod(p, perm)
		})
		if walkErr != nil {
			t.Errorf("restore writable permissions under %q: %v", root, walkErr)
		}
	})
}
