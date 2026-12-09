package main

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-logr/logr"
	coordinationv1 "k8s.io/api/coordination/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
	"k8s.io/klog/v2"
)

// quiet is the test's ctx with a logger that drops what the elector logs,
// so that the expected failures of the tests do not show as errors.
func quiet(t *testing.T) context.Context {
	t.Helper()
	return klog.NewContext(t.Context(), logr.Discard())
}

// elected is base's settings for pod in the tests' election: the lease
// orders in the namespace orders, held 2 s, renewed within 1 s and tried
// every 100 ms.
func elected(t *testing.T, pod string) settings {
	t.Helper()
	st := s(t)
	st.leader, st.leaseName, st.podName, st.podNamespace = true, "orders", pod, "orders"
	st.leaseDuration, st.renewDeadline, st.retryPeriod = 2*time.Second, time.Second, 100*time.Millisecond
	return st
}

// holder is the holderIdentity of the lease orders, and "" when it has
// none. It may run outside the test's goroutine.
func holder(t *testing.T, client kubernetes.Interface) string {
	t.Helper()
	l, err := client.CoordinationV1().Leases("orders").Get(context.Background(), "orders", metav1.GetOptions{})
	if err != nil {
		t.Errorf("get the lease: %v", err)
		return ""
	}
	if l.Spec.HolderIdentity == nil {
		return ""
	}
	return *l.Spec.HolderIdentity
}

// startLead runs lead in a goroutine of its own, and sends its error on
// the channel that it returns.
func startLead(ctx context.Context, client kubernetes.Interface, st settings, work func(context.Context) error) <-chan error {
	done := make(chan error, 1)
	go func() { done <- lead(ctx, client, st, work) }()
	return done
}

// waitsForItsCtx is a work that closes started when it starts and returns
// nil when its ctx ends.
func waitsForItsCtx(started chan<- struct{}) func(context.Context) error {
	return func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		return nil
	}
}

// within waits up to d for ch, and fails the test with what when it does
// not come.
func within[T any](t *testing.T, ch <-chan T, d time.Duration, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(d):
		t.Fatalf("%s did not happen within %s", what, d)
		var zero T
		return zero
	}
}

func TestLeadRunsWorkAsLeader(t *testing.T) {
	client := fake.NewClientset()
	ctx, cancel := context.WithCancel(quiet(t))
	started := make(chan struct{})
	done := startLead(ctx, client, elected(t, "pod-a"), waitsForItsCtx(started))

	within(t, started, 2*time.Second, "work's start")
	if got := holder(t, client); got != "pod-a" {
		t.Errorf("holder = %q, want pod-a", got)
	}
	cancel()
	if err := within(t, done, 5*time.Second, "lead's return"); err != nil {
		t.Errorf("lead = %v, want nil", err)
	}
}

// stopLeader runs pod-a as the leader with st's fault, and has work read
// the holder when its ctx ends. It returns what work read and lead's
// error, both after the stop.
func stopLeader(t *testing.T, client kubernetes.Interface, st settings) (string, error) {
	t.Helper()
	ctx, cancel := context.WithCancel(quiet(t))
	defer cancel()
	started := make(chan struct{})
	read := make(chan string, 1)
	done := startLead(ctx, client, st, func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		read <- holder(t, client)
		return nil
	})
	within(t, started, 2*time.Second, "work's start")
	cancel()
	err := within(t, done, 5*time.Second, "lead's return")
	return within(t, read, time.Second, "work's read of the holder"), err
}

func TestLeadLetsWorkReturnBeforeItGivesUpTheLease(t *testing.T) {
	client := fake.NewClientset()
	read, err := stopLeader(t, client, elected(t, "pod-a"))
	if read != "pod-a" {
		t.Errorf("holder as work returned = %q, want pod-a", read)
	}
	if err != nil {
		t.Errorf("lead = %v, want nil", err)
	}
	if got := holder(t, client); got != "" {
		t.Errorf("holder after lead returned = %q, want none", got)
	}
}

func TestLeadKeepsTheLeaseWithTheFault(t *testing.T) {
	client := fake.NewClientset()
	st := elected(t, "pod-a")
	st.fault = faultKeepLease
	read, err := stopLeader(t, client, st)
	if read != "pod-a" {
		t.Errorf("holder as work returned = %q, want pod-a", read)
	}
	if err != nil {
		t.Errorf("lead = %v, want nil", err)
	}
	if got := holder(t, client); got != "pod-a" {
		t.Errorf("holder after lead returned = %q, want pod-a", got)
	}
}

func TestAWaitingPodTakesALeaseThatWasGivenUp(t *testing.T) {
	client := fake.NewClientset()
	ctxA, cancelA := context.WithCancel(quiet(t))
	defer cancelA()
	startedA := make(chan struct{})
	doneA := startLead(ctxA, client, elected(t, "pod-a"), waitsForItsCtx(startedA))
	within(t, startedA, 2*time.Second, "pod-a's start")

	ctxB, cancelB := context.WithCancel(quiet(t))
	defer cancelB()
	startedB := make(chan struct{})
	doneB := startLead(ctxB, client, elected(t, "pod-b"), waitsForItsCtx(startedB))
	select {
	case <-startedB:
		t.Fatal("pod-b's work started while pod-a held the lease")
	case <-time.After(500 * time.Millisecond):
	}

	cancelA()
	if err := within(t, doneA, 5*time.Second, "pod-a's return"); err != nil {
		t.Errorf("lead of pod-a = %v, want nil", err)
	}
	returned := time.Now()
	within(t, startedB, time.Second, "pod-b's start")
	t.Logf("pod-b's work started %s after pod-a's lead returned", time.Since(returned))
	cancelB()
	if err := within(t, doneB, 5*time.Second, "pod-b's return"); err != nil {
		t.Errorf("lead of pod-b = %v, want nil", err)
	}
}

