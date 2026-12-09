package main

import (
	"context"
	"errors"
	"net"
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

// returned runs w in a goroutine and gives its error on the channel.
func returned(ctx context.Context, w func(context.Context, func(string)) error, seen func(string)) <-chan error {
	done := make(chan error, 1)
	go func() { done <- w(ctx, seen) }()
	return done
}

// wait is the error of done, or fails the test after 5 s.
func wait(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("watch did not return within 5 s")
		return nil
	}
}

func TestWatch(t *testing.T) {
	results := make(chan amqp.Delivery, 2)
	results <- amqp.Delivery{CorrelationId: "a-1"}
	results <- amqp.Delivery{CorrelationId: "a-2"}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := &ids{}
	done := returned(ctx, watch(results, url), s.seen)
	for deadline := time.Now().Add(5 * time.Second); len(s.list()) < 2 && time.Now().Before(deadline); {
		time.Sleep(time.Millisecond)
	}
	cancel()
	if err := wait(t, done); err != nil {
		t.Errorf("watch = %v, want nil", err)
	}
	if got := s.list(); !slices.Equal(got, []string{"a-1", "a-2"}) {
		t.Errorf("seen got %q, want [a-1 a-2]", got)
	}
}

func TestWatchFailsWhenItsQueueCloses(t *testing.T) {
	results := make(chan amqp.Delivery)
	close(results)
	s := &ids{}
	noLogin(t, wait(t, returned(t.Context(), watch(results, url), s.seen)))
	if got := s.list(); len(got) != 0 {
		t.Errorf("seen got %q, want nothing", got)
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

func TestConnectNamesTheBrokerWithoutItsLogin(t *testing.T) {
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	broker := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	_, _, err = connect("amqp://guest:guest@" + broker + "/")
	if err == nil || !strings.Contains(err.Error(), broker) || strings.Contains(err.Error(), "guest") {
		t.Errorf("connect = %v, want an error that names %s and holds no login", err, broker)
	}
}
