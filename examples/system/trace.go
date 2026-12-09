package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	amqp "github.com/rabbitmq/amqp091-go"
)

// The id that a message carries. from is correlation-id, or field:NAME
// for the string field NAME of a JSON body. An error means that the
// message carries no id there.
func messageID(d amqp.Delivery, from string) (string, error) {
	if from == fromCorrelationID {
		if d.CorrelationId == "" {
			return "", errors.New("the message has no CorrelationId")
		}
		return d.CorrelationId, nil
	}
	name := strings.TrimPrefix(from, fromField)
	var body map[string]json.RawMessage
	if err := json.Unmarshal(d.Body, &body); err != nil {
		return "", errors.New("the message's body is not a JSON object")
	}
	var id string
	if err := json.Unmarshal(body[name], &id); err != nil || id == "" {
		return "", fmt.Errorf("the message's body has no string field %q that is not empty", name)
	}
	return id, nil
}

// The one call of the client's channel that publishes, so that a test can
// stand in for a broker.
type publisher interface {
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error
}

// Shows one handled message where the example reads it. An error means
// that nothing was shown and the message is to be put back.
type trace func(ctx context.Context, d amqp.Delivery, id string) error

// A trace that publishes a result to queue through the default exchange.
// The result has the message's body, and its CorrelationId when from is
// correlation-id.
func publishTrace(ch publisher, queue, from string) trace {
	return func(ctx context.Context, d amqp.Delivery, id string) error {
		msg := amqp.Publishing{ContentType: "application/json", Body: d.Body}
		if from == fromCorrelationID {
			msg.CorrelationId = id
		}
		if err := ch.PublishWithContext(ctx, "", queue, false, false, msg); err != nil {
			return fmt.Errorf("publish the result to %s: %w", queue, err)
		}
		return nil
	}
}

// A trace that sends one POST to url. With correlation-id the header
// X-Message-Id holds the id. With field:NAME the request's body is the
// message's body. An answer outside 200 to 299 is an error.
func callTrace(client *http.Client, url, from string) trace {
	return func(ctx context.Context, d amqp.Delivery, id string) error {
		var body io.Reader = http.NoBody
		if from != fromCorrelationID {
			body = bytes.NewReader(d.Body)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
		if err != nil {
			return fmt.Errorf("make the call to %s: %w", url, err)
		}
		if from == fromCorrelationID {
			req.Header.Set("X-Message-Id", id)
		} else {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("call %s: %w", url, err)
		}
		// The answer's body says nothing that the trace needs; reading it
		// lets the client use the connection again.
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return fmt.Errorf("call %s: the answer is %s, outside 200 to 299", url, resp.Status)
		}
		return nil
	}
}
