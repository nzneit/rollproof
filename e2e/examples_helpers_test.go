package e2e

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"go.yaml.in/yaml/v3"
)

// rabbitmqRef is RabbitMQ's image as the examples run it, by the digest of its tag's index. It is
// RabbitMQ 4.4.1, the image of the tag 4-alpine on 2026-12-09, measured that day with
//
//	nerdctl pull --platform linux/amd64 docker.io/library/rabbitmq:4-alpine
//	nerdctl image inspect --format "{{index .RepoDigests 0}}" docker.io/library/rabbitmq:4-alpine
//
// The second command printed the short name rabbitmq@sha256:..., written here in full. The page
// names the same reference.
const rabbitmqRef = "docker.io/library/rabbitmq@sha256:c71e1fed771e837b535e8dc6f54f09b6048190b71e85003d02afc07e6542f0df"

// noteFields is the twelve fields of the core's closing note, in the order the core writes them.
var noteFields = []string{
	"sent", "in_time", "late", "late_then_handled", "never_handled", "send_failed",
	"skipped", "seen_again", "unknown", "undecided", "slowest_in_time_ms", "slowest_late_ms",
}

// notePrefix begins the core's closing note, after the timestamp that the tool puts before each
// line of a probe's log.
const notePrefix = "msgprobe: done"

// readNote returns the twelve fields of the core's closing note in a probe's log, from the last
// line that begins msgprobe: done. An error when no line does, when a field is missing, or when a
// value is no whole number.
func readNote(probeLog []byte) (map[string]int64, error) {
	var note string
	for line := range bytes.Lines(probeLog) {
		text := strings.TrimRight(string(line), "\r\n")
		// The tool's evidence puts an RFC 3339 timestamp and a space before each line.
		if stamp, rest, ok := strings.Cut(text, " "); ok {
			if _, err := time.Parse(time.RFC3339Nano, stamp); err == nil {
				text = rest
			}
		}
		if text == notePrefix || strings.HasPrefix(text, notePrefix+" ") {
			note = text
		}
	}
	if note == "" {
		return nil, fmt.Errorf("no line begins %q", notePrefix)
	}
	values := map[string]string{}
	for field := range strings.FieldsSeq(strings.TrimPrefix(note, notePrefix)) {
		if key, value, ok := strings.Cut(field, "="); ok {
			values[key] = value
		}
	}
	fields := make(map[string]int64, len(noteFields))
	for _, name := range noteFields {
		value, ok := values[name]
		if !ok {
			return nil, fmt.Errorf("the closing note has no field %s: %q", name, note)
		}
		n, err := strconv.ParseUint(value, 10, 63)
		if err != nil {
			return nil, fmt.Errorf("the closing note's %s is %q, which is no whole number", name, value)
		}
		fields[name] = int64(n)
	}
	return fields, nil
}

// probeDeadline returns the value of PROBE_DEADLINE in a configuration's probe.custom.env. An
// error when the entry is not there or is no duration.
func probeDeadline(config []byte) (time.Duration, error) {
	var c struct {
		Probe struct {
			Custom struct {
				Env []struct {
					Name  string `yaml:"name"`
					Value string `yaml:"value"`
				} `yaml:"env"`
			} `yaml:"custom"`
		} `yaml:"probe"`
	}
	if err := yaml.Unmarshal(config, &c); err != nil {
		return 0, fmt.Errorf("the configuration: %w", err)
	}
	for _, e := range c.Probe.Custom.Env {
		if e.Name != "PROBE_DEADLINE" {
			continue
		}
		d, err := time.ParseDuration(e.Value)
		if err != nil {
			return 0, fmt.Errorf("the configuration's PROBE_DEADLINE is %q, which is no duration", e.Value)
		}
		return d, nil
	}
	return 0, errors.New("the configuration's probe.custom.env has no entry PROBE_DEADLINE")
}

