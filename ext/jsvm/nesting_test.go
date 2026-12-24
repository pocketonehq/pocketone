package jsvm

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pocketone.dev/ext/extkit/js"
)

// JS that recurses, then waits in Go code that calls JS that recurses, and so on, all on one goroutine: each level is
// a JS stack of its own, but they share the Go stack, which kills the process at 1 GB.
func TestNestedCallsShareOneStackSize(t *testing.T) {
	vm := newVM(t, VMConfig{MemoryLimit: 1 << 30})
	level := 0
	if err := vm.Run(func(rt js.Runtime) error {
		return rt.Set("nest", js.Blocking{Funcs: func(n int) (int64, error) {
			level = n
			r, err := vm.RunString(fmt.Sprintf("f(%d)", n+1))
			if err != nil {
				return 0, err
			}
			return r.Export().(int64), nil
		}})
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`function deep(d, n) { if (d > 0) return deep(d - 1, n) + 0; return nest(n) }
		function f(n) { return deep(1500, n) }`, "x.js"); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString("f(1)"); err == nil || !strings.Contains(err.Error(), "stack overflow") {
		t.Fatalf("err = %v, want a stack overflow", err)
	}
	if level != 3 {
		t.Fatalf("stopped at level %d, want 3 (3 x 1500 of 5000 slots)", level)
	}
	// the whole allowance is back, here and for calls on other goroutines
	r, err := vm.RunString(`(function d(n) { return n ? d(n - 1) + 1 : 0 })(4000)`)
	if err != nil || r.Export() != int64(4000) {
		t.Fatalf("after: %v %v", r.Export(), err)
	}
	if n, b := len(vm.waitingOn), vm.statWaiting.Load(); n != 0 || b != 0 {
		t.Fatalf("left behind: %d goroutines, %d waiting", n, b)
	}
}

// A hook that saves a record of its own collection stops with an error JS can catch, soon.
func TestHookRecursionStops(t *testing.T) {
	_, vm, h := pbApp(t, VMConfig{Blocking: PBBlocking, TaskBudget: time.Minute, TaskWall: 5 * time.Minute, WaitTimeout: 5 * time.Minute}, `let depth = 0
		const save = () => $app.save(new Record($app.findCollectionByNameOrId("demo2"), { title: "rr" }))
		routerAdd("POST", "/go", (e) => { let msg = ""; try { save() } catch (err) { msg = String(err) } return e.json(200, { depth, msg }) })
		onRecordCreate((e) => { depth++; save(); e.next() }, "demo2")`)
	start := time.Now()
	code, body := send(h, "POST", "/go", "")
	if code != 200 || !strings.Contains(body, "stack overflow") {
		t.Fatalf("%d %.300s", code, body)
	}
	t.Logf("%d levels in %s", vm.statMaxWaiting.Load(), time.Since(start))
	if n := vm.statMaxWaiting.Load(); n < 200 || n > 1000 {
		t.Fatalf("%d levels", n)
	}
}

// A call that waits deep in its JS is charged for the Go stack that takes.
func TestDeepWaitIsCharged(t *testing.T) {
	vm := newVM(t, VMConfig{MemoryLimit: 32 << 20})
	gate, in := make(chan struct{}), make(chan struct{}, 8)
	if err := vm.Run(func(rt js.Runtime) error {
		return rt.Set("wait", js.Blocking{Funcs: func() { in <- struct{}{}; <-gate }})
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`function deep(d) { if (d) return deep(d - 1) + 0; wait(); return 0 }`, "x.js"); err != nil {
		t.Fatal(err)
	}
	before := vm.statGoBytes.Load()
	first := make(chan error, 1)
	go func() { _, err := vm.RunString("deep(2000)"); first <- err }()
	<-in
	if got := vm.statGoBytes.Load() - before; got < 14<<20 {
		t.Errorf("charged %d KiB for 2000 frames", got>>10)
	}
	if _, err := vm.RunString("deep(2500)"); err == nil || !strings.Contains(err.Error(), "too many JS calls are waiting") {
		t.Errorf("second deep wait: %v", err)
	}
	close(gate)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if got := vm.statGoBytes.Load(); got > before+1<<10 {
		t.Errorf("%d bytes still charged", got-before)
	}
}

// Time in a plain e.next() after an await counts toward no limit either.
func TestPlainNextAfterAwait(t *testing.T) {
	_, vm, h := pbApp(t, VMConfig{Blocking: PBBlocking, AwaitLimit: 200 * time.Millisecond},
		`routerUse(async (e) => { await sleep.async(5); e.next(); console.log("after") })
		 routerAdd("GET", "/slow", (e) => { sleep(700); return e.json(200, { ok: true }) })`)
	var l logs
	vm.Log = l.add
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/slow", nil))
	if rec.Code != 200 || !strings.Contains(l.String(), "after") {
		t.Fatalf("%d %s; logged %q", rec.Code, rec.Body, l.String())
	}
}

// Closing doesn't wait out WaitTimeout for a promise nothing will settle any more.
func TestCloseEndsWaitForPromise(t *testing.T) {
	vm, err := New(VMConfig{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	in, res := make(chan struct{}), make(chan settled, 1)
	go vm.Do(func() { close(in); res <- vm.waitSettled(make(chan settled)) })
	<-in
	start := time.Now()
	vm.Close()
	if s := <-res; s.err != ErrClosed {
		t.Errorf("err = %v", s.err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("Close took %s", d)
	}
}

// A post that a Go panic goes through doesn't leave its JS stack for reuse, and those behind it still run.
func TestPanicInPost(t *testing.T) {
	vm := newVM(t, VMConfig{})
	ran := make(chan int, 1)
	_ = vm.Do(func() {
		vm.post(func() { panic("boom") })
		vm.post(func() { ran <- len(vm.spareTLS) })
	})
	select {
	case <-ran:
	case <-time.After(3 * time.Second):
		t.Fatal("the next post never ran")
	}
}
