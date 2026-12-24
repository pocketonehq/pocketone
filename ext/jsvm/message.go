package jsvm

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"

	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
)

// Messages between an app's VMs: postMessage's structured clone, as bytes.
//
// QuickJS writes and reads plain values itself (JS_WriteObject). Everything else (maps, errors, blobs, ...) is turned
// into a table of plain values first, in std/internal/message.js. What bytes can't hold, a MessagePort or a compiled
// WebAssembly module, travels beside them as the Go value it is.

type message struct {
	kind byte // see the msg constants
	data []byte
	refs []any // *port or *wasmCode
	text []string
}

const (
	msgPlain = iota // a value
	msgTable        // a table std/internal/message.js reads
	msgError        // something the other side didn't catch: text is its name, message and stack
	msgClose        // nothing more comes
)

func (m *message) size() int64 { return int64(len(m.data)) + handleBase }

// drop is for a message nobody gets.
func (m *message) drop() {
	for _, r := range m.refs {
		if p, ok := r.(*port); ok {
			p.close()
		}
	}
}

// isPlain reports whether JS_WriteObject writes v as a structured clone would: primitives, and arrays, objects and
// binary data without anything of their own. It runs no JS.
func (vm *VM) isPlain(v JSValue) bool {
	if !plainOK {
		return false
	}
	c := (*lib.TJSContext)(ptr(vm.ctx.p))
	proto := func(class uintptr) uintptr {
		return valPtr(*(*JSValue)(ptr(c.Fclass_proto + class*uintptr(jsValueSize))))
	}
	objProto, arrProto, atoms := proto(lib.EJS_CLASS_OBJECT), proto(lib.EJS_CLASS_ARRAY), atomTable(vm.ctx.p)
	objects, seen := 0, map[uintptr]struct{}{} // by address, once there are many: one that comes up again is done
	var plain func(v JSValue, depth int) bool
	plain = func(v JSValue, depth int) bool {
		switch valTag(v) {
		case lib.EJS_TAG_UNDEFINED, lib.EJS_TAG_NULL, lib.EJS_TAG_BOOL, lib.EJS_TAG_INT, lib.EJS_TAG_FLOAT64, lib.EJS_TAG_STRING,
			lib.EJS_TAG_STRING_ROPE, lib.EJS_TAG_BIG_INT, lib.EJS_TAG_SHORT_BIG_INT:
			return true
		case lib.EJS_TAG_OBJECT:
		default:
			return false
		}
		if depth >= maxPlainDepth {
			return false // or it refers to itself
		}
		p := valPtr(v)
		if objects++; objects > 100 {
			if _, ok := seen[p]; ok {
				return true
			}
			seen[p] = struct{}{}
		}
		switch id := (*lib.TJSObject)(ptr(p)).Fclass_id; {
		case id == lib.EJS_CLASS_ARRAY:
			elems, ok := denseArray(p)
			if !ok || shapeOf(p).Fproto != arrProto {
				return false
			}
			for _, e := range elems {
				if !plain(e, depth+1) {
					return false
				}
			}
			return true
		case id == lib.EJS_CLASS_OBJECT:
			if at := shapeOf(p).Fproto; at != objProto && at != 0 {
				return false
			}
			it := propsOf(p, atoms)
			for {
				_, _, pv, more, ok := it.next()
				if !ok {
					return false
				}
				if !more {
					return true
				}
				if !plain(pv, depth+1) {
					return false
				}
			}
		}
		return false
	}
	return plain(v, 0)
}

// writeValue is v as bytes; nil with a pending exception.
func (vm *VM) writeValue(v JSValue) []byte {
	ctx := vm.ctx
	word := int(unsafe.Sizeof(lib.Tsize_t(0)))
	size := ctx.scratch(word)
	defer ctx.done(word)
	p := lib.XJS_WriteObject(ctx.tls, ctx.p, size, v, lib.MJS_WRITE_OBJ_REFERENCE)
	if p == 0 {
		return nil
	}
	defer lib.Xjs_free(ctx.tls, ctx.p, p)
	return append([]byte{}, unsafe.Slice((*byte)(ptr(p)), int(*(*lib.Tsize_t)(ptr(size))))...)
}

func (vm *VM) readValue(b []byte) JSValue {
	ctx := vm.ctx
	p := libc.Xmalloc(ctx.tls, lib.Tsize_t(len(b)))
	if p == 0 {
		return lib.XJS_ThrowOutOfMemory(ctx.tls, ctx.p)
	}
	defer libc.Xfree(ctx.tls, p)
	copy(unsafe.Slice((*byte)(ptr(p)), len(b)), b)
	return lib.XJS_ReadObject(ctx.tls, ctx.p, p, lib.Tsize_t(len(b)), lib.MJS_READ_OBJ_REFERENCE)
}

// uncaughtMessage tells the other side about an error nothing caught.
func uncaughtMessage(err error) *message {
	name, msg, stack := "Error", err.Error(), ""
	var e *JSError
	if errors.As(err, &e) {
		msg, stack = e.JSMessage(), e.Stack
		if n, ok := strings.CutSuffix(e.Message, ": "+msg); ok {
			name = n
		} else if e.Message == msg {
			name = ""
		}
	}
	return &message{kind: msgError, text: []string{name, msg, stack}}
}

func errNoRoom(n int64) error {
	return fmt.Errorf("out of memory: no room for a message of %d bytes", n)
}
