package jsvm

import (
	"runtime"
	"slices"
	"sync/atomic"
	"unsafe"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
)

// Which call a continuation belongs to.
//
// The code after an await, and a then() callback, run later as a queued job, often because another request's work
// settled the promise. QuickJS keeps no record of who queued it, so the engine does: each promise an async function
// or then() returns (and each async generator) remembers its origin, the call it was made in and that call's $app.
// A job runs with the origin of the promise it goes on to settle.
//
// When a call is given up (its client left, AwaitLimit passed) its jobs stop, except those that a live call waits for:
// a lookup two requests share goes on for the other one, and as part of it. A stopped job is kept with its promise,
// in case a later call awaits that, and is collected together with it.
//
// Three hooks in QuickJS's own tables do this: the call functions of the async function classes, then()'s C function
// and the promise finalizer. TestContinuationHooks fails if a new libquickjs moves what they rely on.

// origin is the call some async work was started in. owner is nil outside any handler.
type origin struct {
	owner *owner
	app   *handlerApp
}

// handlerApp is the $app of one handler run (the transaction's, in a transaction), nil standing for the app's own.
type handlerApp struct {
	v     JSValue
	app   core.App    // v's app; in a runInTransaction callback the transaction's, though $app isn't
	outer *handlerApp // a runInTransaction callback's: the one around it, for what still runs once it's over
	refs  int
	over  atomic.Bool // the handler returned: its transaction may have ended, so what still runs gets the app's own
}

// live is a, or once that's over the nearest one around it that isn't.
func (a *handlerApp) live() *handlerApp {
	for a != nil && a.over.Load() {
		a = a.outer
	}
	return a
}

func (vm *VM) release(a *handlerApp) {
	if a == nil {
		return
	}
	if a.refs--; a.refs == 0 {
		vm.free_(a.v)
		vm.release(a.outer)
	}
}

func (a *handlerApp) hold() *handlerApp {
	if a != nil {
		a.refs++
	}
	return a
}

// inApp runs f with $app set to a's.
func (vm *VM) inApp(a *handlerApp, f func()) {
	a = a.live()
	if a == vm.app {
		f()
		return
	}
	s, prev := vm.top, vm.app
	v := s.rootApp
	if a != nil {
		v = a.v
	}
	old := vm.swapApp(C.avm_dup(vm.ctx, v))
	if s.swaps == 0 {
		s.rootApp = old
	}
	s.swaps++
	vm.app = a.hold()
	defer func() {
		s.swaps--
		vm.app = prev
		vm.free_(vm.swapApp(old))
		vm.release(a)
	}()
	f()
}

// ---- the hooks ----

type (
	classCall = func(tls *libc.TLS, ctx uintptr, fn, this JSValue, argc int32, argv uintptr, flags int32) JSValue
	finalizer = func(tls *libc.TLS, rt uintptr, v JSValue)
	cFunction = func(tls *libc.TLS, ctx uintptr, this JSValue, argc int32, argv uintptr) JSValue
)

// cfn is the function behind a C function pointer.
func cfn[F any](p uintptr) F { return *(*F)(unsafe.Pointer(&struct{ uintptr }{p})) }

// original are QuickJS's functions behind the hooks, the same in every runtime.
var original struct {
	asyncCall, asyncGenCall, promiseEnd, asyncGenEnd, then atomic.Uintptr
}

