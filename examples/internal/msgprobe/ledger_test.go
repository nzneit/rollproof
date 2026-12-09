package msgprobe

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// The three lines of the brief, for id1 whose Send was called at T0, the
// moment a synctest bubble starts.
const (
	okLine   = `{"ok":true,"t":"2000-01-01T00:00:00Z","ms":184,"lag":0}`
	lateLine = `{"ok":false,"t":"2000-01-01T00:00:00Z","class":"late","ms":5000,"lag":0,"detail":{"id":"aaaaaaaa-00000001"}}`
	sendLine = `{"ok":false,"t":"2000-01-01T00:00:00Z","class":"send","ms":12,"lag":0,"detail":{"id":"aaaaaaaa-00000001","error":"broker said no"}}`
)

const (
	id1 = "aaaaaaaa-00000001"
	id2 = "aaaaaaaa-00000002"
)

// line is one line of the contract (section 3) as the ledger may write it.
type line struct {
	OK     *bool             `json:"ok"`
	T      string            `json:"t"`
	Class  string            `json:"class"`
	Ms     *int64            `json:"ms"`
	Lag    *int64            `json:"lag"`
	Detail map[string]string `json:"detail"`
}

// lines decodes each line of out, and fails the test on a line that the
// contract's section 3 does not allow.
func lines(t *testing.T, out string) []line {
	t.Helper()
	if out == "" {
		return nil
	}
	if !strings.HasSuffix(out, "\n") {
		t.Fatalf("the output %q does not end with a line end", out)
	}
	var got []line
	for s := range strings.SplitSeq(strings.TrimSuffix(out, "\n"), "\n") {
		dec := json.NewDecoder(strings.NewReader(s))
		dec.DisallowUnknownFields()
		var l line
		if err := dec.Decode(&l); err != nil {
			t.Fatalf("the line %q is not a line of the contract: %v", s, err)
		}
		if dec.More() {
			t.Fatalf("the line %q holds more than one JSON object", s)
		}
		if l.OK == nil {
			t.Fatalf("the line %q has no ok", s)
		}
		if _, err := time.Parse(time.RFC3339Nano, l.T); err != nil {
			t.Fatalf("the line %q has a t that RFC 3339 cannot read: %v", s, err)
		}
		if l.Ms != nil && *l.Ms < 0 {
			t.Fatalf("the line %q has ms below 0", s)
		}
		if l.Lag != nil && *l.Lag < 0 {
			t.Fatalf("the line %q has lag below 0", s)
		}
		got = append(got, l)
	}
	return got
}

// fields gives the twelve fields of a closing note, and fails the test on a
// note with another number of fields, or one that does not begin
// "msgprobe: done ".
func fields(t *testing.T, note string) map[string]string {
	t.Helper()
	rest, found := strings.CutPrefix(note, "msgprobe: done ")
	if !found {
		t.Fatalf("the note %q does not begin %q", note, "msgprobe: done ")
	}
	parts := strings.Fields(rest)
	got := map[string]string{}
	for _, f := range parts {
		key, value, found := strings.Cut(f, "=")
		if !found {
			t.Fatalf("the note %q has the field %q, which is not key=value", note, f)
		}
		got[key] = value
	}
	if len(parts) != 12 || len(got) != 12 {
		t.Fatalf("the note %q has %d fields, %d of them distinct; want 12", note, len(parts), len(got))
	}
	return got
}

// wantNote checks that the note holds the fields of want, given as
// key=value, and 0 in every other field, and that sent is in_time + late +
// send_failed + undecided.
func wantNote(t *testing.T, note, want string) {
	t.Helper()
	got := fields(t, note)
	expected := map[string]string{}
	for key := range got {
		expected[key] = "0"
	}
	for f := range strings.FieldsSeq(want) {
		key, value, _ := strings.Cut(f, "=")
		if _, known := got[key]; !known {
			t.Fatalf("the note %q has no field %q", note, key)
		}
		expected[key] = value
	}
	for key, value := range expected {
		if got[key] != value {
			t.Errorf("the note %q has %s=%s, want %s", note, key, got[key], value)
		}
	}
	number := func(key string) int {
		n, err := strconv.Atoi(got[key])
		if err != nil {
			t.Fatalf("the note %q has %s=%q, which is not a number", note, key, got[key])
		}
		return n
	}
	if sent, sum := number("sent"), number("in_time")+number("late")+number("send_failed")+number("undecided"); sent != sum {
		t.Errorf("the note %q has sent=%d, but in_time + late + send_failed + undecided is %d", note, sent, sum)
	}
}

func wantOut(t *testing.T, out *bytes.Buffer, want ...string) {
	t.Helper()
	lines(t, out.String())
	expected := ""
	for _, w := range want {
		expected += w + "\n"
	}
	if out.String() != expected {
		t.Errorf("the output is\n%s\nwant\n%s", out.String(), expected)
	}
}

func TestLedgerSeenInTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		l.open(id1, time.Now())
		time.Sleep(184 * time.Millisecond)
		l.seen(id1)
		wantOut(t, &out, okLine)
		time.Sleep(10 * time.Second)
		wantOut(t, &out, okLine)
		wantNote(t, l.note(), "sent=1 in_time=1 slowest_in_time_ms=184")
	})
}

func TestLedgerLate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		l.open(id1, time.Now())
		l.sendReturned(id1, nil)
		time.Sleep(5 * time.Second)
		synctest.Wait()
		wantOut(t, &out, lateLine)
		wantNote(t, l.note(), "sent=1 late=1 never_handled=1")
	})
}

// The deadline is newLedger's argument, and the line of the class late
// carries it as its ms.
func TestLedgerDeadlineIsItsArgument(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 2*time.Second)
		l.open(id1, time.Now())
		l.sendReturned(id1, nil)
		time.Sleep(2*time.Second - time.Millisecond)
		synctest.Wait()
		// The note takes the ledger's lock, so it reads safely while the
		// deadline's timer may still write.
		wantNote(t, l.note(), "sent=1 undecided=1")
		time.Sleep(time.Millisecond)
		synctest.Wait()
		wantOut(t, &out, strings.Replace(lateLine, `"ms":5000`, `"ms":2000`, 1))
		wantNote(t, l.note(), "sent=1 late=1 never_handled=1")
	})
}

func TestLedgerLateThenSeen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		l.open(id1, time.Now())
		l.sendReturned(id1, nil)
		time.Sleep(5 * time.Second)
		synctest.Wait()
		time.Sleep(1100 * time.Millisecond)
		l.seen(id1)
		wantOut(t, &out, lateLine)
		wantNote(t, l.note(), "sent=1 late=1 late_then_handled=1 slowest_late_ms=6100")
	})
}

func TestLedgerSendFailed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		l.open(id1, time.Now())
		time.Sleep(12 * time.Millisecond)
		l.sendReturned(id1, errors.New("broker said no"))
		wantOut(t, &out, sendLine)
		l.seen(id1)
		time.Sleep(5 * time.Second)
		wantOut(t, &out, sendLine)
		wantNote(t, l.note(), "sent=1 send_failed=1")
	})
}

func TestLedgerSendStillRunsAtTheDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		l.open(id1, time.Now())
		time.Sleep(5 * time.Second)
		synctest.Wait()
		l.sendReturned(id1, nil)
		got := lines(t, out.String())
		if len(got) != 1 {
			t.Fatalf("the output has %d lines, want 1:\n%s", len(got), out.String())
		}
		if g := got[0]; *g.OK || g.Class != "send" || *g.Ms != 5000 || g.Detail["error"] != "Send had not returned when the deadline passed" || g.Detail["id"] != id1 {
			t.Errorf("the line is %s, want class send, ms 5000, the id %s and the error %q", out.String(), id1, "Send had not returned when the deadline passed")
		}
		wantNote(t, l.note(), "sent=1 send_failed=1")
	})
}

func TestLedgerSeenBeforeSendReturns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		l.open(id1, time.Now())
		time.Sleep(100 * time.Millisecond)
		l.seen(id1)
		l.sendReturned(id1, errors.New("x"))
		got := lines(t, out.String())
		if len(got) != 1 {
			t.Fatalf("the output has %d lines, want 1:\n%s", len(got), out.String())
		}
		if g := got[0]; !*g.OK || *g.Ms != 100 {
			t.Errorf("the line is %s, want ok true and ms 100", out.String())
		}
		wantNote(t, l.note(), "sent=1 in_time=1 slowest_in_time_ms=100")
	})
}

func TestLedgerLag(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		t0 := time.Now()
		time.Sleep(30 * time.Millisecond)
		l.open(id1, t0)
		l.seen(id1)
		l.open(id2, time.Now().Add(time.Second))
		l.seen(id2)
		got := lines(t, out.String())
		if len(got) != 2 {
			t.Fatalf("the output has %d lines, want 2:\n%s", len(got), out.String())
		}
		if *got[0].Lag != 30 || got[0].T != "2000-01-01T00:00:00.03Z" {
			t.Errorf("the first line is %+v, want lag 30 and t 2000-01-01T00:00:00.03Z", got[0])
		}
		if *got[1].Lag != 0 {
			t.Errorf("the second line has lag %d, want 0", *got[1].Lag)
		}
		wantNote(t, l.note(), "sent=2 in_time=2")
	})
}

func TestLedgerUnknownAndSeenAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		l.open(id1, time.Now())
		l.seen(id1)
		l.seen(id1)
		l.seen(id1)
		l.seen("zzzzzzzz-00000001")
		l.seen("")
		if got := lines(t, out.String()); len(got) != 1 {
			t.Errorf("the output has %d lines, want 1:\n%s", len(got), out.String())
		}
		wantNote(t, l.note(), "sent=1 in_time=1 seen_again=1 unknown=2")
	})
}

