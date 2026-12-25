package standard_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"weak"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/contracts/instance/source/v1/sourcetest"
	"pocketone.dev/ext/pocker"
	"pocketone.dev/ext/standard"
)

// A Pocker instance that fails to start, or stops, is freed with the standard extensions on it too: none of them holds on
// to it.
func TestPockerStoppedInstanceIsFreed(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"hook file": {"pb_hooks/main.pb.js": `cronAdd("bad", "not a cron", () => {})`},
		"migration": {"pb_migrations/1_a.js": `migrate((app) => { throw new Error("no") })`},
		"routes":    {"pb_hooks/main.pb.js": `routerAdd("GET", "/{a}/x", (e) => e.next()); routerAdd("GET", "/{b}/x", (e) => e.next())`},
		"stopped":   {"pb_hooks/main.pb.js": `routerAdd("GET", "/x", (e) => e.next())`}, // starts, then stops
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for file, src := range files {
				p := filepath.Join(root, "a", file)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var apps []weak.Pointer[core.BaseApp]
			m := pocker.NewManager(sourcetest.ScopeOf(pocker.Instance{ID: "a", Hosts: []string{"a.test"}}), pocker.ManagerOptions{
				PBRoot:   root,
				Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
				Standard: standard.New(),
				Init: func(_ pocker.Instance, app core.App) error {
					apps = append(apps, weak.Make(app.(*core.BaseApp)))
					return nil
				},
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			go m.Run(ctx)
			defer m.Shutdown()
			for deadline := time.Now().Add(10 * time.Second); !m.Ready(); time.Sleep(10 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatal("manager not ready")
				}
			}

			// what the process holds once the app is freed, or after 10 s
			settle := func(files, goroutines int) (alive, f, g int) {
				for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
					runtime.GC()
					alive = 0
					for _, p := range apps {
						if p.Value() != nil {
							alive++
						}
					}
					fds, _ := os.ReadDir("/dev/fd")
					f, g = len(fds), runtime.NumGoroutine()
					if alive == 0 && f <= files && g <= goroutines || time.Now().After(deadline) {
						return alive, f, g
					}
				}
			}
			run := func() {
				t.Helper()
				if err := m.StartInstance(ctx, "a"); (err == nil) != (name == "stopped") {
					t.Fatalf("start: %v", err)
				}
				if err := m.WithInstanceStopped(ctx, "a", func(string) error { return nil }); err != nil {
					t.Fatal(err)
				}
			}
			run()
			_, files, goroutines := settle(1<<30, 1<<30)
			for range 5 {
				run()
			}
			if alive, f, g := settle(files, goroutines); alive > 0 || f > files || g > goroutines {
				t.Errorf("after 5 more starts: %d of %d apps still in memory, open files %d -> %d, goroutines %d -> %d",
					alive, len(apps), files, f, goroutines, g)
			}
		})
	}
}
