// Node's hashes and ciphers are also streams. Few apps use them as one, so an object becomes a stream (and the stream
// module loads) at the first use of a stream's method.
"use strict"
const methods = ["write", "end", "pipe", "unpipe", "read", "push", "on", "once", "off", "emit", "addListener", "removeListener", "removeAllListeners",
	"prependListener", "listenerCount", "listeners", "resume", "pause", "cork", "uncork", "destroy", "setEncoding", "setDefaultEncoding", Symbol.asyncIterator]

// lazyStream gives a constructor's objects those methods. transform(chunk) and flush() give what comes out of the
// stream; without them it only takes data in.
module.exports = (Class, { write, flush, writeOnly = false }) => {
	const own = Class.prototype
	let proto
	const become = (o) => {
		const { Transform, Writable } = require("stream")
		const Base = writeOnly ? Writable : Transform
		if (!proto) {
			proto = Object.create(Base.prototype, Object.fromEntries(Reflect.ownKeys(own).filter((k) => !methods.includes(k)).map((k) => [k, Object.getOwnPropertyDescriptor(own, k)])))
			const run = (f, callback) => {
				let out
				try { out = f() } catch (e) { return callback(e) }
				callback(null, out)
			}
			if (writeOnly) proto._write = function (chunk, encoding, callback) { run(() => { write.call(this, chunk, encoding) }, callback) }
			else {
				proto._transform = function (chunk, encoding, callback) { run(() => write.call(this, chunk, encoding), callback) }
				proto._flush = function (callback) { run(() => flush.call(this), callback) }
			}
		}
		Object.setPrototypeOf(o, proto)
		Base.call(o)
		return o
	}
	for (const m of methods) {
		if (writeOnly && ["read", "push", "unpipe", "resume", "pause", "setEncoding", Symbol.asyncIterator].includes(m)) continue
		Object.defineProperty(own, m, { configurable: true, writable: true, value(...args) { return become(this)[m](...args) } })
	}
	Object.defineProperty(Class, Symbol.hasInstance, { value: (o) => own.isPrototypeOf(o) || !!proto && proto.isPrototypeOf(o) })
}
