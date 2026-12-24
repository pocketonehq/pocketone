package jsvm

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
	"pocketone.dev/wazero"
	"pocketone.dev/wazero/api"
	"pocketone.dev/wazero/experimental"
	"pocketone.dev/wazero/sys"
)

// WebAssembly (the WebAssembly JavaScript Interface), over wazero, which compiles modules to machine code. The classes
// are std/internal/wasm.js; this is what they stand on.
//
// A module instance, and each Memory, Table and Global JS makes (an instance of a module of one such thing), is a
// wasmInst. JS holds it through its cell, a JS array: its Go handle, its functions, the cells of instances it can reach,
// its import functions. So QuickJS's collector sees who needs whom, and an instance closes when its cell is freed. The
// JSValues a wasmInst has are the cell's, good for as long as it is open.
//
// A call runs on the caller's goroutine and keeps the VM's turn, except while an import's JS waits for Go. Other JS that
// calls into the same instances meanwhile waits for the first call to end: a module isn't written to be entered twice.

// wasmVM is a VM's WebAssembly.
type wasmVM struct {
	rt      wazero.Runtime
	cache   *wasmCache // nil for none
	insts   map[*wasmInst]struct{}
	depth   int                              // calls in progress, waiting ones included
	running []*wasmCallEngine                // their stacks
	wall    time.Duration                    // how long compiling a module may take
	small   map[string]wazero.CompiledModule // our own modules, by their code
	fns     map[wasmFnKey]wasmFnAt           // what a function reference refers to, for the instances indexed
	refs    map[uint64]JSValue               // the JS values WebAssembly has, by their externref
	refSeq  uint64
	refRoom int        // how many refs there may be before the next sweep
	mkError *jsRef     // makes a WebAssembly error: (kind, message, trace)
	watch   *wasmWatch // the VM's
}

type wasmFnKey [2]uintptr

type wasmFnAt struct {
	inst  *wasmInst
	index int
}

// wasmModule is a compiled module.
type wasmModule struct {
	info     *wasmInfo
	compiled wazero.CompiledModule
	code     []byte // rewritten, to compile it for another VM
}

func (m *wasmModule) JSSize() int64 {
	return int64(len(m.code)+100*len(m.info.funcs)+64*m.info.data+48*m.info.elements) + 4096
}
func (m *wasmModule) jsFreed() { _ = m.compiled.Close(context.Background()) }

type wasmInst struct {
	vm     *VM
	mod    api.Module
	engine wasmEngine
	info   *wasmInfo
	group  *wasmGroup
	mem    *wasmMemory
	extras []api.Closer // the modules that provide its imports
	linked map[*wasmInst]bool

	cell, funcs, links, imports JSValue
	nlinks                      uint32

	keys    []wasmFnKey // its entries in wasmVM.fns
	indexed bool
	tables  int64 // bytes charged for its tables
	closed  bool
}

// wasmEngine is the part of wazero's engine that wazero keeps to itself: functions by index, and references to them.
type wasmEngine interface {
	NewFunction(index uint32) api.Function
	FunctionInstanceReference(index uint32) uintptr
}

// jsFreed is called when the cell is freed.
func (in *wasmInst) jsFreed() {
	w := in.vm.wasm
	in.closed = true
	delete(w.insts, in)
	for _, k := range in.keys {
		delete(w.fns, k)
	}
	w.watch.drop(in)
	in.vm.charge(-in.tables)
	ctx := context.Background()
	if in.mod != nil {
		_ = in.mod.Close(ctx)
	}
	for _, m := range in.extras {
		_ = m.Close(ctx)
	}
	if in.mem != nil {
		in.mem.keep()
		in.mem.release()
	}
}

// useMem makes the instance one of the memory's users.
func (in *wasmInst) useMem(m *wasmMemory) {
	m.users++
	in.mem = m
}

// wasmGroup is a set of instances that can reach each other: a call into one is a call into all.
type wasmGroup struct {
	into    *wasmGroup // it became part of this one
	members map[*wasmInst]struct{}
	owner   uint64 // the goroutine with calls in it, 0 for none
	depth   int
	free    chan struct{} // closed when owner's last call ends, if somebody waits for that
}

func (g *wasmGroup) root() *wasmGroup {
	for g.into != nil {
		g = g.into
	}
	return g
}

// link records that in's code can reach other's: other lives as long as in, and they are one group.
func (in *wasmInst) link(other *wasmInst) {
	if in == other || in.linked[other] {
		return
	}
	if in.linked == nil {
		in.linked = map[*wasmInst]bool{}
	}
	in.linked[other] = true
	C.avm_array_push(in.vm.ctx, in.links, in.nlinks, C.avm_dup(in.vm.ctx, other.cell))
	in.nlinks++
	a, b := in.group.root(), other.group.root()
	if a == b {
		return
	}
	w := in.vm.wasm.watch
	w.mu.Lock()
	defer w.mu.Unlock()
	for m := range b.members {
		a.members[m] = struct{}{}
	}
	if a.owner == 0 {
		a.owner = b.owner
	}
	a.depth += b.depth
	if b.free != nil {
		if a.free == nil {
			a.free = b.free
		} else {
			close(b.free) // they look again
		}
	}
	b.into, b.members, b.free = a, nil, nil
	if w.running == b {
		w.running = a
	}
}

// ---- time limits ----

// wasmWatch stops compiled code that runs past the running JS's time limits: compiled code doesn't call the interrupt
// handler, but it does look whether its instance was closed.
type wasmWatch struct {
	mu       sync.Mutex
	running  *wasmGroup // whose code runs now
	starting []func()   // stop the start functions in progress
	deadline int64      // when it has to stop, 0 for never
	timer    *time.Timer
	armed    bool
	stopped  bool // the VM ends: nothing runs any more
}

