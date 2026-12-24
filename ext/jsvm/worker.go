package jsvm

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"pocketone.dev/ext/extkit"
	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
)

// Workers and MessageChannel (HTML Standard); the JS side is std/internal/worker.js.
//
// A worker is a VM of its own, so its JS runs at the same time as the app's other JS. All they share is the app's memory
// limit (budget.go) and the messages they send. A worker has the web standards' and Node's APIs, and none that reach the
// app or its database: a hook may hold a transaction while it waits for a worker, and a worker that wrote would wait
// for that transaction.

// channel is what two ports talk over.
type channel struct {
	mu   sync.Mutex
	ends [2]*port
}

type port struct {
	ch   *channel
	side int
	mem  *budget

	// with ch.mu held
	vm      *VM // whose JS has it; nil while it is on its way to another VM
	queue   []*message
	started bool // it takes messages
	busy    bool // deliver runs, or is about to
	moves   int  // how often it went to another VM: a deliver from before that does nothing
	closed  bool
	ending  bool // the other side closed: it closes once its queue is empty

	// with vm's turn
	fn     JSValue // called with (kind, value, refs)
	owner  *owner
	app    *handlerApp
	forget func()
}

func newChannel(mem *budget) *channel {
	ch := &channel{}
	for i := range ch.ends {
		ch.ends[i] = &port{ch: ch, side: i, mem: mem}
	}
	return ch
}

func (p *port) peer() *port { return p.ch.ends[1-p.side] }

// open makes vm's JS the one that has p. A port belongs to the call that opened it, like a timer.
func (p *port) open(vm *VM, fn JSValue) {
	p.fn, p.owner, p.app = C.avm_dup(vm.ctx, fn), vm.cur, vm.app.hold()
	vm.ports[p] = struct{}{}
	p.forget = vm.onEnd(p.close)
	p.ch.mu.Lock()
	p.vm = vm
	p.ch.mu.Unlock()
}

// leave takes p from its JS (with the turn).
func (p *port) leave(vm *VM) {
	if _, ok := vm.ports[p]; !ok {
		return
	}
	delete(vm.ports, p)
	p.forget()
	vm.release(p.app)
	vm.free_(p.fn)
	p.fn, p.app, p.owner = C.avm_undefined(), nil, nil
}

// move takes p from its VM, to send it to another.
func (p *port) move() error {
	p.ch.mu.Lock()
	defer p.ch.mu.Unlock()
	if p.closed || p.vm == nil {
		return errors.New("the MessagePort is closed or was transferred")
	}
	p.leave(p.vm)
	p.vm, p.started, p.busy = nil, false, false
	p.moves++
	return nil
}

func (p *port) start() {
	p.ch.mu.Lock()
	defer p.ch.mu.Unlock()
	p.started = true
	p.wake()
}

// wake has p's VM take the next message. Call it with ch.mu held.
func (p *port) wake() {
	if p.busy || !p.started || p.closed || p.vm == nil || len(p.queue) == 0 {
		return
	}
	p.busy = true
	vm, moves := p.vm, p.moves
	vm.post(func() { p.deliver(vm, moves) })
}

// send gives the other side m; a closed channel swallows it.
func (p *port) send(m *message) error {
	if n := m.size(); m.kind <= msgTable && !p.mem.take(n) {
		return errNoRoom(n)
	}
	p.ch.mu.Lock()
	to := p.peer()
	if to.closed || p.closed {
		p.ch.mu.Unlock()
		p.give(m)
		m.drop()
		return nil
	}
	to.queue = append(to.queue, m)
	to.wake()
	p.ch.mu.Unlock()
	return nil
}

func (p *port) give(m *message) {
	if m.kind <= msgTable {
		p.mem.give(m.size())
	}
}

