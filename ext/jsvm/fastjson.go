package jsvm

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
)

// JSON.parse and JSON.stringify in Go, for plain data (see plain.go). Whatever they don't handle (a reviver, a
// replacer, indentation, toJSON, a syntax error, a cycle, a lone surrogate, very deep nesting) they leave to
// QuickJS's own functions, starting over from the arguments, so results and errors are always QuickJS's.

var cJSONInput = mustCString("<input>") // the file name QuickJS gives syntax errors in JSON

// installJSON puts the Go functions in place of JSON.parse and JSON.stringify, as native functions like the ones
// they replace.
func (vm *VM) installJSON() {
	if !plainOK {
		return
	}
	ctx := vm.ctx
	g := C.JS_GetGlobalObject(ctx)
	defer vm.free_(g)
	cs := C.CString("JSON")
	defer C.free(cs)
	obj := C.JS_GetPropertyStr(ctx, g, cs)
	defer vm.free_(obj)
	for _, f := range []struct {
		name string
		args int32
		fn   uintptr
	}{{"parse", 2, fp(jsonParse)}, {"stringify", 3, fp(jsonStringify)}} {
		cn := C.CString(f.name)
		if f.name == "parse" {
			v := C.JS_GetPropertyStr(ctx, obj, cn)
			vm.origParse = vm.ref(v)
			vm.free_(v)
		}
		C.avm_define_hidden(ctx, obj, cn, lib.XJS_NewCFunction2(ctx.tls, ctx.p, f.fn, cn, f.args, lib.EJS_CFUNC_generic, 0))
		C.free(cn)
	}
}

func jsonParse(tls *libc.TLS, ctx uintptr, this JSValue, argc int32, argv uintptr) JSValue {
	vm := vmOfCtx(tls, ctx)
	args := unsafe.Slice((*JSValue)(ptr(argv)), 2)
	if argc > 1 && C.avm_is_function(vm.ctx, args[1]) != 0 {
		return lib.XJS_Call(tls, ctx, vm.origParse.v, this, argc, argv)
	}
	if valTag(args[0]) == lib.EJS_TAG_STRING {
		if b, wide := strBytes(valPtr(args[0])); wide == nil && len(b) > 0 {
			if v, ok := vm.parseJSON(b, false); ok {
				return v
			}
		}
	}
	pn := tls.Alloc(8)
	defer tls.Free(8)
	p := lib.XJS_ToCStringLen2(tls, ctx, pn, args[0], 0)
	if p == 0 {
		return C.avm_exception()
	}
	defer lib.XJS_FreeCString(tls, ctx, p)
	return vm.parseJSONC(p, uint64(*(*lib.Tsize_t)(ptr(pn))), cJSONInput)
}

// parseJSONC parses n bytes of UTF-8 at p, in C memory with a NUL after them.
func (vm *VM) parseJSONC(p uintptr, n uint64, file uintptr) JSValue {
	if plainOK && n > 0 {
		if v, ok := vm.parseJSON(unsafe.Slice((*byte)(ptr(p)), int(n)), true); ok {
			return v
		}
	}
	return lib.XJS_ParseJSON(vm.ctx.tls, vm.ctx.p, p, lib.Tsize_t(n), file)
}

func jsonStringify(tls *libc.TLS, ctx uintptr, this JSValue, argc int32, argv uintptr) JSValue {
	vm := vmOfCtx(tls, ctx)
	args := unsafe.Slice((*JSValue)(ptr(argv)), 3) // QuickJS fills in the missing ones
	return vm.stringify(args[0], args[1], args[2])
}

func (vm *VM) stringify(v, replacer, space JSValue) JSValue {
	none := func(v JSValue) bool { t := valTag(v); return t == lib.EJS_TAG_UNDEFINED || t == lib.EJS_TAG_NULL }
	if plainOK && none(replacer) && none(space) {
		if r, ok := vm.stringifyPlain(v); ok {
			return r
		}
	}
	return lib.XJS_JSONStringify(vm.ctx.tls, vm.ctx.p, v, replacer, space)
}

