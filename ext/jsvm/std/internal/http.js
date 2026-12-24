// The client half of Node's http and https, over the requests fetch makes (stdfetch.go). Go keeps the connections, so
// an Agent holds settings only, and one that makes its own connections (a proxy's) is refused.
"use strict"
const { Writable, Readable } = require("stream")
const EventEmitter = require("events")
const { Buffer } = require("buffer")
const { URL, urlToHttpOptions } = require("internal/url")
const { codes, AbortError } = require("internal/errors")
const { validateString, validateFunction } = require("internal/validators")
const { unavailable } = require("internal/stub")
const { withCode } = require("internal/fetch")
const fetchNew = native("fetchNew"), fetchEnd = native("fetchEnd"), toBuffer = native("toBuffer")
const send = native("fetchSend"), read = native("fetchRead"), write = native("fetchWrite")

const METHODS = "ACL BIND CHECKOUT CONNECT COPY DELETE GET HEAD LINK LOCK M-SEARCH MERGE MKACTIVITY MKCALENDAR MKCOL MOVE NOTIFY OPTIONS PATCH POST PROPFIND PROPPATCH PURGE PUT QUERY REBIND REPORT SEARCH SOURCE SUBSCRIBE TRACE UNBIND UNLINK UNLOCK UNSUBSCRIBE".split(" ")
const STATUS_CODES = {
	100: "Continue", 101: "Switching Protocols", 102: "Processing", 103: "Early Hints",
	200: "OK", 201: "Created", 202: "Accepted", 203: "Non-Authoritative Information", 204: "No Content", 205: "Reset Content", 206: "Partial Content", 207: "Multi-Status", 208: "Already Reported", 226: "IM Used",
	300: "Multiple Choices", 301: "Moved Permanently", 302: "Found", 303: "See Other", 304: "Not Modified", 305: "Use Proxy", 307: "Temporary Redirect", 308: "Permanent Redirect",
	400: "Bad Request", 401: "Unauthorized", 402: "Payment Required", 403: "Forbidden", 404: "Not Found", 405: "Method Not Allowed", 406: "Not Acceptable", 407: "Proxy Authentication Required", 408: "Request Timeout", 409: "Conflict", 410: "Gone", 411: "Length Required", 412: "Precondition Failed", 413: "Payload Too Large", 414: "URI Too Long", 415: "Unsupported Media Type", 416: "Range Not Satisfiable", 417: "Expectation Failed", 418: "I'm a Teapot", 421: "Misdirected Request", 422: "Unprocessable Entity", 423: "Locked", 424: "Failed Dependency", 425: "Too Early", 426: "Upgrade Required", 428: "Precondition Required", 429: "Too Many Requests", 431: "Request Header Fields Too Large", 451: "Unavailable For Legal Reasons",
	500: "Internal Server Error", 501: "Not Implemented", 502: "Bad Gateway", 503: "Service Unavailable", 504: "Gateway Timeout", 505: "HTTP Version Not Supported", 506: "Variant Also Negotiates", 507: "Insufficient Storage", 508: "Loop Detected", 509: "Bandwidth Limit Exceeded", 510: "Not Extended", 511: "Network Authentication Required",
}

