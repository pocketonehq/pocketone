package extkit

import (
	"context"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func newBootstrapped(t *testing.T) *tests.TestApp {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	return app
}

// stop runs what a runtime does to stop an app: terminate hooks, then its databases close.
func stop(app core.App) error {
	return app.OnTerminate().Trigger(&core.TerminateEvent{App: app}, func(e *core.TerminateEvent) error {
		return e.App.ResetBootstrapState()
	})
}

// The app's databases close only after its background work has returned.
func TestGoWaitsBeforeDatabasesClose(t *testing.T) {
	app := newBootstrapped(t)
	started := make(chan struct{})
	var sawDB bool
	Go(app, "test", func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		time.Sleep(50 * time.Millisecond) // a write finishing after the stop began
		sawDB = app.DB() != nil && app.IsBootstrapped()
	})
	<-started
	if err := stop(app); err != nil {
		t.Fatal(err)
	}
	if !sawDB {
		t.Fatal("the databases closed before the work returned")
	}
}

// Work that outlives StopWait and then reads the closed database (del-1, Dec 19: llm-search's worker) panics on its
// own goroutine; the panic is recovered instead of ending the process.
func TestGoRecoversReadAfterClose(t *testing.T) {
	old := StopWait
	StopWait = 20 * time.Millisecond
	t.Cleanup(func() { StopWait = old })
	app := newBootstrapped(t)
	SetAppID(app, "inst1")

	release, done := make(chan struct{}), make(chan struct{})
	Go(app, "slow", func(ctx context.Context) {
		defer close(done)
		<-release // ignores ctx, like a call that takes none
		var n int
		_ = app.DB().Select("count(*)").From("_params").Row(&n) // nil database: panics
	})
	before := RecoveredPanics()
	if err := stop(app); err != nil {
		t.Fatal(err)
	}
	close(release)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the work never returned")
	}
	deadline := time.Now().Add(2 * time.Second)
	for RecoveredPanics() == before && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if RecoveredPanics() != before+1 {
		t.Fatalf("recovered panics = %d, want %d", RecoveredPanics(), before+1)
	}
}

func TestGoDetachedRecovers(t *testing.T) {
	before := RecoveredPanics()
	done := make(chan struct{})
	GoDetached(nil, "boom", func() {
		defer close(done)
		panic("boom")
	})
	<-done
	deadline := time.Now().Add(2 * time.Second)
	for RecoveredPanics() == before && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if RecoveredPanics() != before+1 {
		t.Fatal("panic not recovered")
	}
}

// After a restart (bootstrap cleared, then again) new work gets a live context.
func TestGoAfterRebootstrap(t *testing.T) {
	app := newBootstrapped(t)
	Go(app, "first", func(ctx context.Context) { <-ctx.Done() })
	if err := app.ResetBootstrapState(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan bool, 1)
	Go(app, "while stopped", func(ctx context.Context) { ended <- ctx.Err() != nil })
	if !<-ended {
		t.Fatal("work started while stopped must get an ended context")
	}
	if err := app.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	live := make(chan bool, 1)
	Go(app, "second", func(ctx context.Context) { live <- ctx.Err() == nil })
	if !<-live {
		t.Fatal("work after re-bootstrap must get a live context")
	}
}
