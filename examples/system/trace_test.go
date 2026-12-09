package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestMessageID(t *testing.T) {
	cases := []struct {
		name string
		d    amqp.Delivery
		from string
		want string
	}{
		{"correlation-id", amqp.Delivery{CorrelationId: "a-1"}, "correlation-id", "a-1"},
		{"field", amqp.Delivery{Body: []byte(`{"invoice":"a-1","sum":3}`)}, "field:invoice", "a-1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := messageID(c.d, c.from)
			if err != nil || got != c.want {
				t.Errorf("messageID = %q, %v; want %q, no error", got, err, c.want)
			}
		})
	}
	t.Run("refuses", testMessageIDRefuses)
}

func testMessageIDRefuses(t *testing.T) {
	cases := []struct {
		name string
		d    amqp.Delivery
		from string
	}{
		{"no correlation-id", amqp.Delivery{}, "correlation-id"},
		{"a number", amqp.Delivery{Body: []byte(`{"invoice":7}`)}, "field:invoice"},
		{"not json", amqp.Delivery{Body: []byte(`not json`)}, "field:invoice"},
		{"no field", amqp.Delivery{Body: []byte(`{"order":"a-1"}`)}, "field:invoice"},
		{"an empty field", amqp.Delivery{Body: []byte(`{"invoice":""}`)}, "field:invoice"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := messageID(c.d, c.from)
			if err == nil {
				t.Errorf("messageID = %q, no error; want an error", got)
			}
		})
	}
}

// publishCall is one call of PublishWithContext.
type publishCall struct {
	exchange, key        string
	mandatory, immediate bool
	msg                  amqp.Publishing
}

// fakePublisher stands in for the client's channel: it records each call
// and returns err.
type fakePublisher struct {
	calls []publishCall
	err   error
}

func (p *fakePublisher) PublishWithContext(_ context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error {
	p.calls = append(p.calls, publishCall{exchange, key, mandatory, immediate, msg})
	return p.err
}

func TestPublishTrace(t *testing.T) {
	d := amqp.Delivery{CorrelationId: "a-1", Body: []byte(`{"order":"a-1"}`)}
	cases := []struct {
		from, wantCorrelation string
	}{
		{"correlation-id", "a-1"},
		{"field:invoice", ""},
	}
	for _, c := range cases {
		t.Run(c.from, func(t *testing.T) {
			p := &fakePublisher{}
			if err := publishTrace(p, "orders.done", c.from)(context.Background(), d, "a-1"); err != nil {
				t.Fatalf("trace = %v, want no error", err)
			}
			if len(p.calls) != 1 {
				t.Fatalf("got %d calls, want 1", len(p.calls))
			}
			got := p.calls[0]
			if got.exchange != "" || got.key != "orders.done" || got.mandatory || got.immediate {
				t.Errorf("call = %q, %q, %v, %v; want \"\", orders.done, false, false", got.exchange, got.key, got.mandatory, got.immediate)
			}
			if got.msg.CorrelationId != c.wantCorrelation {
				t.Errorf("CorrelationId = %q, want %q", got.msg.CorrelationId, c.wantCorrelation)
			}
			if string(got.msg.Body) != string(d.Body) {
				t.Errorf("Body = %q, want %q", got.msg.Body, d.Body)
			}
			if got.msg.ContentType != "application/json" {
				t.Errorf("ContentType = %q, want application/json", got.msg.ContentType)
			}
		})
	}
	t.Run("an error", func(t *testing.T) {
		refused := errors.New("channel closed")
		p := &fakePublisher{err: refused}
		err := publishTrace(p, "orders.done", "correlation-id")(context.Background(), d, "a-1")
		if !errors.Is(err, refused) {
			t.Errorf("trace = %v, want %v", err, refused)
		}
	})
}

// request is what the test's server recorded of one request.
type request struct {
	method, id, contentType, body string
	hasID                         bool
}

// recorder starts a server that records each request and answers status.
func recorder(t *testing.T, status int) (*httptest.Server, func() []request) {
	t.Helper()
	var mu sync.Mutex
	var got []request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, hasID := r.Header["X-Message-Id"]
		mu.Lock()
		got = append(got, request{r.Method, r.Header.Get("X-Message-Id"), r.Header.Get("Content-Type"), string(body), hasID})
		mu.Unlock()
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []request {
		mu.Lock()
		defer mu.Unlock()
		return append([]request(nil), got...)
	}
}

func TestCallTrace(t *testing.T) {
	d := amqp.Delivery{CorrelationId: "a-1", Body: []byte(`{"invoice":"a-1"}`)}
	t.Run("correlation-id", func(t *testing.T) {
		srv, got := recorder(t, http.StatusNoContent)
		if err := callTrace(srv.Client(), srv.URL, "correlation-id")(context.Background(), d, "a-1"); err != nil {
			t.Fatalf("trace = %v, want no error", err)
		}
		reqs := got()
		if len(reqs) != 1 || reqs[0].method != http.MethodPost || reqs[0].id != "a-1" {
			t.Errorf("requests = %+v, want one POST with X-Message-Id a-1", reqs)
		}
	})
	t.Run("field", func(t *testing.T) {
		srv, got := recorder(t, http.StatusOK)
		if err := callTrace(srv.Client(), srv.URL, "field:invoice")(context.Background(), d, "a-1"); err != nil {
			t.Fatalf("trace = %v, want no error", err)
		}
		reqs := got()
		want := request{method: http.MethodPost, contentType: "application/json", body: string(d.Body)}
		if len(reqs) != 1 || reqs[0] != want {
			t.Errorf("requests = %+v, want one %+v", reqs, want)
		}
	})
	t.Run("an answer of 500", func(t *testing.T) {
		srv, _ := recorder(t, http.StatusInternalServerError)
		err := callTrace(srv.Client(), srv.URL, "correlation-id")(context.Background(), d, "a-1")
		if err == nil || !strings.Contains(err.Error(), "500") {
			t.Errorf("trace = %v, want an error that holds 500", err)
		}
	})
	t.Run("a closed server", func(t *testing.T) {
		srv, _ := recorder(t, http.StatusNoContent)
		srv.Close()
		if err := callTrace(srv.Client(), srv.URL, "correlation-id")(context.Background(), d, "a-1"); err == nil {
			t.Error("trace = no error, want one")
		}
	})
}