// ---- stringify ----

type jsonStatus uint8

const (
	jsonDone  jsonStatus = iota
	jsonSkip             // undefined: leave the property out
	jsonLeave            // not plain: QuickJS's turn
	jsonWide             // a character past Latin-1: start again in UTF-8
)

// jsonWriter builds the text as Latin-1, which is how QuickJS keeps a string without wider characters, or as UTF-8.
type jsonWriter struct {
	vm                 *VM
	buf                []byte
	utf8               bool
	nonASCII           bool
	atoms              uintptr
	objProto, arrProto uintptr
	limit              int
	stack              []uintptr // the objects being written, to notice a cycle
}

func (vm *VM) stringifyPlain(v JSValue) (JSValue, bool) {
	c := (*lib.TJSContext)(ptr(vm.ctx.p))
	proto := func(class uintptr) uintptr {
		return valPtr(*(*JSValue)(ptr(c.Fclass_proto + class*uintptr(jsValueSize))))
	}
	w := jsonWriter{vm: vm, buf: vm.jsonBuf[:0], atoms: atomTable(vm.ctx.p), objProto: proto(lib.EJS_CLASS_OBJECT),
		arrProto: proto(lib.EJS_CLASS_ARRAY), limit: int(min(vm.jsLimit(), 1<<30-1))}
	vm.jsonBuf = nil // this call's own, should marshalling a Go value come back here
	// toJSON can only come from the object itself (propsOf stops there) or from these two
	if shapeOf(w.arrProto).Fproto != w.objProto || shapeOf(w.objProto).Fproto != 0 || hasToJSON(w.arrProto) || hasToJSON(w.objProto) {
		return v, false
	}
	st := w.value(v)
	if st == jsonWide {
		w.buf, w.stack, w.utf8, w.nonASCII = w.buf[:0], w.stack[:0], true, false
		st = w.value(v)
	}
	if cap(w.buf) <= 1<<20 {
		vm.jsonBuf = w.buf
	}
	if st != jsonDone {
		return v, false
	}
	return w.result(), true
}

func shapeOf(obj uintptr) *lib.TJSShape {
	return (*lib.TJSShape)(ptr((*lib.TJSObject)(ptr(obj)).Fshape))
}

// hasToJSON reports whether the object at p has a property of its own named toJSON.
func hasToJSON(p uintptr) bool {
	it := propsOf(p, 0)
	h := (*lib.TJSObject)(ptr(p)).Fshape + sizeShape
	for i := u32(h + uintptr(uint32(lib.EJS_ATOM_toJSON)&shapeOf(p).Fprop_hash_mask)*4); i != 0; {
		sp := it.shape + uintptr(i-1)*unsafe.Sizeof(lib.TJSShapeProperty{})
		if u32(sp+unsafe.Offsetof(lib.TJSShapeProperty{}.Fatom)) == lib.EJS_ATOM_toJSON {
			return true
		}
		i = u32(sp) & 0x3ffffff
	}
	return false
}

// result is the text as a JS string.
func (w *jsonWriter) result() JSValue {
	ctx := w.vm.ctx
	if w.utf8 || !w.nonASCII {
		return newStringBytes(ctx, w.buf)
	}
	// Latin-1: QuickJS makes a string of the same length (from zeros), and the text goes into it before anyone else
	// sees it. Its own way in is UTF-8, decoded a character at a time.
	z := libc.Xcalloc(ctx.tls, 1, lib.Tsize_t(len(w.buf)))
	if z == 0 {
		return lib.XJS_ThrowOutOfMemory(ctx.tls, ctx.p)
	}
	v := lib.XJS_NewStringLen(ctx.tls, ctx.p, z, lib.Tsize_t(len(w.buf)))
	libc.Xfree(ctx.tls, z)
	if valTag(v) == lib.EJS_TAG_STRING {
		b, _ := strBytes(valPtr(v))
		copy(b, w.buf)
	}
	return v
}

