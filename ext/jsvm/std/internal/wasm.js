// WebAssembly (the WebAssembly JavaScript and Web APIs), over wasm.go.
"use strict"
const { isAnyArrayBuffer } = require("internal/types")
const compileNative = native("wasmCompile"), moduleInfo = native("wasmModuleInfo"), custom = native("wasmCustom"),
	link = native("wasmInstantiate"), make = native("wasmNew"), bufferOf = native("wasmBuffer"), growMemory = native("wasmGrow"),
	tableOp = native("wasmTable"), globalOp = native("wasmGlobal"), toBuffer = native("toBuffer")

const errorClass = (name) => {
	const C = { [name]: class extends Error {
		constructor(message, options) {
			super(message, options)
			if (new.target === C) Error.captureStackTrace?.(this, C)
		}
	} }[name]
	Object.defineProperty(C.prototype, "name", { value: name, writable: true, configurable: true })
	return C
}
const CompileError = errorClass("CompileError"), LinkError = errorClass("LinkError"), RuntimeError = errorClass("RuntimeError")
const errors = { CompileError, LinkError, RuntimeError, TypeError, RangeError }

native("wasmInit")((kind, message, trace) => {
	const e = new errors[kind](message)
	if (trace) {
		const lines = trace.split("\n").filter((l) => l.trim()).map((l) => "    at wasm: " + l.trim())
		Object.defineProperty(e, "stack", { value: lines.join("\n") + "\n" + e.stack, writable: true, configurable: true })
	}
	return e
})

const shared = native("wasmShared")
const own = Symbol("own") // a constructor's argument when we make the object ourselves
const isObject = (v) => v !== null && (typeof v === "object" || typeof v === "function")
const tag = (C, name) => Object.defineProperty(C.prototype, Symbol.toStringTag, { value: "WebAssembly." + name, configurable: true })
const listed = (C) => { // Web IDL: attributes and operations are enumerable
	for (const [k, d] of Object.entries(Object.getOwnPropertyDescriptors(C.prototype))) {
		if (k !== "constructor") Object.defineProperty(C.prototype, k, { ...d, enumerable: true })
	}
}
const index = (v, what) => {
	const n = Number(v)
	if (!Number.isFinite(n) || Math.trunc(n) < 0 || Math.trunc(n) > 0xffffffff) throw new TypeError(`${what} must be convertible to a valid number`)
	return Math.trunc(n)
}
const limit = (o, key, what, most) => {
	const v = o[key]
	if (v === undefined) return undefined
	const n = index(v, `${what}: Property '${key}'`)
	if (n > most) throw new TypeError(`${what}: Property '${key}': value ${n} is above the upper bound`)
	return n
}
const limits = (o, what, most) => {
	const initial = limit(o, "initial", what, most) ?? limit(o, "minimum", what, most)
	if (initial === undefined) throw new TypeError(`${what}: Property 'initial' is required`)
	const maximum = limit(o, "maximum", what, 0xffffffff)
	if (maximum !== undefined && maximum < initial) throw new RangeError(`${what}: Property 'maximum': value ${maximum} is below the lower bound ${initial}`)
	return [initial, maximum]
}

const bytesOf = (source, what) => {
	let b = source
	if (!ArrayBuffer.isView(b) && !isAnyArrayBuffer(b)) {
		try {
			b = toBuffer(source) // Go's bytes, as $os.readFile gives
		} catch {
			throw new TypeError(`${what}: Argument 0 must be a buffer source`)
		}
	}
	if (b.byteLength === 0) throw new CompileError(`${what}: BufferSource argument is empty`)
	return b
}
const failed = (e, what) => new CompileError(`${what}: ${e.message}`)
const compile = async (source, what) => {
	const bytes = bytesOf(source, what)
	let m
	try {
		m = await compileNative.async(bytes)
	} catch (e) {
		throw failed(e, what)
	}
	return new Module(own, m)
}

