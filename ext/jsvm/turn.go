package jsvm

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"pocketone.dev/ext/extkit"
	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
)

// Who runs JS, and when.
//
// A VM runs one piece of JS at a time: whoever holds its turn. JS runs on the goroutine that asked for it, on a JS
// stack of its own. When JS calls a Go function that may wait (a hook's e.next(), the database, $http), the goroutine
// gives the turn up for the call and takes it back after. So waiting JS never holds up other JS, in whatever order the
// waits end, and Go code may call back into JS from any goroutine, however deep: nothing it needs is held.

// ErrTooManyWaiting: the JS calls already waiting (inside e.next(), a query, $http.send) take up the memory limit.
var ErrTooManyWaiting = errors.New("out of memory: too many JS calls are waiting")

// stackBytes is what one waiting JS call is charged against MemoryLimit: how much its goroutine's stack grows for JS,
// plus its JS stack (about 18 KB measured for a middleware around a realtime connection). A call that waits deeper
// than waitSlots into its JS is charged slotBytes for each further stack slot (about one per JS call frame).
const (
	stackBytes = 24 << 10
	waitSlots  = 4
	slotBytes  = 8 << 10
)

// nestSlots is what a waiting call takes from StackSize for the Go code between it and the JS that code calls, on top
// of its own slots: a hook that saves a record of its own collection stops after some 500 levels.
const nestSlots = 6

// stack is one JS call in progress, from Go's call into JS until its return.
type stack struct {
	tls  *libc.TLS // QuickJS's stack: the memory its translated C code uses for locals
	goid uint64    // the goroutine it runs on
	// what the VM's fields hold while this stack runs, kept here while it waits
	owner  *owner
	frame  uintptr // the runtime's innermost JS stack frame
	limits limits
	app    JSValue // $app as this call sees it, when swapped
	// rootApp is $app outside any handler; set while a handler of this stack has its own (swaps > 0)
	rootApp JSValue
	swaps   int
	appOf   *handlerApp // whose $app it is
	// posts: this stack runs the queued posts (runPosts), until it waits
	posts bool
	// broken: a Go panic went through it, so its memory isn't reused
	broken bool

	// below is the stack that waits on the same goroutine for the Go code that called this one, and outer the slots
	// those below take. They all grow one Go stack, and Go kills the process when that passes 1 GB, so together they
	// get one StackSize.
	below   *stack
	outer   int
	slots   int   // in use while it waits
	nested  int   // how deep in an object or array fromJS is
	charged int64 // against MemoryLimit while it waits
}

// limits are the clocks that stop the running JS (monotonic ns, 0 for none).
type limits struct {
	cpu int64 // TaskBudget: JS time, Go calls excluded (runClock)
	// stopped is when the cpu clock was stopped, 0 while it runs
	stopped int64
	wall    int64 // TaskWall: Go calls included, but not e.next()
	caller  int64 // WaitTimeout: when the Go caller gives up; the same time as wall
}

// runClock makes the cpu clock run or stand still, and returns whether it ran before. Code that stops it for a while puts
// it back to what it was, so a wait inside another one counts once.
func (l *limits) runClock(run bool) (ran bool) {
	ran = l.stopped == 0
	if run == ran {
		return ran
	}
	now := C.avm_now_ns()
	if !run {
		l.stopped = max(now, 1)
		return ran
	}
	if l.cpu != 0 {
		l.cpu += now - l.stopped
	}
	l.stopped = 0
	return ran
}

// passed reports whether one of them is over.
func (l *limits) passed(now int64) bool { return l.cpu != 0 && now > l.cpu || l.wallPassed(now) }

// wallPassed is passed for the limits that Go calls count toward.
func (l *limits) wallPassed(now int64) bool {
	return l.wall != 0 && now > l.wall || l.caller != 0 && now > l.caller
}

// ticket is a place in the queue for the turn.
type ticket struct {
	ready   chan struct{} // closed when the turn is this ticket's
	granted bool
}

