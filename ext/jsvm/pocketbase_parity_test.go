package jsvm

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	pbjsvm "ganigeorgiev.com/pocketbase/pocketbase/plugins/jsvm"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

// parityJS is what a hook written for PocketBase may rely on. Each snippet runs on PocketBase's own engine
// (plugins/jsvm) and on this one, and must give the same answer.
var parityJS = []string{
	// modules and Buffer
	`require("util").format("%s-%d-%j-%%-%x", "a", "12", {b: 1}, "rest", 5)`,
	`require("util").format("%s %s", "one")`,
	`require("util").format()`,
	`require("node:util").format("%d", 3)`,
	`typeof require("util").format`,
	`require("buffer").Buffer === Buffer && require("node:buffer").Buffer === Buffer`,
	`require("process") === process && typeof require("console").log`,
	`Buffer.from("héllo").toString("hex")`,
	`Buffer.from("héllo").toString("utf8", 1, 3)`,
	`Buffer.from("aGk_-w").toString("hex")`,
	`Buffer.from("aGk/+w==", "base64").toString("hex")`,
	`Buffer.from("aGk_-w", "base64").toString("hex")`,
	`Buffer.from("abzz", "hex").length`,
	`Buffer.concat([Buffer.from("ab"), Buffer.from("cd")], 3).toString()`,
	`Buffer.alloc(5, "ab").toString()`,
	`Buffer.alloc(3, 7).join()`,
	`Buffer.from("ab").equals(Buffer.from("ab")) + "" + Buffer.from("ab").equals(Buffer.from("ac"))`,
	`(() => { const b = Buffer.alloc(8); return [b.writeInt32BE(-5, 0), b.writeUInt16LE(513, 4), b.write("hi", 6), b.toString("hex"), b.readInt32BE(0), b.readUInt16LE(4), b.readInt8(3), b.readUint8(3)] })()`,
	`(() => { const b = Buffer.alloc(8); b.writeDoubleBE(1.5); const a = b.toString("hex"); b.writeFloatLE(-2.25, 4); return [a, b.readFloatLE(4), b.toString("hex")] })()`,
	`(() => { const b = Buffer.alloc(8); b.writeBigInt64BE(-2n); return [b.toString("hex"), String(b.readBigInt64BE()), String(b.readBigUInt64LE())] })()`,
	`(() => { const b = Buffer.alloc(6); b.writeIntBE(-70000, 0, 3); b.writeUIntLE(70000, 3, 3); return [b.toString("hex"), b.readIntBE(0, 3), b.readUIntLE(3, 3), b.readIntLE(0, 3)] })()`,
	`(() => { try { Buffer.alloc(2).readInt32BE(0) } catch (e) { return e.name } })()`, // the code is Node's here, ERR_BUFFER_OUT_OF_BOUNDS
	`(() => { try { Buffer.alloc(2).writeInt8(200) } catch (e) { return [e.name, e.code] } })()`,
	`(() => { try { Buffer.from("a").toString("nope") } catch (e) { return [e.name, e.code] } })()`,
	// sort order
	`["b", "a", "Z", "é", "e", "10", "9", "", "_", "A", "ß", "ss", "Éa", "zebra", "Ångström"].sort((a, b) => a.localeCompare(b))`,
	`["a".localeCompare("b"), "b".localeCompare("a"), "a".localeCompare("a"), "a".localeCompare("A"), "e\u0301".localeCompare("é"), "a".localeCompare()]`,
	`(() => { try { String.prototype.localeCompare.call(null, "a") } catch (e) { return e.name } })()`,
	// errors
	`caught(() => tx(() => { throw new Error("Seat taken") }))`,
	`caught(() => tx(() => { throw new TypeError("boom") }))`,
	`caught(() => tx(() => { throw "text" }))`,
	`caught(() => tx(() => { throw { code: 7 } }))`,
	`caught(() => tx((a) => a.runInTransaction(() => { throw new Error("deep") })))`,
	`(() => { class Mine extends Error { constructor() { super("m"); this.extra = [1] } }; try { tx(() => { throw new Mine() }) } catch (e) { return [e instanceof Mine, e.extra] } })()`,
	`(() => { const x = new Error("same"); try { tx(() => { throw x }) } catch (e) { return e === x } })()`,
	`(() => { try { tx(() => { throw new BadRequestError("bad", { a: 1 }) }) } catch (e) { return [e.status, e.message, String(e)] } })()`,
	`(() => { try { $app.findRecordById("demo2", "missing") } catch (e) { return [e.message, String(e), e.name, e instanceof Error, e instanceof GoError, String(e.value)] } })()`,
	`(() => { try { tx((a) => a.findRecordById("demo2", "missing")) } catch (e) { return [e.message, String(e)] } })()`,
	// bytes
	`JSON.stringify(toBytes("hé"))`,
	`JSON.stringify({ a: toBytes("hi"), b: [toBytes("")] })`,
	`JSON.stringify(toBytes("hi"), null, 1)`,
	`JSON.stringify($security.md5("a"))`,
	`[$inflector.ucFirst("test one"), $inflector.sentenize("test one"), $inflector.snakecase("testOne two"), $inflector.camelize("test_one two"), $inflector.singularize("tests"), $inflector.slugify("Здравей, Wörld 123!", "-"), $inflector.slugify("!@#", "-"), Object.keys($inflector).sort()]`,
	`toString(toBytes("hé"))`,
	// functions kept in Go
	`(() => { $app.store().set("fn", (a) => a + 1); return [typeof $app.store().get("fn"), $app.store().get("fn")(4)] })()`,
	`(() => { $app.store().set("o", { f: () => "called" }); return $app.store().get("o").f() })()`,
	// one JS object for each Go object
	`(() => { const l = $app.findAllRecords("demo2"), r = l[1]; return [l[1] === l[1], l[0] === l[1], l.includes(r), l.indexOf(r), l.lastIndexOf(r), l.find((x) => x.id === r.id) === r, l.filter((x) => x !== r).length] })()`,
	`(() => { const r = $app.findFirstRecordByFilter("demo2", "id != ''"), c = r.collection(); return [r.collection() === c, c.fields === c.fields, c.fields[0] === c.fields[0], $app.findFirstRecordByFilter("demo2", "id != ''") === r] })()`,
	`(() => { const r = new Record($app.findCachedCollectionByNameOrId("demo2")); $app.store().set("r", r); return [$app.store().get("r") === r, r instanceof Record] })()`,
	`(() => { let same; tx((a) => { same = a === a && a.findFirstRecordByFilter("demo2", "id != ''") !== null }); return same })()`,
	// Go lists are arrays
	`(() => { const l = $app.findAllRecords("demo2"); return [Object.prototype.toString.call(l), Array.isArray(l), l instanceof Array, Object.prototype.toString.call(l[0]), Object.prototype.toString.call(toBytes("a")), typeof l] })()`,
	`(() => { const l = $app.findAllRecords("demo2"), n = (x) => [x.length, Array.isArray(x)]; return [n([].concat(l)), n(l.concat([1])), n(l.concat(l)), n([l].flat()), n([1, [l, [l]]].flat(2)), n([1, [l]].flat(3)), n([[l]].flat()), n(l.flat()), n([1, 2].flatMap(() => l)), n(l.flatMap((x) => [x, 1])), n([...l]), n(l.slice(1)), n(Array.from(l)), l.concat([1])[0] === l[0]] })()`,
	`(() => { const l = $app.findAllRecords("demo2"), ids = l.map((x) => x.id); return [Array.isArray(ids), l.every((x, i) => x.id === ids[i]), l.some((x) => !x), l.reduce((a, x) => a + x.id.length, 0), Object.keys(l), l.length, l.at(-1) === l[l.length - 1], l.entries().next().value[0], l.join().length > 0, [...l].reverse()[0] === l[l.length - 1]] })()`,
	// a handler runs in strict mode
	`(() => { try { undeclared = 1; return "assigned" } catch (e) { return e.name } })()`,
	`(function () { return typeof this })()`,
	`(() => { try { Object.freeze({ a: 1 }).a = 2; return "ignored" } catch (e) { return e.name } })()`,
	`(() => { try { delete Object.prototype; return "ignored" } catch (e) { return e.name } })()`,
	// depth
	`(function f(n) { return n ? f(n - 1) + 1 : 0 })(9000)`, // past the default StackSize, within 32-bit's maxStackSlots
}