class Module {
	#m
	#info
	constructor(source, m) {
		if (source === own) {
			this.#m = m
			return
		}
		const what = "WebAssembly.Module()"
		const bytes = bytesOf(source, what)
		try {
			this.#m = compileNative(bytes)
		} catch (e) {
			throw failed(e, what)
		}
	}
	static of(m) { return isObject(m) && #m in m ? m.#m : undefined }
	static info(m) { return m.#info ??= moduleInfo(m.#m) }
	static exports(m) { return check(m, "exports").#list(1) }
	static imports(m) { return check(m, "imports").#list(0) }
	static customSections(m, name) {
		check(m, "customSections")
		if (name === undefined) throw new TypeError("WebAssembly.Module.customSections(): Argument 1 is required")
		return custom(m.#m, String(name))
	}
	#list(i) {
		return infoOf(this)[i].map((x) => i ? { name: x[0], kind: x[1] } : { module: x[0], name: x[1], kind: x[2] })
	}
}
const { of: moduleOf, info: infoOf } = Module
delete Module.of
delete Module.info
const check = (m, fn) => {
	if (!moduleOf(m)) throw new TypeError(`WebAssembly.Module.${fn}(): Argument 0 must be a WebAssembly.Module`)
	return m
}

const refs = {} // by kind: what link needs of a Memory, Table or Global
const classes = {}

class Instance {
	#cell
	constructor(module, importObject) {
		if (!moduleOf(module)) throw new TypeError("WebAssembly.Instance(): Argument 0 must be a WebAssembly.Module")
		if (importObject !== undefined && !isObject(importObject)) throw new TypeError("WebAssembly.Instance(): Argument 1 must be an object")
		const [imports, exports] = infoOf(module)
		if (imports.length && importObject === undefined) throw new TypeError("WebAssembly.Instance(): Imports argument must be present and must be an object")
		const given = imports.map(([mod, name], i) => {
			const from = importObject[mod]
			if (!isObject(from)) throw new TypeError(`WebAssembly.Instance(): Import #${i} "${mod}": module is not an object or function`)
			return from[name]
		})
		const [cell, ...got] = link(moduleOf(module), given.map((v, i) => refs[imports[i][2]]?.(v) ?? v))
		this.#cell = cell
		const out = Object.create(null), made = {}
		exports.forEach(([name, kind], i) => {
			let v = got[i]
			if (kind !== "function") {
				if (typeof v !== "number") v = new classes[kind](own, cell, v)
				else v = refs[kind](given[v]) ? given[v] : new classes[kind](own, null, null, given[v])
			}
			out[name] = v
		})
		Object.defineProperty(this, "exports", { value: Object.freeze(out), enumerable: true, configurable: true })
	}
}

class Memory {
	#cell
	#ref
	constructor(descriptor, cell, ref) {
		if (descriptor === own) {
			this.#cell = cell
			this.#ref = ref
			return
		}
		const what = "WebAssembly.Memory()"
		if (!isObject(descriptor)) throw new TypeError(`${what}: Argument 0 must be a memory descriptor`)
		const [min, max] = limits(descriptor, what, 65536)
		if (descriptor.shared) throw new TypeError(`${what}: shared memory isn't supported`)
		;[this.#cell, this.#ref] = make("memory", "", false, min, max === undefined ? undefined : Math.min(max, 65536), undefined)
	}
	static ref(m) { return isObject(m) && #ref in m ? m.#ref : undefined }
	get buffer() { return bufferOf(this.#ref) }
	grow(delta) {
		const n = index(delta, "WebAssembly.Memory.grow(): Argument 0")
		const had = n > 65536 ? -1 : growMemory(this.#ref, n)
		if (had < 0) throw new RangeError("WebAssembly.Memory.grow(): Maximum memory size exceeded")
		return had
	}
}

class Table {
	#cell
	#ref
	constructor(descriptor, cell, ref) {
		if (descriptor === own) {
			this.#cell = cell
			this.#ref = ref
			return
		}
		const what = "WebAssembly.Table()"
		if (!isObject(descriptor)) throw new TypeError(`${what}: Argument 0 must be a table descriptor`)
		const element = String(descriptor.element)
		if (!["anyfunc", "funcref", "externref"].includes(element)) throw new TypeError(`${what}: Descriptor property 'element' must be a WebAssembly reference type`)
		const [min, max] = limits(descriptor, what, 10000000)
		;[this.#cell, this.#ref] = make("table", element, true, min, max, arguments.length > 1 ? cell ?? (element === "externref" ? cell : null) : undefined)
	}
	static ref(t) { return isObject(t) && #ref in t ? t.#ref : undefined }
	get length() { return tableOp(this.#ref, "length") }
	get(i) { return tableOp(this.#ref, "get", index(i, "WebAssembly.Table.get(): Argument 0")) }
	set(i, ...value) {
		if (value.length > 1) value.length = 1
		tableOp(this.#ref, "set", index(i, "WebAssembly.Table.set(): Argument 0"), ...value)
	}
	grow(delta, ...value) {
		if (value.length > 1) value.length = 1
		return tableOp(this.#ref, "grow", index(delta, "WebAssembly.Table.grow(): Argument 0"), ...value)
	}
}

const valueTypes = ["i32", "i64", "f32", "f64", "v128", "externref", "anyfunc", "funcref"]
class Global {
	#cell
	#ref
	#value // of an import that was a plain number
	constructor(descriptor, cell, ref, value) {
		if (descriptor === own) {
			this.#cell = cell
			this.#ref = ref
			this.#value = value
			return
		}
		const what = "WebAssembly.Global()"
		if (!isObject(descriptor)) throw new TypeError(`${what}: Argument 0 must be a global descriptor`)
		const mutable = !!descriptor.mutable, type = String(descriptor.value)
		if (!valueTypes.includes(type)) throw new TypeError(`${what}: Descriptor property 'value' must be a WebAssembly type`)
		if (type === "v128") throw new TypeError(`${what}: a v128 global can't be made from JavaScript`)
		let v = arguments.length > 1 ? cell : undefined
		if (v === undefined && type !== "externref") v = type === "i64" ? 0n : type === "anyfunc" || type === "funcref" ? null : 0
		;[this.#cell, this.#ref] = make("global", type, mutable, 0, undefined, v)
	}
	static ref(g) { return isObject(g) && #ref in g ? g.#ref : undefined }
	get value() { return this.#ref ? globalOp(this.#ref) : this.#value }
	set value(v) { globalOp(this.#ref, v) }
	valueOf() { return this.value }
}
Object.assign(classes, { memory: Memory, table: Table, global: Global })
for (const [kind, C] of Object.entries(classes)) {
	refs[kind] = C.ref
	delete C.ref
	Object.defineProperty(C, "length", { value: 1, configurable: true })
}
Object.defineProperty(Module, "length", { value: 1, configurable: true })
Object.defineProperty(Instance, "length", { value: 1, configurable: true })
for (const C of [Module, Instance, Memory, Table, Global]) {
	listed(C)
	tag(C, C.name)
}
for (const k of ["exports", "imports", "customSections"]) Object.defineProperty(Module, k, { enumerable: true })

const WebAssembly = {
	compile: (source) => compile(source, "WebAssembly.compile()"),
	validate(source) {
		try {
			compileNative(bytesOf(source, "WebAssembly.validate()"))
			return true
		} catch (e) {
			if (e instanceof TypeError) throw e
			return false
		}
	},
	async instantiate(source, importObject) {
		if (importObject !== undefined && !isObject(importObject)) throw new TypeError("WebAssembly.instantiate(): Argument 1 must be an object")
		if (moduleOf(source)) return new Instance(source, importObject)
		const module = await compile(source, "WebAssembly.instantiate()")
		return { module, instance: new Instance(module, importObject) }
	},
	async compileStreaming(source) { return compile(await streamed(source, "WebAssembly.compileStreaming()"), "WebAssembly.compileStreaming()") },
	async instantiateStreaming(source, importObject) {
		const what = "WebAssembly.instantiateStreaming()"
		if (importObject !== undefined && !isObject(importObject)) throw new TypeError(`${what}: Argument 1 must be an object`)
		const module = await compile(await streamed(source, what), what)
		return { module, instance: new Instance(module, importObject) }
	},
}
const streamed = async (source, what) => {
	const r = await source
	if (!(r instanceof Response)) throw new TypeError(`${what}: Argument 0 must be a Response or a Promise resolving to one`)
	if (!r.ok) throw new TypeError(`${what}: HTTP status code is not ok`)
	const type = r.headers.get("content-type")
	if ((type ?? "").split(";")[0].trim().toLowerCase() !== "application/wasm") throw new TypeError(`${what}: Incorrect response MIME type. Expected 'application/wasm'.`)
	return r.arrayBuffer()
}
for (const C of [Module, Instance, Memory, Table, Global, CompileError, LinkError, RuntimeError]) {
	Object.defineProperty(WebAssembly, C.name, { value: C, writable: true, configurable: true })
}
Object.defineProperty(WebAssembly, Symbol.toStringTag, { value: "WebAssembly", configurable: true })

const isWasmBuffer = native("wasmIsBuffer")
for (const name of ["transfer", "transferToFixedLength"]) {
	const f = ArrayBuffer.prototype[name]
	if (!f) continue
	Object.defineProperty(ArrayBuffer.prototype, name, { writable: true, configurable: true, value: { [name](...a) {
		if (isWasmBuffer(this)) throw new TypeError("Cannot perform ArrayBuffer.prototype." + name + " on a WebAssembly memory's buffer")
		return f.apply(this, a)
	} }[name] })
}

module.exports = { WebAssembly, moduleOf, moduleFrom: (m) => new Module(own, shared(m)), isWasmBuffer }
