package pocker

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"pocketone.dev/ext/contracts/instance/source/v1/sourcetest"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Nothing starts an app once Shutdown has begun: not the restart that follows app.Restart(), not a late request.
func TestNoStartAfterShutdown(t *testing.T) {
	a := Instance{ID: "a", Hosts: []string{"a.test"}}
	_, scope := sourcetest.Scope(a)
	m := NewManager(scope, ManagerOptions{Standard: testStandard, PBRoot: t.TempDir(),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	runManager(t, m)
	if err := m.StartInstance(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	m.Shutdown()
	defer m.Shutdown() // stops the app this test is about, if one does start

	if err := m.StartInstance(context.Background(), "a"); err == nil { // what app.Restart() does last
		t.Error("StartInstance started an app after Shutdown")
	}
	w := httptest.NewRecorder()
	m.ServeInstance(w, httptest.NewRequest("GET", "http://a.test/api/health", nil), a)
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("a request after Shutdown: status %d, want 503", w.Code)
	}
	if m.Running("a") {
		t.Error("an app is running after Shutdown")
	}
}

// Shutdown waits for an app that is already stopping for another reason, though its instance is no longer listed.
func TestShutdownWaitsForStoppingApps(t *testing.T) {
	for name, stop := range map[string]func(m *Manager, src *sourcetest.Source){
		"removed": func(_ *Manager, src *sourcetest.Source) { src.Delete("a") },
		"maintenance": func(m *Manager, _ *sourcetest.Source) {
			go m.WithInstanceStopped(context.Background(), "a", func(string) error { return nil })
		},
	} {
		t.Run(name, func(t *testing.T) {
			src, scope := sourcetest.Scope(Instance{ID: "a", Hosts: []string{"a.test"}})
			stopping, release := make(chan struct{}), make(chan struct{})
			var app core.App
			m := NewManager(scope, ManagerOptions{Standard: testStandard, PBRoot: t.TempDir(),
				Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
				Init: func(_ Instance, a core.App) error {
					app = a
					a.OnTerminate().BindFunc(func(e *core.TerminateEvent) error {
						close(stopping)
						<-release
						return e.Next()
					})
					return nil
				},
			})
			runManager(t, m)
			if err := m.StartInstance(context.Background(), "a"); err != nil {
				t.Fatal(err)
			}
			stop(m, src)
			<-stopping
			time.AfterFunc(100*time.Millisecond, func() { close(release) }) // the app is slow to stop
			m.Shutdown()
			if app.IsBootstrapped() {
				t.Error("Shutdown returned while the app's databases were still open")
			}
		})
	}
}
