"use strict"
const types = require("internal/types")
const tag = (v) => Object.prototype.toString.call(v)
const ownKeys = (v, strict) => {
	const keys = Object.keys(v)
	if (strict) for (const s of Object.getOwnPropertySymbols(v)) if (Object.prototype.propertyIsEnumerable.call(v, s)) keys.push(s)
	return keys
}

function equal(a, b, strict, seen) {
	if (a === b) return a !== 0 || !strict || Object.is(a, b)
	if (a === null || b === null || typeof a !== "object" || typeof b !== "object") {
		if (strict) return a !== a && b !== b
		if ((a !== null && typeof a === "object") || (b !== null && typeof b === "object")) return false
		return a == b || (a !== a && b !== b)
	}
	if (strict && Object.getPrototypeOf(a) !== Object.getPrototypeOf(b)) return false
	if (tag(a) !== tag(b) || Array.isArray(a) !== Array.isArray(b)) return false
	if (types.isDate(a)) {
		if (!types.isDate(b) || !Object.is(+a, +b)) return false
	} else if (types.isRegExp(a)) {
		if (!types.isRegExp(b) || a.source !== b.source || a.flags !== b.flags || a.lastIndex !== b.lastIndex) return false
	} else if (a instanceof Error) {
		if (!(b instanceof Error) || a.message !== b.message || a.name !== b.name || !equal(a.cause, b.cause, strict, seen)) return false
	} else if (types.isAnyArrayBuffer(a)) {
		if (!types.isAnyArrayBuffer(b) || !equal(new Uint8Array(a), new Uint8Array(b), strict, seen)) return false
	} else if (ArrayBuffer.isView(a)) {
		if (!ArrayBuffer.isView(b) || a.byteLength !== b.byteLength) return false
		if (types.isFloat32Array(a) || types.isFloat64Array(a)) {
			for (let i = 0; i < a.length; i++) if (strict ? !Object.is(a[i], b[i]) : a[i] !== b[i]) return false
		} else if (native("compare")(a, b) !== 0) {
			return false
		}
		return true
	} else if (types.isBoxedPrimitive(a)) {
		if (!types.isBoxedPrimitive(b) || !Object.is(a.valueOf(), b.valueOf())) return false
	}
	if (Array.isArray(a) && a.length !== b.length) return false

	// a cycle on both sides at the same place is equal
	if (seen.has(a)) return seen.get(a) === b
	seen.set(a, b)
	try {
		const keys = ownKeys(a, strict)
		if (keys.length !== ownKeys(b, strict).length) return false
		for (const k of keys) {
			if (!Object.prototype.propertyIsEnumerable.call(b, k) || !equal(a[k], b[k], strict, seen)) return false
		}
		if (types.isSet(a)) return types.isSet(b) && sameItems([...a], [...b], (x, y) => equal(x, y, strict, seen))
		if (types.isMap(a)) {
			if (!types.isMap(b)) return false
			return sameItems([...a], [...b], (x, y) => equal(x[0], y[0], strict, seen) && equal(x[1], y[1], strict, seen))
		}
		return true
	} finally {
		seen.delete(a)
	}
}

// each item of a pairs with a different one of b, in any order
function sameItems(a, b, same) {
	if (a.length !== b.length) return false
	const left = [...b]
	for (const x of a) {
		const i = left.findIndex((y) => same(x, y)) // the same place first in the usual case
		if (i < 0) return false
		left.splice(i, 1)
	}
	return true
}

module.exports = {
	isDeepEqual: (a, b) => equal(a, b, false, new Map()),
	isDeepStrictEqual: (a, b) => equal(a, b, true, new Map()),
}
