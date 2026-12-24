// What the web globals and Node modules give, compared with Node itself: std_test.go runs this file in the engine and
// compares its output with cases.golden, which Node wrote (`node testdata/std/cases.cjs > testdata/std/cases.golden`).
// Only what Node and the engine should agree on belongs here.
"use strict"
const out = globalThis.__print ?? ((s) => console.log(s))
const util = require("util")
const show = (v) => (typeof v === "string" ? JSON.stringify(v) : util.inspect(v, { depth: 5 }))
const t = (name, f) => {
	let r
	try { r = show(f()) } catch (e) { r = "throws " + e.name + (e.code ? " " + e.code : "") }
	out(name + ": " + r)
}
const each = (name, list, f) => list.forEach((v) => t(name + " " + (typeof v === "string" ? JSON.stringify(v) : JSON.stringify(v)), () => f(...[].concat(v))))

// ---- URL ----
const parts = (u) => [u.href, u.origin, u.protocol, u.username, u.password, u.host, u.hostname, u.port, u.pathname, u.search, u.hash].join(" | ")
each("url", [
	"https://user:pa%20ss@example.com:8080/a/b/../c/./d?x=1&y=2#frag", "HTTP://EXAMPLE.com:80/", "https://example.com:443", "http://ex.com/a b?q=a b#h i",
	"mailto:ben@example.com", "data:text/plain,hello world", "file:///C:/a/../b", "file://host/x", "file:///a/./b//c", "javascript:alert(1)", "about:blank",
	"http://[::1]:3000/x", "http://[2001:db8:0:0:1:0:0:1]/", "http://192.168.0.1/", "http://0x7f.1/", "http://256.1.1.1/", "http://1.2.3/", "http://münchen.de/ä?ö#ü",
	"http://xn--mnchen-3ya.de/", "http://a.b.c./", "http://ex ample.com", "http://", "//x", "", "http://example.com:99999/", "http://a%00b/", "http://a@b@c/",
	"  https://trim.me/  ", "https://ex\nample.com/a\tb", "http:\\\\x\\y", "blob:https://example.com/id", "foo://bar/baz?q#h", "foo:/bar", "foo:bar/../x",
	"ws://example.com:80/x", "http://example.com/%7Efoo/%zz", "http://example.com/a'b\"c<d>e`f{g}h|i^j", "http://example.com/?a'b\"c<d>e`f{g}", "foo://h/?a'b",
	"http://[::ffff:1.2.3.4]/", "http://[1:2]/", "http://ＧＯ.com/", "http://faß.de/", "http://example.com/..", "http://example.com/a/%2e%2E/b", "non-special://%41/x",
	"http://user@/x", "http://:80", "http://1e2.com", "http://09.1/", "http://a_b.com/", "http://-a-.com/", "https://🍣.example/",
], (u) => parts(new URL(u)))
each("url base", [
	["../x", "http://a.com/b/c/d"], ["?q", "http://a.com/b?z#h"], ["#h", "http://a.com/b?z"], ["", "http://a.com/b?z#q"], ["//b.com/x", "https://a.com/"],
	["/abs", "http://a.com/b/c"], ["x:y", "http://a.com"], ["http:foo", "http://a.com/b/c"], ["https:foo", "http://a.com/b/c"], ["#x", "mailto:a@b"], ["x", "mailto:a@b"],
	["..", "file:///a/b/c"], ["C|/x", "file:///D:/y"], ["/x", "file:///D:/y"], ["a\\b", "http://h/c/"], ["./a/./b/../c/", "foo://h/x/y"],
], (u, b) => parts(new URL(u, b)))
each("url set", [
	["protocol", "http"], ["protocol", "foo"], ["protocol", "1"], ["host", "b.com:99"], ["host", "b.com:bad"], ["hostname", "c.com:1"], ["hostname", ""], ["port", "8080x"], ["port", ""],
	["port", "443"], ["port", "x"], ["port", "70000"], ["pathname", "a b/../c"], ["pathname", ""], ["pathname", "?x#y"], ["search", "a=b c"], ["search", "?"], ["search", ""], ["hash", "x y"],
	["hash", "#"], ["hash", ""], ["username", "a:b"], ["password", "p@w"], ["href", "http://z/"],
], (k, v) => { const u = new URL("https://u:p@a.com:81/x/y?q=1#h"); u[k] = v; return parts(u) })
t("url href bad", () => { new URL("http://a").href = "nope" })
t("canParse", () => [URL.canParse("x"), URL.canParse("x", "http://a"), URL.parse("nope"), String(URL.parse("http://b"))])
t("url json", () => JSON.stringify({ u: new URL("http://a/b") }))
t("params link", () => {
	const u = new URL("http://a/?x=1"), p = u.searchParams
	p.append("y", "a b&c"); p.delete("x"); const s1 = u.href
	u.search = "?z=9"; const s2 = p.toString()
	p.delete("z")
	return [s1, s2, u.href, p === u.searchParams]
})
each("params", ["a=1&b=2&a=3", "?x=%20+%zz&&=v&k", "é=ü", "a=b=c", "a=%F0%9F%8D%A3&b=%ff"], (s) => [[...new URLSearchParams(s)], String(new URLSearchParams(s))])
t("params init", () => [String(new URLSearchParams({ a: 1, b: null })), String(new URLSearchParams([["x", "1"], ["x", "2"]])), String(new URLSearchParams(new Map([["m", "n"]])))])
t("params bad init", () => new URLSearchParams([["x"]]))
t("params ops", () => {
	const p = new URLSearchParams("b=2&a=1&b=3&c=~!*()'")
	const r = [p.get("b"), p.getAll("b"), p.has("c"), p.has("b", "3"), p.get("zz"), p.size, [...p.keys()]]
	p.set("b", "9"); p.sort(); p.delete("a", "nope")
	return [...r, String(p)]
})
t("params inspect", () => util.inspect(new URLSearchParams("a=1&b=2")))
t("url inspect", () => util.inspect(new URL("http://a.com/x?y=1")))

