package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// The broker of every test, with the login that no error may show.
const url = "amqp://guest:guest@rabbitmq.mq:5672/"

// A publish that the stand-in got.
type published struct {
	exchange, key        string
	mandatory, immediate bool
	msg                  amqp.Publishing
}

// standIn is a publisher that keeps each call and returns err.
type standIn struct {
	calls []published
	err   error
}

func (s *standIn) PublishWithContext(_ context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error {
	s.calls = append(s.calls, published{exchange, key, mandatory, immediate, msg})
	return s.err
}

// noLogin fails the test unless err names the broker as host and port and
// holds none of its login.
func noLogin(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("err = nil, want an error")
	}
	if !strings.Contains(err.Error(), "rabbitmq.mq:5672") {
		t.Errorf("err = %q, want one that names rabbitmq.mq:5672", err)
	}
	if strings.Contains(err.Error(), "guest") {
		t.Errorf("err = %q holds the login", err)
	}
}

func TestSend(t *testing.T) {
	ch := &standIn{}
	if err := send(ch, "orders.new", url)(t.Context(), "a-1"); err != nil {
		t.Fatalf("send = %v, want nil", err)
	}
	if len(ch.calls) != 1 {
		t.Fatalf("send published %d times, want once", len(ch.calls))
	}
	got := ch.calls[0]
	if got.exchange != "" || got.key != "orders.new" || got.mandatory || got.immediate {
		t.Errorf("published to exchange %q, key %q, mandatory %v, immediate %v; want \"\", orders.new, false, false", got.exchange, got.key, got.mandatory, got.immediate)
	}
	if got.msg.CorrelationId != "a-1" || string(got.msg.Body) != `{"order":"a-1"}` || got.msg.ContentType != "application/json" {
		t.Errorf("published CorrelationId %q, Body %q, ContentType %q; want a-1, {\"order\":\"a-1\"}, application/json", got.msg.CorrelationId, got.msg.Body, got.msg.ContentType)
	}
}

func TestSendNamesTheBrokerWithoutItsLogin(t *testing.T) {
	ch := &standIn{err: errors.New("write amqp://guest:guest@rabbitmq.mq:5672/: broken pipe")}
	err := send(ch, "orders.new", url)(t.Context(), "a-1")
	noLogin(t, err)
	if err != nil && !strings.Contains(err.Error(), "broken pipe") {
		t.Errorf("err = %q, want one that carries broken pipe", err)
	}
}

func TestBrokerError(t *testing.T) {
	err := brokerError("not a url", errors.New("x"))
	if err == nil || !strings.Contains(err.Error(), "x") {
		t.Errorf("brokerError = %v, want an error that holds x", err)
	}
}

func TestBrokerErrorTakesOutAPasswordThatStandsAlone(t *testing.T) {
	err := brokerError("amqp://team:s3cret@rabbitmq.mq:5672/", errors.New("the password s3cret was refused"))
	if want := "the broker at rabbitmq.mq:5672: the password *** was refused"; err == nil || err.Error() != want {
		t.Errorf("brokerError = %v, want %q", err, want)
	}
}

// A password that is also a word of the text shows where it was taken out.
func TestBrokerErrorMarksWhereItTookOutTheLogin(t *testing.T) {
	err := brokerError("amqp://team:orders@rabbitmq.mq:5672/", errors.New("write amqp://team:orders@rabbitmq.mq:5672/: publish to orders.new: broken pipe"))
	if want := "the broker at rabbitmq.mq:5672: write amqp://***rabbitmq.mq:5672/: publish to ***.new: broken pipe"; err == nil || err.Error() != want {
		t.Errorf("brokerError = %v, want %q", err, want)
	}
}

// ids is a seen that keeps each id, safe from several goroutines.
type ids struct {
	mu  sync.Mutex
	got []string
}

func (s *ids) seen(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.got = append(s.got, id)
}

func (s *ids) list() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.got)
}

