package jsvm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"pocketone.dev/ext/extkit/js"
)

// What can only go wrong because an app's calls share one VM. With a VM per call (PocketBase's goja) no call ever runs
// while another one is halfway through a function; here one does whenever a call waits for Go.

// duringVM is a VM with during(code): it waits, like $app.save, and returns once another call ran code meanwhile.
// So the tests decide exactly where a call is set aside and what runs then. It gives back what code returned, or
// "threw: " and its error.
func duringVM(t *testing.T, cfg VMConfig) *VM {
	t.Helper()
	vm := newVM(t, cfg)
	if err := vm.Run(func(rt js.Runtime) error {
		return rt.Set("during", js.Blocking{Funcs: func(code string) any {
			ch := make(chan any, 1)
			go func() {
				r, err := vm.RunString(code)
				if err != nil {
					ch <- "threw: " + err.Error()
					return
				}
				ch <- r.Export()
			}()
			return <-ch
		}})
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`const eq = (got, want, what) => {
		got = JSON.stringify(got); want = JSON.stringify(want)
		if (got !== want) throw new Error((what ?? "got") + " " + got + ", want " + want)
	}`, "eq.js"); err != nil {
		t.Fatal(err)
	}
	return vm
}

// A call set aside in the middle of a language feature or a built-in goes on where it was, whatever ran meanwhile:
// the same feature, a throw, or a change to the very object it is working on.
func TestSetAsideMidway(t *testing.T) {
	for name, code := range map[string]string{
		"locals and closures": `
			function f() { let n = 1; globalThis.up = () => ++n; during("up(); up()"); eq(n, 3); n = 10; eq(during("up()"), 11); return () => n }
			const get = f()
			eq(get(), 11); up(); eq(get(), 12, "after f returned")`,
		"arguments": `
			function f(a, b) { during("up2()"); eq([a, b, arguments.length], [5, "b", 2]) }
			globalThis.up2 = () => f.length; f(5, "b")`,
		"sort": `
			globalThis.a = [5, 3, 9, 1, 7, 2, 8]
			const s = a.slice().sort((x, y) => { eq(during("[3, 1, 2].sort((x, y) => x - y).join()"), "1,2,3"); return x - y })
			eq(s, [1, 2, 3, 5, 7, 8, 9])
			a.sort((x, y) => { during("a.length = 0; a.push(1); 0"); return x - y }) // the array it sorts is emptied
			eq(a.length >= 1, true)`,
		"map, filter, reduce": `
			globalThis.b = [1, 2, 3, 4]
			eq(b.map((x) => { during("b.push(9); b[3] = 40; 0"); return x * 2 }), [2, 4, 6, 80])
			eq([1, 2, 3].reduce((n, x) => n + x + during("[1, 2].reduce((n, x) => n + x)"), 0), 15)`,
		"for-of on a growing array": `
			globalThis.c = [1, 2]; const seen = []
			for (const x of c) { seen.push(x); if (x < 4) during("c.push(c.length + 1); 0") }
			eq(seen, [1, 2, 3, 4, 5])`,
		"Map and Set, entries deleted and added": `
			globalThis.m = new Map([["a", 1], ["b", 2], ["c", 3]]); const seen = []
			m.forEach((v, k) => { seen.push(k); if (k === "a") during("m.delete('b'); m.delete('a'); m.set('d', 4); 0") })
			eq(seen, ["a", "c", "d"])
			globalThis.s = new Set([1, 2, 3]); const got = []
			for (const x of s) { got.push(x); if (x === 1) during("s.clear(); s.add(7); 0") }
			eq(got, [1, 7])`,
		"for-in with keys deleted": `
			globalThis.o = { a: 1, b: 2, c: 3 }; const seen = []
			for (const k in o) { seen.push(k); if (k === "a") during("delete o.b; o.z = 1; 0") }
			eq(seen, ["a", "c"])`,
		"JSON.stringify": `
			globalThis.j = { x: { toJSON() { during("delete j.y; JSON.stringify({ q: { toJSON() { return 1 } } })"); return "X" } }, y: 1, z: [1, { toJSON: () => during("JSON.stringify([1])") }] }
			eq(JSON.stringify(j), '{"x":"X","z":[1,"[1]"]}')`,
		"JSON.parse": `
			eq(JSON.parse('{"a":[1,2],"b":3}', (k, v) => typeof v === "number" ? v + during("JSON.parse('[1,2]', (k, v) => v).length") : v), { a: [3, 4], b: 5 })`,
		"replace": `
			eq("a1b22c333".replace(/\d+/g, (d) => "<" + during("'x9y'.replace(/\\d/, () => 'n')") + d + ">"), "a<xny1>b<xny22>c<xny333>")`,
		"a regexp's lastIndex is shared": `
			globalThis.re = /\d/g; eq(re.exec("1 2 3")[0], "1")
			eq(during("re.exec('1 2 3')[0]"), "2"); eq(re.exec("1 2 3")[0], "3")`,
		"generator": `
			globalThis.g = (function* () { yield during("1"); yield during("g.next()"); return 3 })()
			eq(g.next().value, 1)
			const second = g.next().value // another call resumes the generator while it runs
			eq(String(second).startsWith("threw: ") && /running/.test(second), true, second)
			eq(g.next(), { value: 3, done: true })`,
		"getters, proxies, conversions": `
			const o = { get x() { return during("({ get x() { return 5 } }).x") }, toString() { return "s" + during("1") }, valueOf: () => during("20") }
			eq(o.x, 5); eq(String(o), "s1"); eq(o + 1, 21)
			const p = new Proxy({}, { get: (t, k) => k === "x" ? during("new Proxy({}, { get: () => 7 }).x") : undefined, has: () => during("true") })
			eq(p.x, 7); eq("q" in p, true)`,
		"destructuring and spread": `
			const it = { *[Symbol.iterator]() { yield during("1"); yield during("2"); yield 3 } }
			const [a, ...r] = it; eq([a, ...r, ...it], [1, 2, 3, 1, 2, 3])`,
		"classes": `
			class A { constructor() { this.a = during("new (class { constructor() { this.a = 1 } })().a") } static s = during("2") }
			class B extends A { #p = during("3"); constructor() { super(); this.b = this.#p } }
			eq([new B().a, new B().b, A.s], [1, 3, 2])`,
		"tagged templates and optional chaining": "eq(`a${during('1')}b${during('undefined')?.x}`, 'a1bundefined')",
	} {
		t.Run(name, func(t *testing.T) {
			vm := duringVM(t, VMConfig{})
			if err := vm.Eval("{"+code+"\n}", "case.js"); err != nil {
				t.Fatal(err)
			}
			if n := vm.statWaiting.Load(); n != 0 {
				t.Fatalf("%d calls still set aside", n)
			}
		})
	}
}

// An exception belongs to the call that threw it: one on its way through a finally isn't lost, replaced or seen by
// another call, and a stack trace shows only its own call's functions.
func TestExceptionsStayInTheirCall(t *testing.T) {
	vm := duringVM(t, VMConfig{})
	if err := vm.Eval(`
		function thrower() { throw new Error("theirs") }
		function alice() { try { throw new Error("mine") } finally { eq(during("try { thrower() } catch (e) { e.message }"), "theirs"); during("thrower()") } }
		function caught() { try { throw 1 } catch (e) { during("try { throw 2 } catch (e) { e }"); return e } }
		function returns() { try { return "r" } finally { during("thrower()") } }
		function trace() { return during("function bob() { return new Error('x').stack }; bob()") }
		let msg = ""; try { alice() } catch (e) { msg = e.message; eq(e.stack.includes("alice"), true); eq(e.stack.includes("thrower"), false) }
		eq(msg, "mine"); eq(caught(), 1); eq(returns(), "r")
		const st = trace(); eq(st.includes("bob"), true); eq(st.includes("trace"), false, st)
		// after a wait a call still knows who called it: its stack trace, and the scope a direct eval sees
		function outer() { const own = 5; return [inner(), eval("own")] }
		function inner() { during("bob = 1; 0"); return new Error("x").stack }
		const [after, own] = outer(); eq([after.includes("inner"), after.includes("outer"), own], [true, true, 5], after)
	`, "x.js"); err != nil {
		t.Fatal(err)
	}
	// uncaught, it reaches its own Go caller
	if _, err := vm.RunString("alice()"); err == nil || !strings.Contains(err.Error(), "mine") {
		t.Fatalf("err = %v", err)
	}
}

// Between two waits a call has the VM to itself: calls that don't wait never let other JS in, so reading and then
// writing shared state is safe. Across a wait it isn't, as across an await in Node.
func TestNothingRunsBetweenWaits(t *testing.T) {
	_, vm, h := pbApp(t, VMConfig{Blocking: PBBlocking, WaitTimeout: time.Minute}, `
		const col = $app.findCollectionByNameOrId("demo2")
		let n = 0, torn = 0, busy = false
		routerAdd("GET", "/inc", (e) => {
			for (let i = 0; i < 20; i++) {
				if (busy) torn++
				busy = true
				const before = n
				const r = new Record(col) // Go calls that don't wait
				r.set("title", "t" + i); r.get("title"); $security.sha256("x"); e.request.header.get("x")
				n = before + 1
				busy = false
				sleep(1)
			}
			return e.noContent(204)
		})`)
	var wg sync.WaitGroup
	for range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if code, b := get(t, h, "GET", "/inc"); code != 204 {
				t.Error(code, b)
			}
		}()
	}
	wg.Wait()
	if r, err := vm.RunString(`n + "/" + torn`); err != nil || r.Export() != "800/0" {
		t.Fatalf("count/interleavings = %v, %v; want 800/0", r, err)
	}

	d := duringVM(t, VMConfig{})
	if err := d.Eval(`globalThis.n = 1; const before = n; during("n = 50; 0"); eq([before, n], [1, 50]); n = before + 1; eq(n, 2)`, "x.js"); err != nil {
		t.Fatal(err)
	}
}

