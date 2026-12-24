"use strict"
const { codes: { ERR_INVALID_ARG_TYPE, ERR_OUT_OF_RANGE } } = require("internal/errors")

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

module.exports = {
	validateString: typed("string"),
	validateFunction: typed("function"),
	validateObject,
	validateInteger,
}
