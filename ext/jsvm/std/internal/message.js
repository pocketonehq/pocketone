// What postMessage sends that isn't plain data, as a table of plain values (message.go sends the plain ones itself).
//
// The table is a list of nodes, one for each object, so objects that refer to each other or are used twice stay so. A
// value in a node is the index of its node, or [value] for one that isn't an object.
"use strict"
const { DOMException } = require("internal/errors")
const { File, isBlob, bytesOf } = require("internal/blob")
const goKind = native("goKind"), toBuffer = native("toBuffer"), isWasmBuffer = native("wasmIsBuffer"), wasmShare = native("wasmShare")
const errors = { Error, EvalError, RangeError, ReferenceError, SyntaxError, TypeError, URIError }
const brand = (get) => (v) => { try { get.call(v); return true } catch { return false } }
const isDate = brand(Date.prototype.getTime)
const isMap = brand(Object.getOwnPropertyDescriptor(Map.prototype, "size").get)
const isSet = brand(Object.getOwnPropertyDescriptor(Set.prototype, "size").get)
const typedName = Object.getOwnPropertyDescriptor(Object.getPrototypeOf(Uint8Array.prototype), Symbol.toStringTag).get
const refuse = (what) => { throw new DOMException(what + " could not be cloned.", "DataCloneError") }
const handleParts = (v) => (/^\[object FileSystem(File|Directory)Handle\]$/.test(Object.prototype.toString.call(v)) ? require("internal/webfs").handleParts(v) : undefined)
const handleFrom = (...a) => require("internal/webfs").handleFrom(...a)
const wasmModule = (v) => Object.prototype.toString.call(v) === "[object WebAssembly.Module]" ? require("internal/wasm").moduleOf(v) : undefined

// pack turns value into a table and the Go values that go with it. ports are those to transfer, with their handles.
function pack(value, transfer, ports) {
	const nodes = [], refs = [], seen = new Map()
	for (const p of ports.values()) refs.push(p)
	const portAt = new Map([...ports.keys()].map((p, i) => [p, i]))
	const slot = (v) => {
		if (typeof v === "symbol") refuse(String(v))
		if (typeof v === "function") refuse("Function " + (v.name || "(anonymous)"))
		if (v === null || typeof v !== "object") return [v]
		if (seen.has(v)) return seen.get(v)
		const i = nodes.length
		seen.set(v, i)
		nodes.push(null)
		nodes[i] = node(v)
		return i
	}
	const members = (v, keys) => [keys, keys.map((k) => slot(v[k]))]
	const node = (v) => {
		if (portAt.has(v)) return ["port", portAt.get(v)]
		switch (goKind(v)) {
			case "": break
			case "bytes": return ["typed", slot(toBuffer(v)), "Uint8Array", 0, v.length]
			case "slice": {
				const items = []
				for (let i = 0; i < v.length; i++) items.push(slot(v[i]))
				return ["array", items.length, items.map((_, i) => String(i)), items]
			}
			case "map": return ["object", ...members(v, Object.keys(v))]
			default: {
				// a record and the like: what its JSON has, so its hidden fields stay here
				const json = v.toJSON?.()
				if (json === undefined) refuse("A Go value")
				const plain = typeof json === "string" ? JSON.parse(JSON.stringify(v)) : json
				return plain === null || typeof plain !== "object" ? ["value", plain] : node(plain)
			}
		}
		if (Array.isArray(v)) return ["array", v.length, ...members(v, Object.keys(v))]
		if (v instanceof ArrayBuffer) return ["buffer", v]
		if (typeof SharedArrayBuffer === "function" && v instanceof SharedArrayBuffer) refuse("#<SharedArrayBuffer>")
		if (ArrayBuffer.isView(v)) {
			const view = v instanceof DataView
			return ["typed", slot(v.buffer), view ? "DataView" : typedName.call(v), v.byteOffset, view ? v.byteLength : v.length]
		}
		if (isDate(v)) return ["date", Date.prototype.getTime.call(v)]
		if (v instanceof RegExp) return ["regexp", v.source, v.flags]
		if (v instanceof Boolean || v instanceof Number || v instanceof String || v instanceof BigInt) return ["value", v.valueOf()]
		if (isMap(v)) return ["map", [...Map.prototype.entries.call(v)].flat().map(slot)]
		if (isSet(v)) return ["set", [...Set.prototype.values.call(v)].map(slot)]
		if (v instanceof DOMException) return ["exception", String(v.message), String(v.name)]
		if (v instanceof Error) {
			return ["error", Object.hasOwn(errors, v.name) ? v.name : "Error", String(v.message), typeof v.stack === "string" ? v.stack : "", Object.hasOwn(v, "cause") ? slot(v.cause) : null]
		}
		if (isBlob(v)) return ["blob", bytesOf(v).slice().buffer, v.type, v instanceof File ? v.name : null, v.lastModified ?? 0]
		const handle = handleParts(v)
		if (handle) return ["file", ...handle]
		const module = wasmModule(v)
		if (module) return ["module", refs.push(wasmShare(module)) - 1]
		const kind = Object.prototype.toString.call(v).slice(8, -1)
		if (v instanceof Promise || v instanceof WeakMap || v instanceof WeakSet || v instanceof WeakRef || /^(CryptoKey|MessagePort|Worker|ReadableStream|WritableStream|TransformStream|WebAssembly\..*)$/.test(kind)) refuse("#<" + kind + ">")
		return ["object", ...members(v, Object.keys(v))]
	}
	const root = slot(value)
	return [[nodes, root, ports.size], refs]
}

// unpack makes the value again. ports are the transferred ones, in their list's order, the first of refs.
function unpack([nodes, root], refs, ports) {
	const made = new Array(nodes.length)
	const set = (o, k, value) => Object.defineProperty(o, k, { value, writable: true, enumerable: true, configurable: true })
	const fill = (o, keys, slots) => { keys.forEach((k, i) => set(o, k, get(slots[i]))); return o }
	const get = (s) => {
		if (typeof s !== "number") return s[0]
		return made[s] ?? make(s)
	}
	const make = (i) => {
		const [kind, a, b, c, d] = nodes[i]
		const keep = (v) => (made[i] = v)
		switch (kind) {
			case "object": return fill(keep({}), a, b)
			case "array": return fill(keep(new Array(a)), b, c)
			case "buffer": return keep(a)
			case "typed": { const buffer = get(a); return keep(new globalThis[b](buffer, c, d)) }
			case "date": return keep(new Date(a))
			case "regexp": return keep(new RegExp(a, b))
			case "value": return keep(Object(a))
			case "map": { const m = keep(new Map()); for (let j = 0; j < a.length; j += 2) m.set(get(a[j]), get(a[j + 1])); return m }
			case "set": { const s = keep(new Set()); for (const x of a) s.add(get(x)); return s }
			case "exception": return keep(new DOMException(a, b))
			case "error": {
				const e = keep(new errors[a](b))
				Object.defineProperty(e, "stack", { value: c, writable: true, configurable: true })
				if (d !== null) Object.defineProperty(e, "cause", { value: get(d), writable: true, configurable: true })
				return e
			}
			case "blob": return keep(c === null ? new Blob([a], { type: b }) : new File([a], c, { type: b, lastModified: d }))
			case "file": return keep(handleFrom(a, b))
			case "module": return keep(require("internal/wasm").moduleFrom(refs[a]))
			case "port": return keep(ports[a])
		}
	}
	return get(root)
}

module.exports = { pack, unpack, refuse, isWasmBuffer }
