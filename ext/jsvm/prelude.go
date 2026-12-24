package jsvm

import (
	"context"
	"encoding"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"

	"pocketone.dev/ext/extkit"
)

const preludeJS = `
(() => {
	const hide = (name, value) => Object.defineProperty(globalThis, name, { value, writable: true, configurable: true })
	hide("__settle", (p, id) => p.then(v => __done(id, true, v), e => __done(id, false, e)))
	const obj = Object.create(Object.prototype)
	Object.defineProperty(obj, "toJSON", { value: function () { return __goJSON(this) } })
	Object.defineProperty(obj, "toString", { value: function () { return __goString(this) } })
	// a pointer to a primitive (*string, *int64, ...) compares and prints as its value, as in goja
	Object.defineProperty(obj, Symbol.toPrimitive, { value: function (hint) { return __goPrim(this, hint) } })
	Object.defineProperty(obj, Symbol.iterator, { value: function* () { for (let i = 0; i < this.length; i++) yield this[i] } })
	// Go slices get the generic Array methods (map, forEach, filter, ...), as in goja
	const arr = Object.create(Array.prototype)
	Object.defineProperty(arr, "toJSON", { value: function () { return __goJSON(this) } })
	Object.defineProperty(arr, "toString", { value: function () { return Array.prototype.join.call(this, ",") } })
	Object.defineProperty(arr, Symbol.toStringTag, { value: "Array" })
	Object.defineProperty(arr, Symbol.isConcatSpreadable, { value: true })

	// what a failed Go call throws, by the name goja gives it: its message, and the Go error as value
	class GoError extends Error {}
	Object.defineProperty(GoError.prototype, "name", { value: "GoError", writable: true, configurable: true })
	hide("GoError", GoError)
	// QuickJS compares code units; goja sorts as a dictionary does (a, B, é, z)
	const compare = __localeCompare
	Object.defineProperty(String.prototype, "localeCompare", { value: { localeCompare(that) {
		"use strict"
		if (this == null) throw new TypeError("String.prototype.localeCompare called on null or undefined")
		return compare(String(this), String(that))
	} }.localeCompare, writable: true, configurable: true })

	const fn = Object.create(Function.prototype)
	// Any Go function or method can run off the loop: await $app.findRecordById.async("posts", id)
	Object.defineProperty(fn, "async", { value: function (...args) { return __goAsync(this, args) } })
	Object.setPrototypeOf(__log, fn) // it was made before Go functions had a prototype
	hide("console", { log: __log, error: __log, warn: __log, info: __log, debug: __log, trace: __log })
	hide("__protos", [obj, fn, arr, GoError.prototype])
	hide("queueMicrotask", function queueMicrotask(cb) {
		if (typeof cb !== "function") throw new TypeError("queueMicrotask: the callback must be a function")
		Promise.resolve().then(cb).catch((e) => __log("queueMicrotask callback failed: " + ((e && e.stack) || e)))
	})
	// goja has no performance global; keep QuickJS's but out of the global's keys
	if ("performance" in globalThis) Object.defineProperty(globalThis, "performance", { enumerable: false })
	// Go slices count as arrays, as in goja
	const isArray = Array.isArray
	Object.defineProperty(Array, "isArray", { value: (v) => isArray(v) || __isGoSlice(v), writable: true, configurable: true })
})();
`