func (w *wasmWatch) start(g *wasmGroup, l *limits) {
	d := int64(0)
	for _, x := range []int64{l.cpu, l.wall, l.caller} {
		if x != 0 && (d == 0 || x < d) {
			d = x
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.running, w.deadline = g, d
	if w.stopped {
		w.kill()
	} else if d != 0 && !w.armed {
		w.arm(d)
	}
}

func (w *wasmWatch) pause() {
	w.mu.Lock()
	w.running, w.deadline = nil, 0
	w.mu.Unlock()
}

func (w *wasmWatch) arm(d int64) {
	w.armed = true
	wait := time.Duration(d - C.avm_now_ns())
	if w.timer == nil {
		w.timer = time.AfterFunc(wait, w.fire)
	} else {
		w.timer.Reset(wait)
	}
}

func (w *wasmWatch) fire() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.armed = false
	if w.deadline == 0 {
		return
	}
	if C.avm_now_ns() < w.deadline {
		w.arm(w.deadline)
		return
	}
	w.kill()
}

// kill stops the running code. Its instances are of no use after that: they may be in the middle of anything.
func (w *wasmWatch) kill() {
	if w.running == nil {
		return
	}
	for _, stop := range w.starting {
		stop()
	}
	for in := range w.running.members {
		if m, ok := in.mod.(interface {
			CloseModuleOnCanceledOrTimeout(context.Context) context.CancelFunc
		}); ok && len(in.info.funcs) > 0 {
			m.CloseModuleOnCanceledOrTimeout(canceled) // only marks it closed, which is safe while it runs
		}
	}
}

func (w *wasmWatch) over() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.stopped
}

// stop ends the running code, and any that starts later.
func (w *wasmWatch) stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stopped = true
	w.kill()
}

func (w *wasmWatch) drop(in *wasmInst) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(in.group.root().members, in)
}

var canceled = func() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}()

// ---- the VM's side ----

// No exception handling: wazero v0.1.2 keeps only the last exception thrown from Go's collector, so an exnref a module
// holds on to can point at freed memory, and each try_table copies the whole stack.
const wasmFeatures = api.CoreFeaturesV2 | experimental.CoreFeaturesTailCall | experimental.CoreFeaturesExtendedConst

func (vm *VM) wasmState() *wasmVM {
	if vm.wasm == nil {
		cfg := wazero.NewRuntimeConfig()
		if vm.wasmInterpret {
			cfg = wazero.NewRuntimeConfigInterpreter()
		}
		cfg = cfg.WithCoreFeatures(wasmFeatures).WithCloseOnContextDone(true).WithDebugInfoEnabled(false)
		var cache *wasmCache
		if vm.WasmCacheDir != nil {
			dir, err := vm.WasmCacheDir()
			if err == nil && vm.FileSystem != nil {
				if _, ferr := vm.FileSystem.Lstat(dir); ferr == nil { // a confined app must not write the machine code we run
					err = errors.New("the app can write to it")
				}
			}
			if err == nil {
				cache, err = wasmCacheIn(dir)
			}
			if err != nil {
				vm.Log("WebAssembly modules compile again after a restart: the cache folder can't be used: " + err.Error())
			} else {
				cfg = cfg.WithCompilationCache(cache.CompilationCache)
			}
		}
		vm.wasm = &wasmVM{
			rt:      wazero.NewRuntimeWithConfig(context.Background(), cfg),
			cache:   cache,
			watch:   &vm.watch,
			wall:    vm.cfg.TaskWall,
			insts:   map[*wasmInst]struct{}{},
			small:   map[string]wazero.CompiledModule{},
			fns:     map[wasmFnKey]wasmFnAt{},
			refs:    map[uint64]JSValue{},
			refRoom: 256,
		}
	}
	return vm.wasm
}

// wasmThrow throws a WebAssembly error: "CompileError", "LinkError", "RuntimeError", "TypeError" or "RangeError".
func (vm *VM) wasmThrow(kind, msg, trace string) JSValue {
	args := []JSValue{vm.str(kind), vm.str(msg), vm.str(trace)}
	e := C.avm_call(vm.ctx, vm.wasm.mkError.v, C.avm_undefined(), 3, &args[0])
	for _, a := range args {
		vm.free_(a)
	}
	if C.avm_is_exception(e) != 0 {
		return e
	}
	return C.JS_Throw(vm.ctx, e)
}

type wasmThrown struct{}

func (wasmThrown) Error() string { return "a JavaScript exception" }

// errWasmThrown stands for the pending JS exception on its way through WebAssembly.
var errWasmThrown error = wasmThrown{}

// wasmTraps are wazero's names for what a trap says in other engines.
var wasmTraps = map[string]string{
	"integer divide by zero":        "divide by zero",
	"integer overflow":              "integer overflow",
	"invalid conversion to integer": "float unrepresentable in integer range",
	"out of bounds memory access":   "memory access out of bounds",
	"invalid table access":          "null function or table index is out of bounds",
	"indirect call type mismatch":   "null function or function signature mismatch",
	"null reference":                "dereferencing a null pointer",
	errWasmMemory.Error():           "could not allocate memory",
}

const wasmStoppedMsg = "this WebAssembly instance was stopped when it ran past a time limit; make a new one"

// wasmFail throws what a call into WebAssembly ended with.
func (vm *VM) wasmFail(err error) JSValue {
	if errors.Is(err, errWasmThrown) {
		return C.avm_exception()
	}
	var exit *sys.ExitError
	if errors.As(err, &exit) {
		if vm.a.passed(C.avm_now_ns()) || vm.watch.over() {
			vm.a.interrupts++
			return C.throwUncatchable(vm.ctx, "interrupted")
		}
		return vm.wasmThrow("RuntimeError", wasmStoppedMsg, "")
	}
	text, trace, _ := strings.Cut(err.Error(), "\nwasm stack trace:\n")
	text = strings.TrimPrefix(text, "wasm error: ")
	for from, to := range wasmTraps {
		if strings.HasPrefix(text, from) {
			text = to
			break
		}
	}
	if text == "stack overflow" {
		return vm.wasmThrow("RangeError", "Maximum call stack size exceeded", trace)
	}
	return vm.wasmThrow("RuntimeError", text, trace)
}

// enter is called before code of in runs, and leave after. A group that is busy on another goroutine, in an import
// that waits, is waited for.
func (w *wasmVM) enter(in *wasmInst) error {
	vm := in.vm
	me := vm.top.goid
	g := in.group.root()
	for start := time.Now(); g.owner != 0 && g.owner != me; g = in.group.root() {
		if g.free == nil {
			g.free = make(chan struct{})
		}
		free, left := g.free, vm.cfg.WaitTimeout-time.Since(start)
		ran := vm.a.runClock(false)
		_, err := vm.aside(false, func() []reflect.Value {
			t := time.NewTimer(max(left, 0))
			defer t.Stop()
			select {
			case <-free:
			case <-t.C:
			case <-vm.quit:
			}
			return nil
		})
		vm.a.runClock(ran)
		if err != nil {
			return err
		}
		if left <= 0 {
			return errors.New("timed out waiting for another call into the same WebAssembly instance, whose import is waiting")
		}
	}
	g.owner = me
	g.depth++
	w.depth++
	w.watch.start(g, &vm.a.limits)
	return nil
}