// ---- text ----
const te = new TextEncoder()
each("encode", ["", "héllo", "🍣", "\ud800x", "a\0b"], (s) => te.encode(s))
t("encodeInto", () => { const b = new Uint8Array(5); return [te.encodeInto("aé🍣b", b), b] })
each("decode", [[0x68, 0xc3, 0xa9], [0xef, 0xbb, 0xbf, 0x41], [0xff, 0x41, 0xc3], [0xf0, 0x9f, 0x8d], [0xe2, 0x82, 0x41], [0xed, 0xa0, 0x80], [0xc0, 0x80], [0xf4, 0x90, 0x80, 0x80]], (...b) => new TextDecoder().decode(Uint8Array.from(b)))
t("decode fatal", () => new TextDecoder("utf-8", { fatal: true }).decode(Uint8Array.of(0xff)))
t("decode bom", () => new TextDecoder("utf-8", { ignoreBOM: true }).decode(Uint8Array.of(0xef, 0xbb, 0xbf, 0x41)))
each("decoder label", ["utf8", " UTF-8 ", "latin1", "ascii", "utf-16", "utf-16le", "windows-1252", "nope"], (l) => new TextDecoder(l).encoding)
t("decode latin1", () => new TextDecoder("windows-1252").decode(Uint8Array.of(0xe9, 0x80, 0x41)))
t("decode utf16", () => new TextDecoder("utf-16le").decode(Uint8Array.of(0xff, 0xfe, 0x41, 0, 0x3c, 0xd8, 0x63, 0xdf)))
t("decode stream", () => { const d = new TextDecoder(), r = []; for (const b of Buffer.from("\ufeffa🍣é")) r.push(d.decode(Uint8Array.of(b), { stream: true })); return [...r, d.decode()] })
t("decode stream cut", () => { const d = new TextDecoder(); return [d.decode(Uint8Array.of(0xf0, 0x9f), { stream: true }), d.decode()] })
each("btoa", ["", "hello", "\xff\xfe", "é", "ü🍣"], (s) => btoa(s))
each("atob", ["aGVsbG8=", "aGVsbG8", " aG Vs\nbG8= ", "a", "aGVs=", "a-_b", "====", "//4="], (s) => atob(s))

