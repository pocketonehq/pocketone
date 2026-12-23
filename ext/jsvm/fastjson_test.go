package jsvm

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	lib "pocketone.dev/quickjs"
)

// These compare the Go paths (plain.go, fastjson.go) with QuickJS's own functions on the same values. slowParse and
// slowStringify are QuickJS's.
func jsonVM(t testing.TB) *VM {
	t.Helper()
	vm := testVM(t)
	if binary.NativeEndian.Uint16([]byte{1, 0}) != 1 {
		t.Skip("big-endian: the Go paths are off, by design")
	}
	if !plainOK {
		t.Fatal("the layout check failed: the Go paths are off")
	}
	native := func(name string, fn func(vm *VM, args []JSValue) JSValue) {
		if err := vm.Do(func() {
			vm.setNative(name, func(vm *VM, _ JSValue, args []JSValue, _ bool) JSValue { return fn(vm, args) })
		}); err != nil {
			t.Fatal(err)
		}
	}
	arg := func(args []JSValue, i int) JSValue {
		if i < len(args) {
			return args[i]
		}
		return C.avm_undefined()
	}
	native("slowStringify", func(vm *VM, a []JSValue) JSValue {
		return lib.XJS_JSONStringify(vm.ctx.tls, vm.ctx.p, arg(a, 0), arg(a, 1), arg(a, 2))
	})
	native("fastStringifies", func(vm *VM, a []JSValue) JSValue {
		v, ok := vm.stringifyPlain(arg(a, 0))
		if ok {
			vm.free_(v)
			return C.avm_bool(1)
		}
		return C.avm_bool(0)
	})
	native("slowParse", func(vm *VM, a []JSValue) JSValue {
		return C.avm_call(vm.ctx, vm.origParse.v, C.avm_undefined(), int32(len(a)), unsafe.SliceData(a))
	})
	run(t, vm, compareJS)
	return vm
}

const compareJS = `
	// describe a value down to its property order, attributes, prototypes and number signs
	function shape(v) {
		if (v === null || typeof v !== "object") return typeof v + ":" + (Object.is(v, -0) ? "-0" : typeof v === "string" ? units(v) : String(v));
		const names = Reflect.ownKeys(v).map((k) => {
			const d = Object.getOwnPropertyDescriptor(v, k);
			return units(String(k)) + (d.writable ? "w" : "") + (d.enumerable ? "e" : "") + (d.configurable ? "c" : "") + "=" + shape(d.value);
		});
		const p = Object.getPrototypeOf(v);
		return (Array.isArray(v) ? "A" : "O") + (p === Array.prototype ? "a" : p === Object.prototype ? "o" : "?") + "{" + names.join(",") + "}";
	}
	function units(s) { let o = ""; for (let i = 0; i < s.length; i++) { const c = s.charCodeAt(i); o += c > 32 && c < 127 ? s[i] : "<" + c.toString(16) + ">"; } return o; }
	function outcome(f) {
		try { return "ok " + shape(f()); }
		catch (e) { return "threw " + [e.name, e.message, e.fileName, e.lineNumber, e.columnNumber, Object.getPrototypeOf(e) === (globalThis[e.name] || Error).prototype].join("|"); }
	}
	function same(what, a, b) { const x = outcome(a), y = outcome(b); if (x !== y) throw new Error(what + "\n  Go path: " + x + "\n  QuickJS: " + y); return x; }
	function sameParse(s, ...r) { return same("parse " + units(String(s)), () => JSON.parse(s, ...r), () => slowParse(s, ...r)); }
	function sameStringify(what, v, ...r) { return same("stringify " + what, () => JSON.stringify(v, ...r), () => slowStringify(v, ...r)); }
`

func run(t testing.TB, vm *VM, src string) any {
	t.Helper()
	v, err := vm.RunString(src)
	if err != nil {
		t.Fatal(err)
	}
	return v.Export()
}

