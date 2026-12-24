// Blob and File (File API). A blob's parts are held as bytes in the app's JS memory.
"use strict"
const { TextEncoder, TextDecoder } = require("internal/encoding")
const { isAnyArrayBuffer } = require("internal/types")
const { codes: { ERR_MISSING_ARGS } } = require("internal/errors")

const concat = (parts, size) => {
	const out = new Uint8Array(size)
	let at = 0
	for (const p of parts) { out.set(p, at); at += p.length }
	return out
}
const typeOf = (t) => (t === undefined || /[^\x20-\x7e]/.test(t = String(t)) ? "" : t.toLowerCase())
const chunkSize = 65536
let partsOf, sliced

class Blob {
	#parts = []
	#size = 0
	#type
	static {
		partsOf = (b) => b.#parts
		sliced = (parts, size, type) => {
			const b = new Blob()
			b.#parts = parts
			b.#size = size
			b.#type = type
			return b
		}
	}
	constructor(parts = [], options = {}) {
		if (parts === null || typeof parts !== "object" || typeof parts[Symbol.iterator] !== "function") throw Object.assign(new TypeError("Value can not be converted to sequence."), { code: "ERR_INVALID_ARG_TYPE" })
		const native = options?.endings === "native"
		for (const p of parts) {
			if (p instanceof Blob) this.#parts.push(...p.#parts)
			else if (isAnyArrayBuffer(p)) this.#parts.push(new Uint8Array(p.slice(0)))
			else if (ArrayBuffer.isView(p)) this.#parts.push(new Uint8Array(p.buffer.slice(p.byteOffset, p.byteOffset + p.byteLength)))
			else this.#parts.push(new TextEncoder().encode(native ? String(p).replace(/\r\n?|\n/g, process.platform === "win32" ? "\r\n" : "\n") : String(p)))
		}
		for (const p of this.#parts) this.#size += p.length
		this.#type = typeOf(options?.type)
	}
	get size() { return this.#size }
	get type() { return this.#type }
	slice(start = 0, end = this.#size, type = undefined) {
		const at = (n) => (n < 0 ? Math.max(this.#size + n, 0) : Math.min(n, this.#size))
		start = at(Math.trunc(start) || 0)
		end = Math.max(at(Math.trunc(end) || 0), start)
		const parts = []
		let from = 0
		for (const p of this.#parts) {
			const a = Math.max(start - from, 0), b = Math.min(end - from, p.length)
			if (a < b) parts.push(p.subarray(a, b))
			from += p.length
		}
		return sliced(parts, end - start, typeOf(type))
	}
	async bytes() { return concat(this.#parts, this.#size) }
	async arrayBuffer() { return concat(this.#parts, this.#size).buffer }
	async text() { return new TextDecoder().decode(concat(this.#parts, this.#size)) }
	stream() {
		const { ReadableStream } = require("internal/webstreams")
		const parts = this.#parts
		let i = 0, at = 0
		return new ReadableStream({
			type: "bytes",
			pull(controller) {
				while (i < parts.length && at >= parts[i].length) { i++; at = 0 }
				if (i >= parts.length) {
					controller.close()
					controller.byobRequest?.respond(0)
					return
				}
				controller.enqueue(parts[i].slice(at, at += chunkSize)) // a copy: the reader may take the buffer
			},
		}, { highWaterMark: 0 })
	}
	get [Symbol.toStringTag]() { return "Blob" }
}

class File extends Blob {
	#name; #lastModified
	constructor(parts, name, options = {}) {
		if (arguments.length < 2) throw new ERR_MISSING_ARGS("fileBits", "fileName")
		super(parts, options)
		this.#name = String(name).toWellFormed()
		this.#lastModified = options?.lastModified === undefined ? Date.now() : Math.trunc(Number(options.lastModified)) || 0
	}
	get name() { return this.#name }
	get lastModified() { return this.#lastModified }
	get webkitRelativePath() { return "" }
	get [Symbol.toStringTag]() { return "File" }
}

module.exports = {
	Blob, File, isBlob: (v) => v instanceof Blob,
	bytesOf: (blob) => { const p = partsOf(blob); return p.length === 1 ? p[0] : concat(p, blob.size) },
}