// call is the system's call of the message a-1 to the path /handled of
// base.
func call(ctx context.Context, base string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/handled", http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Message-Id", "a-1")
	return req, nil
}

// status sends req with client and returns the answer's status.
func status(t *testing.T, client *http.Client, req *http.Request) int {
	t.Helper()
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL.Path, err)
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode
}

func TestHandled(t *testing.T) {
	s := &ids{}
	srv := httptest.NewServer(handled(s.seen))
	defer srv.Close()
	req, err := call(t.Context(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got := status(t, srv.Client(), req); got != http.StatusNoContent {
		t.Errorf("the status is %d, want 204", got)
	}
	if got := s.list(); !slices.Equal(got, []string{"a-1"}) {
		t.Errorf("seen got %q, want [a-1]", got)
	}
}

func TestHandledRefusesWhatIsNotTheCall(t *testing.T) {
	s := &ids{}
	srv := httptest.NewServer(handled(s.seen))
	defer srv.Close()
	for _, c := range []struct{ method, path, id string }{
		{http.MethodGet, "/", ""},
		{http.MethodGet, "/handled", "a-1"},
		{http.MethodPost, "/handled", ""},
		{http.MethodPost, "/other", "a-1"},
	} {
		req, err := http.NewRequestWithContext(t.Context(), c.method, srv.URL+c.path, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		if c.id != "" {
			req.Header.Set("X-Message-Id", c.id)
		}
		if got := status(t, srv.Client(), req); got < 400 || got > 499 {
			t.Errorf("%s %s with the id %q: the status is %d, want one from 400 to 499", c.method, c.path, c.id, got)
		}
	}
	if got := s.list(); len(got) != 0 {
		t.Errorf("seen got %q, want no call", got)
	}
}

// freeAddr is an address of 127.0.0.1 whose port nothing listens on.
func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}

// returned runs w in a goroutine and gives its error on the channel.
func returned(ctx context.Context, w func(context.Context, func(string)) error, seen func(string)) <-chan error {
	done := make(chan error, 1)
	go func() { done <- w(ctx, seen) }()
	return done
}

// within is the error of done, or fails the test after limit.
func within(t *testing.T, done <-chan error, limit time.Duration) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(limit):
		t.Fatalf("watch did not return within %v", limit)
		return nil
	}
}

func TestWatchServesUntilTheStop(t *testing.T) {
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := &ids{}
	done := returned(ctx, watch(addr), s.seen)
	// The server listens soon after watch starts; until then a call is
	// refused, and is made again.
	var resp *http.Response
	for deadline := time.Now().Add(5 * time.Second); ; {
		req, err := call(t.Context(), "http://"+addr)
		if err != nil {
			t.Fatal(err)
		}
		resp, err = http.DefaultClient.Do(req)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the call: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("the status is %d, want 204", resp.StatusCode)
	}
	if got := s.list(); !slices.Equal(got, []string{"a-1"}) {
		t.Errorf("seen got %q, want [a-1]", got)
	}
	cancel()
	if err := within(t, done, 2*time.Second); err != nil {
		t.Errorf("watch = %v, want nil", err)
	}
}

func TestWatchFailsWhenItCannotListen(t *testing.T) {
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	// The test ends with the listener; its close error changes no result.
	defer func() { _ = ln.Close() }()
	s := &ids{}
	if err := within(t, returned(t.Context(), watch(ln.Addr().String()), s.seen), time.Second); err == nil {
		t.Error("watch = nil, want an error")
	}
	if got := s.list(); len(got) != 0 {
		t.Errorf("seen got %q, want nothing", got)
	}
}

func TestConnectNamesTheBrokerWithoutItsLogin(t *testing.T) {
	broker := freeAddr(t)
	_, err := connect("amqp://guest:guest@" + broker + "/")
	if err == nil || !strings.Contains(err.Error(), broker) || strings.Contains(err.Error(), "guest") {
		t.Errorf("connect = %v, want an error that names %s and holds no login", err, broker)
	}
}
