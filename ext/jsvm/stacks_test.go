package jsvm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"pocketone.dev/ext/extkit/js"
)

// logs collects what JS logs.
type logs struct {
	mu   sync.Mutex
	list []string
}

func (l *logs) add(a ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.list = append(l.list, fmt.Sprint(a...))
}

func (l *logs) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.list, " ")
}

func (l *logs) wait(t *testing.T, want string) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if l.String() == want {
			return
		}
	}
	t.Fatalf("logged %q, want %q", l.String(), want)
}

// connect opens a realtime connection as client n; the func returned closes it and waits for the request to end.
func connect(h http.Handler, n string) func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/realtime?n="+n, nil).WithContext(ctx))
	}()
	return func() { cancel(); <-done }
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("never: " + what)
}

// A middleware's code after next() runs when its own request ends, in any order, however long the request took and
// also when the client left.
func TestLongRequestsEndInAnyOrder(t *testing.T) {
	for kind, mw := range map[string]string{
		"plain": `routerUse((e) => { const n = e.request.url.query().get("n"); in_++; e.next(); if (n) console.log(n) })`,
		"async": `routerUse(async (e) => { const n = e.request.url.query().get("n"); in_++; await e.next.async(); await sleep.async(5); if (n) console.log(n) })`,
	} {
		t.Run(kind, func(t *testing.T) {
			// every limit is shorter than the connections last
			_, vm, h := pbAppNoClose(t, VMConfig{Blocking: PBBlocking, TaskBudget: 200 * time.Millisecond, TaskWall: 200 * time.Millisecond,
				WaitTimeout: 200 * time.Millisecond, AwaitLimit: 200 * time.Millisecond}, `let in_ = 0;`+mw)
			var l logs
			vm.Log = l.add
			entered := func() int64 { r, _ := vm.RunString("in_"); n, _ := r.Export().(int64); return n }
			var closers []func()
			for i, n := range []string{"alice", "bob", "carol"} {
				closers = append(closers, connect(h, n))
				waitFor(t, n+" connected", func() bool { return entered() == int64(i+1) })
			}
			time.Sleep(500 * time.Millisecond)
			closers[0]()
			l.wait(t, "alice")
			closers[2]()
			l.wait(t, "alice carol")
			closers[1]()
			l.wait(t, "alice carol bob")
		})
	}
}

// Each waiting call keeps its own $app and other JS sees the app's: a transaction's hook that waits doesn't leak it.
func TestAppPerCall(t *testing.T) {
	_, vm, h := pbAppNoClose(t, deadlockCfg(), `
		const tx = () => $app.isTransactional()
		onRecordCreate((e) => { const a = tx(); sleep(150); const b = tx(); e.next(); console.log("hook", a, b, tx()) }, "demo2")
		routerAdd("POST", "/create", (e) => {
			$app.runInTransaction((txApp) => { txApp.save(new Record(txApp.findCollectionByNameOrId("demo2"), { title: "tx" })) })
			return e.json(200, { tx: tx() })
		})
		routerAdd("GET", "/tx", (e) => e.json(200, { tx: tx() }))
	`)
	var l logs
	vm.Log = l.add
	ch := make(chan answer, 1)
	go func() { code, b := send(h, "POST", "/create", ""); ch <- answer{"create", code, b} }()
	for range 20 {
		if _, b := send(h, "GET", "/tx", ""); !strings.Contains(b, "false") {
			t.Fatalf("another call sees the transaction's $app: %s", b)
		}
		time.Sleep(10 * time.Millisecond)
	}
	answers(t, ch, 1)
	l.wait(t, "hook true true true")
}

// Waiting calls count toward MemoryLimit: past it a new one is refused with the reason, and those waiting stay.
func TestTooManyWaiting(t *testing.T) {
	vm := newVM(t, VMConfig{MemoryLimit: 8 << 20})
	gate := make(chan struct{})
	if err := vm.Run(func(rt js.Runtime) error {
		return rt.Set("wait", js.Blocking{Funcs: func() int { <-gate; return 7 }})
	}); err != nil {
		t.Fatal(err)
	}
	const n = 600 // 8 MiB holds about 300
	res := make(chan error, n)
	var refused, served int
	count := func(err error) {
		switch {
		case err == nil:
			served++
		case strings.Contains(err.Error(), "too many JS calls are waiting"):
			refused++
		default:
			t.Error(err)
		}
	}
	for range n {
		go func() {
			r, err := vm.RunString("wait()")
			if err == nil && r.Export() != int64(7) {
				err = errors.New("wrong result")
			}
			res <- err
		}()
	}
	waitFor(t, "a call refused", func() bool { return len(res)+int(vm.statWaiting.Load()) == n })
	if r, err := vm.RunString("1 + 1"); err != nil || r.Export() != int64(2) {
		t.Fatalf("other JS: %v %v", r, err)
	}
	close(gate)
	for range n {
		count(<-res)
	}
	t.Logf("%d served, %d refused", served, refused)
	if served < 50 || refused < 50 {
		t.Fatalf("%d served, %d refused", served, refused)
	}
	if r, err := vm.RunString("wait()"); err != nil || r.Export() != int64(7) { // and the memory is given back
		t.Fatalf("after: %v %v", r, err)
	}
}

