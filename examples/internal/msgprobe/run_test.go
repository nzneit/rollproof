package msgprobe

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/signal"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/synctest"
	"time"
)

// t0 is the moment a synctest bubble starts.
var t0 = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

// world is one run of the core: its settings, what each part does, and the stop.
type world struct {
	env       map[string]string                    // PROBE_DEADLINE, PROBE_EVERY
	send      func(seq int) (time.Duration, error) // how long Send takes and what it returns; nil: no time, nil. Below 0: it never returns
	seen      func(seq int) []time.Duration        // when Watch reports message seq, from the call of Send; nil func: once, after 10 ms
	seenBy    int                                  // how many goroutines report each id at once; 0 is 1
	alsoSeen  map[time.Duration]string             // ids that Watch reports and the core never sent, by the time from T0
	watchEnds time.Duration                        // above 0: Watch returns then, with watchErr
	watchErr  error
	stopAt    time.Duration // above 0: the stop is asked then
	stopFirst bool          // the stop is asked before run starts
}

// outcome is what one run gave, read at the moment run returned.
type outcome struct {
	code       int
	lines      []line
	note       map[string]int64
	log        string
	took       time.Duration // from T0 to run's return
	sendCalls  int
	atOnce     int           // the most calls of Send that ran at one time
	watchCtxAt time.Duration // when Watch's ctx ended, from T0
}

// String gives everything that was written, in the order of the writes.
func (w *writeRecorder) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return string(bytes.Join(w.calls, nil))
}

// play runs run in a synctest bubble, with the prefix aaaaaaaa and with a
// Send and a Watch made from w, and gives what happened. PROBE_DEADLINE is
// 5s and PROBE_EVERY 1s unless w.env sets them. Each call of Send checks
// that it got the id of the next number, and a ctx that ends at the call's
// time plus PROBE_DEADLINE. Before the bubble ends, play
// releases a Send that never returns and waits for both parts to end.
func play(t *testing.T, w world) outcome {
	t.Helper()
	var o outcome
	synctest.Test(t, func(t *testing.T) {
		defaults := map[string]string{"PROBE_DEADLINE": "5s", "PROBE_EVERY": "1s"}
		env := func(name string) string {
			if v, set := w.env[name]; set {
				return v
			}
			return defaults[name]
		}
		var (
			out, log writeRecorder
			parts    sync.WaitGroup // the calls of Send and Watch, and Watch's reports
			release  = make(chan struct{})
			stop     = make(chan struct{})

			mu                         sync.Mutex // guards the four below
			sendCalls, running, atOnce int
			watchCtxAt                 time.Duration

			ready      = make(chan struct{}) // closed when Watch has set seen and watchCtx
			ended      = make(chan struct{}) // closed when Watch returns
			seen       func(string)
			watchCtx   context.Context
			reportedBy = max(w.seenBy, 1)
		)
		// report makes Watch call seen(id) at the moment at, from
		// reportedBy goroutines at once, unless Watch has ended by then.
		report := func(id string, at time.Time) {
			for range reportedBy {
				parts.Go(func() {
					time.Sleep(time.Until(at))
					<-ready
					select {
					case <-watchCtx.Done():
					case <-ended:
					default:
						seen(id)
					}
				})
			}
		}
		send := func(ctx context.Context, id string) error {
			parts.Add(1)
			defer parts.Done()
			called := time.Now()
			mu.Lock()
			sendCalls++
			seq := sendCalls
			running++
			atOnce = max(atOnce, running)
			mu.Unlock()
			defer func() {
				mu.Lock()
				running--
				mu.Unlock()
			}()
			if want := newID("aaaaaaaa", seq); id != want {
				t.Errorf("call %d of Send got the id %q, want %q", seq, id, want)
			}
			deadline, parseErr := time.ParseDuration(env("PROBE_DEADLINE"))
			if parseErr != nil {
				t.Errorf("call %d of Send: PROBE_DEADLINE: %v", seq, parseErr)
			}
			if end, has := ctx.Deadline(); !has || !end.Equal(called.Add(deadline)) {
				t.Errorf("call %d of Send got a ctx that ends at %v (has a deadline: %v), want %v", seq, end, has, called.Add(deadline))
			}
			times := []time.Duration{10 * time.Millisecond}
			if w.seen != nil {
				times = w.seen(seq)
			}
			for _, d := range times {
				report(id, called.Add(d))
			}
			var took time.Duration
			var err error
			if w.send != nil {
				took, err = w.send(seq)
			}
			if took < 0 {
				<-release
				return ctx.Err()
			}
			time.Sleep(took)
			return err
		}
		watch := func(ctx context.Context, s func(string)) error {
			parts.Add(1)
			defer parts.Done()
			defer close(ended)
			context.AfterFunc(ctx, func() {
				mu.Lock()
				defer mu.Unlock()
				watchCtxAt = time.Since(t0)
			})
			seen, watchCtx = s, ctx
			close(ready)
			for d, id := range w.alsoSeen {
				report(id, t0.Add(d))
			}
			var end <-chan time.Time
			if w.watchEnds > 0 {
				end = time.After(time.Until(t0.Add(w.watchEnds)))
			}
			select {
			case <-ctx.Done():
				return nil
			case <-end:
				return w.watchErr
			}
		}
		switch {
		case w.stopFirst:
			close(stop)
		case w.stopAt > 0:
			asked := time.AfterFunc(w.stopAt, func() { close(stop) })
			defer asked.Stop()
		}

		o.code = run(params{env: env, out: &out, log: &log, stop: stop, prefix: "aaaaaaaa"}, send, watch)
		o.took = time.Since(t0)
		outText, logText := out.String(), log.String()
		synctest.Wait()
		mu.Lock()
		o.sendCalls, o.atOnce, o.watchCtxAt = sendCalls, atOnce, watchCtxAt
		mu.Unlock()
		close(release)
		parts.Wait()

		o.lines = lines(t, outText)
		o.log = logText
		o.note = noteOf(t, logText)
	})
	return o
}

