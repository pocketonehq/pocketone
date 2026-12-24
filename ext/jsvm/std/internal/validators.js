"use strict"
const { codes: { ERR_INVALID_ARG_TYPE, ERR_INVALID_ARG_VALUE, ERR_OUT_OF_RANGE } } = require("internal/errors")

const typed = (type) => (v, name) => {
	if (typeof v !== type) throw new ERR_INVALID_ARG_TYPE(name, type, v)
}
const validateObject = (v, name) => {
	if (v === null || typeof v !== "object" || Array.isArray(v)) throw new ERR_INVALID_ARG_TYPE(name, "Object", v)
}
const validateInteger = (v, name, min = Number.MIN_SAFE_INTEGER, max = Number.MAX_SAFE_INTEGER) => {
	if (typeof v !== "number") throw new ERR_INVALID_ARG_TYPE(name, "number", v)
	if (!Number.isInteger(v)) throw new ERR_OUT_OF_RANGE(name, "an integer", v)
	if (v < min || v > max) throw new ERR_OUT_OF_RANGE(name, ">= " + min + " && <= " + max, v)
}

const validateAbortSignal = (signal, name) => {
	if (signal !== undefined && (signal === null || typeof signal !== "object" || !("aborted" in signal))) {
		throw new ERR_INVALID_ARG_TYPE(name, "AbortSignal", signal)
	}
}
const validateOneOf = (v, name, list) => {
	if (!list.includes(v)) throw new ERR_INVALID_ARG_VALUE(name, v, "must be one of: " + list.map((x) => (typeof x === "string" ? "'" + x + "'" : String(x))).join(", "))
}

module.exports = {
	validateAbortSignal,
	validateOneOf,
	validateBoolean: typed("boolean"),
	validateUint32: (v, name) => validateInteger(v, name, 0, 4294967295),
	validateString: typed("string"),
	validateFunction: typed("function"),
	validateObject,
	validateInteger,
	// options that are numbers: false (or the default) when it isn't given
	validateFiniteNumber(v, name) {
		if (v === undefined || Number.isNaN(v)) return false
		if (Number.isFinite(v)) return true
		if (typeof v !== "number") throw new ERR_INVALID_ARG_TYPE(name, "number", v)
		throw new ERR_OUT_OF_RANGE(name, "a finite number", v)
	},
	checkRangesOrGetDefault(v, name, lower, upper, def) {
		if (!module.exports.validateFiniteNumber(v, name)) return def
		if (v < lower || v > upper) throw new ERR_OUT_OF_RANGE(name, ">= " + lower + " and <= " + upper, v)
		return v
	},
}
