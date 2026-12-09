package msgprobe

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"
)

// What Main takes from the process, so that a test can stand in for it:
// the environment, where the contract's lines and the log text go, a
// channel that is closed when the tool asks for the stop, and the ids'
// first part.
type params struct {
	env      func(string) string
	out, log io.Writer
	stop     <-chan struct{}
	prefix   string
}

// Main, with the process's parts passed in. It returns Main's exit code.
// It waits neither for Watch to return nor for a Send that still runs.
func run(p params, send Send, watch Watch) int {
	s, err := readSettings(p.env)
	if err != nil {
		logf(p.log, "msgprobe: %s", oneLine(err.Error()))
		return 1
	}
	logf(p.log, "msgprobe: start deadline=%v every=%v; the configuration must set limits.silence above %v and limits.settle to %v or more",
		s.deadline, s.every, s.deadline+s.every, s.deadline)

	l := newLedger(p.out, s.deadline)
	watchCtx, endWatch := context.WithCancel(context.Background())
	defer endWatch()
	watchDone := make(chan error, 1)
	go func() { watchDone <- watch(watchCtx, l.seen) }()

	ids, idle := make(chan string), make(chan struct{}, 1)
	idle <- struct{}{}
	go callSend(l, send, s.deadline, ids, idle)
	early, watchErr := sendAtRate(p, s.every, l, ids, idle, watchDone)
	close(ids)
	code := 0
	if early {
		logf(p.log, "msgprobe: %s", watchReturned(watchErr))
		code = 1
	} else {
		select {
		case <-l.settled():
		case <-watchDone: //nolint:errcheck // after the stop, Watch's return only ends the wait (spec, 6, "Faults"); the contract judges no exit then
		}
	}
	endWatch()
	logf(p.log, "%s", l.note())
	return code
}

// sendAtRate hands the next id to the goroutine that calls Send at each due
// time: now, and then every every. A due time at which that goroutine is
// not idle is a skip, and uses no number. Each id is opened before it is
// handed over. It returns at the stop, or when Watch returns, and then
// reports whether Watch returned, with its error.
func sendAtRate(p params, every time.Duration, l *ledger, ids chan<- string, idle <-chan struct{}, watchDone <-chan error) (early bool, watchErr error) {
	start := time.Now()
	timer := time.NewTimer(0)
	defer timer.Stop()
	seq := 0
	for k := 0; ; k++ {
		due := start.Add(time.Duration(k) * every)
		timer.Reset(time.Until(due))
		select {
		case <-p.stop:
			return false, nil
		case err := <-watchDone:
			return true, err
		case <-timer.C:
		}
		select {
		case <-idle:
			seq++
			id := newID(p.prefix, seq)
			l.open(id, due)
			ids <- id
		default:
			l.skip()
		}
	}
}

// callSend calls send for each id, one at a time, until ids is closed,
// and puts a value on idle, which holds one, each time send has returned.
// send's ctx ends at the id's deadline. A panic of send is not recovered.
func callSend(l *ledger, send Send, deadline time.Duration, ids <-chan string, idle chan<- struct{}) {
	for id := range ids {
		ctx, cancel := context.WithTimeout(context.Background(), deadline)
		err := send(ctx, id)
		cancel()
		l.sendReturned(id, err)
		idle <- struct{}{}
	}
}

// watchReturned is the log text for a Watch that returned before the stop
// with err.
func watchReturned(err error) string {
	if err == nil {
		return "Watch returned before the stop with no error"
	}
	return "Watch returned before the stop: " + oneLine(err.Error())
}

// oneLine makes a part's text one line of log text that holds no "ok"
// before a colon, so that the tool never reads it as an observation: each
// line end becomes a space and each " becomes '.
func oneLine(text string) string {
	return lineEndsAndQuotes.Replace(text)
}

var lineEndsAndQuotes = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", `"`, "'")

// logf writes one line of log text. A failed write is dropped: the log is
// evidence only, and the probe has nowhere else to report it.
func logf(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format+"\n", a...)
}
