package jsvm

import (
	"fmt"
	"time"
)

// Modules load once, whoever asks first. A module whose top level waits (a query, $http.send) lets other calls run
// meanwhile, and one that needs the same module waits until it is loaded. The call that loads it doesn't wait for
// itself: modules that require each other in a circle get what is exported so far, as in Node. Nor do two calls that
// would wait for each other.

// loading is a CommonJS module, or a set of ES modules, that a call is running the top level of.
type loading struct {
	goid uint64 // the call's goroutine
	done chan struct{}
}

// waitFor waits until l is done. False: this call is the one loading it, or one that call waits for.
func (vm *VM) waitFor(l *loading) (waited bool, err error) {
	me := vm.top.goid
	for g := l.goid; ; {
		if g == me {
			return false, nil
		}
		next := vm.waitsFor[g]
		if next == nil {
			break
		}
		g = next.goid
	}
	vm.waitsFor[me] = l
	st := vm.leave()
	defer func() {
		vm.back(st)
		delete(vm.waitsFor, me)
	}()
	t := time.NewTimer(vm.cfg.WaitTimeout)
	defer t.Stop()
	select {
	case <-l.done:
		return true, nil
	case <-t.C:
		return true, fmt.Errorf("%w: another request was still loading the module after %s", ErrTimeout, vm.cfg.WaitTimeout)
	case <-vm.quit:
		return true, ErrClosed
	}
}

// installLoading adds what require() uses. __runModule(path, run) runs a module's top level. __waitModule(path) waits
// for another call that does; it returns whether require() should look again: false means use the exports as they are,
// undefined that nobody is loading the module (it threw).
func (vm *VM) installLoading() {
	native := func(name string, fn nativeFn) {
		h, _ := vm.newHandle(entry{kind: kindNative, native: fn})
		vm.setHidden(name, C.avm_new_func(vm.a, uint32(h), 0))
	}
	native("__runModule", func(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
		path := vm.goString(args[0])
		l := &loading{goid: vm.top.goid, done: make(chan struct{})}
		vm.mods.loading[path] = l
		start := C.avm_now_ns()
		defer func() {
			if vm.mods.loading[path] == l {
				delete(vm.mods.loading, path)
			}
			close(l.done)
			if vm.a.cpu != 0 { // a Go call's time is given back after it, but this is JS time
				vm.a.cpu -= C.avm_now_ns() - start
			}
		}()
		return C.avm_call(vm.ctx, args[1], C.avm_undefined(), 0, nil)
	})
	native("__waitModule", func(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
		l := vm.mods.loading[vm.goString(args[0])]
		if l == nil {
			return C.avm_undefined()
		}
		waited, err := vm.waitFor(l)
		if err != nil {
			return vm.throw(err)
		}
		return C.avm_bool(b2i(waited))
	})
}

// importing runs f, which loads and runs ES modules, while no other call does: QuickJS takes a module that another
// call is still running for part of a circle, and would hand it out half loaded.
func (vm *VM) importing(f func()) error {
	for vm.imports != nil {
		start := C.avm_now_ns()
		waited, err := vm.waitFor(vm.imports)
		if vm.a.cpu != 0 {
			vm.a.cpu += C.avm_now_ns() - start
		}
		if err != nil {
			return err
		}
		if !waited {
			f() // inside the import in progress
			return nil
		}
	}
	l := &loading{goid: vm.top.goid, done: make(chan struct{})}
	vm.imports = l
	defer func() {
		vm.imports = nil
		close(l.done)
	}()
	f()
	if vm.mods == nil {
		return nil
	}
	for _, p := range vm.mods.compiled { // their top level ran, at least to its first await
		vm.mods.ready[p] = true
	}
	vm.mods.compiled = nil
	return nil
}

// runImport runs the import() job at e.
func (vm *VM) runImport(e uintptr, args []JSValue) (ok bool) {
	if l := vm.imports; l == nil || l.goid == vm.top.goid || vm.isReady(args) {
		if l == nil {
			_ = vm.importing(func() { ok = vm.execJob() })
		} else {
			ok = vm.execJob()
		}
		return ok
	}
	takeJob(e) // or the calls that run while this one waits would find it
	err := vm.importing(func() {
		vm.requeueJob(e)
		ok = vm.execJob()
	})
	if err == nil {
		return ok
	}
	vm.throw(err)
	reason := C.JS_GetException(vm.ctx)
	vm.free_(C.avm_call(vm.ctx, args[1], C.avm_undefined(), 1, &reason))
	vm.free_(reason)
	vm.freeJob(e)
	return true
}

// isReady reports whether an import() job is for a module that has run already, so it needn't wait for others.
func (vm *VM) isReady(args []JSValue) bool {
	if vm.mods == nil {
		return false
	}
	path, err := vm.normalizeModule(vm.goString(args[2]), vm.goString(args[3]))
	return err == nil && vm.mods.ready[path]
}
