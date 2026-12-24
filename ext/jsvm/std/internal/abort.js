// AbortController and AbortSignal (DOM Standard).
"use strict"
const { DOMException, codes: { ERR_INVALID_ARG_TYPE, ERR_ILLEGAL_CONSTRUCTOR } } = require("internal/errors")
const { Event, EventTarget, eventHandlers, hasListener } = require("internal/events")
const { validateAbortSignal, validateFunction, validateUint32 } = require("internal/validators")

const key = Symbol("create")
const waited = new Set() // composite and timeout signals with a listener: kept until they abort
const timeouts = new FinalizationRegistry(clearTimeout)
let abort, dependents, sources
const gone = new FinalizationRegistry(({ from, r }) => {
	for (const w of from) {
		const s = w.deref()
		if (s) dependents(s, r, true)
	}
})

class AbortSignal extends EventTarget {
	#aborted = false
	#reason = undefined
	#dependents = null // the signals any() made from this one, as WeakRefs
	#sources = null // of a signal any() made
	#kept = false // made by any() or timeout()
	static {
		abort = (s, reason) => {
			if (s.#aborted) return
			s.#aborted = true
			s.#reason = reason === undefined ? new DOMException("This operation was aborted", "AbortError") : reason
			waited.delete(s)
			const next = [...s.#dependents ?? []].map((r) => r.deref()).filter((d) => d && !d.#aborted)
			for (const d of next) { d.#aborted = true; d.#reason = s.#reason; waited.delete(d) }
			for (const x of [s, ...next]) x.dispatchEvent(new Event("abort"))
			s.#dependents = null
		}
		dependents = (s, r, remove = false) => {
			if (remove) s.#dependents?.delete(r)
			else (s.#dependents ??= new Set()).add(r)
		}
		sources = (s, set = undefined) => { if (set) { s.#sources = set; s.#kept = true } return s.#sources }
	}
	constructor(k) {
		if (k !== key) throw new ERR_ILLEGAL_CONSTRUCTOR()
		super()
	}
	get aborted() { return this.#aborted }
	get reason() { return this.#reason }
	throwIfAborted() { if (this.#aborted) throw this.#reason }
	addEventListener(type, ...rest) {
		super.addEventListener(type, ...rest)
		if (type === "abort" && this.#kept && !this.#aborted) waited.add(this)
	}
	removeEventListener(type, ...rest) {
		super.removeEventListener(type, ...rest)
		if (type === "abort" && this.#kept && !hasListener(this, "abort")) waited.delete(this)
	}
	static abort(reason) {
		const s = new AbortSignal(key)
		abort(s, reason)
		return s
	}
	static timeout(ms) {
		validateUint32(ms, "delay")
		const s = new AbortSignal(key), r = new WeakRef(s)
		s.#kept = true
		timeouts.register(s, setTimeout(() => {
			const s = r.deref()
			if (s) abort(s, new DOMException("The operation was aborted due to timeout", "TimeoutError"))
		}, ms))
		return s
	}
	static any(signals) {
		const list = [...signals]
		list.forEach((s, i) => validateAbortSignal(s, "signals[" + i + "]"))
		const out = new AbortSignal(key)
		const done = list.find((s) => s.aborted)
		if (done) {
			abort(out, done.reason)
			return out
		}
		const from = new Set(list.flatMap((s) => [...sources(s) ?? [s]]))
		sources(out, from)
		const r = new WeakRef(out)
		for (const s of from) dependents(s, r)
		gone.register(out, { from: [...from].map((s) => new WeakRef(s)), r })
		return out
	}
	get [Symbol.toStringTag]() { return "AbortSignal" }
}
eventHandlers(AbortSignal.prototype, ["abort"])

class AbortController {
	#signal = new AbortSignal(key)
	get signal() { return this.#signal }
	abort(reason = undefined) { abort(this.#signal, reason) }
	get [Symbol.toStringTag]() { return "AbortController" }
}

// addAbortListener runs listener once, when signal aborts; dispose() of what it returns removes it.
function addAbortListener(signal, listener) {
	if (signal === undefined) throw new ERR_INVALID_ARG_TYPE("signal", "AbortSignal", signal)
	validateAbortSignal(signal, "signal")
	validateFunction(listener, "listener")
	let remove
	if (signal.aborted) {
		queueMicrotask(() => listener())
	} else {
		signal.addEventListener("abort", listener, { once: true })
		remove = () => signal.removeEventListener("abort", listener)
	}
	return { [Symbol.dispose]() { remove?.() } }
}

module.exports = {
	AbortController, AbortSignal, addAbortListener,
	kWeakHandler: Symbol("kWeak"), kResistStopPropagation: Symbol("kResistStopPropagation"), // Node's, unused here
}