// noteOf gives the fields of the closing note in log, or nil when log holds
// none.
func noteOf(t *testing.T, log string) map[string]int64 {
	t.Helper()
	for l := range strings.SplitSeq(log, "\n") {
		if !strings.HasPrefix(l, "msgprobe: done ") {
			continue
		}
		got := map[string]int64{}
		for key, value := range fields(t, l) {
			n, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				t.Fatalf("the note %q has %s=%q, which is not a number", l, key, value)
			}
			got[key] = n
		}
		return got
	}
	return nil
}

// seenAt gives Watch's reports: for a message in times, at those times from
// the call of Send, and never when they are nil; for every other message,
// once after 10 ms.
func seenAt(times map[int][]time.Duration) func(int) []time.Duration {
	return func(seq int) []time.Duration {
		if d, set := times[seq]; set {
			return d
		}
		return []time.Duration{10 * time.Millisecond}
	}
}

// checkNote checks that the note holds the fields of want, given as
// key=value, and 0 in every other field, and that sent is in_time + late +
// send_failed + undecided.
func checkNote(t *testing.T, o outcome, want string) {
	t.Helper()
	if o.note == nil {
		t.Fatalf("the log holds no closing note:\n%s", o.log)
	}
	expected := map[string]int64{}
	for key := range o.note {
		expected[key] = 0
	}
	for f := range strings.FieldsSeq(want) {
		key, value, _ := strings.Cut(f, "=")
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			t.Fatalf("the wanted field %q is not key=number", f)
		}
		expected[key] = n
	}
	if !reflect.DeepEqual(o.note, expected) {
		t.Errorf("the note is %v, want %v", o.note, expected)
	}
	if sum := o.note["in_time"] + o.note["late"] + o.note["send_failed"] + o.note["undecided"]; o.note["sent"] != sum {
		t.Errorf("the note has sent=%d, but in_time + late + send_failed + undecided is %d", o.note["sent"], sum)
	}
}

// lineWant is a line of the contract as a test wants it. An ok line has no
// class, id or err.
type lineWant struct {
	ok      bool
	class   string
	ms      int64
	at      time.Duration // t, from T0
	id, err string
}

// checkLines checks that got are the lines of want, in their order.
func checkLines(t *testing.T, got []line, want ...lineWant) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("the output has %d lines, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		g := got[i]
		var detail map[string]string
		if w.id != "" {
			detail = map[string]string{"id": w.id}
			if w.err != "" {
				detail["error"] = w.err
			}
		}
		at := t0.Add(w.at).Format(time.RFC3339Nano)
		if *g.OK != w.ok || g.Class != w.class || *g.Ms != w.ms || *g.Lag != 0 || g.T != at || !reflect.DeepEqual(g.Detail, detail) {
			t.Errorf("line %d is ok=%v t=%s class=%q ms=%d lag=%d detail=%v; want ok=%v t=%s class=%q ms=%d lag=0 detail=%v",
				i+1, *g.OK, g.T, g.Class, *g.Ms, *g.Lag, g.Detail, w.ok, at, w.class, w.ms, detail)
		}
	}
}