// deliver runs with vm's turn: one message, whose handler ends before the next is taken.
func (p *port) deliver(vm *VM, moves int) {
	p.ch.mu.Lock()
	if p.moves != moves {
		p.ch.mu.Unlock()
		return
	}
	if p.closed || len(p.queue) == 0 {
		p.busy = false
		p.ch.mu.Unlock()
		return
	}
	m := p.queue[0]
	p.queue[0] = nil
	p.queue = p.queue[1:]
	p.ch.mu.Unlock()
	defer func() {
		p.ch.mu.Lock()
		defer p.ch.mu.Unlock()
		if p.moves != moves { // the handler sent it on
			return
		}
		p.busy = false
		if p.ending && len(p.queue) == 0 {
			p.shut()
		}
		p.wake()
	}()
	if !p.owner.live() {
		p.give(m)
		m.drop()
		return
	}
	vm.cur = p.owner
	args := []JSValue{C.avm_int(vm.ctx, int64(m.kind)), C.avm_undefined(), C.avm_undefined()}
	if m.kind <= msgTable {
		args[1] = vm.readValue(m.data)
		p.give(m)
	} else if v, err := vm.jsPlain(m.text); err == nil {
		args[1] = v
	}
	if m.kind == msgTable {
		args[2] = C.avm_new_array(vm.ctx)
		for i, r := range m.refs {
			v, err := vm.goObject(r)
			if err != nil {
				vm.uncaught(err)
				v = C.avm_undefined()
			}
			C.avm_array_push(vm.ctx, args[2], uint32(i), v)
		}
	}
	if C.avm_is_exception(args[1]) != 0 { // out of memory
		vm.uncaught(vm.exception())
	} else {
		fn := C.avm_dup(vm.ctx, p.fn) // the handler may close the port
		var ret JSValue
		vm.inApp(p.app, func() { ret = C.avm_call(vm.ctx, fn, C.avm_undefined(), int32(len(args)), &args[0]) })
		vm.free_(fn)
		if C.avm_is_exception(ret) != 0 {
			vm.uncaught(vm.exception())
		} else {
			vm.free_(ret)
		}
	}
	for _, a := range args {
		vm.free_(a)
	}
}

// close ends the channel, from any goroutine: p gets no more messages, and the other side those already sent to it.
func (p *port) close() {
	p.ch.mu.Lock()
	defer p.ch.mu.Unlock()
	p.shut()
	if to := p.peer(); !to.closed {
		to.ending = true
		if len(to.queue) == 0 && !to.busy {
			to.shut()
		}
	}
}

// shut closes p's own side, with ch.mu held.
func (p *port) shut() {
	if p.closed {
		return
	}
	p.closed = true
	for _, m := range p.queue {
		p.give(m)
		background("message", m.drop) // it may hold a port of this channel
	}
	p.queue = nil
	if vm := p.vm; vm != nil {
		vm.post(func() { p.leave(vm) })
	}
}

// goObject is v as an object JS holds and can only give back.
func (vm *VM) goObject(v any) (JSValue, error) {
	h, err := vm.newHandle(entry{v: reflect.ValueOf(v), kind: kindObj, bytes: handleBase})
	if err != nil {
		return C.avm_undefined(), err
	}
	return C.avm_new_object(vm.a, h), nil
}

// ---- workers ----

// liveWorkers is how many workers the process runs.
var liveWorkers atomic.Int64

type worker struct {
	mu     sync.Mutex
	vm     *VM // nil until it started
	ended  bool
	forget func()
	detach func() bool
}

// workerLimits are a worker's: it may compute for as long as a handler may wait.
func workerLimits(c VMConfig, mem *budget) VMConfig {
	c.TaskBudget, c.TaskWall, c.WaitTimeout = c.AwaitLimit, c.AwaitLimit, c.AwaitLimit
	c.shared = mem
	return c
}

