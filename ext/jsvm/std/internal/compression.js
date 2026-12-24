// CompressionStream and DecompressionStream (Compression Standard), over zlib's streams.
"use strict"
const zlib = require("zlib")
const { newReadableWritablePairFromDuplex } = require("internal/webstreams/adapters")

const made = (what, formats) => (format) => {
	const make = Object.hasOwn(formats, format = String(format)) && formats[format]
	if (!make) throw new TypeError(what + ": unsupported format " + JSON.stringify(format))
	return newReadableWritablePairFromDuplex(make())
}
const strict = { rejectGarbageAfterEnd: true }
const compress = made("CompressionStream", { "deflate": zlib.createDeflate, "deflate-raw": zlib.createDeflateRaw, "gzip": zlib.createGzip, "brotli": zlib.createBrotliCompress })
const decompress = made("DecompressionStream", { "deflate": () => zlib.createInflate(strict), "deflate-raw": () => zlib.createInflateRaw(strict),
	"gzip": () => zlib.createGunzip(strict), "brotli": () => zlib.createBrotliDecompress(strict) })

class CompressionStream {
	#pair
	constructor(format) { this.#pair = compress(format) }
	get readable() { return this.#pair.readable }
	get writable() { return this.#pair.writable }
	get [Symbol.toStringTag]() { return "CompressionStream" }
}
class DecompressionStream {
	#pair
	constructor(format) { this.#pair = decompress(format) }
	get readable() { return this.#pair.readable }
	get writable() { return this.#pair.writable }
	get [Symbol.toStringTag]() { return "DecompressionStream" }
}
module.exports = { CompressionStream, DecompressionStream }
