package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// events records, in order, what show and the acknowledger were called
// with, as "show a-1", "ack 1", "nack 1 requeue=true".
type events struct {
	mu   sync.Mutex
	list []string
	at   map[string]time.Time
}

func (e *events) add(s string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.list = append(e.list, s)
	if e.at == nil {
		e.at = map[string]time.Time{}
	}
	e.at[s] = time.Now()
}

func (e *events) all() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.Clone(e.list)
}

func (e *events) when(s string) time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.at[s]
}

// acks stands in for amqp.Acknowledger and records each call in events.
type acks struct{ *events }

func (a acks) Ack(tag uint64, multiple bool) error {
	a.add(fmt.Sprintf("ack %d multiple=%v", tag, multiple))
	return nil
}

func (a acks) Nack(tag uint64, multiple, requeue bool) error {
	a.add(fmt.Sprintf("nack %d multiple=%v requeue=%v", tag, multiple, requeue))
	return nil
}

func (a acks) Reject(tag uint64, requeue bool) error {
	a.add(fmt.Sprintf("reject %d requeue=%v", tag, requeue))
	return nil
}

// delivery is a delivery with tag and id as its CorrelationId, acknowledged
// through e.
func delivery(e *events, tag uint64, id string) amqp.Delivery {
	return amqp.Delivery{Acknowledger: acks{e}, DeliveryTag: tag, CorrelationId: id}
}

// showing is a trace that records "show ID" in e and fails for the ids in
// fail.
func showing(e *events, fail ...string) trace {
	return func(_ context.Context, _ amqp.Delivery, id string) error {
		e.add("show " + id)
		if slices.Contains(fail, id) {
			return errors.New("the trace is not there")
		}
		return nil
	}
}

// s is base's settings.
func s(t *testing.T) settings {
	t.Helper()
	got, err := readSettings(with())
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// quietLog sends the standard logger's output to a buffer for the test.
func quietLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &buf
}

// equal fails the test when the events are not want.
func equal(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("events = %q, want %q", got, want)
	}
}

// consumeUntilDone runs consume on ch until the channel closes, which ends
// it with an error, and returns that error.
func consumeUntilDone(t *testing.T, ch chan amqp.Delivery, show trace, st settings) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- consume(context.Background(), ch, show, st) }()
	return <-done
}

func TestConsumeShowsThenAcknowledges(t *testing.T) {
	e := &events{}
	ch := make(chan amqp.Delivery, 1)
	ch <- delivery(e, 1, "a-1")
	close(ch)
	_ = consumeUntilDone(t, ch, showing(e), s(t))
	equal(t, e.all(), []string{"show a-1", "ack 1 multiple=false"})
}

func TestConsumePutsBackWhenShowFails(t *testing.T) {
	logged := quietLog(t)
	synctest.Test(t, func(t *testing.T) {
		e := &events{}
		ch := make(chan amqp.Delivery)
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- consume(ctx, ch, showing(e, "a-1"), s(t)) }()
		start := time.Now()
		ch <- delivery(e, 1, "a-1")
		ch <- delivery(e, 2, "a-2")
		synctest.Wait()
		cancel()
		if err := <-done; err != nil {
			t.Errorf("consume = %v, want nil", err)
		}
		equal(t, e.all(), []string{"show a-1", "nack 1 multiple=false requeue=true", "show a-2", "ack 2 multiple=false"})
		if got := e.when("show a-2").Sub(start); got != 100*time.Millisecond {
			t.Errorf("the next delivery was handled %v after the first, want 100ms", got)
		}
	})
	if !strings.Contains(logged.String(), "put back message a-1") {
		t.Errorf("log = %q, want a line that says a-1 was put back", logged)
	}
}

func TestConsumeDropsAMessageWithNoID(t *testing.T) {
	logged := quietLog(t)
	e := &events{}
	ch := make(chan amqp.Delivery, 1)
	ch <- delivery(e, 1, "")
	close(ch)
	_ = consumeUntilDone(t, ch, showing(e), s(t))
	equal(t, e.all(), []string{"nack 1 multiple=false requeue=false"})
	if !strings.Contains(logged.String(), "dropped") {
		t.Errorf("log = %q, want a line that says the message was dropped", logged)
	}
}

func TestConsumeReturnsNilAtTheStop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := consume(ctx, make(chan amqp.Delivery), showing(&events{}), s(t)); err != nil {
		t.Errorf("consume = %v, want nil", err)
	}
}

func TestConsumeFailsWhenItsQueueCloses(t *testing.T) {
	ch := make(chan amqp.Delivery)
	close(ch)
	if err := consume(context.Background(), ch, showing(&events{}), s(t)); err == nil {
		t.Error("consume = nil, want an error")
	}
}

func TestConsumeWithAckOnReceipt(t *testing.T) {
	logged := quietLog(t)
	st := s(t)
	st.fault = faultAckOnReceipt
	e := &events{}
	ch := make(chan amqp.Delivery, 3)
	ch <- delivery(e, 1, "a-1")
	ch <- delivery(e, 2, "a-2")
	ch <- delivery(e, 3, "")
	close(ch)
	_ = consumeUntilDone(t, ch, showing(e, "a-2"), st)
	equal(t, e.all(), []string{"show a-1", "show a-2"})
	for _, want := range []string{"lost message a-2", "dropped a message"} {
		if !strings.Contains(logged.String(), want) {
			t.Errorf("log = %q, want a line that holds %q", logged, want)
		}
	}
}

