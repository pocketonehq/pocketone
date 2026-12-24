// The parts of process that load on first use.
"use strict"
const EventEmitter = require("events")
const now = native("now"), heap = native("heap"), cwd = native("cwd")
const emitter = new EventEmitter()

function hrtime(previous = undefined) {
	const t = now()
	let s = Math.floor(t / 1e3), ns = Math.round((t % 1e3) * 1e6)
	if (previous) {
		s -= previous[0]
		ns -= previous[1]
		if (ns < 0) { s--; ns += 1e9 }
	}
	return [s, ns]
}
hrtime.bigint = () => BigInt(Math.round(now() * 1e6))

const stream = (log) => ({
	isTTY: false, writable: true, columns: 80, fd: log === "log" ? 1 : 2,
	write(chunk, encoding, callback) {
		console[log](String(chunk).replace(/\n$/, ""))
		const cb = typeof encoding === "function" ? encoding : callback
		if (typeof cb === "function") queueMicrotask(() => cb(null))
		return true
	},
	end() {}, on() { return this }, once() { return this }, off() { return this }, removeListener() { return this }, emit() { return false },
	hasColors: () => false, getColorDepth: () => 1,
})

const p = module.exports = {
	pid: native("host")().pid,
	cwd: () => cwd(),
	nextTick(callback, ...args) { queueMicrotask(() => callback(...args)) },
	uptime: () => now() / 1e3,
	hrtime,
	memoryUsage() {
		const [heapUsed, heapTotal] = heap()
		return { rss: heapUsed, heapTotal, heapUsed, external: 0, arrayBuffers: 0 }
	},
	emitWarning(warning, type = undefined) {
		const name = typeof type === "object" ? type?.type : type
		console.warn(warning instanceof Error ? String(warning) : (name || "Warning") + ": " + warning)
	},
	exit() { throw new Error("process.exit isn't available in PocketOne: the app keeps running") },
	umask: () => 0o022,
	stdout: stream("log"),
	stderr: stream("error"),
}
// process events never fire: a listener for exit or uncaughtException is accepted and ignored
for (const m of ["on", "once", "off", "addListener", "removeListener", "removeAllListeners"]) {
	p[m] = (...args) => { emitter[m](...args); return process }
}
for (const m of ["emit", "listeners", "listenerCount"]) p[m] = (...args) => emitter[m](...args)