// What only a call that is set aside refers to survives garbage collections and other calls' churn: JS objects, cycles
// and Go values, whose handles are reused as soon as they are free.
func TestSetAsideCallKeepsItsObjects(t *testing.T) {
	_, vm, _ := pbApp(t, VMConfig{Blocking: PBBlocking}, ``)
	gate, in := make(chan struct{}), make(chan struct{}, 50)
	if err := vm.Run(func(rt js.Runtime) error {
		return rt.Set("hold", js.Blocking{Funcs: func() { in <- struct{}{}; <-gate }})
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`const col = $app.findCollectionByNameOrId("demo2")
		function keeper(n) {
			const rec = new Record(col, { title: "keep" + n }), o = { n, big: "x".repeat(1000) + n }, weak = new WeakRef(o), get = rec.get
			o.self = o
			const list = [rec, o, () => n]
			hold()
			if (rec.get("title") !== "keep" + n || o.self.self.n !== n || !o.big.endsWith("x" + n) || list[2]() !== n || weak.deref() !== o) throw new Error("lost " + n)
			return n
		}
		function churn() { const a = []; for (let i = 0; i < 200; i++) { const r = new Record(col, { title: "churn" }); const c = { r }; c.c = c; a.push(c) } return a.length }`, "x.js"); err != nil {
		t.Fatal(err)
	}
	res := make(chan error, 50)
	for n := range 50 {
		go func() {
			r, err := vm.RunString(fmt.Sprintf("keeper(%d)", n))
			if err == nil && r.Export() != int64(n) {
				err = fmt.Errorf("keeper(%d) = %v", n, r.Export())
			}
			res <- err
		}()
	}
	for range 50 {
		<-in
	}
	for range 10 {
		if _, err := vm.RunString("churn()"); err != nil {
			t.Fatal(err)
		}
		vm.GC()
	}
	close(gate)
	for range 50 {
		if err := <-res; err != nil {
			t.Error(err)
		}
	}
}

// A call that is stopped (endless loop, out of memory, stack overflow) takes no other call with it, and those set
// aside go on with limits of their own.
func TestStoppedCallLeavesOthersAlone(t *testing.T) {
	for name, c := range map[string][2]string{
		"endless loop":      {`for (;;) {}`, "interrupted"},
		"in a sort":         {`[2, 1].sort(() => { for (;;) {} })`, "interrupted"},
		"in a finally":      {`try { for (;;) {} } finally { for (;;) {} }`, "interrupted"},
		"out of memory":     {`(() => { const a = []; for (;;) a.push("x".repeat(10000) + a.length) })()`, "out of memory"},
		"endless recursion": {`(function f() { return f() + 1 })()`, "stack overflow"},
	} {
		t.Run(name, func(t *testing.T) {
			budget := 500 * time.Millisecond
			if name == "out of memory" {
				budget = 30 * time.Second // filling the memory takes seconds under the race detector
			}
			vm := duringVM(t, VMConfig{MemoryLimit: 32 << 20, TaskBudget: budget, TaskWall: time.Minute})
			if err := vm.Do(func() {
				vm.setNative("budgetLeft", func(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
					return C.avm_int(vm.ctx, (vm.a.cpu-C.avm_now_ns())/int64(time.Millisecond))
				})
			}); err != nil {
				t.Fatal(err)
			}
			code, _ := json.Marshal(c[0])
			r, err := vm.RunString(`(() => {
				const keep = { a: [1, 2, 3] }; let log = "", got
				const before = budgetLeft()
				try { got = during(` + string(code) + `) } catch (e) { log = "caught " + e } finally { log += "finally" }
				const used = before - budgetLeft() // the other call's 500 ms aren't this one's
				let n = 0; for (let i = 0; i < 1000; i++) n += i
				return JSON.stringify([keep.a.length, log, n > 0 && used < 250 || "used " + used, got])
			})()`)
			if err != nil {
				t.Fatal(err)
			}
			if s := fmt.Sprint(r.Export()); !strings.HasPrefix(s, `[3,"finally",true,"threw: `) || !strings.Contains(s, c[1]) {
				t.Fatalf("got %s", s)
			}
		})
	}
}

// A call's own limits still hold after it was set aside.
func TestLimitsHoldAfterAWait(t *testing.T) {
	vm := duringVM(t, VMConfig{TaskBudget: 300 * time.Millisecond, TaskWall: 20 * time.Second})
	start := time.Now()
	_, err := vm.RunString(`during("1 + 1"); const end = Date.now() + 10000; while (Date.now() < end) {}`)
	if err == nil || !strings.Contains(err.Error(), "interrupted") || time.Since(start) > 5*time.Second {
		t.Fatalf("got %v after %s, want it stopped at 300ms of JS", err, time.Since(start))
	}
}

// Transactions that overlap (one on each database), a rollback, and calls outside any: each call's $app is its own
// from start to end, also when they end in the order they began.
func TestAppsOfOverlappingTransactions(t *testing.T) {
	app, vm, h := pbApp(t, deadlockCfg(), `
		const kind = (a) => a.isTransactional()
		let step = 0
		const until = (n) => { for (let i = 0; step < n && i < 2000; i++) sleep(1); if (step < n) throw new Error("step " + n + " never came") }
		routerAdd("POST", "/data", (e) => {
			let seen
			$app.runInTransaction((tx) => {
				tx.save(new Record(tx.findCollectionByNameOrId("demo2"), { title: "data" }))
				step = 1; until(2) // the other transaction begins while this one is open, and outlives it
				seen = [kind(tx), kind($app)] // $app isn't the transaction here, as in PocketBase
			})
			step = 3
			return e.json(200, [...seen, kind($app)])
		})
		routerAdd("POST", "/aux", (e) => {
			until(1)
			let seen
			$app.auxRunInTransaction((tx) => { step = 2; until(3); seen = [kind(tx), kind($app)] })
			return e.json(200, [...seen, kind($app)])
		})
		onRecordCreate((e) => { sleep(5); if (!kind(e.app) || !kind($app)) throw new Error("hook outside its transaction"); e.next(); sleep(5); if (!kind($app)) throw new Error("after next") }, "demo2")
		routerAdd("POST", "/fail", (e) => {
			let msg = ""
			try { $app.runInTransaction((tx) => { tx.save(new Record(tx.findCollectionByNameOrId("demo2"), { title: "gone" })); sleep(10); throw new Error("undo") }) } catch (err) { msg = String(err) }
			return e.json(200, [msg.includes("undo"), kind($app)])
		})
		routerAdd("GET", "/none", (e) => { const a = kind($app); sleep(1); return e.json(200, [a, kind($app), kind(e.app)]) })
	`)
	want := map[string]string{"/data": "[true,false,false]", "/aux": "[true,false,false]", "/fail": "[true,false]", "/none": "[false,false,false]"}
	ch := make(chan answer, 64)
	ask := func(method, url string) {
		code, b := send(h, method, url, "")
		ch <- answer{url, code, strings.TrimSpace(b)}
	}
	n := 2
	go ask("POST", "/data")
	go ask("POST", "/aux")
	for range 20 {
		n += 2
		go ask("GET", "/none")
		go ask("POST", "/fail")
	}
	for range n {
		select {
		case a := <-ch:
			if a.code != 200 || a.body != want[a.name] {
				t.Errorf("%s: %d %s, want %s", a.name, a.code, a.body, want[a.name])
			}
		case <-time.After(20 * time.Second):
			t.Fatal("deadlock")
		}
	}
	if r, err := vm.RunString(`$app.isTransactional()`); err != nil || r.Export() != false {
		t.Fatalf("$app afterwards: %v %v", r, err)
	}
	if got, _ := app.CountRecords("demo2"); got != 4 { // the 3 there were, and "data"
		t.Fatalf("%d records, want 4 (the rolled back ones left something)", got)
	}
}

// The same with $app itself: of two calls that each run with a $app of their own, the first to begin ends first.
func TestAppSwapsEndInAnyOrder(t *testing.T) {
	vm := duringVM(t, VMConfig{})
	step := make([]chan struct{}, 4)
	for i := range step {
		step[i] = make(chan struct{})
	}
	if err := vm.Run(func(rt js.Runtime) error {
		return errors.Join(rt.Set("$app", "root"), rt.Set("sync", js.Blocking{Funcs: func(say, wait int) {
			close(step[say])
			<-step[wait]
		}}))
	}); err != nil {
		t.Fatal(err)
	}
	res := make(chan error, 2)
	run := func(app, code string) {
		var err error
		derr := vm.Do(func() { vm.withApp(vm.str(app), func() { err = vm.evalHere(code, app+".js") }) })
		res <- errors.Join(derr, err)
	}
	go run("A", `eq($app, "A"); sync(0, 1); eq($app, "A"); eq(during("$app"), "root")`)
	<-step[0]
	go run("B", `eq($app, "B"); eq(during("$app"), "root"); sync(1, 2); eq($app, "B")`)
	if err := <-res; err != nil { // A, while B is set aside
		t.Fatal(err)
	}
	if r, err := vm.RunString("$app"); err != nil || r.Export() != "root" {
		t.Fatalf("$app between = %v, %v", r, err)
	}
	close(step[2])
	if err := <-res; err != nil {
		t.Fatal(err)
	}
	if r, err := vm.RunString("$app"); err != nil || r.Export() != "root" {
		t.Fatalf("$app afterwards = %v, %v", r, err)
	}
}

// Many requests at once through nested hooks, transactions, throws and timers: each gets its own answer, and nothing
// is left over when they are done.
func TestManyRequestsDontMix(t *testing.T) {
	app, vm, h := pbApp(t, VMConfig{Blocking: PBBlocking, MemoryLimit: 256 << 20, WaitTimeout: time.Minute}, `
		let live = 0, total = 0
		routerUse((e) => {
			const id = e.request.header.get("x-id")
			live++
			try { e.next() } finally { live--; total++ }
			if (e.request.header.get("x-id") !== id) throw new Error("another request's event")
		})
		onRecordCreate((e) => {
			const title = e.record.get("title")
			e.record.set("title", title + "+")
			sleep(1)
			if (title.endsWith("3")) throw new Error("refused " + title)
			e.next()
			if (e.record.get("title") !== title + "+") throw new Error("another record: " + e.record.get("title"))
		}, "demo2")
		const create = (app, id) => { const r = new Record(app.findCollectionByNameOrId("demo2"), { title: "r" + id }); app.save(r); return r.get("title") }
		routerAdd("GET", "/plain/{id}", (e) => { const id = e.request.pathValue("id"); let s; try { s = create($app, id) } catch (err) { s = "E" + /refused r\d+/.exec(String(err))?.[0] } return e.json(200, [id, s]) })
		routerAdd("GET", "/tx/{id}", (e) => { const id = e.request.pathValue("id"); let s; try { $app.runInTransaction((tx) => { s = create(tx, id) }) } catch (err) { s = "E" + /refused r\d+/.exec(String(err))?.[0] } return e.json(200, [id, s]) })
		routerAdd("GET", "/async/{id}", async (e) => { const id = e.request.pathValue("id"); await sleep.async(1); let s; try { s = create(e.app, id) } catch (err) { s = "E" + /refused r\d+/.exec(String(err))?.[0] } await new Promise((r) => setTimeout(r, 1)); return e.json(200, [id, s]) })
	`)
	const n = 300
	var wg sync.WaitGroup
	var kept atomic.Int64
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest("GET", fmt.Sprintf("/%s/%d", []string{"plain", "tx", "async"}[i%3], i), nil)
			req.Header.Set("x-id", fmt.Sprint(i))
			h.ServeHTTP(rec, req)
			want := fmt.Sprintf(`["%d","r%d+"]`, i, i)
			if i%10 == 3 {
				want = fmt.Sprintf(`["%d","Erefused r%d"]`, i, i)
			} else {
				kept.Add(1)
			}
			if got := strings.TrimSpace(rec.Body.String()); rec.Code != 200 || got != want {
				t.Errorf("%s: %d %s, want %s", req.URL, rec.Code, got, want)
			}
		}()
	}
	wg.Wait()
	if r, err := vm.RunString(`live + "/" + total`); err != nil || r.Export() != fmt.Sprintf("0/%d", n) {
		t.Errorf("live/total = %v, %v", r, err)
	}
	if got, _ := app.CountRecords("demo2"); got != 3+kept.Load() {
		t.Errorf("%d records, want %d", got, 3+kept.Load())
	}
	var stacks, waitingOn, timers int
	if err := vm.Do(func() { stacks, waitingOn, timers = vm.stacks, len(vm.waitingOn), len(vm.timers) }); err != nil {
		t.Fatal(err)
	}
	if stacks != 1 || waitingOn != 0 || timers != 0 || vm.statWaiting.Load() != 0 { // 1: this Do
		t.Errorf("left over: %d stacks, %d goroutines, %d timers, %d waiting", stacks-1, waitingOn, timers, vm.statWaiting.Load())
	}
}

