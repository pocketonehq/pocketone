"use strict"
const { DOMException } = require("internal/errors")
const encode = native("encode"), decodeText = native("decodeText"), encodingName = native("encodingName")
const incompleteUTF8 = native("incompleteUTF8"), atobNative = native("atob"), btoaNative = native("btoa")

const bytesOf = (v) => {
	if (ArrayBuffer.isView(v)) return new Uint8Array(v.buffer, v.byteOffset, v.byteLength)
	if (v instanceof ArrayBuffer || (typeof SharedArrayBuffer === "function" && v instanceof SharedArrayBuffer)) return new Uint8Array(v)
	throw new TypeError('The "input" argument must be an ArrayBuffer or a view of one')
}

class TextEncoder {
	get encoding() { return "utf-8" }
	encode(input = "") { return new Uint8Array(encode(String(input), "utf8")) }
	encodeInto(source, destination) {
		if (!(destination instanceof Uint8Array)) throw new TypeError('The "destination" argument must be a Uint8Array')
		source = String(source)
		let read = 0, written = 0
		const room = destination.length
		for (const ch of source) {
			const c = ch.codePointAt(0)
			const n = c < 0x80 ? 1 : c < 0x800 ? 2 : c < 0x10000 ? 3 : 4
			if (written + n > room) break
			written += n
			read += ch.length
		}
		destination.set(this.encode(source.slice(0, read)))
		return { read, written }
	}
	get [Symbol.toStringTag]() { return "TextEncoder" }
}

// one character can be several bytes in these, with states a chunk may end in
const multiByte = new Set(["gbk", "gb18030", "big5", "euc-jp", "iso-2022-jp", "shift_jis", "euc-kr"])

class TextDecoder {
	#label; #fatal; #ignoreBOM
	#rest = null // bytes of an unfinished character from the last chunk
	#started = false
	constructor(label = "utf-8", options = {}) {
		try {
			this.#label = encodingName(String(label))
		} catch (e) {
			throw Object.assign(new RangeError(e.message), { code: "ERR_ENCODING_NOT_SUPPORTED" })
		}
		this.#fatal = !!options?.fatal
		this.#ignoreBOM = !!options?.ignoreBOM
	}
	get encoding() { return this.#label }
	get fatal() { return this.#fatal }
	get ignoreBOM() { return this.#ignoreBOM }
	decode(input, options) {
		let b = input === undefined ? new Uint8Array(0) : bytesOf(input)
		const stream = !!options?.stream
		if (stream && multiByte.has(this.#label)) {
			throw new DOMException("Decoding " + this.#label + " in pieces isn't supported", "NotSupportedError")
		}
		if (this.#rest) {
			const joined = new Uint8Array(this.#rest.length + b.length)
			joined.set(this.#rest)
			joined.set(b, this.#rest.length)
			b = joined
			this.#rest = null
		}
		if (stream) {
			let keep = 0
			if (this.#label === "utf-8") {
				keep = incompleteUTF8(b)
				if (!this.#started && b.length < 3 && b.every((x, i) => x === [0xef, 0xbb][i])) keep = b.length
			} else if (this.#label.startsWith("utf-16")) {
				keep = b.length % 2
				const hi = b.length - keep - (this.#label === "utf-16le" ? 1 : 2)
				if (hi >= 0 && (b[hi] & 0xfc) === 0xd8) keep += 2
			}
			if (keep) {
				this.#rest = b.slice(b.length - keep)
				b = b.subarray(0, b.length - keep)
			}
		}
		let s
		try {
			s = decodeText(b, this.#label, this.#fatal, this.#ignoreBOM || this.#started)
		} catch (e) {
			this.#rest = null
			this.#started = false
			throw Object.assign(new TypeError(e.message), { code: "ERR_ENCODING_INVALID_ENCODED_DATA" })
		}
		this.#started = stream && (this.#started || b.length > 0)
		return s
	}
	get [Symbol.toStringTag]() { return "TextDecoder" }
}

function atob(data) {
	const s = atobNative(String(data))
	if (s === null) throw new DOMException("The string to be decoded is not correctly encoded.", "InvalidCharacterError")
	return s
}

function btoa(data) {
	const s = btoaNative(String(data))
	if (s === null) throw new DOMException("Invalid character: btoa takes characters up to U+00FF", "InvalidCharacterError")
	return s
}

module.exports = { TextEncoder, TextDecoder, atob, btoa }
