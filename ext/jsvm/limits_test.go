package jsvm

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// What one app can hold on to is bounded: these are ways past the memory limit, the time limits or the open-file limits
// that were closed.

const wasmLoad = `
	const mod = (b64) => new WebAssembly.Module(Buffer.from(b64, "base64"))
	const make = (m, imports) => new WebAssembly.Instance(m, imports).exports
	const refused = (f) => { try { f(); return "not refused" } catch (e) { return e.name + ": " + e.message } }
	const leb = (n) => { const o = []; do { let b = n & 127; n >>>= 7; if (n) b |= 128; o.push(b) } while (n); return o }
	const section = (id, ...parts) => { const b = Buffer.concat(parts.map((p) => Buffer.from(p))); return Buffer.concat([Buffer.from([id, ...leb(b.length)]), b]) }
	const wasm = (...sections) => new WebAssembly.Module(Buffer.concat([Buffer.from([0, 0x61, 0x73, 0x6d, 1, 0, 0, 0, 1, 4, 1, 0x60, 0, 0]), ...sections]))
	// tgrow: g() grows its table by 2 M; startgrow: its start function grows it by 40 M; deep: r(n) recurses n deep, n(n) then calls js
	const tgrow = mod("AGFzbQEAAAABCAJgAABgAAF/AwMCAAEEBAFwAAEHBQEBZwABCQUBAwABAAoRAgIACwwA0gBBgIn6APwPAAs=")
	const startgrow = mod("AGFzbQEAAAABBAFgAAADAgEABAQBcAABCAEACQUBAwABAAoPAQ0A0gBBgLSJE/wPABoL")
	const deep = mod("AGFzbQEAAAABCQJgAABgAX8BfwIIAQFlAmpzAAADAwIBAQcJAgFyAAEBbgACCi8CFQAgAEUEQEEBDwsgAEEBaxABQQFqCxcAIABFBEAQAEEBDwsgAEEBaxACQQFqCw==")
`

func limitsVM(t *testing.T, cfg VMConfig) (*VM, *[]string, string) {
	t.Helper()
	dir := t.TempDir()
	vm, lines := nodeVMWith(t, dir, cfg)
	if err := vm.Eval(wasmLoad, "load.js"); err != nil {
		t.Fatal(err)
	}
	return vm, lines, dir
}

// goMB is what the VM counts for Go memory.
func goMB(vm *VM) (n int64) {
	_ = vm.Do(func() { n = vm.goBytes >> 20 })
	return n
}

func TestWebAssemblyStaysInTheLimit(t *testing.T) {
	vm, _, _ := limitsVM(t, VMConfig{TaskBudget: time.Minute, TaskWall: time.Minute})
	evalBool(t, vm, `globalThis.grown = 0; const all = []; for (let i = 0; i < 40; i++) all.push(make(tgrow)); for (const e of all) if (e.g() >= 0) grown++; grown * 16 < 64`)
	evalBool(t, vm, `make(startgrow) && true`)
	if n := goMB(vm); n > 48 {
		t.Errorf("tables take %d MB", n)
	}
	// passive elements, kept by the module and by each instance
	evalBool(t, vm, `/memory/.test(refused(() => { const n = 2_000_000; wasm(section(3, [1, 0]), section(9, [1, 1, 0], leb(n), Buffer.alloc(n)), section(10, [1, 2, 0, 0x0b])) }))`)
	// each nested call into WebAssembly has a stack of its own
	evalBool(t, vm, `let depth = 0; const nested = make(deep, { e: { js() { if (++depth < 8) nested.n(1_000_000) } } }); /Maximum call stack/.test(refused(() => nested.n(1_000_000)))`)
	evalBool(t, vm, `make(deep, { e: { js() {} } }).r(1000) === 1001`)
	// exnref, which wazero can't hold safely
	evalBool(t, vm, `/^CompileError/.test(refused(() => mod("AGFzbQEAAAABBQFgAAFpAwIBAAoGAQQA0GkL")))`)
}

// A call's stack is Go memory that isn't counted: wazero ends it at 4 MB (stack-limit.patch in pocketone.dev/wazero).
func TestWebAssemblyStackIsSmall(t *testing.T) {
	vm, _, _ := limitsVM(t, VMConfig{})
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	evalBool(t, vm, `/Maximum call stack/.test(refused(() => make(deep, { e: { js() {} } }).r(100_000_000)))`)
	runtime.ReadMemStats(&after)
	if n := (after.TotalAlloc - before.TotalAlloc) >> 20; n > 32 { // every size it grew through
		t.Errorf("took %d MB", n)
	}
	if !wasmCompiled {
		return // the interpreter's limit is 2000 calls
	}
	evalBool(t, vm, `make(deep, { e: { js() {} } }).r(20_000) === 20_001`)
}