// Calls work together through shared state: one waits, plainly or with await, for what another one brings.
func TestCallsWaitForEachOther(t *testing.T) {
	_, _, h := pbApp(t, deadlockCfg(), `
		let box = null, wake
		const arrived = new Promise((r) => { wake = r })
		routerAdd("GET", "/poll", (e) => { while (box === null) sleep(1); return e.string(200, "poll " + box) })
		routerAdd("GET", "/await", async (e) => e.string(200, "await " + await arrived))
		routerAdd("GET", "/bring", (e) => { sleep(50); box = "b"; wake("w"); sleep(50); return e.string(200, "brought") })
	`)
	want := map[string]string{"/poll": "poll b", "/await": "await w", "/bring": "brought"}
	ch := make(chan answer, 21)
	ask := func(url string) { code, b := send(h, "GET", url, ""); ch <- answer{url, code, b} }
	for range 10 {
		go ask("/poll")
		go ask("/await")
	}
	time.Sleep(20 * time.Millisecond)
	go ask("/bring")
	for range 21 {
		select {
		case a := <-ch:
			if a.code != 200 || a.body != want[a.name] {
				t.Errorf("%s: %d %s", a.name, a.code, a.body)
			}
		case <-time.After(8 * time.Second):
			t.Fatal("deadlock")
		}
	}
}