func checkCode(t *testing.T, o outcome, want int) {
	t.Helper()
	if o.code != want {
		t.Errorf("run returned %d, want %d; the log:\n%s", o.code, want, o.log)
	}
}

func checkTook(t *testing.T, o outcome, want time.Duration) {
	t.Helper()
	if o.took != want {
		t.Errorf("run returned after %v, want %v", o.took, want)
	}
}

const ms = time.Millisecond

func TestAPassAndALateMessage(t *testing.T) {
	o := play(t, world{
		seen:   seenAt(map[int][]time.Duration{1: {184 * ms}, 2: nil}),
		stopAt: 1500 * ms,
	})
	checkCode(t, o, 0)
	checkLines(t, o.lines,
		lineWant{ok: true, ms: 184},
		lineWant{class: "late", ms: 5000, at: time.Second, id: id2})
	checkTook(t, o, 6*time.Second)
	checkNote(t, o, "sent=2 in_time=1 late=1 never_handled=1 slowest_in_time_ms=184")
	const start = "msgprobe: start deadline=5s every=1s; the configuration must set limits.silence above 6s and limits.settle to 5s or more"
	if first, _, _ := strings.Cut(o.log, "\n"); first != start {
		t.Errorf("the log's first line is %q, want %q", first, start)
	}
}

func TestSeenAfterItsDeadline(t *testing.T) {
	o := play(t, world{
		seen:   seenAt(map[int][]time.Duration{1: {6100 * ms}}),
		stopAt: 6500 * ms,
	})
	checkCode(t, o, 0)
	if len(o.lines) != 7 {
		t.Fatalf("the output has %d lines, want 7: %+v", len(o.lines), o.lines)
	}
	var failed []line
	for _, l := range o.lines {
		if !*l.OK {
			failed = append(failed, l)
		}
	}
	checkLines(t, failed, lineWant{class: "late", ms: 5000, id: id1})
	checkNote(t, o, "sent=7 in_time=6 late=1 late_then_handled=1 slowest_in_time_ms=10 slowest_late_ms=6100")
}

func TestAFailedSend(t *testing.T) {
	o := play(t, world{
		send:   func(int) (time.Duration, error) { return 12 * ms, errors.New("broker said no") },
		seen:   seenAt(map[int][]time.Duration{1: nil}),
		stopAt: 500 * ms,
	})
	checkCode(t, o, 0)
	if want := lines(t, sendLine+"\n"); !reflect.DeepEqual(o.lines, want) {
		t.Errorf("the output is %+v, want the line %s", o.lines, sendLine)
	}
	checkTook(t, o, 500*ms)
	checkNote(t, o, "sent=1 send_failed=1")
}

// The id of the second line, aaaaaaaa-00000002, is checked by play's Send:
// the call that gives the line is the second.
func TestASendThatIsDueWhileOneRunsIsSkipped(t *testing.T) {
	o := play(t, world{
		send: func(seq int) (time.Duration, error) {
			if seq == 1 {
				return 2500 * ms, nil
			}
			return 0, nil
		},
		seen:   seenAt(map[int][]time.Duration{1: {2600 * ms}}),
		stopAt: 3500 * ms,
	})
	checkCode(t, o, 0)
	checkLines(t, o.lines,
		lineWant{ok: true, ms: 2600},
		lineWant{ok: true, ms: 10, at: 3 * time.Second})
	checkNote(t, o, "sent=2 in_time=2 skipped=2 slowest_in_time_ms=2600")
	if o.sendCalls != 2 || o.atOnce != 1 {
		t.Errorf("Send was called %d times, at most %d at once; want 2 times, 1 at once", o.sendCalls, o.atOnce)
	}
}

func TestASendThatNeverReturns(t *testing.T) {
	o := play(t, world{
		send:   func(int) (time.Duration, error) { return -1, nil },
		seen:   seenAt(map[int][]time.Duration{1: nil}),
		stopAt: 7500 * ms,
	})
	checkCode(t, o, 0)
	checkLines(t, o.lines, lineWant{class: "send", ms: 5000, id: id1, err: "Send had not returned when the deadline passed"})
	checkTook(t, o, 7500*ms)
	checkNote(t, o, "sent=1 send_failed=1 skipped=7")
}