// ---- Buffer ----
const encs = ["utf8", "latin1", "ascii", "hex", "base64", "base64url", "utf16le"]
each("buffer round", encs, (e) => { const b = Buffer.from([0, 1, 104, 200, 255, 0xc3, 0xa9, 0x80]); const s = b.toString(e); return [s, Buffer.from(s, e)] })
each("buffer from", [["zz", "hex"], ["abc", "hex"], ["aGk", "base64"], ["a-_+/9", "base64url"], ["YQ==YQ==", "base64"], ["é🍣", "latin1"], ["é🍣", "ucs2"], ["\ud83c", "utf16le"], ["x", "bad"]], (s, e) => Buffer.from(s, e))
t("buffer from others", () => [Buffer.from([1, 256, -1, 1.5]), Buffer.from(new Uint16Array([1, 300])), Buffer.from(Buffer.from("ab")), Buffer.from({ type: "Buffer", data: [1, 2] }), Buffer.from(new String("hi")), Buffer.from({ length: 2, 0: 7 })])
each("buffer from bad", [[5], [null], [{}], [true]], (v) => Buffer.from(v))
t("buffer share", () => { const a = new ArrayBuffer(8), b = Buffer.from(a, 2, 3); b[0] = 9; const s = b.slice(1); s[0] = 8; return [new Uint8Array(a), b.length, s.length, b.byteOffset] })
t("buffer old", () => [Buffer("hi"), new Buffer(3), Buffer(2), Buffer("hi") instanceof Uint8Array, new Buffer([1]) instanceof Buffer].length)
t("buffer alloc", () => [Buffer.alloc(3), Buffer.alloc(5, "ab"), Buffer.alloc(4, 7), Buffer.alloc(4, "YWI=", "base64"), Buffer.alloc(3, Buffer.from([1, 2]))])
t("buffer alloc bad", () => Buffer.alloc(-1))
t("buffer concat", () => [Buffer.concat([Buffer.from("a"), Uint8Array.of(98)]), Buffer.concat([Buffer.from("abc")], 2), Buffer.concat([Buffer.from("a")], 3), Buffer.concat([])])
t("buffer compare", () => [Buffer.compare(Buffer.from("a"), Buffer.from("b")), Buffer.from("abc").compare(Buffer.from("ab")), Buffer.from("abc").equals(Buffer.from("abc")), Buffer.from("xabcx").compare(Buffer.from("abc"), 0, 3, 1, 4)])
t("buffer byteLength", () => [["é🍣"], ["é", "latin1"], ["abcd", "hex"], ["aGk=", "base64"], ["ab", "ucs2"], ["\ud800"]].map((a) => Buffer.byteLength(...a)))
t("buffer search", () => { const b = Buffer.from("this is a buffer is"); return [b.indexOf("is"), b.indexOf("is", 4), b.lastIndexOf("is"), b.lastIndexOf("is", 10), b.indexOf(97), b.includes("zz"), b.indexOf(""), b.indexOf("is", -2), b.indexOf(Buffer.from("a buf")), b.lastIndexOf("this", -20), b.indexOf("6973", 3, "hex")] })
t("buffer write", () => { const b = Buffer.alloc(8); return [b.write("héllo"), b.write("zz", 6), b.write("é🍣", 5), b.write("ff", 0, "hex"), b.write("abc", 1, 2), b] })
t("buffer fill", () => [Buffer.alloc(6).fill("abc", 1, 5), Buffer.alloc(4).fill(257), Buffer.alloc(3).fill("é"), Buffer.alloc(3).fill("")])
t("buffer copy", () => { const a = Buffer.from("abcdef"), b = Buffer.alloc(4); return [a.copy(b, 1, 2), b, a.copy(b, 0, 5), b, a.copy(b, 9)] })
t("buffer ints", () => {
	const b = Buffer.alloc(8), r = []
	for (const [n, v] of [["UInt8", 200], ["Int8", -5], ["UInt16LE", 65000], ["Int16BE", -300], ["UInt32BE", 4e9], ["Int32LE", -2e9], ["FloatLE", 1.5], ["DoubleBE", Math.PI], ["BigInt64LE", -5n], ["BigUInt64BE", 2n ** 60n]]) {
		b.fill(0); r.push(b["write" + n](v), Buffer.from(b), b["read" + n]())
	}
	b.fill(0); r.push(b.writeUIntBE(0x123456789a, 1, 5), b.readUIntBE(1, 5), b.writeIntLE(-70000, 0, 3), b.readIntLE(0, 3), Buffer.from(b))
	return r
})
t("buffer range", () => Buffer.alloc(2).readUInt32LE(0))
t("buffer range offset", () => Buffer.alloc(4).readUInt16LE(3))
t("buffer value range", () => Buffer.alloc(4).writeUInt8(256))
t("buffer swap", () => [Buffer.from([1, 2, 3, 4]).swap16(), Buffer.from([1, 2, 3, 4]).swap32()])
t("buffer json", () => [JSON.stringify(Buffer.from("hi")), JSON.parse(JSON.stringify(Buffer.from("hi")), (k, v) => (v && v.type === "Buffer" ? Buffer.from(v) : v))])
t("buffer slices", () => { const b = Buffer.from("abcdef"); return [b.slice(-3, -1), b.slice(4, 2), b.subarray(1), b.toString("utf8", 1, 3), b.toString(undefined, 2), b.map((x) => x + 1) instanceof Buffer, Buffer.isBuffer(b.subarray(1)), Buffer.isBuffer(new Uint8Array(1))] })
t("buffer isEncoding", () => ["UTF-8", "hex", "nope", "", "binary", "ucs-2"].map((e) => Buffer.isEncoding(e)))
t("buffer keys", () => Object.keys(Buffer.from("ab")))
t("buffer inspect", () => [util.inspect(Buffer.alloc(60, 1)), util.inspect(Buffer.alloc(0))])