func TestWebAssemblyCompileTime(t *testing.T) {
	vm, _, _ := limitsVM(t, VMConfig{TaskBudget: time.Second, TaskWall: 500 * time.Millisecond})
	loops := `const loops = (n) => Buffer.concat([Buffer.from([0]), Buffer.alloc(3 * n, Buffer.from([3, 0x40, 0x0b])), Buffer.from([0x0b])]);
		const funcs = (count, body) => wasm(section(3, leb(count), Buffer.alloc(count)), section(10, leb(count), ...Array(count).fill(Buffer.concat([Buffer.from(leb(body.length)), body]))));`
	if err := vm.Eval(loops, "loops.js"); err != nil {
		t.Fatal(err)
	}
	evalBool(t, vm, `funcs(2, loops(500)) && true`)
	evalBool(t, vm, `/more than 10000 blocks/.test(refused(() => funcs(1, loops(20_000))))`)
	start := time.Now()
	if err := vm.Eval(`funcs(400, loops(3000))`, "slow.js"); err == nil {
		t.Error("compiled past the time limit")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("stopped after %s", d)
	}
}

func TestExternrefArgumentsStay(t *testing.T) {
	vm, _, _ := limitsVM(t, VMConfig{})
	evalBool(t, vm, `
		const code = Buffer.from("AGFzbQEAAAABBwFgAm9/AW8DAgEABwYBAmlkAAAKBgEEACAACw==", "base64")
		const id = make(new WebAssembly.Module(code)).id, other = make(new WebAssembly.Module(code)).id, o = {}
		id(o, { valueOf() { for (let i = 0; i < 600; i++) other({}, 0); return 1 } }) === o`)
}

// One object that comes up many times is looked at once.
func TestMessageOfSharedObjects(t *testing.T) {
	vm, _, _ := limitsVM(t, VMConfig{TaskBudget: 2 * time.Second})
	evalBool(t, vm, `let o = {}; for (let i = 0; i < 60; i++) o = { a: o, b: o }; new MessageChannel().port1.postMessage(o); true`)
	evalBool(t, vm, `const same = { n: 1 }, many = structuredClone(Array(500).fill(same)); many[0] !== same && many[0] === many[499]`)
}

func TestCopiesAreCounted(t *testing.T) {
	vm, _, dir := limitsVM(t, VMConfig{})
	if err := os.WriteFile(filepath.Join(dir, "big.bin"), make([]byte, 4<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, code := range map[string]string{
		"cipher text": `const x = c.createCipheriv("aes-256-gcm", new Uint8Array(32), new Uint8Array(12)); for (let i = 0; i < 30; i++) x.update(buf)`,
		"cipher aad":  `const x = c.createCipheriv("aes-256-gcm", new Uint8Array(32), new Uint8Array(12)); for (let i = 0; i < 30; i++) x.setAAD(buf)`,
		"keys":        `const all = []; for (let i = 0; i < 30; i++) all.push(c.createSecretKey(buf))`,
		"zlib":        `const all = []; for (let i = 0; i < 30; i++) { const z = require("zlib").createInflateRaw({ dictionary: buf }); z.write(Buffer.from([1])); all.push(z) }`,
	} {
		if err := vm.Eval(`{ const c = require("crypto"), buf = new Uint8Array(4 << 20); `+code+` }`, "copies.js"); err == nil || !strings.Contains(err.Error(), "memory") {
			t.Errorf("%s: %v", name, err)
		}
		vm.GC()
	}
	// many reads at once wait for each other
	runFinished(t, vm, `globalThis.__finished = (async () => {
		const fs = require("fs"), fd = fs.openSync(__hooks + "/big.bin"), b = new Uint8Array(4 << 20)
		const read = () => new Promise((r) => fs.read(fd, b, 0, b.length, 0, (e, n) => r(e ?? n)))
		const got = await Promise.all(Array.from({ length: 50 }, read))
		if (!got.every((n) => n === b.length)) throw new Error(String(got.find((n) => n !== b.length)))
		fs.closeSync(fd)
	})()`)
	if n := goMB(vm); n > 1 {
		t.Errorf("%d MB still counted", n)
	}
}

func TestOpenThingsAreTheApps(t *testing.T) {
	vm, lines, dir := limitsVM(t, VMConfig{})
	writeFiles(t, dir, map[string]string{"fd.mjs": `import fs from "node:fs"; let n = 0; try { for (;;) { fs.openSync("` + dir + `/fd.mjs"); n++ } } catch (e) { postMessage([n, e.code]) }`})
	runFinished(t, vm, `globalThis.__finished = (async () => {
		const start = () => new Promise((r) => { const w = new Worker("./fd.mjs"); w.onmessage = (e) => r(e.data); (globalThis.ws ??= []).push(w) })
		const got = [await start(), await start()]
		__print(JSON.stringify(got))
	})()`)
	if want := []string{`[[256,"EMFILE"],[0,"EMFILE"]]`}; !slices.Equal(*lines, want) {
		t.Errorf("got %q", *lines)
	}
}

func TestOpenResponsesAreBounded(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("x"))
		_ = http.NewResponseController(w).Flush()
		<-r.Context().Done()
	}))
	defer s.Close()
	vm, _, _ := limitsVM(t, VMConfig{})
	vm.HTTPClient = &http.Client{Transport: &http.Transport{}}
	runFinished(t, vm, fmt.Sprintf(`globalThis.__finished = (async () => {
		const open = [], url = %q
		let err
		while (!err && open.length < 600) {
			const got = await Promise.allSettled(Array.from({ length: 50 }, () => fetch(url)))
			for (const r of got) r.status === "fulfilled" ? open.push(r.value) : (err = r.reason)
		}
		if (open.length !== 512 || !/too many responses/.test(String(err?.cause))) throw new Error(open.length + " " + err?.cause)
		await Promise.all(open.map((r) => r.body.cancel()))
		await new Promise((r) => setTimeout(r, 100))
		await (await fetch(url)).body.cancel()
	})()`, s.URL))
}

