package run

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/nzneit/rollproof/internal/config"
	"github.com/nzneit/rollproof/internal/deploy"
	"github.com/nzneit/rollproof/internal/mask"
	"github.com/nzneit/rollproof/internal/probe"
	"github.com/nzneit/rollproof/internal/report"
	"github.com/nzneit/rollproof/internal/verdict"
	"github.com/nzneit/rollproof/internal/watch"
)

// resultFile is the part of result.json that these tests read.
type resultFile struct {
	Final   bool   `json:"final"`
	Verdict string `json:"verdict"`
	Reasons []struct {
		Code    string   `json:"code"`
		Window  string   `json:"window"`
		Text    string   `json:"text"`
		Detail  []string `json:"detail"`
		Decided bool     `json:"decided"`
	} `json:"reasons"`
	Windows []struct {
		Name   string     `json:"name"`
		Result string     `json:"result"`
		Start  *time.Time `json:"start"`
		End    *time.Time `json:"end"`
		Checks int        `json:"checks"`
	} `json:"windows"`
	Install *struct {
		Ready            time.Time  `json:"ready"`
		FirstObservation *time.Time `json:"first_observation"`
		Settled          *time.Time `json:"settled"`
		Checks           int        `json:"checks"`
		Failed           int        `json:"failed"`
		LastFailure      *time.Time `json:"last_failure"`
	} `json:"install"`
	Warnings []string `json:"warnings"`
	Probes   []struct {
		Target             string   `json:"target"`
		Lines              int      `json:"lines"`
		JSONLinesWithoutOK int      `json:"json_lines_without_ok"`
		StoppedWhenAsked   *bool    `json:"stopped_when_asked"` // nil for null
		Notes              []string `json:"notes"`
	} `json:"probes"`
	Transitions []struct {
		Name    string  `json:"name"`
		Command *string `json:"command"` // nil for null
		Restart *string `json:"restart"` // nil for null
	} `json:"transitions"`
}

// codes are the reasons' codes in order.
func (r resultFile) codes() []string {
	var codes []string
	for _, x := range r.Reasons {
		codes = append(codes, x.Code)
	}
	return codes
}

// decided is the code of the reason marked as the one that decided.
func (r resultFile) decided() string {
	for _, x := range r.Reasons {
		if x.Decided {
			return x.Code
		}
	}
	return ""
}

// results are the windows' results in order.
func (r resultFile) results() []string {
	var results []string
	for _, x := range r.Windows {
		results = append(results, x.Result)
	}
	return results
}

// detailOf is the detail lines of the first reason with the code.
func (r resultFile) detailOf(code string) []string {
	for _, x := range r.Reasons {
		if x.Code == code {
			return x.Detail
		}
	}
	return nil
}

// windowOf is the window of the first reason with the code, and its text.
func (r resultFile) windowOf(code string) (window, text string) {
	for _, x := range r.Reasons {
		if x.Code == code {
			return x.Window, x.Text
		}
	}
	return "", ""
}