// Calls that wait inside Go callbacks nested on one goroutine, while other goroutines do the same: they end from the
// inside out on each goroutine and in any order between them.
func TestNestedWaitsOnManyGoroutines(t *testing.T) {
	vm := newVM(t, VMConfig{})
	if err := vm.Run(func(rt js.Runtime) error {
		return errors.Join(
			rt.Set("nap", js.Blocking{Funcs: func(us int) { time.Sleep(time.Duration(us) * time.Microsecond) }}),
			rt.Set("callJS", js.Blocking{Funcs: func(id, depth int) (any, error) {
				r, err := vm.RunString(fmt.Sprintf("level(%d, %d)", id, depth))
				return r.Export(), err
			}}))
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`function level(id, depth) {
		const me = id + ":" + depth
		nap((id * 7 + depth * 13) % 300)
		const under = depth ? callJS(id, depth - 1) : ""
		nap((id * 11 + depth * 5) % 300)
		if (me !== id + ":" + depth) throw new Error("mixed up")
		return under + depth
	}`, "x.js"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for id := range 60 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if r, err := vm.RunString(fmt.Sprintf("level(%d, 8)", id)); err != nil || r.Export() != "012345678" {
				t.Errorf("%d: %v %v", id, r, err)
			}
		}()
	}
	wg.Wait()
}