func newStringBytes(ctx *JSContext, b []byte) JSValue {
	return C.JS_NewStringLen(ctx, unsafe.String(unsafe.SliceData(b), len(b)))
}

func (w *jsonWriter) value(v JSValue) jsonStatus {
	switch valTag(v) {
	case lib.EJS_TAG_NULL:
		w.buf = append(w.buf, "null"...)
		return jsonDone
	case lib.EJS_TAG_BOOL:
		w.buf = strconv.AppendBool(w.buf, valInt(v) != 0)
		return jsonDone
	case lib.EJS_TAG_INT:
		w.buf = strconv.AppendInt(w.buf, int64(valInt(v)), 10)
		return jsonDone
	case lib.EJS_TAG_FLOAT64:
		w.buf = appendJSONNumber(w.buf, valFloat(v))
		return jsonDone
	case lib.EJS_TAG_STRING:
		return w.str(valPtr(v))
	case lib.EJS_TAG_UNDEFINED:
		if len(w.stack) == 0 {
			return jsonLeave // JSON.stringify(undefined) is undefined
		}
		return jsonSkip
	case lib.EJS_TAG_OBJECT:
	default:
		return jsonLeave
	}
	p := valPtr(v)
	if len(w.stack) >= maxPlainDepth || len(w.buf) > w.limit {
		return jsonLeave
	}
	for _, q := range w.stack {
		if p == q {
			return jsonLeave
		}
	}
	w.stack = append(w.stack, p)
	st := w.object(p, v)
	w.stack = w.stack[:len(w.stack)-1]
	return st
}

func (w *jsonWriter) object(p uintptr, v JSValue) jsonStatus {
	proto := shapeOf(p).Fproto
	switch id := (*lib.TJSObject)(ptr(p)).Fclass_id; {
	case id == lib.EJS_CLASS_ARRAY && proto == w.arrProto:
		elems, ok := denseArray(p)
		if !ok {
			return jsonLeave
		}
		w.buf = append(w.buf, '[')
		for i, e := range elems {
			if i > 0 {
				w.buf = append(w.buf, ',')
			}
			switch st := w.value(e); st {
			case jsonDone:
			case jsonSkip:
				w.buf = append(w.buf, "null"...)
			default:
				return st
			}
		}
		w.buf = append(w.buf, ']')
		return jsonDone
	case id == lib.EJS_CLASS_OBJECT && (proto == w.objProto || proto == 0):
		w.buf = append(w.buf, '{')
		start := len(w.buf)
		it := propsOf(p, w.atoms)
		for {
			_, name, pv, more, ok := it.next()
			if !ok {
				return jsonLeave
			}
			if !more {
				break
			}
			undo := len(w.buf)
			if undo > start {
				w.buf = append(w.buf, ',')
			}
			if st := w.str(name); st != jsonDone {
				return st
			}
			w.buf = append(w.buf, ':')
			switch st := w.value(pv); st {
			case jsonDone:
			case jsonSkip:
				w.buf = w.buf[:undo]
			default:
				return st
			}
		}
		w.buf = append(w.buf, '}')
		return jsonDone
	case uint32(id) == w.vm.a.obj_class && (proto == valPtr(w.vm.objProto) || proto == valPtr(w.vm.sliceProto)):
		return w.goValue(v)
	}
	return jsonLeave
}

// jsonPlain marks the ASCII characters a JSON string holds as they are.
var jsonPlain = func() (t [256]bool) {
	for c := 0x20; c < 0x80; c++ {
		t[c] = c != '"' && c != '\\'
	}
	return
}()

const hexDigits = "0123456789abcdef"