func TestLeadReturnsWorksError(t *testing.T) {
	client := fake.NewClientset()
	done := startLead(quiet(t), client, elected(t, "pod-a"), func(context.Context) error {
		return errors.New("the queue closed")
	})
	err := within(t, done, 5*time.Second, "lead's return")
	if err == nil || !strings.Contains(err.Error(), "the queue closed") {
		t.Errorf("lead = %v, want an error that holds the queue closed", err)
	}
}

func TestLeadFailsWhenTheLeaseIsLost(t *testing.T) {
	client := fake.NewClientset()
	// The fake's reactors may not change while it is in use, so the
	// reactor is there from the start and fails once failing is set.
	var failing atomic.Bool
	client.PrependReactor("update", "leases", func(k8stesting.Action) (bool, runtime.Object, error) {
		if failing.Load() {
			return true, nil, errors.New("the API server is gone")
		}
		return false, nil, nil
	})
	started := make(chan struct{})
	ended := make(chan struct{})
	done := startLead(quiet(t), client, elected(t, "pod-a"), func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		close(ended)
		return nil
	})
	within(t, started, 2*time.Second, "work's start")
	failing.Store(true)
	within(t, ended, 5*time.Second, "the end of work's ctx")
	err := within(t, done, 5*time.Second, "lead's return")
	if err == nil || !strings.Contains(err.Error(), "lost the lease orders") {
		t.Errorf("lead = %v, want an error that says it lost the lease orders", err)
	}
}

func TestLeadStopsWhileItWaits(t *testing.T) {
	held := "pod-a"
	seconds := int32(60)
	now := metav1.NewMicroTime(time.Now())
	client := fake.NewClientset(&coordinationv1.Lease{
		Name: "orders", Namespace: "orders",
		Spec: coordinationv1.LeaseSpec{
			HolderIdentity: &held, LeaseDurationSeconds: &seconds, AcquireTime: &now, RenewTime: &now,
		},
	})
	ctx, cancel := context.WithCancel(quiet(t))
	started := make(chan struct{})
	done := startLead(ctx, client, elected(t, "pod-b"), waitsForItsCtx(started))
	time.Sleep(300 * time.Millisecond)
	cancel()
	if err := within(t, done, 2*time.Second, "lead's return"); err != nil {
		t.Errorf("lead = %v, want nil", err)
	}
	select {
	case <-started:
		t.Error("work started, and pod-a held the lease")
	default:
	}
	if got := holder(t, client); got != "pod-a" {
		t.Errorf("holder = %q, want pod-a", got)
	}
}

func TestLeadRefusesTimingsThatTheElectionCannotRun(t *testing.T) {
	st := elected(t, "pod-a")
	st.retryPeriod = st.renewDeadline
	err := lead(quiet(t), fake.NewClientset(), st, func(context.Context) error {
		t.Error("work ran")
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "start the election for the lease orders") ||
		!strings.Contains(err.Error(), "renewDeadline") {
		t.Errorf("lead = %v, want the refusal to start the election for the lease orders, which names renewDeadline", err)
	}
}

// testElection is an election whose stop counts its calls.
func testElection() (*election, *int) {
	stops := 0
	return &election{stop: func() { stops++ }, ended: make(chan outcome, 1)}, &stops
}

// noWork is a work that fails the test when it runs.
func noWork(t *testing.T) func(context.Context) error {
	t.Helper()
	return func(context.Context) error {
		t.Error("work ran after the election closed")
		return nil
	}
}

func TestAnElectionThatClosedWhileWaitingRunsNoWork(t *testing.T) {
	e, stops := testElection()
	e.closeIfWaiting()
	if *stops != 1 {
		t.Errorf("closeIfWaiting ended the elector's ctx %d times, want 1", *stops)
	}
	e.run(t.Context(), t.Context(), noWork(t))
	if e.close() {
		t.Error("close = true after the election closed while waiting, want false")
	}
	if len(e.ended) != 0 || *stops != 1 {
		t.Errorf("run sent %d outcomes and the elector's ctx was ended %d times, want 0 and 1", len(e.ended), *stops)
	}
}

func TestAnElectionThatWasClosedRunsNoWork(t *testing.T) {
	e, stops := testElection()
	if e.close() {
		t.Error("close = true while waiting, want false")
	}
	e.run(t.Context(), t.Context(), noWork(t))
	if len(e.ended) != 0 || *stops != 0 {
		t.Errorf("run sent %d outcomes and the elector's ctx was ended %d times, want 0 and 0", len(e.ended), *stops)
	}
}
