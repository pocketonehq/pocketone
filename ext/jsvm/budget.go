package jsvm

import (
	"sync/atomic"
	"unsafe"

	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
)

// One memory limit for an app's VMs: its own and its workers'.
//
// A VM without workers has MemoryLimit to itself, checked by QuickJS on every allocation. From the app's first worker
// on, each VM has a lease: the part of MemoryLimit it may fill. An allocation that doesn't fit the lease takes more from
// what no VM has leased (budget.free), and a VM that has shrunk gives some back after its task. So the common
// allocation costs what it did, one comparison, and only a growing VM touches the number they share.

const (
	leaseStep = 1 << 20 // how much a lease grows by, at least when there is as much
	// hookMemory is what workers can't take from the app's own VM: with nothing left, no hook or request could run.
	hookMemory = 16 << 20
)

type budget struct{ free atomic.Int64 }

func (b *budget) take(n int64) bool {
	for {
		free := b.free.Load()
		if n > free {
			return false
		}
		if b.free.CompareAndSwap(free, free-n) {
			return true
		}
	}
}

func (b *budget) give(n int64) { b.free.Add(n) }

// used is what the VM takes of its memory limit: the JS heap and the Go memory its JS holds.
func (vm *VM) used() int64 { return C.avm_heap_size(vm.a) + vm.goBytes }

// limit is how much the VM can take now, at most.
func (vm *VM) limit() int64 {
	if vm.shared == nil {
		return vm.cfg.MemoryLimit
	}
	return vm.lease + max(vm.shared.free.Load(), 0)
}

// fits reports whether the VM can take n more bytes, and makes sure of them when it shares its limit.
func (vm *VM) fits(n int64) bool {
	if vm.shared == nil {
		return vm.used()+n <= vm.cfg.MemoryLimit
	}
	return vm.lend(vm.used() + n)
}

// holds is fits for Go memory that JS will hold, which has the limit to itself while the VM doesn't share it: the JS heap's
// limit shrinks by as much.
func (vm *VM) holds(n int64) bool {
	if vm.shared == nil {
		return vm.goBytes+n <= vm.cfg.MemoryLimit
	}
	return vm.fits(n)
}

// lend makes the lease at least want.
func (vm *VM) lend(want int64) bool {
	n := want - vm.lease
	if n <= 0 {
		return true
	}
	step := max(n, leaseStep)
	if !vm.shared.take(step) {
		if step = n; !vm.shared.take(step) {
			return false
		}
	}
	vm.lease += step
	C.JS_SetMemoryLimit(vm.a, uint64(vm.jsLimit()))
	return true
}

// shareMemory makes the VM share its limit from now on.
func (vm *VM) shareMemory() {
	if vm.shared != nil {
		return
	}
	vm.floor = min(hookMemory, vm.cfg.MemoryLimit/4)
	vm.lease = min(max(vm.used()+leaseStep, vm.floor), vm.cfg.MemoryLimit)
	vm.shared = &budget{}
	vm.shared.free.Store(vm.cfg.MemoryLimit - vm.lease)
	vm.leaseMemory()
}

// leaseMemory puts the VM's lease in charge of QuickJS's allocations.
func (vm *VM) leaseMemory() {
	m := &vm.runtime().Fmalloc_ctx
	m.Fmalloc_state.Fopaque = vm.self
	m.Fmf.Fjs_malloc, m.Fmf.Fjs_realloc = leasedMallocPtr, leasedReallocPtr
	C.JS_SetMemoryLimit(vm.a, uint64(vm.jsLimit()))
}

// trimLease gives back what the VM no longer needs (after a task).
func (vm *VM) trimLease() {
	if vm.shared == nil {
		return
	}
	if n := vm.lease - max(vm.used()+leaseStep, vm.floor); n >= 2*leaseStep {
		vm.lease -= n
		vm.shared.give(n)
		C.JS_SetMemoryLimit(vm.a, uint64(vm.jsLimit()))
	}
}

// QuickJS's own allocator, which the leased one asks once the lease is large enough.
var defaultMalloc, defaultRealloc, leasedMallocPtr, leasedReallocPtr uintptr

func init() { leasedMallocPtr, leasedReallocPtr = fp(leasedMalloc), fp(leasedRealloc) }

func leasedMalloc(tls *libc.TLS, state uintptr, size lib.Tsize_t) uintptr {
	s := (*lib.TJSMallocState)(ptr(state))
	if overLease(s, size) {
		growLease(s, size)
	}
	p := (*(*func(*libc.TLS, uintptr, lib.Tsize_t) uintptr)(unsafe.Pointer(&struct{ uintptr }{defaultMalloc})))(tls, state, size)
	settleLease(s)
	return p
}

func leasedRealloc(tls *libc.TLS, state, p uintptr, size lib.Tsize_t) uintptr {
	s := (*lib.TJSMallocState)(ptr(state))
	if overLease(s, size) { // the block it replaces is counted twice: a little early, never late
		growLease(s, size)
	}
	p = (*(*func(*libc.TLS, uintptr, uintptr, lib.Tsize_t) uintptr)(unsafe.Pointer(&struct{ uintptr }{defaultRealloc})))(tls, state, p, size)
	settleLease(s)
	return p
}

// overLease reports whether size more bytes don't fit the lease. A size_t can't hold the sum on 32-bit platforms.
func overLease(s *lib.TJSMallocState, size lib.Tsize_t) bool {
	return uint64(s.Fmalloc_size)+uint64(size) > uint64(s.Fmalloc_limit)
}

func growLease(s *lib.TJSMallocState, size lib.Tsize_t) {
	if vm := lookupVM(s.Fopaque); vm != nil && uint64(size) < 1<<40 {
		vm.lend(int64(s.Fmalloc_size) + vm.goBytes + int64(size))
	}
}

// settleLease covers what the allocator took beyond the size it was asked for: it rounds large blocks up to a power of
// two. What isn't free any more is owed, so nobody else gets it either.
func settleLease(s *lib.TJSMallocState) {
	if s.Fmalloc_size <= s.Fmalloc_limit {
		return
	}
	if vm := lookupVM(s.Fopaque); vm != nil {
		if n := int64(s.Fmalloc_size) + vm.goBytes - vm.lease; n > 0 {
			vm.shared.give(-n)
			vm.lease += n
			C.JS_SetMemoryLimit(vm.a, uint64(vm.jsLimit()))
		}
	}
}