// ---- path ----
const path = require("path")
for (const [n, p] of [["posix", path.posix], ["win32", path.win32]]) {
	each(n + " one", ["/a/b/c.txt", "a/b/", "", "/", "..", "a/../../b", "//x//y/./z", "C:\\a\\..\\b.js", "\\\\srv\\share\\x", ".bashrc", "a.b.c", "c:x"], (s) => [p.normalize(s), p.dirname(s), p.basename(s), p.extname(s), p.isAbsolute(s), p.parse(s)])
	each(n + " join", [["a", "..", "b"], ["/a", "/b"], ["", ""], ["a", "", "c/"]], (...a) => p.join(...a))
}
t("path misc", () => [path.posix.resolve("/a", "b", "../c"), path.posix.relative("/a/b/c", "/a/d"), path.posix.relative("/a", "/a"), path.posix.format({ dir: "/x", name: "f", ext: ".t" }), path.basename("a.html", ".html"), path.win32.relative("C:\\a\\b", "C:\\a\\c"), path.sep, path.delimiter])
t("path bad", () => path.join(1))

// ---- querystring, punycode, legacy url ----
const qs = require("querystring")
each("qs parse", ["a=1&b=2&a=3", "a=%20+b&&c", "", "a:1;b:2", "x=%zz", "__proto__=1"], (s) => ({ ...qs.parse(s) }))
t("qs stringify", () => [qs.stringify({ a: [1, "x y"], b: true, c: null, d: "é", e: 1n }), qs.stringify({ a: 1 }, ";", ":"), qs.escape("a&b"), qs.unescape("a%26b")])
t("punycode", () => { const p = require("node:punycode"); return [p.encode("mañana"), p.decode("maana-pta"), p.toASCII("mañana.com"), p.toUnicode("xn--maana-pta.com"), p.ucs2.decode("🍣a")] })
const url = require("url")
each("url.parse", ["http://user:pass@Host.com:8080/p/a/t/h?query=string#hash", "/a?b=c", "//x/y", "mailto:a@b.c", "http://ex.com/a b", "javascript:x", "x", "http://ex.com?x=1"], (u) => ({ ...url.parse(u) }))
t("url.parse query", () => ({ ...url.parse("//h/p?a=1&a=2", true, true) }))
t("url.format", () => [url.format({ protocol: "http", host: "a.com", pathname: "x", query: { q: 1 } }), url.format(new URL("http://u:p@測試.com/p?q#h"), { auth: false, fragment: false, search: false, unicode: true })])
each("url.resolve", [["/one/two/three", "four"], ["http://example.com/", "/one"], ["http://example.com/one", "/two"], ["http://a/b/c", "../../d"]], (a, b) => url.resolve(a, b))
t("file urls", () => [url.fileURLToPath("file:///a%20b/c"), String(url.pathToFileURL("/a b/#c?%")), url.fileURLToPath("file:///C:/x", { windows: true }), String(url.pathToFileURL("C:\\a b", { windows: true }))])
each("file url bad", ["http://x/", "file://host/x", "file:///a%2fb"], (u) => url.fileURLToPath(u))
t("domains", () => [url.domainToASCII("español.com"), url.domainToUnicode("xn--espaol-zwa.com"), url.domainToASCII("xn--iñvalid.com")])
t("urlToHttpOptions", () => { const { hostname, port, auth, path } = url.urlToHttpOptions(new URL("http://a:b@[::1]:8/x?y")); return { hostname, port, auth, path } })

