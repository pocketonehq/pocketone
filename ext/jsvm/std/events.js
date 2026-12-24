"use strict"
const { codes: { ERR_INVALID_ARG_TYPE, ERR_OUT_OF_RANGE } } = require("internal/errors")
const errorMonitor = Symbol("events.errorMonitor")
let defaultMax = 10

// a function, not a class: older packages call EventEmitter.call(this)
function EventEmitter() { EventEmitter.init.call(this) }
EventEmitter.init = function () {
	if (!this._events || this._events === Object.getPrototypeOf(this)._events) {
		this._events = Object.create(null)
		this._eventsCount = 0
	}
	this._maxListeners ||= undefined
}
const P = EventEmitter.prototype
P._events = undefined
P._eventsCount = 0
P._maxListeners = undefined

const check = (listener) => {
	if (typeof listener !== "function") throw new ERR_INVALID_ARG_TYPE("listener", "function", listener)
}
const checkMax = (n, name) => {
	if (typeof n !== "number" || n < 0 || Number.isNaN(n)) throw new ERR_OUT_OF_RANGE(name, "a non-negative number", n)
}

// _events[type] is a function, or an array of them that is never changed in place (emit walks it)
function add(self, type, listener, prepend) {
	check(listener)
	if (!self._events) { self._events = Object.create(null); self._eventsCount = 0 }
	if (self._events.newListener !== undefined) self.emit("newListener", type, listener.listener ?? listener)
	const old = self._events[type]
	if (old === undefined) {
		self._events[type] = listener
		self._eventsCount++
		return self
	}
	const list = typeof old === "function" ? [old] : old.slice()
	if (prepend) list.unshift(listener)
	else list.push(listener)
	const max = self.getMaxListeners()
	if (max > 0 && list.length > max && !old.warned) {
		list.warned = true
		console.warn("Possible EventEmitter memory leak detected: " + list.length + " " + String(type) + " listeners added. Use emitter.setMaxListeners() to increase the limit")
	} else if (old.warned) {
		list.warned = true
	}
	self._events[type] = list
	return self
}

function onceWrapper(self, type, listener) {
	check(listener)
	let fired = false
	const w = function (...args) {
		if (fired) return
		fired = true
		self.removeListener(type, w)
		return listener.apply(self, args)
	}
	w.listener = listener
	return w
}

P.setMaxListeners = function setMaxListeners(n) { checkMax(n, "setMaxListeners"); this._maxListeners = n; return this }
P.getMaxListeners = function getMaxListeners() { return this._maxListeners ?? defaultMax }
P.on = P.addListener = function addListener(type, listener) { return add(this, type, listener, false) }
P.prependListener = function prependListener(type, listener) { return add(this, type, listener, true) }
P.once = function once(type, listener) { return this.on(type, onceWrapper(this, type, listener)) }
P.prependOnceListener = function prependOnceListener(type, listener) { return this.prependListener(type, onceWrapper(this, type, listener)) }

P.removeListener = P.off = function removeListener(type, listener) {
	check(listener)
	const old = this._events?.[type]
	if (old === undefined) return this
	const list = typeof old === "function" ? [old] : old
	const i = list.findLastIndex((l) => l === listener || l.listener === listener)
	if (i < 0) return this
	if (list.length === 1) {
		delete this._events[type]
		this._eventsCount--
	} else {
		this._events[type] = list.length === 2 ? list[1 - i] : list.toSpliced(i, 1)
	}
	if (this._events.removeListener !== undefined) this.emit("removeListener", type, listener)
	return this
}

P.removeAllListeners = function removeAllListeners(type) {
	if (!this._events) return this
	const types = arguments.length ? [type] : Reflect.ownKeys(this._events)
	if (this._events.removeListener !== undefined) {
		for (const t of types) {
			if (t !== "removeListener" || arguments.length) for (const l of this.rawListeners(t).reverse()) this.removeListener(t, l)
		}
	}
	for (const t of arguments.length ? types : Reflect.ownKeys(this._events)) {
		if (this._events[t] !== undefined) { delete this._events[t]; this._eventsCount-- }
	}
	return this
}

