package jsvm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit/js"
)

// gates holds back Go calls from JS until the test opens them: gate.async(name) and, with the call's context,
// gateCtx.async(name). Both return the name.
type gates struct {
	mu sync.Mutex
	m  map[string]chan struct{}
}

func (g *gates) at(name string) chan struct{} {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.m == nil {
		g.m = map[string]chan struct{}{}
	}
	if g.m[name] == nil {
		g.m[name] = make(chan struct{})
	}
	return g.m[name]
}

func (g *gates) open(name string) { close(g.at(name)) }

// gatedApp is an app whose hooks have gates and a log: note(x) adds to it.
func gatedApp(t *testing.T, cfg VMConfig, hooks string) (*VM, *gates, http.Handler) {
	t.Helper()
	cfg.Blocking = PBBlocking
	_, vm, h := pbApp(t, cfg, `const log = []; const note = (x) => { log.push(x) }
		routerAdd("GET", "/log", (e) => e.string(200, log.join()))
		`+hooks)
	g := &gates{}
	if err := vm.Run(func(rt js.Runtime) error {
		if err := rt.Set("gateCtx", func(ctx context.Context, name string) (string, error) {
			select {
			case <-g.at(name):
				return name, nil
			case <-ctx.Done():
				return "", context.Cause(ctx)
			}
		}); err != nil {
			return err
		}
		return rt.Set("gate", js.Blocking{Funcs: func(name string) string { <-g.at(name); return name }})
	}); err != nil {
		t.Fatal(err)
	}
	return vm, g, h
}

// visit is a request in progress: leave ends it as a client that goes away does.
type visit struct {
	leave context.CancelFunc
	done  chan answer
}

func visitURL(h http.Handler, url string) visit {
	ctx, cancel := context.WithCancel(context.Background())
	v := visit{cancel, make(chan answer, 1)}
	go func() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", url, nil).WithContext(ctx))
		v.done <- answer{url, rec.Code, rec.Body.String()}
	}()
	return v
}

