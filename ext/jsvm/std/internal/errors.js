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
	ERR_HTTP_HEADERS_SENT: [Error, (what) => "Cannot " + what + " headers after they are sent to the client"],
	ERR_HTTP_INVALID_HEADER_VALUE: [TypeError, (value, name) => 'Invalid value "' + value + '" for header "' + name + '"'],
	ERR_INVALID_CHAR: [TypeError, (what, name) => "Invalid character in " + what + (name === undefined ? "" : ' ["' + name + '"]')],
	ERR_INVALID_HTTP_TOKEN: [TypeError, (what, value) => what + ' must be a valid HTTP token ["' + value + '"]'],
	ERR_INVALID_PROTOCOL: [TypeError, (got, want) => 'Protocol "' + got + '" not supported. Expected "' + want + '"'],
	ERR_UNESCAPED_CHARACTERS: [TypeError, (what) => what + " contains unescaped characters"],
	ERR_INVALID_URI: [URIError, () => "URI malformed"],
	ERR_INVALID_URL_SCHEME: [TypeError, (s) => "The URL must be of scheme " + s],
	ERR_INVALID_FILE_URL_PATH: [TypeError, (s) => "File URL path " + s],
	ERR_INVALID_FILE_URL_HOST: [TypeError, (s) => "File URL host must be \"localhost\" or empty on " + s],
	ERR_OUT_OF_RANGE: [RangeError, (name, range, v) =>
		'The value of "' + name + '" is out of range. It must be ' + range + ". Received " + String(v)],
	ERR_BUFFER_OUT_OF_BOUNDS: [RangeError, () => "Attempt to access memory outside buffer bounds"],
	ERR_INVALID_BUFFER_SIZE: [RangeError, (s) => "Buffer size must be a multiple of " + s],
	ERR_WASI_ALREADY_STARTED: [Error, () => "WASI instance has already started"],
	ERR_UNKNOWN_ENCODING: [TypeError, (e) => "Unknown encoding: " + e],
	ERR_CRYPTO_TIMING_SAFE_EQUAL_LENGTH: [RangeError, () => "Input buffers must have the same byte length"],
	ERR_CRYPTO_INVALID_DIGEST: [TypeError, (name) => "Invalid digest: " + name],
	ERR_CRYPTO_INVALID_KEYLEN: [RangeError, () => "Invalid key length"],
	ERR_CRYPTO_INVALID_SCRYPT_PARAMS: [RangeError, (why) => "Invalid scrypt params" + (why ? ": " + why : "")],
	ERR_INCOMPATIBLE_OPTION_PAIR: [TypeError, (a, b) => `Option "${a}" cannot be used in combination with option "${b}"`],
	ERR_CRYPTO_HASH_FINALIZED: [Error, () => "Digest already called"],
	ERR_ILLEGAL_CONSTRUCTOR: [TypeError, () => "Illegal constructor"],
	ERR_INVALID_RETURN_VALUE: [TypeError, (expected, name, value) =>
		"Expected " + expected + ' to be returned from the "' + name + '" function but got ' + (value?.constructor?.name ? "an instance of " + value.constructor.name : "type " + typeof value) + "."],
	ERR_INVALID_STATE: [Error, (why) => "Invalid state: " + why],
	ERR_INVALID_THIS: [TypeError, (type) => 'Value of "this" must be of type ' + type],
	ERR_METHOD_NOT_IMPLEMENTED: [Error, (name) => "The " + name + " method is not implemented"],
	ERR_MISSING_ARGS: [TypeError, (...names) => {
		const n = names.map((x) => (Array.isArray(x) ? x.map((y) => '"' + y + '"').join(" or ") : '"' + x + '"'))
		return "The " + (n.length > 2 ? n.slice(0, -1).join(", ") + ", and " + n.at(-1) : n.join(" and ")) + " argument" + (n.length > 1 ? "s" : "") + " must be specified"
	}],
	ERR_MULTIPLE_CALLBACK: [Error, () => "Callback called multiple times"],
	ERR_STREAM_ALREADY_FINISHED: [Error, (name) => "Cannot call " + name + " after a stream was finished"],
	ERR_STREAM_CANNOT_PIPE: [Error, () => "Cannot pipe, not readable"],
	ERR_STREAM_DESTROYED: [Error, (name) => "Cannot call " + name + " after a stream was destroyed"],
	ERR_STREAM_NULL_VALUES: [TypeError, () => "May not write null values to stream"],
	ERR_STREAM_PREMATURE_CLOSE: [Error, () => "Premature close"],
	ERR_STREAM_PUSH_AFTER_EOF: [Error, () => "stream.push() after EOF"],
	ERR_STREAM_UNABLE_TO_PIPE: [Error, () => "Cannot pipe to a closed or destroyed stream"],
	ERR_STREAM_UNSHIFT_AFTER_END_EVENT: [Error, () => "stream.unshift() after end event"],
	ERR_STREAM_WRITE_AFTER_END: [Error, () => "write after end"],
	ERR_BROTLI_INVALID_PARAM: [RangeError, (p) => p + " is not a valid Brotli parameter"],
	ERR_BUFFER_TOO_LARGE: [RangeError, (n) => "Cannot create a Buffer larger than " + n + " bytes"],
	ERR_TRAILING_JUNK_AFTER_STREAM_END: [TypeError, () => "Trailing junk found after the end of the compressed stream"],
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

class AbortError extends Error {
	constructor(message = "The operation was aborted", options = undefined) {
		super(message, options)
		this.name = "AbortError"
		this.code = "ABORT_ERR"
	}
}

function aggregateTwoErrors(inner, outer) {
	if (!inner || !outer || inner === outer) return inner || outer
	if (Array.isArray(outer.errors)) {
		outer.errors.push(inner)
		return outer
	}
	return Object.assign(new AggregateError([outer, inner], outer.message), { code: outer.code })
}

module.exports = { DOMException, AbortError, aggregateTwoErrors, codes }