func (vm *VM) hookContinuations() {
	vm.origins = map[uintptr]origin{}
	vm.stopped = map[uintptr]stoppedJob{}
	class := func(id uintptr) *lib.TJSClass {
		return (*lib.TJSClass)(ptr(vm.runtime().Fclass_array + id*unsafe.Sizeof(lib.TJSClass{})))
	}
	hook := func(at *uintptr, orig *atomic.Uintptr, f any) {
		orig.Store(*at)
		*at = fp(f)
	}
	hook(&class(lib.EJS_CLASS_ASYNC_FUNCTION).Fcall, &original.asyncCall, asyncCall)
	hook(&class(lib.EJS_CLASS_ASYNC_GENERATOR_FUNCTION).Fcall, &original.asyncGenCall, asyncGenCall)
	hook(&class(lib.EJS_CLASS_PROMISE).Ffinalizer, &original.promiseEnd, promiseEnd)
	hook(&class(lib.EJS_CLASS_ASYNC_GENERATOR).Ffinalizer, &original.asyncGenEnd, asyncGenEnd)

	proto := lib.XJS_GetClassProto(vm.a.tls, vm.ctx.p, lib.EJS_CLASS_PROMISE)
	then := C.avm_get_str(vm.ctx, proto, cThen)
	hook(&(*struct{ realm, fn uintptr })(unsafe.Pointer(&object(valPtr(then)).Fu)).fn, &original.then, promiseThen)
	vm.free_(then)
	vm.free_(proto)
}

var cThen, cStopped = mustCString("then"), mustCString("__stopped")

func asyncCall(tls *libc.TLS, ctx uintptr, fn, this JSValue, argc int32, argv uintptr, flags int32) JSValue {
	r := cfn[classCall](original.asyncCall.Load())(tls, ctx, fn, this, argc, argv, flags)
	vmOfCtx(tls, ctx).setOrigin(r)
	return r
}

func asyncGenCall(tls *libc.TLS, ctx uintptr, fn, this JSValue, argc int32, argv uintptr, flags int32) JSValue {
	r := cfn[classCall](original.asyncGenCall.Load())(tls, ctx, fn, this, argc, argv, flags)
	vmOfCtx(tls, ctx).setOrigin(r)
	return r
}

func promiseThen(tls *libc.TLS, ctx uintptr, this JSValue, argc int32, argv uintptr) JSValue {
	r := cfn[cFunction](original.then.Load())(tls, ctx, this, argc, argv)
	vmOfCtx(tls, ctx).setOrigin(r)
	return r
}

func promiseEnd(tls *libc.TLS, rt uintptr, v JSValue) {
	lookupVM(lib.XJS_GetRuntimeOpaque(tls, rt)).dropOrigin(v)
	cfn[finalizer](original.promiseEnd.Load())(tls, rt, v)
}

func asyncGenEnd(tls *libc.TLS, rt uintptr, v JSValue) {
	lookupVM(lib.XJS_GetRuntimeOpaque(tls, rt)).dropOrigin(v)
	cfn[finalizer](original.asyncGenEnd.Load())(tls, rt, v)
}

// setOrigin records the running call as the origin of v, a promise or an async generator.
func (vm *VM) setOrigin(v JSValue) {
	if valTag(v) != lib.EJS_TAG_OBJECT {
		return
	}
	p := valPtr(v)
	switch object(p).Fclass_id {
	case lib.EJS_CLASS_PROMISE, lib.EJS_CLASS_ASYNC_GENERATOR: // anything else has no finalizer to drop it
		old := vm.origins[p] // then() of a promise subclass may return one it had
		vm.origins[p] = origin{vm.cur, vm.app.hold()}
		vm.release(old.app)
	}
}

func (vm *VM) dropOrigin(v JSValue) {
	p := valPtr(v)
	if o, ok := vm.origins[p]; ok {
		delete(vm.origins, p)
		delete(vm.stopped, p)
		vm.release(o.app)
	}
}

// ---- what a job goes on to settle ----

func object(p uintptr) *lib.TJSObject { return (*lib.TJSObject)(ptr(p)) }

// opaque is the class data of the object at p.
func opaque(p uintptr) uintptr { return *(*uintptr)(unsafe.Pointer(&object(p).Fu)) }