// newWorker starts a worker that runs the module at path; p is its end of the channel to this VM.
func (vm *VM) newWorker(path, name, process string, p *port) *worker {
	w := &worker{}
	w.mu.Lock() // the call may have ended already: end waits for both
	w.forget = vm.onEnd(w.end)
	w.detach = context.AfterFunc(vm.base, w.end)
	w.mu.Unlock()
	parent := vm
	cfg := workerLimits(vm.cfg, vm.shared)
	client, files, hider, mods, cache, log := vm.httpClient(), vm.FileSystem, vm.Hider, vm.mods, vm.WasmCacheDir, vm.Log
	storage, locks, inUse := vm.StorageDir, vm.locks(), vm.inUse
	vm.workers.Add(1)
	liveWorkers.Add(1)
	go func() {
		defer func() { liveWorkers.Add(-1); parent.workers.Done() }()
		defer extkit.Recover(nil, "jsvm: worker")
		defer p.close()
		fail := func(err error) { _ = p.send(uncaughtMessage(err)) }
		child, err := New(cfg, func(vm *VM) error {
			vm.StorageDir, vm.fileLocks, vm.inUse = storage, locks, inUse
			vm.Log, vm.HTTPClient, vm.FileSystem, vm.Hider, vm.WasmCacheDir = log, client, files, hider, cache
			vm.process = process
			vm.uncaught = fail
			vm.worker = w
			vm.trackRejections()
			vm.bindSleep()
			vm.setGo("__hooks", mods.root)
			return bindNode(vm, mods.root, mods.load)
		})
		if err != nil {
			fail(err)
			w.end()
			return
		}
		w.mu.Lock()
		w.vm = child
		ended := w.ended
		w.mu.Unlock()
		if ended {
			child.kill()
			<-child.done
			return
		}
		q := func(s string) string { b, _ := json.Marshal(s); return string(b) }
		_ = child.Do(func() {
			h, err := child.goObject(p)
			if err == nil {
				child.setHidden("__port", h)
				err = child.evalHere("__startWorker("+q(path)+", "+q(name)+", __port); delete globalThis.__port", "<worker>")
			}
			if err != nil {
				fail(err)
			}
		})
		<-child.done
	}()
	return w
}

// end stops the worker, in the middle of what it does.
func (w *worker) end() {
	w.mu.Lock()
	vm, first := w.vm, !w.ended
	w.ended = true
	w.mu.Unlock()
	if first {
		w.forget()
		w.detach()
	}
	if vm != nil {
		vm.kill()
	}
}

// kill closes the VM without waiting for its JS: it stops where it is, as does its WebAssembly.
func (vm *VM) kill() {
	vm.killed.Store(true)
	vm.forced.Store(true)
	vm.watch.stop()
	background("close", vm.Close)
}

// background runs f on its own goroutine, where a panic is logged and goes no further.
func background(name string, f func()) {
	go func() {
		defer extkit.Recover(nil, "jsvm: "+name)
		f()
	}()
}

// ---- errors nothing caught ----

type rejection struct{ promise, reason JSValue }

var rejectionTrackerPtr uintptr

func init() { rejectionTrackerPtr = fp(rejectionTracker) }

// trackRejections has uncaught told about promises whose rejection nobody handles.
func (vm *VM) trackRejections() {
	vm.rejections = []rejection{}
	lib.XJS_SetHostPromiseRejectionTracker(vm.a.tls, vm.a.rt, rejectionTrackerPtr, vm.self)
}

func rejectionTracker(tls *libc.TLS, ctx uintptr, promise, reason JSValue, handled int32, opaque uintptr) {
	vm := lookupVM(opaque)
	if vm == nil || vm.rejections == nil {
		return
	}
	if handled == 0 {
		vm.rejections = append(vm.rejections, rejection{C.avm_dup(vm.ctx, promise), C.avm_dup(vm.ctx, reason)})
		return
	}
	vm.rejections = slices.DeleteFunc(vm.rejections, func(r rejection) bool {
		if valPtr(r.promise) != valPtr(promise) {
			return false
		}
		vm.free_(r.promise)
		vm.free_(r.reason)
		return true
	})
}

// reportRejections runs at the end of a task.
func (vm *VM) reportRejections() {
	for len(vm.rejections) > 0 {
		r := vm.rejections[0]
		vm.rejections = vm.rejections[1:]
		vm.free_(r.promise)
		C.JS_Throw(vm.ctx, r.reason)
		vm.uncaught(vm.exception())
	}
}