// ---- util ----
class Foo { constructor() { this.x = 1 } get y() { return 2 } }
class Bar extends Map {}
const circular = { name: "c", list: [] }; circular.self = circular; circular.list.push(circular)
const values = {
	primitives: [1, -0, 1n, "a'b", 'a"b\'', "a\nb", true, null, undefined, Symbol("s"), NaN],
	objects: [{}, { a: 1, "b-c": 2, [Symbol("k")]: 3 }, Object.create(null), Object.assign(Object.create(null), { z: 1 }), new Foo(), [], [[]], [1, , 3], [, ,], Object.assign([1], { k: 2 })],
	functions: [function f() {}, () => {}, class A {}, class B extends Foo {}, async () => {}, function* g() {}, Object.assign(function h() {}, { p: 1 })],
	builtins: [new Date(0), new Date(NaN), /x/gi, new Map([["a", { b: 1 }]]), new Set([1, "2"]), new Bar([[1, 2]]), new Map(), new Uint8Array(3), new ArrayBuffer(2), new Number(3), new String("abc"), new WeakMap(), Object(1n), Object(Symbol("q"))],
	deep: { a: { b: { c: { d: 1 } } }, e: [[[[1]]]] },
	accessors: { get a() { return 1 }, set b(v) {}, get c() { return 1 }, set c(v) {} },
	circular,
	long: Array.from({ length: 120 }, (_, i) => i),
	words: Array.from({ length: 30 }, (_, i) => "word" + i * 7),
	wide: { alpha: "a".repeat(40), beta: "b".repeat(40), gamma: "c".repeat(40), delta: ["d".repeat(40), "e".repeat(50)] },
	nested: { users: [{ id: 1, name: "Ben", tags: ["x", "y"] }, { id: 2, name: "Ann", tags: [] }], total: 2, meta: { page: 1, more: { deep: { er: 1 } } } },
	multiline: { s: "line one is here\nline two is here\nline three is here and it goes on for a while so that it wraps over the width of it" },
	tagged: { [Symbol.toStringTag]: "T", a: 1 },
	custom: { [util.inspect.custom]: (d, o) => "<custom " + d + ">" },
}
for (const [k, v] of Object.entries(values)) out("inspect " + k + ": " + util.inspect(v))
out("inspect options: " + [util.inspect(values.deep, { depth: 0 }), util.inspect(values.deep, false, null), util.inspect(values.nested, { compact: false }), util.inspect({ b: 1, a: 2 }, { sorted: true }), util.inspect([1, 2, 3], { maxArrayLength: 1 }), util.inspect("abcdef", { maxStringLength: 2 }), util.inspect({ a: 1, b: "x", c: null, d: [undefined] }, { colors: true }), util.inspect(values.accessors, { getters: true }), util.inspect(values.wide, { breakLength: Infinity })].join("\n"))
out("format: " + [
	util.format("%s %d %i %f %j %o %O %c %% %x", "a", "42", "42.9", "1.5", { a: 1 }, [1], { b: { c: {} } }, "css", "more"), util.format("%s", { a: { b: 1 } }), util.format("%s", Symbol("a")), util.format("%s", -0),
	util.format("a", "b", { c: 1 }), util.format(1, 2, "3"), util.format("%s"), util.format("%d", "x"), util.format("%s", [1, [2]]), util.format("%s", 5n), util.format("%s", new Date(0)), util.format("100%", 1), util.format("%s", null, undefined), util.format(),
].join("\n"))
t("deep strict", () => [[{ a: 1 }, { a: 1 }], [[1, 2], [1, 2, 3]], [new Set([{ a: 1 }]), new Set([{ a: 1 }])], [new Map([[1, 2]]), new Map([[1, 3]])], [NaN, NaN], [0, -0], [1, "1"], [new Date(1), new Date(1)], [/a/g, /a/i], [new Foo(), { x: 1 }], [Object(1), Object(1)], [Uint8Array.of(1), Uint8Array.of(1)], [new Error("a"), new Error("b")], [[1, , 2], [1, undefined, 2]], [circular, circular]].map(([a, b]) => util.isDeepStrictEqual(a, b)))
t("types", () => { const T = util.types; return [T.isDate(new Date()), T.isDate({}), T.isRegExp(/a/), T.isMap(new Map()), T.isSet(new Map()), T.isPromise(Promise.resolve()), T.isTypedArray(Buffer.alloc(1)), T.isUint8Array(Buffer.alloc(1)), T.isDataView(new DataView(new ArrayBuffer(1))), T.isAnyArrayBuffer(new ArrayBuffer(1)), T.isAsyncFunction(async () => {}), T.isGeneratorFunction(function* () {}), T.isNumberObject(Object(1)), T.isStringObject("x"), T.isBoxedPrimitive(Object("x")), T.isNativeError(new TypeError()), T.isArrayBufferView(Buffer.alloc(1)), T.isGeneratorObject((function* () {})())] })
t("util misc", () => { function A() {} function B() {} util.inherits(A, B); return [new A() instanceof B, A.super_ === B, util.stripVTControlCharacters("\x1b[31mx\x1b[0m"), util.styleText("red", "x"), util.toUSVString("\ud800"), util.inspect(util.promisify)] })