const validateHeaderName = (name, label = "Header name") => {
	if (typeof name !== "string" || !/^[!#$%&'*+\-.^_`|~0-9A-Za-z]+$/.test(name)) throw new codes.ERR_INVALID_HTTP_TOKEN(label, name)
}
const validateHeaderValue = (name, value) => {
	if (value === undefined) throw new codes.ERR_HTTP_INVALID_HEADER_VALUE(value, name)
	if (/[^\t\x20-\x7e\x80-\xff]/.test(String(value))) throw new codes.ERR_INVALID_CHAR("header content", name)
}
const reset = (message) => Object.assign(new Error(message), { code: "ECONNRESET" })

// Socket is what a request shows as its connection.
class Socket extends EventEmitter {
	#request
	constructor(request) { super(); this.#request = request }
	encrypted = false
	connecting = false
	readable = true
	writable = true
	get destroyed() { return !!this.#request?.destroyed }
	setTimeout(ms, callback) { this.#request?.setTimeout(ms, callback); return this }
	setNoDelay() { return this }
	setKeepAlive() { return this }
	ref() { return this }
	unref() { return this }
	address() { return {} }
	destroy(error) { this.#request?.destroy(error); return this }
	end() { return this }
}

class Agent extends EventEmitter {
	constructor(options = {}) {
		super()
		this.options = { ...options, path: null }
		this.defaultPort = 80
		this.protocol = "http:"
		this.keepAlive = !!options.keepAlive
		this.keepAliveMsecs = options.keepAliveMsecs ?? 1000
		this.maxSockets = options.maxSockets ?? Infinity
		this.maxFreeSockets = options.maxFreeSockets ?? 256
		this.maxTotalSockets = options.maxTotalSockets ?? Infinity
		this.scheduling = options.scheduling ?? "lifo"
		this.requests = {}
		this.sockets = {}
		this.freeSockets = {}
	}
	getName(o = {}) { return (o.host || "localhost") + ":" + (o.port || "") + ":" + (o.localAddress || "") }
	addRequest() {}
	createConnection() { return unavailable("http.Agent.createConnection")() }
	createSocket() { return unavailable("http.Agent.createSocket")() }
	destroy() {}
}
// what Go's client doesn't take from an app: refused, since a request without it isn't the one the app asked for
const refused = (o) => {
	const agent = o.agent
	if (agent && ["addRequest", "createConnection", "createSocket"].some((k) => agent[k] !== Agent.prototype[k])) return "an http.Agent that makes its own connections (a proxy agent)"
	for (const from of [o, agent?.options ?? {}]) {
		for (const k of ["createConnection", "socketPath", "lookup", "ca", "cert", "key", "pfx", "checkServerIdentity"]) if (from[k]) return "the option " + k
		if (from.rejectUnauthorized === false) return "the option rejectUnauthorized: false"
	}
}

const single = new Set(["age", "authorization", "content-length", "content-type", "etag", "expires", "from", "host", "if-modified-since", "if-unmodified-since", "last-modified", "location", "max-forwards", "proxy-authorization", "referer", "retry-after", "server", "user-agent"])

class IncomingMessage extends Readable {
	#call = null
	#reading = false
	#done
	constructor(socket, from) {
		super({ highWaterMark: socket?.readableHighWaterMark })
		Object.assign(this, {
			socket, httpVersionMajor: null, httpVersionMinor: null, httpVersion: null, complete: false, rawHeaders: [], rawTrailers: [], trailers: {}, trailersDistinct: {},
			aborted: false, upgrade: null, url: "", method: null, statusCode: null, statusMessage: null, headers: {}, headersDistinct: Object.create(null),
		})
		if (!from) return
		const { call, result: r, done } = from
		this.#call = r.hasBody ? call : null
		this.#done = done
		this.statusCode = r.status
		this.statusMessage = r.statusText
		;[, this.httpVersionMajor, this.httpVersionMinor] = /(\d+)\.(\d+)/.exec(r.proto).map(Number)
		this.httpVersion = this.httpVersionMajor + "." + this.httpVersionMinor
		this.rawHeaders = [...r.headers]
		for (let i = 0; i < r.headers.length; i += 2) {
			const k = r.headers[i].toLowerCase(), v = r.headers[i + 1]
			;(this.headersDistinct[k] ??= []).push(v)
			if (k === "set-cookie") (this.headers[k] ??= []).push(v)
			else if (!(k in this.headers)) this.headers[k] = v
			else if (!single.has(k)) this.headers[k] += (k === "cookie" ? "; " : ", ") + v
		}
		if (!r.hasBody) this.#finish()
	}
	get connection() { return this.socket }
	#finish() {
		this.complete = true
		this.push(null)
	}
	_read() {
		if (!this.#call || this.#reading || this.complete) return
		this.#reading = true
		read.async(this.#call).then((b) => {
			this.#reading = false
			if (this.destroyed) return
			this.req?.touch()
			if (b === null) this.#finish()
			else this.push(Buffer.from(toBuffer(b)))
		}, () => this.destroy(reset("aborted")))
	}
	_destroy(error, callback) {
		if (!this.readableEnded || !this.complete) {
			this.aborted = true
			this.emit("aborted")
		}
		this.#done?.()
		process.nextTick(() => callback(this.listenerCount("error") ? error : null))
	}
	setTimeout(ms, callback) {
		if (callback) this.on("timeout", callback)
		this.req?.setTimeout(ms)
		return this
	}
	_dump() { this.resume() }
}

// OutgoingMessage is the headers and the body's stream, before it is known where they go.
class OutgoingMessage extends Writable {
	#headers = new Map() // lower-case name -> [name, value]
	constructor(options) {
		super({ autoDestroy: false, ...options })
		Object.assign(this, { headersSent: false, sendDate: false, shouldKeepAlive: true, useChunkedEncodingByDefault: true, socket: null, maxHeadersCount: null })
	}
	get connection() { return this.socket }
	get finished() { return this.writableEnded }
	#open(what) { if (this.headersSent) throw new codes.ERR_HTTP_HEADERS_SENT(what) }
	setHeader(name, value) {
		this.#open("set")
		validateHeaderName(name)
		for (const v of Array.isArray(value) ? value : [value]) validateHeaderValue(name, v)
		this.#headers.set(name.toLowerCase(), [name, value])
		return this
	}
	setHeaders(headers) {
		for (const [k, v] of headers) this.setHeader(k, v)
		return this
	}
	appendHeader(name, value) {
		const old = this.getHeader(name)
		return this.setHeader(old === undefined ? name : this.#headers.get(name.toLowerCase())[0], old === undefined ? value : [old, value].flat())
	}
	getHeader(name) { validateString(name, "name"); return this.#headers.get(name.toLowerCase())?.[1] }
	hasHeader(name) { validateString(name, "name"); return this.#headers.has(name.toLowerCase()) }
	removeHeader(name) { validateString(name, "name"); this.#open("remove"); this.#headers.delete(name.toLowerCase()) }
	getHeaderNames() { return [...this.#headers.keys()] }
	getRawHeaderNames() { return [...this.#headers.values()].map(([name]) => name) }
	getHeaders() { return Object.assign(Object.create(null), Object.fromEntries([...this.#headers].map(([k, [, v]]) => [k, v]))) }
	addTrailers() { unavailable("http.OutgoingMessage.addTrailers")() }
	_implicitHeader() {}
}

class ClientRequest extends OutgoingMessage {
	#call = null
	#url
	#whole = null
	#timer = null
	#ms = 0
	#error
	#over = false
	constructor(input, options, callback, defaults = { agent: globalAgent }) {
		super()
		if (typeof input === "string") input = urlToHttpOptions(new URL(input))
		else if (input instanceof URL) input = urlToHttpOptions(input)
		else { callback = options; options = input; input = null }
		if (typeof options === "function") { callback = options; options = input ?? {} } else options = { ...input, ...options }
		const agent = this.agent = options.agent === false ? new defaults.agent.constructor() : options.agent ?? defaults.agent
		if (typeof agent.addRequest !== "function") throw new codes.ERR_INVALID_ARG_TYPE("options.agent", ["Agent-like Object", "undefined", "false"], agent)
		const expected = agent.protocol ?? defaults.agent.protocol
		this.protocol = options.protocol || defaults.agent.protocol
		if (options.path && /[^\u0021-\u00ff]/.test(String(options.path))) throw new codes.ERR_UNESCAPED_CHARACTERS("Request path")
		if (this.protocol !== expected) throw new codes.ERR_INVALID_PROTOCOL(this.protocol, expected)
		for (const k of ["hostname", "host"]) if (options[k] !== undefined && options[k] !== null && typeof options[k] !== "string") throw new codes.ERR_INVALID_ARG_TYPE("options." + k, ["string", "undefined", "null"], options[k])
		const defaultPort = options.defaultPort || agent.defaultPort, port = options.port || defaultPort || 80
		this.host = options.hostname || options.host || "localhost"
		if (options.method !== undefined && options.method !== null) validateString(options.method, "options.method")
		this.method = (options.method || "GET").toUpperCase()
		if (!/^[!#$%&'*+\-.^_`|~0-9A-Za-z]+$/.test(this.method)) throw new codes.ERR_INVALID_HTTP_TOKEN("Method", options.method)
		this.path = String(options.path || "/")
		this.res = null
		this.aborted = false
		this.reusedSocket = false
		const host = this.host.includes(":") && !this.host.startsWith("[") ? "[" + this.host + "]" : this.host
		const at = host + (+port !== defaultPort ? ":" + port : "")
		this.#url = this.protocol + "//" + host + ":" + port
		if (Array.isArray(options.headers)) {
			const list = options.headers.flat()
			for (let i = 0; i < list.length; i += 2) this.appendHeader(list[i], list[i + 1])
		} else {
			for (const k of Object.keys(options.headers ?? {})) this.setHeader(k, options.headers[k])
		}
		if (!this.hasHeader("host") && (options.setHost ?? options.setDefaultHeaders !== false)) this.setHeader("Host", at)
		if (options.auth && !this.hasHeader("authorization")) this.setHeader("Authorization", "Basic " + Buffer.from(options.auth).toString("base64"))
		if (callback) this.once("response", callback)
		if (options.timeout !== undefined) this.setTimeout(options.timeout)
		if (options.signal) {
			// not addAbortSignal: a stream whose writes are done is over to it, and here the response is still to come
			const { signal } = options, abort = () => this.destroy(new AbortError(undefined, { cause: signal.reason }))
			if (signal.aborted) process.nextTick(abort)
			else {
				signal.addEventListener("abort", abort, { once: true })
				this.once("close", () => signal.removeEventListener("abort", abort))
			}
		}
		this.socket = new Socket(this)
		this.socket.encrypted = this.protocol === "https:"
		const no = refused({ ...options, agent })
		if (no) this.#error = Object.assign(new Error(no + " isn't available in PocketOne"), { code: "ERR_FEATURE_UNAVAILABLE_ON_PLATFORM" })
		else if (!this.path.startsWith("/")) this.#error = Object.assign(new Error("a request path that is a whole URL (a proxy's) isn't available in PocketOne"), { code: "ERR_FEATURE_UNAVAILABLE_ON_PLATFORM" })
		process.nextTick(() => {
			if (this.destroyed) return
			if (this.#error) return this.destroy(this.#error)
			this.emit("socket", this.socket)
			this.socket.emit("connect")
			if (this.hasHeader("expect")) this.emit("continue")
		})
	}
	#start(body) {
		if (this.headersSent || this.#error) return
		this.headersSent = true
		const headers = this.getRawHeaderNames().flatMap((k) => [this.getHeader(k)].flat().flatMap((v) => [k, String(v)]))
		try {
			this.#call = fetchNew(this.method, this.#url + this.path, headers, body, "manual", true)
		} catch (e) {
			process.nextTick(() => this.destroy(withCode(e)))
			return
		}
		this.touch()
		send.async(this.#call).then((result) => {
			if (this.destroyed) return
			this.touch()
			const res = this.res = new IncomingMessage(this.socket, { call: this.#call, result, done: () => {
				this.#over = res.complete
				this.destroy()
			} })
			res.req = this
			if (this.listenerCount("response") === 0) res._dump()
			this.emit("response", res)
		}, (e) => this.destroy(withCode(e)))
	}
	flushHeaders() { this.#start(true) }
	end(chunk, encoding, callback) {
		if (typeof chunk === "function") { callback = chunk; chunk = undefined } else if (typeof encoding === "function") { callback = encoding; encoding = undefined }
		// a body given whole is sent with its length
		if (!this.headersSent && !this.writableLength && !this.writableEnded && chunk !== undefined && chunk !== null && !this.writableCorked) {
			if (typeof chunk !== "string" && !ArrayBuffer.isView(chunk)) throw new codes.ERR_INVALID_ARG_TYPE("chunk", ["string", "Buffer", "Uint8Array"], chunk)
			this.#whole = typeof chunk === "string" ? Buffer.from(chunk, encoding) : chunk
			chunk = undefined
		}
		return super.end(chunk, undefined, callback)
	}
	_write(chunk, encoding, callback) {
		this.#start(true)
		if (!this.#call) return callback()
		// a failure is the request's: its error comes from the response's side
		write.async(this.#call, chunk, false).then(() => { this.touch(); callback() }, () => callback())
	}
	_final(callback) {
		if (!this.headersSent) {
			this.#start(this.#whole)
			return callback()
		}
		if (!this.#call) return callback()
		write.async(this.#call, null, true).then(() => callback(), () => callback())
	}
	_destroy(error, callback) {
		clearTimeout(this.#timer)
		this.#timer = null
		if (!this.#over) {
			if (this.#call) fetchEnd(this.#call, "aborted")
			if (this.res && !this.res.complete) this.res.destroy(reset("aborted"))
			else if (!this.res) error ??= reset("socket hang up")
		}
		callback(error)
	}
	abort() {
		if (this.aborted) return
		this.aborted = true
		process.nextTick(() => this.emit("abort"))
		this.destroy()
	}
	setTimeout(ms, callback) {
		if (callback) { validateFunction(callback, "callback"); this.once("timeout", callback) }
		this.#ms = +ms || 0
		this.timeout = this.#ms
		this.touch()
		return this
	}
	// touch: something happened, so the wait for the timeout starts over
	touch() {
		clearTimeout(this.#timer)
		this.#timer = this.#ms && !this.destroyed ? setTimeout(() => {
			this.emit("timeout")
			this.socket.emit("timeout")
			this.res?.emit("timeout")
		}, this.#ms) : null
	}
	setNoDelay() {}
	setSocketKeepAlive() {}
	clearTimeout(callback) { this.setTimeout(0); if (callback) this.off("timeout", callback) }
}

const globalAgent = new Agent({ keepAlive: true, scheduling: "lifo", timeout: 5000 })

// client is a module's request and get, for its default agent
const client = (agentOf) => {
	const request = (url, options, callback) => new ClientRequest(url, options, callback, { agent: agentOf() })
	return {
		request,
		get(url, options, callback) {
			const req = request(url, options, callback)
			req.end()
			return req
		},
	}
}

module.exports = { METHODS, STATUS_CODES, validateHeaderName, validateHeaderValue, Agent, ClientRequest, IncomingMessage, OutgoingMessage, globalAgent, client }
