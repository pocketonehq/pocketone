// performance, navigator, the crypto global, setImmediate
"use strict"
const { DOMException } = require("internal/errors")
const now = native("now"), randomFill = native("randomFill"), randomBytes = native("randomBytes")
const timeOrigin = native("timeOrigin")()

class Performance {
	get timeOrigin() { return timeOrigin }
	now() { return now() }
	toJSON() { return { timeOrigin } }
	get [Symbol.toStringTag]() { return "Performance" }
}

class Navigator {
	get userAgent() { return "PocketOne" }
	get storage() { return require("internal/webfs").storage }
	get [Symbol.toStringTag]() { return "Navigator" }
}

const hex = Array.from({ length: 256 }, (_, i) => i.toString(16).padStart(2, "0"))

class Crypto {
	getRandomValues(view) {
		if (!ArrayBuffer.isView(view) || view instanceof DataView || view instanceof Float32Array || view instanceof Float64Array ||
			(typeof Float16Array === "function" && view instanceof Float16Array)) {
			throw new DOMException("The data argument must be an integer-type TypedArray", "TypeMismatchError")
		}
		if (view.byteLength > 65536) {
			throw new DOMException("The requested length exceeds 65,536 bytes", "QuotaExceededError")
		}
		randomFill(view)
		return view
	}
	randomUUID() {
		const b = new Uint8Array(randomBytes(16))
		b[6] = (b[6] & 0x0f) | 0x40
		b[8] = (b[8] & 0x3f) | 0x80
		let s = ""
		for (let i = 0; i < 16; i++) s += (i === 4 || i === 6 || i === 8 || i === 10 ? "-" : "") + hex[b[i]]
		return s
	}
	get subtle() { return require("internal/subtle").subtle }
	get [Symbol.toStringTag]() { return "Crypto" }
}

module.exports = {
	performance: new Performance(), navigator: new Navigator(), crypto: new Crypto(),
	setImmediate: function setImmediate(callback, ...args) { return setTimeout(callback, 0, ...args) },
	clearImmediate: function clearImmediate(id) { clearTimeout(id) },
}
