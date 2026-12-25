// Storage (HTML Standard): text kept under keys, over a store with keys(), get(key), set(key, value), delete(key) and
// clear().
// get gives undefined for a key that isn't there; set throws a QuotaExceededError when the item doesn't fit.
"use strict"
const STORE = Symbol("store")
let making = false

const need = (args, n, method) => {
	if (args.length < n) throw new TypeError("Storage." + method + ": " + n + " argument" + (n > 1 ? "s" : "") + " required")
}
class Storage {
	constructor() { if (!making) throw new TypeError("Illegal constructor") }
	get length() { return this[STORE].keys().length }
	key(i) {
		need(arguments, 1, "key")
		return this[STORE].keys()[Number(i) >>> 0] ?? null
	}
	getItem(k) {
		need(arguments, 1, "getItem")
		return this[STORE].get(String(k)) ?? null
	}
	setItem(k, value) {
		need(arguments, 2, "setItem")
		this[STORE].set(String(k), String(value))
	}
	removeItem(k) {
		need(arguments, 1, "removeItem")
		this[STORE].delete(String(k))
	}
	clear() { this[STORE].clear() }
	get [Symbol.toStringTag]() { return "Storage" }
}

// storage.name reads and writes an item too, except for the names of Storage's own members
const isItem = (target, k) => typeof k === "string" && !(k in target)
const makeStorage = (store) => {
	making = true
	let target
	try { target = new Storage() } finally { making = false }
	target[STORE] = store
	return new Proxy(target, {
		get: (t, k, self) => (isItem(t, k) ? store.get(k) : Reflect.get(t, k, self)),
		set: (t, k, v) => { if (isItem(t, k)) store.set(k, String(v)); return true },
		has: (t, k) => k in t || (isItem(t, k) && store.get(k) !== undefined),
		deleteProperty: (t, k) => { if (isItem(t, k)) store.delete(k); return true },
		ownKeys: () => store.keys(),
		getOwnPropertyDescriptor: (t, k) => {
			const value = isItem(t, k) ? store.get(k) : undefined
			return value === undefined ? undefined : { value, writable: true, enumerable: true, configurable: true }
		},
		defineProperty: (t, k, d) => { if (isItem(t, k)) store.set(k, String(d.value)); return true },
	})
}

// sessionStorage: in this VM's memory, with a browser's limit
const MAX = 5 << 20 // characters, keys and values together
class Memory {
	#items = new Map()
	#size = 0
	keys() { return [...this.#items.keys()] }
	get(k) { return this.#items.get(k) }
	set(k, value) {
		const old = this.#items.get(k)
		const size = this.#size + value.length - (old === undefined ? -k.length : old.length)
		if (size > MAX && size > this.#size) {
			throw new (require("internal/errors").DOMException)("sessionStorage is full: it holds 5 million characters", "QuotaExceededError")
		}
		this.#items.set(k, value)
		this.#size = size
	}
	delete(k) {
		const old = this.#items.get(k)
		if (old === undefined) return
		this.#items.delete(k)
		this.#size -= k.length + old.length
	}
	clear() {
		this.#items.clear()
		this.#size = 0
	}
}

// localStorage: in the app's key-value store
const local = native("localStorage")
const call = (op, k, text) => {
	const r = local(op, k, text)
	if (!r.code) return r
	if (r.code === "too_large") throw new (require("internal/errors").DOMException)(r.message, "QuotaExceededError")
	throw new Error(r.message)
}
const kept = {
	keys: () => JSON.parse(call("keys").value),
	get(k) {
		const r = call("get", k)
		return r.found ? r.value : undefined
	},
	set(k, text) { call("set", k, text) },
	delete(k) { call("delete", k) },
	clear() { call("clear") },
}

module.exports = { Storage, sessionStorage: makeStorage(new Memory()), localStorage: makeStorage(kept) }
