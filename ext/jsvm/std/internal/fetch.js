// fetch, Headers, Request and Response (Fetch Standard), without what only a browser has: CORS, cookies, the cache.
"use strict"
const { DOMException, codes: { ERR_INVALID_ARG_TYPE } } = require("internal/errors")
const { TextEncoder, TextDecoder } = require("internal/encoding")
const { URL, URLSearchParams } = require("internal/url")
const { AbortController, AbortSignal } = require("internal/abort")
const { isAnyArrayBuffer } = require("internal/types")
const fetchNew = native("fetchNew"), fetchEnd = native("fetchEnd"), toBuffer = native("toBuffer"), percentDecode = native("percentBytes")
const send = native("fetchSend"), read = native("fetchRead"), write = native("fetchWrite")

// Blob, FormData and the streams load only when something uses them
const lazy = (module, name) => (v) => typeof v === "object" && v !== null && v[Symbol.toStringTag] === name && v instanceof require(module)[name]
const isBlob = (v) => require("internal/blob").isBlob(v)
const isFormData = lazy("internal/formdata", "FormData")
const isStream = lazy("internal/webstreams", "ReadableStream")

// ---- Headers ----

const tokenRE = /^[!#$%&'*+\-.^_`|~0-9A-Za-z]+$/
const nameOf = (name) => {
	name = String(name)
	if (!tokenRE.test(name)) throw new TypeError("Invalid header name: " + JSON.stringify(name))
	return name.toLowerCase()
}
const headerValue = (value, name) => {
	value = String(value).replace(/^[\t\n\r ]+|[\t\n\r ]+$/g, "")
	if (/[\0\r\n\u0100-\uffff]/.test(value)) throw new TypeError("Invalid value for the header " + name)
	return value
}
let rawHeaders, received

class Headers {
	#map = new Map() // lower-case name -> its values
	#locked = false
	static {
		rawHeaders = (h) => [...h.#map].flatMap(([k, vs]) => vs.flatMap((v) => [k, v]))
		// received makes the headers of a response: they can't be changed
		received = (list) => {
			const h = new Headers()
			for (let i = 0; i < list.length; i += 2) {
				const k = list[i].toLowerCase()
				if (h.#map.has(k)) h.#map.get(k).push(list[i + 1])
				else h.#map.set(k, [list[i + 1]])
			}
			h.#locked = true
			return h
		}
	}
	constructor(init = undefined) {
		if (init === undefined) return
		if (init === null || typeof init !== "object" && typeof init !== "function") throw new ERR_INVALID_ARG_TYPE("init", ["Headers", "Object", "Array"], init)
		if (init instanceof Headers) {
			for (const [k, vs] of init.#map) this.#map.set(k, [...vs])
		} else if (typeof init[Symbol.iterator] === "function") {
			for (const pair of init) {
				const p = [...pair]
				if (p.length !== 2) throw new TypeError("Headers: each entry must be a name and a value")
				this.append(p[0], p[1])
			}
		} else {
			for (const k of Reflect.ownKeys(init)) if (Object.prototype.propertyIsEnumerable.call(init, k)) this.append(k, init[k])
		}
	}
	#write() { if (this.#locked) throw new TypeError("These headers can't be changed") }
	append(name, value) {
		const k = nameOf(name), v = headerValue(value, k)
		this.#write()
		const list = this.#map.get(k)
		if (list) list.push(v)
		else this.#map.set(k, [v])
	}
	set(name, value) {
		const k = nameOf(name), v = headerValue(value, k)
		this.#write()
		this.#map.set(k, [v])
	}
	delete(name) { const k = nameOf(name); this.#write(); this.#map.delete(k) }
	get(name) { return this.#map.get(nameOf(name))?.join(", ") ?? null }
	has(name) { return this.#map.has(nameOf(name)) }
	getSetCookie() { return [...this.#map.get("set-cookie") ?? []] }
	*entries() {
		for (const k of [...this.#map.keys()].sort()) {
			if (k === "set-cookie") for (const v of this.getSetCookie()) yield [k, v]
			else if (this.#map.has(k)) yield [k, this.get(k)]
		}
	}
	*keys() { for (const [k] of this.entries()) yield k }
	*values() { for (const [, v] of this.entries()) yield v }
	forEach(callback, thisArg = undefined) { for (const [k, v] of this.entries()) callback.call(thisArg, v, k, this) }
	get [Symbol.toStringTag]() { return "Headers" }
	[Symbol.for("nodejs.util.inspect.custom")](depth, options, inspect) { return "Headers " + inspect(Object.fromEntries(this.entries()), options) }
}
Object.defineProperty(Headers.prototype, Symbol.iterator, { value: Headers.prototype.entries, writable: true, configurable: true })

// ---- bodies ----

// A body is { bytes } (a Uint8Array), { blob }, { form } (sent by Go), { call } (a response Go reads) or { stream }.
// Its stream is made only when something asks for it.
class Body {
	constructor(source) { this.source = source; this.stream = source.stream ?? null; this.used = false; this.error = null }
	getStream() {
		if (this.stream) return this.stream
		const { ReadableStream } = require("internal/webstreams")
		const next = this.reader()
		return this.stream = new ReadableStream({
			type: "bytes",
			start: (controller) => { this.controller = controller },
			pull: async (controller) => {
				const chunk = await next()
				if (this.error) return
				if (chunk) return controller.enqueue(chunk)
				controller.close()
				controller.byobRequest?.respond(0)
			},
			cancel: () => { this.cancel() },
		}, { highWaterMark: 0 })
	}
	// reader returns an async function that gives the next piece, null at the end
	reader() {
		const { call } = this.source
		if (call) {
			return async () => {
				let b
				try {
					b = await read.async(call)
				} catch (e) {
					throw this.error ?? networkError(e)
				}
				if (this.error) throw this.error
				if (b !== null) return new Uint8Array(toBuffer(b))
				this.done?.()
				return null
			}
		}
		let left = this.whole()
		return async () => { const b = left; left = null; return b?.length ? b.slice() : null }
	}
	whole() {
		const { bytes, blob, form } = this.source
		return bytes ?? (blob ? require("internal/blob").bytesOf(blob) : new Uint8Array(native("formBytes")(form)))
	}
	async all() {
		const parts = []
		let size = 0
		if (this.stream) {
			const r = this.stream.getReader()
			for (;;) {
				const { done, value } = await r.read()
				if (done) break
				if (!(value instanceof Uint8Array)) throw new TypeError("The body's stream gave something other than a Uint8Array")
				parts.push(value)
				size += value.length
			}
		} else if (!this.source.call) {
			return this.whole().slice()
		} else {
			const next = this.reader()
			for (let b; (b = await next()); size += b.length) parts.push(b)
		}
		if (parts.length === 1) return parts[0]
		const out = new Uint8Array(size)
		let at = 0
		for (const p of parts) { out.set(p, at); at += p.length }
		return out
	}
	cancel() {
		if (this.source.call) fetchEnd(this.source.call, "")
		this.done?.()
	}
	// fail ends a response's body when its request is aborted
	fail(reason) {
		if (this.error) return
		this.error = reason
		this.cancel()
		try { this.controller?.error(reason) } catch {} // it was done
	}
}

// withCode gives a Go network error the code Node's would have
const withCode = (e) => {
	const m = String(e?.message ?? e)
	const code = /connection refused/.test(m) ? "ECONNREFUSED" : /no such host/.test(m) ? "ENOTFOUND" : /reset by peer|\bEOF$|broken pipe/.test(m) ? "ECONNRESET"
		: /timed? ?out|for too long|deadline exceeded/i.test(m) ? "ETIMEDOUT" : /certificate has expired/.test(m) ? "CERT_HAS_EXPIRED" : /x509:/.test(m) ? "UNABLE_TO_VERIFY_LEAF_SIGNATURE" : undefined
	const out = e instanceof Error ? e : new Error(m)
	if (code && out.code === undefined) out.code = code
	return out
}
const networkError = (cause) => new TypeError("fetch failed", { cause: withCode(cause) })

// extract gives a body and its Content-Type for what an app passes as one
const extract = (v) => {
	if (isStream(v)) {
		if (v.locked) throw new TypeError("The body's stream is locked")
		return [new Body({ stream: v }), null]
	}
	if (v !== null && typeof v === "object") {
		if (ArrayBuffer.isView(v)) return [new Body({ bytes: new Uint8Array(v.buffer, v.byteOffset, v.byteLength).slice() }), null]
		if (isAnyArrayBuffer(v)) return [new Body({ bytes: new Uint8Array(v.slice(0)) }), null]
		if (v instanceof URLSearchParams) return [new Body({ bytes: new TextEncoder().encode(String(v)) }), "application/x-www-form-urlencoded;charset=UTF-8"]
		if (typeof v[Symbol.toStringTag] === "string") {
			if (isFormData(v)) {
				const form = require("internal/formdata").encode(v)
				return [new Body({ form }), native("formType")(form)]
			}
			if (isBlob(v)) return [new Body({ blob: v }), v.type || null]
		}
		if (typeof v[Symbol.asyncIterator] === "function") return [new Body({ stream: require("internal/webstreams").ReadableStream.from(v) }), null]
	}
	return [new Body({ bytes: new TextEncoder().encode(String(v)) }), "text/plain;charset=UTF-8"]
}

let bodyOf
class WithBody {
	#body = null
	static { bodyOf = (o, b) => (b === undefined ? o.#body : (o.#body = b)) }
	get body() { return this.#body && this.#body.getStream() }
	get bodyUsed() {
		const b = this.#body
		return !!b && (b.used || !!b.stream?._disturbed)
	}
	async #take() {
		const b = this.#body
		if (!b) return new Uint8Array(0)
		if (this.bodyUsed || b.stream?.locked) throw new TypeError("Body is unusable: Body has already been read")
		b.used = true
		return b.all()
	}
	async arrayBuffer() { const b = await this.#take(); return b.byteLength === b.buffer.byteLength ? b.buffer : b.slice().buffer }
	bytes() { return this.#take() }
	async text() { return new TextDecoder().decode(await this.#take()) }
	async json() { return JSON.parse(new TextDecoder().decode(await this.#take())) }
	async blob() { const b = await this.#take(); return new (require("internal/blob").Blob)([b], { type: this.headers.get("content-type") ?? "" }) }
	async formData() { const type = this.headers.get("content-type") ?? ""; return require("internal/formdata").parse(await this.#take(), type) }
}
const setBody = (o, v) => {
	const [body, type] = extract(v)
	bodyOf(o, body)
	if (type && !o.headers.has("content-type")) o.headers.append("content-type", type)
}
const cloneBody = (from, to) => {
	const b = bodyOf(from)
	if (!b) return
	if (from.bodyUsed || b.stream?.locked) throw new TypeError("Body has already been read")
	if (b.stream || b.source.call) {
		const { call } = b.source
		const [x, y] = b.getStream().tee()
		const mine = new Body({ stream: x }), other = new Body({ stream: y })
		mine.fail = other.fail = (reason) => b.fail(reason)
		bodyOf(from, mine)
		bodyOf(to, other)
	} else {
		bodyOf(to, new Body(b.source))
	}
}

// ---- Request ----

const methodOf = (m) => {
	m = String(m)
	if (!tokenRE.test(m)) throw new TypeError("'" + m + "' is not a valid HTTP method")
	const up = m.toUpperCase()
	if (["CONNECT", "TRACE", "TRACK"].includes(up)) throw new TypeError("'" + m + "' HTTP method is unsupported")
	return ["DELETE", "GET", "HEAD", "OPTIONS", "POST", "PUT"].includes(up) ? up : m
}
const oneOf = (v, name, list) => {
	v = String(v)
	if (!list.includes(v)) throw new TypeError("'" + v + "' is not a valid " + name)
	return v
}

class Request extends WithBody {
	#o
	constructor(input, init = undefined) {
		super()
		init ??= {}
		const from = input instanceof Request ? input : null
		let url
		if (from) {
			url = from.url
		} else {
			try { url = new URL(String(input)) } catch (cause) { throw new TypeError("Failed to parse URL from " + String(input), { cause }) }
			if (url.username || url.password) throw new TypeError("Request cannot be constructed from a URL that includes credentials: " + url.href)
			url = url.href
		}
		const get = (k, fallback) => (init[k] !== undefined ? init[k] : from ? from[k] : fallback)
		this.#o = {
			url, method: init.method !== undefined ? methodOf(init.method) : from?.method ?? "GET",
			redirect: oneOf(get("redirect", "follow"), "redirect mode", ["follow", "error", "manual"]),
			headers: new Headers(init.headers !== undefined ? init.headers : from?.headers),
			mode: get("mode", "cors"), credentials: get("credentials", "same-origin"), cache: get("cache", "default"),
			integrity: String(get("integrity", "")), keepalive: !!get("keepalive", false), referrer: get("referrer", "about:client"),
			referrerPolicy: get("referrerPolicy", ""), destination: "", duplex: "half",
		}
		const signal = get("signal", null)
		if (signal !== null && !(signal instanceof AbortSignal)) throw new ERR_INVALID_ARG_TYPE("signal", "AbortSignal", signal)
		this.#o.signal = signal ? AbortSignal.any([signal]) : undefined
		const body = init.body
		const bodyless = this.method === "GET" || this.method === "HEAD"
		if (bodyless && (body !== undefined && body !== null || from && bodyOf(from) && body === undefined)) throw new TypeError("Request with GET/HEAD method cannot have body.")
		if (body !== undefined && body !== null) {
			if (isStream(body) && init.duplex !== "half") throw new TypeError("RequestInit: duplex option is required when sending a body.")
			setBody(this, body)
		} else if (from && body === undefined && bodyOf(from)) {
			if (from.bodyUsed || bodyOf(from).stream?.locked) throw new TypeError("Cannot construct a Request with a Request object that has already been used.")
			bodyOf(this, new Body(bodyOf(from).stream ? { stream: bodyOf(from).stream } : bodyOf(from).source))
			bodyOf(from).used = true
		}
	}
	get signal() { return this.#o.signal ??= new AbortController().signal }
	clone() {
		const r = new Request(this.url, { ...this.#o, signal: this.#o.signal })
		cloneBody(this, r)
		return r
	}
	static { for (const k of ["url", "method", "headers", "redirect", "mode", "credentials", "cache", "integrity", "keepalive", "referrer", "referrerPolicy", "destination", "duplex"]) Object.defineProperty(Request.prototype, k, { configurable: true, enumerable: true, get() { return this.#o[k] } }) }
	get [Symbol.toStringTag]() { return "Request" }
}

// ---- Response ----

let responseOf
class Response extends WithBody {
	#o = { type: "default", url: "", redirected: false, status: 200, statusText: "", headers: null }
	static {
		responseOf = (body, o) => {
			const r = new Response()
			Object.assign(r.#o, o)
			if (body) bodyOf(r, body)
			return r
		}
	}
	constructor(body = null, init = undefined) {
		super()
		init ??= {}
		const status = init.status === undefined ? 200 : Math.trunc(Number(init.status))
		if (!(status >= 200 && status <= 599)) throw new RangeError("init[\"status\"] must be in the range of 200 to 599, inclusive.")
		this.#o.status = status
		const text = init.statusText === undefined ? "" : String(init.statusText)
		if (/[^\t\x20-\x7e\x80-\xff]/.test(text)) throw new TypeError("Invalid statusText")
		this.#o.statusText = text
		this.#o.headers = new Headers(init.headers)
		if (body !== null && body !== undefined) {
			if ([204, 205, 304].includes(status)) throw new TypeError("Response constructor: Invalid response status code " + status)
			setBody(this, body)
		}
	}
	get ok() { return this.status >= 200 && this.status <= 299 }
	clone() {
		const r = responseOf(null, { ...this.#o, headers: new Headers(this.headers) })
		cloneBody(this, r)
		return r
	}
	static error() { return responseOf(null, { type: "error", status: 0, headers: received([]) }) }
	static json(data, init = undefined) {
		const s = JSON.stringify(data)
		if (s === undefined) throw new TypeError("Value is not JSON serializable")
		const headers = new Headers(init?.headers)
		if (!headers.has("content-type")) headers.set("content-type", "application/json")
		return new Response(s, { ...init, headers })
	}
	static redirect(url, status = 302) {
		url = new URL(String(url)).href
		if (![301, 302, 303, 307, 308].includes(status)) throw new RangeError("Invalid status code " + status)
		return responseOf(null, { status, headers: received(["location", url]) })
	}
	static { for (const k of ["type", "url", "redirected", "status", "statusText", "headers"]) Object.defineProperty(Response.prototype, k, { configurable: true, enumerable: true, get() { return this.#o[k] } }) }
	get [Symbol.toStringTag]() { return "Response" }
}

// ---- fetch ----

const dataURL = (url) => {
	const m = /^data:([^,]*?)(;\s*base64\s*)?,([^#]*)/is.exec(url)
	if (!m) throw networkError(new Error("invalid data URL"))
	let bytes = new Uint8Array(percentDecode(m[3]))
	if (m[2]) {
		const { atob } = require("internal/encoding")
		try { bytes = Uint8Array.from(atob(new TextDecoder("latin1").decode(bytes)), (c) => c.charCodeAt(0)) } catch (cause) { throw networkError(cause) }
	}
	const type = m[1].trim()
	return responseOf(new Body({ bytes }), { type: "basic", url, headers: received(["content-type", (type.startsWith(";") ? "text/plain" + type : type) || "text/plain;charset=US-ASCII"]) })
}

// pump sends a streamed request body
const pump = async (call, body, stopped) => {
	const reader = body.stream.getReader()
	try {
		for (;;) {
			const { done, value } = await reader.read()
			if (stopped()) return
			if (done) return await write.async(call, null, true)
			if (!(value instanceof Uint8Array)) throw new TypeError("The body's stream gave something other than a Uint8Array")
			if (value.length) await write.async(call, value, false)
		}
	} catch (e) {
		fetchEnd(call, String(e?.message ?? e))
		reader.cancel(e).catch(() => {})
		throw e
	}
}

async function fetch(input, init = undefined) {
	const request = new Request(input, init)
	const signal = init?.signal ?? (input instanceof Request ? input.signal : null)
	signal?.throwIfAborted()
	const { protocol } = new URL(request.url)
	if (protocol === "data:") return dataURL(request.url)
	if (protocol !== "http:" && protocol !== "https:") throw networkError(new Error("unknown scheme " + protocol))

	const body = bodyOf(request)
	if (body) body.used = true
	const src = body?.source
	const headers = rawHeaders(request.headers)
	if (!request.headers.has("accept")) headers.push("accept", "*/*")
	let call
	try {
		call = fetchNew(request.method, request.url.replace(/#.*$/s, ""), headers, !body ? null : body.stream ? true : src.form ?? body.whole(), request.redirect, false)
	} catch (e) {
		throw networkError(e)
	}
	let response = null
	let aborted, failed
	const stop = new Promise((_, reject) => {
		aborted = () => {
			fetchEnd(call, "aborted")
			if (response) response.fail(signal.reason)
			reject(signal.reason)
		}
		failed = reject
	})
	stop.catch(() => {})
	signal?.addEventListener("abort", aborted, { once: true })
	let over = false
	if (body?.stream) pump(call, body, () => over).catch((e) => failed(e))
	let r
	try {
		r = await Promise.race([send.async(call), stop])
	} catch (e) {
		over = true
		signal?.removeEventListener("abort", aborted)
		throw signal?.aborted ? signal.reason : body?.stream && e instanceof TypeError ? e : networkError(e)
	}
	response = r.hasBody ? new Body({ call }) : null
	const done = () => signal?.removeEventListener("abort", aborted)
	if (response) response.done = done
	else done()
	return responseOf(response, { type: "basic", url: r.url, redirected: r.redirected, status: r.status, statusText: r.statusText, headers: received(r.headers) })
}

module.exports = { fetch, Headers, Request, Response, withCode }