func TestSeenWhileSendStillRuns(t *testing.T) {
	o := play(t, world{
		send:   func(int) (time.Duration, error) { return 300 * ms, errors.New("broker said no") },
		seen:   seenAt(map[int][]time.Duration{1: {100 * ms}}),
		stopAt: 500 * ms,
	})
	checkCode(t, o, 0)
	checkLines(t, o.lines, lineWant{ok: true, ms: 100})
	checkNote(t, o, "sent=1 in_time=1 slowest_in_time_ms=100")
}

func TestWatchReturnsBeforeTheStop(t *testing.T) {
	for _, c := range []struct {
		name string
		err  error
		says string
	}{
		{"with an error", errors.New("the queue of results closed"), "msgprobe: Watch returned before the stop: the queue of results closed\n"},
		{"with nil", nil, "msgprobe: Watch returned before the stop with no error\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			o := play(t, world{
				seen:      seenAt(map[int][]time.Duration{3: nil}),
				watchEnds: 2500 * ms,
				watchErr:  c.err,
			})
			checkCode(t, o, 1)
			checkTook(t, o, 2500*ms)
			checkLines(t, o.lines, lineWant{ok: true, ms: 10}, lineWant{ok: true, ms: 10, at: time.Second})
			checkNote(t, o, "sent=3 in_time=2 undecided=1 slowest_in_time_ms=10")
			if !strings.Contains(o.log, c.says) {
				t.Errorf("the log does not hold %q:\n%s", c.says, o.log)
			}
		})
	}
}

func TestInFlightAtTheStopIsSeenDuringTheWait(t *testing.T) {
	o := play(t, world{
		seen:   seenAt(map[int][]time.Duration{3: {1500 * ms}}),
		stopAt: 2200 * ms,
	})
	checkCode(t, o, 0)
	checkLines(t, o.lines,
		lineWant{ok: true, ms: 10},
		lineWant{ok: true, ms: 10, at: time.Second},
		lineWant{ok: true, ms: 1500, at: 2 * time.Second})
	checkTook(t, o, 3500*ms)
	if o.watchCtxAt != 3500*ms {
		t.Errorf("Watch's ctx ended at %v, want 3.5s", o.watchCtxAt)
	}
	if o.sendCalls != 3 {
		t.Errorf("Send was called %d times, want 3", o.sendCalls)
	}
}

func TestWatchReturnsDuringTheWait(t *testing.T) {
	for _, c := range []struct {
		name string
		err  error
		says string
	}{
		{"with nil", nil, "msgprobe: Watch returned during the wait with no error\n"},
		{"with an error", errors.New("the queue \"orders.done\" closed\nby the broker"), "msgprobe: Watch returned during the wait: the queue 'orders.done' closed by the broker\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			o := play(t, world{
				seen:      seenAt(map[int][]time.Duration{3: nil}),
				stopAt:    2200 * ms,
				watchEnds: 3 * time.Second,
				watchErr:  c.err,
			})
			checkCode(t, o, 0)
			checkTook(t, o, 3*time.Second)
			if len(o.lines) != 2 {
				t.Errorf("the output has %d lines, want 2: %+v", len(o.lines), o.lines)
			}
			checkNote(t, o, "sent=3 in_time=2 undecided=1 slowest_in_time_ms=10")
			if !strings.Contains(o.log, c.says) {
				t.Errorf("the log does not hold %q:\n%s", c.says, o.log)
			}
			if strings.Contains(o.log, "Watch returned before the stop") {
				t.Errorf("the log says that Watch returned before the stop, which it did not:\n%s", o.log)
			}
		})
	}
}

// A stop that is there before the first due time sends nothing, even when
// the first due time is ready at the same moment.
func TestAStopBeforeTheStartSendsNothing(t *testing.T) {
	o := play(t, world{stopFirst: true})
	checkCode(t, o, 0)
	if len(o.lines) != 0 {
		t.Errorf("the output has %d lines, want none: %+v", len(o.lines), o.lines)
	}
	if o.sendCalls != 0 {
		t.Errorf("Send was called %d times, want none", o.sendCalls)
	}
	checkNote(t, o, "")
}