func TestPass(t *testing.T) {
	w := newWorld(t)
	w.hooks["probe-stop"] = func() {
		// The probe is stopped on a goroutine of its own: the hook reports with t.Error.
		r, ok := w.resultFromHook()
		if ok && r.Final {
			t.Error("result.json was final before the probe was stopped")
		}
	}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	want := []string{
		"load", "check", "create", "store", "deployer", "fetch", "setup", "watcher",
		"install", "install-ready", "target", "probe", "start", "install-settled", "deploy", "transition-deploy",
		"rollback", "transition-rollback", "probe-stop", "end-commands", "watch-stop", "delete",
	}
	if diff := cmp.Diff(want, w.calls.list()); diff != "" {
		t.Errorf("calls (-want +got):\n%s", diff)
	}
	r := w.result()
	if !r.Final || r.Verdict != "pass" {
		t.Errorf("final %v, verdict %q; want a final pass", r.Final, r.Verdict)
	}
	if diff := cmp.Diff([]string{"pass", "pass", "pass"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	if !strings.HasPrefix(w.stdout.String(), "rollproof: PASS") {
		t.Errorf("stdout does not start with the console text:\n%s", w.stdout.String())
	}
}

// TestUseServiceAfterTheTarget pins where the watcher gets its Service: the one
// the target named, given after the target check and before the probe starts.
func TestUseServiceAfterTheTarget(t *testing.T) {
	w := newWorld(t)
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	if diff := cmp.Diff(w.cluster.target.Service, w.watcher.service); diff != "" {
		t.Errorf("the Service given to UseService (-want +got):\n%s", diff)
	}
	calls := w.watcher.useCalls
	if len(calls) == 0 || calls[len(calls)-1] != "target" {
		t.Fatalf("UseService came after %q, want the target check last", calls)
	}
	if slices.Contains(calls, "start") {
		t.Errorf("UseService came after the probe started; the calls were %q", calls)
	}
}

func TestDeployFailsRollbackNotRun(t *testing.T) {
	w := newWorld(t)
	w.probe.events = append(w.probe.events, failureAt(20*time.Second, 20*time.Second))
	if code := w.run(context.Background()); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if n := w.calls.count("rollback"); n != 0 {
		t.Errorf("rollback called %d times, want 0", n)
	}
	if n := w.calls.count("probe-stop"); n != 1 {
		t.Errorf("probe stopped %d times, want 1", n)
	}
	r := w.result()
	if r.Verdict != "fail" || r.decided() != "probe-failures" {
		t.Errorf("verdict %q decided by %q; want fail by probe-failures", r.Verdict, r.decided())
	}
	if diff := cmp.Diff([]string{"pass", "fail", "not-run"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
}

func TestEachBeforeFailure(t *testing.T) {
	setUp := []string{"load", "check", "create", "store", "deployer", "fetch", "setup"}
	then := func(tail ...string) []string { return append(append([]string{}, setUp...), tail...) }
	rows := []struct {
		name  string
		fault func(w *world)
		code  string
		calls []string
	}{
		{"load", func(w *world) {
			w.loadErr = verdict.Condition{Code: verdict.ConfigRejected, Text: "unknown key nope at line 3"}
		}, "config-rejected", []string{"load"}},
		{"check", func(w *world) {
			w.checkErr = verdict.Condition{Code: verdict.RunnerUnsupported, Text: "no container engine that kind supports"}
		}, "runner-unsupported", []string{"load", "check"}},
		{"create", func(w *world) {
			w.createErr = verdict.Condition{Code: verdict.ClusterFailed, Text: "create the cluster: a node did not start"}
		}, "cluster-failed", []string{"load", "check", "create"}},
		{"store", func(w *world) {
			w.cluster.storeErr = verdict.Condition{Code: verdict.ClusterFailed, Text: "node rollproof-x-worker could not pull rollproof.test/orders"}
		}, "cluster-failed", []string{"load", "check", "create", "store", "end-commands", "delete"}},
		// The command's Deployer returns no error today; the run places one as it places any step's.
		{"deployer", func(w *world) {
			w.cluster.deployerErr = verdict.Condition{Code: verdict.ClusterFailed, Text: "the command runner could not be made"}
		}, "cluster-failed", []string{"load", "check", "create", "store", "deployer", "end-commands", "delete"}},
		{"fetch", func(w *world) {
			w.deployer.fetchErr = verdict.Condition{Code: verdict.ChartFetchFailed, Text: "the previous release's chart could not be fetched"}
		}, "chart-fetch-failed", []string{"load", "check", "create", "store", "deployer", "fetch", "end-commands", "delete"}},
		{"setup fails", func(w *world) {
			w.cluster.setup = deploy.Result{Name: "setup", Ending: deploy.ExitedNonZero, ExitCode: 1}
		}, "setup-failed", then("end-commands", "delete")},
		// watch.Start's errors are plain, so the run reads one as its own fault.
		{"watcher", func(w *world) {
			w.cluster.watcherErr = errors.New("follow the deployments: the server could not find the requested resource")
		}, "internal-error", then("watcher", "end-commands", "delete")},
		{"target", func(w *world) {
			w.cluster.targetErr = verdict.Condition{Code: verdict.TargetUnsupported, Text: "the Service orders/orders is headless"}
		}, "target-unsupported", then("watcher", "install", "install-ready", "target", "end-commands", "watch-stop", "delete")},
		{"install exits non-zero", func(w *world) {
			w.deployer.results["install"] = deploy.Result{Ending: deploy.ExitedNonZero, ExitCode: 1}
			w.watcher.installErr = verdict.Condition{Code: verdict.NothingWatched, Text: "must not be used"}
		}, "install-failed", then("watcher", "install", "install-ready", "end-commands", "watch-stop", "delete")},
		{"nothing watched", func(w *world) {
			w.watcher.installErr = verdict.Condition{
				Code: verdict.NothingWatched,
				Text: "15 s after the install command returned, namespace orders held no Deployment, StatefulSet or DaemonSet",
			}
		}, "nothing-watched", then("watcher", "install", "install-ready", "end-commands", "watch-stop", "delete")},
		{"probe options", func(w *world) {
			w.cluster.probeErr = verdict.Condition{Code: verdict.ConfigRejected, Text: "probe.custom.env[0]: not a form a pod's env takes"}
		}, "config-rejected", then("watcher", "install", "install-ready", "target", "probe", "end-commands", "watch-stop", "delete")},
		{"probe not started", func(w *world) {
			w.probe.startErr = verdict.Condition{Code: verdict.ProbeNotStarted, Text: "no observation within limits.timeout"}
		}, "probe-not-started", then("watcher", "install", "install-ready", "target", "probe", "start", "probe-stop", "end-commands", "watch-stop", "delete")},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newWorld(t)
			row.fault(w)
			if code := w.run(context.Background()); code != 2 {
				t.Fatalf("exit %d, want 2", code)
			}
			if diff := cmp.Diff(row.calls, w.calls.list()); diff != "" {
				t.Errorf("calls (-want +got):\n%s", diff)
			}
			r := w.result()
			if !r.Final || r.Verdict != "not-verified" {
				t.Errorf("final %v, verdict %q; want a final not-verified", r.Final, r.Verdict)
			}
			if diff := cmp.Diff([]string{row.code}, r.codes()); diff != "" {
				t.Errorf("reasons (-want +got):\n%s", diff)
			}
			if r.decided() != row.code {
				t.Errorf("decided by %q, want %q", r.decided(), row.code)
			}
		})
	}
}

// A setup command stopped by a signal is the signal's, not a failed command: the
// run reports interrupted and nothing after the set-up starts.
func TestSetupStoppedBySignal(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.cluster.setup = deploy.Result{Name: "setup", Ending: deploy.StoppedBySignal, ExitCode: -1}
	w.hooks["setup"] = cancel
	if code := w.run(ctx); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"interrupted"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	calls := w.calls.list()
	if slices.Contains(calls, "watcher") || slices.Contains(calls, "install") {
		t.Errorf("the run went on after the signal: calls %q", calls)
	}
}

// A signal while the cluster is made: the cluster unit returns as soon as the signal came, and the
// run ends with a final result.json whose one reason is interrupted, before any window.
func TestASignalWhileTheClusterIsMade(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.hooks["create"] = cancel
	w.createErr = verdict.Condition{Code: verdict.ClusterFailed, Text: "create the kind cluster: context canceled"}
	if code := w.run(ctx); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if !r.Final {
		t.Error("result.json is not final")
	}
	if diff := cmp.Diff([]string{"interrupted"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if window, _ := r.windowOf("interrupted"); window != "" {
		t.Errorf("interrupted in window %q, want none", window)
	}
	if calls := w.calls.list(); slices.Contains(calls, "store") {
		t.Errorf("the run went on after the signal: calls %q", calls)
	}
}

// The same while the images are stored: storeFailed takes no logs once the signal came, and the
// cluster stays for the next run.
func TestASignalWhileTheImagesAreStored(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.hooks["store"] = cancel
	w.cluster.storeErr = verdict.Condition{Code: verdict.ClusterFailed, Text: "the probe's image: context canceled"}
	if code := w.run(ctx); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if !r.Final {
		t.Error("result.json is not final")
	}
	if diff := cmp.Diff([]string{"interrupted"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if calls := w.calls.list(); slices.Contains(calls, "deployer") || slices.Contains(calls, "delete") {
		t.Errorf("the run went on after the signal, or deleted the cluster: calls %q", calls)
	}
}

// A signal while a step of the set-up runs, and the step then succeeds: the run ends with exit 2
// and interrupted alone, before the next step, and the cluster stays for the next run.
func TestASignalDuringEachSetUpStep(t *testing.T) {
	for _, row := range []struct{ step, next string }{
		{"load", "check"},
		{"check", "create"},
		{"create", "store"},
		{"store", "deployer"},
		{"deployer", "fetch"},
		{"fetch", "setup"},
		{"watcher", "install"},
		{"target", "probe"},
	} {
		t.Run(row.step, func(t *testing.T) {
			w := newWorld(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			w.hooks[row.step] = cancel
			if code := w.run(ctx); code != 2 {
				t.Fatalf("exit %d, want 2", code)
			}
			if diff := cmp.Diff([]string{"interrupted"}, w.result().codes()); diff != "" {
				t.Errorf("reasons (-want +got):\n%s", diff)
			}
			calls := w.calls.list()
			if !slices.Contains(calls, row.step) {
				t.Errorf("%s was not called: calls %q", row.step, calls)
			}
			if slices.Contains(calls, row.next) || slices.Contains(calls, "delete") {
				t.Errorf("the run went on to %s, or deleted the cluster, after the signal: calls %q", row.next, calls)
			}
		})
	}
}

// A failed setup command is named in the reason by its path and its first word as the
// configuration writes it, which the run takes from the index that Setup returns.
func TestSetupFailureNamesTheCommand(t *testing.T) {
	w := newWorld(t)
	w.cfg.Setup = [][]string{{"kubectl", "apply"}, {"helm", "repo", "add"}}
	w.cfg.SetupWords = []string{"kubectl", "${env.HELM}"}
	w.cluster.setup = deploy.Result{Name: "setup", Ending: deploy.ExitedNonZero, ExitCode: 3}
	w.cluster.setupIndex = 1
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if window, text := w.result().windowOf("setup-failed"); window != "" || text != "setup[1] (${env.HELM}) exited with code 3" {
		t.Errorf("setup-failed in window %q with text %q", window, text)
	}
}

// A configuration whose image has as is run like any other: nothing stops the run, which reaches
// the cluster's creation and exits 0.
func TestAnImageWithAsIsRun(t *testing.T) {
	w := newWorld(t)
	w.cfg.Images = map[string]config.Image{"orders": {Local: "orders:candidate", As: "registry.example/team/orders"}}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	if calls := w.calls.list(); !slices.Contains(calls, "create") {
		t.Errorf("calls %q, want them to hold create", calls)
	}
}

// A custom probe has no target check, and watch is told of no Service: whether a workload is
// probed is not known (decision 8). result.json names the probe by its image and gives its env's
// names and the counts of its command and args, never their values (section 8, "Secrets").
func TestCustomProbeHasNoTargetCheck(t *testing.T) {
	w := newWorld(t)
	image := "registry.example/tools/busybox@sha256:" + strings.Repeat("0", 64)
	w.cfg.Probe = config.Probe{Custom: &config.Custom{
		Image: image, Command: []string{"sh", "-c", "echo S3CRET-VALUE"},
		Env: []config.EnvVar{{Name: "TOKEN", ValueFrom: map[string]any{"secretKeyRef": map[string]any{"name": "probe-token", "key": "token"}}}},
	}}
	for _, name := range []verdict.WindowName{verdict.Deploy, verdict.Rollback} {
		tr := w.watcher.transitions[name]
		tr.Workloads = slices.Clone(tr.Workloads)
		tr.Workloads[0].Probed = "not known"
		w.watcher.transitions[name] = tr
	}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	if slices.Contains(w.calls.list(), "target") {
		t.Errorf("the target was checked for a custom probe: calls %q", w.calls.list())
	}
	if w.watcher.service != nil {
		t.Errorf("UseService was given %v, want nil", w.watcher.service)
	}
	if calls := w.watcher.useCalls; len(calls) == 0 || calls[len(calls)-1] != "install-ready" {
		t.Errorf("UseService came after %q, want install-ready last", calls)
	}
	b, err := os.ReadFile(filepath.Join(w.out, "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"S3CRET-VALUE", "probe-token"} {
		if strings.Contains(string(b), value) {
			t.Errorf("result.json holds %q", value)
		}
	}
	var file map[string]any
	if err := json.Unmarshal(b, &file); err != nil {
		t.Fatal(err)
	}
	probes, ok := file["probes"].([]any)
	if !ok {
		t.Fatalf("probes is a %T, want a list", file["probes"])
	}
	p, ok := probes[0].(map[string]any)
	if !ok {
		t.Fatalf("probes[0] is a %T, want an object", probes[0])
	}
	want := map[string]any{
		"kind": "custom", "target": image, "env_names": []any{"TOKEN"},
		"command_count": 3.0, "args_count": 0.0, "certificate_checked": nil,
	}
	for k, v := range want {
		if diff := cmp.Diff(v, p[k]); diff != "" {
			t.Errorf("probes[0].%s (-want +got):\n%s", k, diff)
		}
	}
	if _, ok := p["certificate_checked"]; !ok {
		t.Error("probes[0] has no certificate_checked")
	}
	transitions, ok := file["transitions"].([]any)
	if !ok {
		t.Fatalf("transitions is a %T, want a list", file["transitions"])
	}
	tr, ok := transitions[0].(map[string]any)
	if !ok {
		t.Fatalf("transitions[0] is a %T, want an object", transitions[0])
	}
	workloads, ok := tr["workloads"].([]any)
	if !ok {
		t.Fatalf("transitions[0].workloads is a %T, want a list", tr["workloads"])
	}
	workload, ok := workloads[0].(map[string]any)
	if !ok {
		t.Fatalf("transitions[0].workloads[0] is a %T, want an object", workloads[0])
	}
	probed := workload["probed"]
	if probed != "not known" {
		t.Errorf("transitions[0].workloads[0].probed is %v, want not known", probed)
	}
}

func TestResultsFolderCannotBeWritten(t *testing.T) {
	w := newWorld(t)
	w.out = filepath.Join(t.TempDir(), "a-file")
	if err := os.WriteFile(w.out, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.HasPrefix(w.stderr.String(), "rollproof: cannot write results: ") {
		t.Errorf("stderr is %q", w.stderr.String())
	}
	if calls := w.calls.list(); len(calls) != 0 {
		t.Errorf("calls %q, want none", calls)
	}
}

func TestFirstFileBeforeAnything(t *testing.T) {
	w := newWorld(t)
	w.hooks["load"] = func() {
		r := w.result()
		if r.Final {
			t.Error("result.json is final when Load is called")
		}
		if diff := cmp.Diff([]string{"internal-error"}, r.codes()); diff != "" {
			t.Errorf("first file's reasons (-want +got):\n%s", diff)
		}
	}
	w.run(context.Background())
	if w.calls.count("load") != 1 {
		t.Error("Load was not called")
	}
}

func TestStall(t *testing.T) {
	w := newWorld(t)
	w.probe.events = passes(-15, 320)
	w.watcher.transitions[verdict.Deploy] = watch.Transition{
		Stalled:       true,
		Incomplete:    []string{"deployment/orders: 1 of 3 updated replicas are available"},
		Unschedulable: []string{"orders-7f8e9d-k3m2p: 0/4 nodes are available: 3 node(s) didn't match pod anti-affinity rules"},
		Workloads:     []watch.Count{{Workload: orders, AtStart: 3, Created: 1, Probed: "yes"}},
	}
	w.deployer.results["deploy"] = deploy.Result{Ending: deploy.StoppedAtLimit, ExitCode: -1}
	if code := w.run(context.Background()); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"transition-stalled", "pod-unschedulable"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if r.decided() != "transition-stalled" {
		t.Errorf("decided by %q, want transition-stalled", r.decided())
	}
	if _, text := r.windowOf("transition-stalled"); !strings.Contains(text,
		"the command was still running at limits.timeout and the tool stopped it") {
		t.Errorf("the stall's text does not say that the tool stopped the command: %q", text)
	}
	if diff := cmp.Diff([]string{"pass", "fail", "not-run"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
}

func TestCommandFailed(t *testing.T) {
	w := newWorld(t)
	w.deployer.results["deploy"] = deploy.Result{Ending: deploy.ExitedNonZero, ExitCode: 1}
	tr := w.watcher.transitions[verdict.Deploy]
	tr.Replaced = false
	w.watcher.transitions[verdict.Deploy] = tr
	if code := w.run(context.Background()); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"command-failed"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if window, _ := r.windowOf("command-failed"); window != "deploy" {
		t.Errorf("command-failed in window %q, want deploy", window)
	}
	if end := r.Windows[1].End; end == nil || !end.Equal(t0.Add(40*time.Second)) {
		t.Errorf("the deploy window ended at %v, want when the Watcher returned, %v", end, t0.Add(40*time.Second))
	}
	if n := w.calls.count("rollback"); n != 0 {
		t.Errorf("rollback called %d times, want 0", n)
	}
}

func TestNoPodReplaced(t *testing.T) {
	w := newWorld(t)
	tr := w.watcher.transitions[verdict.Deploy]
	tr.Replaced = false
	tr.Workloads = []watch.Count{{Workload: orders, AtStart: 2, Probed: "yes"}}
	w.watcher.transitions[verdict.Deploy] = tr
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"no-pod-replaced"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"pass", "not-verified", "not-run"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
}

func TestLateFailure(t *testing.T) {
	w := newWorld(t)
	w.hooks["transition-rollback"] = func() {
		w.probe.send(failureAt(35*time.Second, 45*time.Second))
	}
	if code := w.run(context.Background()); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"pass", "fail", "not-judged"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	if window, _ := r.windowOf("probe-failures"); window != "deploy" || r.decided() != "probe-failures" {
		t.Errorf("probe-failures in window %q, decided by %q", window, r.decided())
	}
}

func TestProbeFaultIsPlacedByItsTime(t *testing.T) {
	w := newWorld(t)
	w.probe.events = append(w.probe.events, probe.Event{Fault: &verdict.Condition{
		Code: verdict.ProbeExited, Text: "the probe exited with code 1", At: t0.Add(50 * time.Second),
	}})
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"pass", "pass", "not-verified"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	if window, _ := r.windowOf("probe-exited"); window != "rollback" {
		t.Errorf("probe-exited in window %q, want rollback", window)
	}
}

func TestKeepCluster(t *testing.T) {
	w := newWorld(t)
	w.keep = true
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	if n := w.calls.count("delete"); n != 0 {
		t.Errorf("Delete called %d times, want 0", n)
	}
	if !strings.Contains(w.stdout.String(), w.cluster.kept) {
		t.Errorf("stdout does not name the kept cluster:\n%s", w.stdout.String())
	}
}

func TestDeleteFails(t *testing.T) {
	w := newWorld(t)
	w.cluster.deleteErr = errors.New("the engine did not answer")
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	r := w.result()
	if r.Verdict != "pass" || len(r.Warnings) != 1 || !strings.Contains(r.Warnings[0], "the engine did not answer") {
		t.Errorf("verdict %q, warnings %q", r.Verdict, r.Warnings)
	}
	if !strings.Contains(w.stdout.String(), "warning: ") || !strings.Contains(w.stdout.String(), "the engine did not answer") {
		t.Errorf("stdout has no warning:\n%s", w.stdout.String())
	}
}

func TestSignalDuringDeploy(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.deployer.results["deploy"] = deploy.Result{Ending: deploy.StoppedBySignal, ExitCode: -1}
	w.hooks["transition-deploy"] = func() {
		w.clock.Advance(5 * time.Second)
		cancel()
	}
	if code := w.run(ctx); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if !r.Final {
		t.Error("result.json is not final")
	}
	if diff := cmp.Diff([]string{"interrupted"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"pass", "not-verified", "not-run"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	// The command ended before the interrupted check, so the record keeps its ending.
	if len(r.Transitions) != 1 || r.Transitions[0].Name != "deploy" || r.Transitions[0].Command == nil ||
		*r.Transitions[0].Command != "stopped-by-signal" {
		t.Errorf("transitions %+v, want deploy with command stopped-by-signal", r.Transitions)
	}
	if n := w.calls.count("delete"); n != 0 {
		t.Errorf("Delete called %d times, want 0", n)
	}
	if n := w.calls.count("probe-stop"); n != 0 {
		t.Errorf("the probe's Stop called %d times, want 0", n)
	}
}

func TestSignalAfterDeployFailed(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.probe.events = append(w.probe.events, failureAt(12*time.Second, 12*time.Second))
	w.hooks["transition-deploy"] = func() {
		w.clock.Advance(20 * time.Second)
		cancel()
	}
	if code := w.run(ctx); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"probe-failures", "interrupted"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if r.Verdict != "fail" || r.decided() != "probe-failures" {
		t.Errorf("verdict %q decided by %q; want fail by probe-failures", r.Verdict, r.decided())
	}
}

func TestSignalWhileStoppingTheProbe(t *testing.T) {
	rows := []struct {
		name   string
		failed bool
		exit   int
	}{
		{"every window clean", false, 2},
		{"the rollback had failed", true, 1},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newWorld(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if row.failed {
				w.probe.events = append(w.probe.events, failureAt(50*time.Second, 50*time.Second))
			}
			w.hooks["probe-stop"] = cancel
			if code := w.run(ctx); code != row.exit {
				t.Errorf("exit %d, want %d", code, row.exit)
			}
			r := w.result()
			if window, _ := r.windowOf("interrupted"); window != "rollback" {
				t.Errorf("interrupted in window %q, want rollback", window)
			}
			if n := w.calls.count("delete"); n != 0 {
				t.Errorf("Delete called %d times, want 0", n)
			}
		})
	}
}

func TestSignalAfterTheVerdict(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.hooks["delete"] = cancel
	if code := w.run(ctx); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	r := w.result()
	if !r.Final || r.Verdict != "pass" {
		t.Errorf("final %v, verdict %q; want a final pass", r.Final, r.Verdict)
	}
	if diff := cmp.Diff([]string{"interrupted after the verdict was decided"}, r.Warnings); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
}

func TestPanicInAUnit(t *testing.T) {
	rows := []struct {
		name   string
		failed bool
		exit   int
		codes  []string
	}{
		{"the deploy window clean", false, 2, []string{"internal-error"}},
		{"the deploy window had failed", true, 1, []string{"probe-failures", "internal-error"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newWorld(t)
			if row.failed {
				w.probe.events = append(w.probe.events, failureAt(12*time.Second, 12*time.Second))
			}
			w.hooks["transition-deploy"] = func() {
				w.clock.Advance(20 * time.Second)
				panic("the watcher broke")
			}
			if code := w.run(context.Background()); code != row.exit {
				t.Fatalf("exit %d, want %d", code, row.exit)
			}
			r := w.result()
			if diff := cmp.Diff(row.codes, r.codes()); diff != "" {
				t.Errorf("reasons (-want +got):\n%s", diff)
			}
			if window, text := r.windowOf("internal-error"); window != "deploy" || text != "the watcher broke" {
				t.Errorf("internal-error in window %q with text %q", window, text)
			}
			w.probeWasStopped()
		})
	}
}

func TestEndCommandsRunsAfterTheCommandsAreJoined(t *testing.T) {
	w := newWorld(t)
	hold := make(chan struct{})
	w.deployer.block = map[string]chan struct{}{"deploy": hold}
	started := make(chan struct{})
	w.hooks["deploy"] = func() { close(started) } // the command's goroutine is inside the command
	w.watcher.before = func(name verdict.WindowName) {
		if name == verdict.Deploy {
			<-started // the command still runs when the watcher's panic begins
			panic("the watcher broke")
		}
	}
	// The panic leaves the deploy command's goroutine outstanding. The join must end it before
	// EndCommands runs, so EndCommands is reached only once the test lets the command go; the
	// fake fails the test when it is reached while a command still runs.
	reached := make(chan struct{})
	w.hooks["end-commands"] = func() { close(reached) }
	ended := make(chan int, 1)
	go func() { ended <- w.run(context.Background()) }()
	select {
	case <-reached:
		// The calls are in the wrong order: EndCommands ran before the join.
	case <-time.After(100 * time.Millisecond):
		// The right order: the run is still waiting for the command.
	}
	close(hold)
	select {
	case <-ended:
	case <-time.After(2 * time.Second):
		t.Fatal("the run did not finish after the command was let go")
	}
}

func TestAPanicInEndCommandsIsAWarning(t *testing.T) {
	w := newWorld(t)
	w.hooks["end-commands"] = func() { panic("the runner broke") }
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0: a panic after the verdict changes nothing", code)
	}
	r := w.result()
	if !r.Final || r.Verdict != "pass" {
		t.Errorf("final %v, verdict %q; want a final pass", r.Final, r.Verdict)
	}
	want := []string{"the tool failed after the verdict was decided: the runner broke"}
	if diff := cmp.Diff(want, r.Warnings); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
	if n := w.calls.count("delete"); n != 1 {
		t.Errorf("Delete called %d times, want 1", n)
	}
}

func TestNoGoroutineOutlivesTheRun(t *testing.T) {
	rows := []struct {
		name   string
		signal bool
	}{
		{"a run that passes", false},
		{"a run a signal cuts short", true},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newWorld(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if row.signal {
				w.hooks["transition-deploy"] = cancel
			}
			before := runtime.NumGoroutine()
			w.run(ctx)
			deadline := time.Now().Add(5 * time.Second)
			for runtime.NumGoroutine() > before {
				if time.Now().After(deadline) {
					t.Fatalf("%d goroutines before the run, %d after it", before, runtime.NumGoroutine())
				}
				runtime.Gosched()
			}
		})
	}
}

func TestToolFaultAfterTheLastWindow(t *testing.T) {
	w := newWorld(t)
	w.probe.events = append(w.probe.events, probe.Event{Fault: &verdict.Condition{
		Code: verdict.InternalError, Text: "the probe's log could not be followed without a gap",
		At: t0.Add(80 * time.Second),
	}})
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"pass", "pass", "not-verified"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	if window, _ := r.windowOf("internal-error"); window != "rollback" {
		t.Errorf("internal-error in window %q, want rollback", window)
	}
	if len(r.Warnings) != 0 {
		t.Errorf("warnings %q, want none", r.Warnings)
	}
}

// drainFault is one bad line that the drain gives, written at t0+71s, after
// the rollback's end at t0+70s; failedCheck says it is a failed check's line.
func drainFault(failedCheck bool) probe.Event {
	return probe.Event{Fault: &verdict.Condition{
		Code: verdict.ProbeLineInvalid,
		At:   t0.Add(71 * time.Second), Text: "the line holds ok twice",
	}, FailedCheck: failedCheck}
}

// Section 6 and section 14, point 29: a failed check's line that is a fault, written during the
// drain, belongs to the last window, so that a failure does not vanish because of its printing.
func TestAFailedChecksBadLineInTheDrainIsJudged(t *testing.T) {
	w := newWorld(t)
	w.probe.last = []probe.Event{drainFault(true)}
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2\n%s", code, w.stdout.String())
	}
	r := w.result()
	if diff := cmp.Diff([]string{"pass", "pass", "not-verified"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	if window, _ := r.windowOf("probe-line-invalid"); window != "rollback" {
		t.Errorf("probe-line-invalid in window %q, want rollback", window)
	}
	if len(r.Warnings) != 0 {
		t.Errorf("warnings %q, want none", r.Warnings)
	}
}

func TestAnotherFaultInTheDrainIsAWarning(t *testing.T) {
	w := newWorld(t)
	w.probe.last = []probe.Event{drainFault(false)}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	r := w.result()
	if r.Verdict != "pass" {
		t.Errorf("verdict %q, want pass", r.Verdict)
	}
	want := []string{"after the last window: probe-line-invalid: the line holds ok twice"}
	if diff := cmp.Diff(want, r.Warnings); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
}

func TestAFailedChecksBadLineGoesToTheLastWindowThatBegan(t *testing.T) {
	w := newWorld(t)
	w.probe.events = append(w.probe.events, failureAt(20*time.Second, 20*time.Second))
	ev := drainFault(true)
	ev.Fault.At = t0.Add(41 * time.Second) // after the deploy's end at t0+40s; the rollback never runs
	w.probe.last = []probe.Event{ev}
	if code := w.run(context.Background()); code != 1 {
		t.Fatalf("exit %d, want 1\n%s", code, w.stdout.String())
	}
	r := w.result()
	if window, _ := r.windowOf("probe-line-invalid"); window != "deploy" {
		t.Errorf("probe-line-invalid in window %q, want deploy; reasons %q, warnings %q", window, r.codes(), r.Warnings)
	}
	if len(r.Warnings) != 0 {
		t.Errorf("warnings %q, want none", r.Warnings)
	}
}

// The rule moves only what came at or after the last window's end: a failed check's bad line
// written inside the deploy window, which the drain gives, stays in deploy, not in the rollback.
func TestAFailedChecksBadLineBeforeTheLastWindowsEndStaysInItsWindow(t *testing.T) {
	w := newWorld(t)
	ev := drainFault(true)
	ev.Fault.At = t0.Add(20 * time.Second) // inside the deploy window, t0+10s to t0+40s
	w.probe.last = []probe.Event{ev}
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2\n%s", code, w.stdout.String())
	}
	r := w.result()
	if window, _ := r.windowOf("probe-line-invalid"); window != "deploy" {
		t.Errorf("probe-line-invalid in window %q, want deploy", window)
	}
	if diff := cmp.Diff([]string{"pass", "not-verified", "not-judged"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	if len(r.Warnings) != 0 {
		t.Errorf("warnings %q, want none", r.Warnings)
	}
}

func TestMoveToolFaultsRefusesFlagsNotBesideTimed(t *testing.T) {
	tl := verdict.Timeline{Timed: []verdict.Condition{{Code: verdict.ProbeLineInvalid}, {Code: verdict.InternalError}}}
	defer func() {
		want := "moveToolFaults: 1 failed-check flags for 2 timed conditions; they must run index for index"
		if p := recover(); p != want {
			t.Errorf("panic %v, want %q", p, want)
		}
	}()
	(&runState{}).moveToolFaults(&tl, []bool{true})
}

// Carry-in T29-1 stays: a failure of the tool after the last window moves there, failed check or not.
func TestAToolFaultInTheDrainStillMoves(t *testing.T) {
	w := newWorld(t)
	ev := drainFault(false)
	ev.Fault.Code = verdict.InternalError
	w.probe.last = []probe.Event{ev}
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2\n%s", code, w.stdout.String())
	}
	if window, _ := w.result().windowOf("internal-error"); window != "rollback" {
		t.Errorf("internal-error in window %q, want rollback", window)
	}
}

func TestEvidenceThatCannotBeOpenedIsAWarning(t *testing.T) {
	w := newWorld(t)
	w.hooks["store"] = func() {
		dir := filepath.Join(w.out, "evidence")
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	r := w.result()
	if r.Verdict != "pass" || len(r.Warnings) != 4 {
		t.Fatalf("verdict %q, warnings %q; want a pass with four warnings", r.Verdict, r.Warnings)
	}
	for i, name := range []string{"probe.log", "windows.json", "timeline.tsv", "events.txt"} {
		if !strings.Contains(r.Warnings[i], name) {
			t.Errorf("warning %d is %q; want one that names %s", i, r.Warnings[i], name)
		}
	}
}

// The window marks are in windows.json while the run goes: a transition's finishes as they came,
// and a window's start before its end.
func TestWindowMarksAsTheyHappen(t *testing.T) {
	w := newWorld(t)
	w.watcher.finishAt = map[verdict.WindowName][]time.Duration{verdict.Deploy: {15 * time.Second, 22 * time.Second}}
	w.watcher.finishes = make(chan watch.Finish, 8)
	var during []mark
	var duringErr error
	// The hook runs on the command's goroutine: it keeps what it read, and the test judges it here.
	w.hooks["rollback"] = func() { during, duringErr = w.readMarks() }
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	if duringErr != nil {
		t.Fatalf("windows.json during the rollback: %v", duringErr)
	}
	if len(during) != 4 {
		t.Fatalf("marks during the rollback %+v, want four", during)
	}
	deploy, rollback := during[2], during[3]
	if !when(deploy.Start, t0.Add(10*time.Second)) || !when(deploy.End, t0.Add(40*time.Second)) {
		t.Errorf("the deploy window is [%v, %v), want [%v, %v)", deploy.Start, deploy.End, t0.Add(10*time.Second), t0.Add(40*time.Second))
	}
	want := []time.Time{t0.Add(25 * time.Second), t0.Add(32 * time.Second)}
	if diff := cmp.Diff(want, deploy.Finishes); diff != "" {
		t.Errorf("the deploy's finishes (-want +got):\n%s", diff)
	}
	if !when(rollback.Start, t0.Add(40*time.Second)) || rollback.End != nil {
		t.Errorf("the rollback window is [%v, %v), want [%v, null)", rollback.Start, rollback.End, t0.Add(40*time.Second))
	}
	if after := w.windowMarks(); len(after) != 4 || !when(after[3].End, t0.Add(70*time.Second)) {
		t.Errorf("marks after the run %+v; want the rollback to end at %v", after, t0.Add(70*time.Second))
	}
}

// A finish is in windows.json while the transition's command still runs: the follower writes it,
// not the run's next mark.
func TestAFinishIsWrittenWhileTheWindowIsOpen(t *testing.T) {
	w := newWorld(t)
	w.watcher.finishAt = map[verdict.WindowName][]time.Duration{verdict.Deploy: {15 * time.Second}}
	w.watcher.finishes = make(chan watch.Finish, 8)
	hold := make(chan struct{})
	w.deployer.block = map[string]chan struct{}{"deploy": hold}
	seen := make(chan bool, 1)
	go func() {
		defer close(hold)
		limit := time.After(5 * time.Second)
		for {
			b, err := os.ReadFile(filepath.Join(w.out, "evidence", "windows.json"))
			var ms []mark
			if err == nil && json.Unmarshal(b, &ms) == nil && len(ms) > 2 && len(ms[2].Finishes) == 1 {
				seen <- true
				return
			}
			select {
			case <-limit:
				seen <- false
				return
			case <-time.After(10 * time.Millisecond):
			}
		}
	}()
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	if !<-seen {
		t.Error("the deploy's finish was not in windows.json within 5 s while its command ran")
	}
}

// Rule 10: a pod log's evidence write that fails only at the watcher's Stop, after the console was
// printed, is a warning on the console and in result.json.
func TestWarningAtTheWatchersStop(t *testing.T) {
	w := newWorld(t)
	var podLog io.WriteCloser
	w.hooks["watcher"] = func() { // a follower opens the pod's log and writes its first line
		podLog, _ = w.evidence("pods/orders-a-1.log")
		if _, err := podLog.Write([]byte("listening\n")); err != nil {
			t.Error(err)
		}
	}
	w.hooks["watch-stop"] = func() { // the file is closed under the follower, and its last write fails
		_ = podLog.Close()
		_, _ = podLog.Write([]byte("stopped\n"))
	}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	const prefix = "the evidence pods/orders-a-1.log could not be written: "
	r := w.result()
	if len(r.Warnings) != 1 || !strings.HasPrefix(r.Warnings[0], prefix) {
		t.Errorf("result.json's warnings are %q, want the pod log's", r.Warnings)
	}
	lines := strings.Split(strings.TrimSuffix(w.stdout.String(), "\n"), "\n")
	if last := lines[len(lines)-1]; !strings.HasPrefix(last, "warning: "+prefix) {
		t.Errorf("the console's last line is %q, want the pod log's warning", last)
	}
}

// Rule 10: a pod log's evidence write that fails after the last result.json was written and the
// console printed, and before the evidence is completed and the clean-up begins, is a warning in
// result.json and on the console, told once.
func TestWarningBetweenTheConsoleAndTheCleanUp(t *testing.T) {
	w := newWorld(t)
	var podLog io.WriteCloser
	w.hooks["watcher"] = func() {
		podLog, _ = w.evidence("pods/orders-a-1.log")
	}
	failed := false
	w.onStdout = func(p []byte) { // the console's text: result.json is final, and cleanUp has not begun
		if !failed && bytes.Contains(p, []byte("results: ")) && w.calls.count("watch-stop") == 0 {
			failed = true
			_ = podLog.Close()
			_, _ = podLog.Write([]byte("stopped\n"))
		}
	}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	if !failed {
		t.Fatal("the console was not printed before the clean-up")
	}
	const prefix = "the evidence pods/orders-a-1.log could not be written: "
	r := w.result()
	if len(r.Warnings) != 1 || !strings.HasPrefix(r.Warnings[0], prefix) {
		t.Errorf("result.json's warnings are %q, want the pod log's", r.Warnings)
	}
	if n := strings.Count(w.stdout.String(), prefix); n != 1 {
		t.Errorf("the console tells the pod log's warning %d times, want once:\n%s", n, w.stdout.String())
	}
}

// Section 14, point 25: the checks that the probe's start met, whose lines were written about 2 s
// after their t, are counted in the install window, and so are in timeline.tsv's rows, which then
// begin at the second of the earliest of them; the rows' sums equal the counts of result.json.
func TestTimelineHoldsTheChecksTheInstallCounts(t *testing.T) {
	w := newWorld(t)
	events := []probe.Event{failureAt(-17*time.Second, -15*time.Second)} // the first observation
	events = append(events, passes(-15, -15)...)
	events = append(events, failureAt(-16600*time.Millisecond, -14600*time.Millisecond),
		failureAt(-16200*time.Millisecond, -14200*time.Millisecond))
	events = append(events, passes(-14, 70)...)
	w.probe.events = events
	w.run(context.Background())
	r := w.result()
	if r.Install == nil || r.Install.Failed != 3 {
		t.Fatalf("install %+v, want the three failures of the probe's start counted", r.Install)
	}
	b, err := os.ReadFile(filepath.Join(w.out, "evidence", "timeline.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")[1:]
	if !strings.HasPrefix(rows[0], "2026-11-13T09:59:43Z\t") {
		t.Fatalf("timeline.tsv's first row is %q, want the second of the earliest check, 09:59:43", rows[0])
	}
	if len(rows) != 87 {
		t.Errorf("%d rows, want 87: from t0-17s to the rollback's end at t0+70s", len(rows))
	}
	checks, failed := 0, 0
	for _, row := range rows {
		f := strings.Split(row, "\t")
		c, err1 := strconv.Atoi(f[1])
		n, err2 := strconv.Atoi(f[2])
		if err1 != nil || err2 != nil {
			t.Fatalf("row %q does not hold two counts", row)
		}
		checks, failed = checks+c, failed+n
	}
	want := r.Install.Checks
	for _, win := range r.Windows {
		want += win.Checks
	}
	if checks != want || failed != r.Install.Failed {
		t.Errorf("the rows sum to %d checks and %d failed, want %d and %d, the counts of result.json",
			checks, failed, want, r.Install.Failed)
	}
}

func TestTimelineAndEventsAreWritten(t *testing.T) {
	w := newWorld(t)
	w.watcher.podEvents = []watch.PodEvent{{At: t0.Add(12 * time.Second), Pod: "orders-7f8e9d-k3m2p", Workload: "deployment/orders", Kind: "created"}}
	w.watcher.events = "Normal Scheduled pod/orders-7f8e9d-k3m2p\n"
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	b, err := os.ReadFile(filepath.Join(w.out, "evidence", "timeline.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	const header = "second\tchecks\tfailed\tpod events\n"
	if !strings.HasPrefix(string(b), header) {
		t.Fatalf("timeline.tsv begins %q, want the header %q", b, header)
	}
	rows := strings.Split(strings.TrimSuffix(strings.TrimPrefix(string(b), header), "\n"), "\n")
	if len(rows) != 85 {
		t.Errorf("%d rows, want 85: from t0-15s to the rollback's end at t0+70s", len(rows))
	}
	found := false
	for _, row := range rows {
		if strings.HasPrefix(row, "2026-11-13T10:00:12Z\t") {
			found = true
			if !strings.HasSuffix(row, "\tcreated orders-7f8e9d-k3m2p (deployment/orders)") {
				t.Errorf("row %q does not end with the pod's creation", row)
			}
		}
	}
	if !found {
		t.Error("no row for 2026-11-13T10:00:12Z")
	}
	if b, err := os.ReadFile(filepath.Join(w.out, "evidence", "events.txt")); err != nil || string(b) != w.watcher.events {
		t.Errorf("events.txt is %q, %v; want %q", b, err, w.watcher.events)
	}
	calls := w.watcher.eventsCalls
	if len(calls) == 0 || calls[len(calls)-1] != "end-commands" || slices.Contains(calls, "watch-stop") || slices.Contains(calls, "delete") {
		t.Errorf("the events were listed after %v; want after end-commands, before watch-stop and delete", calls)
	}
}

// Review Focus 4: evidence that cannot be completed after the verdict is a warning, and the
// verdict and result.json stand.
func TestEvidenceFailuresAreWarnings(t *testing.T) {
	t.Run("the completion panics", func(t *testing.T) {
		w := newWorld(t)
		w.watcher.eventsPanic = true
		if code := w.run(context.Background()); code != 0 {
			t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
		}
		r := w.result()
		if !r.Final || r.Verdict != "pass" {
			t.Errorf("final %v, verdict %q; want a final pass", r.Final, r.Verdict)
		}
		want := []string{"the tool failed after the verdict was decided: the event list broke"}
		if diff := cmp.Diff(want, r.Warnings); diff != "" {
			t.Errorf("warnings (-want +got):\n%s", diff)
		}
		if !strings.HasPrefix(w.stdout.String(), "rollproof: PASS") {
			t.Errorf("stdout begins %q, want the console's first line", w.stdout.String())
		}
	})
	t.Run("the evidence folder is gone", func(t *testing.T) {
		w := newWorld(t)
		w.hooks["probe-stop"] = func() {
			dir := filepath.Join(w.out, "evidence")
			if err := os.RemoveAll(dir); err != nil {
				t.Error(err)
			}
			if err := os.WriteFile(dir, []byte("x"), 0o600); err != nil {
				t.Error(err)
			}
		}
		if code := w.run(context.Background()); code != 0 {
			t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
		}
		r := w.result()
		if !r.Final || r.Verdict != "pass" || len(r.Warnings) != 3 {
			t.Fatalf("final %v, verdict %q, warnings %q; want a final pass with three warnings", r.Final, r.Verdict, r.Warnings)
		}
		for i, name := range []string{"windows.json", "timeline.tsv", "events.txt"} {
			if !strings.Contains(r.Warnings[i], name) {
				t.Errorf("warning %d is %q; want one that names %s", i, r.Warnings[i], name)
			}
		}
	})
	t.Run("the API server stops answering", func(t *testing.T) {
		limit := completionLimit
		completionLimit = 50 * time.Millisecond
		defer func() { completionLimit = limit }()
		w := newWorld(t)
		w.watcher.eventsWait = true
		began := time.Now()
		if code := w.run(context.Background()); code != 0 {
			t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
		}
		if took := time.Since(began); took > 5*time.Second {
			t.Errorf("the run took %v, want under 5 s", took)
		}
		r := w.result()
		if !r.Final || r.Verdict != "pass" {
			t.Errorf("final %v, verdict %q; want a final pass", r.Final, r.Verdict)
		}
		if diff := cmp.Diff([]string{"the events were not written: context deadline exceeded"}, r.Warnings); diff != "" {
			t.Errorf("warnings (-want +got):\n%s", diff)
		}
	})
}

func TestWindowMarks(t *testing.T) {
	w := newWorld(t)
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	b, err := os.ReadFile(filepath.Join(w.out, "evidence", "windows.json"))
	if err != nil {
		t.Fatal(err)
	}
	var marks []struct {
		Name     string     `json:"name"`
		Start    *time.Time `json:"start"`
		Finished *time.Time `json:"finished"`
		End      *time.Time `json:"end"`
	}
	if err := json.Unmarshal(b, &marks); err != nil {
		t.Fatal(err)
	}
	if len(marks) != 4 {
		t.Fatalf("%d window marks, want 4", len(marks))
	}
	var names []string
	for _, m := range marks {
		names = append(names, m.Name)
	}
	if diff := cmp.Diff([]string{"install", "steady", "deploy", "rollback"}, names); diff != "" {
		t.Errorf("names (-want +got):\n%s", diff)
	}
	if marks[1].Finished != nil {
		t.Errorf("the steady window's finished is %v, want null", marks[1].Finished)
	}
	if marks[2].Finished == nil || !marks[2].Finished.Equal(t0.Add(25*time.Second)) {
		t.Errorf("the deploy window's finished is %v, want %v", marks[2].Finished, t0.Add(25*time.Second))
	}
	if marks[3].End == nil || !marks[3].End.Equal(t0.Add(70*time.Second)) {
		t.Errorf("the rollback window's end is %v, want %v", marks[3].End, t0.Add(70*time.Second))
	}
}

func TestResolveIsCalledOnce(t *testing.T) {
	w := newWorld(t)
	// Load keeps a $${…} literal escaped and each Resolve reads it back one level: a literal in
	// the probe's URL stays a literal after the one Resolve of the run, and a second call would
	// fill it with the image's reference.
	w.cfg.Probe.HTTP.URL = "http://orders.orders.svc/$${images.orders.digest}"
	resolved := "http://orders.orders.svc/${images.orders.digest}"
	w.hooks["deployer"] = func() {
		// The deploy driver takes its settings from the configuration it is handed, so Resolve
		// must have run before it is built.
		if w.cfg.Probe.HTTP.URL != resolved {
			t.Errorf("the URL is %q when the deployer is built, want %q", w.cfg.Probe.HTTP.URL, resolved)
		}
	}
	w.hooks["fetch"] = func() {
		// The deploy driver reads the configuration after Resolve, and never before it.
		if w.cfg.Probe.HTTP.URL != resolved {
			t.Errorf("the URL is %q when the deploy driver fetches, want %q", w.cfg.Probe.HTTP.URL, resolved)
		}
	}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	r := w.result()
	if len(r.Probes) != 1 {
		t.Fatalf("probes %d, want 1", len(r.Probes))
	}
	if want := "GET " + resolved; r.Probes[0].Target != want {
		t.Errorf("target %q, want %q: Resolve was not called exactly once", r.Probes[0].Target, want)
	}
}

func TestSignalAfterTheVerdictOnEveryCleanUpPath(t *testing.T) {
	rows := []struct {
		name        string
		keep        bool
		deleteErr   error
		wantDelete  int
		wantWarning []string
	}{
		{
			"the deletion failed", false, errors.New("the engine did not answer"), 1,
			[]string{
				"the cluster was not deleted: the engine did not answer",
				"interrupted after the verdict was decided",
			},
		},
		{
			"the cluster is kept", true, nil, 0,
			[]string{"interrupted after the verdict was decided"},
		},
		{
			"the cluster is left because of the signal", false, nil, 0,
			[]string{"interrupted after the verdict was decided"},
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newWorld(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			w.keep = row.keep
			w.cluster.deleteErr = row.deleteErr
			if row.wantDelete > 0 {
				w.hooks["delete"] = cancel // the signal comes while the cluster is deleted
			} else {
				w.hooks["watch-stop"] = cancel // the signal comes once the verdict is decided
			}
			if code := w.run(ctx); code != 0 {
				t.Fatalf("exit %d, want 0", code)
			}
			r := w.result()
			if !r.Final || r.Verdict != "pass" {
				t.Errorf("final %v, verdict %q; want a final pass", r.Final, r.Verdict)
			}
			if n := w.calls.count("delete"); n != row.wantDelete {
				t.Errorf("Delete called %d times, want %d", n, row.wantDelete)
			}
			if diff := cmp.Diff(row.wantWarning, r.Warnings); diff != "" {
				t.Errorf("warnings (-want +got):\n%s", diff)
			}
		})
	}
}

// holdClock is the fake clock except that the channel After gives never fires until the test
// sends on release, so that a test can hold the run inside a wait and see what ends it.
type holdClock struct {
	*fakeClock
	at      chan struct{}
	release chan time.Time
	once    sync.Once
}

// After records that the run has reached the wait and gives it a channel the test controls.
func (c *holdClock) After(d time.Duration) <-chan time.Time {
	c.once.Do(func() { close(c.at) })
	return c.release
}

// cancelOnWrite cancels the run's context the first time anything is written to it: the console
// text is written between the verdict and the clean-up.
type cancelOnWrite struct {
	buf    bytes.Buffer
	cancel context.CancelFunc
	once   sync.Once
}

// Write cancels the run and keeps what is written.
func (w *cancelOnWrite) Write(p []byte) (int, error) {
	w.once.Do(w.cancel)
	return w.buf.Write(p)
}

func TestANoClusterRunWarnsOfASignalAfterTheVerdict(t *testing.T) {
	w := newWorld(t)
	w.loadErr = verdict.Condition{Code: verdict.ConfigRejected, Text: "unknown key nope at line 3"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := &cancelOnWrite{cancel: cancel}
	u := w.units()
	code := Run(ctx, Options{
		ConfigPath: filepath.Join(w.cfg.Dir, "rollproof.yaml"), Out: w.out,
		Stdout: out, Stderr: &w.stderr, Version: "test", Getenv: func(string) string { return "" },
	}, u)
	if code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"interrupted after the verdict was decided"}, r.Warnings); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
}

func TestSignalEndsTheSteadyWait(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	clk := &holdClock{fakeClock: w.clock, at: make(chan struct{}), release: make(chan time.Time, 1)}
	u := w.units()
	u.Clock = clk
	done := make(chan int, 1)
	go func() {
		done <- Run(ctx, Options{
			ConfigPath: filepath.Join(w.cfg.Dir, "rollproof.yaml"), Out: w.out,
			Stdout: &w.stdout, Stderr: &w.stderr, Version: "test", Getenv: func(string) string { return "" },
		}, u)
	}()
	select {
	case <-clk.at: // the run is in the steady window's wait
	case <-time.After(2 * time.Second):
		clk.release <- t0
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
		t.Fatal("the run never reached the steady window's wait")
	}
	cancel()
	select {
	case code := <-done:
		if code != 2 {
			t.Errorf("exit %d, want 2", code)
		}
	case <-time.After(2 * time.Second):
		clk.release <- t0 // let the run finish, so that no goroutine outlives the test
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
		t.Fatal("a signal did not end the steady window's wait: Run was still waiting for limits.steady")
	}
	r := w.result()
	if window, _ := r.windowOf("interrupted"); window != "steady" {
		t.Errorf("interrupted in window %q, want steady", window)
	}
	if diff := cmp.Diff([]string{"not-verified", "not-run", "not-run"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
}

func TestACutWindowHasAnEnd(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.hooks["transition-deploy"] = func() {
		w.clock.Advance(5 * time.Second)
		cancel()
	}
	w.run(ctx)
	r := w.result()
	if len(r.Windows) < 2 {
		t.Fatalf("windows %d, want at least 2", len(r.Windows))
	}
	if end := r.Windows[1].End; end == nil || !end.Equal(t0.Add(15*time.Second)) {
		t.Errorf("the deploy window a signal cut ends at %v, want %v", end, t0.Add(15*time.Second))
	}
}

func TestAPanicInACommandGoroutine(t *testing.T) {
	w := newWorld(t)
	w.hooks["deploy"] = func() { panic("the deploy driver broke") }
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"internal-error"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if window, text := r.windowOf("internal-error"); window != "deploy" || text != "the deploy driver broke" {
		t.Errorf("internal-error in window %q with text %q", window, text)
	}
	w.probeWasStopped()
	if n := w.calls.count("rollback"); n != 0 {
		t.Errorf("rollback called %d times, want 0", n)
	}
}

func TestTheEventReaderHandsAPanicToTheMainFlow(t *testing.T) {
	s := &runState{}
	events := make(chan probe.Event, 1)
	r := &reader{
		events: events, ask: make(chan chan struct{}),
		stop: make(chan struct{}), done: make(chan struct{}),
		add: func(probe.Event) { panic("the timeline broke") },
	}
	s.reader = r
	go s.read(r)
	events <- probe.Event{}
	select {
	case <-r.done: // the reader handed its panic over and closed its channels
	case <-time.After(2 * time.Second):
		t.Fatal("the reader never handed over its panic: it neither panicked nor returned")
	}
	caught := make(chan any, 1)
	go func() {
		defer func() { caught <- recover() }()
		s.ask()
	}()
	select {
	case p := <-caught:
		if p != "the timeline broke" {
			t.Errorf("the main flow caught %v, want the reader's panic", p)
		}
	case <-time.After(time.Second):
		t.Fatal("the main flow did not learn of the reader's panic")
	}
	s.ask() // the panic is handed over once, not on every request

	t.Run("the panic lands while a request waits", func(t *testing.T) {
		s := &runState{}
		events := make(chan probe.Event, 1)
		r := &reader{
			events: events, ask: make(chan chan struct{}),
			stop: make(chan struct{}), done: make(chan struct{}),
			add: func(probe.Event) { panic("the timeline broke") },
			// The reader takes the request first, and only then meets the event that panics:
			// it never closes the reply.
			onAsk: func() { events <- probe.Event{} },
		}
		s.reader = r
		go s.read(r)
		caught := make(chan any, 1)
		go func() {
			defer func() { caught <- recover() }()
			s.ask()
		}()
		select {
		case p := <-caught:
			if p != "the timeline broke" {
				t.Errorf("the main flow caught %v, want the reader's panic", p)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("the request waited for a reply that the reader's panic never sent")
		}
	})
}

func TestNoGapBetweenWindows(t *testing.T) {
	w := newWorld(t)
	// The clock moves on past each wait, so a transition that began at Clock.Now() instead of the
	// previous window's End would show a gap.
	w.clock.jump = 3 * time.Second
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	marks := w.windowMarks()
	if len(marks) != 4 || marks[0].Name != "install" {
		t.Fatalf("marks %+v, want four, install first", marks)
	}
	if marks[1].End == nil || marks[2].Start == nil || !marks[2].Start.Equal(*marks[1].End) {
		t.Errorf("the deploy window starts at %v, want the steady window's end %v", marks[2].Start, marks[1].End)
	}
	if marks[2].End == nil || marks[3].Start == nil || !marks[3].Start.Equal(*marks[2].End) {
		t.Errorf("the rollback window starts at %v, want the deploy window's end %v", marks[3].Start, marks[2].End)
	}
}

// windowMarks reads the windows' boundaries from the evidence folder, and fails the test when it
// cannot. Only the test's goroutine calls it.
func (w *world) windowMarks() []mark {
	w.t.Helper()
	marks, err := w.readMarks()
	if err != nil {
		w.t.Fatal(err)
	}
	return marks
}

// readMarks reads and decodes windows.json, and reports its error to the caller: safe from any
// goroutine.
func (w *world) readMarks() ([]mark, error) {
	b, err := os.ReadFile(filepath.Join(w.out, "evidence", "windows.json"))
	if err != nil {
		return nil, fmt.Errorf("read windows.json: %w", err)
	}
	var marks []mark
	if err := json.Unmarshal(b, &marks); err != nil {
		return nil, fmt.Errorf("decode windows.json: %w", err)
	}
	return marks, nil
}

func TestTheRecordKeepsThePodsAtTheFirstFailure(t *testing.T) {
	w := newWorld(t)
	w.watcher.stopping = []watch.PodNote{{
		Name: "orders-6d5f9c-x2k4q", Workload: orders, Old: true,
		For: 300 * time.Millisecond,
	}}
	w.watcher.starting = []watch.PodNote{{
		Name: "orders-7f8e9d-k3m2p", Workload: orders,
		For: 800 * time.Millisecond,
	}}
	w.probe.events = append(w.probe.events, failureAt(20*time.Second, 20*time.Second))
	if code := w.run(context.Background()); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	detail := strings.Join(w.result().detailOf("probe-failures"), "\n")
	if !strings.Contains(detail, "orders-6d5f9c-x2k4q") || !strings.Contains(detail, "told to stop 0.3 s before") {
		t.Errorf("the stopping pod is missing from the detail:\n%s", detail)
	}
	if !strings.Contains(detail, "orders-7f8e9d-k3m2p") || !strings.Contains(detail, "created 0.8 s before") {
		t.Errorf("the starting pod is missing from the detail:\n%s", detail)
	}
	if diff := cmp.Diff([]time.Time{t0.Add(20 * time.Second)}, w.watcher.podsAt); diff != "" {
		t.Errorf("PodsAt was asked for (-want +got):\n%s", diff)
	}
}

func TestAFailedSteadyWindowRunsNoTransition(t *testing.T) {
	w := newWorld(t)
	w.probe.events = append(w.probe.events, failureAt(5*time.Second, 5*time.Second))
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"steady-not-clean"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"not-verified", "not-run", "not-run"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	for _, name := range []string{"deploy", "rollback"} {
		if n := w.calls.count(name); n != 0 {
			t.Errorf("%s called %d times, want 0", name, n)
		}
	}
}

// stubFile is an evidence file whose writes or close fail as the test scripts.
type stubFile struct {
	writeErr, closeErr error
}

// Write fails with writeErr, or keeps what is written.
func (f stubFile) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return len(p), nil
}

// Close fails with closeErr.
func (f stubFile) Close() error { return f.closeErr }

func TestTheEvidenceWrapperWarns(t *testing.T) {
	rows := []struct {
		name  string
		file  stubFile
		want  string
		write int
	}{
		{
			"a write fails",
			stubFile{writeErr: errors.New("no room")},
			"the evidence deploy could not be written: no room", 2,
		},
		{
			"a close fails",
			stubFile{closeErr: errors.New("no room")},
			"the evidence deploy could not be written: no room", 0,
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			var got []string
			e := &evidence{
				files: func(string) (io.WriteCloser, error) { return row.file, nil },
				warn:  func(s string) { got = append(got, s) },
			}
			f, err := e.funcOf("deploy")
			if err != nil || f == nil {
				t.Fatalf("funcOf gave %v, %v", f, err)
			}
			for range row.write {
				_, _ = f.Write([]byte("x"))
			}
			_ = f.Close()
			_ = f.Close()
			if diff := cmp.Diff([]string{row.want}, got); diff != "" {
				t.Errorf("warnings (-want +got):\n%s", diff)
			}
		})
	}
	t.Run("the file cannot be opened", func(t *testing.T) {
		var got []string
		e := &evidence{
			files: func(string) (io.WriteCloser, error) { return nil, errors.New("the folder is gone") },
			warn:  func(s string) { got = append(got, s) },
		}
		f, err := e.funcOf("deploy")
		if err != nil || f == nil {
			t.Fatalf("funcOf gave %v, %v; want a writer that drops what is written", f, err)
		}
		if _, err := f.Write([]byte("x")); err != nil {
			t.Errorf("writing to the dropped evidence gave %v", err)
		}
		if diff := cmp.Diff([]string{"the evidence deploy was not opened: the folder is gone"}, got); diff != "" {
			t.Errorf("warnings (-want +got):\n%s", diff)
		}
	})
}

func TestARefusedFinalKeepsTheVerdictsClass(t *testing.T) {
	rows := []struct {
		name   string
		failed bool
		want   int
	}{
		{"a window had failed", true, 1},
		{"every window passed", false, 2},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newWorld(t)
			if row.failed {
				w.probe.events = append(w.probe.events, failureAt(20*time.Second, 20*time.Second))
			}
			w.hooks["probe-stop"] = func() {
				// Removing the folder after the first result.json refuses the final write for
				// root as well, which a read-only folder does not. The probe is stopped on a
				// goroutine of its own: the hook reports with t.Error.
				if err := os.RemoveAll(w.out); err != nil {
					t.Error(err)
					return
				}
			}
			if code := w.run(context.Background()); code != row.want {
				t.Errorf("exit %d, want %d", code, row.want)
			}
			if !strings.HasPrefix(w.stderr.String(), "rollproof: cannot write results: ") {
				t.Errorf("stderr is %q", w.stderr.String())
			}
			// No console: the final file was not written. The one warning of the run, from the last
			// write of windows.json into the folder that is gone, is told as a line of its own.
			if !isWindowsWarningAlone(w.stdout.String()) {
				t.Errorf("stdout is %q, want only the line of windows.json's warning", w.stdout.String())
			}
			if n := w.calls.count("delete"); n != 1 {
				t.Errorf("Delete called %d times, want 1", n)
			}
			if n := w.calls.count("end-commands"); n != 1 {
				t.Errorf("EndCommands called %d times, want 1", n)
			}
		})
	}
}

// A pass that ends with a window that never ran or never ended is not verified: Decide cannot tell
// the end of a window from the end of the run (carry-in W1), so the run checks it itself.
func TestAPassWithAWindowOpenIsNotVerified(t *testing.T) {
	s := &runState{}
	for _, tc := range []struct {
		name string
		tl   verdict.Timeline
		text string
	}{
		{"a window never ran", verdict.Timeline{
			Windows: []verdict.Window{
				{Name: verdict.Steady, Start: t0, End: t0.Add(10 * time.Second)},
				{Name: verdict.Deploy},
				{Name: verdict.Rollback},
			},
			Silence: time.Hour,
			Now:     t0.Add(10 * time.Second),
		}, "the run ended although the deploy window never ran"},
		{"the last window never ended", verdict.Timeline{
			Windows: []verdict.Window{
				{Name: verdict.Steady, Start: t0, End: t0.Add(10 * time.Second)},
				{Name: verdict.Deploy, Start: t0.Add(10 * time.Second)},
			},
			Silence: time.Hour,
			Now:     t0.Add(20 * time.Second),
		}, "the run ended while the deploy window was still open"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := s.passedWithAWindowOpen(tc.tl, verdict.Decision{Verdict: verdict.Pass, GoOn: true})
			if d.Verdict != verdict.NotVerified || d.GoOn {
				t.Errorf("got %s, GoOn %v; want not-verified and GoOn false", d.Verdict, d.GoOn)
			}
			var texts []string
			for _, r := range d.Reasons {
				if r.Code != verdict.InternalError {
					t.Errorf("reason %s, want internal-error only", r.Code)
				}
				texts = append(texts, r.Text)
			}
			if !slices.Contains(texts, tc.text) {
				t.Errorf("reasons %q do not hold %q", texts, tc.text)
			}
		})
	}
}

// panicWriter is a results writer whose final write panics with text, or "the results writer
// broke" when text is empty; with err set, the final write returns err in place of the panic.
type panicWriter struct {
	text string
	err  error
}

func (p *panicWriter) Final(report.Run) error {
	if p.err != nil {
		return p.err
	}
	if p.text != "" {
		panic(p.text)
	}
	panic("the results writer broke")
}

func (*panicWriter) Evidence(string) (io.WriteCloser, error) { return nopWriteCloser{io.Discard}, nil }

func (*panicWriter) ReplaceEvidence(string, []byte) error { return nil }

func (*panicWriter) Dir() string { return "out" }

// SetMasker does nothing: the writer writes no file.
func (*panicWriter) SetMasker(*mask.Masker) {}

// nopWriteCloser is an io.Writer that can be closed.
type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

// A panic before the final result.json was written is the refused write: the first file says the
// run did not finish, so exit 1 only for a decided fail and 2 for any other verdict.
func TestAPanicInTheFinalWriteIsARefusedWrite(t *testing.T) {
	for _, tc := range []struct {
		name    string
		verdict verdict.Verdict
		want    int
	}{
		{"a decided fail", verdict.Fail, 1},
		{"a pass", verdict.Pass, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			s := &runState{
				o:        Options{Stdout: &stdout, Stderr: &stderr},
				parent:   context.Background(),
				w:        &panicWriter{},
				warnings: &warnings{},
				decision: verdict.Decision{Verdict: tc.verdict},
			}
			if code := s.finish(); code != tc.want {
				t.Errorf("exit %d, want %d", code, tc.want)
			}
			if !strings.HasPrefix(stderr.String(), "rollproof: cannot write results: ") {
				t.Errorf("stderr is %q", stderr.String())
			}
			if !strings.Contains(stderr.String(), "the results writer broke") {
				t.Errorf("stderr does not hold the panic's text: %q", stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout is %q, want no console: the final file was not written", stdout.String())
			}
		})
	}
}

// Stop's error means that the probe's pod may still be running: the run keeps it as a warning.
func TestTheProbesStopErrorIsAWarning(t *testing.T) {
	w := newWorld(t)
	w.probe.stopErr = errors.New("the pod delete was refused")
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	r := w.result()
	if r.Verdict != "pass" {
		t.Errorf("verdict %q, want pass", r.Verdict)
	}
	if len(r.Warnings) != 1 {
		t.Fatalf("warnings %q, want one", r.Warnings)
	}
	for _, part := range []string{"the probe could not be stopped", "the pod delete was refused", "its pod may still be there"} {
		if !strings.Contains(r.Warnings[0], part) {
			t.Errorf("the warning %q does not hold %q", r.Warnings[0], part)
		}
	}
	if !strings.Contains(w.stdout.String(), "the pod delete was refused") {
		t.Errorf("the console does not print the warning:\n%s", w.stdout.String())
	}
	// The stop failed without a signal: the tool did not finish asking, and does not judge the probe.
	w.probeStopNotJudged(noteStopFailed)
}

// The notes of a probe entry whose stop the tool did not judge, exact (section 10).
const (
	noteNotAsked    = "the run was interrupted, so the tool did not ask the probe to stop"
	noteCutBySignal = "the run was interrupted while the tool waited for the probe to stop"
	noteStopFailed  = "the tool failed while it stopped the probe"
)

// probeStopNotJudged fails the test unless result.json's one probe entry has stopped_when_asked
// null, the counts that the probe's Counts gives, and note as its last note, and unless the
// console printed note and no "did not stop when asked".
func (w *world) probeStopNotJudged(note string) {
	w.t.Helper()
	r := w.result()
	if len(r.Probes) != 1 {
		w.t.Fatalf("probes %+v, want one", r.Probes)
	}
	p := r.Probes[0]
	if p.StoppedWhenAsked != nil {
		w.t.Errorf("stopped_when_asked is %v, want null", *p.StoppedWhenAsked)
	}
	if p.Lines != w.probe.linesRead || p.JSONLinesWithoutOK != w.probe.jsonTextRead {
		w.t.Errorf("lines %d and json_lines_without_ok %d, want the %d and %d that Counts gives",
			p.Lines, p.JSONLinesWithoutOK, w.probe.linesRead, w.probe.jsonTextRead)
	}
	if len(p.Notes) == 0 || p.Notes[len(p.Notes)-1] != note {
		w.t.Errorf("notes %q, want %q last", p.Notes, note)
	}
	if out := w.stdout.String(); !strings.Contains(out, note) || strings.Contains(out, "did not stop when asked") {
		w.t.Errorf("the console does not print the note %q, or says that the probe did not stop when asked:\n%s", note, out)
	}
}

func TestASignalLeavesTheProbeUnasked(t *testing.T) {
	w := newWorld(t)
	w.probe.linesRead, w.probe.jsonTextRead = 7, 1
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	u := w.units()
	u.Clock = &lateClock{fakeClock: w.clock, before: cancel} // the signal comes in the steady window
	code := Run(ctx, Options{
		ConfigPath: filepath.Join(w.cfg.Dir, "rollproof.yaml"), Out: w.out,
		Stdout: &w.stdout, Stderr: &w.stderr, Version: "test", Getenv: func(string) string { return "" },
	}, u)
	if code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	if window, _ := w.result().windowOf("interrupted"); window != "steady" {
		t.Errorf("interrupted in window %q, want steady", window)
	}
	if n := w.calls.count("probe-stop"); n != 0 {
		t.Errorf("the probe's Stop was called %d times, want 0", n)
	}
	if n := w.calls.count("delete"); n != 0 {
		t.Errorf("Delete called %d times, want 0: the cluster stays after a signal", n)
	}
	w.probeStopNotJudged(noteNotAsked)
}

func TestASignalDuringTheStop(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.probe.facts = probe.Facts{Lines: 3, StoppedWhenAsked: false}
	w.probe.linesRead, w.probe.jsonTextRead = 7, 1
	w.hooks["probe-stop"] = func() {
		cancel()
		w.probe.stopErr = context.Canceled // Stop gives up when its context ends
	}
	if code := w.run(ctx); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	w.probeStopNotJudged(noteCutBySignal)
}

func TestAStopThatPanicsIsTheToolsFault(t *testing.T) {
	w := newWorld(t)
	w.probe.linesRead, w.probe.jsonTextRead = 7, 1
	w.hooks["probe-stop"] = func() { panic("the probe unit broke") }
	if code := w.run(context.Background()); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	if codes := w.result().codes(); !slices.Contains(codes, "internal-error") {
		t.Errorf("reasons %q, want internal-error among them", codes)
	}
	w.probeStopNotJudged(noteStopFailed)
}

func TestASignalDuringTheProbesStart(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.probe.startWaits = true
	w.probe.linesRead, w.probe.jsonTextRead = 7, 1
	w.hooks["start"] = cancel
	if code := w.run(ctx); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	if diff := cmp.Diff([]string{"interrupted"}, w.result().codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if n := w.calls.count("probe-stop"); n != 0 {
		t.Errorf("the probe's Stop was called %d times, want 0", n)
	}
	w.probeStopNotJudged(noteNotAsked)
}

// A Start that failed other than by its context had begun its own stop, also when a signal came
// meanwhile: Stop is asked for what that stop left. When the signal cut that stop, the entry says
// so; when the stop had completed, its Facts are kept.
func TestASignalDuringAFailedStartsStop(t *testing.T) {
	for _, c := range []struct {
		name    string
		stopErr error
	}{
		{"the signal cut the stop", context.Canceled},
		{"the stop had completed", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			w.hooks["start"] = cancel
			w.probe.startErr = verdict.Condition{Code: verdict.ProbeNotStarted, Text: "no observation within limits.timeout"}
			w.probe.stopErr = c.stopErr
			w.probe.facts = probe.Facts{Lines: 3, JSONTextLines: 1, StoppedWhenAsked: true}
			w.probe.linesRead, w.probe.jsonTextRead = 7, 2
			if code := w.run(ctx); code != 2 {
				t.Errorf("exit %d, want 2", code)
			}
			if diff := cmp.Diff([]string{"interrupted"}, w.result().codes()); diff != "" {
				t.Errorf("reasons (-want +got):\n%s", diff)
			}
			if n := w.calls.count("probe-stop"); n != 1 {
				t.Errorf("the probe's Stop was called %d times, want 1", n)
			}
			if c.stopErr != nil {
				w.probeStopNotJudged(noteCutBySignal)
				return
			}
			r := w.result()
			if len(r.Probes) != 1 || r.Probes[0].StoppedWhenAsked == nil || !*r.Probes[0].StoppedWhenAsked ||
				r.Probes[0].Lines != 3 || r.Probes[0].JSONLinesWithoutOK != 1 {
				t.Errorf("probes %+v, want one with the Facts of the stop: stopped when asked, 3 lines, 1 JSON text", r.Probes)
			}
		})
	}
}

// Section 7, "When the tool fails": a command that still runs is stopped before the probe.
func TestCommandsEndBeforeTheProbeStops(t *testing.T) {
	w := newWorld(t)
	hold := make(chan struct{})
	defer close(hold)
	w.deployer.block = map[string]chan struct{}{"deploy": hold}
	w.deployer.orCtx = map[string]bool{"deploy": true}
	started := make(chan struct{})
	w.hooks["deploy"] = func() { close(started) } // the command's goroutine is inside the command
	w.watcher.before = func(name verdict.WindowName) {
		if name == verdict.Deploy {
			<-started // the deploy command waits on its block or its context
			panic("the watcher broke")
		}
	}
	w.hooks["probe-stop"] = func() {
		// The probe is stopped on a goroutine of its own: the hook reports with t.Error.
		if !w.deployer.cancelled("deploy") {
			t.Error("the probe was asked to stop while the deploy command's context had not ended")
		}
	}
	if code := w.run(context.Background()); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	r := w.result()
	if len(r.Probes) != 1 || r.Probes[0].StoppedWhenAsked == nil || !*r.Probes[0].StoppedWhenAsked {
		t.Errorf("probes %+v, want one that stopped when asked", r.Probes)
	}
}

// The probe's channel is taken before the stop begins: a panic there leaves no stop running behind
// it, and the stop is the tool's failure.
func TestEventsThatPanicsInTheStop(t *testing.T) {
	w := newWorld(t)
	w.probe.eventsPanic = true
	w.probe.linesRead, w.probe.jsonTextRead = 7, 1
	if code := w.run(context.Background()); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	if codes := w.result().codes(); !slices.Contains(codes, "internal-error") {
		t.Errorf("reasons %q, want internal-error among them", codes)
	}
	w.probeStopNotJudged(noteStopFailed)
}

// A decision that panics in the stop after a failure of the tool, and again in its handler, is a
// warning: the verdict was decided when the failure was placed.
func TestADecisionThatPanicsTwice(t *testing.T) {
	w := newWorld(t)
	armed, calls := false, 0
	w.hooks["transition-deploy"] = func() {
		armed = true
		panic("the watcher broke")
	}
	defer func(h func()) { decideHook = h }(decideHook)
	decideHook = func() {
		if !armed {
			return
		}
		calls++
		if calls == 2 || calls == 3 { // the first is toolFailed's, which returns
			panic("the verdict broke")
		}
	}
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("Run panicked: %v", p)
		}
	}()
	code := w.run(context.Background())
	if code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	r := w.result()
	found := false
	for _, x := range r.Warnings {
		found = found || strings.HasPrefix(x, "the tool failed after the verdict was decided: ")
	}
	if !found {
		t.Errorf("warnings %q, want one that begins %q", r.Warnings, "the tool failed after the verdict was decided: ")
	}
}

// Rule 3: a failure of the tool and a signal in one window are both reasons of that window, and the
// signal is no warning after the verdict.
func TestAFailureAndASignalInOneWindow(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.hooks["transition-deploy"] = func() {
		cancel()
		panic("the watcher broke")
	}
	if code := w.run(ctx); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	r := w.result()
	var inDeploy []string
	for _, x := range r.Reasons {
		if x.Window == "deploy" {
			inDeploy = append(inDeploy, x.Code)
		}
	}
	if !slices.Contains(inDeploy, "internal-error") || !slices.Contains(inDeploy, "interrupted") {
		t.Errorf("the deploy window's reasons are %q, want internal-error and interrupted", inDeploy)
	}
	if slices.Contains(r.Warnings, "interrupted after the verdict was decided") {
		t.Errorf("warnings %q: the signal was reported after the verdict too", r.Warnings)
	}
}

// count is how many of the reasons have the code.
func (r resultFile) count(code string) int {
	n := 0
	for _, x := range r.Reasons {
		if x.Code == code {
			n++
		}
	}
	return n
}

// A signal that comes once the stop after a failure of the tool has begun, and before a panic in
// that stop, is placed before the handler's decision, as the stop's own path places one.
func TestASignalBeforeAPanicInTheStopAfterAFailure(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.hooks["install-settled"] = func() { panic("the watch unit broke") }
	w.probe.eventsPanic = true
	w.probe.linesRead, w.probe.jsonTextRead = 7, 1
	w.hooks["events"] = cancel // stopAfterFailure's guard has passed; Events then panics
	if code := w.run(ctx); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	r := w.result()
	if n := r.count("interrupted"); n != 1 {
		t.Errorf("%d interrupted reasons, want 1; reasons %q", n, r.codes())
	}
	if window, _ := r.windowOf("interrupted"); window != "install" {
		t.Errorf("interrupted in window %q, want install, the last that began", window)
	}
	var faults []string
	for _, x := range r.Reasons {
		if x.Code == "internal-error" {
			faults = append(faults, x.Text)
		}
	}
	if diff := cmp.Diff([]string{"the watch unit broke", "the probe's events broke"}, faults); diff != "" {
		t.Errorf("internal-error texts (-want +got):\n%s", diff)
	}
	if slices.Contains(r.Warnings, "interrupted after the verdict was decided") {
		t.Errorf("warnings %q: the signal was reported after the verdict too", r.Warnings)
	}
	w.probeStopNotJudged(noteStopFailed)
}

// The decision that places a signal beside a failure of the tool panics: the panic is a warning,
// the run goes on to its end and writes its final result, and the verdict kept is the one decided
// at the failure. That verdict does not hold the signal, which is then reported as one after it.
func TestADecisionAfterASignalThatPanics(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	armed, calls := false, 0
	w.hooks["transition-deploy"] = func() {
		armed = true
		cancel()
		panic("the watcher broke")
	}
	defer func(h func()) { decideHook = h }(decideHook)
	decideHook = func() {
		if !armed {
			return
		}
		calls++
		if calls == 2 { // the first is toolFailed's, which returns; the second places the signal
			panic("the verdict broke")
		}
	}
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("Run panicked: %v", p)
		}
	}()
	if code := w.run(ctx); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	r := w.result()
	if !r.Final || r.Verdict != "not-verified" {
		t.Errorf("final %v, verdict %q; want a final not-verified", r.Final, r.Verdict)
	}
	if window, text := r.windowOf("internal-error"); window != "deploy" || text != "the watcher broke" {
		t.Errorf("internal-error in window %q with text %q", window, text)
	}
	want := []string{
		"the tool failed after the verdict was decided: the verdict broke",
		"interrupted after the verdict was decided",
	}
	if diff := cmp.Diff(want, r.Warnings); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
	if n := w.calls.count("end-commands"); n != 1 {
		t.Errorf("EndCommands called %d times, want 1: the run did not go on to its end", n)
	}
}

// The decision that places a signal beside a failure of the tool panics after Decide, while it
// keeps the pods of a first failure that the probe's last lines brought: that decision keeps
// nothing, so the verdict kept is the one decided at the failure, and the signal is reported once,
// as one after the verdict.
func TestADecisionThatPanicsWhileItKeepsThePods(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var armed atomic.Bool
	w.hooks["transition-deploy"] = func() {
		w.clock.Advance(2 * time.Second)
		at := w.clock.Now().Add(-time.Second).Sub(t0)
		w.probe.last = []probe.Event{failureAt(at, at)} // a failed check in the deploy window
		panic("the watcher broke")
	}
	w.hooks["probe-stop"] = func() {
		armed.Store(true)
		cancel()
	}
	w.hooks["pods-at"] = func() {
		if armed.Load() {
			panic("the watch unit broke")
		}
	}
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("Run panicked: %v", p)
		}
	}()
	if code := w.run(ctx); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	r := w.result()
	if n := r.count("interrupted"); n != 0 {
		t.Errorf("%d interrupted reasons, want none: the decision that placed the signal kept nothing; reasons %q", n, r.codes())
	}
	if n := w.calls.count("probe-stop"); n != 1 {
		t.Errorf("the probe's Stop was called %d times, want 1", n)
	}
	want := []string{
		"the tool failed after the verdict was decided: the watch unit broke",
		"interrupted after the verdict was decided",
	}
	if diff := cmp.Diff(want, r.Warnings); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
}

// Counts is read once, by the first record: a rewrite of result.json for a later warning gives
// the same counts, also when the probe's counts have moved on since.
func TestTheProbesCountsAreReadOnce(t *testing.T) {
	w := newWorld(t)
	w.probe.stopErr = errors.New("the pod delete was refused") // the stop gives no Facts to use
	w.probe.linesRead, w.probe.jsonTextRead = 7, 1
	w.cluster.deleteErr = errors.New("the engine did not answer") // a warning after the first write
	w.hooks["delete"] = func() {
		if p := w.result().Probes; len(p) != 1 || p[0].Lines != 7 || p[0].JSONLinesWithoutOK != 1 {
			t.Errorf("the first final result.json has probes %+v, want 7 lines and 1", p)
		}
		w.probe.linesRead, w.probe.jsonTextRead = 99, 9
	}
	if code := w.run(context.Background()); code != 0 {
		t.Errorf("exit %d, want 0", code)
	}
	r := w.result()
	if !slices.Contains(r.Warnings, "the cluster was not deleted: the engine did not answer") {
		t.Fatalf("warnings %q: result.json was not written again", r.Warnings)
	}
	if p := r.Probes; len(p) != 1 || p[0].Lines != 7 || p[0].JSONLinesWithoutOK != 1 {
		t.Errorf("the rewritten result.json has probes %+v, want the first counts, 7 lines and 1", p)
	}
}

// A signal already placed as a reason is not placed again when a failure of the tool follows it.
func TestASignalPlacedBeforeAToolFailureIsPlacedOnce(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer func(h func(probe.Event)) { eventHook = h }(eventHook)
	eventHook = func(probe.Event) {
		if ctx.Err() != nil {
			panic("the timeline broke") // the reader fails on the first line after the signal
		}
	}
	u := w.units()
	u.Clock = &lateClock{fakeClock: w.clock, before: func() {
		cancel() // the signal comes in the steady window
		w.probe.send(passes(1, 1)[0])
	}}
	code := Run(ctx, Options{
		ConfigPath: filepath.Join(w.cfg.Dir, "rollproof.yaml"), Out: w.out,
		Stdout: &w.stdout, Stderr: &w.stderr, Version: "test", Getenv: func(string) string { return "" },
	}, u)
	if code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	r := w.result()
	if n := r.count("interrupted"); n != 1 {
		t.Errorf("%d interrupted reasons, want 1; reasons %q", n, r.codes())
	}
	if window, text := r.windowOf("internal-error"); window != "steady" || text != "the timeline broke" {
		t.Errorf("internal-error in window %q with text %q", window, text)
	}
}

// The run reads the probe's events from before the probe starts (section 5). Start sends 5,000
// observations and the scripted ones on a channel with no buffer, so it returns only while a
// reader takes them.
func TestTheReaderStartsWithTheProbe(t *testing.T) {
	w := newWorld(t)
	w.probe.unbuffered = true
	first := w.clock.Now()
	var early []probe.Event
	for i := range 5000 { // one check every 2 ms for the probe's first 10 s
		at := first.Add(time.Duration(i) * 2 * time.Millisecond)
		early = append(early, probe.Event{Obs: &verdict.Observation{Written: at, T: at, OK: true, N: 1, Ms: 30, HasMs: true, Lag: 2, HasLag: true}})
	}
	w.probe.events = append(early, w.probe.events...)
	done := make(chan int, 1)
	go func() { done <- w.run(context.Background()) }()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Start is waiting for a reader of the probe's events: the run must read them from the moment the probe starts")
	}
	checks := 0
	for _, x := range w.result().Windows {
		checks += x.Checks
	}
	if checks != 14000 { // 200 a second for the 70 s of the three windows; the 5,000 early ones fall in the install window
		t.Errorf("the windows hold %d checks, want 14000: none may be lost", checks)
	}
	if in := w.result().Install; in == nil || in.Checks != 8000 {
		t.Errorf("install %+v, want 8000 checks: the 5000 early ones and the 3000 of the install window", in)
	}
}

// result.json's install at each ending of a run (section 12).
func TestTheInstallRecordAtEachEnding(t *testing.T) {
	first, ready := t0.Add(-15*time.Second), t0.Add(-21*time.Second)
	t.Run("before the install was ready", func(t *testing.T) {
		w := newWorld(t)
		w.watcher.installErr = verdict.Condition{Code: verdict.InstallFailed, Text: "the install was not ready within limits.timeout"}
		w.run(context.Background())
		if r := w.result(); r.Install != nil || len(r.Probes) != 0 {
			t.Errorf("install %+v and %d probes; want neither", r.Install, len(r.Probes))
		}
	})
	t.Run("before the probe's first observation", func(t *testing.T) {
		w := newWorld(t)
		w.probe.startErr = verdict.Condition{Code: verdict.ProbeNotStarted, Text: "no observation within limits.timeout"}
		w.probe.facts = probe.Facts{Lines: 12, JSONTextLines: 12, StoppedWhenAsked: true}
		w.run(context.Background())
		r := w.result()
		if r.Install == nil || !r.Install.Ready.Equal(ready) || r.Install.FirstObservation != nil || r.Install.Settled != nil || r.Install.Checks != 0 {
			t.Errorf("install %+v; want ready at %v, no first observation, no settling and no counts", r.Install, ready)
		}
		if len(r.Probes) != 1 || r.Probes[0].Lines != 12 {
			t.Errorf("probes %+v; want the probe that was started, with its 12 lines", r.Probes)
		}
	})
	t.Run("before the install had settled", func(t *testing.T) {
		w := newWorld(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		w.hooks["install-settled"] = func() {
			w.clock.Advance(4 * time.Second)
			cancel()
		}
		w.run(ctx)
		in := w.result().Install
		if in == nil || in.FirstObservation == nil || !in.FirstObservation.Equal(first) || in.Settled != nil || in.Checks != 800 {
			t.Errorf("install %+v; want the first observation at %v, no settling, and the 800 checks of 4 s", in, first)
		}
	})
	t.Run("after the install had settled", func(t *testing.T) {
		w := newWorld(t)
		w.probe.events = append(w.probe.events, failureAt(-14900*time.Millisecond, -14900*time.Millisecond))
		if code := w.run(context.Background()); code != 0 {
			t.Fatalf("exit %d, want 0: a failed check in the install window decides nothing", code)
		}
		r := w.result()
		in := r.Install
		if in == nil || in.Settled == nil || !in.Settled.Equal(t0) || in.Checks != 3001 || in.Failed != 1 ||
			in.LastFailure == nil || !in.LastFailure.Equal(t0.Add(-14900*time.Millisecond)) {
			t.Errorf("install %+v; want settled at %v, 3001 checks, 1 failed, the last 14.9 s before", in, t0)
		}
		if r.Windows[0].Start == nil || !r.Windows[0].Start.Equal(*in.Settled) {
			t.Errorf("the steady window starts at %v, want the moment the install had settled", r.Windows[0].Start)
		}
	})
}

// Rule 9: a fault of the probe before its first observation makes the run not verified, also when
// the probe then never starts. Both reasons are listed, and neither has a window.
func TestFaultsBeforeAFailedStartAreReasons(t *testing.T) {
	w := newWorld(t)
	w.probe.events = []probe.Event{{Fault: &verdict.Condition{
		Code: verdict.ProbeLineInvalid,
		Text: "the line is not one JSON object", At: w.clock.Now(),
	}}}
	w.probe.startErr = verdict.Condition{Code: verdict.ProbeNotStarted, Text: "no observation within limits.timeout"}
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"probe-not-started", "probe-line-invalid"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	for _, x := range r.Reasons {
		if x.Window != "" {
			t.Errorf("%s has the window %q, want none", x.Code, x.Window)
		}
	}
	if r.decided() != "probe-not-started" {
		t.Errorf("decided by %q, want probe-not-started", r.decided())
	}
	if n := w.calls.count("probe-stop"); n != 1 {
		t.Errorf("the probe's Stop was called %d times after a failed start, want 1", n)
	}
}

// A start that failed leaves the probe to be stopped; when that stop also fails, the run keeps it
// as a warning, as it does for any stop error (section 6).
func TestAFailedStartWhoseStopFailedWarns(t *testing.T) {
	w := newWorld(t)
	w.probe.startErr = verdict.Condition{Code: verdict.ProbeNotStarted, Text: "no observation within limits.timeout"}
	w.probe.stopErr = errors.New("the pod delete was refused")
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if len(r.Warnings) != 1 {
		t.Fatalf("warnings %q, want the stop's one", r.Warnings)
	}
	for _, part := range []string{"the probe could not be stopped", "the pod delete was refused", "its pod may still be there"} {
		if !strings.Contains(r.Warnings[0], part) {
			t.Errorf("the warning %q does not hold %q", r.Warnings[0], part)
		}
	}
	if n := w.calls.count("probe-stop"); n != 1 {
		t.Errorf("the probe's Stop was called %d times after a failed start, want 1", n)
	}
	w.probeStopNotJudged(noteStopFailed)
}

// A Start that panicked before its log was followed gives an error at Stop: the tool did not
// finish asking, so the probe's stop is not judged and its pod may still be there.
func TestAStartThatPanicsWhoseStopGivesAnError(t *testing.T) {
	w := newWorld(t)
	w.hooks["start"] = func() { panic("the probe unit broke") }
	w.probe.stopErr = errors.New("the probe's start failed before its log was followed")
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if codes := r.codes(); !slices.Contains(codes, "internal-error") {
		t.Errorf("reasons %q, want internal-error among them", codes)
	}
	if len(r.Warnings) != 1 || !strings.Contains(r.Warnings[0], "its pod may still be there") {
		t.Errorf("warnings %q, want the stop's one", r.Warnings)
	}
	w.probeStopNotJudged(noteStopFailed)
}

// lateClock is the fake clock except that it runs before once, ahead of the run's first wait,
// which is the steady window's.
type lateClock struct {
	*fakeClock
	before func()
	once   sync.Once
}

func (c *lateClock) After(d time.Duration) <-chan time.Time {
	c.once.Do(c.before)
	return c.fakeClock.After(d)
}

// when reports whether a mark's time is there and is want.
func when(got *time.Time, want time.Time) bool { return got != nil && got.Equal(want) }

// The install window runs from the first observation until the install has settled, the steady
// window begins there, and result.json's windows do not list it (sections 4 and 10).
func TestTheSteadyWindowBeginsWhenTheInstallHasSettled(t *testing.T) {
	w := newWorld(t)
	w.watcher.late = 3 * time.Second // the tool looks 3 s after the install settled
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	marks := w.windowMarks()
	if len(marks) != 4 || marks[0].Name != "install" || marks[1].Name != "steady" {
		t.Fatalf("marks %+v, want install, steady, deploy, rollback", marks)
	}
	if !when(marks[0].Start, t0.Add(-15*time.Second)) || !when(marks[0].End, t0) {
		t.Errorf("the install window is [%v, %v), want [%v, %v)", marks[0].Start, marks[0].End, t0.Add(-15*time.Second), t0)
	}
	if !when(marks[1].Start, t0) || !when(marks[1].End, t0.Add(10*time.Second)) {
		t.Errorf("the steady window is [%v, %v), want [%v, %v)", marks[1].Start, marks[1].End, t0, t0.Add(10*time.Second))
	}
	if !when(marks[2].Start, t0.Add(10*time.Second)) {
		t.Errorf("the deploy's window starts at %v, want the steady window's end, %v", marks[2].Start, t0.Add(10*time.Second))
	}
	r := w.result()
	if diff := cmp.Diff([]string{"pass", "pass", "pass"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	if r.Windows[0].Name != "steady" || r.Windows[0].Start == nil || !r.Windows[0].Start.Equal(t0) {
		t.Errorf("result.json's first window is %+v, want steady from %v", r.Windows[0], t0)
	}
}

func TestAFailedCheckInTheInstallWindowDecidesNothing(t *testing.T) {
	w := newWorld(t)
	w.probe.events = append(w.probe.events, failureAt(-10*time.Second, -10*time.Second))
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	if r := w.result(); len(r.Reasons) != 0 {
		t.Errorf("reasons %v, want none", r.codes())
	}
}

// Rule 4, and Review Focus 4: a run that ends in the install window stops the probe, deletes the
// cluster and writes a final result.
func TestTheInstallWindowNotVerified(t *testing.T) {
	first := t0.Add(-15 * time.Second)
	failed := verdict.Condition{Code: verdict.InstallFailed, Text: "the install was not ready when limits.timeout passed"}
	agent := verdict.Condition{
		Code: verdict.WorkloadUnsupported, At: t0.Add(-6 * time.Second),
		Text: "daemonset/agent updates with OnDelete; the tool judges only a workload that updates by rolling",
	}
	settling := func(s watch.Settling) func(*world) {
		return func(w *world) { w.watcher.settle = func(time.Time) watch.Settling { return s } }
	}
	for _, row := range []struct {
		name         string
		script       func(w *world)
		code, window string
		end          time.Time // the install window's end in windows.json
	}{
		{"the probe exits", func(w *world) {
			w.probe.events = append(w.probe.events, probe.Event{Fault: &verdict.Condition{
				Code: verdict.ProbeExited,
				Text: "the probe exited with exit code 1 (Error)", At: t0.Add(-5 * time.Second),
			}})
		}, "probe-exited", "install", t0},
		{"the probe is silent and then writes again", func(w *world) {
			w.probe.events = append(passes(-15, -12), passes(-5, 70)...)
		}, "probe-silent", "install", t0},
		{
			"the install fails while it settles",
			settling(watch.Settling{First: first, Ended: t0.Add(25 * time.Second), InWindow: []verdict.Condition{failed}}),
			"install-failed", "install", t0.Add(25 * time.Second),
		},
		{
			"a workload the tool cannot judge appears",
			settling(watch.Settling{First: first, Settled: t0, Ended: t0, InWindow: []verdict.Condition{agent}}),
			"workload-unsupported", "install", t0,
		},
		{
			"the install had failed before the first observation",
			settling(watch.Settling{First: first, Ended: first, Before: []verdict.Condition{failed}}),
			"install-failed", "", first,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			w := newWorld(t)
			row.script(w)
			if code := w.run(context.Background()); code != 2 {
				t.Fatalf("exit %d, want 2\n%s", code, w.stdout.String())
			}
			r := w.result()
			if !r.Final || r.Verdict != "not-verified" {
				t.Errorf("final %v, verdict %q; want a final not-verified", r.Final, r.Verdict)
			}
			if diff := cmp.Diff([]string{row.code}, r.codes()); diff != "" {
				t.Errorf("reasons (-want +got):\n%s", diff)
			}
			if window, _ := r.windowOf(row.code); window != row.window {
				t.Errorf("%s in window %q, want %q", row.code, window, row.window)
			}
			if marks := w.windowMarks(); len(marks) < 2 || !when(marks[0].End, row.end) || marks[1].Start != nil {
				t.Errorf("marks %+v; want the install window to end at %v, and no steady window", marks, row.end)
			}
			if diff := cmp.Diff([]string{"not-run", "not-run", "not-run"}, r.results()); diff != "" {
				t.Errorf("window results (-want +got):\n%s", diff)
			}
			for name, want := range map[string]int{"deploy": 0, "probe-stop": 1, "delete": 1} {
				if n := w.calls.count(name); n != want {
					t.Errorf("%s was called %d times, want %d", name, n, want)
				}
			}
		})
	}
}

func TestSignalInTheInstallWindow(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.hooks["install-settled"] = func() {
		w.clock.Advance(4 * time.Second)
		cancel()
	}
	if code := w.run(ctx); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if window, _ := r.windowOf("interrupted"); window != "install" || !r.Final {
		t.Errorf("interrupted in window %q, final %v; want install and final", window, r.Final)
	}
	if marks := w.windowMarks(); marks[0].End == nil || !marks[0].End.Equal(t0.Add(-11*time.Second)) || marks[1].Start != nil {
		t.Errorf("marks %+v; want the install window cut at the signal and no steady window", marks)
	}
}

func TestAToolFailureInTheInstallWindow(t *testing.T) {
	w := newWorld(t)
	w.hooks["install-settled"] = func() { panic("the watch unit broke") }
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if window, text := w.result().windowOf("internal-error"); window != "install" || text != "the watch unit broke" {
		t.Errorf("internal-error in window %q with text %q", window, text)
	}
	w.probeWasStopped()
}

func TestASettlingWithNoResultIsTheToolsFailure(t *testing.T) {
	w := newWorld(t)
	w.watcher.settle = func(first time.Time) watch.Settling {
		return watch.Settling{First: first, Ended: first.Add(time.Second)}
	}
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if window, text := w.result().windowOf("internal-error"); window != "install" || text != "the install neither settled nor failed" {
		t.Errorf("internal-error in window %q with text %q", window, text)
	}
	w.probeWasStopped()
}

// probeWasStopped fails the test unless the run stopped the probe once, kept the Facts its Stop
// gave in the probe's entry, and deleted the cluster (section 6, "Stop").
func (w *world) probeWasStopped() {
	w.t.Helper()
	for name, want := range map[string]int{"probe-stop": 1, "delete": 1} {
		if n := w.calls.count(name); n != want {
			w.t.Errorf("%s was called %d times, want %d", name, n, want)
		}
	}
	r := w.result()
	if len(r.Probes) != 1 || r.Probes[0].Lines != w.probe.facts.Lines {
		w.t.Errorf("probes %+v, want one whose lines are the %d that Stop gave", r.Probes, w.probe.facts.Lines)
	}
}

// A failure of the tool stops the probe, as the end of the windows does (section 6, "Stop"). When
// the failure was a panic of the event reader, nothing reads the probe's events any more, and the
// drain's lines come on a channel with no buffer: the stop must not wait for a reader.
func TestTheProbeStopsAfterTheReaderPanics(t *testing.T) {
	w := newWorld(t)
	w.probe.unbuffered = true
	w.probe.events = passes(-15, -15)
	w.probe.last = passes(-14, -10)
	defer func(h func(probe.Event)) { eventHook = h }(eventHook)
	eventHook = func(probe.Event) { panic("the timeline broke") }
	done := make(chan int, 1)
	go func() { done <- w.run(context.Background()) }()
	select {
	case code := <-done:
		if code != 2 {
			t.Fatalf("exit %d, want 2", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the run did not end: the probe's stop waits for a reader that has failed")
	}
	r := w.result()
	if window, text := r.windowOf("internal-error"); window != "install" || text != "the timeline broke" {
		t.Errorf("internal-error in window %q with text %q", window, text)
	}
	w.probeWasStopped()
}

// A panic or a signal while the probe stops after a failure of the tool: the panic is one more
// internal-error and the first stays, and a signal is placed as stopProbe places one.
func TestWhileTheProbeStopsAfterAToolFailure(t *testing.T) {
	t.Run("a panic", func(t *testing.T) {
		w := newWorld(t)
		w.hooks["install-settled"] = func() { panic("the watch unit broke") }
		w.hooks["probe-stop"] = func() { panic("the probe unit broke") }
		if code := w.run(context.Background()); code != 2 {
			t.Errorf("exit %d, want 2", code)
		}
		r := w.result()
		var texts []string
		for _, x := range r.Reasons {
			texts = append(texts, x.Code+" in "+x.Window+": "+x.Text)
		}
		want := []string{"internal-error in install: the watch unit broke", "internal-error in install: the probe unit broke"}
		if diff := cmp.Diff(want, texts); diff != "" {
			t.Errorf("reasons (-want +got):\n%s", diff)
		}
		for name, want := range map[string]int{"probe-stop": 1, "delete": 1} {
			if n := w.calls.count(name); n != want {
				t.Errorf("%s was called %d times, want %d", name, n, want)
			}
		}
	})
	t.Run("a signal", func(t *testing.T) {
		w := newWorld(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		w.hooks["install-settled"] = func() { panic("the watch unit broke") }
		w.hooks["probe-stop"] = cancel
		if code := w.run(ctx); code != 2 {
			t.Errorf("exit %d, want 2", code)
		}
		r := w.result()
		if diff := cmp.Diff([]string{"interrupted", "internal-error"}, r.codes()); diff != "" {
			t.Errorf("reasons (-want +got):\n%s", diff)
		}
		if window, _ := r.windowOf("interrupted"); window != "install" {
			t.Errorf("interrupted in window %q, want install", window)
		}
		for name, want := range map[string]int{"probe-stop": 1, "delete": 0} {
			if n := w.calls.count(name); n != want {
				t.Errorf("%s was called %d times, want %d", name, n, want)
			}
		}
		if len(r.Probes) != 1 || r.Probes[0].Lines != w.probe.facts.Lines {
			t.Errorf("probes %+v, want one whose lines are the %d that Stop gave", r.Probes, w.probe.facts.Lines)
		}
	})
}

// Rule 8: a condition of the install window that the tool learns of only after the steady window
// began is placed late. The steady window runs to its end, and the run stops there.
func TestAnInstallWindowJudgedLate(t *testing.T) {
	installWindowJudgedLate(t, false)
}

// The same, for a failed check's bad line: it stays in the install window, which holds its time,
// and does not move to the steady window, the last that began.
func TestAFailedChecksInstallWindowLineJudgedLateStaysInstall(t *testing.T) {
	installWindowJudgedLate(t, true)
}

// installWindowJudgedLate runs TestAnInstallWindowJudgedLate's case, with the late line a failed
// check's line when failedCheck is true.
func installWindowJudgedLate(t *testing.T, failedCheck bool) {
	t.Helper()
	w := newWorld(t)
	u := w.units()
	u.Clock = &lateClock{fakeClock: w.clock, before: func() {
		w.probe.send(probe.Event{Fault: &verdict.Condition{
			Code: verdict.ProbeLineInvalid,
			Text: "the line is not one JSON object", At: t0.Add(-5 * time.Second),
		}, FailedCheck: failedCheck})
	}}
	code := Run(context.Background(), Options{
		ConfigPath: filepath.Join(w.cfg.Dir, "rollproof.yaml"), Out: w.out,
		Stdout: &w.stdout, Stderr: &w.stderr, Version: "test", Getenv: func(string) string { return "" },
	}, u)
	if code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	r := w.result()
	if window, _ := r.windowOf("probe-line-invalid"); window != "install" {
		t.Errorf("probe-line-invalid in window %q, want install", window)
	}
	if diff := cmp.Diff([]string{"not-judged", "not-run", "not-run"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	if end := r.Windows[0].End; end == nil || !end.Equal(t0.Add(10*time.Second)) {
		t.Errorf("the steady window ended at %v, want its whole length, %v", end, t0.Add(10*time.Second))
	}
	if n := w.calls.count("deploy"); n != 0 {
		t.Errorf("deploy was called %d times, want 0", n)
	}
}

// restartWorld is a world whose deployer gives a restart alone, as a Helm driver with no previous
// release does, and whose restart replaces both pods of deployment/orders.
func restartWorld(t *testing.T) *world {
	t.Helper()
	w := newWorld(t)
	w.deployer.transitions = []verdict.WindowName{verdict.Restart}
	w.watcher.restart = watch.Restart{Accepted: true}
	w.watcher.transitions[verdict.Restart] = w.watcher.transitions[verdict.Deploy]
	return w
}

// after gives the calls that follow the first call named name.
func after(calls []string, name string) []string {
	i := slices.Index(calls, name)
	if i < 0 {
		return nil
	}
	return calls[i+1:]
}

// A restart's window runs the watcher's restart in place of a command and then waits for the
// transition as for any other; its record says that the API server took the change, and a pass
// says that only a restart was tested.
func TestRestartTransition(t *testing.T) {
	w := restartWorld(t)
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	got := after(w.calls.list(), "install-settled")
	if len(got) < 3 || !slices.Equal(got[:3], []string{"restart", "transition-restart", "probe-stop"}) {
		t.Errorf("the calls after install-settled are %q, want restart, transition-restart, probe-stop first", got)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"pass", "pass"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	if len(r.Windows) != 2 || r.Windows[0].Name != "steady" || r.Windows[1].Name != "restart" {
		t.Errorf("windows %+v, want steady and restart", r.Windows)
	}
	if len(r.Transitions) != 1 || r.Transitions[0].Command != nil || r.Transitions[0].Restart == nil ||
		*r.Transitions[0].Restart != "accepted" {
		t.Errorf("transitions %+v, want one with command null and restart accepted", r.Transitions)
	}
	const line = "\n  a deploy to another release and a rollback, because only a restart was tested\n"
	if !strings.Contains(w.stdout.String(), line) {
		t.Errorf("stdout has no %q:\n%s", line, w.stdout.String())
	}
}

// A restart that the API server refused makes its window not verified as restart-failed, with the
// workload and the server's text, and never as a transition that replaced no pod.
func TestRestartStopsAtARefusal(t *testing.T) {
	w := restartWorld(t)
	w.watcher.restart = watch.Restart{
		Accepted: false, Workload: "statefulset/db",
		Text: `admission webhook "deny" denied the request`,
	}
	w.watcher.transitions[verdict.Restart] = watch.Transition{}
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2\n%s", code, w.stdout.String())
	}
	r := w.result()
	if diff := cmp.Diff([]string{"restart-failed"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	const want = `the API server refused the restart of statefulset/db: admission webhook "deny" denied the request`
	if window, text := r.windowOf("restart-failed"); window != "restart" || text != want {
		t.Errorf("restart-failed in window %q with text %q, want restart with %q", window, text, want)
	}
	if len(r.Transitions) != 1 || r.Transitions[0].Restart == nil || *r.Transitions[0].Restart != "refused" {
		t.Errorf("transitions %+v, want one with restart refused", r.Transitions)
	}
}

// In a restart-only run the install installs the candidate, and the install's texts name it
// (section 4, "A run with no previous release"); a run with a previous release keeps the texts as
// they are.
func TestRestartOnlyInstallNamesTheCandidate(t *testing.T) {
	restartOnly := []verdict.WindowName{verdict.Restart}
	both := []verdict.WindowName{verdict.Deploy, verdict.Rollback}
	settleWith := func(text string) func(w *world) {
		return func(w *world) {
			w.watcher.settle = func(first time.Time) watch.Settling {
				return watch.Settling{
					First: first, Ended: first.Add(5 * time.Second),
					InWindow: []verdict.Condition{{Code: verdict.InstallFailed, At: first.Add(5 * time.Second), Text: text}},
				}
			}
		}
	}
	settleBefore := func(text string) func(w *world) {
		return func(w *world) {
			w.watcher.settle = func(first time.Time) watch.Settling {
				return watch.Settling{
					First: first, Ended: first.Add(5 * time.Second),
					Before: []verdict.Condition{{Code: verdict.InstallFailed, Text: text}},
				}
			}
		}
	}
	const (
		within  = "the install was not ready within limits.timeout\ndeployment/orders: 0 of 2 ready"
		passed  = "the install was not ready when limits.timeout passed\npod orders-1 was deleted"
		stopped = "the install stopped being ready after limits.timeout, while it still settled\npod orders-1 was deleted"
	)
	for _, row := range []struct {
		name        string
		transitions []verdict.WindowName
		fault       func(w *world)
		window      string
		text        string
		detail      []string
	}{
		{"the install exits non-zero, restart only", restartOnly, func(w *world) {
			w.deployer.results["install"] = deploy.Result{Ending: deploy.ExitedNonZero, ExitCode: 1}
		}, "", "the install of the candidate exited with code 1", nil},
		{"the install exits non-zero, with a previous release", both, func(w *world) {
			w.deployer.results["install"] = deploy.Result{Ending: deploy.ExitedNonZero, ExitCode: 1}
		}, "", "the install command exited with code 1", nil},
		{"not ready within the limit, restart only", restartOnly, func(w *world) {
			w.watcher.installErr = verdict.Condition{Code: verdict.InstallFailed, Text: within}
		}, "", "the install of the candidate was not ready within limits.timeout", []string{"deployment/orders: 0 of 2 ready"}},
		{"not ready within the limit, with a previous release", both, func(w *world) {
			w.watcher.installErr = verdict.Condition{Code: verdict.InstallFailed, Text: within}
		}, "", "the install was not ready within limits.timeout", []string{"deployment/orders: 0 of 2 ready"}},
		{
			"not ready when the limit passed, restart only", restartOnly, settleWith(passed),
			"install", "the install of the candidate was not ready when limits.timeout passed",
			[]string{"pod orders-1 was deleted"},
		},
		{
			"not ready when the limit passed, with a previous release", both, settleWith(passed),
			"install", "the install was not ready when limits.timeout passed",
			[]string{"pod orders-1 was deleted"},
		},
		{
			"stopped being ready, restart only", restartOnly, settleWith(stopped),
			"install", "the install of the candidate stopped being ready after limits.timeout, while it still settled",
			[]string{"pod orders-1 was deleted"},
		},
		{
			"stopped being ready, with a previous release", both, settleWith(stopped),
			"install", "the install stopped being ready after limits.timeout, while it still settled",
			[]string{"pod orders-1 was deleted"},
		},
		{
			"stopped being ready before the install window, restart only", restartOnly, settleBefore(stopped),
			"", "the install of the candidate stopped being ready after limits.timeout, while it still settled",
			[]string{"pod orders-1 was deleted"},
		},
		{
			"stopped being ready before the install window, with a previous release", both, settleBefore(stopped),
			"", "the install stopped being ready after limits.timeout, while it still settled",
			[]string{"pod orders-1 was deleted"},
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			w := newWorld(t)
			w.deployer.transitions = row.transitions
			row.fault(w)
			if code := w.run(context.Background()); code != 2 {
				t.Fatalf("exit %d, want 2\n%s", code, w.stdout.String())
			}
			r := w.result()
			if diff := cmp.Diff([]string{"install-failed"}, r.codes()); diff != "" {
				t.Errorf("reasons (-want +got):\n%s", diff)
			}
			if window, text := r.windowOf("install-failed"); window != row.window || text != row.text {
				t.Errorf("install-failed in window %q with text %q, want %q with %q", window, text, row.window, row.text)
			}
			if diff := cmp.Diff(row.detail, r.detailOf("install-failed"), cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("detail (-want +got):\n%s", diff)
			}
		})
	}
}

// A panic in the restart is the tool's failure, caught as a command's is and placed in the
// restart's window.
func TestRestartPanics(t *testing.T) {
	w := restartWorld(t)
	w.watcher.restartPanics = true
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2\n%s", code, w.stdout.String())
	}
	r := w.result()
	if !slices.Contains(r.codes(), "internal-error") {
		t.Fatalf("reasons %q, want internal-error", r.codes())
	}
	if window, text := r.windowOf("internal-error"); window != "restart" || !strings.Contains(text, "the restart broke") {
		t.Errorf("internal-error in window %q with text %q, want restart with the panic's text", window, text)
	}
}

// A transition whose name the run cannot start is the tool's failure, and is never run as a
// deploy.
func TestUnknownTransition(t *testing.T) {
	w := newWorld(t)
	w.deployer.transitions = []verdict.WindowName{"upgrade"}
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2\n%s", code, w.stdout.String())
	}
	r := w.result()
	if diff := cmp.Diff([]string{"internal-error"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if _, text := r.windowOf("internal-error"); text != "the tool cannot start a upgrade transition" {
		t.Errorf("internal-error with text %q", text)
	}
	for _, name := range []string{"deploy", "rollback", "restart"} {
		if n := w.calls.count(name); n != 0 {
			t.Errorf("%s called %d times, want 0", name, n)
		}
	}
}

// A run with a deploy and no rollback runs the deploy alone, and its pass says what that leaves
// out.
func TestDeployWithoutRollback(t *testing.T) {
	w := newWorld(t)
	w.deployer.transitions = []verdict.WindowName{verdict.Deploy}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	if n := w.calls.count("rollback"); n != 0 {
		t.Errorf("rollback called %d times, want 0", n)
	}
	r := w.result()
	if diff := cmp.Diff([]string{"pass", "pass"}, r.results()); diff != "" {
		t.Errorf("window results (-want +got):\n%s", diff)
	}
	const line = "the candidate's shutdown and the installed release's start-up, because the run has no rollback"
	if !strings.Contains(w.stdout.String(), line) {
		t.Errorf("stdout has no %q:\n%s", line, w.stdout.String())
	}
}

// A restart that limits.timeout cut, and no signal, is a stall told once with the watcher's own,
// never a refusal: its record's restart is null.
func TestRestartStoppedAtTheLimit(t *testing.T) {
	w := restartWorld(t)
	w.cfg.Limits.Timeout = 50 * time.Millisecond
	w.watcher.restartWaits = true
	w.watcher.transitions[verdict.Restart] = watch.Transition{Stalled: true}
	done := make(chan int, 1)
	go func() { done <- w.run(context.Background()) }()
	var code int
	select {
	case code = <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the run still waits for a restart that limits.timeout should have stopped")
	}
	if code != 1 {
		t.Fatalf("exit %d, want 1 (a stall is a fail)\n%s", code, w.stdout.String())
	}
	r := w.result()
	if diff := cmp.Diff([]string{"transition-stalled"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if window, text := r.windowOf("transition-stalled"); window != "restart" ||
		!strings.Contains(text, "the restart was still running at limits.timeout") {
		t.Errorf("transition-stalled in window %q with text %q", window, text)
	}
	if len(r.Transitions) != 1 || r.Transitions[0].Restart != nil {
		t.Errorf("transitions %+v, want one with restart null", r.Transitions)
	}
}

// A restart that a signal cut short is interrupted and never reaches the restart's own judgement:
// no refusal is told and its record's restart is null.
func TestRestartInterrupted(t *testing.T) {
	w := restartWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.watcher.restart = watch.Restart{Accepted: false, Text: "context canceled"}
	w.hooks["restart"] = cancel
	if code := w.run(ctx); code != 2 {
		t.Fatalf("exit %d, want 2\n%s", code, w.stdout.String())
	}
	r := w.result()
	if diff := cmp.Diff([]string{"interrupted"}, r.codes()); diff != "" {
		t.Errorf("reasons (-want +got):\n%s", diff)
	}
	if len(r.Transitions) != 1 || r.Transitions[0].Restart != nil {
		t.Errorf("transitions %+v, want one with restart null", r.Transitions)
	}
	raw, err := os.ReadFile(filepath.Join(w.out, "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	for where, text := range map[string]string{"stdout": w.stdout.String(), "result.json": string(raw)} {
		if strings.Contains(text, "refused the restart of") {
			t.Errorf("%s tells of a refusal:\n%s", where, text)
		}
	}
}

// formsOf gives every form of a password that a run must never write (decision 2), each as it
// stands between its quotes, by the name of the form: plain, the base64 of USER:PASSWORD padded
// and not, its JSON spelling with HTML escaping (json.Marshal's) and without, and its Go spelling
// (strconv.Quote's). Each is computed here, never typed.
func formsOf(t *testing.T, user, pw string) map[string]string {
	t.Helper()
	unquote := func(s string) string { return s[1 : len(s)-1] }
	marshalled, err := json.Marshal(pw)
	if err != nil {
		t.Fatal(err)
	}
	var plainJSON bytes.Buffer
	e := json.NewEncoder(&plainJSON)
	e.SetEscapeHTML(false)
	if err := e.Encode(pw); err != nil {
		t.Fatal(err)
	}
	userPass := []byte(user + ":" + pw)
	return map[string]string{
		"plain":                  pw,
		"base64, padded":         base64.StdEncoding.EncodeToString(userPass),
		"base64, not padded":     base64.RawStdEncoding.EncodeToString(userPass),
		"JSON, HTML-escaped":     unquote(string(marshalled)),
		"JSON, not HTML-escaped": unquote(strings.TrimSuffix(plainJSON.String(), "\n")),
		"Go":                     unquote(strconv.Quote(pw)),
	}
}

// Every password of registries is masked, in each of its forms, in every file of the results
// folder, on the console, on standard error and in GitHub's two files. It is planted in every input: each evidence
// writer of step 4, a command's argument line and output, a pod's log split across two writes,
// the probe's raw lines, the events and a warning (section 12, "Masking"; decisions 2 and 3).
func TestPasswordsAreMaskedEverywhere(t *testing.T) {
	const pw1, pw2 = "s3cret-pass", "pa\"ss<&"
	w := newWorld(t)
	w.cfg.Registries = []config.Registry{
		{Host: "registry.example", Username: "ci", Password: pw1},
		{Host: "docker.io", Username: "ci2", Password: pw2},
	}
	probePod, err := json.Marshal(map[string]string{"message": pw2})
	if err != nil {
		t.Fatal(err)
	}
	// Each name of step 4's evidence writers, and what is written to it, write by write.
	planted := []struct {
		name   string
		writes []string
	}{
		{"kind/rollproof-test-control-plane/containerd.log", []string{"pulling with " + pw1 + "\n"}},
		{"registry.log", []string{"auth " + base64.StdEncoding.EncodeToString([]byte("ci:"+pw1)) + "\n"}},
		{"commands/setup", []string{"sh -c " + strconv.Quote("echo "+pw2) + "\n", pw1 + "\n"}},
		{"pods/orders-1/orders.log", []string{"logged in with " + pw1[:4], pw1[4:] + "\n"}},
		{"pods/orders-1/orders.previous.log", []string{"logged in with " + pw2 + "\n"}},
		{"probe-pod.json", []string{string(probePod)}},
		{"probe-pod/istio-proxy.log", []string{"auth " + base64.RawStdEncoding.EncodeToString([]byte("ci2:"+pw2)) + "\n"}},
	}
	w.hooks["create"] = func() {
		for _, p := range planted {
			f, err := w.evidence(p.name)
			if err != nil {
				t.Errorf("evidence %s: %v", p.name, err)
				continue
			}
			for _, s := range p.writes {
				if _, err := io.WriteString(f, s); err != nil {
					t.Errorf("writing %s: %v", p.name, err)
				}
			}
			if err := f.Close(); err != nil {
				t.Errorf("closing %s: %v", p.name, err)
			}
		}
	}
	w.cluster.rawText = "line " + pw1 + "\n"
	w.watcher.events = "event " + pw2 + "\n"
	w.cluster.deleteErr = errors.New("the engine said " + pw1)
	output, summary := w.gitHubFiles(t)
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}

	forms := map[string]string{}
	for name, f := range formsOf(t, "ci", pw1) {
		forms["pw1's "+name] = f
	}
	for name, f := range formsOf(t, "ci2", pw2) {
		forms["pw2's "+name] = f
	}
	texts := map[string]string{
		"stdout": w.stdout.String(), "stderr": w.stderr.String(),
		"GITHUB_OUTPUT": readFile(t, output), "GITHUB_STEP_SUMMARY": readFile(t, summary),
	}
	err = filepath.WalkDir(w.out, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(w.out, path)
		if err != nil {
			return err
		}
		texts[rel] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for where, text := range texts {
		for name, form := range forms {
			if strings.Contains(text, form) {
				t.Errorf("%s holds %s", where, name)
			}
		}
	}

	r := w.result()
	if r.Verdict != "pass" {
		t.Errorf("verdict %q, want pass", r.Verdict)
	}
	if diff := cmp.Diff([]string{"the cluster was not deleted: the engine said ***"}, r.Warnings); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
	if !strings.Contains(texts["GITHUB_STEP_SUMMARY"], "warning: the cluster was not deleted: the engine said ***") {
		t.Errorf("the summary does not hold the masked warning:\n%s", texts["GITHUB_STEP_SUMMARY"])
	}
	names := []string{"probe.log", "events.txt"}
	for _, p := range planted {
		names = append(names, p.name)
	}
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(w.out, "evidence", name))
		if err != nil {
			t.Error(err)
			continue
		}
		if !strings.Contains(string(b), mask.Replacement) {
			t.Errorf("the evidence %s holds no %s:\n%s", name, mask.Replacement, b)
		}
	}
}

// The masker is set as soon as the configuration has loaded, before the runner's check: a
// password in the text of a check that failed is masked in result.json and on the console.
func TestTheMaskerComesRightAfterLoad(t *testing.T) {
	w := newWorld(t)
	w.cfg.Registries = []config.Registry{{Host: "registry.example", Username: "ci", Password: "s3cret-pass"}}
	w.checkErr = verdict.Condition{Code: verdict.RunnerUnsupported, Text: "the engine said s3cret-pass"}
	if code := w.run(context.Background()); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if _, text := w.result().windowOf("runner-unsupported"); text != "the engine said ***" {
		t.Errorf("runner-unsupported's text is %q, want %q", text, "the engine said ***")
	}
	if strings.Contains(w.stdout.String(), "s3cret") {
		t.Errorf("stdout holds the password:\n%s", w.stdout.String())
	}
}

// Once a configuration is loaded, a run writes to standard error only "rollproof: cannot write
// results: …", in finish and in rewriteFinal, and that line is masked. The path tested is finish's
// refused write: its deferred recover of a panic, and its branch for an error of writeFinal.
func TestStderrIsMasked(t *testing.T) {
	const pw1 = "s3cret-pass"
	for _, tc := range []struct {
		name string
		w    *panicWriter
		want string
	}{
		{
			"the final write panics", &panicWriter{text: "the results writer broke: " + pw1},
			"rollproof: cannot write results: the results writer broke: ***\n",
		},
		{
			"the final write fails", &panicWriter{err: errors.New("the disk said " + pw1)},
			"rollproof: cannot write results: the disk said ***\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			s := &runState{
				o:        Options{Stdout: &stdout, Stderr: &stderr},
				parent:   context.Background(),
				w:        tc.w,
				warnings: &warnings{},
				mask:     mask.New([]mask.Credential{{Username: "ci", Password: pw1}}),
			}
			s.finish()
			if got := stderr.String(); got != tc.want {
				t.Errorf("stderr is %q, want %q", got, tc.want)
			}
			if strings.Contains(stderr.String(), "s3cret") {
				t.Errorf("stderr holds the password: %q", stderr.String())
			}
		})
	}
}

// probe.log is closed by the run, so that the tail that the masker held back reaches the file:
// after the probe's stop in a run that passes, when the evidence is completed in a run that a
// signal ended in the deploy, where the probe's Stop is never asked, and at once when
// Cluster.Probe fails (decision 3). A line that the probe writes after the close, as the probe's
// log follower does after a signal, is dropped: it reaches neither the file nor the warnings.
func TestProbeLogIsClosed(t *testing.T) {
	const pw1 = "s3cret-pass"
	// late is longer than the longest form, so that a masking writer would pass it on at once.
	const late = "a line after the close, longer than any form\n"
	for _, tc := range []struct {
		name     string
		signal   bool
		probeErr error
		code     int
		stops    int // how often the probe's Stop is asked
		// closedBy is the call after which the next decision finds probe.log whole, before the
		// evidence is completed; "" when only the completion closes it.
		closedBy string
	}{
		{"a run that passes", false, nil, 0, 1, "probe-stop"},
		{"a signal in the deploy", true, nil, 2, 0, ""},
		{"Cluster.Probe fails", false, verdict.Condition{
			Code: verdict.ConfigRejected,
			Text: "the probe's pod cannot be written",
		}, 2, 0, "probe"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.cfg.Registries = []config.Registry{{Host: "registry.example", Username: "ci", Password: pw1}}
			w.cluster.rawText = "first line\nlast line " + pw1 + "\n"
			w.cluster.probeErr = tc.probeErr
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			const want = "first line\nlast line ***\n"
			path := filepath.Join(w.out, "evidence", "probe.log")
			// The watcher stops in the clean-up, after the evidence was completed: the probe writes
			// once more then.
			w.hooks["watch-stop"] = func() {
				if _, err := io.WriteString(w.cluster.raw, late); err != nil {
					t.Errorf("the write after the close gave %v, want none", err)
				}
			}
			if tc.signal {
				w.deployer.results["deploy"] = deploy.Result{Ending: deploy.StoppedBySignal, ExitCode: -1}
				w.hooks["transition-deploy"] = func() {
					w.clock.Advance(5 * time.Second)
					cancel()
				}
			}
			// What probe.log holds at the first decision after the call closedBy, before the evidence
			// is completed: the call's step has closed it by then.
			var atDecision *string
			defer func(h func()) { decideHook = h }(decideHook)
			decideHook = func() {
				if tc.closedBy != "" && atDecision == nil && w.calls.count(tc.closedBy) > 0 {
					b, err := os.ReadFile(path)
					if err != nil {
						t.Error(err)
					}
					s := string(b)
					atDecision = &s
				}
			}
			if code := w.run(ctx); code != tc.code {
				t.Fatalf("exit %d, want %d", code, tc.code)
			}
			if n := w.calls.count("probe-stop"); n != tc.stops {
				t.Errorf("the probe's Stop called %d times, want %d", n, tc.stops)
			}
			switch {
			case tc.closedBy == "":
			case atDecision == nil:
				t.Errorf("no decision came after %s", tc.closedBy)
			case *atDecision != want:
				t.Errorf("at the decision after %s, probe.log is %q, want %q", tc.closedBy, *atDecision, want)
			}
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := string(b); got != want {
				t.Errorf("probe.log is %q, want %q", got, want)
			}
			for _, text := range w.result().Warnings {
				if strings.Contains(text, "probe.log") {
					t.Errorf("result.json warns of probe.log: %q", text)
				}
			}
		})
	}
}

// A line written to probe.log after closeProbeLog is dropped and reported as written, with no
// warning: the probe's log follower outlives a signal, and its later lines are past the run's
// evidence. The masker is set, so the write goes the masking way.
func TestAProbeLineAfterTheCloseIsDropped(t *testing.T) {
	const pw1 = "s3cret-pass"
	out := t.TempDir()
	rw, err := report.Open(out, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	rw.SetMasker(mask.New([]mask.Credential{{Username: "ci", Password: pw1}}))
	var warned []string
	s := &runState{ev: &evidence{files: rw.Evidence, warn: func(text string) { warned = append(warned, text) }}}
	raw := s.openProbeLog()
	if _, err := io.WriteString(raw, "a\n"); err != nil {
		t.Fatal(err)
	}
	s.closeProbeLog()
	// "late\n" alone would be held back by the masking writer and never reach the closed file; the
	// second line is longer than the longest form, so a masking writer would pass it on at once.
	for _, line := range []string{"late\n", "a later line, longer than any form of the password\n"} {
		if n, err := io.WriteString(raw, line); n != len(line) || err != nil {
			t.Errorf("writing %q after the close gave %d, %v; want %d, nil", line, n, err, len(line))
		}
	}
	if len(warned) != 0 {
		t.Errorf("warnings %q, want none", warned)
	}
	b, err := os.ReadFile(filepath.Join(out, "evidence", "probe.log"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != "a\n" {
		t.Errorf("probe.log is %q, want %q", got, "a\n")
	}
}

// A refused final write still closes probe.log, so that the tail that the masker held back
// reaches the file: on finish's error of writeFinal and on its recovered panic.
func TestARefusedFinalWriteClosesTheProbeLog(t *testing.T) {
	const pw1 = "s3cret-pass"
	for _, tc := range []struct {
		name string
		w    *panicWriter
	}{
		{"the final write fails", &panicWriter{err: errors.New("the disk is full")}},
		{"the final write panics", &panicWriter{text: "the results writer broke"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := t.TempDir()
			rw, err := report.Open(out, func(string) string { return "" })
			if err != nil {
				t.Fatal(err)
			}
			m := mask.New([]mask.Credential{{Username: "ci", Password: pw1}})
			rw.SetMasker(m)
			var stdout, stderr bytes.Buffer
			s := &runState{
				o:        Options{Stdout: &stdout, Stderr: &stderr},
				parent:   context.Background(),
				w:        tc.w,
				warnings: &warnings{},
				mask:     m,
			}
			s.ev = &evidence{files: rw.Evidence, warn: s.warnings.add}
			if _, err := io.WriteString(s.openProbeLog(), "last line "+pw1); err != nil {
				t.Fatal(err)
			}
			if code := s.finish(); code != 2 {
				t.Errorf("exit %d, want 2", code)
			}
			b, err := os.ReadFile(filepath.Join(out, "evidence", "probe.log"))
			if err != nil {
				t.Fatal(err)
			}
			if got, want := string(b), "last line ***"; got != want {
				t.Errorf("probe.log is %q, want %q", got, want)
			}
		})
	}
}

// readFile reads the file at path and fails the test when it cannot.
func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The outputs are written at two moments: with the first result.json, the results folder and
// verdict as not verified; and with the final one, the verdict (section 8; decision 2).
func TestTheOutputsAtBothMoments(t *testing.T) {
	w := newWorld(t)
	output, _ := w.gitHubFiles(t)
	var atLoad map[string][]string
	w.hooks["load"] = func() { atLoad = readOutputs(t, output) }
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	if diff := cmp.Diff(map[string][]string{"out": {w.out}, "verdict": {"not-verified"}}, atLoad); diff != "" {
		t.Errorf("the outputs at Load (-want +got):\n%s", diff)
	}
	want := map[string][]string{"out": {w.out}, "verdict": {"not-verified", "pass"}}
	if diff := cmp.Diff(want, readOutputs(t, output)); diff != "" {
		t.Errorf("the outputs after the run (-want +got):\n%s", diff)
	}
}

// verdict says the verdict that the exit code gives, after each ending of a run, a signal and a
// final result.json that cannot be written among them (section 8).
func TestWhatVerdictSaysAfterEachEnding(t *testing.T) {
	removeOut := func(t *testing.T, w *world) {
		t.Helper()
		w.hooks["end-commands"] = func() {
			if err := os.RemoveAll(w.out); err != nil {
				t.Error(err)
			}
		}
	}
	signalAfterDeployFailed := func(w *world, cancel context.CancelFunc) {
		w.probe.events = append(w.probe.events, failureAt(12*time.Second, 12*time.Second))
		w.hooks["transition-deploy"] = func() {
			w.clock.Advance(20 * time.Second)
			cancel()
		}
	}
	rows := []struct {
		name     string
		setUp    func(t *testing.T, w *world, cancel context.CancelFunc)
		code     int
		verdicts []string
		summary  bool
		refused  bool
	}{
		{
			"a pass", func(t *testing.T, w *world, cancel context.CancelFunc) {
				t.Helper()
			},
			0,
			[]string{"not-verified", "pass"},
			true, false,
		},
		{"a fail", func(t *testing.T, w *world, cancel context.CancelFunc) {
			t.Helper()
			w.probe.events = append(w.probe.events, failureAt(20*time.Second, 20*time.Second))
		}, 1, []string{"not-verified", "fail"}, true, false},
		{"not verified", func(t *testing.T, w *world, cancel context.CancelFunc) {
			t.Helper()
			w.probe.events = append(w.probe.events, failureAt(5*time.Second, 5*time.Second))
		}, 2, []string{"not-verified", "not-verified"}, true, false},
		{"a rejected configuration", func(t *testing.T, w *world, cancel context.CancelFunc) {
			t.Helper()
			w.loadErr = verdict.Condition{Code: verdict.ConfigRejected, Text: "version: must be 1"}
		}, 2, []string{"not-verified", "not-verified"}, true, false},
		{"a signal during the deploy", func(t *testing.T, w *world, cancel context.CancelFunc) {
			t.Helper()
			w.deployer.results["deploy"] = deploy.Result{Ending: deploy.StoppedBySignal, ExitCode: -1}
			w.hooks["transition-deploy"] = func() {
				w.clock.Advance(5 * time.Second)
				cancel()
			}
		}, 2, []string{"not-verified", "not-verified"}, true, false},
		{"a signal after the deploy failed", func(t *testing.T, w *world, cancel context.CancelFunc) {
			t.Helper()
			signalAfterDeployFailed(w, cancel)
		}, 1, []string{"not-verified", "fail"}, true, false},
		{"a refused final write after a fail", func(t *testing.T, w *world, cancel context.CancelFunc) {
			t.Helper()
			w.probe.events = append(w.probe.events, failureAt(20*time.Second, 20*time.Second))
			removeOut(t, w)
		}, 1, []string{"not-verified", "fail"}, false, true},
		{"a refused final write, no fail", func(t *testing.T, w *world, cancel context.CancelFunc) {
			t.Helper()
			removeOut(t, w)
		}, 2, []string{"not-verified", "not-verified"}, false, true},
		{"a signal and a refused final write after a fail", func(t *testing.T, w *world, cancel context.CancelFunc) {
			t.Helper()
			signalAfterDeployFailed(w, cancel)
			removeOut(t, w)
		}, 1, []string{"not-verified", "fail"}, false, true},
		{"a failure of the tool", func(t *testing.T, w *world, cancel context.CancelFunc) {
			t.Helper()
			w.hooks["deployer"] = func() { panic("the deployer broke") }
		}, 2, []string{"not-verified", "not-verified"}, true, false},
		{"a results folder that cannot be opened", func(t *testing.T, w *world, cancel context.CancelFunc) {
			t.Helper()
			w.out = filepath.Join(t.TempDir(), "a-file")
			if err := os.WriteFile(w.out, []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, 2, nil, false, false},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newWorld(t)
			output, summary := w.gitHubFiles(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			row.setUp(t, w, cancel)
			// After a signal Run returns the code of the verdict, and the process then ends by the
			// signal (TestASignalEndsTheToolByItAfterARefusedWrite).
			if code := w.run(ctx); code != row.code {
				t.Errorf("exit %d, want %d\n%s", code, row.code, w.stdout.String())
			}
			if diff := cmp.Diff(row.verdicts, readOutputs(t, output)["verdict"]); diff != "" {
				t.Errorf("verdict's values (-want +got):\n%s", diff)
			}
			if row.verdicts == nil {
				if text := readFile(t, output); text != "" {
					t.Errorf("the outputs file is %q, want it empty: no output before the results folder", text)
				}
			}
			text := readFile(t, summary)
			if row.summary && !strings.HasPrefix(text, "### rollproof: ") {
				t.Errorf("the summary file holds no summary:\n%s", text)
			}
			if !row.summary && text != "" {
				t.Errorf("the summary file is not empty:\n%s", text)
			}
			// For the refused rows no console is printed; the run's one warning, from the last write
			// of windows.json into the folder that is gone, is told as a line of its own.
			if row.refused && !isWindowsWarningAlone(w.stdout.String()) {
				t.Errorf("stdout is %q, want only the line of windows.json's warning", w.stdout.String())
			}
		})
	}
}

// Nothing is written for GitHub unless GITHUB_ACTIONS is true, and each file only when its
// variable names one (section 8).
func TestNothingIsWrittenForGitHubWithoutItsVariables(t *testing.T) {
	// Each row names the variables set; wantOutputs and wantSummary say which file is written, and
	// the other stays empty.
	rows := []struct {
		name                     string
		actions, output, summary bool
		wantOutputs, wantSummary bool
	}{
		{"GITHUB_ACTIONS is not set", false, true, true, false, false},
		{"GITHUB_OUTPUT only", true, true, false, true, false},
		{"GITHUB_STEP_SUMMARY only", true, false, true, false, true},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newWorld(t)
			dir := t.TempDir()
			output, summary := filepath.Join(dir, "output"), filepath.Join(dir, "summary")
			for _, path := range []string{output, summary} {
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			w.env = map[string]string{}
			if row.actions {
				w.env["GITHUB_ACTIONS"] = "true"
			}
			if row.output {
				w.env["GITHUB_OUTPUT"] = output
			}
			if row.summary {
				w.env["GITHUB_STEP_SUMMARY"] = summary
			}
			if code := w.run(context.Background()); code != 0 {
				t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
			}
			if row.wantOutputs {
				want := map[string][]string{"out": {w.out}, "verdict": {"not-verified", "pass"}}
				if diff := cmp.Diff(want, readOutputs(t, output)); diff != "" {
					t.Errorf("the outputs (-want +got):\n%s", diff)
				}
			} else if text := readFile(t, output); text != "" {
				t.Errorf("the outputs file is not empty:\n%s", text)
			}
			text := readFile(t, summary)
			if row.wantSummary && !strings.HasPrefix(text, "### rollproof: PASS") {
				t.Errorf("the summary begins %q, want %q", text, "### rollproof: PASS")
			}
			if !row.wantSummary && text != "" {
				t.Errorf("the summary file is not empty:\n%s", text)
			}
		})
	}
}

// Review Focus 1: a GitHub file that cannot be written is a warning, once in a run for each file,
// and changes no verdict (section 10, rule 10; decision 3).
func TestAGitHubFileThatCannotBeWrittenIsAWarning(t *testing.T) {
	w := newWorld(t)
	output := filepath.Join(t.TempDir(), "no-such-file")
	w.env = map[string]string{"GITHUB_ACTIONS": "true", "GITHUB_OUTPUT": output, "GITHUB_STEP_SUMMARY": t.TempDir()}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	r := w.result()
	if r.Verdict != "pass" {
		t.Errorf("verdict %q, want pass", r.Verdict)
	}
	if len(r.Warnings) != 2 || !strings.HasPrefix(r.Warnings[0], "the step's outputs were not written: ") ||
		!strings.HasPrefix(r.Warnings[1], "the job summary was not written: ") {
		t.Errorf("warnings %q, want the outputs' and then the summary's", r.Warnings)
	}
	for _, prefix := range []string{"the step's outputs were not written: ", "the job summary was not written: "} {
		if n := strings.Count(w.stdout.String(), prefix); n != 1 {
			t.Errorf("stdout holds %q %d times, want once:\n%s", prefix, n, w.stdout.String())
		}
	}
	if _, err := os.Lstat(output); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the outputs' path: %v, want it still not there", err)
	}
}

// The summary is appended to the step's summary file once, after what an earlier step wrote.
func TestTheSummaryIsAppendedOnce(t *testing.T) {
	w := newWorld(t)
	_, summary := w.gitHubFiles(t)
	if err := os.WriteFile(summary, []byte("earlier step\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	text := readFile(t, summary)
	if !strings.HasPrefix(text, "earlier step\n### rollproof: PASS") {
		t.Errorf("the summary file begins %q, want the earlier step's line and then the summary", text)
	}
	if n := strings.Count(text, "### rollproof"); n != 1 {
		t.Errorf("the summary file holds %d summaries, want 1:\n%s", n, text)
	}
	// The fence is three backticks because no line of that block holds a backtick: w.out is a path
	// the test made.
	if want := "results: " + w.out + "\n```\n"; !strings.HasSuffix(text, want) {
		t.Errorf("the summary file ends %q, want %q", text, want)
	}
}

// A warning that arises after the summary was written is appended to it as a line, as it is
// printed after the console (section 10; decision 6).
func TestALateWarningIsALineOfTheSummary(t *testing.T) {
	w := newWorld(t)
	_, summary := w.gitHubFiles(t)
	w.watcher.eventsErr = errors.New("the list broke")
	w.cluster.deleteErr = errors.New("the engine did not answer")
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	const events = "the events were not written: the list broke"
	const deleted = "the cluster was not deleted: the engine did not answer"
	want := "\n```\nwarning: " + events + "\n```\n" + "\n```\nwarning: " + deleted + "\n```\n"
	if text := readFile(t, summary); !strings.HasSuffix(text, want) {
		t.Errorf("the summary ends %q, want %q", text, want)
	}
	lines := strings.Split(strings.TrimSuffix(w.stdout.String(), "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("stdout has %d lines:\n%s", len(lines), w.stdout.String())
	}
	if diff := cmp.Diff([]string{"warning: " + events, "warning: " + deleted}, lines[len(lines)-2:]); diff != "" {
		t.Errorf("stdout's last two lines (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{events, deleted}, w.result().Warnings); diff != "" {
		t.Errorf("result.json's warnings (-want +got):\n%s", diff)
	}
}

// summaryPanicker stands for GitHub's files: its AppendSummary panics with "the summary broke" at
// its first call and records the text of each later call.
type summaryPanicker struct {
	calls int
	later []string
}

// WriteOutputs writes nothing and returns nil.
func (g *summaryPanicker) WriteOutputs(...report.Output) error { return nil }

// AppendSummary panics at its first call and records text at each later one.
func (g *summaryPanicker) AppendSummary(text string) error {
	g.calls++
	if g.calls == 1 {
		panic("the summary broke")
	}
	g.later = append(g.later, text)
	return nil
}

// Summarizes is true: the fake has a file for the summary.
func (g *summaryPanicker) Summarizes() bool { return true }

// A panic while the job summary is rendered or appended is a warning, as a failed write of it is:
// the console is printed all the same, the exit code is the verdict's, and the warning is told
// after the console as every late warning is (section 10, rule 10).
func TestAPanicInTheSummaryStillPrintsTheConsole(t *testing.T) {
	w := newWorld(t)
	fake := &summaryPanicker{}
	was := gitHubOf
	gitHubOf = func(func(string) string) gitHubFiles { return fake }
	defer func() { gitHubOf = was }()
	if code := w.run(context.Background()); code != 0 {
		t.Errorf("exit %d, want 0, the pass's code\n%s", code, w.stdout.String())
	}
	const warning = "the job summary was not written: the summary broke"
	lines := strings.Split(strings.TrimSuffix(w.stdout.String(), "\n"), "\n")
	first := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "rollproof: PASS") })
	if first < 0 {
		t.Fatalf("stdout has no line that begins %q, the console's first:\n%s", "rollproof: PASS", w.stdout.String())
	}
	last := -1
	for i, l := range lines {
		if strings.HasPrefix(l, "results: ") {
			last = i
		}
	}
	if last < first {
		t.Fatalf("stdout has no line of the console's results after its first line:\n%s", w.stdout.String())
	}
	if diff := cmp.Diff([]string{"warning: " + warning}, lines[last+1:]); diff != "" {
		t.Errorf("stdout's lines after the console (-want +got):\n%s", diff)
	}
	r := w.result()
	if r.Verdict != "pass" || !r.Final {
		t.Errorf("result.json: verdict %q, final %v, want a final pass", r.Verdict, r.Final)
	}
	if diff := cmp.Diff([]string{warning}, r.Warnings); diff != "" {
		t.Errorf("result.json's warnings (-want +got):\n%s", diff)
	}
	if len(fake.later) != 1 || !strings.Contains(fake.later[0], "warning: "+warning) {
		t.Errorf("the summary's later calls are %q, want one that holds the warning's line", fake.later)
	}
}

// noSummary stands for GitHub's files with no file for the summary: Summarizes is false, and an
// AppendSummary fails the test.
type noSummary struct{ t *testing.T }

// WriteOutputs writes nothing and returns nil.
func (g noSummary) WriteOutputs(...report.Output) error { return nil }

// AppendSummary fails the test: nothing may be appended to a summary that has no file.
func (g noSummary) AppendSummary(string) error {
	g.t.Error("AppendSummary was called, though Summarizes is false")
	return nil
}

// Summarizes is false.
func (g noSummary) Summarizes() bool { return false }

// A run with no file for the job summary renders none: the console is printed and no warning of
// the summary is given.
func TestNoSummaryIsRenderedWithoutItsFile(t *testing.T) {
	w := newWorld(t)
	was := gitHubOf
	gitHubOf = func(func(string) string) gitHubFiles { return noSummary{t} }
	defer func() { gitHubOf = was }()
	if code := w.run(context.Background()); code != 0 {
		t.Errorf("exit %d, want 0, the pass's code\n%s", code, w.stdout.String())
	}
	if !strings.HasPrefix(w.stdout.String(), "rollproof: PASS") {
		t.Errorf("stdout does not begin with the console's first line %q:\n%s", "rollproof: PASS", w.stdout.String())
	}
	if strings.Contains(w.stdout.String(), "the job summary was not written") {
		t.Errorf("stdout holds a warning of the summary:\n%s", w.stdout.String())
	}
	for _, warning := range w.result().Warnings {
		if strings.HasPrefix(warning, "the job summary was not written") {
			t.Errorf("result.json holds the warning %q", warning)
		}
	}
}

// A late warning whose text holds a line end or a lone carriage return is printed as one line, as
// the console's text is cleaned (section 10).
func TestALateWarningIsOneLineOfTheConsole(t *testing.T) {
	w := newWorld(t)
	w.cluster.deleteErr = errors.New("first\nsecond\rthird")
	if code := w.run(context.Background()); code != 0 {
		t.Errorf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	var warnings []string
	for _, l := range strings.FieldsFunc(w.stdout.String(), func(r rune) bool { return r == '\n' || r == '\r' }) {
		if strings.HasPrefix(l, "second") || strings.HasPrefix(l, "third") {
			t.Errorf("stdout holds the line %q alone", l)
		}
		if strings.HasPrefix(l, "warning: ") {
			warnings = append(warnings, l)
		}
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "first second third") {
		t.Errorf("stdout's lines that begin %q are %q, want one that holds %q", "warning: ", warnings, "first second third")
	}
}

// The final result.json, the second verdict, the summary and the console come before the
// evidence is completed, so that a run that is cancelled on GitHub has them (section 10;
// decision 6).
func TestTheResultsComeBeforeTheEvidence(t *testing.T) {
	w := newWorld(t)
	was := gitHubOf
	gitHubOf = func(func(string) string) gitHubFiles { return &gitHubRecorder{w} }
	defer func() { gitHubOf = was }()
	told := false
	w.onStdout = func(p []byte) {
		if !told && bytes.Contains(p, []byte("results: ")) {
			told = true
			w.calls.add("console")
		}
	}
	if code := w.run(context.Background()); code != 0 {
		t.Fatalf("exit %d, want 0\n%s", code, w.stdout.String())
	}
	calls := w.calls.list()
	first, load := slices.Index(calls, "outputs out,verdict not final"), slices.Index(calls, "load")
	if first < 0 || load < 0 || first > load {
		t.Errorf("the first outputs at %d and load at %d, want the outputs first: %q", first, load, calls)
	}
	i := slices.Index(calls, "outputs verdict final")
	want := []string{"outputs verdict final", "summary final", "console"}
	if i < 0 || i+len(want) > len(calls) || !slices.Equal(calls[i:i+len(want)], want) {
		t.Errorf("the call log is %q, want %q in a row", calls, want)
	}
	if ev := w.watcher.eventsCalls; len(ev) == 0 || ev[len(ev)-1] != "console" {
		t.Errorf("the events were listed after %q, want right after the console", ev)
	}
}

// A warning after a refused final write is a line of its own, and result.json is not written
// again: the file, the step's output and the exit code say the same (decision 6).
func TestAWarningAfterARefusedFinalWriteWritesNoFinalFile(t *testing.T) {
	w := newWorld(t)
	output, _ := w.gitHubFiles(t)
	w.hooks["end-commands"] = func() {
		if err := os.RemoveAll(w.out); err != nil {
			t.Error(err)
		}
	}
	w.hooks["delete"] = func() {
		if err := os.MkdirAll(w.out, 0o700); err != nil {
			t.Error(err)
		}
	}
	w.cluster.deleteErr = errors.New("the engine did not answer")
	if code := w.run(context.Background()); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	const line = "warning: the cluster was not deleted: the engine did not answer"
	if n := countLines(w.stdout.String(), line); n != 1 {
		t.Errorf("stdout holds the line %q %d times, want once:\n%s", line, n, w.stdout.String())
	}
	if diff := cmp.Diff([]string{"not-verified", "not-verified"}, readOutputs(t, output)["verdict"]); diff != "" {
		t.Errorf("verdict's values (-want +got):\n%s", diff)
	}
	if r, err := w.readResult(); err == nil && r.Final {
		t.Errorf("w.out holds a final result.json, verdict %q: the refused write was tried again", r.Verdict)
	}
}

// countLines says how many lines of text are exactly line.
func countLines(text, line string) int {
	n := 0
	for l := range strings.SplitSeq(text, "\n") {
		if l == line {
			n++
		}
	}
	return n
}

// After a refused final write, a warning that arises later, here at the watcher's stop, is still
// told once as a line of its own; no console block is printed, no summary written, and result.json
// is not written again (section 8; decision 6).
func TestAWarningAtTheWatchersStopAfterARefusedFinalWriteIsALine(t *testing.T) {
	w := newWorld(t)
	output, summary := w.gitHubFiles(t)
	var podLog io.WriteCloser
	w.hooks["watcher"] = func() { podLog, _ = w.evidence("pods/orders-a-1.log") }
	w.hooks["end-commands"] = func() {
		if err := os.RemoveAll(w.out); err != nil {
			t.Error(err)
		}
	}
	w.hooks["watch-stop"] = func() { // the file is closed under the follower, and its last write fails
		_ = podLog.Close()
		_, _ = podLog.Write([]byte("stopped\n"))
	}
	if code := w.run(context.Background()); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	const prefix = "warning: the evidence pods/orders-a-1.log could not be written: "
	n := 0
	for l := range strings.SplitSeq(w.stdout.String(), "\n") {
		if strings.HasPrefix(l, prefix) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("stdout holds %d lines that begin %q, want 1:\n%s", n, prefix, w.stdout.String())
	}
	if strings.Contains(w.stdout.String(), "rollproof: ") || strings.Contains(w.stdout.String(), "results: ") {
		t.Errorf("stdout holds a console block:\n%s", w.stdout.String())
	}
	if text := readFile(t, summary); text != "" {
		t.Errorf("the summary file is %q, want it empty", text)
	}
	if diff := cmp.Diff([]string{"not-verified", "not-verified"}, readOutputs(t, output)["verdict"]); diff != "" {
		t.Errorf("verdict's values (-want +got):\n%s", diff)
	}
	if r, err := w.readResult(); err == nil && r.Final {
		t.Errorf("w.out holds a final result.json, verdict %q: the refused write was tried again", r.Verdict)
	}
}

// After a refused final write, the warning that the outputs could not be written at the first
// moment is still told, once, so that an empty verdict is explained (section 8).
func TestAnOutputsWarningAfterARefusedFinalWriteIsALine(t *testing.T) {
	w := newWorld(t)
	w.env = map[string]string{"GITHUB_ACTIONS": "true", "GITHUB_OUTPUT": filepath.Join(t.TempDir(), "no-such-file")}
	w.hooks["end-commands"] = func() {
		if err := os.RemoveAll(w.out); err != nil {
			t.Error(err)
		}
	}
	if code := w.run(context.Background()); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	const prefix = "warning: the step's outputs were not written: "
	n := 0
	for l := range strings.SplitSeq(w.stdout.String(), "\n") {
		if strings.HasPrefix(l, prefix) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("stdout holds %d lines that begin %q, want 1:\n%s", n, prefix, w.stdout.String())
	}
}

// isWindowsWarningAlone says whether text is exactly one line, the warning that windows.json was not
// written, as a run tells it after a refused final write whose results folder is gone.
func isWindowsWarningAlone(text string) bool {
	line, rest, ok := strings.Cut(text, "\n")
	return ok && rest == "" && strings.HasPrefix(line, "warning: the evidence windows.json was not written: ")
}