// turn is a mutex with a queue: first come, first served, with those that go on with work under way before new work.
type turn struct {
	mu          sync.Mutex
	held        bool
	front, back []*ticket
}

type place uint8

const (
	last  place = iota // new work
	first              // work under way: behind the others of its kind
	next               // before everything
)

var closedChan = func() chan struct{} { c := make(chan struct{}); close(c); return c }()

func (t *turn) queue(p place) *ticket {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.held {
		t.held = true
		return &ticket{ready: closedChan, granted: true}
	}
	k := &ticket{ready: make(chan struct{})}
	switch p {
	case last:
		t.back = append(t.back, k)
	case first:
		t.front = append(t.front, k)
	default:
		t.front = append([]*ticket{k}, t.front...)
	}
	return k
}

func (t *turn) release() {
	t.mu.Lock()
	defer t.mu.Unlock()
	q := &t.front
	if len(*q) == 0 {
		q = &t.back
	}
	if len(*q) == 0 {
		t.held = false
		return
	}
	k := (*q)[0]
	(*q)[0] = nil
	*q = (*q)[1:]
	k.granted = true
	close(k.ready)
}

// drop leaves the queue; a ticket whose turn came meanwhile gives it back.
func (t *turn) drop(k *ticket) {
	t.mu.Lock()
	if !k.granted {
		for i, x := range t.back {
			if x == k {
				t.back = append(t.back[:i:i], t.back[i+1:]...)
				break
			}
		}
		t.mu.Unlock()
		return
	}
	t.mu.Unlock()
	t.release()
}

// waiting is how many new calls are queued.
func (t *turn) waiting() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.back)
}

// begin starts a JS stack on the current goroutine (goid, 0 if not looked up yet), which holds the turn.
func (vm *VM) begin(goid uint64) *stack {
	if goid == 0 {
		goid = curGoroutineID() // slow (it walks the Go stack), so once per stack
	}
	s := &stack{goid: goid, below: vm.waitingOn[goid]}
	if b := s.below; b != nil {
		s.outer = b.outer + b.slots + nestSlots
	}
	if n := len(vm.spareTLS); n > 0 {
		s.tls = vm.spareTLS[n-1]
		vm.spareTLS = vm.spareTLS[:n-1]
	} else {
		s.tls = libc.NewTLS()
	}
	vm.stacks++
	vm.mount(s)
	return s
}

// mount makes s the running stack.
func (vm *VM) mount(s *stack) {
	vm.loopID.Store(s.goid)
	vm.top = s
	vm.a.tls, vm.ctx.tls = s.tls, s.tls
	rt := vm.runtime()
	rt.Fcurrent_stack_frame = s.frame
	rt.Fstack_size = lib.Tuintptr_t(max(vm.cfg.StackSize-s.outer, 1))
	vm.cur, vm.app, vm.a.limits = s.owner, s.appOf, s.limits
}

func (vm *VM) runtime() *lib.TJSRuntime { return (*lib.TJSRuntime)(ptr(vm.a.rt)) }

// end finishes the running stack and gives the turn up.
func (vm *VM) end() {
	s := vm.top
	vm.runtime().Fcurrent_stack_frame = 0
	if !s.broken && len(vm.spareTLS) < 8 {
		vm.spareTLS = append(vm.spareTLS, s.tls)
	} else {
		if vm.a.tls == s.tls { // teardown and the memory limit need one at any time
			vm.a.tls, vm.ctx.tls = vm.baseTLS, vm.baseTLS
		}
		s.tls.Close()
	}
	vm.unmount()
	vm.stacks--
	if vm.stacks == 0 && vm.closing.Load() {
		vm.teardown()
	}
	vm.turn.release()
}

func (vm *VM) unmount() {
	vm.a.tls, vm.ctx.tls = vm.baseTLS, vm.baseTLS
	vm.top, vm.cur, vm.app, vm.a.limits = nil, nil, nil, limits{}
	vm.loopID.Store(0)
}

