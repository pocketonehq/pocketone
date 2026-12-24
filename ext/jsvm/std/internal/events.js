// Event and EventTarget (DOM Standard), without the tree a document gives them.
"use strict"
const { codes: { ERR_INVALID_ARG_TYPE } } = require("internal/errors")

const now = native("now")
let report = (e) => console.error("event listener failed:", String(e), e?.stack ?? "")
let start, stop, listenersOf // private state, reached from outside its class

class Event {
	#type; #bubbles; #cancelable; #composed
	#canceled = false; #passive = false; #dispatching = false; #stopped = false
	#target = null; #current = null
	#time = now()
	static {
		start = (e, target) => {
			if (e.#dispatching) throw new (require("internal/errors").DOMException)("The event is already being dispatched", "InvalidStateError")
			e.#dispatching = true
			e.#target = e.#current = target
			return { passive: (v) => { e.#passive = v }, stopped: () => e.#stopped }
		}
		stop = (e) => {
			e.#dispatching = e.#stopped = e.#passive = false
			e.#current = null
			return !e.#canceled
		}
	}
	constructor(type, options = undefined) {
		if (arguments.length === 0) throw new TypeError('The "type" argument must be specified')
		this.#type = String(type)
		this.#bubbles = !!options?.bubbles
		this.#cancelable = !!options?.cancelable
		this.#composed = !!options?.composed
	}
	get type() { return this.#type }
	get target() { return this.#target }
	get srcElement() { return this.#target }
	get currentTarget() { return this.#current }
	get eventPhase() { return this.#dispatching ? 2 : 0 }
	get bubbles() { return this.#bubbles }
	get cancelable() { return this.#cancelable }
	get composed() { return this.#composed }
	get defaultPrevented() { return this.#canceled }
	get returnValue() { return !this.#canceled }
	get isTrusted() { return false }
	get timeStamp() { return this.#time }
	get cancelBubble() { return this.#stopped }
	preventDefault() { if (this.#cancelable && !this.#passive) this.#canceled = true }
	stopPropagation() {}
	stopImmediatePropagation() { this.#stopped = true }
	composedPath() { return this.#dispatching ? [this.#target] : [] }
	get [Symbol.toStringTag]() { return "Event" }
}
for (const [k, value] of Object.entries({ NONE: 0, CAPTURING_PHASE: 1, AT_TARGET: 2, BUBBLING_PHASE: 3 })) {
	for (const o of [Event, Event.prototype]) Object.defineProperty(o, k, { value, enumerable: true })
}

class CustomEvent extends Event {
	#detail
	constructor(type, options = undefined) {
		super(type, options)
		this.#detail = options?.detail ?? null
	}
	get detail() { return this.#detail }
	get [Symbol.toStringTag]() { return "CustomEvent" }
}

class EventTarget {
	#listeners = new Map()
	static { listenersOf = (t) => t.#listeners }
	addEventListener(type, callback, options = undefined) {
		if (callback === null || callback === undefined) return
		if (typeof callback !== "function" && typeof callback !== "object") throw new ERR_INVALID_ARG_TYPE("listener", "EventListener", callback)
		type = String(type)
		const o = typeof options === "object" && options !== null ? options : { capture: !!options }
		const signal = o.signal
		if (signal?.aborted) return
		const list = this.#listeners.get(type) ?? []
		const capture = !!o.capture
		if (list.some((l) => l.callback === callback && l.capture === capture)) return
		const l = { callback, capture, once: !!o.once, passive: !!o.passive, removed: false }
		this.#listeners.set(type, [...list, l])
		signal?.addEventListener("abort", () => this.removeEventListener(type, callback, { capture }), { once: true })
	}
	removeEventListener(type, callback, options = undefined) {
		type = String(type)
		const capture = typeof options === "object" && options !== null ? !!options.capture : !!options
		const list = this.#listeners.get(type)
		const l = list?.find((l) => l.callback === callback && l.capture === capture)
		if (!l) return
		l.removed = true
		if (list.length === 1) this.#listeners.delete(type)
		else this.#listeners.set(type, list.filter((x) => x !== l))
	}
	dispatchEvent(event) {
		if (!(event instanceof Event)) throw new ERR_INVALID_ARG_TYPE("event", "Event", event)
		const s = start(event, this)
		try {
			for (const l of this.#listeners.get(event.type) ?? []) {
				if (l.removed) continue
				if (l.once) this.removeEventListener(event.type, l.callback, { capture: l.capture })
				s.passive(l.passive)
				try {
					if (typeof l.callback === "function") l.callback.call(this, event)
					else l.callback.handleEvent(event)
				} catch (e) {
					report(e) // the others still run
				}
				if (s.stopped()) break
			}
		} finally {
			stop(event)
		}
		return !event.defaultPrevented
	}
	get [Symbol.toStringTag]() { return "EventTarget" }
}
const hasListener = (target, type) => listenersOf(target).has(type)

// eventHandlers adds the on<name> attributes: a handler keeps the place it first got among the listeners.
const handlers = new WeakMap()
function eventHandlers(proto, names) {
	for (const name of names) {
		Object.defineProperty(proto, "on" + name, {
			enumerable: true, configurable: true,
			get() { return handlers.get(this)?.[name]?.fn ?? null },
			set(fn) {
				if (!handlers.has(this)) handlers.set(this, Object.create(null))
				const mine = handlers.get(this)
				if (typeof fn !== "function") {
					if (mine[name]) this.removeEventListener(name, mine[name].call)
					delete mine[name]
				} else if (mine[name]) {
					mine[name].fn = fn
				} else {
					const h = mine[name] = { fn, call(event) { return h.fn.call(this, event) } }
					this.addEventListener(name, h.call)
				}
			},
		})
	}
}

module.exports = { Event, CustomEvent, EventTarget, eventHandlers, hasListener, reportTo: (f) => { report = f } }
