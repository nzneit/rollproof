package msgprobe

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"
)

// notReturned is the error text of the line of the class send for a message
// whose Send was still running when its deadline passed.
const notReturned = "Send had not returned when the deadline passed"

// ledger judges the messages of one run. newLedger makes one.
type ledger struct {
	out      io.Writer
	deadline time.Duration

	// mu guards everything below, and is held while a line is written, so
	// the lines stand in the order of their decisions.
	mu       sync.Mutex
	messages map[string]*message
	// waiting is closed, and set to nil, when the last open id is decided.
	waiting chan struct{}

	sent, inTime, late, lateThenHandled, sendFailed int
	skipped, seenAgain, unknown                     int
	slowestInTime, slowestLate                      time.Duration
}

// message is what the ledger knows of one id.
type message struct {
	start    time.Time     // when Send was called
	lag      time.Duration // how late Send was called, 0 or more
	timer    *time.Timer   // the deadline
	returned bool          // Send has returned; until then the deadline's line is of the class send
	decided  bool          // the id has its line
	late     bool          // the id's line is of the class late
	seen     int           // calls of seen for the id
}

// observation is one line of the contract, its names in the order that the
// contract's examples write them.
type observation struct {
	OK     bool               `json:"ok"`
	T      string             `json:"t"`
	Class  string             `json:"class,omitempty"`
	Ms     int64              `json:"ms"`
	Lag    int64              `json:"lag"`
	Detail *observationDetail `json:"detail,omitempty"`
}

type observationDetail struct {
	ID    string `json:"id"`
	Error string `json:"error,omitempty"`
}

// The record of every message of one run, and the one writer of the
// contract's lines. Each id gets one line at most, in one write to out,
// and the first decision for an id stands. Safe for concurrent use.
func newLedger(out io.Writer, deadline time.Duration) *ledger {
	return &ledger{out: out, deadline: deadline, messages: map[string]*message{}}
}

// Records that Send is called for id now, and starts id's deadline. due is
// when the send was scheduled; the time since due is the line's lag, 0
// when due is not past. Call it once for an id, before Send.
func (l *ledger) open(id string, due time.Time) {
	now := time.Now()
	m := &message{start: now, lag: max(now.Sub(due), 0)}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.messages[id] = m
	l.sent++
	m.timer = time.AfterFunc(l.deadline, func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.expire(id, m)
	})
}

// Records that Send returned for id. With no decision for id yet, a
// return at or after id's deadline writes the line of the class send with
// notReturned's text, and an error before it writes the line of the class
// send with the error's text. Anything else writes nothing.
func (l *ledger) sendReturned(id string, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	m, known := l.messages[id]
	if !known {
		return
	}
	took := time.Since(m.start)
	if took >= l.deadline {
		// The deadline passed before Send returned, even if its timer has
		// not run yet.
		l.expire(id, m)
	}
	m.returned = true
	if err != nil && !m.decided {
		l.decide(id, m, "send", took, err.Error())
	}
}

// Records that the trace showed id. With no decision for id yet it writes
// the ok line before id's deadline, and at or after it the line that the
// deadline writes: late, or send when Send has not returned. A second call
// for an id, or an id that was never opened, the empty id included, only
// counts.
func (l *ledger) seen(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	m, known := l.messages[id]
	if !known {
		l.unknown++
		return
	}
	took := time.Since(m.start)
	if took >= l.deadline {
		// Seen at or after the deadline is late, even if the deadline's
		// timer has not run yet.
		l.expire(id, m)
	}
	m.seen++
	if m.seen == 2 {
		l.seenAgain++
	}
	switch {
	case m.seen > 1:
	case !m.decided:
		l.decide(id, m, "", took, "")
	case m.late:
		l.lateThenHandled++
		l.slowestLate = max(l.slowestLate, took)
	}
}

// Counts one send that was due and was not made.
func (l *ledger) skip() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.skipped++
}

// A channel that is closed once every opened id has a decision. Call it
// after the last open.
func (l *ledger) settled() <-chan struct{} {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.undecided() == 0 {
		done := make(chan struct{})
		close(done)
		return done
	}
	if l.waiting == nil {
		l.waiting = make(chan struct{})
	}
	return l.waiting
}

// The closing note: msgprobe: done, then twelve fields as key=value, on
// one line with no line end.
func (l *ledger) note() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return fmt.Sprintf("msgprobe: done sent=%d in_time=%d late=%d late_then_handled=%d never_handled=%d"+
		" send_failed=%d skipped=%d seen_again=%d unknown=%d undecided=%d slowest_in_time_ms=%d slowest_late_ms=%d",
		l.sent, l.inTime, l.late, l.lateThenHandled, l.late-l.lateThenHandled,
		l.sendFailed, l.skipped, l.seenAgain, l.unknown, l.undecided(),
		l.slowestInTime.Milliseconds(), l.slowestLate.Milliseconds())
}

// undecided counts the opened ids with no line. l.mu is held.
func (l *ledger) undecided() int {
	return l.sent - l.inTime - l.late - l.sendFailed
}

// expire decides m as its deadline does, when it has no decision yet: late
// when Send has returned, and send when it has not. l.mu is held.
func (l *ledger) expire(id string, m *message) {
	switch {
	case m.decided:
	case m.returned:
		l.decide(id, m, "late", l.deadline, "")
	default:
		l.decide(id, m, "send", l.deadline, notReturned)
	}
}

// decide gives m, which has no decision yet, its one line: ok when class is
// empty, and otherwise a failure of class, with errText in its detail when
// it is not empty. took is the line's ms. l.mu is held.
func (l *ledger) decide(id string, m *message, class string, took time.Duration, errText string) {
	m.decided = true
	m.timer.Stop()
	o := observation{
		OK:  class == "",
		T:   m.start.UTC().Format(time.RFC3339Nano),
		Ms:  took.Milliseconds(),
		Lag: m.lag.Milliseconds(),
	}
	switch class {
	case "":
		l.inTime++
		l.slowestInTime = max(l.slowestInTime, took)
	case "late":
		m.late = true
		l.late++
		o.Class, o.Detail = class, &observationDetail{ID: id}
	default:
		l.sendFailed++
		o.Class, o.Detail = class, &observationDetail{ID: id, Error: errText}
	}
	b, _ := json.Marshal(o) //nolint:errchkjson // an observation holds a bool, strings and integers alone, which Marshal always encodes
	// A failed write loses that line; when every write fails, the tool sees
	// silence, which makes the window not verified. The ledger has nowhere
	// else to report it.
	_, _ = l.out.Write(append(b, '\n'))
	if l.undecided() == 0 && l.waiting != nil {
		close(l.waiting)
		l.waiting = nil
	}
}