// brokerReady returns, from the JSON list of a namespace's pods, how long the first pod took from
// its creation to its Ready condition. An error when the list is empty or that pod is not ready.
func brokerReady(pods []byte) (time.Duration, error) {
	var list struct {
		Items []struct {
			Metadata struct {
				Name              string    `json:"name"`
				CreationTimestamp time.Time `json:"creationTimestamp"`
			} `json:"metadata"`
			Status struct {
				Conditions []struct {
					Type               string    `json:"type"`
					Status             string    `json:"status"`
					LastTransitionTime time.Time `json:"lastTransitionTime"`
				} `json:"conditions"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(pods, &list); err != nil {
		return 0, fmt.Errorf("the list of pods: %w", err)
	}
	if len(list.Items) == 0 {
		return 0, errors.New("the list of pods is empty")
	}
	pod := list.Items[0]
	for _, c := range pod.Status.Conditions {
		if c.Type == "Ready" && c.Status == "True" {
			return c.LastTransitionTime.Sub(pod.Metadata.CreationTimestamp), nil
		}
	}
	return 0, fmt.Errorf("the pod %s is not ready", pod.Metadata.Name)
}

// exampleResult is what one cluster run of an example gave: the verdict, each window's result by
// name, the deploy's window's failures of the class late, the closing note's fields, and the
// configuration's deadline.
type exampleResult struct {
	verdict      string
	windows      map[string]string
	lateInDeploy int
	note         map[string]int64
	deadline     time.Duration
}

// readExample reads a results folder. An error names what is missing: result.json, a final
// verdict in it, evidence/probe.log, the closing note, or the deadline. It never returns a result
// beside an error.
func readExample(out string, config []byte) (exampleResult, error) {
	b, err := os.ReadFile(filepath.Join(out, "result.json"))
	if err != nil {
		return exampleResult{}, fmt.Errorf("result.json: %w", err)
	}
	var result struct {
		Final   bool   `json:"final"`
		Verdict string `json:"verdict"`
		Windows []struct {
			Name          string         `json:"name"`
			Result        string         `json:"result"`
			FailedByClass map[string]int `json:"failed_by_class"`
		} `json:"windows"`
	}
	if err := json.Unmarshal(b, &result); err != nil {
		return exampleResult{}, fmt.Errorf("result.json: %w", err)
	}
	if !result.Final || result.Verdict == "" {
		return exampleResult{}, fmt.Errorf("result.json holds no final verdict: final is %t, verdict %q", result.Final, result.Verdict)
	}
	probeLog, err := os.ReadFile(filepath.Join(out, "evidence", "probe.log"))
	if err != nil {
		return exampleResult{}, fmt.Errorf("evidence/probe.log: %w", err)
	}
	note, err := readNote(probeLog)
	if err != nil {
		return exampleResult{}, fmt.Errorf("the closing note in evidence/probe.log: %w", err)
	}
	deadline, err := probeDeadline(config)
	if err != nil {
		return exampleResult{}, fmt.Errorf("the deadline: %w", err)
	}
	got := exampleResult{verdict: result.Verdict, windows: map[string]string{}, note: note, deadline: deadline}
	for _, w := range result.Windows {
		got.windows[w.Name] = w.Result
		if w.Name == "deploy" {
			got.lateInDeploy = w.FailedByClass["late"]
		}
	}
	return got, nil
}

func TestRabbitmqRefNamesADigest(t *testing.T) {
	want := regexp.MustCompile(`^docker\.io/library/rabbitmq@sha256:[0-9a-f]{64}$`)
	if !want.MatchString(rabbitmqRef) {
		t.Errorf("rabbitmqRef = %q, which does not match %s", rabbitmqRef, want)
	}
}

// probeLogStart is the head of a probe's log as the tool keeps it: the core's start line and
// two lines of the contract, each after the tool's timestamp.
const probeLogStart = `2026-12-09T09:14:26.320098502Z msgprobe: start deadline=5s every=100ms; the configuration must set limits.silence above 5.1s and limits.settle to 5s or more
2026-12-09T09:14:26.320607086Z {"ok":true,"t":"2026-12-09T09:14:26.320088002Z","ms":0,"lag":0}
2026-12-09T09:14:56.921504314Z {"ok":false,"t":"2026-12-09T09:14:51.920529547Z","class":"late","ms":5000,"lag":0,"detail":{"id":"4bdd1bd8-00000257"}}
`

// firstNote is a closing note with sent=1200 in_time=1198 late=2, after the tool's timestamp.
const firstNote = "2026-12-09T09:15:10.274976654Z msgprobe: done sent=1200 in_time=1198 late=2 late_then_handled=0 never_handled=2 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=4 slowest_late_ms=0\n"

func TestReadNote(t *testing.T) {
	got, err := readNote([]byte(probeLogStart + firstNote))
	if err != nil {
		t.Fatalf("readNote of a log with one note: %v", err)
	}
	if len(got) != 12 {
		t.Errorf("readNote gave %d fields, want 12: %v", len(got), got)
	}
	for _, name := range noteFields {
		if _, ok := got[name]; !ok {
			t.Errorf("readNote gave no field %s", name)
		}
	}
	if got["sent"] != 1200 || got["late"] != 2 {
		t.Errorf("readNote gave sent=%d late=%d, want sent=1200 late=2", got["sent"], got["late"])
	}

	second := "2026-12-09T09:15:11.000000000Z msgprobe: done sent=7 in_time=5 late=1 late_then_handled=1 never_handled=0 send_failed=1 skipped=3 seen_again=2 unknown=4 undecided=0 slowest_in_time_ms=12 slowest_late_ms=6100\n"
	got, err = readNote([]byte(probeLogStart + firstNote + second))
	if err != nil {
		t.Fatalf("readNote of a log with two notes: %v", err)
	}
	want := map[string]int64{
		"sent": 7, "in_time": 5, "late": 1, "late_then_handled": 1, "never_handled": 0,
		"send_failed": 1, "skipped": 3, "seen_again": 2, "unknown": 4, "undecided": 0,
		"slowest_in_time_ms": 12, "slowest_late_ms": 6100,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("readNote of a log with two notes (-want +got):\n%s", diff)
	}

	// A line without the tool's timestamp, as the probe itself writes it, is read too.
	_, unstamped, _ := strings.Cut(second, " ")
	got, err = readNote([]byte(unstamped))
	if err != nil {
		t.Fatalf("readNote of a note without a timestamp: %v", err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("readNote of a note without a timestamp (-want +got):\n%s", diff)
	}

	for name, log := range map[string]string{
		"no note":                         probeLogStart,
		"eleven fields":                   probeLogStart + strings.Replace(firstNote, " slowest_late_ms=0", "", 1),
		"a value that is no whole number": probeLogStart + strings.Replace(firstNote, "sent=1200", "sent=many", 1),
	} {
		if got, err := readNote([]byte(log)); err == nil {
			t.Errorf("readNote of a log with %s gave %v and no error", name, got)
		}
	}
}

func TestProbeDeadline(t *testing.T) {
	config, err := os.ReadFile(filepath.Join("..", "examples", "amqp-workers", "rollproof.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := probeDeadline(config)
	if err != nil {
		t.Fatalf("probeDeadline of example 1's configuration: %v", err)
	}
	if got != 5*time.Second {
		t.Errorf("probeDeadline of example 1's configuration = %v, want 5s", got)
	}

	for name, config := range map[string]string{
		"no PROBE_DEADLINE": "probe:\n  custom:\n    env:\n      - { name: AMQP_URL, value: \"amqp://rabbitmq.mq:5672/\" }\n",
		"value: soon":       "probe:\n  custom:\n    env:\n      - { name: PROBE_DEADLINE, value: soon }\n",
	} {
		if got, err := probeDeadline([]byte(config)); err == nil {
			t.Errorf("probeDeadline of a configuration with %s gave %v and no error", name, got)
		}
	}
}

// podList returns a JSON list of one pod, created at 10:00:00Z, whose Ready condition has status
// ready since 10:00:09Z.
func podList(ready string) string {
	return `{"apiVersion":"v1","kind":"List","items":[{"metadata":{"name":"rabbitmq-5d4f8b7c9-x2k4p","creationTimestamp":"2026-12-09T10:00:00Z"},
"status":{"conditions":[
{"type":"PodScheduled","status":"True","lastTransitionTime":"2026-12-09T10:00:00Z"},
{"type":"Initialized","status":"True","lastTransitionTime":"2026-12-09T10:00:01Z"},
{"type":"Ready","status":"` + ready + `","lastTransitionTime":"2026-12-09T10:00:09Z"},
{"type":"ContainersReady","status":"` + ready + `","lastTransitionTime":"2026-12-09T10:00:09Z"}]}}]}`
}

func TestBrokerReady(t *testing.T) {
	got, err := brokerReady([]byte(podList("True")))
	if err != nil {
		t.Fatalf("brokerReady of a ready pod: %v", err)
	}
	if got != 9*time.Second {
		t.Errorf("brokerReady of a pod ready 9s after its creation = %v, want 9s", got)
	}

	for name, pods := range map[string]string{
		"an empty list":              `{"apiVersion":"v1","kind":"List","items":[]}`,
		"a pod whose Ready is False": podList("False"),
	} {
		if got, err := brokerReady([]byte(pods)); err == nil {
			t.Errorf("brokerReady of %s gave %v and no error", name, got)
		}
	}
}

// writeResults makes a results folder in a new temporary folder, with result.json when result is
// not empty and evidence/probe.log when probeLog is not nil, and returns the folder.
func writeResults(t *testing.T, result string, probeLog []byte) string {
	t.Helper()
	out := t.TempDir()
	if result != "" {
		if err := os.WriteFile(filepath.Join(out, "result.json"), []byte(result), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if probeLog != nil {
		if err := os.MkdirAll(filepath.Join(out, "evidence"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, "evidence", "probe.log"), probeLog, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// failedResult is a result.json whose verdict is fail, final as given, with the windows steady
// pass, deploy fail with 12 failures of the class late, and rollback not-run.
func failedResult(t *testing.T, final bool) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"final":   final,
		"verdict": "fail",
		"windows": []map[string]any{
			{"name": "steady", "result": "pass", "failed_by_class": map[string]int{}},
			{"name": "deploy", "result": "fail", "failed_by_class": map[string]int{"late": 12}},
			{"name": "rollback", "result": "not-run", "failed_by_class": map[string]int{}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestReadExample(t *testing.T) {
	config, err := os.ReadFile(filepath.Join("..", "examples", "amqp-workers", "rollproof.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	log := []byte(probeLogStart + firstNote)

	got, err := readExample(writeResults(t, failedResult(t, true), log), config)
	if err != nil {
		t.Fatalf("readExample of a whole folder: %v", err)
	}
	if got.verdict != "fail" {
		t.Errorf("verdict = %q, want fail", got.verdict)
	}
	if diff := cmp.Diff(map[string]string{"steady": "pass", "deploy": "fail", "rollback": "not-run"}, got.windows); diff != "" {
		t.Errorf("windows (-want +got):\n%s", diff)
	}
	if got.lateInDeploy != 12 {
		t.Errorf("lateInDeploy = %d, want 12", got.lateInDeploy)
	}
	if got.note["sent"] != 1200 {
		t.Errorf("the note's sent = %d, want 1200", got.note["sent"])
	}
	if got.deadline != 5*time.Second {
		t.Errorf("deadline = %v, want 5s", got.deadline)
	}

	for _, c := range []struct {
		name, missing string
		out           string
	}{
		{"no result.json", "result.json", writeResults(t, "", log)},
		{"a result.json that is not final", "final verdict", writeResults(t, failedResult(t, false), log)},
		{"no evidence/probe.log", "evidence/probe.log", writeResults(t, failedResult(t, true), nil)},
		{"a probe.log with no note", "closing note", writeResults(t, failedResult(t, true), []byte(probeLogStart))},
	} {
		got, err := readExample(c.out, config)
		if err == nil || !strings.Contains(err.Error(), c.missing) {
			t.Errorf("readExample of a folder with %s: error %v, want one that names %q", c.name, err, c.missing)
		}
		if diff := cmp.Diff(exampleResult{}, got, cmp.AllowUnexported(exampleResult{})); diff != "" {
			t.Errorf("readExample of a folder with %s gave a result beside its error (-want +got):\n%s", c.name, diff)
		}
	}
}

// TestThePageNamesTheBrokersImage holds the page to rabbitmqRef: the page's command that pulls the
// image and its command that tags it each carry the reference. It checks those two commands,
// as they are written for docker, and no other place where the page might name the image.
func TestThePageNamesTheBrokersImage(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "docs", "message-systems.md"))
	if err != nil {
		t.Fatalf("the page that leads to the examples: %v", err)
	}
	for name, command := range map[string]string{
		"the command that pulls the image": "pull --platform linux/amd64 " + rabbitmqRef + "\n",
		"the command that tags the image":  "tag " + rabbitmqRef + " rollproof-example-rabbitmq:dev\n",
	} {
		if !strings.Contains(string(page), command) {
			t.Errorf("docs/message-systems.md lacks %s: want %q", name, command)
		}
	}
}
