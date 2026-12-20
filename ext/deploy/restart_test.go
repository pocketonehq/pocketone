package deploy

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	fsv1 "pocketone.dev/ext/contracts/instance/fs/v1"
)

// The default single-app restart re-executes the process a moment after the commit answers. It must not cut off a
// commit that started in that moment (a second deploy), and no commit may start while it restarts.
func TestDefaultRestartWaitsForWriters(t *testing.T) {
	oldDelay, oldRestart := restartDelay, restartApp
	t.Cleanup(func() { restartDelay, restartApp = oldDelay, oldRestart })
	restartDelay = 50 * time.Millisecond

	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	MustRegister(app, Config{Dir: t.TempDir()}) // default Restart
	ctx := context.Background()
	fs, err := fsv1.Contract.Must(app).Instance(ctx, fsv1.Self)
	if err != nil {
		t.Fatal(err)
	}

	var commitInFlight atomic.Bool
	lockedDuringRestart := make(chan bool, 1)
	restarted := make(chan bool, 1)
	restartApp = func(core.App) error {
		inFlight := commitInFlight.Load()
		// a commit that tries to start now must wait for the restart
		got := make(chan func(), 1)
		go func() { u, _ := fs.Lock(ctx); got <- u }()
		select {
		case u := <-got:
			u()
			lockedDuringRestart <- false
		case <-time.After(100 * time.Millisecond):
			lockedDuringRestart <- true
			go func() { (<-got)() }()
		}
		restarted <- inFlight
		return nil
	}

	// commit 1 asks for a restart and answers
	if startErr, err := fs.Restart(ctx, nil); startErr != nil || err != nil {
		t.Fatal(startErr, err)
	}
	// commit 2 starts before the delayed restart fires and takes longer than the delay
	unlock, err := fs.Lock(ctx)
	if err != nil {
		t.Fatal(err)
	}
	commitInFlight.Store(true)
	time.Sleep(3 * restartDelay)
	commitInFlight.Store(false)
	unlock()

	select {
	case inFlight := <-restarted:
		if inFlight {
			t.Fatal("the restart ran while commit 2 was applying")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no restart after commit 2 finished")
	}
	if !<-lockedDuringRestart {
		t.Fatal("a commit could start while the app restarted")
	}
	// the lock is free again once restart returns (an isolate under Pocker keeps running the old process until stopped)
	done := make(chan struct{})
	go func() { u, _ := fs.Lock(ctx); u(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the writers' lock stayed held after the restart returned")
	}
}