// leave gives the turn up while the running stack waits; back takes it again.
func (vm *VM) leave() *stack {
	s := vm.top
	if s.swaps > 0 { // other JS sees its own $app
		s.app = vm.swapApp(C.avm_dup(vm.ctx, s.rootApp))
	}
	if s.posts { // the posts behind this one run meanwhile
		s.posts = false
		vm.postMu.Lock()
		vm.posting = false
		vm.kick(first)
		vm.postMu.Unlock()
	}
	if lib.XJS_IsJobPending(s.tls, vm.a.rt) != 0 { // so do the continuations this call queued, as its own
		o, k := vm.cur, vm.turn.queue(next)
		go func() {
			defer extkit.Recover(nil, "jsvm: jobs")
			vm.runStack(k, 0, func() { vm.cur = o }, 0)
		}()
	}
	rt := vm.runtime()
	s.owner, s.appOf, s.limits, s.frame = vm.cur, vm.app, vm.a.limits, rt.Fcurrent_stack_frame
	rt.Fcurrent_stack_frame = 0
	s.slots, s.charged = s.tls.StackSlots(), vm.waitCost()
	vm.waitingOn[s.goid] = s
	vm.charge(s.charged)
	vm.waitingStacks++
	vm.statWaiting.Store(int64(vm.waitingStacks))
	vm.statMaxWaiting.Store(max(vm.statMaxWaiting.Load(), int64(vm.waitingStacks)))
	vm.unmount()
	vm.turn.release()
	return s
}

func (vm *VM) back(s *stack) {
	<-vm.turn.queue(first).ready
	vm.mount(s)
	vm.waitingStacks--
	vm.statWaiting.Store(int64(vm.waitingStacks))
	vm.charge(-s.charged)
	if s.below != nil {
		vm.waitingOn[s.goid] = s.below
	} else {
		delete(vm.waitingOn, s.goid)
	}
	if s.swaps > 0 {
		vm.free_(vm.swapApp(s.app))
		s.app = C.avm_undefined()
	}
	if vm.unwinding() {
		C.avm_set_interrupt(vm.a, 1) // stops JS that Go code runs on the way out; throw stops the call itself
	}
}

// waitCost is what the running stack is charged against MemoryLimit when it waits now.
func (vm *VM) waitCost() int64 {
	return stackBytes + slotBytes*int64(max(vm.top.tls.StackSlots()-waitSlots, 0))
}

// unwinding reports that Close gave up on the calls still waiting: they end without running their JS.
func (vm *VM) unwinding() bool { return vm.closing.Load() && vm.forced.Load() }

// swapApp sets the global $app (taking v) and returns the one it replaces.
func (vm *VM) swapApp(v JSValue) JSValue {
	g := C.JS_GetGlobalObject(vm.ctx)
	old := C.avm_get_str(vm.ctx, g, cApp)
	C.JS_SetPropertyStr(vm.ctx, g, cApp, v)
	vm.free_(g)
	return old
}

// currentApp is the global $app, for the caller to free.
func (vm *VM) currentApp() JSValue {
	g := C.JS_GetGlobalObject(vm.ctx)
	defer vm.free_(g)
	return C.avm_get_str(vm.ctx, g, cApp)
}

var cApp = mustCString("$app")

// withApp runs f, a handler, with $app set to v (app's JS value, which it takes), as do the continuations f leaves behind until
// the returned handlerApp is over.
func (vm *VM) withApp(app core.App, v JSValue, f func()) *handlerApp {
	a := &handlerApp{v: v, app: app, refs: 1}
	defer vm.release(a)
	vm.inApp(a, f)
	return a
}

