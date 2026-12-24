"use strict"
const { Buffer } = require("buffer")
const incompleteUTF8 = native("incompleteUTF8")

// bytes at the end of b to hold back until the next write
const unfinished = {
	utf8: (b) => incompleteUTF8(b),
	utf16le: (b) => {
		const odd = b.length % 2, hi = b.length - odd - 1
		return hi > 0 && (b[hi] & 0xfc) === 0xd8 ? odd + 2 : odd
	},
	base64: (b) => b.length % 3,
	base64url: (b) => b.length % 3,
}

function StringDecoder(encoding) {
	const e = String(encoding ?? "utf8").toLowerCase()
	if (!Buffer.isEncoding(e)) throw Object.assign(new TypeError("Unknown encoding: " + encoding), { code: "ERR_UNKNOWN_ENCODING" })
	this.encoding = { "utf-8": "utf8", binary: "latin1", ucs2: "utf16le", "ucs-2": "utf16le", "utf-16le": "utf16le" }[e] ?? e
	Object.defineProperty(this, "rest", { value: Buffer.alloc(0), writable: true })
}
StringDecoder.prototype.write = function write(chunk) {
	if (typeof chunk === "string") return chunk
	if (!ArrayBuffer.isView(chunk)) {
		throw Object.assign(new TypeError('The "buf" argument must be an instance of Buffer, TypedArray, or DataView'), { code: "ERR_INVALID_ARG_TYPE" })
	}
	let b = Buffer.from(chunk.buffer, chunk.byteOffset, chunk.byteLength)
	if (this.rest.length) b = Buffer.concat([this.rest, b])
	const keep = unfinished[this.encoding]?.(b) ?? 0
	this.rest = Buffer.from(b.subarray(b.length - keep))
	return b.toString(this.encoding, 0, b.length - keep)
}
StringDecoder.prototype.end = function end(chunk) {
	const s = chunk === undefined ? "" : this.write(chunk)
	const last = this.rest.toString(this.encoding)
	this.rest = Buffer.alloc(0)
	return s + last
}
StringDecoder.prototype.text = function text(chunk, offset) {
	this.rest = Buffer.alloc(0)
	return this.write(chunk.subarray(offset))
}

module.exports = { StringDecoder }
