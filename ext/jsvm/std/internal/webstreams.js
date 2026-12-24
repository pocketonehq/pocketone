// The web streams, with the text streams and the test Node's code asks for. Compression streams are in zlib's module.
"use strict"
const web = require("internal/streams/web")
const { TextEncoder, TextDecoder } = require("internal/encoding")
const { ReadableStream, WritableStream, TransformStream } = web
const { codes: { ERR_INVALID_ARG_TYPE } } = require("internal/errors")

class TextEncoderStream {
	#stream
	constructor() {
		const encoder = new TextEncoder()
		let high = "" // half of a surrogate pair, waiting for the other
		this.#stream = new TransformStream({
			transform(chunk, controller) {
				let s = high + String(chunk)
				high = ""
				const last = s.charCodeAt(s.length - 1)
				if (last >= 0xd800 && last <= 0xdbff) {
					high = s.at(-1)
					s = s.slice(0, -1)
				}
				if (s) controller.enqueue(encoder.encode(s))
			},
			flush(controller) { if (high) controller.enqueue(new Uint8Array([0xef, 0xbf, 0xbd])) },
		})
	}
	get encoding() { return "utf-8" }
	get readable() { return this.#stream.readable }
	get writable() { return this.#stream.writable }
	get [Symbol.toStringTag]() { return "TextEncoderStream" }
}

class TextDecoderStream {
	#stream; #decoder
	constructor(label = "utf-8", options = {}) {
		const decoder = this.#decoder = new TextDecoder(label, options)
		this.#stream = new TransformStream({
			transform(chunk, controller) {
				if (!ArrayBuffer.isView(chunk) && !(chunk instanceof ArrayBuffer)) throw new ERR_INVALID_ARG_TYPE("chunk", ["ArrayBuffer", "Buffer", "TypedArray", "DataView"], chunk)
				const s = decoder.decode(chunk, { stream: true })
				if (s) controller.enqueue(s)
			},
			flush(controller) {
				const s = decoder.decode()
				if (s) controller.enqueue(s)
			},
		})
	}
	get encoding() { return this.#decoder.encoding }
	get fatal() { return this.#decoder.fatal }
	get ignoreBOM() { return this.#decoder.ignoreBOM }
	get readable() { return this.#stream.readable }
	get writable() { return this.#stream.writable }
	get [Symbol.toStringTag]() { return "TextDecoderStream" }
}

module.exports = {
	...web, TextEncoderStream, TextDecoderStream,
	isReadableStream: (v) => v instanceof ReadableStream,
	isWritableStream: (v) => v instanceof WritableStream,
}
