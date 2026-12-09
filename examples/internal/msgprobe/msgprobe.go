package msgprobe

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// Puts one test message that carries id into the system under test. The
// core calls it from one goroutine and never twice at once. ctx ends at
// the message's deadline. An error means that the message was not sent.
type Send func(ctx context.Context, id string) error

// Reads the trace and calls seen with the id of each handled message until
// ctx ends. seen takes any id, any number of times, from any goroutine.
// ctx ends only when the core's wait at the stop is over. A return before
// the tool asked the probe to stop means the trace can no longer be read.
type Watch func(ctx context.Context, seen func(id string)) error

// Runs the probe until the tool stops it with SIGTERM, and returns the
// process's exit code: 0 after that stop, 1 after a bad setting or after a
// Watch that returned before it. It reads PROBE_DEADLINE and PROBE_EVERY
// and writes the contract's lines to standard output.
func Main(send Send, watch Watch) int {
	// NotifyContext calls signal.Notify for SIGTERM, and its cancel calls
	// signal.Stop.
	sigterm, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer cancel()
	return run(params{
		env:    os.Getenv,
		out:    os.Stdout,
		log:    os.Stderr,
		stop:   sigterm.Done(),
		prefix: newPrefix(),
	}, send, watch)
}