P.emit = function emit(type, ...args) {
	const events = this._events
	if (type === "error") {
		if (events?.[errorMonitor] !== undefined) this.emit(errorMonitor, ...args)
		if (events?.error === undefined) {
			if (args[0] instanceof Error) throw args[0]
			const e = new Error("Unhandled error. (" + (typeof args[0] === "string" ? "'" + args[0] + "'" : String(args[0])) + ")")
			e.code = "ERR_UNHANDLED_ERROR"
			e.context = args[0]
			throw e
		}
	}
	const l = events?.[type]
	if (l === undefined) return false
	if (typeof l === "function") l.apply(this, args)
	else for (const f of l) f.apply(this, args)
	return true
}

P.rawListeners = function rawListeners(type) {
	const l = this._events?.[type]
	return l === undefined ? [] : typeof l === "function" ? [l] : [...l]
}
P.listeners = function listeners(type) { return this.rawListeners(type).map((l) => l.listener ?? l) }
P.listenerCount = function listenerCount(type, listener) {
	const list = this.rawListeners(type)
	return listener ? list.filter((l) => l === listener || l.listener === listener).length : list.length
}
P.eventNames = function eventNames() { return this._events ? Reflect.ownKeys(this._events) : [] }

// ---- statics ----

const { AbortError } = require("internal/errors")
const abortError = (signal) => new AbortError(undefined, { cause: signal.reason })

function once(emitter, name, options = undefined) {
	const signal = options?.signal
	return new Promise((resolve, reject) => {
		if (signal?.aborted) return reject(abortError(signal))
		if (typeof emitter.addEventListener === "function" && typeof emitter.on !== "function") {
			emitter.addEventListener(name, (...args) => resolve(args), { once: true })
			return
		}
		const done = () => {
			emitter.removeListener(name, ok)
			emitter.removeListener("error", bad)
			signal?.removeEventListener("abort", aborted)
		}
		const ok = (...args) => { done(); resolve(args) }
		const bad = (e) => { done(); reject(e) }
		const aborted = () => { done(); reject(abortError(signal)) }
		emitter.once(name, ok)
		if (name !== "error") emitter.once("error", bad)
		signal?.addEventListener("abort", aborted, { once: true })
	})
}

function on(emitter, name, options = undefined) {
	const signal = options?.signal
	if (signal?.aborted) throw abortError(signal)
	const values = [], waiting = []
	let error = null, finished = false
	const push = (...args) => { waiting.length ? waiting.shift().resolve({ value: args, done: false }) : values.push(args) }
	const fail = (e) => { finish(); waiting.length ? waiting.shift().reject(e) : error = e }
	const aborted = () => fail(abortError(signal))
	const finish = () => {
		if (finished) return
		finished = true
		emitter.removeListener(name, push)
		emitter.removeListener("error", fail)
		signal?.removeEventListener("abort", aborted)
	}
	emitter.on(name, push)
	if (name !== "error") emitter.on("error", fail)
	signal?.addEventListener("abort", aborted, { once: true })
	return {
		next() {
			if (values.length) return Promise.resolve({ value: values.shift(), done: false })
			if (error) { const e = error; error = null; return Promise.reject(e) }
			if (finished) return Promise.resolve({ value: undefined, done: true })
			return new Promise((resolve, reject) => waiting.push({ resolve, reject }))
		},
		return() {
			finish()
			for (const w of waiting.splice(0)) w.resolve({ value: undefined, done: true })
			return Promise.resolve({ value: undefined, done: true })
		},
		throw(e) { fail(e); return Promise.resolve({ value: undefined, done: true }) },
		[Symbol.asyncIterator]() { return this },
	}
}

module.exports = Object.assign(EventEmitter, {
	EventEmitter, once, on, errorMonitor,
	addAbortListener: (signal, listener) => require("internal/abort").addAbortListener(signal, listener),
	captureRejectionSymbol: Symbol.for("nodejs.rejection"),
	captureRejections: false,
	usingDomains: false,
	listenerCount: (emitter, type) => emitter.listenerCount(type),
	getEventListeners: (emitter, type) => emitter.listeners?.(type) ?? [],
	getMaxListeners: (emitter) => emitter.getMaxListeners(),
	setMaxListeners(n, ...emitters) {
		checkMax(n, "setMaxListeners")
		if (!emitters.length) defaultMax = n
		for (const e of emitters) e.setMaxListeners?.(n)
	},
})
Object.defineProperty(EventEmitter, "defaultMaxListeners", {
	enumerable: true, get: () => defaultMax, set(n) { checkMax(n, "defaultMaxListeners"); defaultMax = n },
})
