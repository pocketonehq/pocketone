package jsvm

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// import and require() of a .wasm file: a WASI program gives run and runJSON, any other file what it exports.
func TestWasmFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, b []byte) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for to, from := range map[string]string{
		"echo.wasm": "testdata/wasmfile/echo.wasm", "reactor.wasm": "testdata/wasmfile/reactor.wasm", "alone/lib.wasm": "testdata/wasmfile/lib.wasm",
		"node_modules/lib/lib_bg.wasm": "testdata/wasmfile/lib.wasm",
		"markdown.pb.wasm":             "wasm/example/markdown/markdown.pb.wasm", "stats.pb.wasm": "wasm/example/stats-tinygo/stats.pb.wasm",
	} {
		b, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		write(to, b)
	}
	write("node_modules/lib/package.json", []byte(`{"name":"lib","type":"module","main":"lib.js"}`))
	write("node_modules/lib/lib.js", []byte(`import * as wasm from "./lib_bg.wasm"; export const answer = (n) => wasm.run(n)`))
	write("node_modules/lib/lib_bg.js", []byte(`export const twice = (n) => n * 2`))
	write("bad.wasm", []byte("not wasm"))
	write("worker.mjs", []byte(`import { run } from "./echo.wasm"; self.onmessage = (e) => postMessage(run(e.data))`))
	write("main.mjs", []byte(`
		import { run, runJSON, module } from "./markdown.pb.wasm"
		import stats from "./stats.pb.wasm"
		import * as echo from "./echo.wasm"
		import { ready } from "./reactor.wasm"
		import { answer } from "lib"
		const thrown = (f) => { try { f() } catch (e) { return e } }

		__print(run("# Hello").trim())
		__print(module instanceof WebAssembly.Module)
		const next = stats.runJSON({ state: null, values: [1, 3] }, "add")
		__print(JSON.stringify(stats.runJSON(next, "report")))
		__print(echo.run("text") + echo.run(new Uint8Array([104, 105])) + echo.run() + "|")
		__print(JSON.stringify(echo.runJSON({ a: ["é"] })))
		const e = thrown(() => stats.run("{}", "nope"))
		__print([e.message.startsWith("stats: "), e.status, e.stdout === "", e.stderr.includes("nope")].join())
		__print([ready(), answer(4)].join())
		__print(require("./echo.wasm") === echo.default)

		__print(thrown(() => require("./echo")).code)
		for (let i = 0; i < 2; i++) __print(thrown(() => require("./bad.wasm")).name) // it isn't kept half loaded
		__print(thrown(() => require("./alone/lib.wasm")).message.startsWith("Cannot find module './lib_bg.js'"))
		await import("./bad.wasm").catch((e) => __print(e.name))

		const w = new Worker("worker.mjs")
		__print(await new Promise((done, fail) => { w.onmessage = (e) => done(e.data); w.onerror = (e) => fail(e.error); w.postMessage("from a worker") }))
		w.terminate()
	`))
	vm, lines := nodeVMWith(t, dir, VMConfig{TaskBudget: time.Minute, TaskWall: time.Minute, WaitTimeout: time.Minute}) // -race compiles slowly
	runFinished(t, vm, `globalThis.__finished = import("./main.mjs")`)
	want := []string{
		"<h1>Hello</h1>", "true", `{"count":2,"max":3,"mean":2,"min":1,"stddev":1}`, "texthi|", `{"a":["é"]}`, "true,1,true,true", "1,9", "true",
		"MODULE_NOT_FOUND", "CompileError", "CompileError", "true", "CompileError", "from a worker",
	}
	for i := range max(len(want), len(*lines)) {
		got, w := "(nothing)", "(nothing)"
		if i < len(*lines) {
			got = (*lines)[i]
		}
		if i < len(want) {
			w = want[i]
		}
		if got != w {
			t.Errorf("line %d: %s, want %s", i, got, w)
		}
	}
}
