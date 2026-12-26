package jsvm

import (
	"errors"
	"math/bits"
	"reflect"
	"sync"
	"sync/atomic"
	"unsafe"

	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
	"pocketone.dev/wazero/api"
	"pocketone.dev/wazero/experimental"
)

// A WebAssembly memory that the module and JS share: memory.buffer is an ArrayBuffer over the very bytes the compiled
// code works on. The addresses for the most it may grow to are reserved when it is made, and it grows in place, so it
// never moves and a pointer to it is good for as long as it is reserved. It is released once no instance has it and
// QuickJS has freed or detached the ArrayBuffer. What a memory takes counts toward MemoryLimit.

const wasmPage = 64 << 10

// wasmAddresses32 is what the process's memories reserve together on 32-bit platforms, about: their 4 GiB of addresses or
// less are for everything, and a module that names no maximum asks for all of them. Each memory gets a quarter of what
// is left, or what it starts with if that is more.
const wasmAddresses32 = 1 << 30

var wasmReserved atomic.Int64 // bytes of addresses, by all memories

type wasmMemory struct {
	vm    *VM
	all   []byte // the reserved addresses; only the first size bytes may be used
	size  uint64
	users int // instances with it, and its ArrayBuffer
	mem   api.Memory

	buf    JSValue // the ArrayBuffer over it now, not counted as a reference
	hasBuf bool
}

var errWasmMemory = errors.New("could not allocate memory")

// wasmAllocator gives wazero the memories of the instance being made.
type wasmAllocator struct {
	vm  *VM
	use func(*wasmMemory)
}

func (a *wasmAllocator) Allocate(start, most uint64) experimental.LinearMemory {
	if bits.UintSize == 32 {
		if wasmReserved.Load() > wasmAddresses32/2 {
			C.JS_RunGC(a.vm.a) // memories nobody has any more give theirs back
		}
		most = min(most, max(start, uint64(max(wasmAddresses32-wasmReserved.Load(), 0))/4&^(wasmPage-1)))
	}
	most = min(most, uint64(a.vm.cfg.MemoryLimit)&^(wasmPage-1))
	m := &wasmMemory{vm: a.vm}
	if most > 0 {
		all, err := reserveMemory(int(most))
		if err != nil {
			panic(errWasmMemory)
		}
		m.all = all
		wasmReserved.Add(int64(len(all)))
	}
	a.use(m)
	return m
}

// Reallocate grows the memory: nil refuses. It runs on the loop, in the call that asked for it.
func (m *wasmMemory) Reallocate(size uint64) []byte {
	if size > uint64(len(m.all)) || !m.vm.wasmRoom(int64(size-m.size)) || commitMemory(m.all[m.size:size]) != nil {
		if m.size == 0 && size > 0 {
			panic(errWasmMemory) // wazero counts on the size a memory starts with
		}
		return nil
	}
	m.vm.charge(int64(size - m.size))
	m.size = size
	m.detach()
	if len(m.all) == 0 {
		return []byte{}
	}
	return m.all[:size]
}

// Free does nothing: wazero calls it when any instance with the memory closes, and others may still have it.
func (m *wasmMemory) Free() {}

// wasmRoom reports whether n more bytes fit in the memory limit, after a collection if they don't at first.
func (vm *VM) wasmRoom(n int64) bool {
	if n <= 0 {
		return true
	}
	vm.collectGo(n)
	if vm.fits(n) {
		return true
	}
	C.JS_RunGC(vm.a)
	return vm.fits(n)
}

// keep gives the memory back to an instance that was closed or shared it with one that was: closing any of them takes
// it from wazero's hands, and it would grow into memory of its own.
func (m *wasmMemory) keep() {
	if m.mem == nil {
		return
	}
	f := reflect.ValueOf(m.mem).Elem().FieldByName("expBuffer")
	reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem().Set(reflect.ValueOf(m))
}

func (m *wasmMemory) release() {
	if m.users--; m.users > 0 {
		return
	}
	m.vm.charge(-int64(m.size))
	if m.all != nil {
		wasmReserved.Add(-int64(len(m.all)))
		releaseMemory(m.all)
	}
	m.all, m.size = nil, 0
}

// detach ends the ArrayBuffer JS has: it reads as empty, and memory.buffer is a new one.
func (m *wasmMemory) detach() {
	if m.hasBuf {
		lib.XJS_DetachArrayBuffer(m.vm.ctx.tls, m.vm.ctx.p, m.buf) // calls wasmBufferFreed
	}
}

// buffer is a new ArrayBuffer over the memory; the caller owns it.
func (m *wasmMemory) buffer() JSValue {
	m.detach()
	vm := m.vm
	if m.size == 0 {
		return lib.XJS_NewArrayBufferCopy(vm.ctx.tls, vm.ctx.p, 0, 0)
	}
	id := wasmBuffers.add(m)
	v := lib.XJS_NewArrayBuffer(vm.ctx.tls, vm.ctx.p, uintptr(unsafe.Pointer(&m.all[0])), lib.Tsize_t(m.size), fp(wasmBufferFreed), id, 0)
	if C.avm_is_exception(v) != 0 {
		wasmBuffers.take(id)
		return v
	}
	m.users++
	m.buf, m.hasBuf = v, true
	return v
}

// wasmBufferFreed is QuickJS's: an ArrayBuffer over a memory was freed or detached.
func wasmBufferFreed(_ *libc.TLS, _, id, _ uintptr) {
	if m := wasmBuffers.take(id); m != nil {
		m.hasBuf = false
		m.release()
	}
}

// wasmBuffers are the memories with an ArrayBuffer, by the number QuickJS has for them.
var wasmBuffers bufferIDs

type bufferIDs struct {
	mu   sync.Mutex
	last uintptr
	m    map[uintptr]*wasmMemory
}

func (b *bufferIDs) add(m *wasmMemory) uintptr {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.m == nil {
		b.m = map[uintptr]*wasmMemory{}
	}
	b.last++
	b.m[b.last] = m
	return b.last
}

func (b *bufferIDs) take(id uintptr) *wasmMemory {
	b.mu.Lock()
	defer b.mu.Unlock()
	m := b.m[id]
	delete(b.m, id)
	return m
}