func (v visit) want(t *testing.T, body string) {
	t.Helper()
	select {
	case a := <-v.done:
		if a.code != 200 || a.body != body {
			t.Fatalf("%s: %d %q, want %q", a.name, a.code, a.body, body)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("no answer, want %q", body)
	}
}

func logIs(h http.Handler, want string) func() bool {
	return func() bool { _, b := send(h, "GET", "/log", ""); return b == want }
}

// load is a lookup requests share, of several steps, with everything a promise can go through on the way.
const sharedLoad = `
	let cached, p
	const step = async (name) => { const v = await gate.async(name); note(v); return v }
	const load = async () => {
		const a = await step("a")
		const [b, c] = await Promise.all([step("b"), step("c").then((x) => x + "!")])
		let d; for await (const x of (async function* () { yield await step("d") })()) d = x
		return a + b + c + d
	}
	routerAdd("GET", "/first", async (e) => { note("first"); const v = await (p ??= load()); note("first goes on"); return e.string(200, v) })
	routerAdd("GET", "/second", async (e) => { note("second"); const v = await (p ??= load()); setTimeout(() => {}, 1); await sleep.async(1); return e.string(200, v) })
`

// The work requests share goes on for the ones that are left, however many steps it has and whichever of them began
// it, while the handler of the one that left stops.
func TestSharedWork(t *testing.T) {
	steps := []string{"a", "b", "c", "d"}
	for leaveBefore := range steps {
		t.Run("left before "+steps[leaveBefore], func(t *testing.T) {
			_, g, h := gatedApp(t, VMConfig{AwaitLimit: 8 * time.Second}, sharedLoad)
			first := visitURL(h, "/first")
			waitFor(t, "first", logIs(h, "first"))
			second := visitURL(h, "/second")
			want := "first,second"
			waitFor(t, "second", logIs(h, want))
			for i, s := range steps {
				if i == leaveBefore {
					first.leave()
					<-first.done
				}
				g.open(s)
				want += "," + s
				waitFor(t, want, logIs(h, want))
			}
			second.want(t, "abc!d")
			if !logIs(h, want)() {
				t.Fatal("the handler of the request that left went on")
			}
		})
	}
}

// A request that comes when nobody waits any more takes the work up where it stopped. It stays stopped until then.
func TestSharedWorkTakenUpLater(t *testing.T) {
	vm, g, h := gatedApp(t, VMConfig{AwaitLimit: 8 * time.Second}, sharedLoad)
	first := visitURL(h, "/first")
	waitFor(t, "first", logIs(h, "first"))
	first.leave()
	<-first.done
	for _, s := range []string{"a", "b", "c", "d"} {
		g.open(s)
	}
	time.Sleep(50 * time.Millisecond)
	vm.GC() // the promise is still reachable, so the stopped job stays
	if !logIs(h, "first")() {
		t.Fatal("went on with nobody waiting")
	}
	visitURL(h, "/second").want(t, "abc!d")
	visitURL(h, "/second").want(t, "abc!d")
}

// Each request goes on as itself after a promise they share: one that left or was answered takes nothing along.
func TestSharedPromiseKeepsRequestsApart(t *testing.T) {
	_, g, h := gatedApp(t, VMConfig{AwaitLimit: 8 * time.Second}, `
		let p
		routerAdd("GET", "/first", async (e) => { note("first"); await (p ??= gate.async("p")); return e.string(200, "1") })
		routerAdd("GET", "/second", async (e) => {
			note("second"); await (p ??= gate.async("p")); await sleep.async(100) // the first is answered by now
			const late = await new Promise((r) => setTimeout(() => r("timer"), 5))
			return e.string(200, late + await gate.async("q"))
		})`)
	first := visitURL(h, "/first")
	waitFor(t, "first", logIs(h, "first"))
	second := visitURL(h, "/second")
	waitFor(t, "second", logIs(h, "first,second"))
	g.open("p")
	first.want(t, "1")
	first.leave()
	time.Sleep(150 * time.Millisecond)
	g.open("q")
	second.want(t, "timerq")
}

// A Go call's context lives as long as a request waits for the call, not only the one that started it.
func TestSharedContext(t *testing.T) {
	for _, all := range []bool{false, true} {
		t.Run(fmt.Sprintf("all leave: %v", all), func(t *testing.T) {
			_, g, h := gatedApp(t, VMConfig{AwaitLimit: 8 * time.Second}, `
				let p
				const get = async () => { try { return await gateCtx.async("g") } catch (e) { return "stopped" } }
				routerAdd("GET", "/s", async (e) => { note("s"); return e.string(200, await (p ??= get())) })`)
			first := visitURL(h, "/s")
			waitFor(t, "first", logIs(h, "s"))
			second := visitURL(h, "/s")
			waitFor(t, "second", logIs(h, "s,s"))
			first.leave()
			<-first.done
			time.Sleep(50 * time.Millisecond)
			if all {
				second.leave()
				<-second.done
				time.Sleep(50 * time.Millisecond)
				visitURL(h, "/s").want(t, "stopped") // cancelled; the catch runs for the one that comes later
				return
			}
			g.open("g")
			second.want(t, "g")
		})
	}
}

// Many requests share lookups while clients leave at random moments: every one that stays gets its own answer, and
// nothing is left behind.
func TestSharedWorkStress(t *testing.T) {
	vm, _, h := gatedApp(t, VMConfig{AwaitLimit: 20 * time.Second}, `
		const cache = {}
		const load = async (k) => {
			let s = ""
			for (let i = 0; i < 3; i++) { await sleep.async(1); s += (await Promise.all([k, sleep.async(1).then(() => i)])).join("") }
			return s
		}
		routerAdd("GET", "/{k}/{id}", async (e) => {
			const k = e.request.pathValue("k"), id = e.request.pathValue("id")
			const v = await (cache[k] ??= load(k)); await sleep.async(1)
			return e.string(200, v + ":" + id)
		})`)
	var wg sync.WaitGroup
	for i := range 600 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(time.Duration(i/20) * time.Millisecond)
			k := fmt.Sprintf("k%d", i/12)
			v := visitURL(h, fmt.Sprintf("/%s/%d", k, i))
			if i%3 != 2 { // of each lookup's requests, the first always leaves
				time.Sleep(time.Duration(i%7) * time.Millisecond)
				v.leave()
				<-v.done
				return
			}
			select {
			case a := <-v.done:
				if want := fmt.Sprintf("%[1]s0%[1]s1%[1]s2:%[2]d", k, i); a.code != 200 || a.body != want {
					t.Errorf("%d %q, want %q", a.code, a.body, want)
				}
			case <-time.After(15 * time.Second):
				t.Errorf("no answer to %d", i)
			}
		}()
	}
	wg.Wait()
	time.Sleep(20 * time.Millisecond)
	if _, err := vm.RunString(`for (const k in cache) delete cache[k]`); err != nil {
		t.Fatal(err)
	}
	vm.GC()
	if err := vm.Do(func() {
		if len(vm.stopped) != 0 || len(vm.origins) != 0 {
			t.Errorf("%d stopped jobs and %d promises are left", len(vm.stopped), len(vm.origins))
		}
	}); err != nil {
		t.Fatal(err)
	}
}