func (w *jsonWriter) escape(c byte) {
	switch c {
	case '"', '\\':
		w.buf = append(w.buf, '\\', c)
	case '\b':
		w.buf = append(w.buf, '\\', 'b')
	case '\f':
		w.buf = append(w.buf, '\\', 'f')
	case '\n':
		w.buf = append(w.buf, '\\', 'n')
	case '\r':
		w.buf = append(w.buf, '\\', 'r')
	case '\t':
		w.buf = append(w.buf, '\\', 't')
	default:
		w.buf = append(w.buf, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&15])
	}
}

// char writes one character past ASCII.
func (w *jsonWriter) char(r rune) bool {
	switch {
	case w.utf8:
		w.buf = utf8.AppendRune(w.buf, r)
	case r < 0x100:
		w.buf = append(w.buf, byte(r))
		w.nonASCII = true
	default:
		return false
	}
	return true
}

// str writes the JSString at p, quoted.
func (w *jsonWriter) str(p uintptr) jsonStatus {
	b, wide := strBytes(p)
	w.buf = append(w.buf, '"')
	if wide != nil {
		if !w.utf8 {
			return jsonWide
		}
		for i := 0; i < len(wide); i++ {
			switch r := rune(wide[i]); {
			case r < 0x80 && jsonPlain[r]:
				w.buf = append(w.buf, byte(r))
			case r < 0x80 && r != 0x7f:
				w.escape(byte(r))
			case utf16.IsSurrogate(r):
				if i+1 < len(wide) {
					if pair := utf16.DecodeRune(r, rune(wide[i+1])); pair != utf8.RuneError {
						w.buf = utf8.AppendRune(w.buf, pair)
						i++
						continue
					}
				}
				w.buf = append(w.buf, '\\', 'u', hexDigits[r>>12], hexDigits[r>>8&15], hexDigits[r>>4&15], hexDigits[r&15])
			default:
				w.buf = utf8.AppendRune(w.buf, r)
			}
		}
		w.buf = append(w.buf, '"')
		return jsonDone
	}
	from := 0
	for i, c := range b {
		if jsonPlain[c] {
			continue
		}
		w.buf = append(w.buf, b[from:i]...)
		from = i + 1
		if c < 0x80 {
			w.escape(c)
		} else {
			w.char(rune(c))
		}
	}
	w.buf = append(append(w.buf, b[from:]...), '"')
	return jsonDone
}

// appendJSONNumber writes f as JSON.stringify does: JS's shortest form, and null for NaN and the infinities.
func appendJSONNumber(b []byte, f float64) []byte {
	a := math.Abs(f)
	switch {
	case math.IsNaN(f) || math.IsInf(f, 0):
		return append(b, "null"...)
	case a < 1e15 && f == math.Trunc(f):
		return strconv.AppendInt(b, int64(f), 10) // -0 is 0
	case a >= 1e-6 && a < 1e21:
		return strconv.AppendFloat(b, f, 'f', -1, 64)
	}
	b = strconv.AppendFloat(b, f, 'e', -1, 64)
	if n := len(b); b[n-2] == '0' && (b[n-3] == '-' || b[n-3] == '+') { // e-07 -> e-7
		b[n-2] = b[n-1]
		b = b[:n-1]
	}
	return b
}

// goValue writes a Go value held by JS. Its toJSON (the prelude's, see nativeJSON) marshals it in Go and parses that
// into JS objects for JSON.stringify to write; this writes the marshalled text as those objects would come out.
func (w *jsonWriter) goValue(v JSValue) (st jsonStatus) {
	vm := w.vm
	e := vm.handles[C.avm_handle_of(vm.a, v)]
	if e.kind != kindObj || !e.v.IsValid() || !e.v.CanInterface() {
		return jsonLeave
	}
	start := C.avm_now_ns()
	defer func() {
		if vm.a.deadline_ns != 0 { // Go time doesn't count against the JS budget (as in avmGoCall)
			vm.a.deadline_ns += C.avm_now_ns() - start
		}
		if recover() != nil {
			st = jsonLeave
		}
	}()
	if _, own := vm.lookup(e.v, "toJSON"); own {
		return jsonLeave
	}
	b, err := json.Marshal(e.v.Interface())
	if err != nil || len(b)+len(w.buf) > w.limit {
		return jsonLeave
	}
	_, st = w.goJSON(b, 0, 0)
	return st
}

