package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// freeAddr is an address on the loopback where nothing listens.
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

// lines is the log text split at its line ends, with no empty last line.
func lines(logged string) []string {
	return strings.Split(strings.TrimSuffix(logged, "\n"), "\n")
}

// noLogin fails the test when the log text holds the login of base.
func noLogin(t *testing.T, logged string) {
	t.Helper()
	if strings.Contains(logged, "guest") {
		t.Errorf("log %q holds the login", logged)
	}
}

func TestRunRefusesABadSetting(t *testing.T) {
	cases := []struct {
		name, holds string
		env         func(string) string
	}{
		{"no environment", "AMQP_URL", func(string) string { return "" }},
		{"a bad fault", "FAULT", with("FAULT", "slow")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			logged := quietLog(t)
			if code := run(c.env, freeAddr(t)); code != 1 {
				t.Errorf("run = %d, want 1", code)
			}
			got := lines(logged.String())
			if len(got) != 1 || !strings.Contains(got[0], c.holds) {
				t.Errorf("log = %q, want one line that names %s", got, c.holds)
			}
			noLogin(t, logged.String())
		})
	}
}

func TestRunNamesTheBrokerWithoutItsLogin(t *testing.T) {
	logged := quietLog(t)
	broker := freeAddr(t)
	if code := run(with("AMQP_URL", "amqp://guest:guest@"+broker+"/"), freeAddr(t)); code != 1 {
		t.Errorf("run = %d, want 1", code)
	}
	got := lines(logged.String())
	if len(got) != 1 || !strings.Contains(got[0], "connect to the broker at "+broker) {
		t.Errorf("log = %q, want one line that names the broker at %s", got, broker)
	}
	noLogin(t, logged.String())
}

func TestRunFailsWhenItCannotListen(t *testing.T) {
	logged := quietLog(t)
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	if code := run(with(), ln.Addr().String()); code != 1 {
		t.Errorf("run = %d, want 1", code)
	}
	if got := lines(logged.String()); len(got) != 1 || !strings.Contains(got[0], "listen for /readyz") {
		t.Errorf("log = %q, want one line that says it cannot listen", got)
	}
}

// stall is a broker that takes each connection and says nothing until
// release is closed; then it closes the connection.
func stall(t *testing.T, release <-chan struct{}) string {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			<-release
			_ = c.Close()
		}
	}()
	return ln.Addr().String()
}

// getReadyz is the status of GET /readyz on addr, or 0 when nothing
// answers.
func getReadyz(t *testing.T, addr string) int {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/readyz", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

func TestRunAnswers503BeforeTheBroker(t *testing.T) {
	logged := quietLog(t)
	release := make(chan struct{})
	broker := stall(t, release)
	addr := freeAddr(t)
	done := make(chan int, 1)
	go func() { done <- run(with("AMQP_URL", "amqp://guest:guest@"+broker+"/"), addr) }()

	status := 0
	for range 200 {
		if status = getReadyz(t, addr); status != 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if status != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz while the system connects = %d, want 503", status)
	}
	close(release)
	if code := <-done; code != 1 {
		t.Errorf("run = %d, want 1", code)
	}
	if status := getReadyz(t, addr); status != 0 {
		t.Errorf("GET /readyz after run returned = %d, want no answer", status)
	}
	noLogin(t, logged.String())
}

func TestReadyz(t *testing.T) {
	for _, c := range []struct {
		open bool
		want int
	}{{false, http.StatusServiceUnavailable}, {true, http.StatusOK}} {
		rec := httptest.NewRecorder()
		readyz(func() bool { return c.open }).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/readyz", http.NoBody))
		if rec.Code != c.want {
			t.Errorf("GET /readyz with open %v = %d, want %d", c.open, rec.Code, c.want)
		}
	}
	if isOpen(nil) {
		t.Error("isOpen(nil) = true, want false")
	}
}

// declareCall is one call of QueueDeclare.
type declareCall struct {
	name                                   string
	durable, autoDelete, exclusive, noWait bool
	args                                   amqp.Table
}

// fakeDeclarer records each call, and refuses the queue refuse.
type fakeDeclarer struct {
	calls  []declareCall
	refuse string
}

func (d *fakeDeclarer) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error) {
	d.calls = append(d.calls, declareCall{name, durable, autoDelete, exclusive, noWait, args})
	if name == d.refuse {
		return amqp.Queue{}, errors.New("PRECONDITION_FAILED")
	}
	return amqp.Queue{Name: name}, nil
}