// ---- known problems ----
//
// These show what is still wrong. They skip while it is, and pass once it's fixed; then drop the skip.

func hooksApp(t *testing.T, files map[string]string) http.Handler {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	dir := t.TempDir()
	writeFiles(t, dir, files)
	if err := Register(app, Config{HooksDir: filepath.Join(dir, "pb_hooks"), TypesDir: dir}); err != nil {
		t.Fatal(err)
	}
	return serve(t, app)
}

// A module first loaded inside a handler, whose top level waits (a query): a second request that needs it meanwhile
// should wait for it, not get it half loaded. In Node nothing runs during a require().
func TestModuleLoadedByTwoRequests(t *testing.T) {
	const body = `; sleep(200); `
	for name, f := range map[string]map[string]string{
		"require": {"pb_hooks/lib/m.js": `exports.a = 1` + body + `exports.b = 2`,
			"pb_hooks/x.pb.js": `routerAdd("GET", "/m", (e) => e.json(200, require("./lib/m.js").b ?? "half loaded"))`},
		"require an ES module": {"pb_hooks/lib/m.mjs": `export const a = 1` + body + `export const b = 2`,
			"pb_hooks/x.pb.js": `routerAdd("GET", "/m", (e) => e.json(200, require("./lib/m.mjs").b))`},
		"import a CommonJS module": {"pb_hooks/lib/m.js": `exports.a = 1` + body + `exports.b = 2`,
			"pb_hooks/x.pb.js": `routerAdd("GET", "/m", async (e) => e.json(200, (await import("./lib/m.js")).default.b ?? "half loaded"))`},
		"import an ES module": {"pb_hooks/lib/m.mjs": `export const a = 1` + body + `export const b = 2`,
			"pb_hooks/x.pb.js": `routerAdd("GET", "/m", async (e) => e.json(200, (await import("./lib/m.mjs")).b))`},
	} {
		t.Run(name, func(t *testing.T) {
			h := hooksApp(t, f)
			first := make(chan answer, 1)
			go func() { code, b := send(h, "GET", "/m", ""); first <- answer{"first", code, strings.TrimSpace(b)} }()
			time.Sleep(80 * time.Millisecond)
			code, b := send(h, "GET", "/m", "")
			if a := <-first; a.code != 200 || a.body != "2" {
				t.Fatalf("first: %d %s", a.code, a.body)
			}
			if c, after := send(h, "GET", "/m", ""); c != 200 || strings.TrimSpace(after) != "2" {
				t.Fatalf("afterwards: %d %s", c, after)
			}
			if code != 200 || strings.TrimSpace(b) != "2" {
				t.Skipf("known problem: the second request got %d %s", code, strings.TrimSpace(b))
			}
		})
	}
}