// ---- events ----
t("events", () => {
	const E = require("events"), log = [], e = new E()
	e.on("newListener", (n) => log.push("new " + String(n)))
	const f = (...a) => log.push("f", ...a)
	e.on("x", f).once("x", (v) => log.push("once " + v)).prependListener("x", () => log.push("first"))
	log.push(e.emit("x", 1, 2), e.emit("x", 3), e.emit("none"), e.listenerCount("x"), e.eventNames(), e.listeners("x").length)
	e.off("x", f)
	log.push(e.emit("x"))
	e.removeAllListeners()
	log.push(e.emit("x"), E.EventEmitter === E, E.defaultMaxListeners)
	function Old() { E.call(this) }
	util.inherits(Old, E)
	const o = new Old(); o.on("a", function () { log.push(this === o) }); o.emit("a")
	class Sub extends E {}
	log.push(new Sub() instanceof E)
	return log
})
t("events error", () => new (require("events"))().emit("error", new RangeError("x")))
t("events error value", () => new (require("events"))().emit("error", "x"))
t("events remove in emit", () => { const e = new (require("events"))(), log = []; const b = () => log.push("b"); e.on("x", () => { log.push("a"); e.off("x", b) }); e.on("x", b); e.emit("x"); e.emit("x"); return log })

// ---- EventTarget ----
t("event target", () => {
	const et = new EventTarget(), log = []
	const o = { handleEvent(e) { log.push("obj " + e.type, this === o) } }
	et.addEventListener("x", o); et.addEventListener("x", o)
	et.addEventListener("x", function (e) { log.push(this === et, e.target === et, true); e.preventDefault() }, { once: true })
	et.addEventListener("x", (e) => e.preventDefault(), { passive: true })
	const e1 = new Event("x", { cancelable: true })
	log.push(et.dispatchEvent(e1), e1.defaultPrevented, e1.eventPhase, e1.currentTarget, et.dispatchEvent(new Event("x")))
	et.addEventListener("y", (e) => { log.push("y1"); e.stopImmediatePropagation() }); et.addEventListener("y", () => log.push("y2"))
	et.dispatchEvent(new CustomEvent("y", { detail: 5 }))
	return [...log, new CustomEvent("z", { detail: { a: 1 } }).detail]
})
t("dispatch bad", () => new EventTarget().dispatchEvent({}))

