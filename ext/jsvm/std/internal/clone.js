"use strict"
const isWasmBuffer = native("wasmIsBuffer")
const { DOMException } = require("internal/errors")
const { isBlob, copyOf } = require("internal/blob")
const goKind = native("goKind"), toBuffer = native("toBuffer")
const errors = { Error, EvalError, RangeError, ReferenceError, SyntaxError, TypeError, URIError }
const brand = (get) => (v) => { try { get.call(v); return true } catch { return false } }
const isDate = brand(Date.prototype.getTime)
const isMap = brand(Object.getOwnPropertyDescriptor(Map.prototype, "size").get)
const isSet = brand(Object.getOwnPropertyDescriptor(Set.prototype, "size").get)
const typedName = Object.getOwnPropertyDescriptor(Object.getPrototypeOf(Uint8Array.prototype), Symbol.toStringTag).get
const refuse = (what) => { throw new DOMException(what + " could not be cloned.", "DataCloneError") }
const handleParts = (v) => (/^\[object FileSystem(File|Directory)Handle\]$/.test(Object.prototype.toString.call(v)) ? require("internal/webfs").handleParts(v) : undefined)
const handleFrom = (...a) => require("internal/webfs").handleFrom(...a)

// structuredClone copies data. A Go map, slice or []byte becomes a plain object, an array or a Uint8Array.
function structuredClone(value, options = undefined) {
	const seen = new Map()
	const transfer = options?.transfer ? [...options.transfer] : []
	for (const b of transfer) if (!(b instanceof ArrayBuffer) || isWasmBuffer(b)) refuse("Value to transfer")

	const clone = (v) => {
		if (typeof v === "symbol") refuse(String(v))
		if (typeof v === "function") refuse("Function " + (v.name || "(anonymous)"))
		if (v === null || typeof v !== "object") return v
		if (seen.has(v)) return seen.get(v)
		const keep = (c) => { seen.set(v, c); return c }
		const members = (from, to) => {
			for (const k of Object.keys(from)) {
				Object.defineProperty(to, k, { value: clone(from[k]), writable: true, enumerable: true, configurable: true })
			}
			return to
		}
		switch (goKind(v)) {
			case "": break
			case "bytes": return keep(new Uint8Array(toBuffer(v)))
			case "slice": {
				const out = keep([])
				for (let i = 0; i < v.length; i++) out.push(clone(v[i]))
				return out
			}
			case "map": return members(v, keep({}))
			default: refuse("A Go value")
		}
		if (Array.isArray(v)) {
			const out = keep(new Array(v.length))
			return members(v, out)
		}
		if (v instanceof ArrayBuffer) return keep(transfer.includes(v) && v.transfer ? v.transfer() : v.slice(0))
		if (ArrayBuffer.isView(v)) {
			const buffer = clone(v.buffer)
			const C = v instanceof DataView ? DataView : globalThis[typedName.call(v)]
			return keep(new C(buffer, v.byteOffset, v instanceof DataView ? v.byteLength : v.length))
		}
		if (isDate(v)) return keep(new Date(Date.prototype.getTime.call(v)))
		if (v instanceof RegExp) return keep(new RegExp(v.source, v.flags))
		if (v instanceof Boolean || v instanceof Number || v instanceof String || v instanceof BigInt) return keep(Object(v.valueOf()))
		if (isMap(v)) {
			const out = keep(new Map())
			for (const [k, x] of [...Map.prototype.entries.call(v)]) out.set(clone(k), clone(x))
			return out
		}
		if (isSet(v)) {
			const out = keep(new Set())
			for (const x of [...Set.prototype.values.call(v)]) out.add(clone(x))
			return out
		}
		if (v instanceof DOMException) return keep(new DOMException(v.message, v.name))
		if (v instanceof Error) {
			const out = keep(new (Object.hasOwn(errors, v.name) ? errors[v.name] : Error)(v.message))
			const hide = (k, value) => Object.defineProperty(out, k, { value, writable: true, configurable: true })
			if (typeof v.stack === "string") hide("stack", v.stack)
			if (Object.hasOwn(v, "cause")) hide("cause", clone(v.cause))
			return out
		}
		if (isBlob(v)) return keep(copyOf(v))
		const handle = handleParts(v)
		if (handle) return keep(handleFrom(...handle))
		if (v instanceof Promise || v instanceof WeakMap || v instanceof WeakSet || v instanceof WeakRef) refuse("#<" + v.constructor.name + ">")
		return members(v, keep({}))
	}
	return clone(value)
}

module.exports = { structuredClone }
