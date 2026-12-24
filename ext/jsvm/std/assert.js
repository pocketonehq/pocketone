"use strict"
const { inspect } = require("internal/inspect")
const { isDeepEqual, isDeepStrictEqual } = require("internal/compare")

const titles = {
	strictEqual: "Expected values to be strictly equal:", deepStrictEqual: "Expected values to be strictly deep-equal:",
	deepEqual: "Expected values to be loosely deep-equal:", notStrictEqual: 'Expected "actual" to be strictly unequal to:',
	notDeepStrictEqual: 'Expected "actual" not to be strictly deep-equal to:', notDeepEqual: 'Expected "actual" not to be loosely deep-equal to:',
}
class AssertionError extends Error {
	constructor(options) {
		const { message, actual, expected, operator } = options
		let m = message
		if (m === undefined) {
			const a = inspect(actual), b = inspect(expected)
			if (operator?.startsWith("not") && titles[operator]) m = titles[operator] + "\n\n" + b
			else if (titles[operator]) m = titles[operator] + "\n\n" + a + " !== " + b
			else m = a + " " + operator + " " + b
		}
		super(String(m))
		this.generatedMessage = message === undefined
		this.code = "ERR_ASSERTION"
		this.actual = actual
		this.expected = expected
		this.operator = operator
	}
	get name() { return "AssertionError" }
	toString() { return "AssertionError [ERR_ASSERTION]: " + this.message }
}

const fail = (message, fields) => {
	if (message instanceof Error) throw message
	throw new AssertionError({ message, ...fields })
}
const test = (operator, holds) => ({
	[operator](actual, expected, message) {
		if (!holds(actual, expected)) fail(message, { actual, expected, operator })
	},
})[operator]

const ok = (value, message) => {
	if (value) return
	fail(message ?? "The expression evaluated to a falsy value", { actual: value, expected: true, operator: "==" })
}
function assert(value, message) { ok(value, message) }

// matches reports whether what was thrown is what the caller expected: a class, a RegExp, an object, or a check.
function matches(e, expected, message, operator) {
	if (expected === undefined) return
	if (typeof expected === "function") {
		if (expected.prototype !== undefined && e instanceof expected) return
		if (Error.isPrototypeOf(expected) || expected === Error) throw e
		if (expected.call({}, e) === true) return
		fail(message ?? "The validation function is expected to return \"true\"", { actual: e, expected, operator })
	}
	if (expected instanceof RegExp) {
		if (expected.test(String(e))) return
		fail(message ?? "The input did not match the regular expression " + inspect(expected) + ". Input:\n\n" + inspect(String(e)), { actual: e, expected, operator })
	}
	const keys = Object.keys(expected)
	if (expected instanceof Error) keys.push("name", "message")
	for (const k of keys) {
		const same = typeof e?.[k] === "string" && expected[k] instanceof RegExp ? expected[k].test(e[k]) : isDeepStrictEqual(e?.[k], expected[k])
		if (!same) fail(message, { actual: e, expected, operator })
	}
}
const split = (expected, message) => (typeof expected === "string" ? [undefined, expected] : [expected, message])
const missing = (operator, message) => fail("Missing expected " + (operator === "rejects" ? "rejection" : "exception") + (message ? ": " + message : "."), { operator })
const unwanted = (e, operator, message) => fail("Got unwanted " + (operator === "doesNotReject" ? "rejection" : "exception") + (message ? ": " + message : ".") + '\nActual message: "' + (e?.message ?? e) + '"', { actual: e, operator })
const promiseOf = async (p) => (typeof p === "function" ? p() : p)

Object.assign(assert, {
	AssertionError, ok,
	equal: test("==", (a, b) => a == b || (a !== a && b !== b)),
	notEqual: test("!=", (a, b) => !(a == b || (a !== a && b !== b))),
	strictEqual: test("strictEqual", Object.is),
	notStrictEqual: test("notStrictEqual", (a, b) => !Object.is(a, b)),
	deepEqual: test("deepEqual", isDeepEqual),
	notDeepEqual: test("notDeepEqual", (a, b) => !isDeepEqual(a, b)),
	deepStrictEqual: test("deepStrictEqual", isDeepStrictEqual),
	notDeepStrictEqual: test("notDeepStrictEqual", (a, b) => !isDeepStrictEqual(a, b)),
	fail(message = "Failed") { fail(message, { operator: "fail" }) },
	ifError(e) { if (e !== null && e !== undefined) fail("ifError got unwanted exception: " + (e.message ?? inspect(e)), { actual: e, expected: null, operator: "ifError" }) },
	match(s, re, message) { if (typeof s !== "string" || !re.test(s)) fail(message ?? "The input did not match the regular expression " + inspect(re) + ". Input:\n\n" + inspect(s), { actual: s, expected: re, operator: "match" }) },
	doesNotMatch(s, re, message) { if (typeof s === "string" && re.test(s)) fail(message ?? "The input was expected to not match the regular expression " + inspect(re) + ". Input:\n\n" + inspect(s), { actual: s, expected: re, operator: "doesNotMatch" }) },
	throws(f, expected, message) {
		;[expected, message] = split(expected, message)
		try { f() } catch (x) { return matches(x, expected, message, "throws") }
		missing("throws", message)
	},
	doesNotThrow(f, expected, message) {
		;[expected, message] = split(expected, message)
		try { f() } catch (e) { unwanted(e, "doesNotThrow", message) }
	},
	async rejects(p, expected, message) {
		;[expected, message] = split(expected, message)
		try { await promiseOf(p) } catch (e) { return matches(e, expected, message, "rejects") }
		missing("rejects", message)
	},
	async doesNotReject(p, expected, message) {
		;[expected, message] = split(expected, message)
		try { await promiseOf(p) } catch (e) { unwanted(e, "doesNotReject", message) }
	},
})
assert.strict = Object.assign((value, message) => ok(value, message), assert, {
	equal: assert.strictEqual, notEqual: assert.notStrictEqual, deepEqual: assert.deepStrictEqual, notDeepEqual: assert.notDeepStrictEqual,
})
assert.strict.strict = assert.strict
module.exports = assert
