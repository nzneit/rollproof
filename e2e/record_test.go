//go:build e2e

package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// transitionResult is one entry of result.json's transitions, as far as the
// fixtures read it.
type transitionResult struct {
	Name      string `json:"name"`
	Workloads []struct {
		Workload       string `json:"workload"`
		PodsReplaced   int    `json:"pods_replaced"`
		Probed         string `json:"probed"`
		QuickestStopMs *int64 `json:"quickest_stop_ms"`
	} `json:"workloads"`
}

// readTransitions reads the key transitions of out/result.json.
func readTransitions(t *testing.T, out string) []transitionResult {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(out, "result.json"))
	if err != nil {
		t.Fatalf("result.json: %v", err)
	}
	var r struct {
		Transitions []transitionResult `json:"transitions"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("result.json: %v", err)
	}
	return r.Transitions
}

// record is out/result.json as the step 4 rows read it.
type record struct {
	Driver      string             `json:"driver"`
	Name        string             `json:"name"`
	Reasons     []recordReason     `json:"reasons"`
	Windows     []recordWindow     `json:"windows"`
	Install     *recordInstall     `json:"install"`
	Transitions []recordTransition `json:"transitions"`
	Probes      []struct {
		Kind             string `json:"kind"`
		StoppedWhenAsked *bool  `json:"stopped_when_asked"`
	} `json:"probes"`
	Releases []struct {
		Role    string `json:"role"`
		Program string `json:"program"`
	} `json:"releases"`
	Images []struct {
		Name   string `json:"name"`
		Digest string `json:"digest"`
	} `json:"images"`
	Cluster struct {
		Kubernetes string `json:"kubernetes"`
		NodeImage  string `json:"node_image"`
	} `json:"cluster"`
}

// recordReason is one entry of result.json's reasons, as the step 4 rows read it.
type recordReason struct {
	Code   string   `json:"code"`
	Window string   `json:"window"`
	Text   string   `json:"text"`
	Detail []string `json:"detail"`
}

// recordWindow is one entry of result.json's windows, as the step 4 rows read it.
type recordWindow struct {
	Name              string     `json:"name"`
	Start             *time.Time `json:"start"`
	End               *time.Time `json:"end"`
	Result            string     `json:"result"`
	Failed            int        `json:"failed"`
	FailedAfterFinish int        `json:"failed_after_finish"`
	FirstFailure      *time.Time `json:"first_failure"`
}

// recordInstall is result.json's install, as the step 4 rows read it.
type recordInstall struct {
	Ready             time.Time  `json:"ready"`
	FirstObservation  *time.Time `json:"first_observation"`
	Settled           *time.Time `json:"settled"`
	LastFailure       *time.Time `json:"last_failure"`
	SettleRestartedBy []string   `json:"settle_restarted_by"`
	Checks            int        `json:"checks"`
	Failed            int        `json:"failed"`
}

// recordTransition is one entry of result.json's transitions, as the step 4 rows read it.
type recordTransition struct {
	Name              string           `json:"name"`
	Command           json.RawMessage  `json:"command"`
	Restart           *string          `json:"restart"`
	SettleRestartedBy []string         `json:"settle_restarted_by"`
	Workloads         []recordWorkload `json:"workloads"`
}

// recordWorkload is one workload of a transition in result.json, as the step 4 rows read it.
type recordWorkload struct {
	Workload     string `json:"workload"`
	PodsReplaced int    `json:"pods_replaced"`
	PodsCreated  int    `json:"pods_created"`
	Probed       string `json:"probed"`
}

// readRecord reads out/result.json as the step 4 rows read it, and fails the test when the
// file cannot be read or decoded.
func readRecord(t *testing.T, out string) record {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(out, "result.json"))
	if err != nil {
		t.Fatalf("result.json: %v", err)
	}
	var r record
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("result.json: %v", err)
	}
	return r
}

// window returns the record's window name, and fails the test when it has none.
func (r record) window(t *testing.T, name string) recordWindow {
	t.Helper()
	for _, w := range r.Windows {
		if w.Name == name {
			return w
		}
	}
	t.Fatalf("result.json has no window %s", name)
	return recordWindow{}
}

// transition returns the record's transition name, and fails the test when it has none.
func (r record) transition(t *testing.T, name string) recordTransition {
	t.Helper()
	for _, tr := range r.Transitions {
		if tr.Name == name {
			return tr
		}
	}
	t.Fatalf("result.json has no transition %s", name)
	return recordTransition{}
}

// workload returns the workload of the record's transition, and fails the test when either is
// missing.
func (r record) workload(t *testing.T, transition, workload string) recordWorkload {
	t.Helper()
	for _, w := range r.transition(t, transition).Workloads {
		if w.Workload == workload {
			return w
		}
	}
	t.Fatalf("result.json's transition %s has no workload %s", transition, workload)
	return recordWorkload{}
}

// readConsole returns the console text of the test's last run: the tool's standard output alone,
// which runFixture keeps in the results folder as console.txt.
func readConsole(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(outDir(t), "console.txt"))
	if err != nil {
		t.Fatalf("console.txt: %v", err)
	}
	return string(b)
}