func TestABadSettingEndsBeforeTheFirstLine(t *testing.T) {
	for _, c := range []struct {
		deadline string
		holds    []string
	}{
		{"", []string{"PROBE_DEADLINE"}},
		{"9s", []string{"PROBE_DEADLINE", "10 s"}},
	} {
		t.Run("PROBE_DEADLINE="+c.deadline, func(t *testing.T) {
			o := play(t, world{
				env:    map[string]string{"PROBE_DEADLINE": c.deadline},
				stopAt: time.Second,
			})
			checkCode(t, o, 1)
			if len(o.lines) != 0 {
				t.Errorf("the output has %d lines, want none: %+v", len(o.lines), o.lines)
			}
			if o.sendCalls != 0 {
				t.Errorf("Send was called %d times, want none", o.sendCalls)
			}
			checkTook(t, o, 0)
			logLines := strings.Split(strings.TrimSuffix(o.log, "\n"), "\n")
			if len(logLines) != 1 || !strings.HasSuffix(o.log, "\n") || !strings.HasPrefix(o.log, "msgprobe: ") {
				t.Fatalf("the log is %q, want one line that begins %q", o.log, "msgprobe: ")
			}
			for _, h := range c.holds {
				if !strings.Contains(o.log, h) {
					t.Errorf("the log %q does not hold %q", o.log, h)
				}
			}
		})
	}
}

func TestUnknownAndRepeatedIdsChangeNoLine(t *testing.T) {
	o := play(t, world{
		seen:     seenAt(map[int][]time.Duration{1: {10 * ms, 20 * ms, 30 * ms}}),
		alsoSeen: map[time.Duration]string{40 * ms: "bbbbbbbb-00000001"},
		stopAt:   500 * ms,
	})
	checkCode(t, o, 0)
	checkLines(t, o.lines, lineWant{ok: true, ms: 10})
	checkNote(t, o, "sent=1 in_time=1 seen_again=1 unknown=1 slowest_in_time_ms=10")
}

func TestSendIsNeverCalledTwiceAtOnce(t *testing.T) {
	o := play(t, world{
		env:    map[string]string{"PROBE_EVERY": "100ms"},
		send:   func(int) (time.Duration, error) { return 250 * ms, nil },
		stopAt: 2050 * ms,
	})
	checkCode(t, o, 0)
	if o.atOnce != 1 {
		t.Errorf("at most %d calls of Send ran at once, want 1", o.atOnce)
	}
	checkTook(t, o, 2050*ms)
	checkNote(t, o, "sent=7 in_time=7 skipped=14 slowest_in_time_ms=10")
}

// Review Focus 1: a part's error that looks like an observation stays one
// line of log text.
func TestAPartsErrorStaysLogText(t *testing.T) {
	o := play(t, world{
		watchEnds: 500 * ms,
		watchErr:  errors.New("the answer was {\"ok\":false}\nsecond line"),
	})
	checkCode(t, o, 1)
	if !strings.HasSuffix(o.log, "\n") {
		t.Fatalf("the log %q does not end with a line end", o.log)
	}
	logLines := strings.Split(strings.TrimSuffix(o.log, "\n"), "\n")
	if len(logLines) != 3 {
		t.Fatalf("the log has %d lines, want 3:\n%s", len(logLines), o.log)
	}
	okBeforeColon := regexp.MustCompile(`"ok"\s*:`)
	for _, l := range logLines {
		if strings.HasPrefix(l, "{") || okBeforeColon.MatchString(l) || !strings.HasPrefix(l, "msgprobe:") {
			t.Errorf("the log line %q begins with {, holds \"ok\" before a colon, or does not begin msgprobe:", l)
		}
	}
}

// Review Focus 4: seen called from several goroutines at once judges each
// message once, with no data race under the race detector.
func TestSeenFromManyGoroutines(t *testing.T) {
	o := play(t, world{
		env:    map[string]string{"PROBE_EVERY": "100ms"},
		seenBy: 8,
		stopAt: 1050 * ms,
	})
	checkCode(t, o, 0)
	if len(o.lines) != 11 {
		t.Fatalf("the output has %d lines, want 11: %+v", len(o.lines), o.lines)
	}
	for i, l := range o.lines {
		if !*l.OK {
			t.Errorf("line %d is %+v, want ok", i+1, l)
		}
	}
	checkNote(t, o, "sent=11 in_time=11 seen_again=11 slowest_in_time_ms=10")
}