// arrayGuardJS caps the length the Array.prototype methods that loop over an array's holes may walk.
//
// QuickJS checks the interrupt handler on every JS call and loop back-edge, never inside a built-in's own C loop.
// Methods such as join, indexOf, slice or forEach walk every index up to length, and on a sparse array
// (new Array(1e9)) or an array-like ({ length: 2 ** 53 - 1 }) the holes cost time but no memory and call no JS:
// neither the memory limit nor TaskBudget stops them, and one call pins a CPU for minutes. Methods that allocate
// per element (fill, toSorted, Array.from) are stopped by the memory limit instead, and ones that call back into JS
// for every index (find*) by the interrupt handler. A dense array longer than MAX can't fit in the VM's memory, so
// the cap only refuses sparse arrays and array-likes.
//
// The originals stay in this closure: JS can replace the wrappers (in its own VM) but never reach the unguarded
// built-ins.
const arrayGuardJS = `
((MAX) => {
	"use strict" // a wrapper called on null or a primitive must not see globalThis or a boxed this
	const P = Array.prototype, isArray = Array.isArray, spreadable = Symbol.isConcatSpreadable, goList = __isGoSlice
	const len = (o) => {
		if (o == null) return 0
		const n = Number(o.length)
		return n > 0 ? n : 0
	}
	const refuse = (name, n) => {
		throw new RangeError("Array.prototype." + name + ": length " + n + " is over this VM's limit of " + MAX)
	}
	const guard = (name, check) => {
		const orig = P[name]
		if (typeof orig !== "function") return
		const w = { [name](...args) { check(this, args); return orig.apply(this, args) } }[name]
		Object.defineProperty(w, "length", { value: orig.length })
		Object.defineProperty(P, name, { value: w, writable: true, configurable: true, enumerable: false })
	}
	const self = (name) => (o) => { const n = len(o); if (n > MAX) refuse(name, n) }
	for (const name of ["copyWithin", "every", "fill", "filter", "forEach", "includes", "indexOf", "join",
		"lastIndexOf", "map", "reduce", "reduceRight", "reverse", "shift", "slice", "some", "sort", "splice",
		"toLocaleString", "unshift"]) {
		guard(name, self(name))
	}
	// concat walks every spread argument too
	guard("concat", (o, args) => {
		let n = len(o)
		for (const a of args) {
			if (a !== null && typeof a === "object" && (a[spreadable] ?? isArray(a))) n += len(a)
		}
		if (n > MAX) refuse("concat", n)
	})
	// flat walks nested arrays natively: add up every array it will open, in JS (interruptible). True if one is a Go
	// list, which the native flat doesn't open.
	const nested = (name, o, depth) => {
		let n = 0, go = false
		const walk = (a, d) => {
			const l = len(a)
			n += l
			if (n > MAX) refuse(name, n)
			if (d < 1) return
			for (let i = 0; i < l; i++) {
				if (!(i in a) || !isArray(a[i])) continue
				go ||= goList(a[i])
				walk(a[i], d - 1)
			}
		}
		walk(o, depth)
		return go
	}
	const flat = P.flat
	const flatten = (out, a, d) => {
		for (let i = 0, l = len(a); i < l; i++) {
			if (!(i in a)) continue
			const v = a[i]
			if (d >= 1 && isArray(v)) flatten(out, v, d - 1)
			else out.push(v)
		}
		return out
	}
	const flatW = { flat(...args) {
		const d = args[0] === undefined ? 1 : Math.trunc(Number(args[0])) || 0
		return nested("flat", this, d) ? flatten([], this, d) : flat.apply(this, args)
	} }.flat
	Object.defineProperty(flatW, "length", { value: flat.length })
	Object.defineProperty(P, "flat", { value: flatW, writable: true, configurable: true, enumerable: false })
	// flatMap opens each callback result natively, between JS calls: check each one
	const flatMap = P.flatMap
	if (typeof flatMap === "function") {
		const w = { flatMap(cb, thisArg) {
			const n = len(this)
			if (n > MAX) refuse("flatMap", n)
			if (typeof cb !== "function") return flatMap.call(this, cb, thisArg)
			return flatMap.call(this, function (...a) {
				const r = cb.apply(thisArg, a)
				if (isArray(r) && len(r) > MAX) refuse("flatMap", len(r))
				return goList(r) ? [...r] : r
			})
		} }.flatMap
		Object.defineProperty(w, "length", { value: flatMap.length })
		Object.defineProperty(P, "flatMap", { value: w, writable: true, configurable: true, enumerable: false })
	}
})
`

// maxArrayWalk is the longest array the guarded Array methods may walk: as many elements as a dense array could
// hold in the VM's memory (16 bytes per value), at least 1M, and at most 256M (4 GB): Go code that copies a sparse
// array allocates its whole length.
func (vm *VM) maxArrayWalk() int64 {
	return min(max(vm.cfg.MemoryLimit/16, 1<<20), 1<<28)
}