var parseCases = []string{
	`{}`, `[]`, ` { } `, "\t[\r\n]\n", `null`, `true`, `false`, `0`, `-0`, `-0.0`, `-0e5`, `1`, `-1`, `1.0`, `1.5e3`, `1E+2`, `1e-7`,
	`2147483647`, `2147483648`, `-2147483648`, `-2147483649`, `9007199254740993`, `123456789012345678901234567890`, `1e999`, `-1e999`, `5e-324`, `1e-400`,
	`0.1`, `100000000000000000000000`, `1.7976931348623157e308`,
	`""`, `"a"`, `"é"`, `"日本"`, `"😀"`, `"\u00e9"`, `"\u65e5x"`, `"\ud83d\ude00"`, `"\ud83d"`, `"\ude00\ud83d"`, `"\ud83dx"`, `"\u0000"`, `"a\u0000b"`, `"\"\\\/\b\f\n\r\t"`,
	"\"\u007f\"", `"é\n日"`, `"é\né"`,
	`{"a":1,"b":2,"a":3}`, `{"2":1,"1":2,"b":3,"01":4,"-1":5,"4294967295":6,"4294967294":7}`, `{"":1}`, `{"__proto__":{"x":1},"constructor":2,"toJSON":3}`,
	`{"\u0061":1,"a":2}`, `{"é":1,"日":2,"a\u0000b":3,"\ud800":4}`, `{"a":{"a":{"a":[1,[2,[3,{"a":4}]]]}}}`, `[1,"a",null,true,{"x":[]}]`,
	// not JSON
	``, ` `, `{`, `[`, `[1`, `[1,`, `[1,]`, `[,1]`, `{"a"}`, `{"a":}`, `{"a":1,}`, `{a:1}`, `{'a':1}`, `'a'`, `"a`, `"a\`, `"\x"`, `"\u12"`, `"\u12g4"`, "\"a\nb\"", "\"\t\"",
	`01`, `-`, `+1`, `.5`, `1.`, `1.e5`, `1e`, `1e+`, `--1`, `0x10`, `1_000`, `NaN`, `Infinity`, `-Infinity`, `undefined`, `tru`, `truex`, `nulll`, `null null`, `[] []`, `{} x`, `1 2`,
	"\ufeff{}", "\u00a0{}", "{}\u00a0", "\v1", `[1 2]`, `{"a":1 "b":2}`, `/* c */1`, `1//`, "`a`", "[1,\n2,\n  oops]", "{}\x00", `"é`, `{"é":tru}`, "[\"日\",\n x]",
}

func TestJSONParseSameAsQuickJS(t *testing.T) {
	vm := jsonVM(t)
	for _, s := range parseCases {
		vm.Set("src", s)
		run(t, vm, `sameParse(src); sameParse(src, undefined); sameParse(src, (k, v) => typeof v === "number" ? v + 1 : v)`)
	}
	for _, depth := range []int{199, 200, 201, 1000, 100000} {
		vm.Set("n", depth)
		run(t, vm, `{ const s = "[".repeat(n) + "]".repeat(n); const c = (f) => { try { let v = f(s), d = 0; while (Array.isArray(v)) { v = v[0]; d++ } return d } catch (e) { return e.name + e.message } };
			const a = c(JSON.parse), b = c(slowParse); if (a !== b) throw new Error(n + ": " + a + " " + b) }`)
	}
	run(t, vm, `
		for (const v of [undefined, null, 1, true, {}, [], [1], {toString() { return "[1]" }}, {toString() { throw new TypeError("no") }}, Symbol("x"), new String("[2]")]) sameParse2(v);
		function sameParse2(v) { same("parse value", () => JSON.parse(v), () => slowParse(v)) }
		same("none", () => JSON.parse(), () => slowParse());
		let rope = "["; for (let i = 0; i < 3000; i++) rope += '{"key' + i + '":"some text é"},'; rope += "1]"; sameParse(rope);
		sameParse(rope + "日"); sameParse('["日",' + rope + ']');
		// lone surrogates in the text itself
		sameParse('"\ud800"'); sameParse('{"\udc00":1}');
		let seen = []; JSON.parse('{"a":[1,2]}', function (k, v) { seen.push(k, this[k] === v); return v }); if (seen.join() !== "0,true,1,true,a,true,,true") throw new Error(seen.join());
	`)
}

