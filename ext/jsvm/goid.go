package jsvm

import (
	"bytes"
	"runtime"
	"strconv"
	"unsafe"
)

// curGoroutineID is this goroutine's id: how a VM knows a caller is the goroutine its running JS is on, and which
// waiting call a new one is nested in.
//
// Go has no call for it. The documented way is the header of a stack trace (stackGoroutineID), which walks the whole
// Go stack: a third of the time of a small request. So on amd64 and arm64 it's read from the runtime's record of the
// goroutine, at an offset found and checked against the documented way when the program starts. When that finds no
// single offset (a Go release that keeps the id elsewhere), or on another CPU, every call goes the documented way.
func curGoroutineID() uint64 { return goroutineIDAt(goidOffset) }

func goroutineIDAt(offset uintptr) uint64 {
	if offset == 0 {
		return stackGoroutineID()
	}
	return *(*uint64)(unsafe.Add(getg(), offset))
}

// goidOffset is where the runtime keeps a goroutine's id in its record; 0 when that isn't known.
var goidOffset = findGoidOffset()

// goidSearch is how far into the record to look, in bytes: well inside it (it's over 400 in Go 1.27).
const goidSearch = 256

func findGoidOffset() uintptr {
	if getg() == nil {
		return 0
	}
	// the offsets that hold the id on every one of several goroutines
	const all = 1<<(goidSearch/8) - 1
	found := uint64(all)
	for range 8 {
		var at uint64
		ch := make(chan uint64)
		go func() {
			defer func() {
				if recover() != nil {
					at = 0
				}
				ch <- at
			}()
			id, g := stackGoroutineID(), getg()
			for i := range goidSearch / 8 {
				if id != 0 && *(*uint64)(unsafe.Add(g, i*8)) == id {
					at |= 1 << i
				}
			}
		}()
		found &= <-ch
	}
	for i := 1; i < goidSearch/8; i++ {
		if found == 1<<i {
			return uintptr(i * 8)
		}
	}
	return 0
}

// stackGoroutineID reads the id from the header of a stack trace ("goroutine 12 [running]:"). It's slow.
func stackGoroutineID() uint64 {
	var buf [32]byte
	n := runtime.Stack(buf[:], false)
	b := bytes.TrimPrefix(buf[:n], []byte("goroutine "))
	if i := bytes.IndexByte(b, ' '); i > 0 {
		b = b[:i]
	}
	id, _ := strconv.ParseUint(string(b), 10, 64)
	return id
}