func (vm *VM) installPrelude() error {
	hidden := func(name string, fn nativeFn) {
		h, _ := vm.newHandle(entry{kind: kindNative, native: fn})
		vm.setHidden(name, C.avm_new_func(vm.a, uint32(h), 0))
	}
	hidden("__done", nativeDone)
	hidden("__goAsync", nativeAsync)
	hidden("__goJSON", nativeJSON)
	hidden("__goString", nativeString)
	hidden("__localeCompare", nativeLocaleCompare)
	hidden("__goPrim", func(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
		if h := C.avm_handle_of(vm.a, args[0]); h != 0 {
			d := deref(vm.handles[h].v)
			switch d.Kind() {
			case reflect.Bool, reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
				reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
				jv, err := vm.toJS(d)
				if err != nil {
					return vm.throw(err)
				}
				return jv
			}
		}
		return nativeString(vm, this, args, ctor)
	})
	hidden("__isGoSlice", func(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
		if len(args) > 0 {
			if h := C.avm_handle_of(vm.a, args[0]); h != 0 && vm.handles[h].kind == kindObj {
				if d := deref(vm.handles[h].v); d.Kind() == reflect.Slice || d.Kind() == reflect.Array {
					return C.avm_bool(1)
				}
			}
		}
		return C.avm_bool(0)
	})
	hidden("__log", func(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
		parts := make([]string, len(args))
		for i, a := range args {
			parts[i] = vm.goString(a)
		}
		vm.Log(strings.Join(parts, " "))
		return C.avm_undefined()
	})
	if err := vm.evalHere(preludeJS, "<prelude>"); err != nil {
		return err
	}
	if err := vm.evalHere(arrayGuardJS+fmt.Sprintf("(%d);", vm.maxArrayWalk()), "<prelude>"); err != nil {
		return err
	}
	g := C.JS_GetGlobalObject(vm.ctx)
	cs := C.CString("__protos")
	arr := C.JS_GetPropertyStr(vm.ctx, g, cs)
	C.free(cs)
	vm.free_(g)
	objP := C.avm_array_get(vm.ctx, arr, 0)
	fnP := C.avm_array_get(vm.ctx, arr, 1)
	vm.sliceProto = C.avm_array_get(vm.ctx, arr, 2)
	vm.errProto = C.avm_array_get(vm.ctx, arr, 3)
	vm.free_(arr)
	vm.objProto = C.avm_dup(vm.ctx, objP) // kept for setCtor: each constructor's prototype inherits it
	C.avm_set_protos(vm.a, objP, fnP)     // takes ownership
	vm.installTimers()
	vm.installJSON()
	return nil
}

func numArg(vm *VM, v JSValue) uint64 {
	var f float64
	C.JS_ToFloat64(vm.ctx, &f, v)
	return uint64(f)
}

func nativeDone(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
	id := numArg(vm, args[0])
	ch, ok := vm.settles[id]
	if !ok {
		return C.avm_undefined()
	}
	resT := vm.settleTypes[id]
	delete(vm.settles, id)
	delete(vm.settleTypes, id)
	var s settled
	if C.JS_ToBool(vm.ctx, args[1]) != 0 {
		s = vm.settleValue(C.avm_dup(vm.ctx, args[2]), resT)
	} else {
		C.JS_Throw(vm.ctx, C.avm_dup(vm.ctx, args[2]))
		s = settled{err: vm.exception()}
	}
	ch <- s
	return C.avm_undefined()
}