const parityHook = `routerAdd("GET", "/parity", (e) => {
	const tx = (f) => $app.runInTransaction(f)
	const caught = (f) => { try { f(); return "nothing" } catch (e) { return [typeof e, String(e), e.message, e.name, e.code] } }
	const src = %s
	return e.json(200, src.map((s) => {
		try {
			return JSON.stringify(eval("(" + s + ")"))
		} catch (err) { return "threw " + err }
	}))
})`

func parityAnswers(t *testing.T, register func(app core.App, dir string) error) []string {
	t.Helper()
	dir := t.TempDir()
	src, _ := json.Marshal(parityJS)
	if err := os.WriteFile(filepath.Join(dir, "main.pb.js"), fmt.Appendf(nil, parityHook, src), 0o644); err != nil {
		t.Fatal(err)
	}
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if err := register(app, dir); err != nil {
		t.Fatal(err)
	}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	var h http.Handler
	if err := app.OnServe().Trigger(&core.ServeEvent{App: app, Router: r}, func(e *core.ServeEvent) error {
		h, err = e.Router.BuildMux()
		return err
	}); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/parity", nil))
	var out []string
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out) != len(parityJS) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	return out
}

// Hooks written for PocketBase get the same answers here.
func TestSameAnswersAsPocketBase(t *testing.T) {
	want := parityAnswers(t, func(app core.App, dir string) error {
		return pbjsvm.Register(app, pbjsvm.Config{HooksDir: dir, MigrationsDir: t.TempDir(), TypesDir: t.TempDir(), HooksPoolSize: 1})
	})
	got := parityAnswers(t, func(app core.App, dir string) error {
		return Register(app, Config{HooksDir: dir, MigrationsDir: t.TempDir(), TypesDir: t.TempDir(), VM: VMConfig{}.OrNoLimits()})
	})
	for i, src := range parityJS {
		if got[i] != want[i] {
			t.Errorf("%s\n  PocketBase %s\n  PocketOne  %s", src, want[i], got[i])
		}
	}
}

