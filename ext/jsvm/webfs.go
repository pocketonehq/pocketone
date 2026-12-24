package jsvm

import (
	"context"
	"mime"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

// The web's file system (std/internal/webfs.js): where its files are, and which are open.

// fileLocks are the files open through the web's file system, in an app's VM and its workers'. A file opened with kind ""
// is open once; with any other kind, as often as asked, in that kind only.
type fileLocks struct {
	mu sync.Mutex
	m  map[string]*fileLock
}

// appCounts is what an app has open, in its VM and its workers'.
type appCounts struct{ files, sockets, responses atomic.Int64 }

// takeOne counts one more, unless there are most already.
func takeOne(n *atomic.Int64, most int64) bool {
	if n.Add(1) > most {
		n.Add(-1)
		return false
	}
	return true
}

type fileLock struct {
	kind string
	by   map[*VM]int
}

func (l *fileLocks) take(vm *VM, path, kind string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if vm.base.Err() != nil {
		return false
	}
	f := l.m[path]
	if f == nil {
		if l.m == nil {
			l.m = map[string]*fileLock{}
		}
		l.m[path] = &fileLock{kind, map[*VM]int{vm: 1}}
		return true
	}
	if kind == "" || f.kind != kind {
		return false
	}
	f.by[vm]++
	return true
}

func (l *fileLocks) give(vm *VM, path string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if f := l.m[path]; f != nil && f.by[vm] > 0 {
		if f.by[vm]--; f.by[vm] == 0 {
			l.drop(path, vm)
		}
	}
}

func (l *fileLocks) drop(path string, vm *VM) {
	f := l.m[path]
	delete(f.by, vm)
	if len(f.by) == 0 {
		delete(l.m, path)
	}
}

// open says whether path, or a file below it, is open.
func (l *fileLocks) open(path string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for p := range l.m {
		if p == path || strings.HasPrefix(p, path+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// locks are the app's, released with the VM that took them.
func (vm *VM) locks() *fileLocks {
	if vm.fileLocks == nil {
		vm.fileLocks = &fileLocks{}
	}
	l := vm.fileLocks
	vm.locksOnce.Do(func() {
		context.AfterFunc(vm.base, func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			for p := range l.m {
				l.drop(p, vm)
			}
		})
	})
	return l
}

func init() {
	stdNatives["webfsDir"] = func(c *call) (any, error) {
		if c.vm.StorageDir == "" {
			return "", nil
		}
		return filepath.Abs(c.vm.StorageDir)
	}
	stdNatives["webfsValidName"] = func(c *call) (any, error) {
		n := c.str(0)
		return n != "" && n != "." && !strings.ContainsAny(n, "/\\\x00") && filepath.IsLocal(n), nil
	}
	stdNatives["webfsMimeType"] = func(c *call) (any, error) {
		t, _, _ := strings.Cut(mime.TypeByExtension(filepath.Ext(c.str(0))), ";")
		return t, nil
	}
	stdNatives["webfsLock"] = func(c *call) (any, error) { return c.vm.locks().take(c.vm, c.str(0), c.str(1)), nil }
	stdNatives["webfsUnlock"] = func(c *call) (any, error) { c.vm.locks().give(c.vm, c.str(0)); return nil, nil }
	stdNatives["webfsLocked"] = func(c *call) (any, error) { return c.vm.locks().open(c.str(0)), nil }
}