// The functions look like the built-in ones.
func TestJSONFunctionsLookNative(t *testing.T) {
	vm := jsonVM(t)
	got := run(t, vm, `["parse", "stringify"].map((n) => { const d = Object.getOwnPropertyDescriptor(JSON, n), f = JSON[n];
		let ctor; try { new f("1"); ctor = "yes" } catch (e) { ctor = e.message }
		return [f.name, f.length, String(f).replace(/\s+/g, " "), d.writable, d.enumerable, d.configurable, "prototype" in f, ctor].join("|") }).join("\n") + "|" + Reflect.ownKeys(JSON).map(String)`)
	want := "parse|2|function parse() { [native code] }|true|false|true|false|parse is not a constructor\n" +
		"stringify|3|function stringify() { [native code] }|true|false|true|false|stringify is not a constructor|isRawJSON,parse,rawJSON,stringify,Symbol(Symbol.toStringTag)"
	if got != want {
		t.Fatalf("got\n%v\nwant\n%v", got, want)
	}
}

func TestJSONStringifySameAsQuickJS(t *testing.T) {
	vm := jsonVM(t)
	run(t, vm, `
	const fast = {
		empty: {}, emptyArray: [], nul: null, yes: true, num: 1, str: "x", latin: "é", wide: "日é", emoji: "😀", lone: "\ud800", lone2: "a\udc00\ud800b", low: "\ude00\ud83d", controls: Array.from({length: 0x120}, (_, i) => String.fromCharCode(i)),
		all: Array.from({length: 0x120}, (_, i) => String.fromCharCode(i)).join(""),
		numbers: [0, -0, 1, -1, 1.5, 0.1, 1e21, 1e20, 123456789012345680000, 1e-6, 1e-7, 1.5e-7, 1.23e-10, 1e100, 1.7976931348623157e308, 5e-324, NaN, Infinity, -Infinity, 2**31, 2**53, 2**53 + 2, 1e15, 1e15 + .5, 999999999999999, -1e21, 4.35, 1/3, 100, 1e300 * 10],
		undef: {a: undefined, b: 1, c: undefined}, undefFirst: {a: undefined}, undefArray: [undefined, 1, undefined], nested: {a: [{b: [{c: "é"}]}]},
		widened: {a: "é", b: ["日"], é: 1, 日: 2}, order: {b: 1, a: 2, "a b": 3, "": 4, "-1": 6, "\n": 7}, symbols: {[Symbol("x")]: 1, a: 2},
		nullProto: Object.assign(Object.create(null), {a: 1}), shared: (() => { const x = {a: 1}; return [x, x, {x}] })(), hidden: Object.defineProperty({a: 1}, "b", {value: 2}),
		deleted: (() => { const o = {a: 1, b: 2, c: 3}; delete o.b; o.d = 4; delete o.a; return o })(), frozen: Object.freeze({a: 1}), popped: (() => { const a = [1, 2, 3]; a.pop(); a.shift(); return a })(),
		big: Array.from({length: 2000}, (_, i) => ({id: i, name: "n" + i, on: i % 2 === 0, v: i / 7})),
		manyKeys: Object.fromEntries(Array.from({length: 500}, (_, i) => ["k" + i, i])),
		sliced: "abcdefghijklmnopqrstuvwxyz".repeat(9).slice(3, 200),
	};
	for (const k in fast) { sameStringify(k, fast[k]); if (!fastStringifies(fast[k])) throw new Error(k + " should take the Go path") }

	class P { constructor() { this.x = 1 } get y() { return 2 } }
	class J { toJSON(k) { return "J" + k } }
	const cyc = {a: 1}; cyc.self = {cyc}; const cycA = [1]; cycA.push(cycA);
	let rope = ""; for (let i = 0; i < 5000; i++) rope += "part " + i;
	const sparse = [1, , 3]; const long = []; long.length = 5; const extra = [1, 2]; extra.name = "x"; const arrToJSON = [1]; arrToJSON.toJSON = () => "arr";
	const slow = {
		undef: undefined, fn: () => 1, sym: Symbol("x"), fnIn: {a() {}, b: 1}, fnInArray: [() => 1, Symbol("y")], big: 10n, bigIn: {a: 10n}, date: new Date(0), dateIn: {d: new Date(1e12)}, badDate: [new Date(NaN)],
		map: new Map([[1, 2]]), set: new Set([1]), re: /x/g, err: new Error("x"), boxed: [new Number(3), new String("s"), new Boolean(false), Object(1n) && 1], boxedBig: [Object(5n)], typed: new Uint8Array([1, 2]), buffer: new ArrayBuffer(2),
		cls: new P(), J: new J(), jIn: {a: new J(), b: [new J()]}, own: {toJSON() { return 5 }}, ownData: {toJSON: 5, a: 1}, getter: {get a() { return 1 }}, thrower: {get a() { throw new RangeError("boo") }},
		raw: JSON.rawJSON("1.50"), rawIn: {a: JSON.rawJSON('"x"'), b: [JSON.rawJSON("1e3")]}, digits: {b: 1, "01": 2}, frozenArray: Object.freeze([1, 2]),
		index: {b: 1, 2: 1, 1: 2, a: 3}, bigIndex: {"4294967294": 1, "4294967295": 2, "9999999999": 3, a: 1, "5": 1}, cyc, cycA, sparse, long, extra, arrToJSON, proxy: new Proxy({a: 1}, {}), proxyIn: [new Proxy([1, 2], {})],
		rope, ropeIn: {rope, wide: rope + "日"}, args: (function () { return arguments })(1, 2), sub: new (class extends Array {})(3), proto: Object.create({a: 1}), weird: Object.setPrototypeOf([1, 2], Object.prototype), globalJSON: JSON, math: Math,
	};
	for (const k in slow) sameStringify(k, slow[k]);
	for (const v of [fast.nested, fast.big.slice(0, 3), fast.order, slow.index, "é", [], {}, slow.cyc]) for (const sp of [0, 2, 20, "", "--", "éé", "日", new Number(1), null, true, {}])
		for (const r of [undefined, null, (k, v) => typeof v === "number" ? v * 2 : v, ["a", "b", 1], [], {}, 5]) sameStringify("replacer/space", v, r, sp);
	same("no arguments", () => JSON.stringify(), () => slowStringify());
	for (const d of [198, 199, 200, 201, 500]) { let v = 1; for (let i = 0; i < d; i++) v = i % 2 ? [v] : {v}; sameStringify("depth " + d, v) }
	if (typeof JSON.stringify({a: "é"}) !== "string" || JSON.stringify("é") !== '"é"' || JSON.stringify("é").length !== 3) throw new Error("latin-1");

	// toJSON added to the shared prototypes counts from then on
	Object.prototype.toJSON = function () { return "patched" }; let got = sameStringify("Object.prototype.toJSON", {a: 1}) + JSON.stringify([{}]); delete Object.prototype.toJSON;
	Array.prototype.toJSON = function () { return "arr" }; got += JSON.stringify({a: [1]}); delete Array.prototype.toJSON;
	if (!got.includes("patched") || !got.endsWith('{"a":"arr"}')) throw new Error(got);
	Object.setPrototypeOf(Array.prototype, {toJSON() { return "up" }}); const up = JSON.stringify([1]); Object.setPrototypeOf(Array.prototype, Object.prototype); if (up !== '"up"') throw new Error(up);
	`)
}