// goJSON writes the value at src[i:], valid compact JSON from encoding/json, as JSON.stringify(JSON.parse(src)) would,
// and returns where it ends.
func (w *jsonWriter) goJSON(src []byte, i, depth int) (int, jsonStatus) {
	if depth >= maxPlainDepth {
		return i, jsonLeave
	}
	switch c := src[i]; c {
	case '"':
		return w.goString(src, i)
	case 't', 'n':
		w.buf = append(w.buf, src[i:i+4]...)
		return i + 4, jsonDone
	case 'f':
		w.buf = append(w.buf, "false"...)
		return i + 5, jsonDone
	case '[':
		w.buf = append(w.buf, '[')
		for i++; src[i] != ']'; {
			if src[i] == ',' {
				w.buf = append(w.buf, ',')
				i++
			}
			var st jsonStatus
			if i, st = w.goJSON(src, i, depth+1); st != jsonDone {
				return i, st
			}
		}
		w.buf = append(w.buf, ']')
		return i + 1, jsonDone
	case '{':
		w.buf = append(w.buf, '{')
		var few [24][]byte
		seen := few[:0]
		for i++; src[i] != '}'; {
			if src[i] == ',' {
				w.buf = append(w.buf, ',')
				i++
			}
			end := i + 1 + bytes.IndexByte(src[i+1:], '"')
			key := src[i+1 : end]
			// JS puts index names first and keeps the last of two equal names, which needs the objects; an escape
			// could hide either
			if len(seen) == 256 || isIndexKey(key) || bytes.IndexByte(key, '\\') >= 0 {
				return i, jsonLeave
			}
			for _, k := range seen {
				if len(k) == len(key) && string(k) == string(key) {
					return i, jsonLeave
				}
			}
			seen = append(seen, key)
			var st jsonStatus
			if i, st = w.goString(src, i); st != jsonDone {
				return i, st
			}
			w.buf = append(w.buf, ':')
			if i, st = w.goJSON(src, i+1, depth+1); st != jsonDone {
				return i, st
			}
		}
		w.buf = append(w.buf, '}')
		return i + 1, jsonDone
	default:
		end := i + 1
		for end < len(src) && (src[end] >= '0' && src[end] <= '9' || src[end] == '.' || src[end]|0x20 == 'e' || src[end] == '-' || src[end] == '+') {
			end++
		}
		f, err := strconv.ParseFloat(unsafe.String(&src[i], end-i), 64)
		if err != nil {
			return i, jsonLeave
		}
		w.buf = appendJSONNumber(w.buf, f)
		return end, jsonDone
	}
}

// goString writes the JSON string at src[i:] with JSON.stringify's escapes in place of encoding/json's.
func (w *jsonWriter) goString(src []byte, i int) (int, jsonStatus) {
	w.buf = append(w.buf, '"')
	i++
	for {
		from := i
		for jsonPlain[src[i]] {
			i++
		}
		w.buf = append(w.buf, src[from:i]...)
		switch c := src[i]; {
		case c == '"':
			w.buf = append(w.buf, '"')
			return i + 1, jsonDone
		case c == '\\':
			r, n := unescapeJSON(src[i:])
			if n == 0 {
				return i, jsonLeave
			}
			i += n
			if r >= 0x80 {
				if !w.char(r) {
					return i, jsonWide
				}
			} else if jsonPlain[r] || r == 0x7f {
				w.buf = append(w.buf, byte(r))
			} else {
				w.escape(byte(r))
			}
		case c == 0x7f:
			w.buf = append(w.buf, c)
			i++
		default:
			r, n := utf8.DecodeRune(src[i:])
			if c < 0x20 || r == utf8.RuneError && n == 1 {
				return i, jsonLeave
			}
			if !w.char(r) {
				return i, jsonWide
			}
			i += n
		}
	}
}

