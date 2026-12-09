package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"k8s.io/client-go/tools/leaderelection"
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

// The settings of one pod, one field for each variable that the chart
// sets: chart/values.yaml names each beside its value, but for LEASE_NAME,
// POD_NAME and POD_NAMESPACE, which chart/templates/deployment.yaml sets.
type settings struct {
	url, queue, idFrom, trace, resultQueue, callURL, fault string
	faultTake                                              time.Duration
	leader                                                 bool
	leaseName, podName, podNamespace                       string
	leaseDuration, renewDeadline, retryPeriod              time.Duration
}

// Reads the variables that the chart sets into settings. An error names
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
	leader, err := readLeader(env("LEADER"))
	if err != nil {
		return settings{}, err
	}
	s.leader = leader
	if err := checkFault(s.fault, s.leader); err != nil {
		return settings{}, err
	}
	if s.faultTake, err = readDuration("FAULT_TAKE", env("FAULT_TAKE"), 2*time.Second); err != nil {
		return settings{}, err
	}
	if s.leader {
		if err := readElection(env, &s); err != nil {
			return settings{}, err
		}
	}
	return s, nil
}

// orDefault is raw, or def when raw is empty: the program treats an unset
// variable and an empty one alike.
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
// ack-on-receipt with the election of LEADER, and keep-lease without it.
func checkFault(fault string, leader bool) error {
	switch {
	case fault == faultAckOnReceipt && leader:
		return errors.New("FAULT is ack-on-receipt, which does not go with LEADER=true: set FAULT to \"\" or keep-lease")
	case fault == faultKeepLease && !leader:
		return errors.New("FAULT is keep-lease, which needs LEADER=true: set LEADER to true, or FAULT to \"\" or ack-on-receipt")
	case fault == "", fault == faultAckOnReceipt, fault == faultKeepLease:
		return nil
	}
	return fmt.Errorf("FAULT is %q: it takes \"\", ack-on-receipt (not with LEADER) or keep-lease (only with LEADER)", fault)
}

// readLeader reads LEADER: true, or false when it is false or empty.
func readLeader(raw string) (bool, error) {
	switch raw {
	case "true":
		return true, nil
	case "", "false":
		return false, nil
	}
	return false, fmt.Errorf("LEADER is %q: it takes true or false", raw)
}

// readElection reads the variables of the election into s: the lease, the
// pod's name and namespace, and the three timings, which it checks
// together.
func readElection(env func(string) string, s *settings) error {
	s.leaseName, s.podName, s.podNamespace = env("LEASE_NAME"), env("POD_NAME"), env("POD_NAMESPACE")
	for _, v := range []struct{ name, value, want string }{
		{"LEASE_NAME", s.leaseName, "the lease's name, such as orders"},
		{"POD_NAME", s.podName, "the pod's name, from the downward API"},
		{"POD_NAMESPACE", s.podNamespace, "the pod's namespace, from the downward API"},
	} {
		if v.value == "" {
			return fmt.Errorf("%s is empty, and LEADER=true needs it: set it to %s", v.name, v.want)
		}
	}
	var err error
	if s.leaseDuration, err = readDuration("LEASE_DURATION", env("LEASE_DURATION"), 15*time.Second); err != nil {
		return err
	}
	if s.renewDeadline, err = readDuration("RENEW_DEADLINE", env("RENEW_DEADLINE"), 10*time.Second); err != nil {
		return err
	}
	if s.retryPeriod, err = readDuration("RETRY_PERIOD", env("RETRY_PERIOD"), 500*time.Millisecond); err != nil {
		return err
	}
	return checkTimings(*s)
}

// checkTimings refuses timings that the election cannot run with. The
// lease's record holds whole seconds, and client-go wants the lease to
// last longer than the renew deadline, and the renew deadline to be
// longer than JitterFactor (1.2) retry periods.
func checkTimings(s settings) error {
	if s.leaseDuration < time.Second || s.leaseDuration <= s.renewDeadline ||
		s.renewDeadline <= time.Duration(leaderelection.JitterFactor*float64(s.retryPeriod)) {
		return fmt.Errorf("LEASE_DURATION is %s, RENEW_DEADLINE is %s and RETRY_PERIOD is %s: the election needs LEASE_DURATION of 1s or more and above RENEW_DEADLINE, and RENEW_DEADLINE above 1.2 times RETRY_PERIOD, such as 15s, 10s and 500ms",
			s.leaseDuration, s.renewDeadline, s.retryPeriod)
	}
	return nil
}

// readDuration reads the variable name as a duration above 0, def when
// raw is empty.
func readDuration(name, raw string, def time.Duration) (time.Duration, error) {
	if raw == "" {
		return def, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s is %q: it takes a duration above 0, with its unit, such as %s", name, raw, def)
	}
	return d, nil
}