type jsonRow struct {
	Name  string            `json:"name"`
	HTML  string            `json:"html"`
	N     float64           `json:"n"`
	Big   uint64            `json:"big"`
	Raw   json.RawMessage   `json:"raw"`
	Tags  []string          `json:"tags"`
	Extra map[string]any    `json:"extra"`
	Skip  *int              `json:"skip,omitempty"`
	M     map[string]string `json:"m"`
}
type jsonFails struct{}

func (jsonFails) MarshalJSON() ([]byte, error) { return nil, errors.New("won't") }

type jsonPanics struct{ X int }

func (jsonPanics) MarshalJSON() ([]byte, error) { panic("marshal panic") }

type jsonOwn struct{ X int }

func (jsonOwn) ToJSON() string { return "own" }

func TestJSONStringifyGoValues(t *testing.T) {
	vm := jsonVM(t)
	row := func(raw string) *jsonRow {
		return &jsonRow{Name: "é日😀\u2028", HTML: "<a href=\"x\">&\x01\x7f\b</a>", N: 1e-7, Big: math.MaxUint64, Raw: json.RawMessage(raw), Tags: []string{"a", "é"},
			Extra: map[string]any{"z": 1.0, "a": []any{nil, 1e21, -0.0, 1.10}}, M: map[string]string{"k": "v"}}
	}
	for name, v := range map[string]any{
		"row": row(`{"b":1.0,"a":-0,"c":1E2,"d":0.10,"e":1e-7}`), "index keys": row(`{"b":1,"1":2}`), "twice": row(`{"b":1,"c":2,"b":3}`), "escaped key": row(`{"b\u0062":1,"é":2,"":3}`),
		"lone": row(`["\ud800"]`), "slashes": row(`["\/","\u00e9","\u0041","\ud83d\ude00","\u0000"]`), "infinite": row(`[1e999]`), "toJSON key": row(`{"toJSON":1}`), "proto key": row(`{"__proto__":{"a":1}}`), "latin": map[string]any{"a": "é"},
		"rows": []*jsonRow{row(`1`), row(`null`), nil}, "map": map[string]int{"b": 1, "a": 2}, "int map": map[int]int{1: 1, 2: 2}, "nil slice": []string(nil), "bytes": []byte("hi"), "raw": json.RawMessage(`{"x": [1, 2]}`),
		"empty raw": json.RawMessage(nil), "fails": jsonFails{}, "nested fail": map[string]any{"a": jsonFails{}}, "own": jsonOwn{1}, "chan": struct{ C chan int }{}, "invalid utf8": map[string]string{"a": "x\xffy"},
	} {
		if err := vm.Set("v", v); err != nil {
			t.Fatal(err)
		}
		vm.Set("name", name)
		run(t, vm, `sameStringify(name, v); sameStringify(name, {v, w: [v, 1]}); sameStringify(name, v, null, 2)`)
	}
	vm.Set("v", row(`{"a":1}`))
	if run(t, vm, `fastStringifies({list: [v, v]})`) != true {
		t.Fatal("Go values should take the Go path")
	}
	// a panic in a Go marshaller ends as it did: compare the outcome, whatever it is
	vm.Set("v", jsonPanics{1})
	run(t, vm, `sameStringify("panics", v)`)
}

