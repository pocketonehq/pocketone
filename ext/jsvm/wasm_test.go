package jsvm

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// wasmCompiled is whether wazero compiles for this platform; elsewhere it interprets.
const wasmCompiled = runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64"

func wasmTestVM(t testing.TB, cfg VMConfig) (*VM, *[]string) {
	t.Helper()
	dir, err := filepath.Abs("testdata/wasm")
	if err != nil {
		t.Fatal(err)
	}
	vm, lines := nodeVMWith(t, dir, cfg)
	if err := vm.Eval(`
		const load = (name, imports) => new WebAssembly.Instance(new WebAssembly.Module(require("fs").readFileSync(__hooks + "/" + name + ".wasm")), imports).exports
	`, "load.js"); err != nil {
		t.Fatal(err)
	}
	return vm, lines
}

// The WebAssembly API does what Node's does, compiled and interpreted.
func TestWebAssemblyMatchesNode(t *testing.T) {
	for _, interpret := range []bool{false, true} {
		vm, lines := wasmTestVM(t, VMConfig{})
		vm.wasmInterpret = interpret
		runFinished(t, vm, `require("./cases.cjs")`)
		compareLines(t, *lines, "testdata/wasm/cases.golden")
	}
}

func evalBool(t *testing.T, vm *VM, code string) {
	t.Helper()
	r, err := vm.RunString(code)
	if err != nil {
		t.Fatalf("%s: %v", code, err)
	}
	if r.Export() != true {
		t.Fatalf("%s = %v", code, r.Export())
	}
}

// Compiled code that runs past the time limit stops, however it computes, and takes nothing with it but its instance.
func TestWebAssemblyTimeLimit(t *testing.T) {
	vm, _ := wasmTestVM(t, VMConfig{TaskBudget: 200 * time.Millisecond})
	if err := vm.Eval(`
		var a = load("spin", { env: { f() {} } }), b = load("spin", { env: { f() { a.spin() } } }), c = load("spin", { env: { f() {} } })
		var caught = false
	`, "a.js"); err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"a.spin()", "b.call()", "b.spinCalls()", `load("spinstart")`, `c.spinCalls()`} {
		if code == "b.spinCalls()" { // the first two stopped b's import, but not b
			if err := vm.Eval(`b = load("spin", { env: { f() {} } })`, "b.js"); err != nil {
				t.Fatal(err)
			}
		}
		start := time.Now()
		err := vm.Eval("try { "+code+" } catch (e) { caught = true } finally { caught = true }", "spin.js")
		if took := time.Since(start); took > 3*time.Second {
			t.Errorf("%s took %s", code, took)
		}
		if code == "b.call()" { // a was stopped before, so this only fails
			continue
		}
		if err == nil || !strings.Contains(err.Error(), "interrupted") {
			t.Errorf("%s: %v", code, err)
		}
	}
	r, err := vm.RunString(`try { a.one() } catch (e) { e.name + ": " + e.message }`)
	if err != nil || !strings.HasPrefix(r.String(), "RuntimeError: this WebAssembly instance was stopped") {
		t.Errorf("a stopped instance: %v %v", r, err)
	}
	evalBool(t, vm, `load("spin", { env: { f() {} } }).one() === 1`)
}

// Instances nobody has any more are closed, also when they and their imports refer to each other.
func TestWebAssemblyCollected(t *testing.T) {
	vm, _ := wasmTestVM(t, VMConfig{MemoryLimit: 16 << 20})
	before := vm.goBytes
	for range 5 {
		if err := vm.Eval(`
			for (let i = 0; i < 300; i++) {
				const own = {}
				own.e = load("spin", { env: { f() { return own.e } } })
				new Uint8Array(own.e.memory.buffer)[i] = 1
				own.e.memory.grow(10)
				own.b = own.e.memory.buffer
				const memory = new WebAssembly.Memory({ initial: 1 }), table = new WebAssembly.Table({ element: "anyfunc", initial: 1 })
				const o = load("other", { a: { memory, table, add: globalThis.adder ??= makeAdder(), js() { return table } } })
				if (table.get(0)(5, 3) !== 2 || o.sum3(1, 2, 3) !== 6) throw new Error("wrong")
			}
			function makeAdder() { return load("main", { env: { log() {}, pair() {}, base: 1, counter: new WebAssembly.Global({ value: "i32", mutable: true }), table: new WebAssembly.Table({ element: "anyfunc", initial: 2 }), keep() {} } }).add }
		`, "loop.js"); err != nil {
			t.Fatal(err)
		}
	}
	vm.GC()
	if n := len(vm.wasm.insts); n > 10 {
		t.Errorf("%d instances left", n)
	}
	if left := vm.goBytes - before; left > 2<<20 {
		t.Errorf("%d bytes left", left)
	}
	wasmBuffers.mu.Lock()
	defer wasmBuffers.mu.Unlock()
	if n := len(wasmBuffers.m); n > 2 {
		t.Errorf("%d buffers left", n)
	}
}