// Promise continuations a call queued before it waits run meanwhile, and belong to it.
func TestContinuationsDuringWait(t *testing.T) {
	vm := newVM(t, VMConfig{})
	var l logs
	vm.Log = l.add
	if err := vm.Run(func(rt js.Runtime) error {
		return rt.Set("untilLogged", js.Blocking{Funcs: func() {
			for end := time.Now().Add(3 * time.Second); l.String() == "" && time.Now().Before(end); {
				time.Sleep(time.Millisecond)
			}
		}})
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`Promise.resolve().then(() => console.log("then")); untilLogged(); console.log("after")`, "x.js"); err != nil {
		t.Fatal(err)
	}
	l.wait(t, "then after")
}

// A post that waits doesn't hold up the posts behind it.
func TestWaitingTimerLetsOthersRun(t *testing.T) {
	vm := newVM(t, VMConfig{Blocking: PBBlocking})
	BindCore(vm)
	var l logs
	vm.Log = l.add
	if err := vm.Eval(`setTimeout(() => { sleep(200); console.log("slow") }, 1); setTimeout(() => console.log("quick"), 20)`, "x.js"); err != nil {
		t.Fatal(err)
	}
	l.wait(t, "quick slow")
}

// Close doesn't wait forever for a connection that stays open, and no JS runs once it returned.
func TestCloseWithWaitingCall(t *testing.T) {
	vm, err := New(VMConfig{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var l logs
	vm.Log = l.add
	gate, in := make(chan struct{}), make(chan struct{})
	if err := vm.Run(func(rt js.Runtime) error {
		return rt.Set("wait", js.Blocking{Funcs: func() { close(in); <-gate }})
	}); err != nil {
		t.Fatal(err)
	}
	res := make(chan error, 1)
	go func() {
		res <- vm.Eval(`try { wait() } catch (e) { console.log("caught") } finally { console.log("ran") }`, "x.js")
	}()
	<-in
	start := time.Now()
	vm.Close()
	if d := time.Since(start); d > closeWait+2*time.Second {
		t.Fatalf("Close took %s", d)
	}
	close(gate)
	select {
	case <-res:
	case <-time.After(3 * time.Second):
		t.Fatal("the call never unwound")
	}
	<-vm.done // and the runtime was freed
	if s := l.String(); s != "" {
		t.Fatalf("JS ran after Close: %s", s)
	}
}

// Calls from many goroutines that wait, throw, nest and queue continuations.
func TestStacksStress(t *testing.T) {
	vm := newVM(t, VMConfig{Blocking: PBBlocking})
	if err := vm.Run(func(rt js.Runtime) error {
		return errors.Join(
			rt.Set("nap", js.Blocking{Funcs: func(us int) error {
				time.Sleep(time.Duration(us) * time.Microsecond)
				if us%7 == 0 {
					return errors.New("seven")
				}
				return nil
			}}),
			rt.Set("nest", js.Blocking{Funcs: func(n int) (int64, error) {
				r, err := vm.RunString(fmt.Sprintf("f(%d)", n))
				if err != nil {
					return 0, err
				}
				return r.Export().(int64), nil
			}}))
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`let live = 0, jobs = 0
		function f(n) {
			live++
			Promise.resolve(n).then(() => jobs++)
			const keep = { s: "x".repeat(100) + n }
			try { [n].forEach((x) => nap(x % 50)) } catch (e) { if (e.message !== "seven" || n % 50 % 7) throw new Error("bad: " + e) }
			const r = n > 0 && n % 3 === 0 ? nest(n - 1) : 0
			if (!keep.s.endsWith(String(n))) throw new Error("lost locals")
			live--
			return n + r * 0
		}`, "x.js"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for g := range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 40 {
				n := g*40 + i
				if r, err := vm.RunString(fmt.Sprintf("f(%d)", n)); err != nil || r.Export() != int64(n) {
					t.Errorf("f(%d) = %v, %v", n, r, err)
					return
				}
				if i%20 == 0 {
					vm.GC()
				}
			}
		}()
	}
	wg.Wait()
	r, err := vm.RunString(`live + "/" + jobs`)
	want := fmt.Sprintf("0/%d", 1600+533+1) // every third n (0 aside) nests one more call
	if err != nil || !strings.HasPrefix(fmt.Sprint(r.Export()), "0/") {
		t.Fatalf("live/jobs = %v, %v (about %s)", r, err, want)
	}
	if vm.statWaiting.Load() != 0 || vm.stacks != 1 && vm.stacks != 0 {
		t.Fatalf("%d waiting, %d stacks left", vm.statWaiting.Load(), vm.stacks)
	}
}