// Work only the request that left was waiting for stops, in helpers and callbacks too, and is freed.
func TestLeftWorkStops(t *testing.T) {
	vm, _, h := gatedApp(t, VMConfig{}, `
		const poll = async () => { for (;;) { note("tick"); await sleep.async(5) } }
		routerAdd("GET", "/poll", async (e) => { await poll() })
		routerAdd("GET", "/then", (e) => new Promise(() => { const f = () => { note("tick"); sleep.async(5).then(f) }; f() }))
		routerAdd("GET", "/gen", async (e) => { for await (const x of (async function* () { for (;;) { await sleep.async(5); yield 1 } })()) note("tick") })`)
	for _, url := range []string{"/poll", "/then", "/gen"} {
		t.Run(url, func(t *testing.T) {
			ticks := func() int { _, b := send(h, "GET", "/log", ""); return strings.Count(b, "tick") }
			before := ticks()
			v := visitURL(h, url)
			waitFor(t, "running", func() bool { return ticks() > before+3 })
			v.leave()
			<-v.done
			time.Sleep(50 * time.Millisecond)
			n := ticks()
			time.Sleep(100 * time.Millisecond)
			if ticks() != n {
				t.Fatal("still running")
			}
			vm.GC()
			left := 0
			if err := vm.Do(func() { left = len(vm.stopped) }); err != nil || left != 0 {
				t.Fatalf("%d stopped jobs are kept, %v", left, err)
			}
		})
	}
}

// $app stays a handler's own (here its transaction's) in all of its code, and only until it is done.
func TestAppInContinuations(t *testing.T) {
	vm, _, _ := gatedApp(t, VMConfig{}, `
		const inTx = () => $app.isTransactional()
		let after
		onRecordCreate(async (e) => {
			const helper = async () => { await sleep.async(1); return inTx() }
			const gen = async function* () { await sleep.async(1); yield inTx() }
			note(inTx()); await sleep.async(1); note(inTx())
			note(await helper())
			note(await sleep.async(1).then(inTx))
			note((await Promise.all([helper(), helper()])).every(Boolean))
			for await (const x of gen()) note(x)
			await new Promise((r) => setTimeout(() => { note(inTx()); r() }, 1))
			try { await Promise.reject(new Error("x")) } catch { note(inTx()) } finally { note(inTx()) }
			after = sleep.async(100).then(() => note("after " + inTx())) // its transaction is over by then
			e.next()
		}, "demo2")`)
	if err := vm.Eval(`$app.runInTransaction((tx) => tx.save(new Record(tx.findCollectionByNameOrId("demo2"), { title: "one" })))`, "x.js"); err != nil {
		t.Fatal(err)
	}
	str := func(code string) string {
		r, err := vm.RunString(code)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(r.Export())
	}
	if got, want := str("log.join()"), strings.Repeat("true,", 8)+"true"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if str("inTx()") != "false" {
		t.Fatal("$app outside the handler is the transaction's")
	}
	waitFor(t, "after", func() bool { return strings.HasSuffix(str("log.join()"), "after false") })
	left := -1
	if err := vm.Eval("after = null", "x.js"); err != nil {
		t.Fatal(err)
	}
	vm.GC()
	if err := vm.Do(func() {
		left = 0
		for _, o := range vm.origins {
			if o.app != nil {
				left++
			}
		}
	}); err != nil || left != 0 {
		t.Fatalf("%d promises still hold the transaction's $app, %v", left, err)
	}
}

// The $app of a finished handler is freed.
func TestAppIsFreed(t *testing.T) {
	vm, _, _ := gatedApp(t, VMConfig{}, `
		onRecordCreate(async (e) => { await sleep.async(1); await (async () => { await sleep.async(1) })(); sleep.async(1).then(() => {}); setTimeout(() => {}, 1); e.next() }, "demo2")`)
	handles := func() int64 {
		time.Sleep(30 * time.Millisecond)
		vm.GC()
		time.Sleep(10 * time.Millisecond)
		vm.GC()
		return vm.Stats().Handles
	}
	create := func(n int) {
		for i := range n {
			if err := vm.Eval(fmt.Sprintf(`$app.runInTransaction((tx) => tx.save(new Record(tx.findCollectionByNameOrId("demo2"), { title: "t%d-%d" })))`, n, i), "x.js"); err != nil {
				t.Fatal(err)
			}
		}
	}
	create(5)
	before := handles()
	create(50)
	if after := handles(); after > before+10 {
		t.Fatalf("Go objects held by JS went from %d to %d in 50 hook runs", before, after)
	}
}