// settles is the promise or async generator that calling fn goes on with, if fn is one of QuickJS's own functions for
// that: a promise's resolve or reject, or the rest of an async function or generator after an await. 0 otherwise.
func settles(fn JSValue) uintptr {
	if valTag(fn) != lib.EJS_TAG_OBJECT {
		return 0
	}
	p := valPtr(fn)
	switch object(p).Fclass_id {
	case lib.EJS_CLASS_PROMISE_RESOLVE_FUNCTION, lib.EJS_CLASS_PROMISE_REJECT_FUNCTION:
		if d := opaque(p); d != 0 {
			return valPtr((*lib.TJSPromiseFunctionData)(ptr(d)).Fpromise)
		}
	case lib.EJS_CLASS_ASYNC_FUNCTION_RESOLVE, lib.EJS_CLASS_ASYNC_FUNCTION_REJECT:
		if s := opaque(p); s != 0 {
			return settles((*lib.TJSAsyncFunctionState)(ptr(s)).Fresolving_funcs[0])
		}
	case lib.EJS_CLASS_C_FUNCTION_DATA:
		for _, v := range boundData(p) { // an async generator's continuation, or Promise.all's function for one element
			if valTag(v) != lib.EJS_TAG_OBJECT {
				continue
			}
			if object(valPtr(v)).Fclass_id == lib.EJS_CLASS_ASYNC_GENERATOR {
				return valPtr(v)
			}
			if isResolver(v) {
				return settles(v)
			}
		}
	}
	return 0
}

// boundData is the values the C function object at p was created with.
func boundData(p uintptr) []JSValue {
	d := opaque(p)
	if d == 0 {
		return nil
	}
	r := (*lib.TJSCFunctionDataRecord)(ptr(d))
	return unsafe.Slice((*JSValue)(ptr(d+unsafe.Sizeof(*r))), int(r.Fdata_len))
}

// isResolver reports whether v is the resolve or reject function of a promise.
func isResolver(v JSValue) bool {
	if valTag(v) != lib.EJS_TAG_OBJECT {
		return false
	}
	id := object(valPtr(v)).Fclass_id
	return id == lib.EJS_CLASS_PROMISE_RESOLVE_FUNCTION || id == lib.EJS_CLASS_PROMISE_REJECT_FUNCTION
}

// awaiting lists the promises and async generators that wait for the one at p. engine: so does QuickJS itself, for a
// module that loads.
func awaiting(p uintptr) (by []uintptr, engine bool) {
	d := opaque(p)
	if d == 0 {
		return nil, false
	}
	if object(p).Fclass_id == lib.EJS_CLASS_ASYNC_GENERATOR { // its next() calls in progress
		head := &(*lib.TJSAsyncGeneratorData)(ptr(d)).Fqueue
		for e := head.Fnext; e != uintptr(unsafe.Pointer(head)); e = (*lib.Tlist_head)(ptr(e)).Fnext {
			by = append(by, valPtr((*lib.TJSAsyncGeneratorRequest)(ptr(e)).Fpromise))
		}
		return by, false
	}
	head := &(*lib.TJSPromiseData)(ptr(d)).Fpromise_reactions[0]
	for e := head.Fnext; e != uintptr(unsafe.Pointer(head)); e = (*lib.Tlist_head)(ptr(e)).Fnext {
		r := (*lib.TJSPromiseReactionData)(ptr(e))
		a, b := settles(r.Fresolving_funcs[0]), settles(r.Fhandler)
		if a != 0 {
			by = append(by, a)
		}
		if b != 0 {
			by = append(by, b)
		}
		engine = engine || a == 0 && b == 0
	}
	return by, engine
}

// wantedBy finds a call that waits, directly or through other promises, for the promise or async generator at p and
// that wasn't given up. A nil owner with ok is code outside any handler.
func (vm *VM) wantedBy(p uintptr) (o *owner, ok bool) {
	all := []uintptr{p}
	for i := 0; i < len(all); i++ {
		by, engine := awaiting(all[i])
		if engine {
			return nil, true
		}
		for _, q := range by {
			if from, known := vm.origins[q]; known && from.owner.cause() == nil {
				return from.owner, true
			}
			if !slices.Contains(all, q) {
				all = append(all, q)
			}
		}
	}
	return nil, false
}

