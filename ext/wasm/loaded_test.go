package wasm_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/wasm"
)

func mustRun(t *testing.T, e env, name string) {
	t.Helper()
	if _, err := e.h.Call(context.Background(), name, "run", nil); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func failsWith(t *testing.T, err error, code string) {
	t.Helper()
	var we *wasm.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("got %v, want %s", err, code)
	}
}

// eventually waits up to 5 s for ok.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal(what)
		}
	}
}

// TestStaysLoaded: a module is loaded once and the next calls use it; a changed or removed file unloads it, even when
// the new file has the same size and time, and so does the app stopping.
func TestStaysLoaded(t *testing.T) {
	t.Parallel()
	e := newApp(t, wasm.Config{}, func(_ core.App, dir string) { install(t, dir, "m", tiny(false, 0)) })
	if n := len(e.h.Loaded()); n != 0 {
		t.Fatalf("%d loaded before any call", n)
	}
	mustRun(t, e, "m")
	first := e.h.Loaded()["m"]
	for range 5 {
		mustRun(t, e, "m")
	}
	if got := e.h.Loaded()["m"]; got != first || first.Closed() {
		t.Fatal("loaded again for a later call")
	}

	// replaced by a file of the same size and time
	path := filepath.Join(e.dir, "m.pb.wasm")
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	next := filepath.Join(e.dir, ".next")
	if err := os.WriteFile(next, tiny(false, 0), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(next, fi.ModTime(), fi.ModTime()); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(next, path); err != nil {
		t.Fatal(err)
	}
	mustRun(t, e, "m")
	second := e.h.Loaded()["m"]
	if second == first || !first.Closed() || second.Closed() {
		t.Fatal("the replaced file: still the old module")
	}

	os.Remove(path)
	_, err = e.h.Call(context.Background(), "m", "run", nil)
	failsWith(t, err, wasm.CodeNotFound)
	if len(e.h.Loaded()) != 0 || !second.Closed() {
		t.Fatal("the removed module is still loaded")
	}

	// a broken file isn't kept
	install(t, e.dir, "m", tiny(false, 0)[:20])
	_, err = e.h.Call(context.Background(), "m", "run", nil)
	failsWith(t, err, wasm.CodeNotLoaded)
	if len(e.h.Loaded()) != 0 {
		t.Fatal("kept a broken module")
	}

	install(t, e.dir, "m", tiny(false, 0))
	mustRun(t, e, "m")
	last := e.h.Loaded()["m"]
	if err := e.app.OnTerminate().Trigger(&core.TerminateEvent{App: e.app}); err != nil {
		t.Fatal(err)
	}
	if len(e.h.Loaded()) != 0 || !last.Closed() {
		t.Fatal("still loaded after the app stopped")
	}
}

// TestLoadedRoom: the modules loaded add up to at most MaxModulesMB; the one not called for the longest time goes.
func TestLoadedRoom(t *testing.T) {
	t.Parallel()
	e := newApp(t, wasm.Config{MaxModulesMB: 4}, func(_ core.App, dir string) {
		for _, name := range []string{"a", "b", "c"} {
			install(t, dir, name, tiny(false, 3<<19)) // 1.5 MB: two fit
		}
	})
	mustRun(t, e, "a")
	mustRun(t, e, "b")
	mustRun(t, e, "a")
	b := e.h.Loaded()["b"]
	mustRun(t, e, "c")
	l := e.h.Loaded()
	_, hasA := l["a"]
	_, hasC := l["c"]
	if len(l) != 2 || !hasA || !hasC || !b.Closed() {
		t.Fatalf("loaded: %v", l)
	}
}

// TestLoadedIdle: a module nobody calls is unloaded after a while, and the next call loads it again.
func TestLoadedIdle(t *testing.T) {
	t.Parallel()
	e := newApp(t, wasm.Config{}, func(_ core.App, dir string) {
		install(t, dir, "a", tiny(false, 0))
		install(t, dir, "b", tiny(false, 0))
	})
	e.h.SetIdleAfter(200 * time.Millisecond)
	mustRun(t, e, "a")
	a := e.h.Loaded()["a"]
	time.Sleep(100 * time.Millisecond)
	mustRun(t, e, "b") // due later than a: the timer has to come back for it
	eventually(t, "still loaded with no calls", func() bool { return len(e.h.Loaded()) == 0 })
	if !a.Closed() {
		t.Fatal("unloaded but not freed")
	}
	mustRun(t, e, "a")
}

// TestUnloadWhileRunning: a module replaced while a call runs it is freed when that call ends, not before.
func TestUnloadWhileRunning(t *testing.T) {
	t.Parallel()
	e := newApp(t, wasm.Config{Timeout: time.Second}, func(_ core.App, dir string) { install(t, dir, "m", tiny(true, 0)) })
	ended := make(chan error, 1)
	go func() {
		_, err := e.h.Call(context.Background(), "m", "run", nil)
		ended <- err
	}()
	eventually(t, "never loaded", func() bool { return len(e.h.Loaded()) == 1 })
	old := e.h.Loaded()["m"]
	install(t, e.dir, "m", tiny(false, 0))
	mustRun(t, e, "m")
	if e.h.Loaded()["m"] == old || old.Closed() {
		t.Fatal("the running call lost its module")
	}
	failsWith(t, <-ended, wasm.CodeTimeout)
	if !old.Closed() {
		t.Fatal("not freed after its last call")
	}
}

// TestLoadedTogether: many calls at once, of modules that push each other out, change and go idle, all work.
func TestLoadedTogether(t *testing.T) {
	t.Parallel()
	names := []string{"a", "b", "c"}
	e := newApp(t, wasm.Config{MaxModulesMB: 4}, func(_ core.App, dir string) {
		for _, name := range names {
			install(t, dir, name, tiny(false, 3<<19))
		}
	})
	e.h.SetIdleAfter(time.Millisecond)
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 25 {
				if _, err := e.h.Call(context.Background(), names[(i+j)%3], "run", nil); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	for range 20 {
		next := filepath.Join(e.dir, ".next")
		if err := os.WriteFile(next, tiny(false, 3<<19), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(next, filepath.Join(e.dir, "a.pb.wasm")); err != nil {
			t.Fatal(err)
		}
		time.Sleep(3 * time.Millisecond)
	}
	wg.Wait()
	eventually(t, "modules left loaded", func() bool { return len(e.h.Loaded()) == 0 })
}
