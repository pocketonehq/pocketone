// WebAssembly's JS API, run in Node for cases.golden and in PocketOne to compare.
"use strict"
const print = globalThis.__print ?? ((s) => console.log(s))
const fs = require("fs"), path = require("path")
const read = (n) => fs.readFileSync(path.join(__dirname, n + ".wasm"))
const show = (v) => typeof v === "bigint" ? v + "n" : typeof v === "function" ? "fn " + v.name + "/" + v.length :
	Array.isArray(v) ? "[" + v.map(show).join(", ") + "]" : Object.is(v, -0) ? "-0" : typeof v === "string" ? JSON.stringify(v) : String(v)
const vague = ["overflow", "indirect null", "indirect past"] // wazero has one message for what V8 has two for
const t = (name, f) => {
	let r
	try { r = show(f()) } catch (e) { r = "throws " + e.name + ((e.name === "RangeError" || e instanceof WebAssembly.RuntimeError) && !vague.includes(name) ? ": " + e.message : "") }
	print(name + " = " + r)
}
globalThis.__finished = (async () => {
	const M = new WebAssembly.Module(read("main"))
	t("kinds", () => WebAssembly.Module.imports(M).map((x) => [x.module, x.name, x.kind].join(".")))
	t("export kinds", () => WebAssembly.Module.exports(M).map((x) => x.name + ":" + x.kind))
	t("strings", () => [String(WebAssembly), String(M), Object.prototype.toString.call(M), typeof WebAssembly])
	t("validate", () => [WebAssembly.validate(read("main")), WebAssembly.validate(new Uint8Array([0, 97, 115, 109, 2, 0, 0, 0])), WebAssembly.validate(new Uint8Array(3))])
	t("bad module", () => new WebAssembly.Module(new Uint8Array([1, 2, 3, 4, 5, 6, 7, 8])))
	t("not bytes", () => new WebAssembly.Module("x"))
	t("no new", () => WebAssembly.Module(read("main")))

	const logged = [], table = new WebAssembly.Table({ element: "anyfunc", initial: 2 })
	const counter = new WebAssembly.Global({ value: "i32", mutable: true }, 10)
	const env = {
		log: (...a) => { logged.push(...a) }, pair: (n) => [n + 1, BigInt(n) * 2n], base: 7, counter, table, keep: (x) => x,
	}
	t("no imports", () => new WebAssembly.Instance(M))
	t("empty module", () => new WebAssembly.Instance(M, {}))
	for (const [k, v] of [["log", 1], ["base", "7"], ["base", 7n], ["counter", 3], ["table", {}], ["table", new WebAssembly.Table({ element: "anyfunc", initial: 1 })], ["counter", new WebAssembly.Global({ value: "i64", mutable: true })]]) {
		t(`link ${k} ${typeof v}`, () => new WebAssembly.Instance(M, { env: { ...env, [k]: v } }))
	}
	const inst = new WebAssembly.Instance(M, { env }), e = inst.exports
	t("exports", () => [Object.isFrozen(e), Object.getPrototypeOf(e), Object.keys(e).length, inst instanceof WebAssembly.Instance])
	t("functions", () => [e.add, e.mix, e.add === e.add, typeof e.add, e.add instanceof Function, Object.getPrototypeOf(e.add) === Function.prototype])
	t("new add", () => new e.add(1, 2))
	t("add", () => [e.add(1, 2), e.add(2147483647, 1), e.add("5", 1.9), e.add(1), e.add(), e.add({ valueOf: () => 9 }, true)])
	t("add64", () => [e.add64(1n, 2n), e.add64(9223372036854775807n, 1n), e.add64("5", 1n)])
	t("add64 number", () => e.add64(1, 2))
	t("mix", () => [e.mix(1.1, 2.2), e.mix(-0, NaN), e.mix(Infinity, 1e300)])
	t("based", () => e.based())
	t("bump", () => [e.bump(), counter.value, (counter.value = 100), e.bump(), counter.value])
	t("log", () => { e.callLog(3); e.callLog(-1); return logged })
	t("pair", () => e.callPair(20))
	t("globals", () => [e.answer.value, e.answer instanceof WebAssembly.Global, e.f64.value, (e.f64.value = 2.5), e.f64.value, e.fr.value, e.f64.valueOf()])
	t("immutable", () => { e.answer.value = 1 })
	t("fr", () => { e.fr.value = e.add; return [e.fr.value === e.add, e.fr.value(3, 4)] })
	t("fr not fn", () => { e.fr.value = () => 1 })

	const buf = e.memory.buffer
	t("memory", () => [buf instanceof ArrayBuffer, buf.byteLength, e.memory.buffer === buf, Buffer.from(buf, 16, 5).toString(), String(e.memory)])
	t("shared", () => { new Uint8Array(buf)[100] = 77; e.store(101, 78); return [e.load(100), new Uint8Array(buf)[101]] })
	t("grow", () => [e.memory.grow(1), buf.byteLength, e.memory.buffer.byteLength, e.memory.buffer === buf, new Uint8Array(e.memory.buffer)[100]])
	const b2 = e.memory.buffer
	t("grow inside", () => [e.grow(1), b2.byteLength, e.memory.buffer.byteLength, e.load(101)])
	t("grow past", () => [e.grow(5)])
	t("grow past js", () => e.memory.grow(5))
	t("grow 0", () => { const b = e.memory.buffer; return [e.memory.grow(0), b.byteLength, e.memory.buffer.byteLength] })
	t("load past", () => e.load(1 << 30))
	t("transfer", () => e.memory.buffer.transfer())
	t("clone transfer", () => structuredClone(e.memory.buffer, { transfer: [e.memory.buffer] }))
	t("clone", () => structuredClone(e.memory.buffer).byteLength)

	t("own", () => [e.own.length, e.own.get(0) === e.add, e.own.get(1)(6, 7), e.own.get(1) === e.own.get(1), e.own.get(3), e.own.get(1)])
	t("own log", () => { e.own.get(2)(55); return logged.at(-1) })
	t("own past", () => e.own.get(4))
	t("own set", () => { e.own.set(3, e.own.get(1)); return [e.ownIndirect(3, 5, 5), e.own.get(3) === e.own.get(1)] })
	t("own set js", () => e.own.set(3, () => 1))
	t("own set null", () => { e.own.set(3, null); return e.own.get(3) })
	t("own set none", () => { e.own.set(3, e.add); e.own.set(3); return e.own.get(3) })
	t("own grow", () => [e.own.grow(2), e.own.length, e.own.grow(1, e.add), e.own.get(6) === e.add, e.own.get(5)])
	t("own grow past", () => e.own.grow(100))
	t("indirect null", () => e.ownIndirect(5, 1, 1))
	t("indirect sig", () => e.ownIndirect(2, 1, 1))
	t("indirect past", () => e.ownIndirect(50, 1, 1))
	t("shared table", () => [table.get(1)(3, 3), e.indirect(1, 4, 4), table.get(0)])
	t("hidden", () => [e.hiddenRef()(2, 8), e.hiddenRef() === table.get(1), e.hiddenRef() === e.own.get(1)])
	t("setOwn", () => { e.setOwn(3, e.hiddenRef()); return e.own.get(3) === e.hiddenRef() })

	const o = { a: 1 }
	t("externref", () => { e.keepRef(0, o); e.keepRef(1, undefined); e.keepRef(2, null); return [e.getRef(0) === o, e.getRef(1), e.getRef(2), e.refs.get(0) === o] })
	t("isNull", () => [e.isNull(null), e.isNull(undefined), e.isNull(0), e.isNull()])
	t("roundtrip", () => [e.roundtrip("text"), e.roundtrip(5), e.roundtrip(Symbol.iterator) === Symbol.iterator, e.roundtrip(null)])
	t("refs set", () => { e.refs.set(1, "s"); e.refs.set(2); return [e.getRef(1), e.getRef(2), e.refs.grow(2, 9), e.refs.get(4), e.refs.length] })
	for (let i = 0; i < 2000; i++) e.roundtrip({ i })
	t("still", () => [e.getRef(0) === o, e.getRef(1), e.refs.get(3)])

	t("div", () => e.div(7, 2))
	t("div 0", () => e.div(1, 0))
	t("overflow", () => e.div(-2147483648, -1))
	t("trunc", () => e.trunc(NaN))
	t("trap", () => e.trap())
	t("trap stack", () => { try { e.trap() } catch (x) { return [x instanceof WebAssembly.RuntimeError, x instanceof Error, /wasm/.test(x.stack)] } })
	t("recurse", () => e.recurse(1))
	t("after", () => e.add(1, 1))

	// errors thrown by imports come through as they are
	const err = new Error("mine")
	const thrower = new WebAssembly.Instance(M, { env: { ...env, log() { throw err }, pair: () => 5, table: new WebAssembly.Table({ element: "anyfunc", initial: 2, maximum: 5 }) } }).exports
	t("throws", () => { try { thrower.callLog(1) } catch (x) { return x === err } })
	t("not iterable", () => thrower.callPair(1))
	t("after throws", () => thrower.add(2, 2))

	// two instances over one memory and table
	const memory = new WebAssembly.Memory({ initial: 1, maximum: 3 }), shared = new WebAssembly.Table({ element: "anyfunc", initial: 1 })
	const js = (x) => x * 2
	const O = new WebAssembly.Module(read("other"))
	const o1 = new WebAssembly.Instance(O, { a: { memory, add: e.add, table: shared, js } }).exports
	const o2 = new WebAssembly.Instance(O, { a: { memory, add: o1.add, table: shared, js: o1.js } }).exports
	t("two", () => { new Uint8Array(memory.buffer)[9] = 5; return [o1.peek(9), o2.peek(9), o1.sum3(1, 2, 3), o2.sum3(1, 2, 3), o1.memory === memory, o1.add === e.add, o1.js === js, o1.js(4), o2.js === o1.js] })
	t("two grow", () => [memory.grow(1), o1.size(), o2.size(), new Uint8Array(memory.buffer)[9]])
	t("two table", () => [shared.get(0)(9, 4), shared.get(0).name])
	t("bad sig", () => new WebAssembly.Instance(O, { a: { memory, add: e.load, table: shared, js } }))
	t("small memory", () => new WebAssembly.Instance(M, { env: { ...env, table: shared } }))

	// what JS makes
	t("Memory", () => [new WebAssembly.Memory({ initial: 0 }).buffer.byteLength, new WebAssembly.Memory({ initial: 2 }).buffer.byteLength])
	t("Memory bad", () => new WebAssembly.Memory())
	t("Memory bad 2", () => new WebAssembly.Memory({}))
	t("Memory range", () => { new WebAssembly.Memory({ initial: 3, maximum: 2 }) })
	t("Memory grow", () => { const m = new WebAssembly.Memory({ initial: 1, maximum: 2 }); return [m.grow(1), m.buffer.byteLength, m.grow(0)] })
	t("Table", () => { const x = new WebAssembly.Table({ element: "externref", initial: 2 }, "z"); return [x.get(0), x.get(1), x.length, x.grow(1), x.get(2)] })
	t("Table bad", () => new WebAssembly.Table({ element: "i32", initial: 1 }))
	t("Global", () => [new WebAssembly.Global({ value: "i64" }).value, new WebAssembly.Global({ value: "i64" }, 5n).value, new WebAssembly.Global({ value: "f32" }, 1.1).value, new WebAssembly.Global({ value: "externref" }, o).value === o, new WebAssembly.Global({ value: "anyfunc" }).value])
	t("Global bad", () => new WebAssembly.Global({ value: "x" }))
	t("Global i64 number", () => new WebAssembly.Global({ value: "i64" }, 5))

	// promises
	const r = await WebAssembly.instantiate(read("main"), { env: { ...env, table: new WebAssembly.Table({ element: "anyfunc", initial: 2 }) } })
	t("instantiate", () => [Object.keys(r).join(), r.instance.exports.add(1, 2), r.module instanceof WebAssembly.Module])
	const i2 = await WebAssembly.instantiate(await WebAssembly.compile(read("start")), { env: { hi: (x) => logged.push("start " + x) } })
	t("start", () => [i2 instanceof WebAssembly.Instance, logged.at(-1)])
	for (const [n, p] of [["compile", () => WebAssembly.compile(new Uint8Array(9))], ["link", () => WebAssembly.instantiate(read("start"), {})], ["start throws", () => WebAssembly.instantiate(read("start"), { env: { hi() { throw new RangeError("s") } } })]]) {
		try { await p(); print(n + " no error") } catch (x) { print(n + " " + x.name) }
	}
	const res = (type) => new Response(read("start"), { headers: { "content-type": type } })
	const i3 = await WebAssembly.instantiateStreaming(res("application/wasm"), { env: { hi: (x) => logged.push("stream " + x) } })
	t("streaming", () => [i3.instance instanceof WebAssembly.Instance, logged.at(-1)])
	try { await WebAssembly.compileStreaming(res("text/plain")) } catch (x) { print("stream type " + x.name) }
	t("custom", () => WebAssembly.Module.customSections(M, "name").length)
	t("props", () => [Object.keys(WebAssembly).sort(), Object.getOwnPropertyNames(WebAssembly).length >= 13, WebAssembly.Memory.length, Object.keys(WebAssembly.Memory.prototype).sort()])
})()