// ---- running the jobs ----

// jobArgs is where a job's arguments start: after its header, aligned as C aligns a JSValue.
var jobArgs = func() uintptr {
	var j lib.TJSJobEntry
	var v JSValue
	align := unsafe.Alignof(v)
	if runtime.GOARCH == "arm" { // C aligns a 64-bit integer to 8 there, Go to 4
		align = 8
	}
	return (unsafe.Offsetof(j.Fargc) + 4 + align - 1) &^ (align - 1)
}()

// reactionArgs is the number of arguments of the two kinds of jobs looked into: a promise reaction (resolve, reject,
// handler, is it a rejection, the value) and an import() (resolve, reject, the importing file, the specifier, options).
const reactionArgs = 5

// runJobs runs the queued jobs, until none is left or JS is stopped.
func (vm *VM) runJobs() {
	for {
		for {
			ran, ok := vm.runJob()
			if !ok {
				return
			}
			if !ran {
				break
			}
		}
		if len(vm.stopped) == 0 || !vm.resumeWanted() {
			return
		}
	}
}

// runJob runs the first queued job, if any; ok is false when it threw (it was stopped).
func (vm *VM) runJob() (ran, ok bool) {
	head := &vm.runtime().Fjob_list
	e := head.Fnext
	if e == uintptr(unsafe.Pointer(head)) {
		return false, true
	}
	cur := vm.cur
	defer func() { vm.cur = cur }()
	job := (*lib.TJSJobEntry)(ptr(e))
	if job.Fargc != reactionArgs {
		return true, vm.execJob()
	}
	args := unsafe.Slice((*JSValue)(ptr(e+jobArgs)), reactionArgs)
	if valTag(args[3]) != lib.EJS_TAG_BOOL {
		return true, vm.runImport(e, args)
	}
	p := settles(args[0])
	if p == 0 {
		p = settles(args[2])
	}
	from, known := vm.origins[p]
	if !known { // the engine's own (a module's top level, say)
		if cur.cause() != nil {
			vm.cur = nil
		}
		return true, vm.execJob()
	}
	vm.cur = from.owner
	if from.owner.cause() != nil && runsCode(args[2]) {
		live, wanted := vm.wantedBy(p)
		if !wanted && vm.stop(p, e, args) {
			return true, true
		}
		if wanted {
			vm.cur = live
		}
	}
	vm.inApp(from.app, func() { ok = vm.execJob() })
	return true, ok
}

// runsCode reports whether a reaction's handler is the app's code, not just a promise (or Promise.all) passing its
// value on.
func runsCode(handler JSValue) bool {
	if valTag(handler) != lib.EJS_TAG_OBJECT || isResolver(handler) {
		return false
	}
	p := valPtr(handler)
	return object(p).Fclass_id != lib.EJS_CLASS_C_FUNCTION_DATA || !slices.ContainsFunc(boundData(p), isResolver)
}

func (vm *VM) execJob() bool {
	a := vm.a
	p := a.ctx.scratch(8)
	defer a.ctx.done(8)
	if lib.XJS_ExecutePendingJob(a.tls, a.rt, p) >= 0 {
		return true
	}
	vm.free_(C.JS_GetException(vm.ctx))
	return false
}

// takeJob takes the job at e off the queue; freeJob or requeueJob follows.
func takeJob(e uintptr) {
	l := (*lib.Tlist_head)(ptr(e))
	(*lib.Tlist_head)(ptr(l.Fprev)).Fnext = l.Fnext
	(*lib.Tlist_head)(ptr(l.Fnext)).Fprev = l.Fprev
}

// requeueJob puts the job at e first in the queue.
func (vm *VM) requeueJob(e uintptr) {
	head := &vm.runtime().Fjob_list
	h, l := uintptr(unsafe.Pointer(head)), (*lib.Tlist_head)(ptr(e))
	l.Fprev, l.Fnext = h, head.Fnext
	(*lib.Tlist_head)(ptr(head.Fnext)).Fprev = e
	head.Fnext = e
}