// unescapeJSON decodes the escape at the start of b and says how long it is: 0 when it isn't one, or is half of a
// surrogate pair.
func unescapeJSON(b []byte) (rune, int) {
	if len(b) < 2 {
		return 0, 0
	}
	switch b[1] {
	case '"', '\\', '/':
		return rune(b[1]), 2
	case 'b':
		return '\b', 2
	case 'f':
		return '\f', 2
	case 'n':
		return '\n', 2
	case 'r':
		return '\r', 2
	case 't':
		return '\t', 2
	case 'u':
		r := hex4(b[2:])
		if r < 0 {
			return 0, 0
		}
		if !utf16.IsSurrogate(r) {
			return r, 6
		}
		if len(b) >= 12 && b[6] == '\\' && b[7] == 'u' {
			if r = utf16.DecodeRune(r, hex4(b[8:])); r != utf8.RuneError {
				return r, 12
			}
		}
	}
	return 0, 0
}

func hex4(b []byte) rune {
	if len(b) < 4 {
		return -1
	}
	var r rune
	for _, c := range b[:4] {
		switch {
		case c >= '0' && c <= '9':
			r = r<<4 | rune(c-'0')
		case c|0x20 >= 'a' && c|0x20 <= 'f':
			r = r<<4 | rune(c|0x20-'a'+10)
		default:
			return -1
		}
	}
	return r
}

// ---- parse ----

// jsonParser makes JS values from JSON text in C memory (Latin-1 or UTF-8).
type jsonParser struct {
	ctx  *JSContext
	b    []byte
	base uintptr
	i    int
	utf8 bool
	tmp  []byte
	// names holds the atoms of the property names seen last: rows repeat the same ones.
	names [64]struct {
		at   int // where the name is in b
		n    int
		atom uint32
	}
}

type parseStatus uint8

const (
	parseDone  parseStatus = iota
	parseLeave             // not strict JSON, or something rare: QuickJS's turn
	parseThrow             // QuickJS threw (out of memory)
)

// parseJSON parses b; ok is false when QuickJS should do it. The value may be an exception.
func (vm *VM) parseJSON(b []byte, isUTF8 bool) (JSValue, bool) {
	p := &jsonParser{ctx: vm.ctx, b: b, base: uintptr(unsafe.Pointer(&b[0])), utf8: isUTF8}
	v, st := p.value(0)
	if st == parseDone {
		if p.space(); p.i != len(b) {
			vm.free_(v)
			st = parseLeave
		}
	}
	for _, s := range p.names {
		if s.atom != 0 {
			lib.XJS_FreeAtom(vm.ctx.tls, vm.ctx.p, s.atom)
		}
	}
	if st == parseThrow {
		// out of memory, and QuickJS throws null when there's no room for the error; now that the parts are freed
		// there is
		vm.free_(lib.XJS_GetException(vm.ctx.tls, vm.ctx.p))
		return lib.XJS_ThrowOutOfMemory(vm.ctx.tls, vm.ctx.p), true
	}
	return v, st == parseDone
}

func (p *jsonParser) space() {
	for p.i < len(p.b) && (p.b[p.i] == ' ' || p.b[p.i] == '\n' || p.b[p.i] == '\r' || p.b[p.i] == '\t') {
		p.i++
	}
}

// peek skips white space and returns the next character, 0 at the end.
func (p *jsonParser) peek() byte {
	if p.i < len(p.b) && p.b[p.i] > ' ' {
		return p.b[p.i]
	}
	if p.space(); p.i < len(p.b) {
		return p.b[p.i]
	}
	return 0
}

