"use strict"
module.exports = {
	kEmptyObject: Object.freeze({ __proto__: null }),
	promisify: { custom: Symbol.for("nodejs.util.promisify.custom") },
	once(f) {
		let done = false
		return function (...args) {
			if (done) return
			done = true
			return Reflect.apply(f, this, args)
		}
	},
	deprecate: (f) => f,
	normalizeEncoding(e) {
		if (e === undefined || e === null || e === "") return "utf8"
		e = String(e).toLowerCase()
		if (e === "utf-8") return "utf8"
		if (e === "binary") return "latin1"
		if (["ucs2", "ucs-2", "utf-16le"].includes(e)) return "utf16le"
		return ["utf8", "latin1", "ascii", "hex", "base64", "base64url", "utf16le"].includes(e) ? e : undefined
	},
	isWindows: process.platform === "win32",
	getLazy(make) {
		let v
		return () => (v ??= make())
	},
	spliceOne(list, i) {
		list.splice(i, 1)
	},
	// callbackLast runs cb(err, value) with promise p's outcome, out of the promise so that what cb throws isn't caught
	callbackLast(p, cb) {
		p.then((v) => queueMicrotask(() => cb(null, v)), (e) => queueMicrotask(() => cb(e)))
	},
}