func (vm *VM) freeJob(e uintptr) {
	job := (*lib.TJSJobEntry)(ptr(e))
	for _, v := range unsafe.Slice((*JSValue)(ptr(e+jobArgs)), int(job.Fargc)) {
		vm.free_(v)
	}
	realm := job.Frealm
	lib.Xjs_free(vm.a.tls, vm.ctx.p, e)
	lib.XJS_FreeContext(vm.a.tls, realm)
}

// stoppedJob is a job of a call that was given up.
type stoppedJob struct {
	fn   uintptr // the C function that runs it
	args uintptr // its arguments, a JS array
}

// stop takes the job at e, which would settle the promise at p, off the queue. The job stays reachable from that
// promise and from those that wait for it, and goes when they do. False: p takes no property (it's frozen).
func (vm *VM) stop(p, e uintptr, args []JSValue) bool {
	kept := C.avm_new_array(vm.ctx)
	defer vm.free_(kept)
	for i, v := range args {
		C.avm_array_push(vm.ctx, kept, uint32(i), C.avm_dup(vm.ctx, v))
	}
	all := []uintptr{p}
	for i := 0; i < len(all); i++ {
		if !vm.keepWith(all[i], kept) && i == 0 {
			return false
		}
		by, _ := awaiting(all[i])
		for _, q := range by {
			if !slices.Contains(all, q) {
				all = append(all, q)
			}
		}
	}
	vm.stopped[p] = stoppedJob{(*lib.TJSJobEntry)(ptr(e)).Fjob_func, valPtr(kept)}
	takeJob(e)
	vm.freeJob(e)
	return true
}

// keepWith makes the object at p hold on to v.
func (vm *VM) keepWith(p uintptr, v JSValue) bool {
	obj := objectValue(p)
	list := C.avm_get_str(vm.ctx, obj, cStopped)
	if valTag(list) != lib.EJS_TAG_OBJECT {
		list = C.avm_new_array(vm.ctx)
		if lib.XJS_DefinePropertyValueStr(vm.a.tls, vm.ctx.p, obj, cStopped, C.avm_dup(vm.ctx, list), lib.MJS_PROP_CONFIGURABLE) <= 0 {
			vm.free_(C.JS_GetException(vm.ctx))
			vm.free_(list)
			return false
		}
	}
	C.avm_array_push(vm.ctx, list, uint32(C.avm_length(vm.ctx, list)), C.avm_dup(vm.ctx, v))
	vm.free_(list)
	return true
}

func objectValue(p uintptr) JSValue { return mkval(lib.EJS_TAG_OBJECT, uint64(p)) }

// minStopped is how many stopped jobs pile up before the engine collects those nobody can reach.
const minStopped = 256

// resumeWanted queues the stopped jobs that a live call waits for by now, and reports whether there were any.
func (vm *VM) resumeWanted() (any bool) {
	if len(vm.stopped) > max(vm.stoppedGC, minStopped) {
		C.JS_RunGC(vm.a)
		vm.stoppedGC = 2 * len(vm.stopped)
	}
	for p, job := range vm.stopped {
		if _, wanted := vm.wantedBy(p); !wanted {
			continue
		}
		delete(vm.stopped, p)
		kept := C.avm_dup(vm.ctx, objectValue(job.args))
		size := reactionArgs * jsValueSize
		argv := vm.ctx.scratch(size)
		args := unsafe.Slice((*JSValue)(ptr(argv)), reactionArgs)
		for i := range args {
			args[i] = C.avm_array_get(vm.ctx, kept, uint32(i))
			C.avm_array_push(vm.ctx, kept, uint32(i), C.avm_undefined()) // the promises keep the array
		}
		lib.XJS_EnqueueJob(vm.a.tls, vm.ctx.p, job.fn, reactionArgs, argv)
		for _, a := range args {
			vm.free_(a)
		}
		vm.ctx.done(size)
		vm.free_(kept)
		any = true
	}
	return any
}