// ---- structuredClone, DOMException ----
t("clone", () => {
	const shared = { s: 1 }
	const v = { d: new Date(5), r: /a/g, m: new Map([[{ k: 1 }, new Set([1])]]), b: Uint8Array.of(1, 2), a: [1, , 3], n: null, u: undefined, x: shared, y: shared, big: 5n, e: Object(1), f: new Foo() }
	v.self = v
	const c = structuredClone(v)
	return [c, c !== v, c.self === c, c.x === c.y, c.x !== shared, c.f instanceof Foo]
})
t("clone error", () => { const c = structuredClone(new RangeError("bad", { cause: { a: 1 } })); return [c instanceof RangeError, c.message, c.name, c.cause] })
each("clone bad", ["f", "s", "w"], (k) => structuredClone({ f: () => {}, s: Symbol("x"), w: new WeakMap() }[k]))
t("clone buffer", () => { const b = Uint8Array.of(1, 2, 3, 4), c = structuredClone({ a: b.subarray(1), b: b.subarray(2) }); return [c.a, c.b, c.a.buffer === c.b.buffer, c.a.byteOffset] })
t("clone transfer", () => { const b = new ArrayBuffer(4), c = structuredClone(b, { transfer: [b] }); return [b.byteLength, c.byteLength] })
t("DOMException", () => { const e = new DOMException("m", "AbortError"); return [e.name, e.message, e.code, e instanceof Error, DOMException.ABORT_ERR, String(e), Object.prototype.toString.call(e), new DOMException().name, new DOMException("a", { name: "N", cause: 1 }).cause] })

// ---- crypto ----
const crypto_ = require("crypto")
each("hash", ["md5", "sha1", "SHA256", "sha384", "sha512", "sha512-256", "sha3-256", "RSA-SHA256", "nope"], (a) => crypto_.createHash(a).update("héllo").update(Buffer.from([1, 2])).digest("hex"))
t("hash more", () => {
	const h = crypto_.createHash("sha256").update("a"), c = h.copy()
	return [h.digest("base64"), c.update("b").digest("base64url"), crypto_.createHash("md5").update("6869", "hex").digest(), crypto_.hash("sha1", "x")]
})
t("hash twice", () => { const h = crypto_.createHash("md5"); h.digest(); h.digest() })
t("hash bad data", () => crypto_.createHash("md5").update(5))
t("hmac", () => [crypto_.createHmac("sha256", "key").update("data").digest("hex"), crypto_.createHmac("sha1", Buffer.from("k")).digest("base64")])
t("timingSafeEqual", () => [crypto_.timingSafeEqual(Buffer.from("a"), Buffer.from("a")), crypto_.timingSafeEqual(Buffer.from("a"), Buffer.from("b"))])
t("timingSafeEqual length", () => crypto_.timingSafeEqual(Buffer.from("a"), Buffer.from("ab")))
t("random", () => [crypto_.randomBytes(5).length, /^[\da-f]{8}-[\da-f]{4}-4[\da-f]{3}-[89ab][\da-f]{3}-[\da-f]{12}$/.test(crypto_.randomUUID()), /4/.test(crypto.randomUUID()[14]), crypto.getRandomValues(new Uint32Array(4)).some((x) => x), crypto_.randomInt(5) < 5, crypto_.randomInt(3, 4), crypto_.randomFillSync(Buffer.alloc(4), 4)])
t("getRandomValues big", () => crypto.getRandomValues(new Uint8Array(65537)))
t("getRandomValues float", () => crypto.getRandomValues(new Float32Array(1)))
const kdfs = {
	pbkdf2: [["password", "salt", 1, 20, "sha1"], ["password", "salt", 4096, 20, "sha1"], ["passwordPASSWORDpassword", Buffer.from("saltSALT"), 1000, 100, "SHA512"], ["p", "s", 1, 8, "nope"], ["p", "s", 0, 8, "sha1"], ["p", "s", 1, -1, "sha1"], ["p", "s", 1, 8], [5, "s", 1, 8, "sha1"]],
	hkdf: [["sha256", Buffer.alloc(22, 11), Buffer.from("000102030405060708090a0b0c", "hex"), Buffer.from("f0f1f2f3f4f5f6f7f8f9", "hex"), 42], ["sha512", "key", "", "", 64], ["sha1", "k", "s", "i", 5101], ["nope", "k", "s", "i", 1], ["sha1", "k", "s", "x".repeat(1025), 1]],
	scrypt: [["", "", 64, { N: 16, r: 1, p: 1 }], ["password", "NaCl", 64, { N: 1024, r: 8, p: 16 }], ["pleaseletmein", "SodiumChloride", 64], ["p", "s", 32, { cost: 4096, blockSize: 4, parallelization: 2 }], ["p", "s", 32, { N: 15 }], ["p", "s", 32, { N: 65536 }], ["p", "s", 32, { N: 32768, maxmem: 2 ** 26 }], ["p", "s", 32, { N: 16, cost: 16 }], ["p", "s", 0]],
}
for (const [name, list] of Object.entries(kdfs)) each(name, list, (...a) => Buffer.from(crypto_[name + "Sync"](...a)).toString("hex"))
t("randomInt bad", () => crypto_.randomInt(3, 3))

