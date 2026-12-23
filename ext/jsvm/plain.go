package jsvm

import (
	"math"
	"reflect"
	"runtime"
	"strconv"
	"sync"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	lib "modernc.org/libquickjs"
)

// Reading plain JS data straight from QuickJS's memory: strings, numbers, and the arrays and objects made of them.
//
// Going through QuickJS's API costs several translated C calls per property. Plain data (what JSON can hold) can be
// read without them, because reading it runs no JS: no getter, no proxy, no toJSON. That gives every reader here the
// same rule: it changes nothing and runs nothing, and when it meets anything that isn't plain it gives up, and its
// caller starts over through QuickJS's API. So the results are always QuickJS's own.
//
// The layouts are libquickjs's exported types, so a version that renames a field doesn't compile, and checkLayout
// reads known values back once per process and turns all of this off if they come out different.

// plainOK: the layout check passed. Written once, before any VM runs JS.
var plainOK bool
var plainOnce sync.Once

// Bit-fields are laid out from the other end on big-endian platforms (s390x), which keep the API path.
const bitFieldsLowFirst = runtime.GOARCH != "s390x"

const (
	sizeString = unsafe.Sizeof(lib.TJSString{})
	sizeShape  = unsafe.Sizeof(lib.TJSShape{})
	sizeProp   = unsafe.Sizeof(lib.TJSProperty{})
	sizeWord   = unsafe.Sizeof(uintptr(0))
	offFast    = unsafe.Sizeof(lib.TJSGCObjectHeader{}) // the byte of JSObject flags that holds fast_array
	offUnion   = unsafe.Offsetof(lib.TJSObject{}.Fu)

	fastArrayBit = 0x10
	atomIntBit   = uint32(1) << 31

	// maxPlainDepth is how deep the readers follow nesting before they leave it to QuickJS and its own limits.
	maxPlainDepth = 200
)

const layoutJS = `({a: [1, -2.5, "x\u00e9", null, true], "b c": {d: "\u20ac", e: undefined}})`

func (vm *VM) checkLayout() {
	plainOnce.Do(func() {
		if !bitFieldsLowFirst {
			return
		}
		cs, cf := mustCString(layoutJS), mustCString("<layout>")
		v := C.avm_eval(vm.ctx, cs, uint64(len(layoutJS)), cf)
		C.free(cs)
		C.free(cf)
		got, ok := vm.plainToGo(v, 0)
		vm.free_(v)
		plainOK = ok && reflect.DeepEqual(got, map[string]any{
			"a":   []any{int64(1), -2.5, "xé", nil, true},
			"b c": map[string]any{"d": "€", "e": nil},
		})
	})
}

func u32(p uintptr) uint32   { return *(*uint32)(ptr(p)) }
func word(p uintptr) uintptr { return *(*uintptr)(ptr(p)) }

// ---- strings ----

// strBytes is the memory of the JSString at p: Latin-1 bytes, or UTF-16 units when it is wide. Valid while the string
// is alive.
func strBytes(p uintptr) (b []byte, wide []uint16) {
	h := u32(p)
	n := int(h & 0x7fffffff)
	if n == 0 {
		return nil, nil
	}
	if h>>31 != 0 {
		return nil, unsafe.Slice((*uint16)(ptr(p+sizeString)), n)
	}
	return unsafe.Slice((*byte)(ptr(p+sizeString)), n), nil
}

func isASCII(b []byte) bool {
	for len(b) >= 8 {
		if *(*uint64)(unsafe.Pointer(&b[0]))&0x8080808080808080 != 0 {
			return false
		}
		b = b[8:]
	}
	for _, c := range b {
		if c >= 0x80 {
			return false
		}
	}
	return true
}

func appendLatin1(dst, b []byte) []byte {
	for _, c := range b {
		if c < 0x80 {
			dst = append(dst, c)
		} else {
			dst = append(dst, 0xc0|c>>6, 0x80|c&0x3f)
		}
	}
	return dst
}

// strToGo is the JSString at p as a Go string; ok is false when it holds a lone surrogate (QuickJS's own conversion
// decides what that becomes).
func strToGo(p uintptr) (string, bool) {
	b, wide := strBytes(p)
	if wide == nil {
		if isASCII(b) {
			return string(b), true
		}
		return string(appendLatin1(make([]byte, 0, len(b)+len(b)/4+8), b)), true
	}
	out := make([]byte, 0, len(wide)*3)
	for i := 0; i < len(wide); i++ {
		r := rune(wide[i])
		if utf16.IsSurrogate(r) {
			if i+1 == len(wide) {
				return "", false
			}
			if r = utf16.DecodeRune(r, rune(wide[i+1])); r == utf8.RuneError {
				return "", false
			}
			i++
		}
		out = utf8.AppendRune(out, r)
	}
	return string(out), true
}

// atomStr is the JSString of a string atom, 0 for a symbol. Not for integer atoms (atomIntBit).
func atomStr(atoms uintptr, atom uint32) uintptr {
	p := word(atoms + uintptr(atom)*sizeWord)
	if u32(p+4)>>30 != lib.EJS_ATOM_TYPE_STRING {
		return 0
	}
	return p
}

func atomTable(ctx uintptr) uintptr {
	return (*lib.TJSRuntime)(ptr((*lib.TJSContext)(ptr(ctx)).Frt)).Fatom_array
}

