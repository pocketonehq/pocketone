package jsvm

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// An app's own names win over the web globals, however it declares them, and the globals stay out of globalThis's keys.
func TestStdGlobalsCanBeRedefined(t *testing.T) {
	vm, lines := nodeVM(t, t.TempDir())
	for i, src := range []string{
		`const URL = require("url").URL; __print("const " + new URL("http://a/b").pathname)`,
		`var performance = { now: () => 5 }; __print("var " + performance.now())`,
		`function atob() { return "own" } __print("function " + atob())`,
		`let crypto = require("crypto"); __print("let " + typeof crypto.createHash)`,
		`class Event {} __print("class " + Object.keys(new Event()).length)`,
		`self = 1; navigator = { x: 1 }; __print("assigned " + self + navigator.x)`,
		`__print("keys " + Object.keys(globalThis).filter((k) => /^(URL|TextEncoder|structuredClone|Buffer|global|setImmediate|DOMException|__builtin|__makeRequire)$/.test(k)).length)`,
	} {
		if err := vm.Eval(src, "h"+string(rune('0'+i))+".pb.js"); err != nil {
			t.Errorf("%s: %v", src, err)
		}
	}
	want := "const /b|var 5|function own|let function|class 0|assigned 11|keys 0"
	if got := strings.Join(*lines, "|"); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// Built-in modules: with and without node:, by require and by import, before a package of the same name; a module
// PocketOne doesn't have loads and says so when it's used.
func TestBuiltinModules(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"node_modules/events/index.js":   `module.exports = "package"`,
		"node_modules/punycode/index.js": `module.exports = "package"`,
		"node_modules/uses-fs/index.js":  `module.exports = [require("events") === require("node:events"), typeof require("fs").readFileSync]`,
		"events.js":                      `module.exports = "file"`,
		"esm.mjs":                        `import fs, { readFileSync } from "node:fs"; import * as path from "path"; import { Buffer as B } from "buffer"; import EventEmitter, { once } from "events"; export const all = [fs.readFileSync === readFileSync, path.join("a", "b"), B === Buffer, typeof EventEmitter, typeof once, typeof (await import("fs/promises")).readFile]`,
		"stub.js":                        `const cp = require("child_process"), { Worker } = require("node:worker_threads"), http = require("http"); class T extends require("stream").Transform {}; module.exports = { cp, Worker, http, T }`,
	})
	vm, lines := nodeVM(t, dir)
	src := `
		__print([typeof require("events"), require("punycode/"), require("./events"), String(require("uses-fs"))].join())
		const s = require("./stub")
		for (const f of [() => s.cp.exec("ls"), () => new s.Worker("x"), () => s.http.createServer(), () => new s.T(), () => process.exit(1), () => require("fs").createReadStream("x"), () => require("crypto").createSign("x")]) {
			try { f(); __print("ran") } catch (e) { __print(e.message) }
		}
		__print(require("fs") === require("node:fs") && require.resolve("node:fs"))
		globalThis.__finished = import("./esm.mjs").then((m) => __print(m.all.join()))`
	runFinished(t, vm, src)
	want := []string{
		"function,package,file,true,function",
		"child_process.exec isn't available in PocketOne", "worker_threads.Worker isn't available in PocketOne", "http.createServer isn't available in PocketOne",
		"stream.Transform isn't available in PocketOne", "process.exit isn't available in PocketOne: the app keeps running",
		"fs.createReadStream isn't available in PocketOne", "crypto.createSign isn't available in PocketOne",
		"node:fs", "true,a/b,true,function,function,function",
	}
	if got := strings.Join(*lines, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
}

// Go bytes and typed arrays pass both ways without a detour through arrays of numbers.
func TestBytesBetweenGoAndJS(t *testing.T) {
	vm, lines := nodeVM(t, t.TempDir())
	var got []byte
	if err := vm.Do(func() {
		vm.setGo("goBytes", []byte("hé"))
		vm.setGo("take", func(b []byte) int { got = b; return len(b) })
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`
		__print(Buffer.from(goBytes).toString())
		__print(String(structuredClone(goBytes)))
		__print(String(take(new Uint8Array([9, 8, 7]).subarray(1))))
		__print(require("util").inspect(goBytes))`, "a.js"); err != nil {
		t.Fatal(err)
	}
	if s := strings.Join(*lines, "|"); s != "hé|104,195,169|2|[ 104, 195, 169 ]" || string(got) != "\x08\x07" {
		t.Errorf("%s %v", s, got)
	}
}

// The declared exports of the built-in modules exist.
func TestStdTypesMatchModules(t *testing.T) {
	src, err := os.ReadFile("pocketone.d.ts")
	if err != nil {
		t.Fatal(err)
	}
	vm, lines := nodeVM(t, t.TempDir())
	n := 0
	for _, m := range regexp.MustCompile(`(?ms)^declare module "([^":]+)" \{\n(.*?)^\}`).FindAllStringSubmatch(string(src), -1) {
		for _, e := range regexp.MustCompile(`(?m)^  (?:export (?:function|const|class) |  (?:function|class|const) )(\w+)`).FindAllStringSubmatch(m[2], -1) {
			n++
			if err := vm.Eval(`if (require("`+m[1]+`").`+e[1]+` === undefined) __print("`+m[1]+`.`+e[1]+`")`, "t.js"); err != nil {
				t.Error(err)
			}
		}
	}
	if n < 150 || len(*lines) > 0 {
		t.Errorf("%d declared, missing: %v", n, *lines)
	}
}

// A VM's start and JS heap, and what the first use of the larger modules adds.
func BenchmarkStdStart(b *testing.B) {
	for b.Loop() {
		vm, err := New(VMConfig{Blocking: PBBlocking, Shared: PBShared}, nil)
		if err != nil {
			b.Fatal(err)
		}
		if err := vm.Do(func() {
			vm.setGo("__hooks", "/")
			if err := bindNode(vm, "/", os.ReadFile); err != nil {
				b.Fatal(err)
			}
			b.ReportMetric(float64(C.avm_heap_size(vm.a))/1024, "heap-KiB")
		}); err != nil {
			b.Fatal(err)
		}
		vm.Close()
	}
}
