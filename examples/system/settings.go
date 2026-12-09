package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// The values that the variables take.
const (
	fromCorrelationID = "correlation-id"
	fromField         = "field:"
	tracePublish      = "publish"
	traceCall         = "call"
	faultAckOnReceipt = "ack-on-receipt"
	faultKeepLease    = "keep-lease"
)

// The settings of one pod, one field for each variable of the plan's table
// "The sample system's settings".
type settings struct {
	url, queue, idFrom, trace, resultQueue, callURL, fault string
	faultTake                                              time.Duration
}

// Reads the variables of the README's table into settings. An error names
// the variable and the values that it takes, and never quotes AMQP_URL.
func readSettings(env func(string) string) (settings, error) {
	s := settings{
		url:         env("AMQP_URL"),
		queue:       env("QUEUE"),
		idFrom:      orDefault(env("ID_FROM"), fromCorrelationID),
		trace:       orDefault(env("TRACE"), tracePublish),
		resultQueue: env("RESULT_QUEUE"),
		callURL:     env("CALL_URL"),
		fault:       env("FAULT"),
	}
	if err := checkBroker(s.url); err != nil {
		return settings{}, err
	}
	if s.queue == "" {
		return settings{}, errors.New("QUEUE is empty, and it is required: set it to the queue that the system consumes, such as orders.new")
	}
	if err := checkIDFrom(s.idFrom); err != nil {
		return settings{}, err
	}
	if err := checkTrace(s); err != nil {
		return settings{}, err
	}
	if err := checkFault(s.fault); err != nil {
		return settings{}, err
	}
	take, err := readFaultTake(env("FAULT_TAKE"))
	if err != nil {
		return settings{}, err
	}
	s.faultTake = take
	return s, nil
}

// orDefault is raw, or def when raw is empty.
func orDefault(raw, def string) string {
	if raw == "" {
		return def
	}
	return raw
}

// checkBroker refuses an empty AMQP_URL and one that the client cannot
// read. Its error never quotes the URL, which holds the login, nor the
// client's error, which may quote it.
func checkBroker(url string) error {
	if url == "" {
		return errors.New("AMQP_URL is empty, and it is required: set it to the broker's URL, as amqp://USER:PASSWORD@HOST:PORT/")
	}
	if _, err := amqp.ParseURI(url); err != nil {
		return errors.New("AMQP_URL is not a URL that the client reads: write it as amqp://USER:PASSWORD@HOST:PORT/, with any reserved character of the login percent-encoded")
	}
	return nil
}

// checkIDFrom refuses an ID_FROM that is neither correlation-id nor
// field:NAME with a NAME.
func checkIDFrom(idFrom string) error {
	if idFrom == fromCorrelationID || (strings.HasPrefix(idFrom, fromField) && len(idFrom) > len(fromField)) {
		return nil
	}
	return fmt.Errorf("ID_FROM is %q: it takes correlation-id, or field:NAME for the string field NAME of a JSON body", idFrom)
}

// checkTrace refuses a TRACE other than publish or call, and a trace with
// no address for its results.
func checkTrace(s settings) error {
	switch {
	case s.trace == tracePublish && s.resultQueue == "":
		return errors.New("RESULT_QUEUE is empty, and TRACE=publish needs it: set it to the queue of the results, such as orders.done")
	case s.trace == traceCall && s.callURL == "":
		return errors.New("CALL_URL is empty, and TRACE=call needs it: set it to the address that the system calls")
	case s.trace != tracePublish && s.trace != traceCall:
		return fmt.Errorf("TRACE is %q: it takes publish or call", s.trace)
	}
	return nil
}

// checkFault refuses a FAULT other than "", ack-on-receipt and keep-lease,
// and keep-lease, which needs the election of LEADER.
func checkFault(fault string) error {
	switch fault {
	case "", faultAckOnReceipt:
		return nil
	case faultKeepLease:
		return errors.New("FAULT is keep-lease, which needs LEADER=true, and this build has no election: set FAULT to \"\" or ack-on-receipt")
	}
	return fmt.Errorf("FAULT is %q: it takes \"\", ack-on-receipt (not with LEADER) or keep-lease (only with LEADER)", fault)
}

// readFaultTake reads FAULT_TAKE as a duration above 0, 2s when it is
// empty.
func readFaultTake(raw string) (time.Duration, error) {
	if raw == "" {
		return 2 * time.Second, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("FAULT_TAKE is %q: it takes a duration above 0, with its unit, such as 2s", raw)
	}
	return d, nil
}
