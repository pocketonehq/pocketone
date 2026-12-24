"use strict"
const { inspect, format, formatWithOptions, colors } = require("internal/inspect")
const { isDeepStrictEqual } = require("internal/compare")
const { TextEncoder, TextDecoder } = require("internal/encoding")
const { callbackLast } = require("internal/util")
const { validateFunction, validateString } = require("internal/validators")
const { codes: { ERR_INVALID_ARG_TYPE, ERR_INVALID_ARG_VALUE } } = require("internal/errors")
const types = require("internal/types")
const promisified = Symbol.for("nodejs.util.promisify.custom")

function promisify(original) {
	validateFunction(original, "original")
	const own = original[promisified]
	if (own) {
		validateFunction(own, "util.promisify.custom")
		return Object.defineProperty(own, promisified, { value: own, configurable: true })
	}
	const f = function (...args) {
		return new Promise((resolve, reject) => {
			original.call(this, ...args, (err, ...values) => (err ? reject(err) : resolve(values[0])))
		})
	}
	Object.setPrototypeOf(f, Object.getPrototypeOf(original))
	Object.defineProperty(f, promisified, { value: f, configurable: true })
	return Object.defineProperties(f, Object.getOwnPropertyDescriptors(original))
}

function callbackify(original) {
	validateFunction(original, "original")
	const f = function (...args) {
		const callback = args.pop()
		validateFunction(callback, "last argument")
		callbackLast(original.apply(this, args).catch((e) => {
			throw e || Object.assign(new Error("Promise was rejected with a falsy value"), { reason: e, code: "ERR_FALSY_VALUE_REJECTION" })
		}), callback.bind(this))
	}
	Object.defineProperty(f, "name", { value: original.name + "Callbackified" })
	return f
}

function inherits(ctor, parent) {
	validateFunction(ctor, "ctor")
	validateFunction(parent, "superCtor")
	if (parent.prototype === undefined) throw new ERR_INVALID_ARG_TYPE("superCtor.prototype", "Object", parent.prototype)
	Object.defineProperty(ctor, "super_", { value: parent, writable: true, configurable: true })
	Object.setPrototypeOf(ctor.prototype, parent.prototype)
}

const warned = new Set()
function deprecate(f, message, code) {
	let done = false
	const w = function (...args) {
		if (!done) {
			done = true
			if (!code || !warned.has(code)) process.emitWarning(message, "DeprecationWarning", code)
			if (code) warned.add(code)
		}
		return new.target ? Reflect.construct(f, args, new.target) : f.apply(this, args)
	}
	Object.setPrototypeOf(w, f)
	if (f.prototype) w.prototype = f.prototype
	return w
}

function debuglog(set, callback) {
	set = String(set).toUpperCase()
	const on = String(process.env.NODE_DEBUG ?? "").toUpperCase().split(",").some((p) => p && new RegExp("^" + p.trim().replace(/[|\\{}()[\]^$+?.]/g, "\\$&").replaceAll("*", ".*") + "$").test(set))
	const log = (...args) => { if (on) console.error(set + ": " + format(...args)) }
	log.enabled = on
	callback?.(log)
	return log
}

const ansi = /[\u001B\u009B][[\]()#;?]*(?:(?:(?:(?:;[-a-zA-Z\d/#&.:=?%@~_]+)*|[a-zA-Z\d]+(?:;[-a-zA-Z\d/#&.:=?%@~_]*)*)?(?:\u0007|\u001B\u005C|\u009C))|(?:(?:\d{1,4}(?:;\d{0,4})*)?[\dA-PR-TZcf-ntqry=><~]))/g

module.exports = {
	inspect, format, formatWithOptions, isDeepStrictEqual, types, TextEncoder, TextDecoder,
	promisify, callbackify, inherits, deprecate, debuglog, debug: debuglog,
	stripVTControlCharacters(s) { validateString(s, "str"); return s.replace(ansi, "") },
	toUSVString: (s) => String(s).toWellFormed(),
	// styled only when asked to: the app's log isn't a terminal
	styleText(style, s, options = undefined) {
		for (const name of [].concat(style).reverse()) {
			if (!colors[name]) throw new ERR_INVALID_ARG_VALUE("format", name)
			if (options?.validateStream !== false) continue
			s = "\x1b[" + colors[name][0] + "m" + s + "\x1b[" + colors[name][1] + "m"
		}
		return s
	},
	aborted(signal, resource) {
		if (signal?.aborted) return Promise.resolve()
		return new Promise((resolve) => signal.addEventListener("abort", resolve, { once: true }))
	},
	transferableAbortSignal: (signal) => signal,
	transferableAbortController: () => new (require("internal/abort").AbortController)(),
	// deprecated in Node, still used by packages
	_extend: (a, b) => (b !== null && typeof b === "object" ? Object.assign(a, b) : a),
	isArray: Array.isArray,
	isBoolean: (v) => typeof v === "boolean",
	isNull: (v) => v === null,
	isNullOrUndefined: (v) => v === null || v === undefined,
	isNumber: (v) => typeof v === "number",
	isString: (v) => typeof v === "string",
	isSymbol: (v) => typeof v === "symbol",
	isUndefined: (v) => v === undefined,
	isRegExp: types.isRegExp,
	isObject: (v) => v !== null && typeof v === "object",
	isDate: types.isDate,
	isError: (v) => v instanceof Error,
	isFunction: (v) => typeof v === "function",
	isPrimitive: (v) => v === null || (typeof v !== "object" && typeof v !== "function"),
}
promisify.custom = promisified
