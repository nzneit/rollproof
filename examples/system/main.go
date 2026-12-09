// The sample system: one program that plays a team's consumer in every
// example. One instance is one pod. Its environment says which queue it
// consumes, where a handled message shows, which fault it has, and whether
// it consumes only while it holds a lease. It hides the client's calls. It
// connects once and ends when the broker goes.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// How many unacknowledged messages the broker sends ahead to the consumer.
const prefetch = 10

// How long one call of the trace call may take.
const callTimeout = 10 * time.Second

func main() {
	os.Exit(run(os.Getenv, ":8080"))
}

// run is the program, with its environment and the address of /readyz
// passed in. It returns the exit code: 0 after a stop by SIGTERM, and 1
// after any error, such as a bad setting, a broker that is not there or
// one that went away, or a lease that was lost. Every line that it writes
// goes to the standard logger.
func run(env func(string) string, addr string) int {
	s, err := readSettings(env)
	var g gate
	if err == nil {
		g, err = gateOf(s)
	}
	if err != nil {
		log.Printf("system: %v", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	if err := serve(ctx, s, addr, g); err != nil {
		log.Printf("system: %v", err)
		return 1
	}
	log.Printf("system: stopped")
	return 0
}

// A gate runs work for the pod until ctx ends: at once, or only while the
// pod holds the lease. It returns work's error, or its own.
type gate func(ctx context.Context, work func(context.Context) error) error

// gateOf is the gate of s. Without LEADER it runs work at once. With it,
// it runs lead with a client of the cluster from the pod's own service
// account.
func gateOf(s settings) (gate, error) {
	if !s.leader {
		return func(ctx context.Context, work func(context.Context) error) error { return work(ctx) }, nil
	}
	cfg, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("make a client of the cluster from the pod's service account: %w", err)
	}
	client, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("make a client of the cluster from the pod's service account: %w", err)
	}
	return func(ctx context.Context, work func(context.Context) error) error {
		return lead(ctx, client, s, work)
	}, nil
}

// serve answers /readyz on addr, connects to the broker once, and consumes
// through g until ctx ends. A nil error means that the consumer stopped
// and the connection closed. An error that names the broker names it as
// host and port, never by its URL, which holds the login.
func serve(ctx context.Context, s settings, addr string, g gate) error {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen for /readyz: %w", err)
	}
	var conn atomic.Pointer[amqp.Connection]
	srv := &http.Server{
		Handler:           readyz(func() bool { return isOpen(conn.Load()) }),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go serveReady(srv, ln)
	// The process ends when serve returns, so a listener that fails to
	// close leaves nothing behind.
	defer func() { _ = srv.Close() }()

	broker := brokerAddr(s.url)
	c, err := amqp.Dial(s.url)
	if err != nil {
		return fmt.Errorf("connect to the broker at %s: %w", broker, err)
	}
	conn.Store(c)
	log.Printf("system: connected to the broker at %s; consuming from %s", broker, s.queue)
	if err := attach(ctx, c, s, broker, g); err != nil {
		// The broker puts back what was not acknowledged when the
		// process's connection ends.
		return err
	}
	if err := c.Close(); err != nil {
		return fmt.Errorf("close the connection to the broker at %s: %w", broker, err)
	}
	return nil
}

// attach opens the channel on c and runs work on it through g until g
// returns or c closes by itself.
func attach(ctx context.Context, c *amqp.Connection, s settings, broker string, g gate) error {
	closed := c.NotifyClose(make(chan *amqp.Error, 1))
	ch, err := open(c, s)
	if err != nil {
		return fmt.Errorf("open a channel on the broker at %s: %w", broker, err)
	}
	show := traceOf(ch, s)
	done := make(chan error, 1)
	go func() {
		done <- g(ctx, func(ctx context.Context) error { return workError(broker, work(ctx, ch, s, show)) })
	}()
	select {
	case err := <-done:
		return err
	case e := <-closed:
		return connectionClosed(broker, e)
	}
}

// open opens one channel on c, declares the queues of s and sets the
// prefetch.
func open(c *amqp.Connection, s settings) (*amqp.Channel, error) {
	ch, err := c.Channel()
	if err != nil {
		return nil, err
	}
	if err := declare(ch, queuesOf(s)); err != nil {
		return nil, err
	}
	if err := ch.Qos(prefetch, 0, false); err != nil {
		return nil, fmt.Errorf("set the prefetch: %w", err)
	}
	return ch, nil
}

// The one call of the client's channel that declares a queue, so that a
// test can see its flags.
type declarer interface {
	QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error)
}

// declare declares each queue durable, neither deleted with its last
// consumer nor exclusive, and waits for the broker's answer. RabbitMQ 4
// refuses a queue that is neither durable nor exclusive, and an exclusive
// queue cannot be shared by the pods. The probe declares the same queues
// with the same flags, or the broker refuses the second declare.
func declare(ch declarer, queues []string) error {
	for _, q := range queues {
		if _, err := ch.QueueDeclare(q, true, false, false, false, nil); err != nil {
			return fmt.Errorf("declare the queue %s: %w", q, err)
		}
	}
	return nil
}

// queuesOf is the queue that s consumes, and its queue of results with
// the trace publish.
func queuesOf(s settings) []string {
	if s.trace == tracePublish {
		return []string{s.queue, s.resultQueue}
	}
	return []string{s.queue}
}

// traceOf is the trace that s names: publish through ch, or call.
func traceOf(ch publisher, s settings) trace {
	if s.trace == traceCall {
		return callTrace(&http.Client{Timeout: callTimeout}, s.callURL, s.idFrom)
	}
	return publishTrace(ch, s.resultQueue, s.idFrom)
}

// Answers 200 when the broker's connection is open, and 503 otherwise:
// before the dial, and after the connection closed.
func readyz(open func() bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if open() {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	return mux
}

// isOpen reports whether c is open: nil, before the dial, is not.
func isOpen(c *amqp.Connection) bool {
	return c != nil && !c.IsClosed()
}

// serveReady serves /readyz on ln until srv is closed, and logs any other
// end.
func serveReady(srv *http.Server, ln net.Listener) {
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		log.Printf("system: /readyz stopped: %v", err)
	}
}

// brokerAddr is the host and port of url, without the login.
func brokerAddr(url string) string {
	u, err := amqp.ParseURI(url)
	if err != nil {
		// readSettings refuses such a URL; this text keeps the login out
		// all the same.
		return "a broker whose URL does not parse"
	}
	return net.JoinHostPort(u.Host, strconv.Itoa(u.Port))
}

// workError is work's error with the broker's host and port, or nil.
func workError(broker string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("consume on the broker at %s: %w", broker, err)
}

// connectionClosed is the error for a connection to broker that closed by
// itself; e is nil when it closed with no reason.
func connectionClosed(broker string, e *amqp.Error) error {
	if e == nil {
		return fmt.Errorf("the connection to the broker at %s closed", broker)
	}
	return fmt.Errorf("the connection to the broker at %s closed: %w", broker, e)
}