func (w *wasmVM) leave(in *wasmInst) {
	g := in.group.root()
	w.watch.pause()
	w.depth--
	if g.depth--; g.depth == 0 {
		g.owner = 0
		if g.free != nil {
			close(g.free)
			g.free = nil
		}
	}
	if in.mod != nil {
		in.chargeTables()
	}
}

// wasmSweep frees the JS values WebAssembly no longer has: once there are many, and no call is in progress that may have
// one on its stack.
func (vm *VM) wasmSweep() {
	w := vm.wasm
	if w.depth > 0 || len(w.refs) < w.refRoom {
		return
	}
	used := map[uint64]bool{}
	for in := range w.insts {
		if in.mod == nil {
			continue
		}
		for i, t := range in.info.tables {
			if t.typ == wasmExternref {
				for _, r := range *in.table(i) {
					used[uint64(r)] = true
				}
			}
		}
		for i, g := range in.info.globals {
			if g.typ == wasmExternref {
				lo, _ := in.global(i).Value()
				used[lo] = true
			}
		}
	}
	for id, v := range w.refs {
		if !used[id] {
			delete(w.refs, id)
			vm.free_(v)
		}
	}
	w.refRoom = max(256, 2*len(w.refs))
}

// ---- wazero's insides ----

func wasmFields(mod api.Module) reflect.Value { return reflect.ValueOf(mod).Elem() }

// table is what the instance's table i has.
func (in *wasmInst) table(i int) *[]uintptr {
	return wasmFields(in.mod).FieldByName("Tables").Index(i).Elem().FieldByName("References").Addr().Interface().(*[]uintptr)
}

func (in *wasmInst) growTable(i int, n uint32, ref uintptr) uint32 {
	return wasmFields(in.mod).FieldByName("Tables").Index(i).Interface().(interface {
		Grow(uint32, uintptr) uint32
	}).Grow(n, ref)
}

type wasmGlobalValue interface {
	Value() (lo, hi uint64)
	SetValue(lo, hi uint64)
}

func (in *wasmInst) global(i int) wasmGlobalValue { return wasmGlobalAt(in.mod, i) }

func wasmGlobalAt(mod api.Module, i int) wasmGlobalValue {
	return wasmFields(mod).FieldByName("Globals").Index(i).Interface().(wasmGlobalValue)
}

// attach is called once the instance exists: before its start function's first import, or when it is done.
func (in *wasmInst) attach(mod api.Module) {
	if in.mod != nil {
		return
	}
	in.engine = wasmFields(mod).FieldByName("Engine").Interface().(wasmEngine)
	w := in.vm.wasm.watch
	w.mu.Lock()
	in.mod = mod
	w.mu.Unlock()
	if in.mem != nil && in.mem.mem == nil {
		in.mem.mem = mod.Memory()
	}
	if len(in.info.tables) > 0 {
		in.chargeTables()
		in.vm.wasm.capTables()
	}
}

// capTables lets the tables grow to what is left of the memory limit, all of them together: WebAssembly grows its own
// without asking.
func (w *wasmVM) capTables() {
	var own []reflect.Value
	var declared []wasmLimits
	var vm *VM
	for in := range w.insts {
		if in.mod == nil || len(in.info.tables) == 0 {
			continue
		}
		vm = in.vm
		tables := wasmFields(in.mod).FieldByName("Tables")
		for i := in.info.importedTables; i < len(in.info.tables); i++ {
			own, declared = append(own, tables.Index(i).Elem()), append(declared, in.info.tables[i].limits)
		}
	}
	if len(own) == 0 {
		return
	}
	room := max(vm.limit()-vm.used(), 0) / 2 / 8 / int64(len(own))
	for i, t := range own {
		most := min(uint64(t.FieldByName("References").Len())+uint64(room), math.MaxInt32)
		if declared[i].hasMax {
			most = min(most, declared[i].max)
		}
		m := uint32(most)
		t.FieldByName("Max").Set(reflect.ValueOf(&m))
	}
}

// chargeTables counts what the instance's tables take toward the memory limit.
func (in *wasmInst) chargeTables() {
	n := int64(0)
	for i := range in.info.tables {
		n += int64(cap(*in.table(i))) * 8
	}
	if n != in.tables {
		in.vm.charge(n - in.tables)
		in.tables = n
		if in.mod != nil {
			in.vm.wasm.capTables()
		}
	}
}

// keyOf identifies the function a reference refers to: two references to one function needn't be the same address.
func (w *wasmVM) keyOf(in *wasmInst, ref uintptr) wasmFnKey {
	p := *(*unsafe.Pointer)(unsafe.Pointer(&ref)) // Go memory, which the engine keeps
	word := func(i uintptr) uintptr { return *(*uintptr)(unsafe.Add(p, i*unsafe.Sizeof(uintptr(0)))) }
	if strings.HasPrefix(reflect.TypeOf(in.engine).String(), "*wazevo") {
		return wasmFnKey{word(0), word(1)} // its code and its instance
	}
	return wasmFnKey{word(1), word(3)} // its instance and its body (the third word is a number)
}

// ---- functions ----

// wasmFn is an exported function: the data of the JS function made for it.
type wasmFn struct {
	in    *wasmInst
	index int
	sig   wasmSig
	ref   uintptr // a reference to it, once one was needed
	spare *wasmCallEngine
}

// wasmCallEngine is wazero's stack for one call at a time.
type wasmCallEngine struct {
	fn     api.Function
	vals   []uint64
	stacks reflect.Value // fn's stack; none for a function that is JS's own, reached through a table
}

const (
	wasmMaxStacks  = 8 << 20  // of the calls a call into WebAssembly is inside of
	wasmSpareStack = 64 << 10 // a larger one isn't kept for the next call
)

// stack is how large the engine's stack is, in bytes: it grows as calls nest, and never shrinks.
func (e *wasmCallEngine) stack() int {
	if !e.stacks.IsValid() {
		return 0
	}
	return e.stacks.Len() * int(e.stacks.Type().Elem().Size())
}