// capture points standard output and standard error at two files, and
// gives a func that points them back and reads what each file holds. It
// keeps Main's lines and log text out of the test's output, and lets the
// test read them. The testing package's own text is not moved: it keeps
// the standard output that it had when the tests began.
func capture(t *testing.T) func() (stdout, stderr string) {
	t.Helper()
	dir := t.TempDir()
	files := [2]*os.File{}
	for i, name := range []string{"stdout", "stderr"} {
		f, err := os.Create(dir + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		files[i] = f
	}
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = files[0], files[1]
	restore := func() { os.Stdout, os.Stderr = stdout, stderr }
	t.Cleanup(restore)
	return func() (string, string) {
		restore()
		var got [2]string
		for i, f := range files {
			b, err := os.ReadFile(f.Name())
			if err != nil {
				t.Fatal(err)
			}
			got[i] = string(b)
		}
		return got[0], got[1]
	}
}

// In real time: Main stops on the process's SIGTERM, after its wait for the
// messages in flight, and returns 0. The test takes SIGTERM on a channel of
// its own first, so that a signal sent before Main asks for it cannot end
// the test's process, and it sends SIGTERM every 50 ms until Main returns or
// 3 s pass.
func TestMainStopsOnSIGTERM(t *testing.T) {
	t.Setenv("PROBE_DEADLINE", "1s")
	t.Setenv("PROBE_EVERY", "10ms")
	held := make(chan os.Signal, 1)
	signal.Notify(held, syscall.SIGTERM)
	t.Cleanup(func() { signal.Stop(held) })
	read := capture(t)
	send := func(context.Context, string) error { return nil }
	watch := func(ctx context.Context, _ func(string)) error {
		<-ctx.Done()
		return nil
	}
	code := make(chan int, 1)
	go func() { code <- Main(send, watch) }()
	every := time.NewTicker(50 * ms)
	defer every.Stop()
	limit := time.After(3 * time.Second)
	var killErr error
	got, returned := -1, false
wait:
	for killErr == nil {
		select {
		case got = <-code:
			returned = true
			break wait
		case <-every.C:
			killErr = syscall.Kill(os.Getpid(), syscall.SIGTERM)
		case <-limit:
			break wait
		}
	}
	stdout, stderr := read()
	if killErr != nil {
		t.Fatal(killErr)
	}
	if !returned {
		t.Fatal("Main did not return within 3 s while SIGTERM was sent every 50 ms")
	}
	if got != 0 {
		t.Errorf("Main returned %d, want 0", got)
	}
	if l := lines(t, stdout); len(l) == 0 {
		t.Error("Main wrote no line to standard output")
	}
	if !strings.HasPrefix(stderr, "msgprobe: start deadline=1s every=10ms;") || !strings.Contains(stderr, "\nmsgprobe: done sent=") {
		t.Errorf("standard error does not hold the start line and the closing note:\n%s", stderr)
	}
}

func TestMainWithNoDeadline(t *testing.T) {
	t.Setenv("PROBE_DEADLINE", "")
	read := capture(t)
	var sent atomic.Bool
	send := func(context.Context, string) error {
		sent.Store(true)
		return nil
	}
	code := Main(send, func(context.Context, func(string)) error { return nil })
	stdout, stderr := read()
	if code != 1 {
		t.Errorf("Main returned %d, want 1", code)
	}
	if sent.Load() {
		t.Error("Main called Send")
	}
	if stdout != "" || !strings.HasPrefix(stderr, "msgprobe: PROBE_DEADLINE ") || strings.Count(stderr, "\n") != 1 {
		t.Errorf("standard output is %q and standard error %q; want nothing, and one line about PROBE_DEADLINE", stdout, stderr)
	}
}

// failingWriter fails every write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("the pipe is closed") }

// A write that fails, of a line or of log text, does not stop the probe: it
// runs to the stop and its wait, and returns 0.
func TestFailedWritesDoNotStopTheProbe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stop := make(chan struct{})
		time.AfterFunc(1500*ms, func() { close(stop) })
		env := func(name string) string { return map[string]string{"PROBE_DEADLINE": "5s", "PROBE_EVERY": "1s"}[name] }
		send := func(context.Context, string) error { return nil }
		watch := func(ctx context.Context, _ func(string)) error {
			<-ctx.Done()
			return nil
		}
		code := run(params{env: env, out: failingWriter{}, log: failingWriter{}, stop: stop, prefix: "aaaaaaaa"}, send, watch)
		if took := time.Since(t0); code != 0 || took != 6*time.Second {
			t.Errorf("run returned %d after %v, want 0 after 6s", code, took)
		}
	})
}
