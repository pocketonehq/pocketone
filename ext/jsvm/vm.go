// Package jsvm is PocketOne's JS engine: one async QuickJS VM per app, with a generic reflection bridge to Go values.
//
// QuickJS here is pocketone.dev/quickjs, QuickJS translated to pure Go: no cgo (see capi.go).
//
// A VM runs one piece of JS at a time. Everything that touches it does so holding its turn (turn.go): Do waits for the
// turn and runs on the caller's goroutine. "On the loop", in this package's comments, means holding the turn.
package jsvm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
	"reflect"
	"sync/atomic"
	"time"

	"golang.org/x/text/collate"

	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
)

var (
	ErrBusy    = errors.New("asyncvm: too many queued tasks")
	ErrTimeout = errors.New("asyncvm: timed out waiting for JS")
	ErrClosed  = errors.New("asyncvm: closed")
)

type kind uint8

const (
	kindObj kind = iota + 1
	kindFn
	kindNative
)

type nativeFn func(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue

type entry struct {
	blocking bool         // it may wait: called without the turn (turn.go)
	check    func() error // nil, or run before a plain call: its error is thrown instead (tx.go)
	next     bool         // a hook event's next()
	v        reflect.Value
	bytes    int64
	kind     kind
	native   nativeFn
	ctor     func(args []reflect.Value) any // for `new X(...)` on Go factories
}

type VM struct {
	cfg  VMConfig
	a    *AVM
	ctx  *JSContext
	self uintptr // id in vmRegistry

	turn turn
	// loopID is the goroutine that holds the turn and runs JS, 0 for none.
	loopID  atomic.Uint64
	baseTLS *libc.TLS // the runtime's own, used outside any stack

	postMu  sync.Mutex
	posts   []func() // completions, timers, frees: run in order by runPosts
	posting bool     // a goroutine runs them (or is queued to)

	quit      chan struct{}
	closeOnce sync.Once // closes quit once, however many goroutines call Close
	done      chan struct{}
	closing   atomic.Bool // Close was called: the last stack to end tears the VM down
	forced    atomic.Bool // Close stopped waiting: calls still waiting unwind without running their JS

	// base is cancelled when the VM closes: every context the engine hands a Go function ends with it.
	base     context.Context
	stopBase context.CancelCauseFunc

	// only touched on the loop thread
	handles []entry
	// objects is the JS object of each Go pointer and map JS holds, not owned: avmGoFinalize removes it.
	objects map[identity]JSValue
	free    []uint32
	goBytes int64
	// the part of the app's memory limit this VM may fill, once it has workers or is one (budget.go)
	shared       *budget
	lease, floor int64

	top           *stack // the JS call running now
	stacks        int    // JS calls in progress, running or waiting
	waitingStacks int
	waitingOn     map[uint64]*stack // by goroutine: the innermost JS call waiting on it
	spareTLS      []*libc.TLS

	// stats, readable anywhere
	statGoBytes   atomic.Int64
	statHandles   atomic.Int64
	statTasks     atomic.Int64
	statPeakQueue atomic.Int64

	statWaiting    atomic.Int64
	statMaxWaiting atomic.Int64

	asyncInFlight int

	// loop only (collectIfFull): JS ran out of memory since the last collection; no collection before gcAfter
	outOfMemory bool
	gcAfter     time.Time
	goGCAt      int64        // see collectGo
	statGCs     atomic.Int64 // collections collectIfFull ran

	// see continuations.go
	app       *handlerApp            // the running handler's $app, nil for the app's own
	origins   map[uintptr]origin     // by promise or async generator
	stopped   map[uintptr]stoppedJob // by the promise they would settle
	stoppedGC int

	imports  *loading            // the ES module import in progress
	waitsFor map[uint64]*loading // by goroutine: the module its call waits for

	timers   map[int64]*jsTimer // setTimeout/setInterval, by id
	timerSeq int64

	settleSeq   uint64
	settles     map[uint64]chan settled
	settleTypes map[uint64]reflect.Type
	refs        map[*jsRef]struct{}
	held        map[uint64]JSValue // what Go holds as js.Value, by id: one left when the runtime is freed keeps all of it in memory
	heldID      uint64

	// cur is the call whose JS is running now (nil outside handlers); async Go calls started now belong to it.
	cur *owner

	Log func(args ...any)

	// HTTPClient is what $http.send uses (nil = http.DefaultClient).
	HTTPClient *http.Client
	// FileSystem is what Node's fs module reaches (nil = the whole disk).
	FileSystem js.FileSystem

	// Hider, when set, hides Go members from JS (an extension's js.Hider, e.g. the sandbox's).
	Hider js.Hider

	// see worker.go
	workers    sync.WaitGroup
	worker     *worker // when this is one's VM
	killed     atomic.Bool
	process    string // JSON for process, instead of the host's
	ports      map[*port]struct{}
	rejections []rejection     // nobody handles yet; nil unless they are tracked
	uncaught   func(err error) // what no JS catches

	watch         wasmWatch
	wasm          *wasmVM // nil until WebAssembly is used
	wasmInterpret bool    // run it without compiling (tests)
	// WasmCacheDir is the folder compiled WebAssembly is kept in (nil = it isn't kept).
	WasmCacheDir func() (string, error)
	// App is the app whose key-value store keeps localStorage (nil = there is none).
	App core.App
	// StorageDir is the folder of the web's file system, navigator.storage ("" = there is none).
	StorageDir string
	fileLocks  *fileLocks // shared with its workers
	locksOnce  sync.Once

	slow      chan struct{} // held by the slow calculation that runs (stdkdf.go)
	bigRead   chan struct{} // held by the async read of a file that runs, until JS has its result
	open      openFiles
	inUse     *appCounts // shared with its workers
	openOnce  sync.Once
	formData  *jsRef // turns a JS FormData into a formBody (stdform.go); nil until the app makes one
	origParse *jsRef // QuickJS's own JSON.parse, for a call with a reviver
	jsonBuf   []byte // JSON.stringify's buffer, kept between calls while small

	sliceProto JSValue               // prototype of Go slices: Array methods
	errProto   JSValue               // GoError.prototype
	collator   *collate.Collator     // for localeCompare, made at its first use
	objProto   JSValue               // prototype of Go objects (toJSON, toString, ...); constructors' prototypes inherit it
	mods       *moduleState          // require() and import resolution (set by bindNode)
	srcMaps    map[string]*sourceMap // TypeScript files by the name in stack traces
	parseOnly  bool                  // it only parses: importing a module never runs one (syntax.go)
	parseErr   error                 // what a TypeScript file it imported failed with, which JS can't carry

	// OnTask, when set, wraps every JS handler call (hooks, routes, cron, migrations): an error refuses the call.
	OnTask func() (done func(), err error)
}

// owner is one JS call a Go caller waits for (a request, a hook, a cron job) together with the async work it
// awaits. The caller cancels it when it stops waiting (AwaitLimit passed, the request abandoned): async Go calls the
// owner started are cancelled, and the code after its awaits no longer runs, unless another call
// waits for what it does (continuations.go). So the handler stops at its next await. A detached promise belongs to
// the call that started it and runs on after the call returns; only cancelling stops it.
type owner struct {
	mu    sync.Mutex
	state callState
	err   error // why it was given up
	// timers is how many timers the call has, a running callback's included.
	timers atomic.Int64
	// idle, when set, is closed once timers is 0 (endRequest waits for it). Used with the turn.
	idle chan struct{}
	// ends is what stops with the call (onEnd), and ended that it has.
	ends  []*func()
	ended bool
	// ctx is the call's context, made when a Go function first asks for one (ownerCtx); cancelled with the owner.
	ctx  context.Context
	stop context.CancelCauseFunc

	// The call's e.next() calls, async or not: while one runs, AwaitLimit stands still.
	nextRunning int
	nextCalled  bool
	nextStart   time.Time
	nextTotal   time.Duration
}

// callState is where a call is in its life. It starts out running and changes once, under owner.mu.
type callState uint8

const (
	// callRunning: its Go caller waits for it, or it is one that nobody gives up.
	callRunning callState = iota
	// callGivenUp: its Go caller stopped waiting. Its code stops at the next await, and starts no timer or e.next().
	callGivenUp
	// callAnswered: the request it served got its response. Its timers are dropped, since the response they would
	// write to is finished; its async Go calls still settle, as for any detached promise.
	callAnswered
)

// startNext and endNext bracket an e.next(). A call that was given up starts none: its caller is gone, so the rest of
// the hook's handlers would run for nobody, and the code after its next await wouldn't run at all.
func (o *owner) startNext() error {
	if o == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.state == callGivenUp {
		return fmt.Errorf("next(): this call was given up: %w", o.err)
	}
	if o.nextCalled = true; o.nextRunning == 0 {
		o.nextStart = time.Now()
	}
	o.nextRunning++
	return nil
}

func (o *owner) endNext() {
	if o == nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.nextRunning--; o.nextRunning == 0 {
		o.nextTotal += time.Since(o.nextStart)
	}
}

// live reports whether the call's timers may still fire. A nil owner (module scope, bootstrap) is always live.
func (o *owner) live() bool { return o.is(callRunning) }

func (o *owner) is(s callState) bool {
	if o == nil {
		return s == callRunning
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.state == s
}

// answered marks the call's request as answered, unless the call was given up.
func (o *owner) answered() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.state == callRunning {
		o.state = callAnswered
	}
}

// giveUp gives a running call up.
func (o *owner) giveUp(err error) { o.giveUpIf(err, func() bool { return true }) }

// giveUpIf gives a running call up if ok, which runs under o.mu: no e.next() starts between the two.
func (o *owner) giveUpIf(err error, ok func() bool) bool {
	if o == nil {
		return false
	}
	o.mu.Lock()
	if o.state != callRunning || !ok() {
		o.mu.Unlock()
		return false
	}
	o.state, o.err = callGivenUp, err
	stop := o.stop
	o.mu.Unlock()
	if stop != nil {
		stop(err) // Go functions running for the call stop too
	}
	return true
}

// giveUpLeft gives the call up because its client left, unless it called e.next().
func (o *owner) giveUpLeft(err error) bool {
	return o.giveUpIf(err, func() bool { return !o.nextCalled })
}

// giveUpAfter gives the call up if it has been awaiting since start for longer than limit, its time in e.next() aside.
// Otherwise it returns how long the call has left.
func (o *owner) giveUpAfter(limit time.Duration, start time.Time, err error) (left time.Duration, gaveUp bool) {
	gaveUp = o.giveUpIf(err, func() bool {
		inNext := o.nextTotal
		if o.nextRunning > 0 {
			inNext += time.Since(o.nextStart)
		}
		left = limit - (time.Since(start) - inNext)
		return left <= 0
	})
	return left, gaveUp
}

// ownerCtx is the context a Go function called for o gets: cancelled when o is given up, and when the VM closes
// for calls outside any handler (o nil). Not cancelled when o's request is answered: work it started runs on.
func (vm *VM) ownerCtx(o *owner) context.Context {
	if o == nil {
		return vm.base
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.ctx == nil {
		// not a child of vm.base: an owner that is never cancelled would stay in base's children for good
		o.ctx, o.stop = context.WithCancelCause(context.Background())
		if o.err != nil {
			o.stop(o.err)
		}
	}
	return o.ctx
}

// cause is why the call was given up, nil if it wasn't.
func (o *owner) cause() error {
	if o == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.err
}

// ErrAbandoned: the request a handler served ended (the client went away) before the handler settled.
var ErrAbandoned = errors.New("jsvm: request abandoned before the handler finished")

// awaitSettled waits, without the turn, for a call's promise: at most AwaitLimit (time in e.next() aside), and no
// longer than ctx (the request it serves; nil for none). Then it gives the call up, which stops the handler at its next
// await. A handler that called e.next() isn't given up when the client leaves: it wraps the request, and the
// code after its next() (a log line, a cleanup) runs however the request ended.
func (vm *VM) awaitSettled(ch chan settled, o *owner, ctx context.Context) settled {
	start := time.Now()
	t := time.NewTimer(vm.cfg.AwaitLimit)
	defer t.Stop()
	var gone <-chan struct{}
	if ctx != nil {
		gone = ctx.Done()
	}
	for {
		select {
		case s := <-ch:
			return s
		case <-t.C:
			err := fmt.Errorf("%w: the handler was still awaiting after %s (AwaitLimit)", ErrTimeout, vm.cfg.AwaitLimit)
			left, gaveUp := o.giveUpAfter(vm.cfg.AwaitLimit, start, err)
			if gaveUp {
				return settled{err: err}
			}
			t.Reset(max(left, 10*time.Millisecond))
		case <-gone:
			err := fmt.Errorf("%w: %v", ErrAbandoned, context.Cause(ctx))
			if o.giveUpLeft(err) {
				return settled{err: err}
			}
			gone = nil
		case <-vm.quit:
			o.giveUp(ErrClosed)
			return settled{err: ErrClosed}
		}
	}
}

type settled struct {
	ok  bool
	val any
	err error
}

// New starts a VM. setup runs with the turn before New returns.
func New(cfg VMConfig, setup func(vm *VM) error) (*VM, error) {
	cfg.defaults()
	if cfg.shared != nil && !cfg.shared.take(2*leaseStep) {
		return nil, errors.New("out of memory: no room for another worker")
	}
	vm := &VM{
		cfg:         cfg,
		quit:        make(chan struct{}),
		done:        make(chan struct{}),
		slow:        make(chan struct{}, 1),
		handles:     make([]entry, 1, 256), // handle 0 = none
		objects:     map[identity]JSValue{},
		settles:     map[uint64]chan settled{},
		settleTypes: map[uint64]reflect.Type{},
		refs:        map[*jsRef]struct{}{},
		held:        map[uint64]JSValue{},
		timers:      map[int64]*jsTimer{},
		waitingOn:   map[uint64]*stack{},
		waitsFor:    map[uint64]*loading{},
		ports:       map[*port]struct{}{},
		inUse:       &appCounts{},
		bigRead:     make(chan struct{}, 1),
		Log:         func(args ...any) { fmt.Println(args...) },
	}
	vm.base, vm.stopBase = context.WithCancelCause(context.Background())
	vm.uncaught = func(err error) { vm.Log("uncaught error: " + err.Error()) }
	vm.self = registerVM(vm)
	<-vm.turn.queue(last).ready
	vm.a = C.avm_new(vm.self, uint64(cfg.MemoryLimit), uint64(cfg.StackSize))
	vm.ctx, vm.baseTLS = vm.a.ctx, vm.a.tls
	if vm.shared = cfg.shared; vm.shared != nil {
		vm.lease = 2 * leaseStep
		vm.leaseMemory()
	}
	vm.checkLayout()
	vm.begin(0)
	vm.hookContinuations()
	err := vm.installPrelude()
	if err == nil && setup != nil {
		err = vm.guard(func() error { return setup(vm) })
	}
	vm.top.broken = err != nil
	vm.end()
	if err != nil {
		vm.Close()
		return nil, err
	}
	return vm, nil
}

// teardown frees the runtime, once no JS call is in progress (with the turn).
func (vm *VM) teardown() {
	if vm.a == nil {
		return
	}
	vm.clearTimers(func(*jsTimer) bool { return true })
	for p := range vm.ports {
		p.close()
		p.leave(vm)
	}
	for _, r := range vm.rejections {
		vm.free_(r.promise)
		vm.free_(r.reason)
	}
	vm.rejections = nil
	vm.free_(vm.sliceProto)
	vm.free_(vm.objProto)
	vm.free_(vm.errProto)
	for r := range vm.refs {
		vm.free_(r.v)
	}
	vm.refs = nil
	for _, v := range vm.held { // Go hasn't collected these yet
		vm.free_(v)
	}
	vm.held = nil
	for _, o := range vm.origins {
		vm.release(o.app)
	}
	vm.origins, vm.stopped = nil, nil // the finalizers below find nothing left to free
	if vm.wasm != nil {
		for _, v := range vm.wasm.refs {
			vm.free_(v)
		}
		vm.wasm.refs = nil
	}
	C.JS_RunGC(vm.a)
	C.avm_free(vm.a)
	vm.a = nil
	if vm.shared != nil {
		vm.shared.give(vm.lease)
	}
	if vm.wasm != nil {
		for _, m := range vm.wasm.small {
			_ = m.Close(context.Background())
		}
		_ = vm.wasm.rt.Close(context.Background())
	}
	for _, tls := range vm.spareTLS {
		tls.Close()
	}
	vm.spareTLS = nil
	unregisterVM(vm.self)
	close(vm.done)
}

// closeWait is how long Close waits for JS calls in progress.
const closeWait = 5 * time.Second

// Close stops the VM: no new call starts, and calls in progress get closeWait to finish. One still waiting after that
// (a realtime connection under a middleware) unwinds when its Go call returns, without running any more JS.
func (vm *VM) Close() {
	vm.closeOnce.Do(func() {
		vm.stopBase(ErrClosed)
		vm.closing.Store(true)
		close(vm.quit)
		go func() {
			defer extkit.Recover(nil, "jsvm: close")
			<-vm.turn.queue(first).ready
			if vm.stacks == 0 {
				vm.teardown()
			}
			vm.turn.release()
		}()
	})
	t := time.NewTimer(closeWait)
	defer t.Stop()
	select {
	case <-vm.done:
	case <-t.C:
		vm.forced.Store(true)
		return
	}
	vm.waitWorkers(t.C)
}

// guard runs f with a fresh CPU budget and turns panics into errors.
func (vm *VM) guard(f func() error) (err error) {
	prev, prevWall := vm.a.cpu, vm.a.wall
	now := C.avm_now_ns()
	vm.a.cpu = now + int64(vm.cfg.TaskBudget)
	if prevWall == 0 {
		vm.a.wall = now + int64(vm.cfg.TaskWall)
	}
	defer func() {
		vm.a.cpu, vm.a.wall = prev, prevWall
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return f()
}

// onLoop reports whether the caller is the goroutine that holds the turn.
func (vm *VM) onLoop() bool {
	on, _ := vm.whereAmI()
	return on
}

// whereAmI is onLoop plus the caller's goroutine id, 0 if it wasn't needed.
func (vm *VM) whereAmI() (onLoop bool, goid uint64) {
	id := vm.loopID.Load()
	if id == 0 {
		return false, 0
	}
	goid = curGoroutineID()
	return goid == id, goid
}

// Do runs f with the turn, on the caller's goroutine, waiting for the turn if it must. A caller that holds the turn
// already (re-entrant) runs f inline. ErrTimeout: the wait for the turn plus f's run (time in e.next() aside) passed
// WaitTimeout; f was stopped, or never started.
func (vm *VM) Do(f func()) error {
	on, goid := vm.whereAmI()
	return vm.do(on, goid, f)
}

// do is Do for a caller that knows whereAmI.
func (vm *VM) do(onLoop bool, goid uint64, f func()) error {
	if onLoop {
		f()
		return nil
	}
	if vm.closing.Load() {
		return ErrClosed
	}
	start := time.Now()
	k := vm.turn.queue(last)
	select {
	case <-k.ready:
	default:
		q := vm.turn.waiting()
		if int64(q) > vm.statPeakQueue.Load() {
			vm.statPeakQueue.Store(int64(q))
		}
		if q > vm.cfg.QueueSize {
			vm.turn.drop(k)
			return ErrBusy
		}
		t := time.NewTimer(vm.cfg.WaitTimeout)
		defer t.Stop()
		select {
		case <-k.ready:
		case <-t.C:
			vm.turn.drop(k)
			return ErrTimeout
		case <-vm.quit:
			vm.turn.drop(k)
			return ErrClosed
		}
	}
	if vm.closing.Load() {
		vm.turn.release()
		return ErrClosed
	}
	if !vm.runStack(k, goid, f, max(vm.cfg.WaitTimeout-time.Since(start), 1)) {
		return ErrTimeout
	}
	return nil
}

// post queues f to run with the turn. It never waits: finalizers and Go timers call it.
func (vm *VM) post(f func()) {
	vm.postMu.Lock()
	defer vm.postMu.Unlock()
	if vm.closing.Load() {
		return
	}
	vm.posts = append(vm.posts, f)
	vm.kick(first)
}

// waitSettled waits for a settle channel from inside a JS call, giving the turn up meanwhile.
func (vm *VM) waitSettled(ch chan settled) settled {
	vm.runJobs()
	select {
	case s := <-ch:
		return s
	default:
	}
	ran := vm.a.runClock(false)
	st := vm.leave()
	defer func() {
		vm.back(st)
		vm.a.runClock(ran)
	}()
	timer := time.NewTimer(vm.cfg.WaitTimeout)
	defer timer.Stop()
	select {
	case s := <-ch:
		return s
	case <-timer.C:
		return settled{err: ErrTimeout}
	case <-vm.quit: // what would settle it no longer runs
		return settled{err: ErrClosed}
	}
}

// ---- handles ----

// room makes sure JS may hold n more bytes of Go objects.
func (vm *VM) room(n int64) error {
	vm.collectGo(n)
	if !vm.holds(n) {
		vm.outOfMemory = true // unreachable JS objects may hold the Go objects: collect after this task
		return fmt.Errorf("out of memory: Go objects held by JS would exceed %d bytes", vm.cfg.MemoryLimit)
	}
	return nil
}

func (vm *VM) newHandle(e entry) (uint32, error) {
	if err := vm.room(e.bytes); err != nil {
		return 0, err
	}
	var h uint32
	if n := len(vm.free); n > 0 {
		h = vm.free[n-1]
		vm.free = vm.free[:n-1]
		vm.handles[h] = e
	} else {
		h = uint32(len(vm.handles))
		vm.handles = append(vm.handles, e)
	}
	vm.charge(e.bytes)
	vm.statHandles.Add(1)
	return h, nil
}

// resize charges what JS's handle v keeps in memory now.
func (vm *VM) resize(v JSValue, s Sizer) {
	e := &vm.handles[C.avm_handle_of(vm.a, v)]
	n := handleBase + s.JSSize()
	vm.charge(n - e.bytes)
	e.bytes = n
}

func (vm *VM) charge(n int64) {
	vm.goBytes += n
	vm.statGoBytes.Store(vm.goBytes)
	C.JS_SetMemoryLimit(vm.a, uint64(vm.jsLimit()))
}

// raiseMemoryLimit lifts the memory limit to n (when higher) while a migration loads and runs; the func it returns
// puts the old limit back.
func (vm *VM) raiseMemoryLimit(n int64) (restore func()) {
	var old int64
	_ = vm.Do(func() {
		old = vm.cfg.MemoryLimit
		if n > old {
			vm.cfg.MemoryLimit = n
			if vm.shared != nil {
				vm.shared.give(n - old)
			}
			C.JS_SetMemoryLimit(vm.a, uint64(vm.jsLimit()))
		}
	})
	return func() {
		_ = vm.Do(func() {
			if vm.shared != nil {
				vm.shared.give(old - vm.cfg.MemoryLimit)
			}
			vm.cfg.MemoryLimit = old
			C.JS_SetMemoryLimit(vm.a, uint64(vm.jsLimit()))
		})
	}
}

// jsLimit is the QuickJS heap cap: the memory limit less what Go objects held by JS are charged.
func (vm *VM) jsLimit() int64 {
	limit := vm.cfg.MemoryLimit - vm.goBytes
	if vm.shared != nil {
		limit = vm.lease - vm.goBytes
	}
	if limit < 1<<20 {
		limit = 1 << 20
	}
	return limit
}

// avmGoFinalize releases handle h when QuickJS frees its object, or couldn't make it.
func avmGoFinalize(id uintptr, h uint32) {
	vm := lookupVM(id)
	if vm == nil {
		return
	}
	e := vm.handles[h]
	vm.handles[h] = entry{}
	if e.kind == kindObj {
		if id, ok := identityOf(e.v); ok {
			delete(vm.objects, id)
		}
	}
	vm.free = append(vm.free, uint32(h))
	vm.statHandles.Add(-1)
	if e.bytes != 0 {
		vm.charge(-e.bytes)
	}
	if e.kind == kindObj && (e.v.Type() == wasmInstType || e.v.Type() == wasmModuleType) {
		e.v.Interface().(interface{ jsFreed() }).jsFreed()
	}
}

var wasmInstType, wasmModuleType = reflect.TypeFor[*wasmInst](), reflect.TypeFor[*wasmModule]()

func vmOf(ctx *JSContext) *VM { return lookupVM(ctx.a.id) }

// ---- small helpers ----

func (vm *VM) free_(v JSValue) { C.JS_FreeValue(vm.ctx, v) }

func (vm *VM) str(s string) JSValue { return C.JS_NewStringLen(vm.ctx, s) }

func (vm *VM) goString(v JSValue) string { return C.goString(vm.ctx, v) }

func (vm *VM) throw(err error) JSValue {
	if vm.unwinding() {
		return C.throwUncatchable(vm.ctx, ErrClosed.Error())
	}
	// What this VM's JS threw through Go code (a transaction, a hook) is thrown again as it was.
	if t, ok := err.(interface{ thrownIn(*VM) (JSValue, bool) }); ok {
		if v, ok := t.thrownIn(vm); ok {
			return C.JS_Throw(vm.ctx, v)
		}
	}
	// A Go error stays reachable from JS as e.value, and comes back to Go unchanged if rethrown.
	std, plain := err.(stdError)
	if plain {
		err = std.error
	}
	msg := err.Error()
	ex := C.JS_NewError(vm.ctx)
	if !plain && C.avm_tag(vm.errProto) == C.JS_TAG_OBJECT {
		C.avm_set_proto(vm.ctx, ex, vm.errProto)
	}
	ms := vm.str(msg)
	cs := C.CString("message")
	C.JS_SetPropertyStr(vm.ctx, ex, cs, ms)
	if gv, e2 := vm.toJS(reflect.ValueOf(err)); e2 == nil {
		cv := C.CString("value")
		C.JS_SetPropertyStr(vm.ctx, ex, cv, gv)
		C.free(cv)
	}
	C.free(cs)
	return C.JS_Throw(vm.ctx, ex)
}

// exception takes the pending JS exception as a Go error.
func (vm *VM) exception() (err error) {
	defer func() { vm.noteOutOfMemory(err) }() // last: once what JS threw is freed
	ex := C.JS_GetException(vm.ctx)
	defer vm.free_(ex)
	// Reading a stack overflow's message calls JS functions: leave them room.
	rt := vm.runtime()
	defer func(n lib.Tuintptr_t) { rt.Fstack_size = n }(rt.Fstack_size)
	rt.Fstack_size += 100
	// Reading an out-of-memory error (its message, stack) allocates: give it 1 MiB above the cap while we do.
	C.JS_SetMemoryLimit(vm.a, uint64(vm.jsLimit()+1<<20))
	defer C.JS_SetMemoryLimit(vm.a, uint64(vm.jsLimit()))
	if C.avm_tag(ex) == C.JS_TAG_OBJECT {
		if h := C.avm_handle_of(vm.a, ex); h != 0 {
			if err, ok := vm.handles[h].v.Interface().(error); ok {
				return &thrownGoError{error: err, js: vm.keep(ex)}
			}
		}
		cv := C.CString("value")
		val := C.JS_GetPropertyStr(vm.ctx, ex, cv)
		C.free(cv)
		if h := C.avm_handle_of(vm.a, val); h != 0 {
			if err, ok := vm.handles[h].v.Interface().(error); ok {
				vm.free_(val)
				return err
			}
		}
		vm.free_(val)
		cs := C.CString("stack")
		stack := C.JS_GetPropertyStr(vm.ctx, ex, cs)
		C.free(cs)
		defer vm.free_(stack)
		msg := vm.goString(ex)
		cm := C.CString("message")
		mv := C.JS_GetPropertyStr(vm.ctx, ex, cm)
		C.free(cm)
		short := ""
		if C.avm_tag(mv) == C.JS_TAG_STRING {
			short = vm.goString(mv)
		} else if C.avm_is_exception(mv) != 0 && !C.JS_HasException(vm.ctx) {
			// QuickJS stores JS_EXCEPTION as the message when it couldn't allocate the message string (out of memory)
			short = "out of memory"
			if msg == "" {
				msg = "InternalError: out of memory"
			}
		}
		vm.free_(mv)
		var thrown any
		if tv, err := vm.fromJS(ex, nil); err == nil && tv.IsValid() {
			thrown = tv.Interface()
		}
		if C.avm_tag(stack) == C.JS_TAG_STRING {
			return &JSError{Message: msg, Stack: vm.remapStack(vm.goString(stack)), Value: thrown, Msg: short, js: vm.keepError(ex, msg)}
		}
		return &JSError{Message: msg, Value: thrown, Msg: short, js: vm.keepError(ex, msg)}
	}
	if C.avm_tag(ex) == C.JS_TAG_NULL {
		// QuickJS throws null when it can't even allocate the error object
		return &JSError{Message: "InternalError: out of memory"}
	}
	return &JSError{Message: vm.goString(ex), js: vm.keep(ex)}
}

// keep holds what JS threw, for throw to throw it again.
func (vm *VM) keep(ex JSValue) *jsValue { return vm.value(C.avm_dup(vm.ctx, ex)).(*jsValue) }

// keepError is keep, but nil for the errors that stop JS: Go code that gets one passes on an error JS can catch.
func (vm *VM) keepError(ex JSValue, msg string) *jsValue {
	if strings.HasPrefix(msg, "InternalError: ") {
		return nil
	}
	return vm.keep(ex)
}

// thrownGoError is a Go error JS threw itself (throw new BadRequestError("...")), rather than one a Go call failed
// with: caught again in JS, it is that same value.
type thrownGoError struct {
	error
	js *jsValue
}

func (e *thrownGoError) Unwrap() error { return e.error }

func (e *thrownGoError) thrownIn(vm *VM) (JSValue, bool) { return e.js.in(vm) }

func (e *JSError) thrownIn(vm *VM) (JSValue, bool) { return e.js.in(vm) }

// in is v for JS of vm, which owns the result; ok is false when v is nil or another VM's.
func (v *jsValue) in(vm *VM) (JSValue, bool) {
	if v == nil || v.vm != vm {
		return C.avm_undefined(), false
	}
	return C.avm_dup(vm.ctx, v.v), true
}

// JSError is a JS exception as a Go error.
type JSError struct {
	Message, Stack string
	// Msg is an Error's message property, or Message for other thrown values.
	Msg string
	// Value is what JS threw, exported (an object's own enumerable properties as a map).
	Value any

	js *jsValue // what JS threw, nil for an error that stopped it
}

// Error is the message, then where it was thrown (the top stack frame's file:line:col), like goja's exceptions.
func (e *JSError) Error() string {
	if at := topFrame(e.Stack); at != "" {
		return e.Message + " at " + at
	}
	return e.Message
}

// topFrame is the location of a stack's first frame: "pb_hooks/main.pb.js:4:9" from "    at <anonymous> (...)".
func topFrame(stack string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(stack), "\n")
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "at "))
	if i := strings.LastIndex(line, "("); i >= 0 && strings.HasSuffix(line, ")") {
		line = line[i+1 : len(line)-1]
	}
	if line == "" || line == "native" || !strings.Contains(line, ":") {
		return ""
	}
	return line
}

