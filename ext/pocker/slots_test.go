package pocker

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/contracts/instance/source/v1/sourcetest"
	runtimev1 "pocketone.dev/ext/contracts/runtime/v1"
)

// On app.Restart() the old app is shut and turned away before anything hears that the instance is restarting: a
// supervisor that starts it again on that signal must not open a second app on the same folder.
func TestAppRestartClosesBeforeExit(t *testing.T) {
	a := Instance{ID: "a", Hosts: []string{"a.test"}}
	_, scope := sourcetest.Scope(a)
	m := NewManager(scope, ManagerOptions{Standard: testStandard, PBRoot: t.TempDir(),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	runManager(t, m)
	defer m.Shutdown()
	if err := m.StartInstance(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	m.mu.RLock()
	old := m.apps["a"]
	m.mu.RUnlock()

	var mu sync.Mutex
	var openAtExit, admitsAtExit, seen bool
	m.OnExit(func(x runtimev1.Exit) {
		if x.InstanceID != "a" || !x.Restarting {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if seen {
			return
		}
		seen = true
		openAtExit = old.app.app.IsBootstrapped()
		if admitsAtExit = old.enter(); admitsAtExit {
			old.inflight.Done()
		}
	})
	if err := old.app.app.Restart(); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if !seen {
		t.Fatal("no restarting exit")
	}
	if openAtExit {
		t.Error("the old app's databases were still open when the restart was announced")
	}
	if admitsAtExit {
		t.Error("the old app still took requests when the restart was announced")
	}
}

// WithInstanceStopped given up while the app is still starting: the app is stopped once its start finishes, not left
// running with nothing tracking it.
func TestWithInstanceStoppedCanceledDuringStart(t *testing.T) {
	a := Instance{ID: "a", Hosts: []string{"a.test"}}
	_, scope := sourcetest.Scope(a)
	entered, release := make(chan struct{}), make(chan struct{})
	var started core.App
	m := NewManager(scope, ManagerOptions{Standard: testStandard, PBRoot: t.TempDir(),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Init: func(inst Instance, app core.App) error {
			if started == nil {
				started = app
				close(entered)
				<-release
			}
			return nil
		},
	})
	runManager(t, m)
	defer m.Shutdown()
	exited := make(chan struct{}, 1)
	m.OnExit(func(x runtimev1.Exit) {
		if x.InstanceID == "a" && x.Err == nil {
			select {
			case exited <- struct{}{}:
			default:
			}
		}
	})

	startErr := make(chan error, 1)
	go func() { startErr <- m.StartInstance(context.Background(), "a") }()
	<-entered

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ran := false
	if err := m.WithInstanceStopped(ctx, "a", func(string) error { ran = true; return nil }); err == nil {
		t.Fatal("WithInstanceStopped: want the context's error")
	}
	if ran {
		t.Fatal("fn ran after the context was canceled")
	}
	close(release)
	if err := <-startErr; err != nil {
		t.Fatal(err)
	}
	select { // the app's stop is its exit signal
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("the abandoned app was never stopped")
	}
	if started.IsBootstrapped() {
		t.Fatal("the abandoned app's databases are still open")
	}
}
