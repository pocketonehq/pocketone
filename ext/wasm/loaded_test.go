package wasm_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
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
	// Timeout also limits how long a call waits for room. Two fit at a time and most load their module again, which on a
	// slow machine under -race takes longer than the default lets the last ones wait.
	e := newApp(t, wasm.Config{MaxModulesMB: 4, Timeout: time.Minute}, func(_ core.App, dir string) {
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

// TestNothingLeftOver: a loaded module keeps nothing of the calls it ran, whether they worked, crashed or ran out of
// time. Each call has 4 MB of memory, so 200 left behind would be 800 MB.
func TestNothingLeftOver(t *testing.T) {
	// not parallel: it measures the process's memory
	program := func(body ...byte) []byte {
		b := []byte{0, 'a', 's', 'm', 1, 0, 0, 0,
			1, 4, 1, 0x60, 0, 0, // type: ()
			3, 2, 1, 0, // one function
			5, 3, 1, 0, 64, // memory: 64 pages, 4 MB
			7, 10, 1, 6, '_', 's', 't', 'a', 'r', 't', 0, 0}
		body = append(append([]byte{0}, body...), 0x0b)
		return append(b, append([]byte{10, byte(len(body) + 2), 1, byte(len(body))}, body...)...)
	}
	calls := newApp(t, wasm.Config{}, func(_ core.App, dir string) {
		install(t, dir, "works", program())
		install(t, dir, "crashes", program(0x00)) // unreachable
	})
	endless := newApp(t, wasm.Config{Timeout: 5 * time.Millisecond}, func(_ core.App, dir string) {
		install(t, dir, "endless", program(0x03, 0x40, 0x0c, 0, 0x0b)) // loop: br 0
	})
	heap := func() int64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return int64(m.HeapAlloc)
	}
	for name, code := range map[string]string{"works": "", "crashes": wasm.CodeCrashed, "endless": wasm.CodeTimeout} {
		e := calls
		if name == "endless" {
			e = endless // the only one with a time limit it's meant to reach
		}
		run := func() {
			_, err := e.h.Call(context.Background(), name, "run", nil)
			if code == "" && err != nil {
				t.Fatalf("%s: %v", name, err)
			} else if code != "" {
				failsWith(t, err, code)
			}
		}
		run()
		loaded, before := e.h.Loaded()[name], heap()
		for range 200 {
			run()
		}
		if e.h.Loaded()[name] != loaded {
			t.Fatalf("%s: loaded again", name)
		}
		grown := (heap() - before) >> 20
		t.Logf("%s: %d MB more after 200 calls", name, grown)
		if grown > 40 {
			t.Errorf("%s: %d MB left over from 200 calls", name, grown)
		}
	}
}