// Hook files run in strict mode, and their top-level names are still every hook file's; a require()d file is strict only
// if it says so, as on PocketBase's engine and in Node.
func TestHookFilesAreStrict(t *testing.T) {
	_, h, err := esmAppWith(t, map[string]string{
		"pb_hooks/a.pb.js":  `var a = 1; let b = 2; function c() { return typeof this }`,
		"pb_hooks/b.pb.cjs": `const shared = [a, b, c()]`,
		"pb_hooks/m.js":     `module.exports = () => { loose = 1; return [typeof loose, (function () { return typeof this })()] }`,
		"pb_hooks/z.pb.js": `routerAdd("GET", "/strict", (e) => {
			let err; try { undeclared = 1 } catch (x) { err = String(x) }
			return e.json(200, { shared, err, module: require(__hooks + "/m.js")() })
		})`,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Shared, Module []any
		Err            string
	}
	if code := getJSON(t, h, "/strict", &got); code != 200 || fmt.Sprint(got.Shared, got.Module) != "[1 2 undefined] [number object]" || !strings.HasPrefix(got.Err, "ReferenceError") {
		t.Fatalf("%d %+v", code, got)
	}
	_, _, err = esmAppWith(t, map[string]string{"pb_hooks/bad.pb.js": "\ncounter = 0"}, nil)
	if err == nil || !strings.Contains(err.Error(), "counter") || !strings.Contains(err.Error(), "bad.pb.js:2") {
		t.Fatalf("an undeclared variable at the top of a file: %v", err)
	}
	t.Log(err)
}

// With `strict: false` hook files run what strict mode refuses: undeclared variables, at the top of a file and in a
// handler, and old syntax. ES modules stay strict.
func TestHookFilesNotStrict(t *testing.T) {
	files := map[string]string{
		"pb_hooks/a.pb.js":  "counter = 0\nvar mode = 010",
		"pb_hooks/b.pb.cts": `total = 5 as number`,
		"pb_hooks/m.pb.mjs": `globalThis.inModule = () => { try { fromModule = 1; return "assigned" } catch (e) { return e.name } }`,
		"pb_hooks/z.pb.js": `routerAdd("GET", "/loose", (e) => {
			counter++
			undeclared = 1
			return e.json(200, { got: [counter, mode, total, undeclared, (function () { return typeof this })(), inModule()] })
		})`,
	}
	off := false
	_, h, err := esmAppSet(t, Settings{Strict: &off}, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Got []any }
	if code := getJSON(t, h, "/loose", &got); code != 200 || fmt.Sprint(got.Got) != "[1 8 5 1 object ReferenceError]" {
		t.Fatalf("%d %+v", code, got)
	}
	on := true
	for _, set := range []Settings{{}, {Strict: &on}} {
		if _, _, err := esmAppSet(t, set, files, nil); err == nil {
			t.Fatalf("%+v: the files loaded in strict mode", set)
		}
	}
}

// With `strict: false`, "use strict" still turns strict mode on for one file or one handler, so an app can move over
// piece by piece.
func TestUseStrictWithStrictOff(t *testing.T) {
	off := false
	try := `(() => { try { %s = 1; return "assigned" } catch (e) { return e.name } })()`
	_, h, err := esmAppSet(t, Settings{Strict: &off}, map[string]string{
		"pb_hooks/a.pb.js":  "// a comment first\n\"use strict\"\nvar file = () => " + fmt.Sprintf(try, "a1"),
		"pb_hooks/b.pb.cts": "'use strict'\nvar cts: any = () => " + fmt.Sprintf(try, "b1"),
		"pb_hooks/z.pb.js": `routerAdd("GET", "/one", (e) => { "use strict"; return e.json(200, { got: [file(), cts(), ` + fmt.Sprintf(try, "z1") + `] }) })
			routerAdd("GET", "/other", (e) => e.json(200, { got: [` + fmt.Sprintf(try, "z2") + `] }))`,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"/one": "[ReferenceError ReferenceError ReferenceError]", "/other": "[assigned]"} {
		var got struct{ Got []any }
		if code := getJSON(t, h, path, &got); code != 200 || fmt.Sprint(got.Got) != want {
			t.Errorf("%s: %d %v, want %s", path, code, got.Got, want)
		}
	}
	_, _, err = esmAppSet(t, Settings{Strict: &off}, map[string]string{"pb_hooks/bad.pb.js": "\"use strict\"\ncounter = 0"}, nil)
	if err == nil || !strings.Contains(err.Error(), "bad.pb.js:2") {
		t.Errorf("an undeclared variable at the top of a \"use strict\" file: %v", err)
	}
}

// With no limits a script outlasts every default; one that never ends doesn't keep the VM from closing.
func TestNoLimits(t *testing.T) {
	vm := newVM(t, VMConfig{}.OrNoLimits())
	start := time.Now()
	r, err := vm.RunString(`(() => { const a = []; for (let i = 0; i < 2e6; i++) a.push({ i }); // far over 64 MiB
		const end = Date.now() + 5500; while (Date.now() < end) {} // over the 5 s task budget
		return a.length })()`)
	if err != nil || r.Export() != int64(2e6) || time.Since(start) < 5500*time.Millisecond {
		t.Fatalf("%v %v after %s", r.Export(), err, time.Since(start))
	}
	if _, err := vm.RunString(`(function f() { return f() + 1 })()`); err == nil || !strings.Contains(err.Error(), "stack overflow") {
		t.Fatalf("endless recursion: %v", err)
	}
	if n := vm.maxArrayWalk(); n != 1<<28 {
		t.Errorf("maxArrayWalk %d", n)
	}
	done := make(chan error, 1)
	go func() { _, err := vm.RunString(`for (;;) {}`); done <- err }()
	time.Sleep(50 * time.Millisecond)
	vm.Close()
	select {
	case err := <-done:
		if err == nil {
			t.Error("an endless loop returned")
		}
	case <-time.After(10 * time.Second):
		t.Error("an endless loop still runs after Close")
	}
}

// A limit that is set stays on when the others are off.
func TestOrNoLimitsKeepsWhatIsSet(t *testing.T) {
	vm := newVM(t, VMConfig{TaskBudget: 100 * time.Millisecond}.OrNoLimits())
	if _, err := vm.RunString(`for (;;) {}`); err == nil {
		t.Fatal("the task budget didn't stop the loop")
	}
	vm = newVM(t, VMConfig{MemoryLimit: 16 << 20}.OrNoLimits())
	if _, err := vm.RunString(`const a = []; for (;;) a.push({})`); err == nil || !strings.Contains(err.Error(), "out of memory") {
		t.Fatal(err)
	}
}

// Without a memory limit, Go memory held by unreachable JS cycles is still given back.
func TestNoLimitsCollectsGoMemory(t *testing.T) {
	vm := newVM(t, VMConfig{}.OrNoLimits())
	if err := vm.Set("big", func() []byte { return make([]byte, 4<<20) }); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`for (let i = 0; i < 200; i++) { const o = { b: big() }; o.self = o }; 0`); err != nil {
		t.Fatal(err)
	}
	if n := vm.Stats().GoBytes; n > 200<<20 {
		t.Errorf("%d MB of Go memory still held", n>>20)
	}
}

// The same for WebAssembly memories, and a worker runs without limits too.
func TestNoLimitsWasmMemoryAndWorkers(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"w.mjs": `onmessage = (e) => postMessage(e.data + 1)`})
	vm, lines := nodeVMWith(t, dir, VMConfig{}.OrNoLimits())
	if _, err := vm.RunString(`for (let i = 0; i < 200; i++) { const o = { m: new WebAssembly.Memory({ initial: 64 }) }; o.self = o }; 0`); err != nil {
		t.Fatal(err)
	}
	if n := vm.Stats().GoBytes; n > 200<<20 {
		t.Errorf("%d MB of WebAssembly memory still held", n>>20)
	}
	runFinished(t, vm, `globalThis.__finished = new Promise((ok, no) => {
		const w = new Worker("w.mjs"); w.onmessage = (e) => { __print(String(e.data)); w.terminate(); ok() }; w.onerror = (e) => no(e.error); w.postMessage(1) })
		.then(() => { const m = process.memoryUsage(); __print(String(m.heapTotal >= m.heapUsed && m.heapTotal < 1e9)) })`)
	if got := strings.Join(*lines, "|"); got != "2|true" {
		t.Errorf("got %s", got)
	}
}

