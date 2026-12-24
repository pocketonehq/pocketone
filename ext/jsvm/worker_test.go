package jsvm

import (
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func workerVM(t testing.TB, cfg VMConfig) (*VM, *[]string) {
	t.Helper()
	dir, err := filepath.Abs("testdata/worker")
	if err != nil {
		t.Fatal(err)
	}
	vm, lines := nodeVMWith(t, dir, cfg)
	if err := vm.Eval(`
		const ask = (w, data, transfer) => new Promise((resolve, reject) => {
			w.onmessage = (e) => resolve(e.data)
			w.onerror = (e) => reject(e.error)
			w.postMessage(data, transfer)
		})
		const failed = (p) => p.then((v) => "no error: " + v, (e) => e.name + ": " + e.message)
		const echo = () => new Worker("./echo.mjs")
	`, "ask.js"); err != nil {
		t.Fatal(err)
	}
	return vm, lines
}

func TestMessagesMatchNode(t *testing.T) {
	vm, lines := workerVM(t, VMConfig{})
	runFinished(t, vm, `require("./cases.cjs")`)
	compareLines(t, *lines, "testdata/worker/cases.golden")
}

func TestWorker(t *testing.T) {
	vm, lines := workerVM(t, VMConfig{})
	start := time.Now()
	runFinished(t, vm, `globalThis.__finished = (async () => {
		const w = echo()
		__print(JSON.stringify(await ask(w, { a: [1, "é"], m: "x".repeat(5) })))
		__print((await ask(w, new Map([[1, 2]]))).get(1))
		for (const cmd of ["throw", "reject", "later"]) __print(await failed(ask(w, { cmd })))
		__print(await ask(w, { cmd: "eval", code: "[typeof $app, typeof $os, typeof require, typeof fetch, typeof Worker, name, self === globalThis, self instanceof DedicatedWorkerGlobalScope, typeof process.env.HOME, typeof __port, typeof __startWorker].join()" }))
		const { port1, port2 } = new MessageChannel()
		const answer = new Promise((r) => (port1.onmessage = (e) => r(e.data)))
		w.postMessage({ cmd: "ports" }, [port2])
		port1.postMessage("a port")
		__print(await answer)
		__print(await ask(w, { module: new WebAssembly.Module(require("fs").readFileSync(__hooks + "/../wasm/spin.wasm")) }))
		__print(await ask(w, { cmd: "close" }))
		await new Promise((r) => { w.onmessage = (e) => r(__print(e.data)) })
		__print(await failed(ask(new Worker("missing.mjs"), 1)))
		__print(await ask(new Worker("slow.mjs"), "early"))
		__print(await ask(new Worker("first.mjs"), "for the top level"))
		try { new Worker("https://example.com/x.js") } catch (e) { __print(e.name) }
		const spinning = echo()
		spinning.postMessage({ cmd: "spin" })
		await new Promise((r) => setTimeout(r, 100))
		spinning.terminate()
		spinning.postMessage(1)
		__print(await ask(new Worker(new URL("file://" + __hooks + "/echo.mjs"), { type: "module", name: "n" }), { cmd: "eval", code: "name" }))
	})()`)
	want := []string{
		`{"a":[1,"é"],"m":"xxxxx"}`, "2",
		"RangeError: thrown in the worker", "TypeError: rejected in the worker", "Error: thrown by a timer",
		"undefined,undefined,function,function,function,,true,true,string,undefined,undefined",
		"worker got a port", "0", "last", "after close, same task",
		"Error: Cannot find module './missing.mjs'", "slow got early", "first got for the top level", "SecurityError", "n",
	}
	for i, l := range *lines {
		if i >= len(want) || !strings.HasPrefix(l, want[i]) {
			t.Errorf("line %d: %s", i, l)
		}
	}
	if len(*lines) != len(want) {
		t.Errorf("%d lines", len(*lines))
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("took %s", took)
	}
}

// An app's own JS and its workers have one memory limit, and what a worker had is free once it ended. (The allocator rounds
// large blocks up to a power of two: 20 MB takes 32.)
func TestWorkersShareTheMemoryLimit(t *testing.T) {
	const mb = 1 << 20
	before := liveWorkers.Load()
	vm, lines := workerVM(t, VMConfig{MemoryLimit: 64 * mb})
	runFinished(t, vm, `globalThis.__finished = (async () => {
		const mb = 1 << 20
		const a = echo(), b = echo()
		__print(await ask(a, { cmd: "hold", n: 20 * mb }) / mb)
		__print(await failed(ask(b, { cmd: "hold", n: 40 * mb })))
		__print(await ask(b, "still there"))
		__print(await failed(ask(b, { cmd: "fill" })))
		// the app's own part is still there
		__print(new Uint8Array(12 * mb).length / mb)
		__print(await ask(b, "after fill"))
		a.terminate(); b.terminate()
	})()`)
	waitFor(t, "the workers to end", func() bool { return liveWorkers.Load() == before })
	runFinished(t, vm, `globalThis.__finished = (async () => {
		const mb = 1 << 20
		globalThis.big = new Uint8Array(30 * mb) // all of it again
		__print(big.length / mb)
		const c = echo()
		__print(await failed(ask(c, { cmd: "hold", n: 20 * mb })))
		c.terminate()
	})()`)
	want := []string{"20", "", "still there", "", "12", "after fill", "30", ""}
	for i, l := range *lines {
		if want[i] == "" {
			if !strings.Contains(l, "out of memory") && !strings.Contains(l, "Array buffer allocation failed") {
				t.Errorf("line %d: %s", i, l)
			}
		} else if l != want[i] {
			t.Errorf("line %d: %s, want %s", i, l, want[i])
		}
	}
	if len(*lines) != len(want) {
		t.Fatalf("%d lines", len(*lines))
	}
	// the numbers add up: what no VM has leased, and this one's lease
	waitFor(t, "the workers' memory", func() bool {
		ok := false
		if err := vm.Do(func() { vm.trimLease(); ok = vm.shared.free.Load()+vm.lease == vm.cfg.MemoryLimit }); err != nil {
			t.Fatal(err)
		}
		return ok
	})
}

// A worker made in a call ends with it; one made at the top level ends with the VM, even in the middle of a computation.
func TestWorkerEndsWithItsMaker(t *testing.T) {
	vm, _ := workerVM(t, VMConfig{})
	runFinished(t, vm, `
		globalThis.hook = async () => { const w = echo(); await ask(w, 1); w.postMessage({ cmd: "spin" }) }
		globalThis.top = echo()
		globalThis.__finished = ask(top, 1)`)
	running := func() int { return int(liveWorkers.Load()) }
	before := running()
	var hook *jsRef
	if err := vm.Do(func() { hook = vm.globalRef("hook") }); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.CallRef(hook, nil, reflect.TypeFor[func()]()); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the call's worker to end", func() bool { return running() == before })
	runFinished(t, vm, `globalThis.__finished = ask(top, 2).then(() => { top.postMessage({ cmd: "spin" }) })`)
	time.Sleep(50 * time.Millisecond)
	start := time.Now()
	vm.Close()
	if took := time.Since(start); took > time.Second {
		t.Errorf("closing took %s", took)
	}
	waitFor(t, "the top level's worker to end", func() bool { return running() == before-1 })
}

// Comlink, the usual way to call a worker's functions, works from npm: here sql.js runs in the worker.
func TestWorkerWithComlink(t *testing.T) {
	dir := npmDir(t)
	writeFiles(t, dir, map[string]string{"db.mjs": `
		import * as Comlink from "comlink"
		import initSqlJs from "sql.js"
		const SQL = await initSqlJs()
		class Database {
			#db = new SQL.Database()
			run(sql) { this.#db.run(sql) }
			async rows(sql, each) { for (const [row] of this.#db.exec(sql)[0].values) await each(row) }
		}
		Comlink.expose(Database)
	`})
	vm, lines := nodeVM(t, dir)
	runFinished(t, vm, `globalThis.__finished = (async () => {
		const Comlink = require("comlink")
		const worker = new Worker("db.mjs")
		const db = await new (Comlink.wrap(worker))()
		await db.run("create table t (a); insert into t values ('x'), ('é')")
		await db.rows("select a from t", Comlink.proxy((row) => { __print(row) }))
		await db.run("nonsense").catch((e) => __print(e.message))
		worker.terminate()
	})()`)
	if got := strings.Join(*lines, "|"); got != `x|é|near "nonsense": syntax error` {
		t.Error(got)
	}
}

// In an app: a route waits for a worker while others run, the worker's events reach $app, and it ends with the request.
func TestWorkerInRoutes(t *testing.T) {
	_, h, err := esmAppWith(t, nil, map[string]string{
		"pb_hooks/lib/sum.mjs": `self.onmessage = (e) => { let n = 0; for (let i = 0; i < e.data; i++) n += i % 7; postMessage(n) }`,
		"pb_hooks/main.pb.mjs": `
			const sum = (n) => new Promise((resolve, reject) => {
				const w = new Worker(new URL("./lib/sum.mjs", import.meta.url), { type: "module" })
				w.onmessage = (e) => resolve([e.data, $app.findCollectionByNameOrId("demo2").name])
				w.onerror = (e) => reject(e.error)
				w.postMessage(n)
			})
			routerAdd("GET", "/sum", async (e) => e.json(200, await sum(300000)))
			routerAdd("GET", "/small", (e) => e.string(200, "small"))`,
		"pb_hooks/plain.pb.js": `
			routerAdd("GET", "/plain", async (e) => {
				const w = new Worker("./lib/sum.mjs")
				const n = await new Promise((r) => { w.onmessage = (m) => r(m.data); w.postMessage(8) })
				return e.string(200, String(n))
			})`,
	})
	if err != nil {
		t.Fatal(err)
	}
	before := liveWorkers.Load()
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			if code, body := get(t, h, "GET", "/sum"); code != 200 || strings.TrimSpace(body) != `[899997,"demo2"]` {
				t.Errorf("%d %s", code, body)
			}
		})
	}
	waitFor(t, "the workers to start", func() bool { return liveWorkers.Load() > before })
	if _, body := get(t, h, "GET", "/small"); body != "small" {
		t.Error(body)
	}
	wg.Wait()
	if code, body := get(t, h, "GET", "/plain"); code != 200 || body != "21" {
		t.Errorf("%d %s", code, body)
	}
	waitFor(t, "the workers to end", func() bool { return liveWorkers.Load() == before })
}
