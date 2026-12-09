// Example 2's probe, and the file that a team starts from when its system
// shows a handled message by a call to another service. The probe is that
// service. It reads AMQP_URL, and listens on port 8080.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"rollproof-examples/internal/msgprobe"
	"strconv"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// The queue of the test messages.
const newQueue = "orders.new"

// How long the server, at the stop, waits for the calls that it is still
// answering.
const shutdownLimit = time.Second

func main() {
	url := os.Getenv("AMQP_URL")
	ch, err := connect(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "probe: %v\n", err)
		os.Exit(1)
	}
	os.Exit(msgprobe.Main(send(ch, newQueue, url), watch(":8080")))
}

// connect dials the broker of url, opens a channel and declares the queue
// of the test messages as the system does. Its errors are brokerErrors.
// The process's end closes the connection.
func connect(url string) (*amqp.Channel, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, brokerError(url, fmt.Errorf("connect: %w", err))
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, brokerError(url, fmt.Errorf("open a channel: %w", err))
	}
	// Durable, neither deleted with its last consumer nor exclusive:
	// RabbitMQ 4 refuses a queue that is neither durable nor exclusive, and
	// an exclusive queue cannot be shared. These are the system's flags, or
	// the broker refuses the second declare.
	if _, err := ch.QueueDeclare(newQueue, true, false, false, false, nil); err != nil {
		return nil, brokerError(url, fmt.Errorf("declare the queue %s: %w", newQueue, err))
	}
	return ch, nil
}

// The one call of the client's channel that send uses, so that a test can
// stand in for a broker.
type publisher interface {
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error
}

// A Send that publishes one test message to queue through the default
// exchange: CorrelationId is the id, and the body is {"order":"ID"}. Its
// error is a brokerError. It is example 1's, copied so that each example's
// folder stands alone (decision 18).
func send(ch publisher, queue, url string) msgprobe.Send {
	return func(ctx context.Context, id string) error {
		// A struct of one string always encodes.
		body, _ := json.Marshal(struct {
			Order string `json:"order"`
		}{id})
		msg := amqp.Publishing{ContentType: "application/json", CorrelationId: id, Body: body}
		if err := ch.PublishWithContext(ctx, "", queue, false, false, msg); err != nil {
			return brokerError(url, fmt.Errorf("publish to %s: %w", queue, err))
		}
		return nil
	}
}

// The service that the system calls. A POST to /handled with the header
// X-Message-Id calls seen with the header's value and answers 204. Any
// other request gets an answer from 400 to 499, and calls nothing.
func handled(seen func(id string)) http.Handler {
	mux := http.NewServeMux()
	// The mux answers 405 to another method on /handled, and 404 to
	// another path.
	mux.HandleFunc("POST /handled", func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Message-Id")
		if id == "" {
			http.Error(w, "the call has no header X-Message-Id", http.StatusBadRequest)
			return
		}
		seen(id)
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// A Watch that serves handled on addr until ctx ends, then shuts the
// server down and returns nil. A server that cannot listen is an error.
// The server writes no log.
func watch(addr string) msgprobe.Watch {
	return func(ctx context.Context, seen func(id string)) error {
		ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
		if err != nil {
			return fmt.Errorf("listen for the system's calls: %w", err)
		}
		srv := &http.Server{
			Handler:           handled(seen),
			ReadHeaderTimeout: 5 * time.Second,
			ErrorLog:          log.New(io.Discard, "", 0),
		}
		served := make(chan error, 1)
		go func() { served <- srv.Serve(ln) }()
		select {
		case <-ctx.Done():
		case err := <-served:
			// Serve returns only with an error, and before Shutdown only
			// when it can no longer accept a call.
			return fmt.Errorf("serve the system's calls: %w", err)
		}
		// ctx ends when the core has judged every message, so a call that
		// is still answered at shutdownLimit counts for nothing. Shutdown's
		// error says only that, and the process ends next.
		stop, cancel := context.WithTimeout(context.Background(), shutdownLimit)
		defer cancel()
		_ = srv.Shutdown(stop)
		return nil
	}
}

// An error that names the broker of url as host and port and carries
// err's text, with url's login, and its password where it stands alone,
// replaced by *** in that text.
func brokerError(url string, err error) error {
	broker := "a broker whose URL does not parse"
	logins := []string{login(url)}
	if u, perr := amqp.ParseURI(url); perr == nil {
		broker = net.JoinHostPort(u.Host, strconv.Itoa(u.Port))
		logins = append(logins, u.Password)
	}
	text := err.Error()
	for _, l := range logins {
		if l != "" {
			text = strings.ReplaceAll(text, l, "***")
		}
	}
	return fmt.Errorf("the broker at %s: %s", broker, text)
}

// login is url's login as url writes it, with its @, or "" when url has
// none.
func login(url string) string {
	_, rest, found := strings.Cut(url, "://")
	if !found {
		rest = url
	}
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		rest = rest[:i]
	}
	if i := strings.LastIndex(rest, "@"); i >= 0 {
		return rest[:i+1]
	}
	return ""
}