// ---- string_decoder, assert, os, others ----
const { StringDecoder } = require("string_decoder")
each("string_decoder", ["utf8", "base64", "hex", "latin1"], (e) => { const d = new StringDecoder(e), r = []; for (const b of Buffer.from("a€🍣")) r.push(d.write(Buffer.of(b))); return [...r, d.end()] })
t("string_decoder cut", () => { const d = new StringDecoder(); return [d.write(Buffer.of(0xe2, 0x82)), d.end(), d.write(Buffer.from("x"))] })
const assert = require("assert")
t("assert ok", () => { assert(1); assert.ok(1); assert.equal(1, "1"); assert.deepEqual({ a: 1 }, { a: "1" }); assert.strict.equal(1, 1); assert.throws(() => { throw new TypeError("x") }, TypeError); assert.throws(() => { throw new TypeError("x") }, { message: "x" }); assert.throws(() => { throw new Error("abc") }, /abc/); assert.doesNotThrow(() => {}); assert.match("abc", /b/); assert.notDeepStrictEqual({ a: 1 }, { a: "1" }); assert.ifError(null) })
each("assert fails", ["ok", "equal", "deepStrictEqual", "throws", "notStrictEqual", "fail", "ifError"], (k) => ({ ok: () => assert(0), equal: () => assert.equal(1, 2), deepStrictEqual: () => assert.deepStrictEqual({ a: 1 }, { a: "1" }), throws: () => assert.throws(() => {}), notStrictEqual: () => assert.notStrictEqual(1, 1), fail: () => assert.fail("x"), ifError: () => assert.ifError(new Error("x")) })[k]())
t("assert message", () => { try { assert.strictEqual(1, 2) } catch (e) { return [e.message.trim(), e.actual, e.expected, e.operator, e.generatedMessage, e.name] } })
t("assert own message", () => { try { assert(false, "mine") } catch (e) { return [e.message, e.generatedMessage] } })
t("assert own error", () => assert(false, new SyntaxError("x")))
const os = require("os")
t("os", () => [os.EOL, os.constants.signals.SIGTERM, typeof os.cpus().length, typeof os.tmpdir(), os.constants.errno.ENOENT])
t("require", () => [require("node:path") === require("path"), require("fs").promises === require("fs/promises"), require("module").isBuiltin("fs"), require("module").isBuiltin("nope"), require("path/posix") === path.posix, require("buffer").Buffer === Buffer, require("util/types") === util.types, require("url").URL === URL, require("process") === process, require("timers").setTimeout === setTimeout])
t("require missing", () => require("node:nope"))
t("globals", () => ["URL", "URLSearchParams", "TextEncoder", "TextDecoder", "structuredClone", "Event", "EventTarget", "performance", "crypto", "navigator", "atob"].map((k) => [typeof globalThis[k], Object.keys(globalThis).includes(k)]).filter(([a, b]) => a === "undefined").length)
t("process", () => [process.cwd() === path.resolve("."), typeof process.pid, process.hrtime().length, typeof process.hrtime.bigint(), process.version[0], typeof process.memoryUsage().heapUsed, process.uptime() > 0, performance.now() > 0, performance.timeOrigin > 1e12])