// A sendReturned for an id that was never opened writes nothing and counts
// nothing.
func TestLedgerSendReturnedUnknown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		l.sendReturned("zzzzzzzz-00000001", errors.New("broker said no"))
		l.sendReturned("", nil)
		wantOut(t, &out)
		wantNote(t, l.note(), "")
	})
}

// At the very moment of the deadline, the deadline decides, whether its
// timer or a call of seen or sendReturned comes first.
func TestLedgerAtTheDeadline(t *testing.T) {
	t.Run("seen", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var out bytes.Buffer
			l := newLedger(&out, 5*time.Second)
			l.open(id1, time.Now())
			l.sendReturned(id1, nil)
			time.Sleep(5 * time.Second)
			l.seen(id1)
			synctest.Wait()
			wantOut(t, &out, lateLine)
			wantNote(t, l.note(), "sent=1 late=1 late_then_handled=1 slowest_late_ms=5000")
		})
	})
	t.Run("sendReturned", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var out bytes.Buffer
			l := newLedger(&out, 5*time.Second)
			l.open(id1, time.Now())
			time.Sleep(5 * time.Second)
			l.sendReturned(id1, errors.New("broker said no"))
			synctest.Wait()
			got := lines(t, out.String())
			if len(got) != 1 {
				t.Fatalf("the output has %d lines, want 1:\n%s", len(got), out.String())
			}
			if g := got[0]; g.Class != "send" || *g.Ms != 5000 || g.Detail["error"] != "Send had not returned when the deadline passed" {
				t.Errorf("the line is %s, want class send, ms 5000 and the error %q", out.String(), "Send had not returned when the deadline passed")
			}
			wantNote(t, l.note(), "sent=1 send_failed=1")
		})
	})
}

func TestLedgerSettled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		select {
		case <-l.settled():
		default:
			t.Fatal("settled() is open with nothing opened, want it closed")
		}
		l.open(id1, time.Now())
		l.open(id2, time.Now())
		ch := l.settled()
		l.seen(id1)
		select {
		case <-ch:
			t.Fatal("settled() is closed after seen(id1), want it open while id2 has no decision")
		default:
		}
		time.Sleep(5 * time.Second)
		synctest.Wait()
		select {
		case <-ch:
		default:
			t.Fatal("settled() is open after id2's deadline, want it closed")
		}
		wantNote(t, l.note(), "sent=2 in_time=1 send_failed=1")
	})
}

func TestLedgerNote(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		const want = "msgprobe: done sent=0 in_time=0 late=0 late_then_handled=0 never_handled=0 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=0 slowest_late_ms=0"
		if got := l.note(); got != want {
			t.Errorf("the note of a new ledger is\n%q, want\n%q", got, want)
		}
		wantNote(t, l.note(), "")
		l.open(id1, time.Now())
		l.skip()
		l.skip()
		wantNote(t, l.note(), "sent=1 skipped=2 undecided=1")
	})
}

// writeRecorder keeps each call of Write.
type writeRecorder struct {
	mu    sync.Mutex
	calls [][]byte
}

func (w *writeRecorder) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = append(w.calls, bytes.Clone(p))
	return len(p), nil
}

func TestLedgerWritesEachLineInOneWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out writeRecorder
		l := newLedger(&out, 5*time.Second)
		for _, id := range []string{id1, id2, "aaaaaaaa-00000003"} {
			l.open(id, time.Now())
			l.seen(id)
		}
		if len(out.calls) != 3 {
			t.Fatalf("Write was called %d times, want 3: %q", len(out.calls), out.calls)
		}
		for _, c := range out.calls {
			if bytes.Count(c, []byte("\n")) != 1 || !bytes.HasSuffix(c, []byte("\n")) {
				t.Errorf("Write was called with %q, want one whole line that ends with a line end", c)
			}
			if got := lines(t, string(c)); len(got) != 1 || !*got[0].OK {
				t.Errorf("Write was called with %q, want one ok line", c)
			}
		}
		wantNote(t, l.note(), "sent=3 in_time=3")
	})
}

// Review Focus 4: seen called from several goroutines at once judges each
// message once, with no data race under the floor's race detector.
func TestLedgerSeenFromManyGoroutines(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		l := newLedger(&out, 5*time.Second)
		var ids []string
		for seq := 1; seq <= 100; seq++ {
			id := newID("aaaaaaaa", seq)
			ids = append(ids, id)
			l.open(id, time.Now())
		}
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				for _, id := range ids {
					l.seen(id)
				}
			})
		}
		wg.Wait()
		got := lines(t, out.String())
		if len(got) != 100 {
			t.Fatalf("the output has %d lines, want 100", len(got))
		}
		for _, g := range got {
			if !*g.OK {
				t.Errorf("a line is %+v, want ok true", g)
			}
		}
		wantNote(t, l.note(), "sent=100 in_time=100 seen_again=100")
	})
}
