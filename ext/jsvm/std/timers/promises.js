"use strict"
const abortError = (signal) => Object.assign(new Error("The operation was aborted", { cause: signal.reason }), { name: "AbortError", code: "ABORT_ERR" })
const wait = (ms, value, options) => new Promise((resolve, reject) => {
	const signal = options?.signal
	if (signal?.aborted) return reject(abortError(signal))
	const stop = () => { clearTimeout(id); reject(abortError(signal)) }
	const id = setTimeout(() => { signal?.removeEventListener("abort", stop); resolve(value) }, ms)
	signal?.addEventListener("abort", stop, { once: true })
})

module.exports = {
	setTimeout: wait,
	setImmediate: (value, options) => wait(0, value, options),
	async *setInterval(ms, value, options) { for (;;) yield await wait(ms, value, options) },
	scheduler: { wait: (ms, options) => wait(ms, undefined, options), yield: () => wait(0) },
}
