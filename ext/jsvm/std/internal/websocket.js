// WebSocket (WebSockets Standard): the client, over stdws.go.
"use strict"
const { Event, EventTarget, eventHandlers } = require("internal/events")
const { DOMException } = require("internal/errors")
const { URL } = require("internal/url")
const { Buffer } = require("buffer")
const { isAnyArrayBuffer } = require("internal/types")
const wsNew = native("wsNew"), dial = native("wsDial"), read = native("wsRead"), write = native("wsWrite"), close = native("wsClose"), toBuffer = native("toBuffer")

class MessageEvent extends Event {
	#o
	constructor(type, init = {}) {
		super(type, init)
		const { data = null, origin = "", lastEventId = "", source = null, ports = [] } = init ?? {}
		this.#o = { data, origin: String(origin), lastEventId: String(lastEventId), source, ports: Object.freeze([...ports]) }
	}
	get data() { return this.#o.data }
	get origin() { return this.#o.origin }
	get lastEventId() { return this.#o.lastEventId }
	get source() { return this.#o.source }
	get ports() { return this.#o.ports }
	get [Symbol.toStringTag]() { return "MessageEvent" }
}
class CloseEvent extends Event {
	#o
	constructor(type, init = {}) {
		super(type, init)
		this.#o = { wasClean: !!init?.wasClean, code: init?.code ?? 0, reason: String(init?.reason ?? "") }
	}
	get wasClean() { return this.#o.wasClean }
	get code() { return this.#o.code }
	get reason() { return this.#o.reason }
	get [Symbol.toStringTag]() { return "CloseEvent" }
}
class ErrorEvent extends Event {
	#o
	constructor(type, init = {}) {
		super(type, init)
		this.#o = { message: String(init?.message ?? ""), filename: String(init?.filename ?? ""), lineno: init?.lineno ?? 0, colno: init?.colno ?? 0, error: init?.error }
	}
	get message() { return this.#o.message }
	get filename() { return this.#o.filename }
	get lineno() { return this.#o.lineno }
	get colno() { return this.#o.colno }
	get error() { return this.#o.error }
	get [Symbol.toStringTag]() { return "ErrorEvent" }
}

class WebSocket extends EventTarget {
	#handle
	#url
	#protocol = ""
	#state = 0
	#binary = "blob"
	#buffered = 0
	#sending = Promise.resolve()
	#asked // the close the app asked for
	constructor(url, protocols = []) {
		super()
		let u
		try { u = new URL(String(url)) } catch { throw new DOMException("Invalid URL", "SyntaxError") }
		if (u.protocol === "http:") u.protocol = "ws:"
		if (u.protocol === "https:") u.protocol = "wss:"
		if (u.protocol !== "ws:" && u.protocol !== "wss:") throw new DOMException("Expected a ws: or wss: protocol, got " + u.protocol, "SyntaxError")
		if (u.hash) throw new DOMException("Got fragment", "SyntaxError")
		let headers = []
		if (protocols !== null && typeof protocols === "object" && !Array.isArray(protocols)) {
			headers = [...new Headers(protocols.headers)].flat()
			protocols = protocols.protocols ?? []
		}
		protocols = [].concat(protocols).map(String)
		if (new Set(protocols.map((p) => p.toLowerCase())).size !== protocols.length || !protocols.every((p) => /^[!#$%&'*+\-.^_`|~0-9A-Za-z]+$/.test(p))) throw new DOMException("Invalid Sec-WebSocket-Protocol value", "SyntaxError")
		this.#url = u.href
		this.#handle = wsNew()
		this.#run(protocols, headers)
	}
	async #run(protocols, headers) {
		const h = this.#handle
		try {
			this.#protocol = await dial.async(h, this.#url, protocols, headers)
		} catch (e) {
			return this.#over({ code: 1006, clean: false, reason: "" }, e)
		}
		if (this.#state === 0) {
			this.#state = 1
			this.#deliver(new Event("open"))
		}
		for (;;) {
			const m = await read.async(h)
			if (m.closed) {
				const failed = !m.clean && this.#asked === undefined
				return this.#over(m.clean || !this.#asked ? m : { ...this.#asked, clean: true }, failed ? new Error(m.reason) : undefined)
			}
			if (this.#state !== 1) continue
			const b = toBuffer(m.data)
			this.#deliver(new MessageEvent("message", { data: m.text ? Buffer.from(b).toString() : this.#binary === "blob" ? new Blob([b]) : b, origin: new URL(this.#url).origin }))
		}
	}
	// a job of its own: a listener stopped by the time limit takes its own event with it, not the loop that reads the next
	#deliver(event) { queueMicrotask(() => this.dispatchEvent(event)) }
	#over({ code, reason, clean }, error) {
		this.#state = 3
		if (error) this.dispatchEvent(new ErrorEvent("error", { error, message: error.message }))
		this.dispatchEvent(new CloseEvent("close", { code, reason: clean ? reason : "", wasClean: clean }))
	}
	get url() { return this.#url }
	get protocol() { return this.#protocol }
	get extensions() { return "" }
	get readyState() { return this.#state }
	get bufferedAmount() { return this.#buffered }
	get binaryType() { return this.#binary }
	set binaryType(type) { if (type === "blob" || type === "arraybuffer") this.#binary = type }
	send(data) {
		if (arguments.length === 0) throw new TypeError("WebSocket.send: 1 argument required")
		if (this.#state === 0) throw new DOMException("Sent before connected.", "InvalidStateError")
		if (this.#state !== 1) return
		let text = false, bytes = data
		if (ArrayBuffer.isView(data)) bytes = data.buffer.slice(data.byteOffset, data.byteOffset + data.byteLength)
		else if (isAnyArrayBuffer(data)) bytes = data.slice(0)
		else if (!(typeof data === "object" && data?.[Symbol.toStringTag] === "Blob")) {
			text = true
			bytes = Buffer.from(String(data).toWellFormed())
		}
		const size = bytes.size ?? bytes.byteLength
		this.#buffered += size
		this.#sending = this.#sending.then(async () => {
			await write.async(this.#handle, text, bytes.arrayBuffer ? await bytes.arrayBuffer() : bytes)
			this.#buffered -= size
		}).catch(() => {}) // the reading side sees the connection's end
	}
	close(code = undefined, reason = undefined) {
		if (code !== undefined && (code = Number(code)) !== 1000 && !(code >= 3000 && code <= 4999)) throw new DOMException("invalid code", "InvalidAccessError")
		reason = reason === undefined ? "" : String(reason)
		if (Buffer.byteLength(reason) > 123) throw new DOMException("Reason must be less than 123 bytes", "SyntaxError")
		if (this.#state >= 2) return
		const opened = this.#state === 1
		this.#state = 2
		if (opened) this.#asked = { code: code ?? 1005, reason }
		this.#sending.then(() => close.async(this.#handle, code ?? 1005, reason)).catch(() => {})
	}
	get [Symbol.toStringTag]() { return "WebSocket" }
}
eventHandlers(WebSocket.prototype, ["open", "message", "error", "close"])
for (const [k, value] of Object.entries({ CONNECTING: 0, OPEN: 1, CLOSING: 2, CLOSED: 3 })) for (const o of [WebSocket, WebSocket.prototype]) Object.defineProperty(o, k, { value, enumerable: true })

module.exports = { WebSocket, MessageEvent, CloseEvent, ErrorEvent }