func (e *wasmCallEngine) keep() *wasmCallEngine {
	if e.stack() > wasmSpareStack {
		return nil
	}
	return e
}

var wasmCallPtr uintptr // wasmCall's address

func init() { wasmCallPtr = fp(wasmCall) }

// fn is the JS function for the instance's function i, the same one each time; the caller owns it.
func (in *wasmInst) fn(i int) JSValue {
	vm := in.vm
	ctx := vm.ctx
	if i < len(in.info.imports) { // imports of functions come first among the functions, not among the imports
		n := 0
		for slot, im := range in.info.imports {
			if im.kind != wasmFuncKind {
				continue
			}
			if n == i {
				v := C.avm_array_get(ctx, in.imports, uint32(slot))
				if vm.wasmFnOf(v) != nil {
					return v
				}
				vm.free_(v)
				break
			}
			n++
		}
	}
	if v := C.avm_array_get(ctx, in.funcs, uint32(i)); C.avm_tag(v) == C.JS_TAG_OBJECT {
		return v
	}
	f := &wasmFn{in: in, index: i, sig: in.info.sig(i)}
	h, err := vm.newHandle(entry{v: reflect.ValueOf(f), kind: kindObj, bytes: handleBase + 256})
	if err != nil {
		return vm.wasmThrow("RangeError", err.Error(), "")
	}
	data := ctx.scratch(2 * jsValueSize)
	defer ctx.done(2 * jsValueSize)
	vals := unsafe.Slice((*JSValue)(ptr(data)), 2)
	vals[0], vals[1] = C.avm_new_object(vm.a, h), in.cell
	v := lib.XJS_NewCFunctionData(ctx.tls, ctx.p, wasmCallPtr, 0, 0, 2, data)
	vm.free_(vals[0])
	if C.avm_is_exception(v) != 0 {
		return v
	}
	lib.XJS_DefinePropertyValueStr(ctx.tls, ctx.p, v, cName, vm.str(strconv.Itoa(i)), lib.MJS_PROP_CONFIGURABLE)
	lib.XJS_DefinePropertyValueStr(ctx.tls, ctx.p, v, cLength, C.avm_int(ctx, int64(len(f.sig.params))), lib.MJS_PROP_CONFIGURABLE)
	C.avm_array_push(ctx, in.funcs, uint32(i), C.avm_dup(ctx, v))
	return v
}

var cName = mustCString("name")

// wasmFnOf is the WebAssembly function behind a JS value, nil if it is anything else.
func (vm *VM) wasmFnOf(v JSValue) *wasmFn {
	if C.avm_tag(v) != C.JS_TAG_OBJECT {
		return nil
	}
	rec := lib.XJS_GetOpaque(vm.ctx.tls, v, uint32(lib.EJS_CLASS_C_FUNCTION_DATA))
	if rec == 0 || (*lib.TJSCFunctionDataRecord)(ptr(rec)).Ffunc1 != wasmCallPtr {
		return nil
	}
	return vm.wasmFnAt(rec + (unsafe.Sizeof(lib.TJSCFunctionDataRecord{})+7)&^7)
}

func (vm *VM) wasmFnAt(data uintptr) *wasmFn {
	return vm.handles[C.avm_handle_of(vm.a, *(*JSValue)(ptr(data)))].v.Interface().(*wasmFn)
}

// wasmCall is every exported function: QuickJS calls it with the function's data.
func wasmCall(tls *libc.TLS, ctx uintptr, _ JSValue, argc int32, argv uintptr, _ int32, data uintptr) (ret JSValue) {
	vm := vmOfCtx(tls, ctx)
	defer func() {
		if r := recover(); r != nil { // it must not unwind QuickJS
			ret = vm.throw(fmt.Errorf("%v", r))
		}
	}()
	f := vm.wasmFnAt(data)
	w := vm.wasm
	if f.sig.has(wasmV128) {
		return vm.wasmThrow("TypeError", "type incompatibility when transforming from/to JS", "")
	}
	stacks := 0
	for _, e := range w.running {
		stacks += e.stack()
	}
	if stacks > wasmMaxStacks {
		return vm.wasmThrow("RangeError", "Maximum call stack size exceeded", "")
	}
	e := f.spare
	f.spare = nil
	if e == nil {
		fn := f.in.engine.NewFunction(uint32(f.index))
		e = &wasmCallEngine{fn, make([]uint64, max(len(f.sig.params), len(f.sig.results))), reflect.ValueOf(fn).Elem().FieldByName("stack")}
	}
	w.depth++ // converting one argument can run JS: no sweep of those before it
	defer func() { w.depth--; vm.wasmSweep() }()
	for i, t := range f.sig.params {
		arg := C.avm_undefined()
		if i < int(argc) {
			arg = unsafe.Slice((*JSValue)(ptr(argv)), int(argc))[i]
		}
		v, ok := vm.toWasm(f.in, t, arg)
		if !ok {
			f.spare = e
			return C.avm_exception()
		}
		e.vals[i] = v
	}
	if err := w.enter(f.in); err != nil {
		f.spare = e
		return vm.wasmThrow("RuntimeError", err.Error(), "")
	}
	w.running = append(w.running, e)
	err := e.fn.CallWithStack(context.Background(), e.vals)
	w.running = slices.DeleteFunc(w.running, func(x *wasmCallEngine) bool { return x == e }) // not always the last: others may wait in an import
	w.leave(f.in)
	if err != nil {
		return vm.wasmFail(err)
	}
	ret = C.avm_undefined()
	switch len(f.sig.results) {
	case 0:
	case 1:
		ret = vm.fromWasm(f.sig.results[0], e.vals[0])
	default:
		ret = C.avm_new_array(vm.ctx)
		for i, t := range f.sig.results {
			C.avm_array_push(vm.ctx, ret, uint32(i), vm.fromWasm(t, e.vals[i]))
		}
	}
	f.spare = e.keep()
	return ret
}

