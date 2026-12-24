// Worker, MessageChannel and MessagePort (HTML Standard), over worker.go.
"use strict"
const { EventTarget, eventHandlers, hasListener, reportTo } = require("internal/events")
const { DOMException } = require("internal/errors")
const { MessageEvent, ErrorEvent } = require("internal/websocket")
const { pack, unpack, refuse, isWasmBuffer } = require("internal/message")
const { fileURLToPath, URL } = require("url")
const pair = native("portPair"), open = native("portOpen"), start = native("portStart"), close = native("portClose"), move = native("portMove"), sendNative = native("portSend")
const workerNew = native("workerNew"), workerEnd = native("workerEnd"), workerClose = native("workerClose"), uncaught = native("uncaught")

const own = Symbol("own")
let handleOf, moved, adopt

// send posts value over the port with handle h: what is transferred leaves this side.
function send(h, value, options) {
	const transfer = [...(Array.isArray(options) ? options : options?.transfer ?? [])]
	const ports = new Map(), buffers = []
	for (const t of transfer) {
		const port = handleOf(t)
		if (port) {
			if (port === h) throw new DOMException("Transfer list contains source port", "DataCloneError")
			if (ports.has(t)) throw new DOMException("Transfer list contains duplicate MessagePort", "DataCloneError")
			ports.set(t, port)
		} else if (t instanceof ArrayBuffer && !isWasmBuffer(t) && !t.detached && !buffers.includes(t)) buffers.push(t)
		else refuse("Value to transfer")
	}
	if (ports.size > 0 || !sendNative(h, value)) {
		const [table, refs] = pack(value, transfer, ports)
		for (const p of ports.keys()) moved(p)
		sendNative(h, table, refs)
	}
	for (const b of buffers) b.transfer(0)
}

