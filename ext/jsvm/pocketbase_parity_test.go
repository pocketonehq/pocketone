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
	`Object.keys(require("util"))`,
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
	`(() => { try { Buffer.alloc(2).readInt32BE(0) } catch (e) { return [e.name, e.code] } })()`,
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
	`(function f(n) { return n ? f(n - 1) + 1 : 0 })(10000)`,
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

// A package in node_modules wins over the built-in module of its name; the node: prefix always means the built-in.
func TestBuiltinModules(t *testing.T) {
	_, h, err := esmAppWith(t, map[string]string{
		"pb_hooks/node_modules/util/index.js": `module.exports = { mine: true }`,
		"pb_hooks/main.pb.js": `routerAdd("GET", "/req", (e) => e.json(200, {
			a: Object.keys(require("util")), b: Object.keys(require("node:util")), c: (() => { try { require("node:nope") } catch (e) { return e.message } })() }))`,
		"pb_hooks/esm.pb.mjs": `import { Buffer as B } from "buffer"; import util, { format } from "node:util"
			routerAdd("GET", "/imp", (e) => e.json(200, { a: B === Buffer, b: format("%s", 1), c: util.format === format }))`,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var req struct {
		A, B []string
		C    string
	}
	if code := getJSON(t, h, "/req", &req); code != 200 || fmt.Sprint(req.A, req.B) != "[mine] [format]" || !strings.HasPrefix(req.C, "Cannot find module 'node:nope'") {
		t.Errorf("require: %d %+v", code, req)
	}
	var imp struct {
		A, C bool
		B    string
	}
	if code := getJSON(t, h, "/imp", &imp); code != 200 || !imp.A || imp.B != "1" || !imp.C {
		t.Errorf("import: %d %+v", code, imp)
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