func (p *jsonParser) value(depth int) (v JSValue, st parseStatus) {
	switch c := p.peek(); c {
	case '{', '[':
		if depth >= maxPlainDepth {
			return v, parseLeave
		}
		p.i++
		if c == '{' {
			v = lib.XJS_NewObject(p.ctx.tls, p.ctx.p)
		} else {
			v = lib.XJS_NewArray(p.ctx.tls, p.ctx.p)
		}
		if valTag(v) == lib.EJS_TAG_EXCEPTION {
			return v, parseThrow
		}
		if c == '{' {
			st = p.members(v, depth)
		} else {
			st = p.elements(v, depth)
		}
		if st != parseDone {
			C.JS_FreeValue(p.ctx, v)
		}
		return v, st
	case '"':
		s, simple, ok := p.token()
		if !ok {
			return v, parseLeave
		}
		if simple {
			v = lib.XJS_NewStringLen(p.ctx.tls, p.ctx.p, p.addr(s), lib.Tsize_t(len(s)))
		} else {
			v = newStringBytes(p.ctx, s)
		}
		if valTag(v) == lib.EJS_TAG_EXCEPTION {
			return v, parseThrow
		}
		return v, parseDone
	case 't':
		return C.avm_bool(1), p.word("true")
	case 'f':
		return C.avm_bool(0), p.word("false")
	case 'n':
		return C.avm_null(), p.word("null")
	default:
		return p.number()
	}
}

func (p *jsonParser) addr(s []byte) uintptr {
	if len(s) == 0 {
		return p.base
	}
	return uintptr(unsafe.Pointer(&s[0]))
}

func (p *jsonParser) word(s string) parseStatus {
	if len(p.b)-p.i < len(s) || string(p.b[p.i:p.i+len(s)]) != s {
		return parseLeave
	}
	p.i += len(s)
	return parseDone
}

func (p *jsonParser) elements(arr JSValue, depth int) parseStatus {
	if p.peek() == ']' {
		p.i++
		return parseDone
	}
	for i := uint32(0); ; i++ {
		v, st := p.value(depth + 1)
		if st != parseDone {
			return st
		}
		if lib.XJS_DefinePropertyValueUint32(p.ctx.tls, p.ctx.p, arr, i, v, lib.MJS_PROP_C_W_E) < 0 {
			return parseThrow
		}
		switch p.peek() {
		case ',':
			p.i++
		case ']':
			p.i++
			return parseDone
		default:
			return parseLeave
		}
	}
}

func (p *jsonParser) members(obj JSValue, depth int) parseStatus {
	if p.peek() == '}' {
		p.i++
		return parseDone
	}
	for {
		if p.peek() != '"' {
			return parseLeave
		}
		atom, held, st := p.name()
		if st != parseDone {
			return st
		}
		var v JSValue
		if p.peek() != ':' {
			st = parseLeave
		} else {
			p.i++
			v, st = p.value(depth + 1)
		}
		if st == parseDone && lib.XJS_DefinePropertyValue(p.ctx.tls, p.ctx.p, obj, atom, v, lib.MJS_PROP_C_W_E) < 0 {
			st = parseThrow
		}
		if !held {
			lib.XJS_FreeAtom(p.ctx.tls, p.ctx.p, atom)
		}
		if st != parseDone {
			return st
		}
		switch p.peek() {
		case ',':
			p.i++
		case '}':
			p.i++
			return parseDone
		default:
			return parseLeave
		}
	}
}