// An object that refers to itself can't be passed to Go: an error, not a Go stack that grows until the process dies.
func TestNoLimitsCyclicObject(t *testing.T) {
	vm := newVM(t, VMConfig{}.OrNoLimits())
	if err := vm.Set("take", func(v any) int { return 1 }); err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{`(() => { const o = {}; o.self = o; return take(o) })()`, `(() => { const a = []; a.push(a); return take(a) })()`} {
		if _, err := vm.RunString(src); err == nil || !strings.Contains(err.Error(), "refers to itself") {
			t.Errorf("%s: %v", src, err)
		}
	}
	if r, err := vm.RunString(`(() => { let o = {}; for (let i = 0; i < 4000; i++) o = { o }; return take(o) })()`); err != nil || r.Export() != int64(1) {
		t.Errorf("4000 levels: %v %v", r.Export(), err)
	}
}

// Hooks that save records of their own collection stop with an error, before Go's stack limit ends the process.
func TestNoLimitsHookRecursion(t *testing.T) {
	_, _, h := pbApp(t, VMConfig{Blocking: PBBlocking}.OrNoLimits(), `let depth = 0
		const save = () => $app.save(new Record($app.findCollectionByNameOrId("demo2"), { title: "rr" }))
		routerAdd("POST", "/go", (e) => { let msg = ""; try { save() } catch (err) { msg = String(err) } return e.json(200, { depth, msg }) })
		onRecordCreate((e) => { depth++; save(); e.next() }, "demo2")`)
	start := time.Now()
	code, body := send(h, "POST", "/go", "")
	if code != 200 || !strings.Contains(body, "stack overflow") {
		t.Fatalf("%d %.300s", code, body)
	}
	t.Logf("%s after %s", body[:min(len(body), 200)], time.Since(start))
}
