//go:build e2e || mirror || examples

package e2e

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// root is the project's folder, one level above this package's.
var root = func() string {
	abs, err := filepath.Abs("..")
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e: the project's folder: %v\n", err)
		os.Exit(1)
	}
	return abs
}()

// engine is the container engine's command name, chosen in TestMain, or by prepareExamples for
// the examples' runs.
var engine string

// pickEngine returns the engine's command name: KIND_EXPERIMENTAL_PROVIDER when
// it names docker, podman or nerdctl, else the first of docker, nerdctl and
// podman whose info command exits 0, else "".
func pickEngine(ctx context.Context) string {
	switch p := os.Getenv("KIND_EXPERIMENTAL_PROVIDER"); p {
	case "docker", "podman", "nerdctl":
		return p
	}
	for _, name := range []string{"docker", "nerdctl", "podman"} {
		if err := exec.CommandContext(ctx, name, "info").Run(); err == nil {
			return name
		}
	}
	return ""
}

// helmEnv is the environment of a command that runs Helm from dir, with dir first on the PATH.
func helmEnv(dir string) []string {
	return append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// checkHelmMajor fails unless the Helm binary of major prints a version that begins prefix. A
// failure names the binary and what it printed, and exits 1.
func checkHelmMajor(ctx context.Context, major, prefix string) {
	dir := filepath.Join(root, ".tools", major)
	binary := filepath.Join(dir, "helm")
	cmd := exec.CommandContext(ctx, binary, "version", "--short")
	cmd.Dir = dir
	cmd.Env = helmEnv(dir)
	out, err := cmd.CombinedOutput()
	got := strings.TrimSpace(string(out))
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e: %s: %v\n%s", binary, err, out)
		os.Exit(1)
	}
	if !strings.HasPrefix(got, prefix) {
		fmt.Fprintf(os.Stderr, "e2e: %s printed %q, which does not begin %q\n", binary, got, prefix)
		os.Exit(1)
	}
}

// goBuild runs go with args in root, with CGO_ENABLED=0 in its environment. An error names the
// command and holds its output.
func goBuild(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("e2e: go %s: %w\n%s", strings.Join(args, " "), err, out)
	}
	return nil
}

// engineDo runs the engine with args in root. A failure prints the command and its output and
// exits 1, after removing each path in cleanup.
func engineDo(ctx context.Context, cleanup []string, args ...string) {
	cmd := exec.CommandContext(ctx, engine, args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		for _, p := range cleanup {
			os.RemoveAll(p) //nolint:errcheck // a clean-up before the exit that reports the failure; a remove error changes no result
		}
		fmt.Fprintf(os.Stderr, "e2e: %s %s: %v\n%s", engine, strings.Join(args, " "), err, out)
		os.Exit(1)
	}
}

// outDir returns where one test's results stay: under the system's temporary
// folder, named for the test. It is not a t.TempDir(), because the folder stays
// after the test, so that the path printed on a failure still leads to the
// evidence. It is not rollproof-e2e, because that is the run folder of the
// cluster rollproof-e2e, which the tool removes when it starts.
func outDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(os.TempDir(), "rollproof-e2e-results", strings.ReplaceAll(t.Name(), "/", "-"))
}
