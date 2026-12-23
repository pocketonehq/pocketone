package wasm

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"pocketone.dev/wazero"
)

// A module stays loaded after a call, so the next call starts its program right away: loading it again takes 1 to 3 ms
// for a small module and ~40 ms for a Go one. Only the machine code is kept. Every call still runs the program from
// its start in memory of its own (runModule), so nothing from one call reaches another.
//
// The modules loaded in an app add up to at most MaxModulesMB, like the ones running, so keeping them never takes more
// than running them did: a module that needs the room unloads those not called for the longest time. A module nobody
// calls for idleAfter is unloaded too, and all of them are when the app stops.

// idleAfter is how long a module stays loaded with no calls.
const idleAfter = 5 * time.Minute

// errGaveUp is load giving up because the call's context ended while another call was compiling the same module.
var errGaveUp = errors.New("gave up waiting")

// loaded is a module ready to run, shared by every call of it.
type loaded struct {
	rt   wazero.Runtime
	mod  wazero.CompiledModule
	file os.FileInfo // the file it was read from, as it was then
	size int         // its module's size in bytes

	// under Host.loadMu
	calls int       // the calls using it now
	used  time.Time // when the last call of it ended
	gone  bool      // unloaded, replaced or never kept: closed when its last call ends
}

// close frees the module's machine code (the cache keeps it on disk).
func (l *loaded) close() {
	l.mod.Close(context.Background())
	l.rt.Close(context.Background())
}

// isFile is whether the module was read from the file fi describes, unchanged since.
func (l *loaded) isFile(fi os.FileInfo) bool {
	return os.SameFile(l.file, fi) && l.file.Size() == fi.Size() && l.file.ModTime().Equal(fi.ModTime())
}

// load is the module as its file is now, ready to run: the one kept from an earlier call while the file is the same,
// else read and compiled (or its machine code loaded from the cache). Whoever gets it calls done when finished.
func (m *module) load(ctx context.Context) (l *loaded, done func(), err error) {
	h := m.host
	fi, err := os.Stat(h.path(m.name)) // before reading it: a change after this is seen by the next call
	if err != nil {
		return nil, nil, err
	}
	h.loadMu.Lock()
	if l := h.loaded[m.name]; l != nil && l.isFile(fi) {
		l.calls++
		h.loadMu.Unlock()
		return l, func() { h.done(l) }, nil
	}
	h.unload(m.name)
	h.makeRoom(int(fi.Size())) // first, so compiling doesn't come on top of a full set
	h.loadMu.Unlock()

	code, err := m.read()
	if err != nil {
		return nil, nil, err
	}
	rt, err := newRuntime(context.WithoutCancel(ctx), h.cfg.MaxCallMemoryMB, h.cache)
	if err != nil {
		return nil, nil, fmt.Errorf("runtime: %w", err)
	}
	mod, err := compile(ctx, rt, code)
	if err != nil {
		rt.Close(context.Background())
		if ctx.Err() != nil {
			return nil, nil, errGaveUp
		}
		return nil, nil, fmt.Errorf("module: %w", err)
	}
	l = &loaded{rt: rt, mod: mod, file: fi, size: len(code), calls: 1}
	if err := checkModule(mod); err != nil {
		l.close()
		return nil, nil, fmt.Errorf("module: %w", err)
	}

	h.loadMu.Lock()
	defer h.loadMu.Unlock()
	if h.keep {
		h.unload(m.name) // another call loaded it meanwhile: the calls after this one use this copy
		h.makeRoom(l.size)
		h.loaded[m.name] = l
	} else {
		l.gone = true // the app stopped
	}
	return l, func() { h.done(l) }, nil
}

// done ends a call's use of l.
func (h *Host) done(l *loaded) {
	h.loadMu.Lock()
	defer h.loadMu.Unlock()
	l.calls--
	l.used = time.Now()
	if l.calls > 0 {
		return
	}
	if l.gone {
		l.close()
	} else if h.idle == nil {
		h.idle = time.AfterFunc(h.idleAfter, h.unloadIdle)
	}
}

// unload stops keeping the module called name: it's closed now, or when the calls using it end. With loadMu held.
func (h *Host) unload(name string) {
	l := h.loaded[name]
	if l == nil {
		return
	}
	delete(h.loaded, name)
	l.gone = true
	if l.calls == 0 {
		l.close()
	}
}

// makeRoom unloads modules no call is using, the longest unused first, until one of size bytes fits in MaxModulesMB
// beside those left. With loadMu held.
func (h *Host) makeRoom(size int) {
	for {
		total, oldest := size, ""
		for name, l := range h.loaded {
			total += l.size
			if l.calls == 0 && (oldest == "" || l.used.Before(h.loaded[oldest].used)) {
				oldest = name
			}
		}
		if total <= h.cfg.MaxModulesMB<<20 || oldest == "" {
			return
		}
		h.unload(oldest)
	}
}

// unloadIdle unloads the modules not called for idleAfter, and comes back for the others when the next is due.
func (h *Host) unloadIdle() {
	h.loadMu.Lock()
	defer h.loadMu.Unlock()
	h.idle = nil
	next := time.Duration(-1)
	for name, l := range h.loaded {
		if l.calls > 0 {
			continue // done sets the timer again
		}
		if left := h.idleAfter - time.Since(l.used); left <= 0 {
			h.unload(name)
		} else if next < 0 || left < next {
			next = left
		}
	}
	if next >= 0 {
		h.idle = time.AfterFunc(next, h.unloadIdle)
	}
}

// keepLoaded turns keeping modules on (the app serves) or off (it stops), which unloads them all.
func (h *Host) keepLoaded(on bool) {
	h.loadMu.Lock()
	defer h.loadMu.Unlock()
	h.keep = on
	if on {
		return
	}
	if h.idle != nil {
		h.idle.Stop()
		h.idle = nil
	}
	for name := range h.loaded {
		h.unload(name)
	}
}