// Requests that await in turn each keep their $app.
func TestAppOfInterleavedAwaits(t *testing.T) {
	vm, _, h := gatedApp(t, VMConfig{}, `
		routerAdd("GET", "/{id}", async (e) => {
			const id = e.request.pathValue("id"), app = $app
			for (let i = 0; i < 20; i++) { await sleep.async(1); if ($app !== app) return e.string(200, id + " got another $app") }
			return e.string(200, id)
		})`)
	_ = vm
	var all []visit
	for i := range 20 {
		all = append(all, visitURL(h, fmt.Sprintf("/r%d", i)))
	}
	for i, v := range all {
		v.want(t, fmt.Sprintf("r%d", i))
	}
}

// Two transactions open at once (one on each database), whose hooks await in turn: each hook's $app is its own
// transaction's after every await.
func TestAppOfInterleavedTransactions(t *testing.T) {
	vm, _, h := gatedApp(t, VMConfig{}, `
		let turns = [], bad = []
		onRecordValidate(async (e) => {
			const id = e.record.get("title"), own = e.app
			for (let i = 0; i < 20; i++) {
				turns.push(id)
				if (!same($app, own) || !$app.isTransactional()) bad.push(id + i)
				await sleep.async(2)
			}
			if (!same($app, own)) bad.push(id + " end")
			e.next()
		}, "demo2")
		const rec = (tx, title) => new Record(tx.findCollectionByNameOrId("demo2"), { title })
		routerAdd("GET", "/data", async (e) => { await $app.runInTransaction.async((tx) => { tx.validate(rec(tx, "data")) }); return e.string(200, "ok") })
		routerAdd("GET", "/aux", async (e) => { await $app.auxRunInTransaction.async((tx) => { tx.validate(rec(tx, "aux")) }); return e.string(200, "ok") })`)
	if err := vm.Run(func(rt js.Runtime) error {
		return rt.Set("same", func(a, b core.App) bool { return a == b })
	}); err != nil {
		t.Fatal(err)
	}
	a, b := visitURL(h, "/data"), visitURL(h, "/aux")
	a.want(t, "ok")
	b.want(t, "ok")
	r, err := vm.RunString(`[bad.join() || "none", turns.filter((x, i) => i && x !== turns[i - 1]).length > 1].join(" ")`)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Export(); got != "none true" {
		t.Fatalf("got another $app at, and took turns: %v", got)
	}
}

// The engine reads what a job goes on to settle from QuickJS's own objects. This fails if a new libquickjs lays them
// out differently.
func TestContinuationHooks(t *testing.T) {
	vm := newVM(t, VMConfig{})
	var from []*owner
	mine, other := &owner{}, &owner{}
	if err := vm.Do(func() {
		vm.setNative("who", func(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
			from = append(from, vm.cur)
			return C.avm_undefined()
		})
		vm.cur = mine
		if err := vm.evalHere(`
			let go; const p = new Promise((r) => { go = r });
			(async () => { await p; who() })();
			p.then(who);
			(async () => { for await (const x of (async function* () { await p; who(); yield 1 })()) who() })();
			`, "a.js"); err != nil {
			t.Error(err)
		}
		vm.cur = other
		if err := vm.evalHere(`p.then(who); go()`, "b.js"); err != nil {
			t.Error(err)
		}
	}); err != nil {
		t.Fatal(err)
	}
	mines, others := 0, 0
	for _, o := range from {
		if o == mine {
			mines++
		} else if o == other {
			others++
		}
	}
	if mines != 4 || others != 1 || len(from) != 5 {
		t.Fatalf("%d of the first call, %d of the second, %d in all; want 4, 1, 5", mines, others, len(from))
	}
}

// ---- modules ----

// loadApp is hooksApp with a route per name that returns what its JS expression gives.
func loadApp(t *testing.T, routes map[string]string, files map[string]string) http.Handler {
	t.Helper()
	hooks := ""
	for name, code := range routes {
		hooks += fmt.Sprintf("routerAdd('GET', '/%s', async (e) => { let v; try { v = %s } catch (err) { v = 'threw ' + err.message } return e.string(200, String(v)) })\n", name, code)
	}
	all := map[string]string{"pb_hooks/x.pb.js": hooks}
	for name, code := range files {
		all["pb_hooks/lib/"+name] = code
	}
	return hooksApp(t, all)
}