// nativeAsync runs a Go function on its own goroutine and returns a promise. Arguments are converted on the loop;
// the result is converted back on the loop when it is done.
//
// A function whose first parameter is a context.Context gets one of its own (JS passes the other arguments, or a Go
// context as the parent): cancelled when the call this code runs for is given up and when the VM closes. When JS
// passes the parent (a TimeoutContext, a CancelContext), the promise rejects with its cause as soon as it ends,
// without waiting for the Go function to return. The context carries the transaction the code is part of (tx.go).
func nativeAsync(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
	h := C.avm_handle_of(vm.a, args[0])
	if h == 0 || vm.handles[h].kind != kindFn {
		return C.throwType(vm.ctx, "async: not a Go function")
	}
	o := vm.cur // if it was given up just now, the code after the await stops, unless another call waits for it too
	isNext := vm.handles[h].next
	if !isNext && vm.asyncInFlight >= vm.cfg.MaxAsync {
		return vm.throw(fmt.Errorf("too many async Go calls in flight (%d)", vm.cfg.MaxAsync))
	}
	fn := vm.handles[h].v
	ft := fn.Type()
	n := int(C.avm_length(vm.ctx, args[1]))
	jsArgs := make([]JSValue, n)
	for i := range jsArgs {
		jsArgs[i] = C.avm_array_get(vm.ctx, args[1], uint32(i))
	}
	withCtx := ft.NumIn() > 0 && ft.In(0) == contextType
	var parent context.Context
	fromJS := false // JS passed the parent context
	var in []reflect.Value
	var err error
	if withCtx {
		parent = context.Background() // o's is linked below
		rest := jsArgs
		if !vm.suppliesCtx(ft, jsArgs) {
			parent = vm.handles[C.avm_handle_of(vm.a, jsArgs[0])].v.Interface().(context.Context)
			rest = jsArgs[1:]
			fromJS = true
		}
		in, err = vm.goArgsFrom(ft, 1, rest, reflect.Value{}) // in[0] is set below
	} else {
		in, err = vm.goArgsFrom(ft, 0, jsArgs)
	}
	for _, a := range jsArgs {
		vm.free_(a)
	}
	if err != nil {
		return vm.throw(err)
	}
	held := int64(0) // the bytes it was given are Go's until it returns
	for _, a := range in {
		if a.IsValid() && a.Type() == bytesType {
			held += int64(a.Len())
		}
	}
	if held < 64<<10 {
		held = 0
	} else if !vm.wasmRoom(held) {
		return vm.throw(fmt.Errorf("out of memory: no room for a call with %d bytes", held))
	}
	if isNext {
		if err := o.startNext(); err != nil {
			return vm.throw(err)
		}
	} else {
		vm.asyncInFlight++
	}
	vm.charge(held)
	reads := readsFile(in)
	cancel := func(error) {}
	var unlink []func() bool
	unlinkOwner := func() bool { return true }
	if withCtx {
		ctx, c := context.WithCancelCause(vm.txCtx(parent))
		cancel = c
		unlink = append(unlink, context.AfterFunc(vm.base, func() { c(context.Cause(vm.base)) }))
		in[0] = reflect.ValueOf(ctx)
	}
	funcs := make([]JSValue, 2)
	p := C.avm_new_promise(vm.ctx, &funcs[0])
	resolve, reject := funcs[0], funcs[1]
	returned := false
	// linkOwner cancels the context when o is given up, unless another call waits for the promise: then it's that one's
	var linkOwner func(o *owner)
	linkOwner = func(o *owner) {
		if o == nil {
			return
		}
		ctx := vm.ownerCtx(o)
		unlinkOwner = context.AfterFunc(ctx, func() {
			vm.post(func() {
				if returned {
					return
				}
				if other, wanted := vm.wantedBy(valPtr(p)); wanted {
					linkOwner(other)
				} else {
					cancel(context.Cause(ctx))
				}
			})
		})
	}
	if withCtx {
		linkOwner(o)
	}
	// settle runs on the loop, at most once: when the Go function returns, or when JS's context ends first. The
	// promise's functions are freed when the Go function returns (the earlier settle leaves them for it).
	settled := false
	settle := func(target JSValue, v JSValue) {
		settled = true
		vm.cur = o
		r := C.avm_call(vm.ctx, target, C.avm_undefined(), 1, &v)
		vm.free_(v)
		vm.free_(r)
	}
	if fromJS {
		jsCtx := parent
		unlink = append(unlink, context.AfterFunc(jsCtx, func() {
			vm.post(func() {
				if settled {
					return
				}
				vm.throw(context.Cause(jsCtx))
				settle(reject, C.JS_GetException(vm.ctx))
			})
		}))
	}
	go func() {
		defer extkit.Recover(nil, "jsvm: nativeAsync")
		var out []reflect.Value
		var perr error
		func() {
			defer func() {
				if r := recover(); r != nil {
					perr = fmt.Errorf("%v", r)
				}
			}()
			if reads {
				select {
				case vm.bigRead <- struct{}{}:
				case <-vm.base.Done():
					perr, reads = context.Cause(vm.base), false
					return
				}
			}
			out = fn.Call(in)
		}()
		for _, u := range unlink {
			u()
		}
		cancel(nil) // done: frees the context
		vm.post(func() {
			returned = true
			unlinkOwner()
			vm.charge(-held)
			if reads {
				defer func() { <-vm.bigRead }()
			}
			if isNext {
				o.endNext()
			} else {
				vm.asyncInFlight--
			}
			defer vm.free_(resolve)
			defer vm.free_(reject)
			if settled {
				return // JS's context ended first: the promise has rejected
			}
			vm.cur = o
			var v JSValue
			if perr != nil {
				v = vm.throw(perr)
			} else {
				v = vm.goResults(out)
			}
			target := resolve
			if C.avm_is_exception(v) != 0 {
				v = C.JS_GetException(vm.ctx)
				target = reject
				if fromJS && parent.Err() != nil {
					// JS's context ended and Go returned its error before the rejection above ran: reject with
					// the context's cause (CancelContext's reason) all the same
					vm.free_(v)
					vm.throw(context.Cause(parent))
					v = C.JS_GetException(vm.ctx)
				}
			}
			settle(target, v)
		})
	}()
	return p
}