// ThrownValue implements extkit/js's Thrown.
func (e *JSError) ThrownValue() any { return e.Value }

// JSMessage implements extkit/js's Message.
func (e *JSError) JSMessage() string {
	if e.Msg != "" {
		return e.Msg
	}
	return e.Message
}

// Eval runs a script in the global scope (on the loop) and returns its exception, if any.
func (vm *VM) Eval(code, file string) error {
	var err error
	derr := vm.Do(func() {
		err = vm.evalHere(code, file)
	})
	if derr != nil {
		return derr
	}
	return err
}

func (vm *VM) evalHere(code, file string) error { return vm.evalWith(C.avm_eval, code, file) }

// evalHook is evalHere for a hook file: strict, as PocketBase's engine runs handlers, unless Settings.Strict is false.
func (vm *VM) evalHook(code, file string, strict bool) error {
	if !strict {
		return vm.evalHere(code, file)
	}
	return vm.evalWith(C.avm_eval_strict, code, file)
}

func (vm *VM) evalWith(eval func(ctx *JSContext, code uintptr, n uint64, file uintptr) JSValue, code, file string) error {
	cc := C.CString(code)
	cf := C.CString(file)
	defer C.free(cc)
	defer C.free(cf)
	r := eval(vm.ctx, cc, uint64(len(code)), cf)
	if C.avm_is_exception(r) != 0 {
		return vm.exception()
	}
	vm.free_(r)
	vm.runJobs()
	return nil
}