// toWasm converts a JS value; ok is false when that threw. in is the instance that gets it.
func (vm *VM) toWasm(in *wasmInst, t byte, v JSValue) (bits uint64, ok bool) {
	ctx := vm.ctx
	switch t {
	case wasmI32:
		if C.avm_tag(v) == C.JS_TAG_INT {
			return uint64(uint32(valInt(v))), true
		}
		p := ctx.scratch(8)
		defer ctx.done(8)
		ok = lib.XJS_ToInt32(ctx.tls, ctx.p, p, v) >= 0
		return uint64(*(*uint32)(ptr(p))), ok
	case wasmI64:
		p := ctx.scratch(8)
		defer ctx.done(8)
		ok = lib.XJS_ToBigInt64(ctx.tls, ctx.p, p, v) >= 0
		return *(*uint64)(ptr(p)), ok
	case wasmF32, wasmF64:
		var f float64
		ok = C.JS_ToFloat64(ctx, &f, v) >= 0
		if t == wasmF32 {
			return uint64(math.Float32bits(float32(f))), ok
		}
		return math.Float64bits(f), ok
	case wasmExternref:
		if C.avm_tag(v) == C.JS_TAG_NULL {
			return 0, true
		}
		w := vm.wasm
		w.refSeq++
		w.refs[w.refSeq] = C.avm_dup(ctx, v)
		return w.refSeq, true
	case wasmFuncref:
		if C.avm_tag(v) == C.JS_TAG_NULL {
			return 0, true
		}
		f := vm.wasmFnOf(v)
		if f == nil {
			vm.wasmThrow("TypeError", "function-typed object expected", "")
			return 0, false
		}
		if f.ref == 0 {
			f.ref = f.in.engine.FunctionInstanceReference(uint32(f.index))
		}
		in.link(f.in)
		return uint64(f.ref), true
	}
	vm.wasmThrow("TypeError", "type incompatibility when transforming from/to JS", "")
	return 0, false
}

// fromWasm converts a WebAssembly value; the caller owns the result.
func (vm *VM) fromWasm(t byte, bits uint64) JSValue {
	switch t {
	case wasmI32:
		return C.avm_int(vm.ctx, int64(int32(bits)))
	case wasmI64:
		return lib.XJS_NewBigInt64(vm.ctx.tls, vm.ctx.p, int64(bits))
	case wasmF32:
		return C.avm_float(float64(math.Float32frombits(uint32(bits))))
	case wasmF64:
		return C.avm_float(math.Float64frombits(bits))
	case wasmExternref:
		if bits != 0 {
			return C.avm_dup(vm.ctx, vm.wasm.refs[bits])
		}
	case wasmFuncref:
		if bits != 0 {
			return vm.wasmFuncOf(uintptr(bits))
		}
	}
	return C.avm_null()
}

// wasmFuncOf is the JS function a reference refers to.
func (vm *VM) wasmFuncOf(ref uintptr) JSValue {
	w := vm.wasm
	for in := range w.insts {
		if in.indexed || in.mod == nil {
			continue
		}
		in.indexed = true
		for _, i := range in.info.refs {
			k := w.keyOf(in, in.engine.FunctionInstanceReference(i))
			if _, ok := w.fns[k]; !ok {
				w.fns[k] = wasmFnAt{in, int(i)}
				in.keys = append(in.keys, k)
			}
		}
	}
	for in := range w.insts {
		if in.engine == nil {
			continue
		}
		if at, ok := w.fns[w.keyOf(in, ref)]; ok {
			return at.inst.fn(at.index)
		}
		break
	}
	return vm.wasmThrow("RuntimeError", "unknown function reference", "")
}

// wasmHost is a JS function as an import of in.
func (vm *VM) wasmHost(in *wasmInst, slot int, sig wasmSig) api.GoModuleFunc {
	return func(_ context.Context, mod api.Module, stack []uint64) {
		w := vm.wasm
		w.watch.pause()
		in.attach(mod)
		args := make([]JSValue, len(sig.params))
		for i, t := range sig.params {
			args[i] = vm.fromWasm(t, stack[i])
		}
		var argp *JSValue
		if len(args) > 0 {
			argp = &args[0]
		}
		fn := C.avm_array_get(vm.ctx, in.imports, uint32(slot))
		r := C.avm_call(vm.ctx, fn, C.avm_undefined(), int32(len(args)), argp)
		vm.free_(fn)
		for _, a := range args {
			vm.free_(a)
		}
		ok := C.avm_is_exception(r) == 0
		if ok && len(sig.results) > 0 {
			ok = vm.wasmResults(in, sig.results, r, stack)
		}
		vm.free_(r)
		if !ok {
			panic(errWasmThrown)
		}
		w.watch.start(in.group.root(), &vm.a.limits)
	}
}

func (vm *VM) wasmResults(in *wasmInst, types []byte, r JSValue, out []uint64) bool {
	if len(types) == 1 {
		var ok bool
		out[0], ok = vm.toWasm(in, types[0], r)
		return ok
	}
	if C.avm_is_array(vm.ctx, r) == 0 || C.avm_length(vm.ctx, r) != int64(len(types)) {
		vm.wasmThrow("TypeError", fmt.Sprintf("multi-return value must be an array of %d", len(types)), "")
		return false
	}
	for i, t := range types {
		v := C.avm_array_get(vm.ctx, r, uint32(i))
		bits, ok := vm.toWasm(in, t, v)
		vm.free_(v)
		if !ok {
			return false
		}
		out[i] = bits
	}
	return true
}

// ---- making instances ----

// wasmRef is a memory, table or global of an instance, as JS has it.
type wasmRef struct {
	in    *wasmInst
	index int
	name  string // what the instance exports it as
	wasmExtern
}

// newWasmInst makes an instance's Go side and its cell, which the caller owns.
func (vm *VM) newWasmInst(info *wasmInfo, imports JSValue) (*wasmInst, JSValue, error) {
	w := vm.wasm
	in := &wasmInst{vm: vm, info: info, imports: imports}
	in.group = &wasmGroup{members: map[*wasmInst]struct{}{in: {}}}
	size := int64(8<<10 + 16*len(info.funcs) + 16*len(info.globals) + 24*info.data + 48*info.elements)
	h, err := vm.newHandle(entry{v: reflect.ValueOf(in), kind: kindObj, bytes: size})
	if err != nil {
		return nil, C.avm_undefined(), err
	}
	in.cell, in.funcs, in.links = C.avm_new_array(vm.ctx), C.avm_new_array(vm.ctx), C.avm_new_array(vm.ctx)
	for i, v := range []JSValue{C.avm_new_object(vm.a, h), in.funcs, in.links, C.avm_dup(vm.ctx, imports)} {
		C.avm_array_push(vm.ctx, in.cell, uint32(i), v)
	}
	w.insts[in] = struct{}{}
	return in, in.cell, nil
}