// aside runs a Go call that may wait, without the turn. isNext: it is a hook event's next(), whose time (a realtime
// connection's, say) counts toward no limit, and a handler that called it isn't given up when the client leaves.
func (vm *VM) aside(isNext bool, call func() []reflect.Value) (out []reflect.Value, err error) {
	if heap := int64(vm.runtime().Fmalloc_ctx.Fmalloc_state.Fmalloc_size); heap+vm.goBytes+vm.waitCost() > vm.cfg.MemoryLimit {
		if vm.waitingStacks == 0 {
			return nil, fmt.Errorf("out of memory: no room for a call that waits (the limit is %d bytes)", vm.cfg.MemoryLimit)
		}
		return nil, fmt.Errorf("%w (%d waiting; the limit is %d bytes)", ErrTooManyWaiting, vm.waitingStacks, vm.cfg.MemoryLimit)
	}
	start := C.avm_now_ns()
	if o := vm.cur; isNext {
		if err := o.startNext(); err != nil {
			return nil, err
		}
		defer o.endNext()
	}
	s := vm.leave()
	defer func() {
		r := recover()
		vm.back(s)
		if d := C.avm_now_ns() - start; isNext {
			if vm.a.wall != 0 {
				vm.a.wall += d
			}
			if vm.a.caller != 0 {
				vm.a.caller += d
			}
		}
		if r != nil {
			err = fmt.Errorf("%v", r)
		}
		if vm.unwinding() {
			err = ErrClosed
		}
	}()
	return call(), nil
}

// runStack waits for ticket k and runs f as a JS call of its own, with the continuations it queues. wait is how much
// of WaitTimeout its caller has left (0: nobody waits for it). It reports whether f finished in that time.
func (vm *VM) runStack(k *ticket, goid uint64, f func(), wait time.Duration) (inTime bool) {
	<-k.ready
	if vm.a == nil { // closed meanwhile
		vm.turn.release()
		return false
	}
	vm.begin(goid)
	return vm.runTop(f, wait, true)
}

func (vm *VM) runTop(f func(), wait time.Duration, last bool) (inTime bool) {
	vm.statTasks.Add(1)
	defer func() {
		inTime = vm.a.caller == 0 || C.avm_now_ns() < vm.a.caller
		if last {
			vm.end()
		}
	}()
	if wait > 0 {
		vm.a.caller = C.avm_now_ns() + int64(wait)
	}
	err := vm.guard(func() error {
		f()
		vm.runJobs()
		return nil
	})
	if err != nil {
		vm.top.broken = true
	} else {
		vm.collectIfFull()
	}
	return
}

// kick starts a goroutine for the queued posts unless one is at it. Call it with postMu held.
func (vm *VM) kick(p place) {
	if vm.posting || len(vm.posts) == 0 {
		return
	}
	vm.posting = true
	k := vm.turn.queue(p) // now, so the posts of a call run before the calls behind it
	go func() {
		defer extkit.Recover(nil, "jsvm: posts")
		vm.runPosts(k)
	}()
}

// postBatch is how many posts run before other calls get a turn.
const postBatch = 4096

func (vm *VM) runPosts(k *ticket) {
	<-k.ready
	if vm.a == nil {
		vm.turn.release()
		return
	}
	s := vm.begin(0)
	s.posts = true
	for n := 0; ; n++ {
		vm.postMu.Lock()
		if len(vm.posts) == 0 || n == postBatch || s.broken {
			vm.posting = false
			vm.kick(last)
			vm.postMu.Unlock()
			vm.end()
			return
		}
		f := vm.posts[0]
		vm.posts[0] = nil
		vm.posts = vm.posts[1:]
		vm.postMu.Unlock()
		vm.cur = nil
		vm.runTop(f, 0, false)
		if !s.posts { // it waited: another goroutine took over the posts
			vm.end()
			return
		}
	}
}

var resolverType = reflect.TypeOf((*hook.Resolver)(nil)).Elem()

// isNext reports whether key of a Go value of type t is a hook event's next(): it runs the rest of the hook's
// handlers and the action itself, so it takes as long as that does.
func isNext(t reflect.Type, key string) bool { return key == "next" && t.Implements(resolverType) }

// blockingFuncs marks the Go function behind v, or the functions of the Go map behind it, as ones that may wait.
func (vm *VM) blockingFuncs(v JSValue) JSValue {
	if h := C.avm_handle_of(vm.a, v); h != 0 {
		vm.handles[h].blocking = true
	}
	return v
}
