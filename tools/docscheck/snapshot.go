package main

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
)

const (
	section15SpecPath = "docs/specs/2026-11-13-rollproof-design.md"
	section15Heading  = "## 15. Not in the first release"
)

// Lock holds an exclusive non-blocking flock on <cacheDir>/rpdc/lock.
type Lock struct {
	mu   sync.Mutex
	file *os.File
}

// AcquireLock acquires an exclusive non-blocking flock on <cacheDir>/rpdc/lock.
// It returns *UsageError when cacheDir is empty, unwritable, or already locked.
func AcquireLock(cacheDir string) (*Lock, error) {
	if cacheDir == "" {
		return nil, &UsageError{Msg: "cache directory must not be empty"}
	}
	rpdcDir := filepath.Join(cacheDir, "rpdc")
	if err := os.MkdirAll(rpdcDir, 0o755); err != nil {
		return nil, &UsageError{Msg: fmt.Sprintf("cannot create cache directory %q: %v", rpdcDir, err)}
	}
	lockPath := filepath.Join(rpdcDir, "lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, &UsageError{Msg: fmt.Sprintf("cannot open lock file %q: %v", lockPath, err)}
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if closeErr := f.Close(); closeErr != nil {
			return nil, &UsageError{Msg: fmt.Sprintf("cannot lock %q: %v (close: %v)", lockPath, err, closeErr)}
		}
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, &UsageError{Msg: fmt.Sprintf("another docscheck run holds lock %q", lockPath)}
		}
		return nil, &UsageError{Msg: fmt.Sprintf("cannot lock %q: %v", lockPath, err)}
	}
	return &Lock{file: f}, nil
}

// Release closes the lock descriptor without unlinking the lock file.
// It is nil-safe and idempotent.
func (l *Lock) Release() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	f := l.file
	l.file = nil
	return f.Close()
}

// UnpackSnapshot unpacks commitSHA from repoRoot into <cacheDir>/rpdc/repo as a
// read-only tree excluding sensitive paths and returns its canonicalised path.
func UnpackSnapshot(ctx context.Context, repoRoot, commitSHA, cacheDir string) (string, error) {
	if cacheDir == "" {
		return "", errors.New("cache directory must not be empty")
	}
	if repoRoot == "" {
		return "", errors.New("repository root must not be empty")
	}
	if commitSHA == "" || strings.HasPrefix(commitSHA, "-") {
		return "", fmt.Errorf("invalid commit SHA %q", commitSHA)
	}

	dest := filepath.Join(cacheDir, "rpdc", "repo")
	if err := prepareSnapshotDir(dest); err != nil {
		return "", err
	}

	extracted, err := runGitArchive(ctx, repoRoot, commitSHA, dest)
	if err != nil {
		cleanupSnapshotDir(dest)
		return "", err
	}

	expected, err := countCommittedFiles(ctx, repoRoot, commitSHA)
	if err != nil {
		cleanupSnapshotDir(dest)
		return "", err
	}
	if extracted != expected {
		cleanupSnapshotDir(dest)
		return "", fmt.Errorf("snapshot regular file count mismatch: extracted %d, expected %d", extracted, expected)
	}

	if err := chmodReadOnly(dest); err != nil {
		cleanupSnapshotDir(dest)
		return "", err
	}

	canon, err := filepath.EvalSymlinks(dest)
	if err != nil {
		cleanupSnapshotDir(dest)
		return "", fmt.Errorf("canonicalise snapshot path %q: %w", dest, err)
	}
	return canon, nil
}

// ExtractSection15 extracts section 15 (from its heading up to the next "## "
// heading or EOF) from docs/specs/2026-11-13-rollproof-design.md at commitSHA.
func ExtractSection15(ctx context.Context, repoRoot, commitSHA string) (string, error) {
	if repoRoot == "" {
		return "", errors.New("repository root must not be empty")
	}
	if commitSHA == "" || strings.HasPrefix(commitSHA, "-") {
		return "", fmt.Errorf("invalid commit SHA %q", commitSHA)
	}

	raw, err := gitStdout(ctx, repoRoot, "show", commitSHA+":"+section15SpecPath)
	if err != nil {
		return "", fmt.Errorf("read %s at %s: %w", section15SpecPath, commitSHA, err)
	}
	norm := strings.ReplaceAll(string(raw), "\r\n", "\n")
	lines := strings.Split(norm, "\n")
	start := slices.Index(lines, section15Heading)
	if start < 0 {
		return "", fmt.Errorf("heading %q not found in %s at %s", section15Heading, section15SpecPath, commitSHA)
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "## ") {
			end = i
			break
		}
	}
	return strings.TrimRight(strings.Join(lines[start:end], "\n"), "\n"), nil
}

func prepareSnapshotDir(dest string) error {
	info, err := os.Lstat(dest)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("snapshot destination %q must not be a symlink", dest)
		}
		if info.IsDir() {
			if err := makeTreeWritable(dest); err != nil {
				return fmt.Errorf("make previous snapshot %q writable: %w", dest, err)
			}
		}
		if err := os.RemoveAll(dest); err != nil {
			return fmt.Errorf("remove previous snapshot %q: %w", dest, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("inspect snapshot destination %q: %w", dest, err)
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return fmt.Errorf("create snapshot directory %q: %w", dest, err)
	}
	return nil
}