func (vm *VM) setGlobal(name string, v JSValue) {
	g := C.JS_GetGlobalObject(vm.ctx)
	cs := C.CString(name)
	C.JS_SetPropertyStr(vm.ctx, g, cs, v)
	C.free(cs)
	vm.free_(g)
}

// Set exposes a Go value as a global (on the loop).
func (vm *VM) Set(name string, v any) error {
	var err error
	derr := vm.Do(func() {
		var jv JSValue
		jv, err = vm.toJS(reflect.ValueOf(v))
		if err == nil {
			vm.setGlobal(name, jv)
		}
	})
	if derr != nil {
		return derr
	}
	return err
}

// SetNative exposes a raw native function as a global.
func (vm *VM) setNative(name string, fn nativeFn) {
	h, _ := vm.newHandle(entry{kind: kindNative, native: fn})
	vm.setGlobal(name, C.avm_new_func(vm.a, uint32(h), 0))
}

// Stats is a snapshot readable from any goroutine.
type Stats struct {
	JSBytes, GoBytes, Handles, Tasks, PeakQueue int64
}

func (vm *VM) Stats() Stats {
	s := Stats{GoBytes: vm.statGoBytes.Load(), Handles: vm.statHandles.Load(), Tasks: vm.statTasks.Load(), PeakQueue: vm.statPeakQueue.Load()}
	var js int64
	if vm.Do(func() { js = int64(C.avm_mem_used(vm.a)) }) == nil { // on a timeout the loop may still write js
		s.JSBytes = js
	}
	return s
}