// slowToGo converts through QuickJS's API only, as fromJS does when a value isn't plain.
func (vm *VM) slowToGo(v JSValue) (any, error) {
	plainOK = false
	defer func() { plainOK = true }()
	r, err := vm.fromJS(v, anyType)
	if err != nil || !r.IsValid() || r.Kind() == reflect.Interface && r.IsNil() {
		return nil, err
	}
	return r.Interface(), nil
}

func TestPlainToGoSameAsAPI(t *testing.T) {
	vm := jsonVM(t)
	vm.Set("gov", &jsonRow{Name: "go"})
	vm.Set("gos", []string{"a"})
	check := func(src string, wantFast bool) {
		t.Helper()
		var fail string
		if err := vm.Do(func() {
			cs, cf := mustCString(src), mustCString("<t>")
			defer C.free(cs)
			defer C.free(cf)
			v := C.avm_eval(vm.ctx, cs, uint64(len(src)), cf)
			if C.avm_is_exception(v) != 0 {
				fail = src + ": " + vm.exception().Error()
				return
			}
			defer vm.free_(v)
			want, werr := vm.slowToGo(v)
			r, gerr := vm.fromJS(v, anyType)
			var got any
			if gerr == nil && r.IsValid() && !(r.Kind() == reflect.Interface && r.IsNil()) {
				got = r.Interface()
			}
			if fmt.Sprint(gerr) != fmt.Sprint(werr) || fmt.Sprintf("%#v", got) != fmt.Sprintf("%#v", want) && !reflect.DeepEqual(got, want) {
				fail = fmt.Sprintf("%s\n  Go path: %#v %v\n  API:     %#v %v", src, got, gerr, want, werr)
			} else if _, ok := vm.plainToGo(v, 0); ok != wantFast {
				fail = fmt.Sprintf("%s: Go path taken %v, want %v", src, ok, wantFast)
			}
		}); err != nil {
			t.Fatal(err)
		}
		if fail != "" {
			t.Fatal(fail)
		}
	}
	for _, s := range []string{`({})`, `([])`, `1`, `"é日😀"`, `""`, `true`, `null`, `({a: undefined, b: null, c: false})`, `([1, 1.5, -0, 2**40, 2**60, 2**70, 1e300, -(2**63), 2**63])`, `([gov, gos])`, `({a: gov, b: {c: gos}})`,
		`({b: 1, a: [{}, [[]]], "": 2, é: 3, 日: 4})`, `({[Symbol("x")]: 1, a: 1})`, `Object.defineProperty({a: 1}, "b", {value: 2})`, `Object.create({inherited: 1})`, `new (class { constructor() { this.a = 1 } m() {} })()`} {
		check(s, true)
	}
	for _, s := range []string{`"\ud800"`, `({a: "\udc00"})`, `({"\ud800": 1})`, `({1: 2, a: 1})`, `([1, , 2])`, `({get a() { return 1 }})`, `({toJSON: 1})`, `new Date(0)`, `[new Date(0)]`, `new Map([[1, 2]])`, `new Uint8Array([1, 2])`,
		`[10n]`, `({a: Object(1)})`, `JSON.rawJSON("1")`, `({a: JSON.rawJSON("1")})`, `(function () { return arguments })(1, 2)`, `new Proxy({a: 1}, {})`, `({get a() { throw new Error("x") }})`} {
		check(s, false)
	}
}