// A module's memory counts toward the app's limit, and running into it leaves the app working.
func TestWebAssemblyMemoryLimit(t *testing.T) {
	vm, _ := wasmTestVM(t, VMConfig{MemoryLimit: 16 << 20})
	evalBool(t, vm, `
		var s = load("spin", { env: { f() {} } }), n = 0
		while (s.grow(16) >= 0) n++
		n > 8 && n < 16`)
	r, err := vm.RunString(`try { new WebAssembly.Memory({ initial: 100 }) } catch (e) { String(e) }`)
	if err != nil || !strings.HasPrefix(r.String(), "RangeError") {
		t.Errorf("%v %v", r, err)
	}
	evalBool(t, vm, `s = null; new WebAssembly.Memory({ initial: 100 }).buffer.byteLength === 6553600`)
	evalBool(t, vm, `s = new WebAssembly.Table({ element: "externref", initial: 1 }); let g = 0; try { for (;;) { s.grow(100000); g++ } } catch (e) { e instanceof RangeError && g > 1 && g < 21 }`)
}

// While an import waits for Go, other JS runs, but not in the same instance.
func TestWebAssemblyImportWaits(t *testing.T) {
	vm, _ := wasmTestVM(t, VMConfig{})
	entered, release := make(chan struct{}), make(chan struct{})
	if err := vm.Do(func() {
		v, err := vm.toJS(reflect.ValueOf(func() { close(entered); <-release }))
		if err != nil {
			t.Fatal(err)
		}
		vm.setGlobal("wait", vm.blockingFuncs(v))
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`var order = [], w = load("spin", { env: { f() { wait(); order.push("import") } } }), x = load("spin", { env: { f() {} } })`, "w.js"); err != nil {
		t.Fatal(err)
	}
	first, second := make(chan error, 1), make(chan error, 1)
	go func() { first <- vm.Eval(`w.call(); order.push("first")`, "1.js") }()
	<-entered
	evalBool(t, vm, `x.one() === 1`)
	go func() { second <- vm.Eval(`w.one(); order.push("second")`, "2.js") }()
	select {
	case <-second:
		t.Fatal("it was entered twice")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	for _, c := range []chan error{first, second} {
		if err := <-c; err != nil {
			t.Fatal(err)
		}
	}
	evalBool(t, vm, `order.join() === "import,first,second"`)
}

// node:wasi runs a program as Node's does, but never lets it out of the folders it was given.
func TestWASIMatchesNode(t *testing.T) {
	dir, err := filepath.Abs("testdata/wasi")
	if err != nil {
		t.Fatal(err)
	}
	vm, lines := nodeVM(t, dir)
	if err := vm.Do(func() { BindCore(vm) }); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`require("./cases.cjs")`, "main.pb.js"); err != nil {
		t.Fatal(err)
	}
	compareLines(t, *lines, "testdata/wasi/cases.golden")

	evalBool(t, vm, `
		const { WASI } = require("wasi")
		const prog = new WebAssembly.Module(require("fs").readFileSync(__hooks + "/prog.wasm"))
		const upper = WASI.run(prog, { args: ["prog", "upper"], input: "abc é", encoding: "utf8" })
		const left = WASI.run(prog, { args: ["prog", "exit", "4"] })
		let crash
		try { WASI.run(prog, { args: ["prog", "crash"], encoding: "utf8" }) } catch (e) { crash = e }
		upper.status === 0 && upper.stdout === "ABC é" && upper.stderr === "" &&
			left.status === 4 && Buffer.isBuffer(left.stderr) && left.stderr.toString() === "leaving" &&
			crash instanceof WebAssembly.RuntimeError && crash.stderr === "about to crash\n"`)
}

// A module compiled once loads from the cache folder after a restart; files nobody wrote for long, and the oldest past
// the size limit, go.
func TestWebAssemblyCache(t *testing.T) {
	if !wasmCompiled {
		t.Skip("the interpreter has nothing to cache")
	}
	dir := t.TempDir()
	files := func() map[string]time.Time {
		got := map[string]time.Time{}
		_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				info, _ := d.Info()
				got[p] = info.ModTime()
			}
			return err
		})
		return got
	}
	use := func() {
		vm, _ := wasmTestVM(t, VMConfig{})
		vm.WasmCacheDir = func() (string, error) { return dir, nil }
		evalBool(t, vm, `load("spin", { env: { f() {} } }).one() === 1`)
		vm.Close()
	}
	use()
	first := files()
	if len(first) != 1 {
		t.Fatalf("%d files in the cache", len(first))
	}
	wasmCachesMu.Lock()
	delete(wasmCaches, dir) // a restart
	wasmCachesMu.Unlock()
	use()
	if again := files(); !reflect.DeepEqual(again, first) {
		t.Errorf("the second use wrote the cache again: %v, then %v", first, again)
	}

	for name, age := range map[string]time.Duration{"old": 48 * time.Hour, "large": 2 * time.Hour, "new": time.Hour} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, make([]byte, 1000), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-age)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	for p := range first {
		_ = os.Remove(p)
	}
	wasmPrune(dir, 24*time.Hour, 1500)
	if left := files(); len(left) != 1 || left[filepath.Join(dir, "new")].IsZero() {
		t.Errorf("left: %v", left)
	}
}