func TestDeclare(t *testing.T) {
	d := &fakeDeclarer{}
	if err := declare(d, queuesOf(s(t))); err != nil {
		t.Fatalf("declare = %v, want no error", err)
	}
	want := []declareCall{{name: "orders.new", durable: true}, {name: "orders.done", durable: true}}
	if len(d.calls) != len(want) {
		t.Fatalf("QueueDeclare got %+v, want %+v", d.calls, want)
	}
	for i := range want {
		if d.calls[i].name != want[i].name || !d.calls[i].durable || d.calls[i].autoDelete || d.calls[i].exclusive || d.calls[i].noWait || d.calls[i].args != nil {
			t.Errorf("QueueDeclare %d got %+v, want %+v", i, d.calls[i], want[i])
		}
	}

	refused := &fakeDeclarer{refuse: "orders.new"}
	err := declare(refused, queuesOf(s(t)))
	if err == nil || !strings.Contains(err.Error(), "orders.new") || len(refused.calls) != 1 {
		t.Errorf("declare = %v after %d calls, want an error that names orders.new after 1", err, len(refused.calls))
	}
}

func TestQueuesOf(t *testing.T) {
	st := s(t)
	st.trace, st.resultQueue, st.callURL = traceCall, "", "http://orders-downstream.rollproof-probe/handled"
	if got := queuesOf(st); len(got) != 1 || got[0] != "orders.new" {
		t.Errorf("queuesOf with call = %q, want [orders.new]", got)
	}
}

func TestTraceOf(t *testing.T) {
	d := amqp.Delivery{CorrelationId: "a-1"}
	p := &fakePublisher{}
	if err := traceOf(p, s(t))(context.Background(), d, "a-1"); err != nil || len(p.calls) != 1 || p.calls[0].key != "orders.done" {
		t.Errorf("traceOf with publish: %v, %+v; want one publish to orders.done", err, p.calls)
	}

	srv, got := recorder(t, http.StatusNoContent)
	st := s(t)
	st.trace, st.callURL = traceCall, srv.URL
	p = &fakePublisher{}
	if err := traceOf(p, st)(context.Background(), d, "a-1"); err != nil || len(got()) != 1 || len(p.calls) != 0 {
		t.Errorf("traceOf with call: %v, %d calls, %d publishes; want one call and no publish", err, len(got()), len(p.calls))
	}
}

func TestBrokerAddr(t *testing.T) {
	cases := map[string]string{
		"amqp://guest:guest@rabbitmq.mq:5672/": "rabbitmq.mq:5672",
		"amqp://guest:guest@rabbitmq.mq/":      "rabbitmq.mq:5672",
		"amqps://guest:guest@rabbitmq.mq/":     "rabbitmq.mq:5671",
	}
	for url, want := range cases {
		if got := brokerAddr(url); got != want {
			t.Errorf("brokerAddr = %q, want %q", got, want)
		}
	}
	if got := brokerAddr("http://guest:guest@rabbitmq.mq/"); strings.Contains(got, "guest") {
		t.Errorf("brokerAddr of a bad URL = %q, which holds the login", got)
	}
}

func TestConnectionClosed(t *testing.T) {
	if err := connectionClosed("rabbitmq.mq:5672", nil); err == nil || !strings.Contains(err.Error(), "rabbitmq.mq:5672 closed") {
		t.Errorf("connectionClosed with no reason = %v, want an error that names the broker", err)
	}
	reason := &amqp.Error{Code: amqp.ConnectionForced, Reason: "CONNECTION_FORCED"}
	err := connectionClosed("rabbitmq.mq:5672", reason)
	if !errors.Is(err, reason) || !strings.Contains(err.Error(), "CONNECTION_FORCED") {
		t.Errorf("connectionClosed = %v, want an error that wraps %v", err, reason)
	}
}

func TestWorkError(t *testing.T) {
	if err := workError("rabbitmq.mq:5672", nil); err != nil {
		t.Errorf("workError(nil) = %v, want nil", err)
	}
	ended := errors.New("the deliveries of orders.new ended")
	if err := workError("rabbitmq.mq:5672", ended); !errors.Is(err, ended) || !strings.Contains(err.Error(), "rabbitmq.mq:5672") {
		t.Errorf("workError = %v, want an error that names the broker and wraps %v", err, ended)
	}
}

func TestRunRefusesALeaderOutsideACluster(t *testing.T) {
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	logged := quietLog(t)
	if code := run(leaderEnv(), freeAddr(t)); code != 1 {
		t.Errorf("run = %d, want 1", code)
	}
	if got := lines(logged.String()); len(got) != 1 || !strings.Contains(got[0], "service account") {
		t.Errorf("log = %q, want one line that names the pod's service account", got)
	}
	noLogin(t, logged.String())
}

func TestGateOfRunsWorkAtOnceWithoutLeader(t *testing.T) {
	g, err := gateOf(s(t))
	if err != nil {
		t.Fatalf("gateOf = %v, want no error", err)
	}
	ended := errors.New("the deliveries of orders.new ended")
	ran := false
	if err := g(t.Context(), func(context.Context) error { ran = true; return ended }); !ran || !errors.Is(err, ended) {
		t.Errorf("the gate ran work %v and returned %v, want work run and its error", ran, err)
	}
}
