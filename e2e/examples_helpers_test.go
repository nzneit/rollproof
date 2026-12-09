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
		text := unstamped(line)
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

// unstamped is a line of a probe's log without its line end and without the RFC 3339 timestamp
// and the space that the tool's evidence puts before each line. A line without the timestamp, as
// the probe itself writes it, is returned whole.
func unstamped(line []byte) string {
	text := strings.TrimRight(string(line), "\r\n")
	if stamp, rest, ok := strings.Cut(text, " "); ok {
		if _, err := time.Parse(time.RFC3339Nano, stamp); err == nil {
			return rest
		}
	}
	return text
}

// slowestJudged returns, in milliseconds, the largest ms of the contract's lines with ok true in
// a probe's log whose t is at or after the start of the steady window in the window marks at
// marksPath: the slowest message seen in time in the windows that the tool judges. The closing
// note's slowest_in_time_ms counts the install window too, whose misses cost nothing. Times are
// parsed, because the marks mix offsets. An error when the marks cannot be read or give the
// steady window no start, when a line that begins with { is no line of the contract, or when no
// line with ok true falls at or after that start.
func slowestJudged(probeLog []byte, marksPath string) (int64, error) {
	marks, err := readMarks(marksPath)
	if err != nil {
		return 0, err
	}
	var steady *time.Time
	for _, m := range marks {
		if m.Name == "steady" {
			steady = m.Start
		}
	}
	if steady == nil {
		return 0, fmt.Errorf("%s gives the steady window no start", marksPath)
	}
	slowest, found := int64(0), false
	n := 0
	for line := range bytes.Lines(probeLog) {
		n++
		text := unstamped(line)
		if !strings.HasPrefix(text, "{") {
			continue
		}
		var c struct {
			OK bool       `json:"ok"`
			T  *time.Time `json:"t"`
			MS *int64     `json:"ms"`
		}
		if err := json.Unmarshal([]byte(text), &c); err != nil {
			return 0, fmt.Errorf("line %d of the probe's log begins with { and is no line of the contract: %w", n, err)
		}
		if !c.OK {
			continue
		}
		if c.T == nil || c.MS == nil {
			return 0, fmt.Errorf("line %d of the probe's log has ok true and no t or no ms: %s", n, text)
		}
		if c.T.Before(*steady) {
			continue
		}
		slowest, found = max(slowest, *c.MS), true
	}
	if !found {
		return 0, fmt.Errorf("the probe's log has no line with ok true at or after the steady window's start, %s", steady.Format(time.RFC3339Nano))
	}
	return slowest, nil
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
// name, the deploy's window's failures of the class late, the closing note's fields, the slowest
// message seen in time in the judged windows in milliseconds, and the configuration's deadline.
type exampleResult struct {
	verdict         string
	windows         map[string]string
	lateInDeploy    int
	note            map[string]int64
	slowestJudgedMS int64
	deadline        time.Duration
}

// readExample reads a results folder. An error names what is missing: result.json, a final
// verdict in it, evidence/probe.log, the closing note, the slowest message in time of the judged
// windows (slowestJudged), or the deadline. It never returns a result beside an error.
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
	slowest, err := slowestJudged(probeLog, filepath.Join(out, "evidence", "windows.json"))
	if err != nil {
		return exampleResult{}, fmt.Errorf("the slowest message in time of the judged windows: %w", err)
	}
	deadline, err := probeDeadline(config)
	if err != nil {
		return exampleResult{}, fmt.Errorf("the deadline: %w", err)
	}
	got := exampleResult{verdict: result.Verdict, windows: map[string]string{}, note: note, slowestJudgedMS: slowest, deadline: deadline}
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

// stalledLog is a probe's log, after the tool's timestamps, like that of a run of example 2 whose
// first messages stalled before its steady window: a message of 4970 ms before the window and one
// of 768 ms in it, then one of 12 ms in a line without the tool's timestamp and one of 4 ms.
const stalledLog = `2026-12-09T12:30:50.462359589Z msgprobe: start deadline=5s every=100ms; the configuration must set limits.silence above 5.1s and limits.settle to 5s or more
2026-12-09T12:30:55.463660703Z {"ok":false,"t":"2026-12-09T12:30:50.462198888Z","class":"late","ms":5000,"lag":0,"detail":{"id":"7174a8c1-00000001"}}
2026-12-09T12:30:55.733415672Z {"ok":true,"t":"2026-12-09T12:30:50.763030655Z","ms":4970,"lag":0}
2026-12-09T12:31:11.968030655Z {"ok":true,"t":"2026-12-09T12:31:11.200030655Z","ms":768,"lag":0}
{"ok":true,"t":"2026-12-09T12:31:30.000000000Z","ms":12,"lag":0}
2026-12-09T12:31:56.667315399Z {"ok":true,"t":"2026-12-09T12:31:56.662633868Z","ms":4,"lag":0}
`

// marksWithSteadyAt is the window marks of a run, as the tool writes them, whose steady window
// starts at steady. The later marks carry the offset -05:00, as the tool's do.
func marksWithSteadyAt(steady string) string {
	return `[
  {"name": "install", "start": "2026-12-09T12:30:55.463660703Z", "finished": null, "end": "` + steady + `", "finishes": null},
  {"name": "steady", "start": "` + steady + `", "finished": null, "end": "2026-12-09T12:31:20.463660703Z", "finishes": null},
  {"name": "deploy", "start": "2026-12-09T12:31:20.463660703Z", "finished": "2026-12-09T07:31:23.814958356-05:00", "end": "2026-12-09T07:31:38.814958356-05:00", "finishes": ["2026-12-09T07:31:23.814958356-05:00"]}
]`
}

// stalledMarks starts the steady window at 12:31:10.463660703Z, written with the offset -05:00,
// so that a comparison of the texts would put every line of stalledLog after it.
var stalledMarks = marksWithSteadyAt("2026-12-09T07:31:10.463660703-05:00")

// writeFile writes text to name in dir, and returns its path.
func writeFile(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSlowestJudged(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		name, marks string
		want        int64
	}{
		{"a steady window that starts after the stall", stalledMarks, 768},
		{"a steady window that starts at the line of 768 ms", marksWithSteadyAt("2026-12-09T12:31:11.200030655Z"), 768},
		{"a steady window that starts just after the line of 768 ms", marksWithSteadyAt("2026-12-09T12:31:11.200030656Z"), 12},
		{"a steady window that starts before the stall", marksWithSteadyAt("2026-12-09T12:30:50Z"), 4970},
	} {
		got, err := slowestJudged([]byte(stalledLog), writeFile(t, dir, "windows.json", c.marks))
		if err != nil || got != c.want {
			t.Errorf("slowestJudged with %s = %d, %v; want %d and no error", c.name, got, err, c.want)
		}
	}

	lateOnly := `2026-12-09T12:31:15.000000000Z {"ok":false,"t":"2026-12-09T12:31:10.500000000Z","class":"late","ms":5000,"lag":0,"detail":{"id":"7174a8c1-00000100"}}` + "\n"
	for _, c := range []struct {
		name, log, marks, missing string
	}{
		{"no windows.json", stalledLog, "", "no such file"},
		{"a windows.json cut short", stalledLog, stalledMarks[:40], "windows.json"},
		{"no steady window", stalledLog, `[{"name": "install", "start": "2026-12-09T12:30:55Z"}]`, "no start"},
		{"a steady window with no start", stalledLog, `[{"name": "steady", "start": null}]`, "no start"},
		{"no line with ok true from the steady window on", strings.Split(stalledLog, "\n")[2] + "\n" + lateOnly, stalledMarks, "no line"},
		{"an empty log", "", stalledMarks, "no line"},
		{"a line that begins with { and is no JSON", stalledLog + "{\"ok\":true,\n", stalledMarks, "line 7"},
		{"a line with ok true and no t", stalledLog + `{"ok":true,"ms":3}` + "\n", stalledMarks, "no t"},
		{"a line with ok true and no ms", stalledLog + `{"ok":true,"t":"2026-12-09T12:31:40Z"}` + "\n", stalledMarks, "no ms"},
	} {
		marksPath := filepath.Join(t.TempDir(), "windows.json")
		if c.marks != "" {
			marksPath = writeFile(t, filepath.Dir(marksPath), "windows.json", c.marks)
		}
		got, err := slowestJudged([]byte(c.log), marksPath)
		if err == nil || !strings.Contains(err.Error(), c.missing) {
			t.Errorf("slowestJudged with %s = %d, %v; want an error that holds %q", c.name, got, err, c.missing)
		}
		if got != 0 {
			t.Errorf("slowestJudged with %s gave %d beside its error, want 0", c.name, got)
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
// not empty, evidence/probe.log when probeLog is not nil and evidence/windows.json when marks is
// not empty, and returns the folder.
func writeResults(t *testing.T, result string, probeLog []byte, marks string) string {
	t.Helper()
	out := t.TempDir()
	if err := os.MkdirAll(filepath.Join(out, "evidence"), 0o755); err != nil {
		t.Fatal(err)
	}
	if result != "" {
		writeFile(t, out, "result.json", result)
	}
	if probeLog != nil {
		writeFile(t, out, filepath.Join("evidence", "probe.log"), string(probeLog))
	}
	if marks != "" {
		writeFile(t, out, filepath.Join("evidence", "windows.json"), marks)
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
	log := []byte(stalledLog + firstNote)

	got, err := readExample(writeResults(t, failedResult(t, true), log, stalledMarks), config)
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
	if got.note["slowest_in_time_ms"] != 4 || got.slowestJudgedMS != 768 {
		t.Errorf("the note's slowest_in_time_ms = %d and slowestJudgedMS = %d, want 4 and 768", got.note["slowest_in_time_ms"], got.slowestJudgedMS)
	}

	for _, c := range []struct {
		name, missing string
		out           string
	}{
		{"no result.json", "result.json", writeResults(t, "", log, stalledMarks)},
		{"a result.json that is not final", "final verdict", writeResults(t, failedResult(t, false), log, stalledMarks)},
		{"no evidence/probe.log", "evidence/probe.log", writeResults(t, failedResult(t, true), nil, stalledMarks)},
		{"a probe.log with no note", "closing note", writeResults(t, failedResult(t, true), []byte(probeLogStart), stalledMarks)},
		{"no evidence/windows.json", "evidence/windows.json", writeResults(t, failedResult(t, true), log, "")},
		{"no line with ok true in the judged windows", "judged windows", writeResults(t, failedResult(t, true), []byte(probeLogStart+firstNote), stalledMarks)},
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

// TestThePageNamesTheClientsVersion holds the page to examples/go.mod: the copy block's command
// that adds RabbitMQ's client, and the sentence after the block, each name the version of
// github.com/rabbitmq/amqp091-go that the examples' module requires.
func TestThePageNamesTheClientsVersion(t *testing.T) {
	mod, err := os.ReadFile(filepath.Join("..", "examples", "go.mod"))
	if err != nil {
		t.Fatalf("the examples' module: %v", err)
	}
	required := regexp.MustCompile(`(?m)^\s*github\.com/rabbitmq/amqp091-go (v\S+)`).FindSubmatch(mod)
	if required == nil {
		t.Fatal("examples/go.mod requires no github.com/rabbitmq/amqp091-go")
	}
	version := string(required[1])
	page, err := os.ReadFile(filepath.Join("..", "docs", "message-systems.md"))
	if err != nil {
		t.Fatalf("the page that leads to the examples: %v", err)
	}
	for name, text := range map[string]string{
		"the command that adds the client":    "go -C rollout-test get github.com/rabbitmq/amqp091-go@" + version + "\n",
		"the sentence that names the version": "The version `" + version + "` is the one in `examples/go.mod`",
	} {
		if !strings.Contains(string(page), text) {
			t.Errorf("docs/message-systems.md lacks %s: want %q", name, text)
		}
	}
}
