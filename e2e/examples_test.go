//go:build examples

package e2e

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// exampleImages is each image that the examples' runs build: its tag, the package under
// examples/ whose binary it holds and whose folder holds its Dockerfile, and the binary's name
// that the Dockerfile copies.
var exampleImages = []struct{ tag, pkg, bin string }{
	{"rollproof-example-system:dev", "system", "system"},
	{"rollproof-example-amqp-workers-probe:dev", "amqp-workers/probe", "probe"},
	{"rollproof-example-amqp-leader-probe:dev", "amqp-leader/probe", "probe"},
}

// brokerImage is the tag under which the configurations list RabbitMQ's image.
const brokerImage = "rollproof-example-rabbitmq:dev"

// brokerAskLimit bounds each kubectl command that measures the broker.
const brokerAskLimit = time.Minute

// prepared makes prepareExamples work once for the test run.
var prepared sync.Once

// prepareExamples makes ready, once for the test run, what every example's run needs: the
// engine, both Helm binaries, the tool, each image of the examples, and RabbitMQ's image under
// its tag. A failure ends the test run. runExample calls it; a test does not.
func prepareExamples(t *testing.T) {
	t.Helper()
	prepared.Do(func() {
		ctx := context.Background()
		engine = pickEngine(ctx)
		if engine == "" {
			endTestRun(errors.New("no container engine: set KIND_EXPERIMENTAL_PROVIDER, or install docker, nerdctl or podman"))
		}
		checkHelmMajor(ctx, "helm-3", "v3.")
		checkHelmMajor(ctx, "helm-4", "v4.")
		if fi, err := os.Stat(filepath.Join(root, ".tools", "kubectl")); err != nil || !fi.Mode().IsRegular() {
			endTestRun(errors.New("kubectl is missing under .tools/; run: go run ./hack/fetchhelm"))
		}
		if err := goBuild(ctx, "build", "-trimpath", "-ldflags", "-s -w -X main.version=dev", "-o", filepath.Join("bin", "rollproof"), "./cmd/rollproof"); err != nil {
			endTestRun(err)
		}
		for _, image := range exampleImages {
			buildExampleImage(ctx, image.tag, image.pkg, image.bin)
		}
		engineDo(ctx, nil, "pull", "--platform", "linux/amd64", rabbitmqRef)
		engineDo(ctx, nil, "tag", rabbitmqRef, brokerImage)
	})
}

// endTestRun prints err to standard error and exits 1, which ends the test run.
func endTestRun(err error) {
	fmt.Fprintln(os.Stderr, "e2e:", err)
	os.Exit(1)
}

// buildExampleImage builds the image tag from the package pkg of the examples' module, built as
// the binary bin into a temporary folder, with the Dockerfile in pkg's folder. It removes the
// folder when the image is built. A failure ends the test run.
func buildExampleImage(ctx context.Context, tag, pkg, bin string) {
	dir, err := os.MkdirTemp("", "rollproof-example-image-")
	if err != nil {
		endTestRun(fmt.Errorf("a temporary folder for %s: %w", tag, err))
	}
	if err := goBuild(ctx, "-C", "examples", "build", "-trimpath", "-ldflags", "-s -w", "-o", filepath.Join(dir, bin), "./"+pkg); err != nil {
		os.RemoveAll(dir) //nolint:errcheck // a clean-up before the exit that reports the failure; a remove error changes no result
		endTestRun(err)
	}
	engineDo(ctx, []string{dir}, "build", "-t", tag, "-f", filepath.Join(root, "examples", pkg, "Dockerfile"), dir)
	os.RemoveAll(dir) //nolint:errcheck // the image's temporary folder, removed once the image is built; a remove error changes no result
}