// GC frees what Go and JS no longer use: a Go collection (dropped js.Value wrappers post their frees to the loop),
// the frees posted so far, then QuickJS's cycle collector. Finalizers run on their own goroutine, so a free may land
// after GC returns; call it again to catch those. For tests and diagnostics; the engine collects on its own.
func (vm *VM) GC() {
	runtime.GC()
	_ = vm.Do(func() {
		o := vm.cur
		for {
			vm.postMu.Lock()
			fs := vm.posts
			vm.posts = nil
			vm.postMu.Unlock()
			if len(fs) == 0 {
				break
			}
			for _, f := range fs {
				vm.cur = nil
				f()
				vm.runJobs()
			}
		}
		vm.cur = o
		C.JS_RunGC(vm.a)
	})
}

// Interrupts is how many times the interrupt handler stopped JS.
func (vm *VM) Interrupts() int64 {
	var n int64
	if vm.Do(func() { n = int64(vm.a.interrupts) }) != nil { // on a timeout the loop may still write n
		return 0
	}
	return n
}

// Result is a JS value exported to Go, as RunString returns it.
type Result struct{ v any }

// Export is the value converted to Go (int64 for integers, as goja does).
func (r Result) Export() any { return r.v }

func (r Result) String() string { return fmt.Sprint(r.v) }

// RunString evaluates code in the global scope and returns its completion value, exported.
func (vm *VM) RunString(code string) (Result, error) {
	var res Result
	var err error
	derr := vm.Do(func() {
		cc := C.CString(code)
		cf := C.CString("<eval>")
		defer C.free(cc)
		defer C.free(cf)
		r := C.avm_eval(vm.ctx, cc, uint64(len(code)), cf)
		if C.avm_is_exception(r) != 0 {
			err = vm.exception()
			return
		}
		vm.runJobs()
		gv, e := vm.fromJS(r, nil)
		vm.free_(r)
		if e != nil {
			err = e
			return
		}
		if gv.IsValid() {
			res.v = gv.Interface()
		}
	})
	if derr != nil { // on a timeout the loop may still be writing res and err: read neither
		return Result{}, derr
	}
	return res, err
}
