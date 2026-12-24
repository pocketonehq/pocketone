// Errors with Node's codes, and DOMException.
"use strict"

const codeNumbers = {
	IndexSizeError: 1, HierarchyRequestError: 3, WrongDocumentError: 4, InvalidCharacterError: 5,
	NoModificationAllowedError: 7, NotFoundError: 8, NotSupportedError: 9, InUseAttributeError: 10,
	InvalidStateError: 11, SyntaxError: 12, InvalidModificationError: 13, NamespaceError: 14, InvalidAccessError: 15,
	TypeMismatchError: 17, SecurityError: 18, NetworkError: 19, AbortError: 20, URLMismatchError: 21,
	QuotaExceededError: 22, TimeoutError: 23, InvalidNodeTypeError: 24, DataCloneError: 25,
}

class DOMException extends Error {
	#name
	constructor(message = "", options = "Error") {
		super(String(message))
		// own only while Error sets them: the message stays, the name is the getter's
		if (options !== null && typeof options === "object") {
			this.#name = options.name === undefined ? "Error" : String(options.name)
			if ("cause" in options) {
				Object.defineProperty(this, "cause", { value: options.cause, writable: true, configurable: true })
			}
		} else {
			this.#name = String(options)
		}
	}
	get name() { return this.#name }
	get code() { return Object.hasOwn(codeNumbers, this.#name) ? codeNumbers[this.#name] : 0 }
	get [Symbol.toStringTag]() { return "DOMException" }
}
for (const [name, value] of Object.entries(codeNumbers)) {
	const key = name.replace(/Error$/, "").replace(/URLM/, "UrlM").replace(/([a-z])([A-Z])/g, "$1_$2").toUpperCase() + "_ERR"
	for (const o of [DOMException, DOMException.prototype]) Object.defineProperty(o, key, { value, enumerable: true })
}

const describe = (v) => {
	if (v === null || v === undefined) return "Received " + v
	if (typeof v === "function") return "Received function " + v.name
	if (typeof v === "object") return v.constructor?.name ? "Received an instance of " + v.constructor.name : "Received an object"
	let s = typeof v === "string" ? JSON.stringify(v).replace(/^"|"$/g, "'") : String(v)
	if (s.length > 28) s = s.slice(0, 25) + "..."
	return "Received type " + typeof v + " (" + s + ")"
}

const types = ["string", "number", "boolean", "function", "bigint", "symbol", "undefined"]
const expectation = (expected) => {
	const list = [].concat(expected)
	const or = (l) => (l.length > 2 ? l.slice(0, -1).join(", ") + ", or " + l.at(-1) : l.join(" or "))
	const kinds = list.filter((e) => types.includes(e.toLowerCase())).map((e) => e.toLowerCase())
	const classes = list.filter((e) => !types.includes(e.toLowerCase()))
	return [kinds.length ? "of type " + or(kinds) : "", classes.length ? "an instance of " + or(classes) : ""].filter(Boolean).join(" or ")
}

const messages = {
	ERR_INVALID_ARG_TYPE: [TypeError, (name, expected, actual) =>
		"The " + (name.includes(".") ? 'property "' + name + '"' : name.endsWith(" argument") ? name : '"' + name + '" argument') +
		" must be " + expectation(expected) + ". " + describe(actual)],
	ERR_INVALID_ARG_VALUE: [TypeError, (name, value, reason = "is invalid") =>
		"The " + (name.includes(".") ? "property" : "argument") + " '" + name + "' " + reason + ". Received " + require("internal/inspect").inspect(value)],
	ERR_INVALID_URL: [TypeError, () => "Invalid URL"],
	ERR_INVALID_URI: [URIError, () => "URI malformed"],
	ERR_INVALID_URL_SCHEME: [TypeError, (s) => "The URL must be of scheme " + s],
	ERR_INVALID_FILE_URL_PATH: [TypeError, (s) => "File URL path " + s],
	ERR_INVALID_FILE_URL_HOST: [TypeError, (s) => "File URL host must be \"localhost\" or empty on " + s],
	ERR_OUT_OF_RANGE: [RangeError, (name, range, v) =>
		'The value of "' + name + '" is out of range. It must be ' + range + ". Received " + String(v)],
	ERR_BUFFER_OUT_OF_BOUNDS: [RangeError, () => "Attempt to access memory outside buffer bounds"],
	ERR_INVALID_BUFFER_SIZE: [RangeError, (s) => "Buffer size must be a multiple of " + s],
	ERR_UNKNOWN_ENCODING: [TypeError, (e) => "Unknown encoding: " + e],
	ERR_CRYPTO_TIMING_SAFE_EQUAL_LENGTH: [RangeError, () => "Input buffers must have the same byte length"],
	ERR_CRYPTO_INVALID_DIGEST: [TypeError, (name) => "Invalid digest: " + name],
	ERR_CRYPTO_INVALID_KEYLEN: [RangeError, () => "Invalid key length"],
	ERR_CRYPTO_INVALID_SCRYPT_PARAMS: [RangeError, (why) => "Invalid scrypt params" + (why ? ": " + why : "")],
	ERR_INCOMPATIBLE_OPTION_PAIR: [TypeError, (a, b) => `Option "${a}" cannot be used in combination with option "${b}"`],
	ERR_CRYPTO_HASH_FINALIZED: [Error, () => "Digest already called"],
	ERR_FEATURE_UNAVAILABLE_ON_PLATFORM: [Error, (what) => what + " isn't available in PocketOne"],
}

const codes = {}
for (const [code, [Base, message]] of Object.entries(messages)) {
	codes[code] = class extends Base {
		constructor(...args) {
			super(message(...args))
			this.code = code
			if (code === "ERR_INVALID_URL") {
				this.input = args[0]
				if (args[1] !== undefined) this.base = args[1]
			}
		}
		toString() { return this.name + " [" + code + "]: " + this.message }
	}
	Object.defineProperty(codes[code], "name", { value: Base.name })
}

module.exports = { DOMException, codes }
