// Example 1's probe, and the file that a team starts from: the two parts
// for a system that takes messages from a queue and publishes a result.
// It reads AMQP_URL. The two queues' names are constants at its top.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"rollproof-examples/internal/msgprobe"
	"strconv"
	"strings"

	amqp "github.com/rabbitmq/amqp091-go"
)

// The queue of the test messages, and the queue of the system's results.
const (
	newQueue  = "orders.new"
	doneQueue = "orders.done"
)

func main() {
	url := os.Getenv("AMQP_URL")
	ch, results, err := connect(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "probe: %v\n", err)
		os.Exit(1)
	}
	os.Exit(msgprobe.Main(send(ch, newQueue, url), watch(results, url)))
}

// connect dials the broker of url, declares both queues as the system
// does, and consumes the results, acknowledged by the broker itself. Its
// errors are brokerErrors. The process's end closes the connection.
func connect(url string) (*amqp.Channel, <-chan amqp.Delivery, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, nil, brokerError(url, fmt.Errorf("connect: %w", err))
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, nil, brokerError(url, fmt.Errorf("open a channel: %w", err))
	}
	for _, q := range []string{newQueue, doneQueue} {
		// Durable, neither deleted with its last consumer nor exclusive:
		// RabbitMQ 4 refuses a queue that is neither durable nor exclusive,
		// and an exclusive queue cannot be shared. These are the system's
		// flags, or the broker refuses the second declare.
		if _, err := ch.QueueDeclare(q, true, false, false, false, nil); err != nil {
			return nil, nil, brokerError(url, fmt.Errorf("declare the queue %s: %w", q, err))
		}
	}
	results, err := ch.Consume(doneQueue, "", true, false, false, false, nil)
	if err != nil {
		return nil, nil, brokerError(url, fmt.Errorf("consume from %s: %w", doneQueue, err))
	}
	return ch, results, nil
}

// The one call of the client's channel that send uses, so that a test can
// stand in for a broker.
type publisher interface {
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error
}

// A Send that publishes one test message to queue through the default
// exchange: CorrelationId is the id, and the body is {"order":"ID"}. Its
// error is a brokerError.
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

// A Watch that calls seen with the CorrelationId of each result until ctx
// ends, and then returns nil. When results closes first, it returns a
// brokerError.
func watch(results <-chan amqp.Delivery, url string) msgprobe.Watch {
	return func(ctx context.Context, seen func(id string)) error {
		for {
			select {
			case <-ctx.Done():
				return nil
			case d, open := <-results:
				if !open {
					return brokerError(url, errors.New("the results stopped: the channel or the connection closed"))
				}
				seen(d.CorrelationId)
			}
		}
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