// wasmSmall compiles one of our own modules.
func (vm *VM) wasmSmall(code []byte) (wazero.CompiledModule, error) {
	w := vm.wasm
	if m, ok := w.small[string(code)]; ok {
		return m, nil
	}
	if len(w.small) >= 256 {
		for k, m := range w.small {
			_ = m.Close(context.Background())
			delete(w.small, k)
		}
	}
	m, err := w.compileCode(context.Background(), code)
	if err == nil {
		w.small[string(code)] = m
	}
	return m, err
}

// wasmStart instantiates a compiled module, with the modules by name its imports come from.
func (vm *VM) wasmStart(ctx context.Context, m wazero.CompiledModule, alloc *wasmAllocator, from map[string]api.Module) (mod api.Module, err error) {
	ctx = experimental.WithImportResolver(ctx, func(name string) api.Module { return from[name] })
	if alloc != nil {
		ctx = experimental.WithMemoryAllocator(ctx, alloc)
		defer func() {
			if r := recover(); r != nil {
				if r != errWasmMemory {
					panic(r)
				}
				err = errWasmMemory
			}
		}()
	}
	return vm.wasm.rt.InstantiateModule(ctx, m, wazero.NewModuleConfig().WithName("").WithStartFunctions())
}

type wasmLinkError string

func (e wasmLinkError) Error() string { return string(e) }

// wasmInstantiate is (module, imports): imports has the function, the wasmRef or the number for each of the module's
// imports. It returns [cell, export, ...]: an export is its function, its wasmRef, or the number of the import it is.
func wasmInstantiate(c *call) (any, error) {
	vm := c.vm
	mv, _ := c.goValue(0)
	m := mv.Interface().(*wasmModule)
	in, cell, err := vm.newWasmInst(m.info, c.args[1])
	if err != nil {
		return vm.wasmThrow("RangeError", err.Error(), ""), nil
	}
	if err := in.instantiate(m); err != nil {
		var link wasmLinkError
		var ret JSValue
		switch {
		case errors.As(err, &link):
			ret = vm.wasmThrow("LinkError", "WebAssembly.Instance(): "+string(link), "")
		case errors.Is(err, errWasmMemory):
			ret = vm.wasmThrow("RangeError", "WebAssembly.Instance(): Out of memory: Cannot allocate Wasm memory for new instance", "")
		default:
			ret = vm.wasmFail(err)
		}
		vm.free_(cell)
		return ret, nil
	}
	out := C.avm_new_array(vm.ctx)
	C.avm_array_push(vm.ctx, out, 0, cell)
	for i, e := range m.info.exports {
		C.avm_array_push(vm.ctx, out, uint32(i+1), in.export(e))
	}
	vm.wasmSweep()
	return out, nil
}

func (in *wasmInst) export(e wasmExport) JSValue {
	if e.kind == wasmFuncKind {
		return in.fn(e.index)
	}
	n := 0
	for slot, im := range in.info.imports {
		if im.kind == e.kind {
			if n == e.index {
				return C.avm_int(in.vm.ctx, int64(slot))
			}
			n++
		}
	}
	r := &wasmRef{in: in, index: e.index, name: e.name}
	switch e.kind {
	case wasmTableKind:
		r.wasmExtern = in.info.tables[e.index]
	case wasmMemoryKind:
		r.wasmExtern = in.info.memories[e.index]
	case wasmGlobalKind:
		r.wasmExtern = in.info.globals[e.index]
	}
	return in.vm.wasmRefValue(r)
}

func (vm *VM) wasmRefValue(r *wasmRef) JSValue {
	h, err := vm.newHandle(entry{v: reflect.ValueOf(r), kind: kindObj, bytes: handleBase})
	if err != nil {
		return vm.wasmThrow("RangeError", err.Error(), "")
	}
	return C.avm_new_object(vm.a, h)
}