func TestPutBack(t *testing.T) {
	e := &events{}
	ch := make(chan amqp.Delivery, 3)
	for tag := range uint64(3) {
		ch <- delivery(e, tag+1, fmt.Sprintf("a-%d", tag+1))
	}
	close(ch)
	putBack(ch)
	equal(t, e.all(), []string{
		"nack 1 multiple=false requeue=true",
		"nack 2 multiple=false requeue=true",
		"nack 3 multiple=false requeue=true",
	})
}

func TestTakeAndDrop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := &events{}
		ch := make(chan amqp.Delivery)
		read := make(chan time.Time, 2)
		start := time.Now()
		go func() {
			for _, at := range []time.Duration{500 * time.Millisecond, 1500 * time.Millisecond} {
				time.Sleep(at - time.Since(start))
				ch <- delivery(e, 1, "a-1")
				read <- time.Now()
			}
		}()
		takeAndDrop(ch, 2*time.Second)
		if got := time.Since(start); got != 2*time.Second {
			t.Errorf("takeAndDrop returned after %v, want 2s", got)
		}
		if len(read) != 2 {
			t.Errorf("%d deliveries were read, want 2", len(read))
		}
		equal(t, e.all(), nil)
	})
}

// consumeCall is one call of Consume.
type consumeCall struct {
	queue, consumer                     string
	autoAck, exclusive, noLocal, noWait bool
	args                                amqp.Table
}

// fakeConsumer stands in for the client's channel. Consume returns ch;
// Cancel closes it.
type fakeConsumer struct {
	ch                    chan amqp.Delivery
	consumeErr, cancelErr error
	mu                    sync.Mutex
	consumes              []consumeCall
	cancels               []string
}

func (c *fakeConsumer) Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.consumes = append(c.consumes, consumeCall{queue, consumer, autoAck, exclusive, noLocal, noWait, args})
	if c.consumeErr != nil {
		return nil, c.consumeErr
	}
	return c.ch, nil
}

func (c *fakeConsumer) Cancel(consumer string, _ bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cancels = append(c.cancels, consumer)
	if c.cancelErr != nil {
		return c.cancelErr
	}
	close(c.ch)
	return nil
}

func TestWorkStopsThenPutsBack(t *testing.T) {
	e := &events{}
	c := &fakeConsumer{ch: make(chan amqp.Delivery, 2)}
	c.ch <- delivery(e, 1, "a-1")
	c.ch <- delivery(e, 2, "a-2")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := work(ctx, c, s(t), showing(e)); err != nil {
		t.Errorf("work = %v, want nil", err)
	}
	if len(c.consumes) != 1 || c.consumes[0].queue != "orders.new" || c.consumes[0].autoAck {
		t.Errorf("Consume got %+v, want one call for orders.new with autoAck false", c.consumes)
	}
	if len(c.cancels) != 1 || c.cancels[0] != c.consumes[0].consumer {
		t.Errorf("Cancel got %q, want one call for the consumer %q", c.cancels, c.consumes[0].consumer)
	}
	equal(t, e.all(), []string{"nack 1 multiple=false requeue=true", "nack 2 multiple=false requeue=true"})
}

func TestWorkWithAckOnReceipt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := s(t)
		st.fault = faultAckOnReceipt
		c := &fakeConsumer{ch: make(chan amqp.Delivery)}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- work(ctx, c, st, showing(&events{})) }()
		time.Sleep(time.Second)
		stop := time.Now()
		cancel()
		if err := <-done; err != nil {
			t.Errorf("work = %v, want nil", err)
		}
		if got := time.Since(stop); got != 2*time.Second {
			t.Errorf("work returned %v after the stop, want 2s", got)
		}
		if len(c.consumes) != 1 || !c.consumes[0].autoAck {
			t.Errorf("Consume got %+v, want one call with autoAck true", c.consumes)
		}
		if len(c.cancels) != 0 {
			t.Errorf("Cancel got %q, want no call", c.cancels)
		}
	})
}

func TestWorkFailsWhenItsQueueCloses(t *testing.T) {
	c := &fakeConsumer{ch: make(chan amqp.Delivery)}
	close(c.ch)
	if err := work(context.Background(), c, s(t), showing(&events{})); err == nil {
		t.Error("work = nil, want an error")
	}
}

func TestWorkFailsWhenTheBrokerRefusesTheConsumer(t *testing.T) {
	refused := &amqp.Error{Code: amqp.NotFound, Reason: "NOT_FOUND - no queue 'orders.new'"}
	c := &fakeConsumer{consumeErr: refused}
	err := work(context.Background(), c, s(t), showing(&events{}))
	if !errors.Is(err, refused) || !strings.Contains(err.Error(), "orders.new") {
		t.Errorf("work = %v, want an error that names orders.new and wraps %v", err, refused)
	}
}

func TestWorkFailsWhenItCannotCancel(t *testing.T) {
	closed := amqp.ErrClosed
	e := &events{}
	c := &fakeConsumer{ch: make(chan amqp.Delivery, 1), cancelErr: closed}
	c.ch <- delivery(e, 1, "a-1")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := work(ctx, c, s(t), showing(e))
	if !errors.Is(err, closed) || !strings.Contains(err.Error(), "cancel") {
		t.Errorf("work = %v, want an error that says the cancel failed and wraps %v", err, closed)
	}
	equal(t, e.all(), nil)
}
