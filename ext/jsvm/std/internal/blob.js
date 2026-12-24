// Blob and File (File API). A blob's parts are held as bytes in the app's JS memory.
"use strict"
const { TextEncoder, TextDecoder } = require("internal/encoding")
const { isAnyArrayBuffer } = require("internal/types")
const { DOMException, codes: { ERR_MISSING_ARGS } } = require("internal/errors")

const unreadable = (cause) => new DOMException("The file could not be read: it changed or is gone", { name: "NotReadableError", cause })
// DiskPart is a range of a file, read each time it's needed. A file that has changed since can't be read, as in browsers.
class DiskPart {
	constructor(path, start, length, stats) { Object.assign(this, { path, start, length, stats }) }
	subarray(from, to) { return new DiskPart(this.path, this.start + from, to - from, this.stats) }
	#check(s) { if (s.mtimeMs !== this.stats.mtimeMs || s.size !== this.stats.size) throw unreadable() }
	#full(out, n) { if (n !== out.length) throw unreadable(); return out }
	loadSync() {
		const fs = require("fs"), out = new Uint8Array(this.length)
		let fd
		try {
			fd = fs.openSync(this.path, "r")
			this.#check(fs.fstatSync(fd))
			return this.#full(out, out.length && fs.readSync(fd, out, 0, out.length, this.start))
		} catch (e) { throw e instanceof DOMException ? e : unreadable(e) } finally { if (fd !== undefined) fs.closeSync(fd) }
	}
	async load() {
		const out = new Uint8Array(this.length)
		let file
		try {
			file = await require("fs").promises.open(this.path, "r")
			this.#check(await file.stat())
			return this.#full(out, out.length && (await file.read(out, 0, out.length, this.start)).bytesRead)
		} catch (e) { throw e instanceof DOMException ? e : unreadable(e) } finally { await file?.close() }
	}
}
const join = (parts, size) => {
	const out = new Uint8Array(size)
	let at = 0
	for (const p of parts) { out.set(p, at); at += p.length }
	return out
}
const concat = async (parts, size) => {
	const loaded = []
	for (const p of parts) loaded.push(p instanceof DiskPart ? await p.load() : p)
	return join(loaded, size)
}
const typeOf = (t) => (t === undefined || /[^\x20-\x7e]/.test(t = String(t)) ? "" : t.toLowerCase())
const chunkSize = 65536
let partsOf, sliced, asFile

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
		asFile = (f, parts, size) => {
			f.#parts = parts
			f.#size = size
			return f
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
	async bytes() { return await concat(this.#parts, this.#size) }
	async arrayBuffer() { return (await concat(this.#parts, this.#size)).buffer }
	async text() { return new TextDecoder().decode(await concat(this.#parts, this.#size)) }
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
				const p = parts[i], from = at, to = at = Math.min(at + chunkSize, p.length)
				if (p instanceof DiskPart) return p.subarray(from, to).load().then((b) => controller.enqueue(b))
				controller.enqueue(p.slice(from, to)) // a copy: the reader may take the buffer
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
	Blob, File, isBlob: (v) => v instanceof Blob, DiskPart,
	blobOf: (parts, size, type) => sliced(parts, size, typeOf(type)),
	fileOf: (parts, size, type, name, lastModified) => asFile(new File([], name, { type, lastModified }), parts, size),
	bytesOf: (blob) => {
		const p = partsOf(blob).map((p) => (p instanceof DiskPart ? p.loadSync() : p))
		return p.length === 1 ? p[0] : join(p, blob.size)
	},
	copyOf: (v) => {
		const b = sliced(partsOf(v), v.size, v.type)
		return v instanceof File ? asFile(new File([], v.name, { type: v.type, lastModified: v.lastModified }), partsOf(v), v.size) : b
	},
}