// receiver is what a port calls with each message, for the target whose events they are.
const receiver = (target, onError) => (kind, value, refs) => {
	if (kind === 2) return onError?.(value)
	let data, ports = []
	try {
		if (kind === 1) ports = refs.slice(0, value[2]).map(adopt)
		data = kind === 0 ? value : unpack(value, refs, ports)
	} catch (e) {
		return void target.dispatchEvent(new MessageEvent("messageerror", { data: e }))
	}
	target.dispatchEvent(new MessageEvent("message", { data, ports }))
}
class MessagePort extends EventTarget {
	#h
	static {
		handleOf = (p) => (p !== null && typeof p === "object" && #h in p ? p.#h : undefined)
		moved = (p) => { move(p.#h); p.#h = null }
		adopt = (h) => {
			const p = new MessagePort(own)
			p.#h = h
			open(h, receiver(p))
			return p
		}
	}
	constructor(token) {
		if (token !== own) throw Object.assign(new TypeError("Illegal constructor"), { code: "ERR_ILLEGAL_CONSTRUCTOR" })
		super()
	}
	postMessage(value, options = undefined) {
		if (arguments.length === 0) throw new TypeError("MessagePort.postMessage: 1 argument required")
		if (this.#h) send(this.#h, value, options)
	}
	// as in Node: listening starts the port, without a call to start()
	addEventListener(type, listener, options = undefined) {
		super.addEventListener(type, listener, options)
		if (type === "message") this.start()
	}
	start() { if (this.#h) start(this.#h) }
	close() { if (this.#h) close(this.#h) }
	get [Symbol.toStringTag]() { return "MessagePort" }
}
eventHandlers(MessagePort.prototype, ["message", "messageerror"])

class MessageChannel {
	constructor() {
		const [a, b] = pair()
		for (const [name, h] of [["port1", a], ["port2", b]]) Object.defineProperty(this, name, { value: adopt(h), enumerable: true, configurable: true })
	}
	get [Symbol.toStringTag]() { return "MessageChannel" }
}

// scriptPath is the file of a worker's script: a file: URL, or a path from the hooks folder.
const scriptPath = (script) => {
	const s = String(script)
	if (/^[a-z][a-z0-9+.-]+:/i.test(s) && !/^[a-z]:[\\/]/i.test(s)) {
		if (!s.startsWith("file:")) throw new DOMException("Worker: the script must be a file of the app, not " + s.slice(0, 100), "SecurityError")
		return fileURLToPath(new URL(s))
	}
	return /^(\.{0,2}[\\/]|[a-z]:)/i.test(s) ? s : "./" + s
}

class Worker extends EventTarget {
	#h
	#port
	constructor(script, options = undefined) {
		if (arguments.length === 0) throw new TypeError("Worker: 1 argument required")
		super()
		const path = scriptPath(script), [mine, its] = pair()
		open(mine, receiver(this, (error) => this.#failed(error)))
		this.#port = mine
		start(mine)
		this.#h = workerNew(path, String(options?.name ?? ""), JSON.stringify({ env: process.env, argv: process.argv }), its)
	}
	#failed([name, message, stack]) {
		const error = new (({ EvalError, RangeError, ReferenceError, SyntaxError, TypeError, URIError })[name] ?? Error)(message)
		if (name && error.name !== name) Object.defineProperty(error, "name", { value: name, writable: true, configurable: true })
		Object.defineProperty(error, "stack", { value: stack, writable: true, configurable: true })
		const at = /\(?([^()\s]+):(\d+):(\d+)\)?/.exec(stack)
		if (!hasListener(this, "error")) return console.error("uncaught error in a worker: " + error + (stack ? "\n" + stack : ""))
		this.dispatchEvent(new ErrorEvent("error", { error, message: String(error), filename: at?.[1], lineno: Number(at?.[2] ?? 0), colno: Number(at?.[3] ?? 0) }))
	}
	postMessage(value, options = undefined) {
		if (arguments.length === 0) throw new TypeError("Worker.postMessage: 1 argument required")
		send(this.#port, value, options)
	}
	terminate() {
		close(this.#port)
		workerEnd(this.#h)
	}
	get [Symbol.toStringTag]() { return "Worker" }
}
eventHandlers(Worker.prototype, ["message", "messageerror", "error"])

// begin makes this VM's global object a worker's, and runs its script.
function begin(path, name, port) {
	// messages wait until the script listens for them, or has run: it may await something first
	const scope = new (class extends EventTarget {
		addEventListener(type, listener, options = undefined) {
			super.addEventListener(type, listener, options)
			if (type === "message") start(port)
		}
	})()
	eventHandlers(scope, ["message", "messageerror", "error"])
	reportTo(uncaught)
	open(port, receiver(scope))
	const define = (name, value) => Object.defineProperty(globalThis, name, { value, writable: true, configurable: true })
	for (const m of ["addEventListener", "removeEventListener", "dispatchEvent"]) define(m, scope[m].bind(scope))
	for (const on of ["onmessage", "onmessageerror", "onerror"]) {
		Object.defineProperty(globalThis, on, { configurable: true, enumerable: true, get: () => scope[on], set: (f) => { scope[on] = f; if (on === "onmessage") start(port) } })
	}
	define("name", name)
	define("postMessage", function postMessage(value, options = undefined) {
		if (arguments.length === 0) throw new TypeError("postMessage: 1 argument required")
		send(port, value, options)
	})
	define("close", function close() { workerClose() })
	class WorkerGlobalScope extends EventTarget { static [Symbol.hasInstance](v) { return v === globalThis } }
	class DedicatedWorkerGlobalScope extends WorkerGlobalScope {}
	define("WorkerGlobalScope", WorkerGlobalScope)
	define("DedicatedWorkerGlobalScope", DedicatedWorkerGlobalScope)
	import(path).then(() => start(port), (e) => { uncaught(e); workerClose() })
}

module.exports = { Worker, MessagePort, MessageChannel, begin }