// runExample runs the tool once on config, a path from the repository's root, as a reader does,
// with helm (helm-3 or helm-4) first on the PATH, after prepareExamples. It fails the test when
// readExample gives an error or the exit code does not fit the verdict. It logs the closing note,
// the slowest message in time by the note and by the judged windows, and the broker's start and
// memory.
func runExample(t *testing.T, config, helm string) exampleResult {
	t.Helper()
	prepareExamples(t)
	out := outDir(t)
	if err := os.RemoveAll(out); err != nil {
		t.Fatalf("the results folder %s: %v", out, err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatalf("the results folder %s: %v", out, err)
	}
	t.Logf("%s (%s): the results folder is %s", config, helm, out)
	configText, err := os.ReadFile(filepath.Join(root, config))
	if err != nil {
		t.Fatal(err)
	}
	helmDir := t.TempDir()
	if err := os.Symlink(filepath.Join(root, ".tools", helm, "helm"), filepath.Join(helmDir, "helm")); err != nil {
		t.Fatalf("the helm link: %v", err)
	}
	env := runEnv(os.Environ(), helmDir, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(root, "bin", "rollproof"),
		"run", "-f", config, "--out", out, "--name", "examples")
	cmd.Dir = root
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// A child of the tool that still holds a pipe would keep Wait blocked past the context's limit.
	cmd.WaitDelay = 10 * time.Second
	// While SIGINT is handled here, the tool starts with SIGINT at its default action, also when
	// go test was started with SIGINT ignored.
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	startErr := cmd.Start()
	signal.Stop(c)
	if startErr != nil {
		t.Fatalf("%s (%s): %v", config, helm, startErr)
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	broker, runErr := watchRun(ended, filepath.Join(out, "evidence", "windows.json"), env)

	t.Logf("%s (%s):\n%s%s", config, helm, stdout.String(), stderr.String())
	if err := os.WriteFile(filepath.Join(out, "console.txt"), stdout.Bytes(), 0o644); err != nil {
		t.Errorf("%s (%s): console.txt: %v", config, helm, err)
	}
	if err := os.WriteFile(filepath.Join(out, "stderr.txt"), stderr.Bytes(), 0o644); err != nil {
		t.Errorf("%s (%s): stderr.txt: %v", config, helm, err)
	}
	if ctx.Err() != nil {
		t.Fatalf("%s (%s): the run did not end within 15m", config, helm)
	}
	t.Log(broker)
	exit := 0
	var exitErr *exec.ExitError
	switch {
	case runErr == nil:
	case errors.As(runErr, &exitErr):
		exit = exitErr.ExitCode()
	default:
		t.Fatalf("%s (%s): %v", config, helm, runErr)
	}

	got, err := readExample(out, configText)
	if err != nil {
		t.Fatalf("%s (%s): %v", config, helm, err)
	}
	t.Log(noteLine(got.note))
	t.Logf("the slowest message in time: %d ms in the closing note, %d ms in the judged windows", got.note["slowest_in_time_ms"], got.slowestJudgedMS)
	if want, ok := map[string]int{"pass": 0, "fail": 1, "not-verified": 2}[got.verdict]; !ok || exit != want {
		t.Errorf("%s (%s): the exit code is %d, which does not fit the verdict %q", config, helm, exit, got.verdict)
	}
	return got
}

// watchRun waits until the tool's run ends on ended, and returns the broker's line and the run's
// error. Meanwhile it reads the window marks at marksPath once a second, and once the steady
// window has begun it measures the broker once.
func watchRun(ended <-chan error, marksPath string, env []string) (broker string, runErr error) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	broker = "broker: not measured: the run ended before its steady window began"
	measured := false
	for {
		select {
		case runErr = <-ended:
			return broker, runErr
		case <-tick.C:
			if !measured && steadyBegan(marksPath) {
				broker, measured = measureBroker(env), true
			}
		}
	}
}

// steadyBegan reports whether the window marks at marksPath give the steady window a start. A
// file that cannot be read yet counts as not begun.
func steadyBegan(marksPath string) bool {
	marks, err := readMarks(marksPath)
	if err != nil {
		return false
	}
	for _, m := range marks {
		if m.Name == "steady" && m.Start != nil {
			return true
		}
	}
	return false
}

// measureBroker asks the cluster of the run once how long the broker's pod in mq took to become
// ready and how much memory its cgroup holds, and returns the line to log: "broker: ready ...",
// or "broker: not measured: " and the reason.
func measureBroker(env []string) string {
	pods, err := askCluster(env, "get", "pods", "--namespace", "mq", "--output", "json")
	if err != nil {
		return "broker: not measured: " + err.Error()
	}
	ready, err := brokerReady(pods)
	if err != nil {
		return "broker: not measured: " + err.Error()
	}
	memory, err := askCluster(env, "exec", "deploy/rabbitmq", "--namespace", "mq", "--", "cat", "/sys/fs/cgroup/memory.current")
	if err != nil {
		return "broker: not measured: " + err.Error()
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(memory)), 10, 64)
	if err != nil {
		return "broker: not measured: memory.current: " + err.Error()
	}
	return fmt.Sprintf("broker: ready %v after its pod was created; %d bytes of memory", ready, n)
}