// A module that throws while it loads isn't kept: the next require() runs it again, also one that was waiting.
func TestModuleThatThrows(t *testing.T) {
	h := loadApp(t, map[string]string{"m": `require("./lib/m.js").ok`}, map[string]string{
		"m.js": `globalThis.n = (globalThis.n ?? 0) + 1; exports.half = 1; sleep(150); if (n === 1) throw new Error("first time"); exports.ok = "ok" + n`,
	})
	first := visitURL(h, "/m")
	time.Sleep(50 * time.Millisecond)
	second := visitURL(h, "/m")
	first.want(t, "threw first time")
	second.want(t, "ok2")
	visitURL(h, "/m").want(t, "ok2")
}

// Modules that need each other: within one call they get what's exported so far, as in Node, and two calls that each
// load one of them don't wait for each other forever.
func TestModulesInACircle(t *testing.T) {
	cjs := map[string]string{
		"a.js": `exports.early = "a1"; sleep(100); const b = require("./b.js"); exports.v = "a:" + b.early`,
		"b.js": `exports.early = "b1"; sleep(100); const a = require("./a.js"); exports.v = "b:" + a.early`,
	}
	routes := map[string]string{"a": `require("./lib/a.js").v`, "b": `require("./lib/b.js").v`}
	t.Run("one call", func(t *testing.T) {
		h := loadApp(t, routes, cjs)
		visitURL(h, "/a").want(t, "a:b1")
		visitURL(h, "/b").want(t, "b:a1")
	})
	t.Run("two calls", func(t *testing.T) {
		h := loadApp(t, routes, cjs)
		a, b := visitURL(h, "/a"), visitURL(h, "/b")
		a.want(t, "a:b1")
		b.want(t, "b:a1")
	})
	t.Run("two calls, CommonJS and ES", func(t *testing.T) {
		h := loadApp(t, map[string]string{"a": `require("./lib/a.js").v`, "b": `(await import("./lib/b.mjs")).v`}, map[string]string{
			"a.js":  `exports.early = "a1"; sleep(100); exports.v = "a:" + (() => { try { return require("./b.mjs").v } catch (e) { return "circle" } })()`,
			"b.mjs": `sleep(100); const a = require("./lib/a.js"); export const v = "b:" + a.early`,
		})
		a, b := visitURL(h, "/a"), visitURL(h, "/b")
		for _, v := range []visit{a, b} {
			select {
			case r := <-v.done:
				if r.code != 200 || strings.Contains(r.body, "threw") {
					t.Fatalf("%+v", r)
				}
			case <-time.After(4 * time.Second):
				t.Fatal("they wait for each other")
			}
		}
	})
}

// An ES module that another request's import is still running for isn't handed on half loaded, also as a dependency.
// A module loaded before doesn't have to wait.
func TestImportDuringImport(t *testing.T) {
	h := loadApp(t, map[string]string{
		"slow":   `(await import("./lib/slow.mjs")).v`,
		"user":   `(await import("./lib/user.mjs")).v`,
		"loaded": `(await import("./lib/loaded.mjs")).v`,
		"tla":    `(await import("./lib/tla.mjs")).v`,
	}, map[string]string{
		"slow.mjs":   `sleep(300); export const v = "slow"`,
		"user.mjs":   `import { v as s } from "./slow.mjs"; export const v = "user of " + s`,
		"loaded.mjs": `export const v = "loaded"`,
		"tla.mjs":    `const x = await sleep.async(20).then(() => "late"); export const v = x`,
	})
	visitURL(h, "/loaded").want(t, "loaded")
	slow := visitURL(h, "/slow")
	time.Sleep(50 * time.Millisecond)
	start := time.Now()
	user, tla, tla2 := visitURL(h, "/user"), visitURL(h, "/tla"), visitURL(h, "/tla")
	visitURL(h, "/loaded").want(t, "loaded")
	if d := time.Since(start); d > 150*time.Millisecond {
		t.Errorf("a loaded module took %s", d)
	}
	slow.want(t, "slow")
	user.want(t, "user of slow")
	tla.want(t, "late")
	tla2.want(t, "late")
}

// The top level of a module goes on when the client of the request that imported it first leaves: the module is
// everyone's.
func TestModuleOutlivesItsRequest(t *testing.T) {
	h := loadApp(t, map[string]string{"m": `(await import("./lib/m.mjs")).v`, "warm": "1"}, map[string]string{
		"m.mjs": `await sleep.async(150); await sleep.async(1); export const v = "loaded"`,
	})
	visitURL(h, "/warm").want(t, "1")
	first := visitURL(h, "/m")
	time.Sleep(50 * time.Millisecond)
	first.leave()
	<-first.done
	visitURL(h, "/m").want(t, "loaded")
}