// isIndexKey reports whether a property name may be an array index, which JS orders before the other names.
func isIndexKey(b []byte) bool {
	if len(b) == 0 || len(b) > 10 {
		return false
	}
	for _, c := range b {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// ---- arrays and objects ----

// denseArray is the elements of the array object at p, with no holes and no properties of its own besides length.
func denseArray(p uintptr) (elems []JSValue, ok bool) {
	o := (*lib.TJSObject)(ptr(p))
	if o.Fclass_id != lib.EJS_CLASS_ARRAY || *(*uint8)(ptr(p + offFast))&fastArrayBit == 0 {
		return nil, false
	}
	n := u32(p + offUnion + 2*sizeWord)
	length := *(*JSValue)(ptr(o.Fprop))
	if (*lib.TJSShape)(ptr(o.Fshape)).Fprop_count != 1 || valTag(length) != lib.EJS_TAG_INT || uint32(valInt(length)) != n {
		return nil, false
	}
	if n == 0 {
		return nil, true
	}
	return unsafe.Slice((*JSValue)(ptr(word(p+offUnion+sizeWord))), int(n)), true
}

// plainProps walks the own properties of the object at p, in order.
type plainProps struct {
	atoms, shape, vals uintptr
	i, n               int
}

func propsOf(p, atoms uintptr) plainProps {
	o := (*lib.TJSObject)(ptr(p))
	sh := (*lib.TJSShape)(ptr(o.Fshape))
	first := o.Fshape + sizeShape + (uintptr(sh.Fprop_hash_mask)+1)*4
	return plainProps{atoms: atoms, shape: first, vals: o.Fprop, n: int(sh.Fprop_count)}
}

// next is the next enumerable property with a string name: its atom, its name's JSString and its value (borrowed).
// more is false at the end; ok is false for one that isn't plain (an accessor, an index or toJSON as the name).
func (it *plainProps) next() (atom uint32, name uintptr, v JSValue, more, ok bool) {
	for it.i < it.n {
		sp := it.shape + uintptr(it.i)*unsafe.Sizeof(lib.TJSShapeProperty{})
		vp := it.vals + uintptr(it.i)*sizeProp
		it.i++
		flags := u32(sp) >> 26
		atom = u32(sp + unsafe.Offsetof(lib.TJSShapeProperty{}.Fatom))
		if atom == 0 {
			continue // deleted
		}
		if flags&lib.MJS_PROP_TMASK != 0 || atom&atomIntBit != 0 || atom == lib.EJS_ATOM_toJSON {
			return 0, 0, v, false, false
		}
		if flags&lib.MJS_PROP_ENUMERABLE == 0 {
			continue
		}
		if name = atomStr(it.atoms, atom); name == 0 {
			continue // a symbol
		}
		if b, _ := strBytes(name); isIndexKey(b) {
			return 0, 0, v, false, false
		}
		return atom, name, *(*JSValue)(ptr(vp)), true, true
	}
	return 0, 0, v, false, true
}

// ---- JS -> Go ----

// plainToGo is fromJS for a value of plain data going to an `any`: maps, slices, strings, numbers, bools, nil and the
// Go values among them. ok is false when some part isn't plain.
func (vm *VM) plainToGo(v JSValue, depth int) (out any, ok bool) {
	switch valTag(v) {
	case lib.EJS_TAG_UNDEFINED, lib.EJS_TAG_NULL:
		return nil, true
	case lib.EJS_TAG_BOOL:
		return valInt(v) != 0, true
	case lib.EJS_TAG_INT:
		return int64(valInt(v)), true
	case lib.EJS_TAG_FLOAT64:
		return floatToAny(valFloat(v)), true
	case lib.EJS_TAG_STRING:
		return strToGo(valPtr(v))
	case lib.EJS_TAG_OBJECT:
	default:
		return nil, false
	}
	if depth >= maxPlainDepth {
		return nil, false
	}
	p := valPtr(v)
	switch id := (*lib.TJSObject)(ptr(p)).Fclass_id; {
	case id == lib.EJS_CLASS_ARRAY:
		elems, ok := denseArray(p)
		if !ok || int64(len(elems)) > vm.maxArrayWalk() {
			return nil, false
		}
		list := make([]any, len(elems))
		for i, e := range elems {
			if list[i], ok = vm.plainToGo(e, depth+1); !ok {
				return nil, false
			}
		}
		return list, true
	case id == lib.EJS_CLASS_OBJECT:
		it := propsOf(p, atomTable(vm.ctx.p))
		m := make(map[string]any, it.n)
		for {
			_, name, pv, more, ok := it.next()
			if !ok {
				return nil, false
			}
			if !more {
				return m, true
			}
			k, ok := strToGo(name)
			if !ok {
				return nil, false
			}
			if m[k], ok = vm.plainToGo(pv, depth+1); !ok {
				return nil, false
			}
		}
	case uint32(id) == vm.a.obj_class:
		if e := vm.handles[C.avm_handle_of(vm.a, v)]; e.kind == kindObj && e.v.IsValid() && e.v.CanInterface() {
			return e.v.Interface(), true
		}
	}
	return nil, false
}

// floatToAny is a JS_TAG_FLOAT64 as Go sees it in an `any`: an int64 when it is whole and has no sign, else a float64
// (the rule fromJS has).
func floatToAny(f float64) any {
	if f == float64(int64(f)) && !math.Signbit(f) {
		return int64(f)
	}
	return f
}

// atomToGo is a property name as a Go string; ok is false for a symbol, done is false when QuickJS has to convert it.
func atomToGo(ctx uintptr, atom uint32) (name string, ok, done bool) {
	if atom&atomIntBit != 0 {
		return strconv.FormatUint(uint64(atom&^atomIntBit), 10), true, true
	}
	p := atomStr(atomTable(ctx), atom)
	if p == 0 {
		return "", false, true
	}
	name, done = strToGo(p)
	return name, true, done
}
