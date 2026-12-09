package main

import (
	"strings"
	"testing"
	"time"
)

// base is the environment of a pod that publishes its results.
func base() map[string]string {
	return map[string]string{
		"AMQP_URL":     "amqp://guest:guest@rabbitmq.mq:5672/",
		"QUEUE":        "orders.new",
		"TRACE":        "publish",
		"RESULT_QUEUE": "orders.done",
	}
}

// with returns base with each pair of changes set; an empty value removes
// the variable.
func with(changes ...string) func(string) string {
	vars := base()
	for i := 0; i < len(changes); i += 2 {
		if changes[i+1] == "" {
			delete(vars, changes[i])
			continue
		}
		vars[changes[i]] = changes[i+1]
	}
	return func(name string) string { return vars[name] }
}

// leaderEnv returns base with the election of the pod orders-1 for the
// lease orders, and then each pair of changes set as with sets it.
func leaderEnv(changes ...string) func(string) string {
	return with(append([]string{"LEADER", "true", "LEASE_NAME", "orders", "POD_NAME", "orders-1", "POD_NAMESPACE", "orders"}, changes...)...)
}

func TestReadSettings(t *testing.T) {
	s, err := readSettings(with())
	if err != nil {
		t.Fatalf("readSettings(base) = %v, want no error", err)
	}
	want := settings{
		url:         "amqp://guest:guest@rabbitmq.mq:5672/",
		queue:       "orders.new",
		idFrom:      "correlation-id",
		trace:       "publish",
		resultQueue: "orders.done",
		faultTake:   2 * time.Second,
	}
	if s != want {
		t.Errorf("readSettings(base) = %+v, want %+v", s, want)
	}
	t.Run("refuses", testReadSettingsRefuses)
}

func TestReadSettingsTakesEachForm(t *testing.T) {
	cases := []struct {
		name string
		env  func(string) string
		want func(*settings)
	}{
		{"call", with("TRACE", "call", "RESULT_QUEUE", "", "CALL_URL", "http://orders-downstream.rollproof-probe/handled"), func(s *settings) {
			s.trace, s.resultQueue, s.callURL = "call", "", "http://orders-downstream.rollproof-probe/handled"
		}},
		{"field", with("ID_FROM", "field:invoice"), func(s *settings) { s.idFrom = "field:invoice" }},
		{"ack-on-receipt", with("FAULT", "ack-on-receipt", "FAULT_TAKE", "3s"), func(s *settings) {
			s.fault, s.faultTake = "ack-on-receipt", 3*time.Second
		}},
		{"publish by default", with("TRACE", ""), func(*settings) {}},
		{"leader", leaderEnv(), elect},
		{"leader with keep-lease", leaderEnv("FAULT", "keep-lease"), func(s *settings) {
			elect(s)
			s.fault = "keep-lease"
		}},
		{"leader with its timings", leaderEnv("LEASE_DURATION", "2s", "RENEW_DEADLINE", "1s", "RETRY_PERIOD", "100ms"), func(s *settings) {
			elect(s)
			s.leaseDuration, s.renewDeadline, s.retryPeriod = 2*time.Second, time.Second, 100*time.Millisecond
		}},
		{"LEADER=false", with("LEADER", "false"), func(*settings) {}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want, err := readSettings(with())
			if err != nil {
				t.Fatal(err)
			}
			c.want(&want)
			got, err := readSettings(c.env)
			if err != nil {
				t.Fatalf("readSettings = %v, want no error", err)
			}
			if got != want {
				t.Errorf("readSettings = %+v, want %+v", got, want)
			}
		})
	}
}

// elect sets the election that leaderEnv gives, with the timings that the
// program takes by default.
func elect(s *settings) {
	s.leader, s.leaseName, s.podName, s.podNamespace = true, "orders", "orders-1", "orders"
	s.leaseDuration, s.renewDeadline, s.retryPeriod = 15*time.Second, 10*time.Second, 500*time.Millisecond
}