func cleanupSnapshotDir(dest string) {
	_ = makeTreeWritable(dest)
	_ = os.RemoveAll(dest)
}

func makeTreeWritable(root string) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		// Never follow symlinks when restoring permissions.
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		perm := info.Mode().Perm() | 0o200
		if d.IsDir() {
			perm |= 0o700
		}
		return os.Chmod(p, perm)
	})
}

func runGitArchive(ctx context.Context, repoRoot, commitSHA, dest string) (int, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", repoRoot, "archive", "--format=tar", commitSHA)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return 0, fmt.Errorf("open git archive stdout pipe: %w", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("start git archive: %w", err)
	}

	count, extractErr := extractTarSafe(stdout, dest)
	if extractErr != nil {
		// Close read end so git archive terminates via SIGPIPE instead of blocking on a full pipe.
		_ = stdout.Close()
	}
	waitErr := cmd.Wait()
	if extractErr != nil {
		return 0, extractErr
	}
	if waitErr != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg != "" {
			return 0, fmt.Errorf("git archive %s failed: %w: %s", commitSHA, waitErr, errMsg)
		}
		return 0, fmt.Errorf("git archive %s failed: %w", commitSHA, waitErr)
	}
	return count, nil
}

func extractTarSafe(r io.Reader, dest string) (int, error) {
	tr := tar.NewReader(r)
	count := 0
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return count, nil
		}
		if err != nil {
			return 0, fmt.Errorf("read tar entry: %w", err)
		}
		if hdr.Typeflag == tar.TypeXGlobalHeader || hdr.Typeflag == tar.TypeXHeader {
			continue
		}
		if hdr.Typeflag != tar.TypeDir && hdr.Typeflag != tar.TypeReg {
			return 0, fmt.Errorf("unsupported tar entry type %q for %q", hdr.Typeflag, hdr.Name)
		}
		clean, err := validateTarEntryPath(hdr)
		if err != nil {
			return 0, err
		}
		if IsExcludedPath(clean) {
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(clean))
		if hdr.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return 0, fmt.Errorf("create snapshot directory %q: %w", clean, err)
			}
			continue
		}
		if err := writeTarFile(tr, target, hdr); err != nil {
			return 0, err
		}
		count++
	}
}

func validateTarEntryPath(hdr *tar.Header) (string, error) {
	name := hdr.Name
	if hdr.Typeflag == tar.TypeDir {
		name = strings.TrimSuffix(name, "/")
	} else if strings.HasSuffix(name, "/") {
		return "", fmt.Errorf("regular tar entry %q has trailing slash", hdr.Name)
	}
	if name == "." || strings.ContainsRune(name, 0) || !filepath.IsLocal(name) || slices.Contains(strings.Split(name, "/"), "..") {
		return "", fmt.Errorf("unsafe tar entry path %q", hdr.Name)
	}
	clean := path.Clean(name)
	if clean == "." || clean == "" {
		return "", fmt.Errorf("unsafe tar entry path %q", hdr.Name)
	}
	return clean, nil
}

func writeTarFile(tr *tar.Reader, target string, hdr *tar.Header) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("create parent directory for %q: %w", target, err)
	}
	mode := fs.FileMode(0o644)
	if hdr.Mode&0o111 != 0 {
		mode = 0o755
	}
	f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_EXCL, mode)
	if err != nil {
		return fmt.Errorf("create snapshot file %q: %w", target, err)
	}
	if _, err := io.Copy(f, tr); err != nil {
		_ = f.Close()
		return fmt.Errorf("write snapshot file %q: %w", target, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close snapshot file %q: %w", target, err)
	}
	return nil
}

func countCommittedFiles(ctx context.Context, repoRoot, commitSHA string) (int, error) {
	out, err := gitStdout(ctx, repoRoot, "ls-tree", "--full-tree", "-r", "-z", "--name-only", commitSHA)
	if err != nil {
		return 0, fmt.Errorf("list committed files at %s: %w", commitSHA, err)
	}
	count := 0
	for raw := range bytes.SplitSeq(out, []byte{0}) {
		if len(raw) == 0 {
			continue
		}
		if !IsExcludedPath(string(raw)) {
			count++
		}
	}
	return count, nil
}

type pathPerm struct {
	path string
	perm fs.FileMode
}

func chmodReadOnly(root string) error {
	var items []pathPerm
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("unexpected symlink %q in snapshot", p)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		items = append(items, pathPerm{path: p, perm: info.Mode().Perm()})
		return nil
	})
	if err != nil {
		return fmt.Errorf("walk snapshot %q for read-only permissions: %w", root, err)
	}
	// Apply bottom-up so directories lose write permission after their contents.
	for _, item := range slices.Backward(items) {
		if err := os.Chmod(item.path, item.perm&^0o222); err != nil {
			return fmt.Errorf("chmod read-only %q: %w", item.path, err)
		}
	}
	return nil
}
