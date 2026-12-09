package main

import (
	"context"
	"fmt"
	"sync"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/leaderelection"
	"k8s.io/client-go/tools/leaderelection/resourcelock"
)

// Holds the election for the lease until ctx ends, and runs work while
// this pod is the leader. At the stop it lets work return and then gives
// up the lease; with the fault keep-lease it keeps it. It returns work's
// error, an error when the election cannot start, or an error when the
// lease is lost while ctx lives.
func lead(ctx context.Context, client kubernetes.Interface, s settings, work func(context.Context) error) error {
	// The elector's ctx does not end with ctx: it ends when work has
	// returned, or when ctx ends before work started.
	electing, stopElecting := context.WithCancel(context.WithoutCancel(ctx))
	defer stopElecting()
	e := &election{stop: stopElecting, ended: make(chan outcome, 1)}
	elector, err := leaderelection.NewLeaderElector(leaderelection.LeaderElectionConfig{
		Lock: &resourcelock.LeaseLock{
			LeaseMeta:  metav1.ObjectMeta{Name: s.leaseName, Namespace: s.podNamespace},
			Client:     client.CoordinationV1(),
			LockConfig: resourcelock.ResourceLockConfig{Identity: s.podName},
		},
		LeaseDuration: s.leaseDuration,
		RenewDeadline: s.renewDeadline,
		RetryPeriod:   s.retryPeriod,
		// With it, the elector gives up the lease by a record with no
		// holder when its ctx ends, and also when it fails to renew.
		ReleaseOnCancel: s.fault != faultKeepLease,
		Name:            s.leaseName,
		Callbacks: leaderelection.LeaderCallbacks{
			OnStartedLeading: func(leading context.Context) { e.run(ctx, leading, work) },
			OnStoppedLeading: func() {},
		},
	})
	if err != nil {
		return fmt.Errorf("start the election for the lease %s: %w", s.leaseName, err)
	}
	stopWaiting := context.AfterFunc(ctx, e.closeIfWaiting)
	defer stopWaiting()
	elector.Run(electing)
	if !e.close() {
		// The elector returned before work started: ctx ended while this
		// pod waited, or the lease was lost at once.
		if ctx.Err() == nil {
			return lostLease(s)
		}
		return nil
	}
	o := <-e.ended
	if o.err != nil {
		return o.err
	}
	if o.lost && ctx.Err() == nil {
		return lostLease(s)
	}
	return nil
}

// lostLease is the error for a lease that this pod lost while it lived.
func lostLease(s settings) error {
	return fmt.Errorf("lost the lease %s in %s while the system ran: the lease was not renewed within %s", s.leaseName, s.podNamespace, s.renewDeadline)
}

// Where one pod's election stands, as lead sees it.
type phase int

const (
	waiting phase = iota // for the lease; work has not started
	working              // work started, and may have returned
	closed               // the election ended before work started
)

// What work's end tells lead: work's error, and whether the lease was
// lost before work returned.
type outcome struct {
	err  error
	lost bool
}

// One pod's election, in which work runs at most once. The elector starts
// work in a goroutine of its own and does not wait for it, so the phase
// tells lead whether to wait for work's outcome.
type election struct {
	mu    sync.Mutex
	phase phase
	stop  context.CancelFunc // ends the elector's ctx
	ended chan outcome       // work's outcome, once
}

// run runs work while this pod leads, unless the election has closed.
// work's ctx ends with ctx or with leading, which ends when the lease is
// lost. When work returns, run sends its outcome and then ends the
// elector's ctx. So at the stop the elector gives up the lease after work
// has returned. A lost lease goes the other way round: client-go gives
// up the lease first (with ReleaseOnCancel) and ends leading only then,
// so a waiting pod may start to consume before this pod's work returns.
func (e *election) run(ctx, leading context.Context, work func(context.Context) error) {
	e.mu.Lock()
	if e.phase == closed {
		e.mu.Unlock()
		return
	}
	e.phase = working
	e.mu.Unlock()
	workCtx, cancel := context.WithCancel(leading)
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	err := work(workCtx)
	e.ended <- outcome{err: err, lost: leading.Err() != nil}
	e.stop()
}

// closeIfWaiting ends the elector's ctx when work has not started: ctx
// ended while this pod waited for the lease.
func (e *election) closeIfWaiting() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.phase == waiting {
		e.phase = closed
		e.stop()
	}
}

// close keeps work from starting from now on, and reports whether it
// started.
func (e *election) close() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.phase == waiting {
		e.phase = closed
	}
	return e.phase == working
}
