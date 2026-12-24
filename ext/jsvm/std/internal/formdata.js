// FormData (XMLHttpRequest Standard). Beyond it: a value may be a PocketBase file ($filesystem.fileFromPath), and
// keys(), values() and entries() are arrays that are iterators too, since PocketBase's own FormData returns arrays.
"use strict"
const { Blob, File, bytesOf } = require("internal/blob")
const { TextDecoder } = require("internal/encoding")
const { URLSearchParams } = require("internal/url")
const isGoFile = native("isGoFile")
const formNew = native("formNew"), formAdd = native("formAdd"), formParse = native("formParse")

const listed = (items) => {
	let i = 0
	return Object.defineProperty(items, "next", { value: () => (i < items.length ? { value: items[i++], done: false } : { value: undefined, done: true }) })
}
const valueOf = (value, filename, named) => {
	if (value instanceof Blob) {
		if (value instanceof File && !named) return value
		return new File([value], named ? filename : "blob", { type: value.type, lastModified: value.lastModified })
	}
	if (isGoFile(value)) return value
	if (named) throw new TypeError("FormData: only a Blob takes a file name")
	return value !== null && typeof value === "object" && typeof value.toString !== "function" ? "[object]" : String(value).toWellFormed()
}
let entriesOf

class FormData {
	#list = []
	static { entriesOf = (f) => f.#list }
	constructor(form = undefined) {
		if (form !== undefined) throw new TypeError("FormData: there are no HTML forms here")
	}
	append(name, value, filename = undefined) {
		this.#list.push([String(name).toWellFormed(), valueOf(value, filename, arguments.length > 2)])
	}
	set(name, value, filename = undefined) {
		name = String(name).toWellFormed()
		const entry = [name, valueOf(value, filename, arguments.length > 2)]
		const i = this.#list.findIndex((e) => e[0] === name)
		if (i < 0) this.#list.push(entry)
		else this.#list = this.#list.filter((e, j) => j === i || e[0] !== name).map((e, j) => (j === i ? entry : e))
	}
	delete(name) { name = String(name); this.#list = this.#list.filter((e) => e[0] !== name) }
	get(name) { name = String(name); return this.#list.find((e) => e[0] === name)?.[1] ?? null }
	getAll(name) { name = String(name); return this.#list.filter((e) => e[0] === name).map((e) => e[1]) }
	has(name) { name = String(name); return this.#list.some((e) => e[0] === name) }
	keys() { return listed(this.#list.map((e) => e[0])) }
	values() { return listed(this.#list.map((e) => e[1])) }
	entries() { return listed(this.#list.map((e) => [...e])) }
	forEach(callback, thisArg = undefined) { for (const [k, v] of this.#list) callback.call(thisArg, v, k, this) }
	get [Symbol.toStringTag]() { return "FormData" }
}
Object.defineProperty(FormData.prototype, Symbol.iterator, { value: FormData.prototype.entries, writable: true, configurable: true })
Object.defineProperty(FormData.prototype, "toJSON", { configurable: true, writable: true, value() {
	const out = {}
	for (const [k, v] of entriesOf(this)) Object.hasOwn(out, k) ? out[k].push(v) : Object.defineProperty(out, k, { value: [v], enumerable: true, writable: true, configurable: true })
	return out
} })

// encode makes the Go form that sends this one
const encode = (form) => {
	const f = formNew()
	for (const [name, value] of entriesOf(form)) {
		if (value instanceof File) formAdd(f, name, bytesOf(value), value.name, value.type)
		else formAdd(f, name, value)
	}
	return f
}
native("formHook")((body) => (body instanceof FormData ? encode(body) : undefined))

// parse reads a body sent as a form
const parse = (bytes, type) => {
	const form = new FormData()
	const mime = String(type).split(";")[0].trim().toLowerCase()
	if (mime === "application/x-www-form-urlencoded") {
		for (const [k, v] of new URLSearchParams(new TextDecoder().decode(bytes))) form.append(k, v)
	} else if (mime === "multipart/form-data") {
		let parts
		try { parts = formParse(bytes, type) } catch (cause) { throw new TypeError("Failed to parse body as FormData", { cause }) }
		for (let i = 0; i < parts.length; i += 4) {
			const [name, filename, t, data] = parts.slice(i, i + 4)
			form.append(name, filename === null ? new TextDecoder("utf-8", { ignoreBOM: true }).decode(data) : new File([data], filename, { type: t || "text/plain" }))
		}
	} else {
		throw new TypeError("Failed to parse body as FormData: its Content-Type is " + (type || "missing"))
	}
	return form
}

module.exports = { FormData, encode, parse }