// ---- natives ----

func (c *call) port(i int) *port {
	v, _ := c.goValue(i)
	return v.Interface().(*port)
}

func init() {
	stdNatives["portPair"] = func(c *call) (any, error) { // (receive, receive) -> [port, port]
		vm := c.vm
		if err := vm.cur.cause(); err != nil {
			return nil, err
		}
		if vm.cur.is(callAnswered) {
			return nil, errors.New("the request this code served has already been answered")
		}
		vm.shareMemory()
		ch, arr := newChannel(vm.shared), C.avm_new_array(vm.ctx)
		for i, p := range ch.ends {
			v, err := vm.goObject(p)
			if err != nil {
				vm.free_(arr)
				return nil, err
			}
			C.avm_array_push(vm.ctx, arr, uint32(i), v)
		}
		return arr, nil
	}
	stdNatives["portOpen"] = func(c *call) (any, error) { // (port, receive)
		c.port(0).open(c.vm, c.args[1])
		return nil, nil
	}
	stdNatives["portStart"] = func(c *call) (any, error) { c.port(0).start(); return nil, nil }
	stdNatives["portClose"] = func(c *call) (any, error) { c.port(0).close(); return nil, nil }
	stdNatives["portMove"] = func(c *call) (any, error) { return nil, c.port(0).move() }
	// (port, value) sends a plain value, and says whether it was one; (port, table, refs) a table
	stdNatives["portSend"] = func(c *call) (any, error) {
		vm, m := c.vm, &message{kind: msgPlain}
		if len(c.args) > 2 {
			m.kind = msgTable
			refs, _ := denseArray(valPtr(c.args[2]))
			for _, r := range refs {
				m.refs = append(m.refs, vm.handles[C.avm_handle_of(vm.a, r)].v.Interface())
			}
		} else if !vm.isPlain(c.args[1]) {
			return false, nil
		}
		if m.data = vm.writeValue(c.args[1]); m.data == nil {
			if m.kind == msgPlain {
				vm.free_(C.JS_GetException(vm.ctx))
				return false, nil
			}
			return nil, vm.exception()
		}
		return true, c.port(0).send(m)
	}
	stdNatives["workerNew"] = func(c *call) (any, error) { // (path, name, process, port)
		return c.vm.newWorker(c.str(0), c.str(1), c.str(2), c.port(3)), nil
	}
	stdNatives["workerEnd"] = func(c *call) (any, error) {
		v, _ := c.goValue(0)
		v.Interface().(*worker).end()
		return nil, nil
	}
	stdNatives["workerClose"] = func(c *call) (any, error) { // the worker's own close(): this task still ends
		if w := c.vm.worker; w != nil {
			c.vm.post(func() { background("worker", w.end) })
		}
		return nil, nil
	}
	stdNatives["wasmShare"] = func(c *call) (any, error) { // a module as every VM can have it
		v, _ := c.goValue(0)
		m := v.Interface().(*wasmModule)
		return &wasmCode{info: m.info, code: m.code}, nil
	}
	stdNatives["wasmShared"] = func(c *call) (any, error) {
		v, _ := c.goValue(0)
		s, w := v.Interface().(*wasmCode), c.vm.wasmState()
		compiled, err := w.compileCode(c.vm.base, s.code)
		if err != nil {
			return nil, err
		}
		return &wasmModule{info: s.info, compiled: compiled, code: s.code}, nil
	}
	stdNatives["uncaught"] = func(c *call) (any, error) {
		C.JS_Throw(c.vm.ctx, C.avm_dup(c.vm.ctx, c.args[0]))
		c.vm.uncaught(c.vm.exception())
		return nil, nil
	}
}

// waitWorkers waits for the VM's workers to end.
func (vm *VM) waitWorkers(t <-chan time.Time) {
	done := make(chan struct{})
	background("workers", func() { defer close(done); vm.workers.Wait() })
	select {
	case <-done:
	case <-t:
	}
}