// Random documents, valid and damaged, through every path.
func TestJSONRandomSameAsQuickJS(t *testing.T) {
	vm := jsonVM(t)
	r := rand.New(rand.NewSource(1))
	n := 3000
	if testing.Short() {
		n = 300
	}
	strs := []string{"a", "id", "name", "é", "日本", "😀", "1", "10", "x\ny", `q"\`, "", "a longer key with spaces", "\x01", "ÿ", "\u2028", "toJSON", "__proto__"}
	var gen func(d int) string
	gen = func(d int) string {
		str := func() string {
			b, _ := json.Marshal(strs[r.Intn(len(strs))])
			return string(b)
		}
		sp := strings.Repeat(" ", r.Intn(6)/5)
		switch k := r.Intn(8); {
		case k < 2 && d < 5:
			var p []string
			for i := r.Intn(6); i > 0; i-- {
				p = append(p, sp+str()+sp+":"+gen(d+1))
			}
			return "{" + strings.Join(p, ",") + "}" + sp
		case k < 4 && d < 5:
			var p []string
			for i := r.Intn(6); i > 0; i-- {
				p = append(p, gen(d+1))
			}
			return "[" + strings.Join(p, ","+sp) + "]"
		case k < 5:
			return str()
		case k < 6:
			b, _ := json.Marshal(math.Float64frombits(r.Uint64()&^(1<<62) | 1<<60))
			return string(b)
		case k < 7:
			return fmt.Sprint(r.Int63n(1<<uint(1+r.Intn(60))) - 5)
		}
		return []string{"null", "true", "false", "-0", "1.50"}[r.Intn(5)]
	}
	for i := 0; i < n; i++ {
		s := gen(0)
		if i%3 == 0 && len(s) > 1 { // damage it
			at := r.Intn(len(s))
			s = strings.ToValidUTF8(s[:at]+string(rune(" {}[],:\"\\0e.-x\n"[r.Intn(15)]))+s[at+1:], "?")
		}
		vm.Set("src", s)
		run(t, vm, `sameParse(src); { let v; try { v = slowParse(src) } catch {} sameStringify(units(src), v) }`)
	}
	// every number form, against JS's own
	for i := 0; i < n*3; i++ {
		f := math.Float64frombits(r.Uint64())
		if i%2 == 0 {
			f = float64(r.Int63n(1e9)) * math.Pow(10, float64(r.Intn(40)-25))
		}
		vm.Set("f", f)
		run(t, vm, `if (JSON.stringify(f) !== (isFinite(f) ? String(f) : "null")) throw new Error(f + " " + JSON.stringify(f))`)
	}
}

// Nothing is left behind, whichever way a call ends, and running out of memory is QuickJS's own error. (QuickJS's
// JSON.parse itself throws null when there isn't even room for that error; the Go path always has the error.)
func TestJSONMemory(t *testing.T) {
	vm := jsonVM(t)
	vm.Set("row", &jsonRow{Name: "é"})
	loop := `for (let i = 0; i < 300; i++) for (const s of ['{"a":[1,{"b":"é","a":"\\u65e5"}],"é":"x"}', '{"a":{"b":[1,2,"x"', '[[{"k":1,"k2":', '{"a":1}x', '["\\ud800"]'])
		{ try { JSON.stringify([JSON.parse(s), row]) } catch {} try { JSON.stringify([{a: s}, 1n]) } catch {} }`
	run(t, vm, loop)
	vm.GC()
	before := vm.Stats()
	for range 5 {
		run(t, vm, loop)
	}
	vm.GC()
	if after := vm.Stats(); after.JSBytes > before.JSBytes+4096 || after.Handles > before.Handles {
		t.Fatalf("grew from %+v to %+v", before, after)
	}

	oom := func(fast bool) string {
		plainOK = fast
		defer func() { plainOK = true }()
		small := newVM(t, VMConfig{MemoryLimit: 16 << 20})
		got, err := small.RunString(`
		const out = []; const run = (f) => { try { out.push(typeof f()) } catch (e) { out.push(e === null ? "null" : e.name + ": " + e.message) } };
		let s = "[" + '{"a":[1,2,3],"b":"text"},'.repeat(200000) + "1]"; run(() => JSON.parse(s)); s = null;
		const x = "é".repeat(1 << 20), many = Array(40).fill(x); run(() => JSON.stringify(many));
		out.push(JSON.stringify(JSON.parse('{"still":"works"}'))); out.join("\n")`)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(got)
	}
	const noMemory = "InternalError: out of memory\n"
	want := noMemory + noMemory + `{"still":"works"}`
	if fast, slow := oom(true), oom(false); fast != want || (slow != want && slow != strings.Replace(want, noMemory, "null\n", 1)) {
		t.Fatalf("Go path:\n%s\nQuickJS:\n%s", fast, slow)
	}
}