func testReadSettingsRefuses(t *testing.T) {
	cases := []struct {
		name  string
		env   func(string) string
		holds []string
	}{
		{"no AMQP_URL", with("AMQP_URL", ""), []string{"AMQP_URL"}},
		{"no QUEUE", with("QUEUE", ""), []string{"QUEUE"}},
		{"no RESULT_QUEUE", with("RESULT_QUEUE", ""), []string{"RESULT_QUEUE"}},
		{"TRACE=log", with("TRACE", "log"), []string{"TRACE", "publish", "call"}},
		{"call with no CALL_URL", with("TRACE", "call"), []string{"CALL_URL"}},
		{"ID_FROM=header", with("ID_FROM", "header"), []string{"ID_FROM", "correlation-id", "field:NAME"}},
		{"ID_FROM=field:", with("ID_FROM", "field:"), []string{"ID_FROM", "correlation-id", "field:NAME"}},
		{"FAULT=slow", with("FAULT", "slow"), []string{"FAULT", "ack-on-receipt", "keep-lease"}},
		{"FAULT=keep-lease", with("FAULT", "keep-lease"), []string{"FAULT", "LEADER"}},
		{"FAULT_TAKE=soon", with("FAULT_TAKE", "soon"), []string{"FAULT_TAKE"}},
		{"FAULT_TAKE=0s", with("FAULT_TAKE", "0s"), []string{"FAULT_TAKE"}},
		{"AMQP_URL of another scheme", with("AMQP_URL", "http://guest:guest@rabbitmq.mq:5672/"), []string{"AMQP_URL", "amqp://"}},
		{"AMQP_URL that is no URL", with("AMQP_URL", "amqp://guest:gu%st@rabbitmq.mq:5672/"), []string{"AMQP_URL", "amqp://"}},
		{"LEADER with no LEASE_NAME", leaderEnv("LEASE_NAME", ""), []string{"LEASE_NAME"}},
		{"LEADER with no POD_NAME", leaderEnv("POD_NAME", ""), []string{"POD_NAME"}},
		{"LEADER with no POD_NAMESPACE", leaderEnv("POD_NAMESPACE", ""), []string{"POD_NAMESPACE"}},
		{"RETRY_PERIOD=soon", leaderEnv("RETRY_PERIOD", "soon"), []string{"RETRY_PERIOD"}},
		{"LEASE_DURATION=0s", leaderEnv("LEASE_DURATION", "0s"), []string{"LEASE_DURATION"}},
		{"RENEW_DEADLINE=soon", leaderEnv("RENEW_DEADLINE", "soon"), []string{"RENEW_DEADLINE"}},
		{"LEASE_DURATION not above RENEW_DEADLINE", leaderEnv("LEASE_DURATION", "10s"), []string{"LEASE_DURATION", "RENEW_DEADLINE"}},
		{"RENEW_DEADLINE not above 1.2 RETRY_PERIOD", leaderEnv("RETRY_PERIOD", "9s"), []string{"RENEW_DEADLINE", "RETRY_PERIOD"}},
		{"LEASE_DURATION below 1s", leaderEnv("LEASE_DURATION", "900ms", "RENEW_DEADLINE", "800ms", "RETRY_PERIOD", "100ms"), []string{"LEASE_DURATION", "1s"}},
		{"LEADER with FAULT=ack-on-receipt", leaderEnv("FAULT", "ack-on-receipt"), []string{"FAULT", "LEADER"}},
		{"LEADER=yes", with("LEADER", "yes"), []string{"LEADER", "true", "false"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := readSettings(c.env)
			if err == nil {
				t.Fatal("readSettings = no error, want one")
			}
			for _, h := range c.holds {
				if !strings.Contains(err.Error(), h) {
					t.Errorf("error %q does not hold %q", err, h)
				}
			}
			if strings.Contains(err.Error(), "guest") {
				t.Errorf("error %q holds the login", err)
			}
		})
	}
}