var bytesType = reflect.TypeFor[[]byte]()

// readsFile says whether a call (of fsOp or fdOp) reads a file, whose bytes are Go's until JS takes them: one at a time.
func readsFile(in []reflect.Value) bool {
	if len(in) != 8 || in[0].Kind() != reflect.String {
		return false
	}
	switch in[0].String() {
	case "readAll":
		return true
	case "read":
		n, ok := in[6].Interface().(float64)
		return ok && (n == 0 || n > 64<<10) // a whole file has no length
	}
	return false
}

func nativeJSON(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
	h := C.avm_handle_of(vm.a, args[0])
	if h == 0 {
		return C.avm_undefined()
	}
	b, err := marshalGo(vm.handles[h].v)
	if err != nil {
		return vm.throw(err)
	}
	cs := C.CString(string(b))
	defer C.free(cs)
	return vm.parseJSONC(cs, uint64(len(b)), cGoFile)
}

// marshalGo is a Go value as JSON.stringify writes it: encoding/json's text, but bytes ([]byte, what toBytes returns) as
// an array of numbers, as on goja, not base64. A type with its own JSON (types.JSONRaw) keeps it.
func marshalGo(v reflect.Value) ([]byte, error) {
	d := deref(v)
	if d.Kind() != reflect.Slice || d.IsNil() || d.Type().Elem().Kind() != reflect.Uint8 {
		return json.Marshal(v.Interface())
	}
	switch v.Interface().(type) {
	case json.Marshaler, encoding.TextMarshaler:
		return json.Marshal(v.Interface())
	}
	out := make([]byte, 1, 2+4*d.Len())
	out[0] = '['
	for i, x := range d.Bytes() {
		if i > 0 {
			out = append(out, ',')
		}
		out = strconv.AppendUint(out, uint64(x), 10)
	}
	return append(out, ']'), nil
}

// nativeLocaleCompare is goja's localeCompare: the Unicode collation order, with no language's own rules.
func nativeLocaleCompare(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
	if vm.collator == nil {
		vm.collator = collate.New(language.Und)
	}
	a, b := norm.NFD.String(vm.goString(args[0])), norm.NFD.String(vm.goString(args[1]))
	return C.avm_int(vm.ctx, int64(vm.collator.CompareString(a, b)))
}

func nativeString(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
	h := C.avm_handle_of(vm.a, args[0])
	if h == 0 {
		return vm.str("[object]")
	}
	v := vm.handles[h].v.Interface()
	if s, ok := v.(fmt.Stringer); ok {
		return vm.str(s.String())
	}
	if e, ok := v.(error); ok {
		return vm.str(e.Error())
	}
	return vm.str(fmt.Sprintf("[Go %T]", v))
}