func (in *wasmInst) instantiate(m *wasmModule) error {
	vm := in.vm
	ctx := context.Background()
	from := map[string]api.Module{} // by slot
	sources := map[string]api.Module{}
	names := map[*wasmInst]string{}
	var glue []wasmGlueItem
	numbers := map[int]uint64{}
	host := vm.wasm.rt.NewHostModuleBuilder("js")
	var hosted []string
	for slot, im := range m.info.imports {
		at := func(format string, a ...any) error {
			return wasmLinkError(fmt.Sprintf("Import #%d %q %q: ", slot, im.module, im.name) + fmt.Sprintf(format, a...))
		}
		v := C.avm_array_get(vm.ctx, in.imports, uint32(slot))
		vm.free_(v) // the array has it
		via := func(other *wasmInst, name string) {
			if names[other] == "" {
				names[other] = "m" + strconv.Itoa(len(names))
				sources[names[other]] = other.mod
			}
			glue = append(glue, wasmGlueItem{slot, names[other], name, im.wasmExtern})
		}
		if im.kind == wasmFuncKind {
			if C.avm_is_function(vm.ctx, v) == 0 {
				return at("function import requires a callable")
			}
			if f := vm.wasmFnOf(v); f != nil {
				if !f.sig.equal(im.sig) {
					return at("imported function does not match the expected type")
				}
				in.link(f.in)
				if im.sig.has(wasmFuncref) {
					f.in.link(in)
				}
				if name, ok := f.in.info.exportOf[f.index]; ok {
					via(f.in, name)
					continue
				}
			}
			host.NewFunctionBuilder().WithGoModuleFunction(vm.wasmHost(in, slot, im.sig), im.sig.params, im.sig.results).Export(strconv.Itoa(slot))
			hosted = append(hosted, strconv.Itoa(slot))
			continue
		}
		var ref *wasmRef
		if h := C.avm_handle_of(vm.a, v); h != 0 {
			ref, _ = vm.handles[h].v.Interface().(*wasmRef)
		}
		if ref == nil {
			if im.kind != wasmGlobalKind {
				return at("%s import must be a WebAssembly.%s object", im.kind, map[wasmKind]string{wasmTableKind: "Table", wasmMemoryKind: "Memory"}[im.kind])
			}
			if im.mutable {
				return at("imported mutable global must be a WebAssembly.Global object")
			}
			switch tag := C.avm_tag(v); {
			case im.typ == wasmV128:
				return at("global import must be a WebAssembly.Global object")
			case im.typ == wasmI64 && tag != lib.EJS_TAG_BIG_INT && tag != lib.EJS_TAG_SHORT_BIG_INT:
				return at("global import must be a BigInt")
			case im.typ <= wasmI32 && im.typ >= wasmF64 && im.typ != wasmI64 && tag != C.JS_TAG_INT && tag != C.JS_TAG_FLOAT64:
				return at("global import must be a number, valid Wasm reference, or WebAssembly.Global object")
			case im.typ == wasmFuncref && tag != C.JS_TAG_NULL && vm.wasmFnOf(v) == nil:
				return at("imported funcref global must be null or WebAssembly function object")
			}
			bits, ok := vm.toWasm(in, im.typ, v)
			if !ok {
				return errWasmThrown
			}
			numbers[slot] = bits
			glue = append(glue, wasmGlueItem{slot: slot, wasmExtern: im.wasmExtern})
			continue
		}
		if ref.kind != im.kind {
			return at("%s import must be a %s", im.kind, im.kind)
		}
		switch im.kind {
		case wasmGlobalKind:
			if ref.mutable != im.mutable {
				return at("imported global does not match the expected mutability")
			}
			if ref.typ != im.typ {
				return at("imported global does not match the expected type")
			}
		case wasmTableKind:
			if ref.typ != im.typ {
				return at("imported table does not match the expected type")
			}
			if n := uint64(len(*ref.in.table(ref.index))); n < im.limits.min {
				return at("table import has %d elements, which is less than the required minimum %d", n, im.limits.min)
			}
			// its functions can end up in the table, and the table's be called by it
			ref.in.link(in)
		case wasmMemoryKind:
			if n := ref.in.mem.size / wasmPage; n < im.limits.min {
				return at("memory import has %d pages which is smaller than the declared initial of %d", n, im.limits.min)
			}
			in.useMem(ref.in.mem)
		}
		if im.limits.hasMax {
			if !ref.limits.hasMax {
				return at("%s import has no maximum limit, expected at most %d", im.kind, im.limits.max)
			}
			if ref.limits.max > im.limits.max {
				return at("%s import has a larger maximum size %d than the module's declared maximum %d", im.kind, ref.limits.max, im.limits.max)
			}
		}
		in.link(ref.in)
		if ref.typ == wasmFuncref && ref.mutable {
			ref.in.link(in)
		}
		via(ref.in, ref.name)
	}
	if len(hosted) > 0 {
		cm, err := host.Compile(ctx)
		if err != nil {
			return err
		}
		in.extras = append(in.extras, cm)
		hm, err := vm.wasmStart(ctx, cm, nil, nil)
		if err != nil {
			return err
		}
		in.extras = append(in.extras, hm)
		for _, slot := range hosted {
			from[slot] = hm
		}
	}
	if len(glue) > 0 {
		code, globals := wasmGlueModule(glue)
		gm, err := vm.wasmSmall(code)
		if err != nil {
			return err
		}
		mod, err := vm.wasmStart(ctx, gm, nil, sources)
		if err != nil {
			return err
		}
		in.extras = append(in.extras, mod)
		for slot, i := range globals {
			wasmFields(mod).FieldByName("Globals").Index(i).Elem().FieldByName("Val").SetUint(numbers[slot]) // what constant expressions read
			wasmGlobalAt(mod, i).SetValue(numbers[slot], 0)
		}
		for _, it := range glue {
			from[strconv.Itoa(it.slot)] = mod
		}
	}
	n := uint64(0)
	for _, t := range m.info.tables {
		n += t.limits.min
	}
	if n > uint64(vm.cfg.MemoryLimit)/8 || !vm.wasmRoom(int64(n)*8) {
		return errWasmMemory
	}
	return in.run(m.compiled, from)
}

