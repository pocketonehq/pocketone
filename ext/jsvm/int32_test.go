package jsvm

import (
	"slices"
	"strings"
	"testing"

	lib "pocketone.dev/quickjs"
)

// Numbers of 2^31 and more, which an int can't hold on 32-bit platforms (linux/arm).

func TestLeaseSumDoesntWrap(t *testing.T) {
	half := ^lib.Tsize_t(0)/2 + 1
	s := &lib.TJSMallocState{Fmalloc_size: half, Fmalloc_limit: half + 1}
	if !overLease(s, 2) || overLease(s, 1) {
		t.Error("wrong near the limit")
	}
	if uint64(half) < 1<<40 && !overLease(s, half) {
		t.Error("the sum wrapped")
	}
}

func TestCrc32LargeValue(t *testing.T) {
	vm, _ := nodeVM(t, t.TempDir())
	evalBool(t, vm, `
		var z = require("zlib"), wrong = []
		for (const s of ["a", "b", "c", "d", "hello", "hello "]) {
			if (z.crc32("world", z.crc32(s)) !== z.crc32(s + "world")) wrong.push(s)
		}
		if (z.crc32("", 0xffffffff) !== 0xffffffff) wrong.push("max")
		if (wrong.length) throw new Error("wrong: " + wrong)
		true`)
}

// A memory that names no maximum may grow to 4 GiB, more than a 32-bit platform has addresses for.
func TestWebAssemblyMemoryWithoutMaximum(t *testing.T) {
	vm, _ := wasmTestVM(t, VMConfig{}.OrNoLimits())
	evalBool(t, vm, `
		var made = []
		for (let i = 0; i < 4; i++) {
			const m = new WebAssembly.Memory({ initial: 1 })
			if (m.grow(16) !== 1 || m.buffer.byteLength !== 17 * 65536) throw new Error("didn't grow")
			made.push(m)
		}
		new WebAssembly.Memory({ initial: 1, maximum: 65536 }).grow(1) === 1`)
}

// An index past 2^31 is as unknown as any other a module doesn't have.
func TestWebAssemblyLargeIndex(t *testing.T) {
	big := []byte{0xff, 0xff, 0xff, 0xff, 0x0f}
	section := func(id byte, body ...byte) []byte { return append([]byte{id, byte(len(body))}, body...) }
	for name, sections := range map[string][]byte{
		"import":   section(2, append([]byte{1, 1, 'a', 1, 'b', 0}, big...)...),
		"function": section(3, append([]byte{1}, big...)...),
		"export":   section(7, append([]byte{1, 1, 'a', 0}, big...)...),
		"memory":   section(7, append([]byte{1, 1, 'a', 2}, big...)...),
		"ref":      section(9, append([]byte{1, 1, 0, 1}, big...)...),
	} {
		_, _, err := parseWasm(slices.Concat(wasmHeader, sections), 1<<20)
		if err == nil || !strings.Contains(err.Error(), "unknown") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