// A worker whose maker has ended already ends too.
func TestWorkerAfterItsMaker(t *testing.T) {
	vm, _, dir := limitsVM(t, VMConfig{})
	vm.Log, vm.uncaught = func(...any) {}, func(error) {}
	writeFiles(t, dir, map[string]string{"nop.mjs": ""})
	o := &owner{}
	o.end()
	for range 100 {
		_ = vm.Do(func() {
			vm.cur = o
			_ = vm.evalHere(`for (let i = 0; i < 10; i++) new Worker("./nop.mjs")`, "late.js")
			vm.cur = nil
		})
	}
	done := make(chan struct{})
	go func() { vm.workers.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("workers still run")
	}
}

// A port with a message on its way to this VM, sent on to a worker, gives it the message.
func TestPortMovesWithItsMessages(t *testing.T) {
	vm, lines, dir := limitsVM(t, VMConfig{})
	writeFiles(t, dir, map[string]string{"w.mjs": `onmessage = (e) => { e.ports[0].onmessage = (m) => postMessage(m.data) }`})
	runFinished(t, vm, `globalThis.__finished = (async () => {
		const w = new Worker("./w.mjs"), { port1, port2 } = new MessageChannel()
		const got = new Promise((r) => (w.onmessage = (e) => r(e.data)))
		port1.onmessage = () => {}
		port2.postMessage("first")
		w.postMessage(null, [port1])
		const start = Date.now()
		while (Date.now() - start < 300);
		__print(await got)
	})()`)
	if !slices.Equal(*lines, []string{"first"}) {
		t.Errorf("got %q", *lines)
	}
}

// A WASI program sets a file's times.
func TestWASISetsTimes(t *testing.T) {
	vm, _, dir := limitsVM(t, VMConfig{})
	writeFiles(t, dir, map[string]string{"tgrow.wat": "x"})
	evalBool(t, vm, `
		const { WASI } = require("node:wasi")
		WASI.run(mod("AGFzbQEAAAABDwJgB39/f39+fn8Bf2AAAAIyARZ3YXNpX3NuYXBzaG90X3ByZXZpZXcxF3BhdGhfZmlsZXN0YXRfc2V0X3RpbWVzAAADAgEBBQMBAAEGBgF/AUF/CwcXAwZtZW1vcnkCAAFyAwAGX3N0YXJ0AAEKGgEYAEEDQQFBAEEJQgBCgJTr3ANBBBAAJAALCw8BAEEACwl0Z3Jvdy53YXQ="), { preopens: { "/": __hooks } })
		require("fs").statSync(__hooks + "/tgrow.wat").mtimeMs === 1000`)
}
