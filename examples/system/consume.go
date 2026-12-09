package main

import (
	"context"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// The consumer's tag on its channel, which Cancel names.
const consumerTag = "system"

// How long consume waits after a message that show failed for.
const retryPause = 100 * time.Millisecond

// Handles each delivery until ctx ends, and then returns nil. It shows a
// message and then acknowledges it. A message with no id is dropped. A
// message that show fails for is put back, and consume waits 100 ms. With
// ack-on-receipt the broker has settled each message on its delivery, so
// nothing is acknowledged here and a failed show loses the message. A
// closed channel while ctx lives is an error.
func consume(ctx context.Context, deliveries <-chan amqp.Delivery, show trace, s settings) error {
	for {
		// A delivery that is ready at the stop stays for putBack.
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		select {
		case <-ctx.Done():
			return nil
		case d, open := <-deliveries:
			if !open {
				return fmt.Errorf("the deliveries of %s ended while the system still consumed", s.queue)
			}
			if !handle(ctx, d, show, s) {
				pause(ctx)
			}
		}
	}
}

// handle shows d and settles it, and reports false when show failed. With
// ack-on-receipt the broker has settled d already, so handle settles
// nothing.
func handle(ctx context.Context, d amqp.Delivery, show trace, s settings) bool {
	autoAck := s.fault == faultAckOnReceipt
	id, err := messageID(d, s.idFrom)
	if err != nil {
		log.Printf("system: dropped a message: %v", err)
		if !autoAck {
			settle(d.Nack(false, false))
		}
		return true
	}
	if err := show(ctx, d, id); err != nil {
		if autoAck {
			log.Printf("system: lost message %s, which the broker had settled: %v", id, err)
			return false
		}
		log.Printf("system: put back message %s: %v", id, err)
		settle(d.Nack(false, true))
		return false
	}
	if !autoAck {
		settle(d.Ack(false))
	}
	return true
}

// settle logs the error of an Ack or a Nack. Such an error means that the
// channel closed; the broker then puts the message back itself, and
// consume sees the closed channel next.
func settle(err error) {
	if err != nil {
		log.Printf("system: settle a message: %v", err)
	}
}

// pause waits 100 ms, or until ctx ends.
func pause(ctx context.Context) {
	t := time.NewTimer(retryPause)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// Puts back every delivery that still arrives, until the channel closes.
// Call it after the consumer was cancelled.
func putBack(deliveries <-chan amqp.Delivery) {
	for d := range deliveries {
		settle(d.Nack(false, true))
	}
}

// The fault ack-on-receipt at the stop: reads deliveries for d and handles
// none of them.
func takeAndDrop(deliveries <-chan amqp.Delivery, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			return
		case _, open := <-deliveries:
			if !open {
				// A nil channel blocks, so the wait goes on to d.
				deliveries = nil
			}
		}
	}
}

// The two calls of the client's channel that start and end a consumer, so
// that a test can stand in for a broker.
type consumer interface {
	Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error)
	Cancel(consumer string, noWait bool) error
}

// Consumes s.queue until ctx ends. When it returns nil, it has stopped
// consuming and put back what it had not handled. With the fault
// ack-on-receipt it has instead taken messages for s.faultTake and dropped
// them. An error means that the broker refused the consumer, that the
// queue closed while ctx lived, or that the consumer could not be
// cancelled at the stop.
func work(ctx context.Context, c consumer, s settings, show trace) error {
	autoAck := s.fault == faultAckOnReceipt
	deliveries, err := c.Consume(s.queue, consumerTag, autoAck, false, false, false, nil)
	if err != nil {
		// The broker refused the queue: it is closed to this system.
		return fmt.Errorf("consume from %s: %w", s.queue, err)
	}
	if err := consume(ctx, deliveries, show, s); err != nil {
		return err
	}
	if autoAck {
		takeAndDrop(deliveries, s.faultTake)
		return nil
	}
	// noWait false: the client then delivers what it already holds, and
	// closes the channel (Channel.Cancel's comment).
	if err := c.Cancel(consumerTag, false); err != nil {
		// The channel is closed, so the broker puts back what was not
		// acknowledged, and deliveries may never close.
		return fmt.Errorf("cancel the consumer of %s at the stop: %w", s.queue, err)
	}
	putBack(deliveries)
	return nil
}