// askCluster runs .tools/kubectl with args, env and the kubeconfig of the cluster
// rollproof-examples, killed after brokerAskLimit, and returns its standard output. An error names
// the command and holds its standard error.
func askCluster(env []string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), brokerAskLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(root, ".tools", "kubectl"), args...)
	cmd.Dir = root
	cmd.Env = append(slices.Clip(env), "KUBECONFIG="+filepath.Join(os.TempDir(), "rollproof-examples", "kubeconfig"))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("kubectl %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// noteLine is the closing note's line as the core writes it, from its fields.
func noteLine(note map[string]int64) string {
	var b strings.Builder
	b.WriteString(notePrefix)
	for _, name := range noteFields {
		fmt.Fprintf(&b, " %s=%d", name, note[name])
	}
	return b.String()
}

// expectPass fails the test unless the verdict is pass, every window passed, and the slowest
// message in time of the judged windows is below half the deadline. The closing note's
// slowest_in_time_ms, which also counts the install window, is logged and not asserted.
func expectPass(t *testing.T, got exampleResult) {
	t.Helper()
	if got.verdict != "pass" {
		t.Errorf("the verdict is %q, want pass", got.verdict)
	}
	want := map[string]string{"steady": "pass", "deploy": "pass", "rollback": "pass"}
	if diff := cmp.Diff(want, got.windows); diff != "" {
		t.Errorf("the windows (-want +got):\n%s", diff)
	}
	if slowest := time.Duration(got.slowestJudgedMS) * time.Millisecond; slowest >= got.deadline/2 {
		t.Errorf("the slowest message in time of the judged windows took %d ms, which is not below half the deadline of %v", got.slowestJudgedMS, got.deadline)
	}
}

// expectLateInTheDeploy fails the test unless the verdict is fail, the steady window passed, the
// deploy's window failed with one failure or more of the class late, and the rollback did not
// run.
func expectLateInTheDeploy(t *testing.T, got exampleResult) {
	t.Helper()
	if got.verdict != "fail" {
		t.Errorf("the verdict is %q, want fail", got.verdict)
	}
	want := map[string]string{"steady": "pass", "deploy": "fail", "rollback": "not-run"}
	if diff := cmp.Diff(want, got.windows); diff != "" {
		t.Errorf("the windows (-want +got):\n%s", diff)
	}
	if got.lateInDeploy < 1 {
		t.Errorf("the deploy's window has %d failures of the class late, want 1 or more", got.lateInDeploy)
	}
}

func TestExampleAMQPWorkers(t *testing.T) {
	for _, helm := range []string{"helm-3", "helm-4"} {
		t.Run(helm, func(t *testing.T) {
			expectPass(t, runExample(t, "examples/amqp-workers/rollproof.yaml", helm))
		})
	}
}

func TestExampleAMQPWorkersBad(t *testing.T) {
	t.Run("helm-4", func(t *testing.T) {
		got := runExample(t, "examples/amqp-workers/rollproof-bad.yaml", "helm-4")
		expectLateInTheDeploy(t, got)
		if got.note["never_handled"] == 0 {
			t.Errorf("never_handled is 0; the fault loses messages, so it is above 0")
		}
	})
}

func TestExampleAMQPLeader(t *testing.T) {
	for _, helm := range []string{"helm-3", "helm-4"} {
		t.Run(helm, func(t *testing.T) {
			expectPass(t, runExample(t, "examples/amqp-leader/rollproof.yaml", helm))
		})
	}
}

func TestExampleAMQPLeaderBad(t *testing.T) {
	t.Run("helm-4", func(t *testing.T) {
		expectLateInTheDeploy(t, runExample(t, "examples/amqp-leader/rollproof-bad.yaml", "helm-4"))
	})
}