// name reads a property name as an atom. held: the parser keeps the reference, else it is the caller's.
func (p *jsonParser) name() (atom uint32, held bool, st parseStatus) {
	s, simple, ok := p.token()
	if !ok {
		return 0, false, parseLeave
	}
	tls, ctx := p.ctx.tls, p.ctx.p
	if !simple || len(s) == 0 {
		cs := mustCString(string(s))
		atom = lib.XJS_NewAtomLen(tls, ctx, cs, lib.Tsize_t(len(s)))
		libc.Xfree(tls, cs)
		if atom == 0 {
			return 0, false, parseThrow
		}
		return atom, false, parseDone
	}
	n := len(s)
	slot := &p.names[(n*31+int(s[0])*7+int(s[n-1])+int(s[n/2])*3)&63]
	if slot.atom != 0 && slot.n == n && string(p.b[slot.at:slot.at+n]) == string(s) {
		return slot.atom, true, parseDone
	}
	if atom = lib.XJS_NewAtomLen(tls, ctx, p.addr(s), lib.Tsize_t(n)); atom == 0 {
		return 0, false, parseThrow
	}
	// a name still in use further up may be in this slot: free it only once its object is done
	if slot.atom != 0 {
		return atom, false, parseDone
	}
	slot.at, slot.n, slot.atom = int(p.addr(s)-p.base), n, atom
	return atom, true, parseDone
}

// token reads the string at p.i. simple: s is part of p.b and QuickJS can read it there; else it is UTF-8 in p.tmp.
func (p *jsonParser) token() (s []byte, simple, ok bool) {
	b := p.b
	from := p.i + 1
	i := from
	for i < len(b) && jsonPlain[b[i]] {
		i++
	}
	if i < len(b) && b[i] == '"' {
		p.i = i + 1
		return b[from:i], true, true
	}
	p.tmp = p.tmp[:0]
	wide, escaped := false, false
	for i < len(b) {
		switch c := b[i]; {
		case c == '"':
			p.i = i + 1
			if p.utf8 && wide && !utf8.Valid(b[from:i]) {
				return nil, false, false
			}
			if p.utf8 && !escaped || !wide && !escaped {
				return b[from:i], true, true
			}
			if !escaped {
				p.tmp = appendLatin1(p.tmp, b[from:i])
			}
			return p.tmp, false, true
		case c == '\\':
			if !escaped {
				escaped = true
				if p.utf8 {
					p.tmp = append(p.tmp, b[from:i]...)
				} else {
					p.tmp = appendLatin1(p.tmp, b[from:i])
				}
			}
			r, n := unescapeJSON(b[i:])
			if n == 0 {
				return nil, false, false
			}
			p.tmp = utf8.AppendRune(p.tmp, r)
			i += n
			continue
		case c < 0x20:
			return nil, false, false
		case c >= 0x80:
			wide = true
		}
		if escaped {
			if p.utf8 || b[i] < 0x80 {
				p.tmp = append(p.tmp, b[i])
			} else {
				p.tmp = appendLatin1(p.tmp, b[i:i+1])
			}
		}
		i++
	}
	return nil, false, false
}

func (p *jsonParser) number() (v JSValue, st parseStatus) {
	b, i := p.b, p.i
	from := i
	neg := i < len(b) && b[i] == '-'
	if neg {
		i++
	}
	first := i
	n := int64(0)
	for i < len(b) && b[i]-'0' <= 9 {
		if i-first < 15 {
			n = n*10 + int64(b[i]-'0')
		}
		i++
	}
	digits := i - first
	if digits == 0 || digits > 1 && b[first] == '0' {
		return v, parseLeave
	}
	isInt := true
	if i < len(b) && b[i] == '.' {
		isInt = false
		dot := i
		for i++; i < len(b) && b[i]-'0' <= 9; i++ {
		}
		if i == dot+1 {
			return v, parseLeave
		}
	}
	if i < len(b) && b[i]|0x20 == 'e' {
		isInt = false
		i++
		if i < len(b) && (b[i] == '+' || b[i] == '-') {
			i++
		}
		exp := i
		for ; i < len(b) && b[i]-'0' <= 9; i++ {
		}
		if i == exp {
			return v, parseLeave
		}
	}
	p.i = i
	if isInt && digits <= 15 && !(neg && n == 0) {
		if neg {
			n = -n
		}
		return C.avm_int(p.ctx, n), parseDone
	}
	f, err := strconv.ParseFloat(unsafe.String(&b[from], i-from), 64)
	if err != nil {
		return v, parseLeave
	}
	return C.avm_float(f), parseDone
}
