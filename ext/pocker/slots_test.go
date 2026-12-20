package pocker

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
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

// A request already past Precheck (or a start racing maintenance) doesn't open an app while WithInstanceStopped
// holds the instance: it's turned away with a 503, and nothing starts until maintenance ends.
func TestNoStartDuringMaintenance(t *testing.T) {
	a := Instance{ID: "a", Hosts: []string{"a.test"}}
	_, scope := sourcetest.Scope(a)
	m := NewManager(scope, ManagerOptions{Standard: testStandard, PBRoot: t.TempDir(),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	runManager(t, m)
	defer m.Shutdown()
	var code int
	var running bool
	err := m.WithInstanceStopped(context.Background(), "a", func(string) error {
		w := httptest.NewRecorder()
		m.ServeInstance(w, httptest.NewRequest("GET", "http://a.test/api/health", nil), a)
		code, running = w.Code, m.Running("a")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if running {
		t.Fatal("an app started on the folder while the instance was under maintenance")
	}
	if code != http.StatusServiceUnavailable {
		t.Fatalf("status %d, want 503", code)
	}
	// after maintenance the next request starts it
	w := httptest.NewRecorder()
	m.ServeInstance(w, httptest.NewRequest("GET", "http://a.test/api/health", nil), a)
	if w.Code != 200 || !m.Running("a") {
		t.Fatalf("after maintenance: %d, running %v", w.Code, m.Running("a"))
	}
}

// A request that resolved the instance before it was blocked (powered off, suspended) doesn't start it.
func TestNoStartWhenBlocked(t *testing.T) {
	a := Instance{ID: "a", Hosts: []string{"a.test"}}
	src, scope := sourcetest.Scope(a)
	m := NewManager(scope, ManagerOptions{Standard: testStandard, PBRoot: t.TempDir(),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	runManager(t, m)
	defer m.Shutdown()
	blocked := a
	blocked.Blocked = &Blocked{Status: 409, Message: "instance is powered off"}
	src.Set(blocked)
	deadline := time.Now().Add(3 * time.Second)
	for {
		if cur, _ := m.dir.Get("a"); cur.Blocked != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the block never reached the directory")
		}
		time.Sleep(10 * time.Millisecond)
	}
	w := httptest.NewRecorder()
	m.ServeInstance(w, httptest.NewRequest("GET", "http://a.test/api/health", nil), a) // a: resolved before the block
	if m.Running("a") || w.Code != 409 {
		t.Fatalf("status %d, running %v: a blocked instance was started", w.Code, m.Running("a"))
	}
}
