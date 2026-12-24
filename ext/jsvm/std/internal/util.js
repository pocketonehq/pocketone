"use strict"
module.exports = {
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