// Two requests await one promise (a cached lookup). When the client of the one that started it leaves, the other
// should still get the value.
func TestSharedPromiseOutlivesItsRequest(t *testing.T) {
	_, _, h := pbApp(t, VMConfig{Blocking: PBBlocking, AwaitLimit: time.Second}, `
		let started = 0, p
		routerAdd("GET", "/p", async (e) => { started++; p ??= sleep.async(300).then(() => "v"); return e.string(200, await p) })
		routerAdd("GET", "/started", (e) => e.string(200, String(started)))`)
	started := func(n string) func() bool {
		return func() bool { _, b := send(h, "GET", "/started", ""); return b == n }
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/p", nil).WithContext(ctx))
	waitFor(t, "first request started", started("1"))
	ch := make(chan answer, 1)
	go func() { code, b := send(h, "GET", "/p", ""); ch <- answer{"second", code, b} }()
	waitFor(t, "second request started", started("2"))
	cancel()
	if a := <-ch; a.code != 200 || a.body != "v" {
		t.Skipf("known problem: the second request got %d after AwaitLimit", a.code)
	}
}

// After an await in a hook that runs in a transaction, $app should still be the transaction's, as it is after a plain
// call that waits. Until then hooks use e.app there.
func TestAppAfterAwait(t *testing.T) {
	_, vm, _ := pbApp(t, deadlockCfg(), `
		let seen
		onRecordCreate(async (e) => { const before = $app.isTransactional(); await sleep.async(5); seen = [before, e.app.isTransactional(), $app.isTransactional()].join(); e.next() }, "demo2")`)
	if err := vm.Eval(`$app.runInTransaction((tx) => tx.save(new Record(tx.findCollectionByNameOrId("demo2"), { title: "await" })))`, "x.js"); err != nil {
		t.Fatal(err)
	}
	r, err := vm.RunString("seen")
	if err != nil || !strings.HasPrefix(fmt.Sprint(r.Export()), "true,true,") {
		t.Fatalf("got %v, %v", r, err)
	}
	if r.Export() != "true,true,true" {
		t.Skip("known problem: $app is the app's again after an await")
	}
}
