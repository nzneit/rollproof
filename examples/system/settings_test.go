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
