package jsvm

import (
	"strings"
	"time"

	lib "pocketone.dev/quickjs"
)

// QuickJS frees most values by reference count as soon as nothing uses them; objects that refer to each other wait
// for its cycle collector. It starts one only when the heap reaches 1.5 times what the last one left, which can be
// above the memory limit: a call that fills the heap with such objects then runs out of memory before a collection
// starts, and so does every call after it. So the VM also collects when the heap is nearly full after a task, and
// when JS ran out of memory.

// gcRest is how long collections rest after one that freed little, in times its duration: an app whose live data
// nearly fills its memory, or a hook that runs out of memory on every call, spends at most about 1/gcRest of its time
// collecting.
const gcRest = 20

// collectIfFull collects cycles when the JS heap is over 3/4 of its limit, or JS ran out of memory since the last
// collection. Loop only. It is as safe with JS on the stack (a nested task) as creating an object, which may collect too.
func (vm *VM) collectIfFull() {
	used := C.avm_heap_size(vm.a)
	if !vm.outOfMemory && used < (vm.limit()-vm.goBytes)/4*3 {
		return
	}
	start := time.Now()
	if start.Before(vm.gcAfter) {
		return // outOfMemory stays set: a later task collects
	}
	vm.outOfMemory = false
	C.JS_RunGC(vm.a)
	vm.statGCs.Add(1)
	left := C.avm_heap_size(vm.a)
	// what QuickJS sets after a collection it starts itself; the old threshold may be over the limit
	C.JS_SetGCThreshold(vm.a, uint64(left+left/2))
	if left > used/2 {
		end := time.Now()
		vm.gcAfter = end.Add(gcRest * end.Sub(start))
	}
}

// goGCStart is how much Go memory JS may hold before a VM without a memory limit collects cycles for it.
const goGCStart = 64 << 20

// collectGo collects cycles in a VM without a memory limit when the Go objects JS holds have doubled since the last
// time. QuickJS counts only its own heap, so without this a few small unreachable JS objects could keep a lot of Go
// memory. With a limit, reaching it is what collects.
func (vm *VM) collectGo(more int64) {
	if vm.cfg.MemoryLimit != unlimitedMemory || vm.goBytes+more <= max(vm.goGCAt, goGCStart) {
		return
	}
	C.JS_RunGC(vm.a)
	vm.statGCs.Add(1)
	vm.goGCAt = 2 * (vm.goBytes + more)
}

// noteOutOfMemory collects when err is JS running out of memory.
func (vm *VM) noteOutOfMemory(err error) {
	if e, ok := err.(*JSError); ok && strings.HasSuffix(e.Message, "out of memory") {
		vm.outOfMemory = true
		vm.collectIfFull()
	}
}

// avm_heap_size is the JS heap's size, which the memory limit caps (avm_mem_used walks the heap; this reads a counter).
func (cshim) avm_heap_size(a *AVM) int64 {
	return int64((*lib.TJSRuntime)(ptr(a.rt)).Fmalloc_ctx.Fmalloc_state.Fmalloc_size)
}

func (cshim) JS_SetGCThreshold(a *AVM, n uint64) { lib.XJS_SetGCThreshold(a.tls, a.rt, tsize(n)) }
