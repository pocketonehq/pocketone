package pocker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
	"weak"

	"pocketone.dev/ext/contracts/instance/source/v1/sourcetest"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// openFiles is how many file descriptors the process has open.
func openFiles(t *testing.T) int {
	t.Helper()
	fds, err := os.ReadDir("/dev/fd") // /proc/self/fd on Linux
	if err != nil {
		t.Skipf("can't list open files here: %v", err)
	}
	return len(fds)
}

// appTracker counts the apps still in memory, without keeping them there.
type appTracker struct {
	mu   sync.Mutex
	apps []weak.Pointer[core.BaseApp]
}

func (a *appTracker) add(app core.App) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.apps = append(a.apps, weak.Make(app.(*core.BaseApp)))
}

func (a *appTracker) alive() (alive, all int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, p := range a.apps {
		if p.Value() != nil {
			alive++
		}
	}
	return alive, len(a.apps)
}

// eventually runs the garbage collector until cond holds, for up to 5 s: goroutines and freed apps take a moment.
func eventually(cond func() bool) bool {
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		runtime.GC()
		if cond() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
	}
}

// An app that fails to start, at whatever step, leaves nothing behind: no open file, no goroutine, and the app (with its
// JS engine) is freed. Requests retry a broken app each time, so anything left adds up.
func TestFailedStartReleasesEverything(t *testing.T) {
	const tries = 15
	goodHook := `cronAdd("tick", "* * * * *", () => {}); onTerminate((e) => e.next())
`
	for _, tc := range []struct {
		name    string
		hook    string
		migrate string
		opts    func(*ManagerOptions)
		prepare func(t *testing.T, dir string)
		want    string // in the start error
	}{
		{name: "init", want: "init: no", opts: func(o *ManagerOptions) {
			init := o.Init
			o.Init = func(inst Instance, app core.App) error { _ = init(inst, app); return errors.New("no") }
		}},
		{name: "hook file", hook: goodHook + `cronAdd("bad", "not a cron", () => {})`, want: "failed to register cron job bad"},
		{name: "migration", hook: goodHook, migrate: `migrate((app) => { throw new Error("bad migration") })`, want: "bad migration"},
		{name: "half-open databases", hook: goodHook, want: "bootstrap: ", prepare: func(t *testing.T, dir string) {
			// auxiliary.db can't be opened, once data.db is
			if err := os.MkdirAll(filepath.Join(dir, "pb_data", "auxiliary.db"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "bootstrap hook", hook: goodHook + `onBootstrap((e) => { e.next(); throw new Error("bad bootstrap") })`, want: "bad bootstrap"},
		{name: "bootstrap hook without next", hook: goodHook + `onBootstrap((e) => {})`, want: ""},
		{name: "setup", hook: goodHook, want: "setup: no", opts: func(o *ManagerOptions) {
			o.Setup = func(Instance, core.App) error { return errors.New("no") }
		}},
		{name: "setup panic", hook: goodHook, want: "boom", opts: func(o *ManagerOptions) {
			o.Setup = func(Instance, core.App) error { panic("boom") }
		}},
		// the crons are running by then
		{name: "routes", hook: goodHook + `routerAdd("GET", "/{a}/x", (e) => e.next()); routerAdd("GET", "/{b}/x", (e) => e.next())`, want: ""},
		// the hooks that stop the app break too: it is released all the same
		{name: "terminate hook without next", hook: `onTerminate((e) => {})`, migrate: `migrate((app) => { throw new Error("bad migration") })`, want: "bad migration"},
		{name: "terminate hook throws", hook: `onTerminate((e) => { throw new Error("no") })`, migrate: `migrate((app) => { throw new Error("bad migration") })`, want: "bad migration"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "a")
			for name, src := range map[string]string{"pb_hooks/main.pb.js": tc.hook, "pb_migrations/1_a.js": tc.migrate} {
				if src == "" {
					continue
				}
				p := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if tc.prepare != nil {
				tc.prepare(t, dir)
			}
			var apps appTracker
			opts := ManagerOptions{Standard: testStandard, PBRoot: root, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
				Init: func(_ Instance, app core.App) error { apps.add(app); return nil }}
			if tc.opts != nil {
				tc.opts(&opts)
			}
			_, scope := sourcetest.Scope(Instance{ID: "a", Hosts: []string{"a.test"}})
			m := NewManager(scope, opts)
			runManager(t, m)
			defer m.Shutdown()

			fail := func() {
				t.Helper()
				if err := m.StartInstance(context.Background(), "a"); err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("start: %v, want an error with %q", err, tc.want)
				}
			}
			fail() // opens what stays open for good: the instance's log
			var files, goroutines int
			eventually(func() bool { alive, _ := apps.alive(); return alive == 0 })
			files, goroutines = openFiles(t), runtime.NumGoroutine()
			for range tries {
				fail()
			}
			if !eventually(func() bool {
				alive, _ := apps.alive()
				return alive == 0 && openFiles(t) <= files && runtime.NumGoroutine() <= goroutines
			}) {
				alive, all := apps.alive()
				t.Errorf("after %d failed starts: %d of %d apps still in memory, open files %d -> %d, goroutines %d -> %d",
					tries, alive, all, files, openFiles(t), goroutines, runtime.NumGoroutine())
			}
		})
	}
}

// An app that ran leaves nothing behind either, whether it is stopped or restarts itself.
func TestStopReleasesEverything(t *testing.T) {
	root := t.TempDir()
	hooks := filepath.Join(root, "a", "pb_hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	hook := `cronAdd("tick", "* * * * *", () => {}); routerAdd("GET", "/v", (e) => e.string(200, $os.readFile("pb_hooks/v.txt").length))`
	for name, src := range map[string]string{"main.pb.js": hook, "v.txt": "abc"} {
		if err := os.WriteFile(filepath.Join(hooks, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var apps appTracker
	started := make(chan struct{}, 1)
	a := Instance{ID: "a", Hosts: []string{"a.test"}}
	_, scope := sourcetest.Scope(a)
	m := NewManager(scope, ManagerOptions{Standard: testStandard, PBRoot: root, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Init: func(_ Instance, app core.App) error { apps.add(app); return nil },
		OnEvent: func(e Event) {
			if e.Kind == EventStarted {
				started <- struct{}{}
			}
		}})
	runManager(t, m)
	defer m.Shutdown()

	stop := func() {
		t.Helper()
		if err := m.WithInstanceStopped(context.Background(), "a", func(string) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	// start, restart itself, stop
	cycle := func() {
		t.Helper()
		if got := get(m, "a.test"); got != "3" {
			t.Fatalf("GET /v = %q, want 3", got)
		}
		<-started
		app, err := m.app(a)
		if err != nil {
			t.Fatal(err)
		}
		if err := app.app.Restart(); err != nil {
			t.Fatal(err)
		}
		select {
		case <-started:
		case <-time.After(10 * time.Second):
			t.Fatal("the app didn't start again within 10 s of app.Restart()")
		}
		stop()
	}
	cycle()
	eventually(func() bool { alive, _ := apps.alive(); return alive == 0 })
	files, goroutines := openFiles(t), runtime.NumGoroutine()
	for range 5 {
		cycle()
	}
	if !eventually(func() bool {
		alive, _ := apps.alive()
		return alive == 0 && openFiles(t) <= files && runtime.NumGoroutine() <= goroutines
	}) {
		alive, all := apps.alive()
		t.Errorf("%d of %d stopped apps still in memory, open files %d -> %d, goroutines %d -> %d",
			alive, all, files, openFiles(t), goroutines, runtime.NumGoroutine())
	}
}