// run instantiates the module proper, which runs its start function.
func (in *wasmInst) run(m wazero.CompiledModule, from map[string]api.Module) error {
	vm := in.vm
	alloc := &wasmAllocator{vm: vm, use: in.useMem}
	if err := vm.wasm.enter(in); err != nil {
		return err
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	w := vm.wasm.watch
	w.mu.Lock()
	w.starting = append(w.starting, stop)
	w.mu.Unlock()
	mod, err := vm.wasmStart(ctx, m, alloc, from)
	w.mu.Lock()
	w.starting = w.starting[:len(w.starting)-1]
	w.mu.Unlock()
	if mod != nil {
		in.attach(mod)
	}
	vm.wasm.leave(in)
	return err
}

// ---- memories, tables and globals ----

func (c *call) wasmRef(i int) *wasmRef {
	v, _ := c.goValue(i)
	return v.Interface().(*wasmRef)
}

var wasmTypes = map[string]byte{"i32": wasmI32, "i64": wasmI64, "f32": wasmF32, "f64": wasmF64, "v128": wasmV128,
	"anyfunc": wasmFuncref, "funcref": wasmFuncref, "externref": wasmExternref}

func wasmTypeName(t byte) string {
	for n, x := range wasmTypes {
		if x == t && n != "anyfunc" {
			return n
		}
	}
	return ""
}

func init() {
	stdMakers["wasmCompile"] = func(vm *VM) any {
		w := vm.wasmState()
		return func(ctx context.Context, code []byte) (*wasmModule, error) { return vm.wasmCompile(ctx, w, code) }
	}
	stdNatives["wasmInit"] = func(c *call) (any, error) {
		c.vm.wasmState().mkError = c.vm.ref(c.args[0])
		return nil, nil
	}
	stdNatives["wasmInstantiate"] = wasmInstantiate
	stdNatives["wasmModuleInfo"] = func(c *call) (any, error) {
		v, _ := c.goValue(0)
		info := v.Interface().(*wasmModule).info
		imports, exports := make([]any, len(info.imports)), make([]any, len(info.exports))
		for i, im := range info.imports {
			imports[i] = []any{im.module, im.name, im.kind.String()}
		}
		for i, e := range info.exports {
			exports[i] = []any{e.name, e.kind.String()}
		}
		return c.vm.jsPlain([]any{imports, exports})
	}
	stdNatives["wasmCustom"] = func(c *call) (any, error) { // (module, name) -> ArrayBuffer[]
		v, _ := c.goValue(0)
		arr, n := C.avm_new_array(c.vm.ctx), uint32(0)
		for _, s := range v.Interface().(*wasmModule).info.custom {
			if s.name == c.str(1) {
				C.avm_array_push(c.vm.ctx, arr, n, c.vm.newArrayBuffer(s.data))
				n++
			}
		}
		return arr, nil
	}
	stdNatives["wasmNew"] = func(c *call) (any, error) { // (kind, type, mutable, min, max, value) -> [cell, wasmRef]
		vm := c.vm
		e := wasmExtern{typ: wasmTypes[c.str(1)], mutable: c.truthy(2)}
		e.limits = wasmLimits{min: uint64(c.num(3)), hasMax: C.avm_tag(c.args[4]) != C.JS_TAG_UNDEFINED}
		if e.limits.hasMax {
			e.limits.max = uint64(c.num(4))
		}
		info := &wasmInfo{exportOf: map[int]string{}}
		switch c.str(0) {
		case "memory":
			e.kind, info.memories = wasmMemoryKind, []wasmExtern{e}
		case "table":
			e.kind, info.tables = wasmTableKind, []wasmExtern{e}
			if n := e.limits.min; n > uint64(vm.cfg.MemoryLimit)/8 || !vm.wasmRoom(int64(n)*8) {
				return vm.wasmThrow("RangeError", "WebAssembly.Table(): could not allocate table", ""), nil
			}
		default:
			e.kind, info.globals = wasmGlobalKind, []wasmExtern{e}
		}
		m, err := vm.wasmSmall(wasmCellModule(e))
		if err != nil {
			return nil, err
		}
		none := C.avm_new_array(vm.ctx)
		in, cell, err := vm.newWasmInst(info, none)
		vm.free_(none)
		if err == nil {
			err = in.run(m, nil)
		}
		if err != nil {
			vm.free_(cell)
			return vm.wasmThrow("RangeError", "could not allocate memory", ""), nil
		}
		fail := func() (any, error) { vm.free_(cell); return C.avm_exception(), nil }
		if v := c.args[5]; C.avm_tag(v) != C.JS_TAG_UNDEFINED || e.typ == wasmExternref && e.kind == wasmGlobalKind {
			bits, ok := vm.toWasm(in, e.typ, v)
			if !ok {
				return fail()
			}
			if e.kind == wasmGlobalKind {
				// constant expressions of modules that import it read Val
				wasmFields(in.mod).FieldByName("Globals").Index(0).Elem().FieldByName("Val").SetUint(bits)
				in.global(0).SetValue(bits, 0)
			} else {
				t := *in.table(0)
				for i := range t {
					t[i] = uintptr(bits)
				}
			}
		}
		out := C.avm_new_array(vm.ctx)
		C.avm_array_push(vm.ctx, out, 0, cell)
		C.avm_array_push(vm.ctx, out, 1, vm.wasmRefValue(&wasmRef{in, 0, wasmCell, e}))
		return out, nil
	}
	stdNatives["wasmBuffer"] = func(c *call) (any, error) {
		m := c.wasmRef(0).in.mem
		if m.hasBuf {
			return C.avm_dup(c.vm.ctx, m.buf), nil
		}
		return m.buffer(), nil
	}
	stdNatives["wasmGrow"] = func(c *call) (any, error) { // (memory, pages) -> what it had, or -1
		m := c.wasmRef(0).in.mem
		n := c.num(1)
		had, ok := m.mem.Grow(uint32(n))
		if !ok {
			return -1, nil
		}
		if n == 0 {
			m.detach()
		}
		return int(had), nil
	}
	stdNatives["wasmIsBuffer"] = func(c *call) (any, error) {
		for in := range c.vm.wasmInsts() {
			if m := in.mem; m != nil && m.hasBuf && valPtr(m.buf) == valPtr(c.args[0]) {
				return true, nil
			}
		}
		return false, nil
	}
	stdNatives["wasmTable"] = func(c *call) (any, error) { // (table, op, index or count, value)
		vm, r := c.vm, c.wasmRef(0)
		t := r.in.table(r.index)
		i := c.num(2)
		switch c.str(1) {
		case "length":
			return len(*t), nil
		case "get":
			if i >= len(*t) {
				return vm.wasmThrow("RangeError", fmt.Sprintf("WebAssembly.Table.get(): invalid address %d in %s table of size %d", i, wasmTypeName(r.typ), len(*t)), ""), nil
			}
			return vm.fromWasm(r.typ, uint64((*t)[i])), nil
		}
		bits, given := uint64(0), len(c.args) > 3
		if given || r.typ == wasmExternref {
			v := C.avm_undefined()
			if given {
				v = c.args[3]
			}
			var ok bool
			if bits, ok = vm.toWasm(r.in, r.typ, v); !ok {
				return C.avm_exception(), nil
			}
		}
		defer vm.wasmSweep()
		if c.str(1) == "grow" {
			vm.wasm.capTables()
			had := r.in.growTable(r.index, uint32(i), uintptr(bits))
			if had == math.MaxUint32 {
				return vm.wasmThrow("RangeError", "WebAssembly.Table.grow(): failed to grow table by "+strconv.Itoa(i), ""), nil
			}
			r.in.chargeTables()
			return int(had), nil
		}
		if i >= len(*t) {
			return vm.wasmThrow("RangeError", fmt.Sprintf("WebAssembly.Table.set(): invalid address %d in %s table of size %d", i, wasmTypeName(r.typ), len(*t)), ""), nil
		}
		(*t)[i] = uintptr(bits)
		return nil, nil
	}
	stdNatives["wasmGlobal"] = func(c *call) (any, error) { // (global[, value]) -> its value
		vm, r := c.vm, c.wasmRef(0)
		g := r.in.global(r.index)
		if len(c.args) == 1 {
			if r.typ == wasmV128 {
				return vm.wasmThrow("TypeError", "get WebAssembly.Global.value: Can't get the value of s128 WebAssembly.Global", ""), nil
			}
			lo, _ := g.Value()
			return vm.fromWasm(r.typ, lo), nil
		}
		if !r.mutable {
			return vm.wasmThrow("TypeError", "set WebAssembly.Global.value: Can't set the value of an immutable global.", ""), nil
		}
		bits, ok := vm.toWasm(r.in, r.typ, c.args[1])
		if !ok {
			return C.avm_exception(), nil
		}
		g.SetValue(bits, 0)
		vm.wasmSweep()
		return nil, nil
	}
}

func (vm *VM) wasmInsts() map[*wasmInst]struct{} {
	if vm.wasm == nil {
		return nil
	}
	return vm.wasm.insts
}
