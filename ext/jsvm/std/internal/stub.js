// A Node module PocketOne doesn't have: it loads, and using it throws.
"use strict"
const { codes: { ERR_FEATURE_UNAVAILABLE_ON_PLATFORM } } = require("internal/errors")
const values = {
	http: { METHODS: ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"], maxHeaderSize: 16384 },
	worker_threads: { isMainThread: true, parentPort: null, workerData: null, threadId: 0 },
	cluster: { isMaster: true, isPrimary: true, isWorker: false },
	zlib: { constants: {} },
	http2: { constants: {} },
}
const unavailable = (what) => {
	const name = what.slice(what.lastIndexOf(".") + 1)
	return {
		[name]: function () { throw new ERR_FEATURE_UNAVAILABLE_ON_PLATFORM(what) },
	}[name]
}
module.exports = function (module, members) {
	const out = module === "stream" ? unavailable("stream") : {} // require("stream") is itself a class
	for (const m of members) out[m] = unavailable(module + "." + m)
	return Object.assign(out, values[module])
}
module.exports.unavailable = unavailable
