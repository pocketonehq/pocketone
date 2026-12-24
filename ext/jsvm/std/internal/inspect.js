// util.inspect and util.format, laid out as Node lays them out.
"use strict"
const types = require("internal/types")
const goKind = native("goKind")
const custom = Symbol.for("nodejs.util.inspect.custom")
const identifier = /^[A-Za-z_][A-Za-z_0-9]*$/

const defaults = {
	showHidden: false, depth: 2, colors: false, customInspect: true, showProxy: false, maxArrayLength: 100, maxStringLength: 10000,
	breakLength: 80, compact: 3, sorted: false, getters: false, numericSeparator: false,
}
const styles = { special: "cyan", number: "yellow", bigint: "yellow", boolean: "yellow", undefined: "grey", null: "bold", string: "green", symbol: "green", date: "magenta", regexp: "red", module: "underline" }
const colors = {
	__proto__: null, reset: [0, 0], bold: [1, 22], dim: [2, 22], italic: [3, 23], underline: [4, 24], inverse: [7, 27], strikethrough: [9, 29],
	black: [30, 39], red: [31, 39], green: [32, 39], yellow: [33, 39], blue: [34, 39], magenta: [35, 39], cyan: [36, 39], white: [37, 39], gray: [90, 39], grey: [90, 39],
	bgBlack: [40, 49], bgRed: [41, 49], bgGreen: [42, 49], bgYellow: [43, 49], bgBlue: [44, 49], bgMagenta: [45, 49], bgCyan: [46, 49], bgWhite: [47, 49],
}
const paint = (s, style) => {
	const c = colors[styles[style]]
	return c ? "\x1b[" + c[0] + "m" + s + "\x1b[" + c[1] + "m" : s
}
// columns a string takes on screen: East Asian and emoji characters take two
const wide = /[\u1100-\u115f\u2e80-\ua4cf\uac00-\ud7a3\uf900-\ufaff\ufe30-\ufe6f\uff00-\uff60\uffe0-\uffe6\u{1f300}-\u{1faff}\u{20000}-\u{3fffd}]/gu
const width = (s) => {
	s = s.replace(/\x1b\[\d+m/g, "")
	return /^[\x20-\x7e]*$/.test(s) ? s.length : [...s].length + (s.match(wide)?.length ?? 0)
}

function inspect(value, opts = undefined) {
	const ctx = { ...defaults, seen: [], circular: null, indentation: 0, level: 0 }
	if (typeof opts === "boolean") {
		ctx.showHidden = opts
		if (arguments[2] !== undefined) ctx.depth = arguments[2]
		if (arguments[3] !== undefined) ctx.colors = arguments[3]
	} else if (opts) {
		for (const k of Object.keys(opts)) if (Object.hasOwn(defaults, k)) ctx[k] = opts[k]
	}
	ctx.maxArrayLength ??= Infinity
	ctx.maxStringLength ??= Infinity
	ctx.depth ??= Infinity
	ctx.stylize = ctx.colors ? paint : (s) => s
	return format(ctx, value, 0)
}

const quote = (s) => {
	const q = !s.includes("'") ? "'" : !s.includes('"') ? '"' : !s.includes("`") && !s.includes("${") ? "`" : "'"
	const out = s.replace(/[\x00-\x1f\x7f-\x9f\\]|[\ud800-\udbff](?![\udc00-\udfff])|(?<![\ud800-\udbff])[\udc00-\udfff]/g, (c) => {
		const named = { "\b": "\\b", "\t": "\\t", "\n": "\\n", "\f": "\\f", "\r": "\\r", "\\": "\\\\" }[c]
		const n = c.charCodeAt(0)
		return named ?? (n < 256 ? "\\x" + n.toString(16).toUpperCase().padStart(2, "0") : "\\u" + n.toString(16).toUpperCase())
	})
	return q + (q === "'" ? out.replaceAll("'", "\\'") : out) + q
}

function primitive(ctx, v, boxed = false) {
	switch (typeof v) {
		case "string": {
			let more = ""
			if (v.length > ctx.maxStringLength) {
				const n = v.length - ctx.maxStringLength
				v = v.slice(0, ctx.maxStringLength)
				more = "... " + n + " more character" + (n > 1 ? "s" : "")
			}
			if (!boxed && v.length > 16 && v.length > ctx.breakLength - ctx.indentation - 4) {
				return v.split(/(?<=\n)/).map((l) => ctx.stylize(quote(l), "string")).join(" +\n" + " ".repeat(ctx.indentation + 2)) + more
			}
			return ctx.stylize(quote(v), "string") + more
		}
		case "number": return ctx.stylize(Object.is(v, -0) ? "-0" : String(v), "number")
		case "bigint": return ctx.stylize(v + "n", "bigint")
		case "boolean": return ctx.stylize(String(v), "boolean")
		case "undefined": return ctx.stylize("undefined", "undefined")
	}
	return ctx.stylize(v.toString(), "symbol")
}

function format(ctx, v, depth) {
	if (v === null) return ctx.stylize("null", "null")
	if (typeof v !== "object" && typeof v !== "function") return primitive(ctx, v)
	const kind = goKind(v)
	if (ctx.customInspect && !kind) {
		const f = v[custom]
		if (typeof f === "function" && f !== inspect && !(v.constructor && v.constructor.prototype === v)) {
			const options = { ...ctx, depth: ctx.depth - depth }
			delete options.seen
			const r = f.call(v, options.depth, options, inspect)
			if (r !== v) return typeof r === "object" ? format(ctx, r, depth) : String(r).replaceAll("\n", "\n" + " ".repeat(ctx.indentation))
		}
	}
	if (ctx.seen.includes(v)) {
		ctx.circular ??= new Map()
		if (!ctx.circular.has(v)) ctx.circular.set(v, ctx.circular.size + 1)
		return ctx.stylize("[Circular *" + ctx.circular.get(v) + "]", "special")
	}
	return raw(ctx, v, depth, kind)
}

const nameOf = (v) => {
	for (let o = v; o; o = Object.getPrototypeOf(o)) {
		const d = Object.getOwnPropertyDescriptor(o, "constructor")
		if (d && typeof d.value === "function" && d.value.name !== "" && v instanceof d.value) return d.value.name
	}
	return null
}
const prefix = (name, tag, fallback, size = "") => {
	const t = tag !== "" && name !== tag ? "[" + tag + "] " : ""
	return name === null ? "[" + fallback + size + ": null prototype] " + t : name + size + " " + t
}
const functionBase = (v, name) => {
	const src = Function.prototype.toString.call(v)
	if (src.startsWith("class") && src.endsWith("}")) {
		const parent = Object.getPrototypeOf(v)?.name
		return "[class " + (v.name || "(anonymous)") + (parent ? " extends " + parent : "") + "]"
	}
	const type = name && /Function$/.test(name) ? name : "Function"
	return "[" + type + (v.name === "" ? " (anonymous)" : ": " + v.name) + "]"
}
const errorBase = (ctx, e, keys) => {
	const name = e.name !== undefined && e.name !== null ? String(e.name) : "Error"
	let s = e.message ? name + ": " + e.message : name
	const code = e.code
	if (typeof code === "string" && /^ERR_/.test(code)) s = s.replace(name, name + " [" + code + "]")
	const stack = typeof e.stack === "string" ? e.stack.trimEnd() : ""
	for (const k of ["name", "message", "stack"]) {
		const i = keys.indexOf(k)
		if (i >= 0) keys.splice(i, 1)
	}
	if (Object.hasOwn(e, "cause") && !keys.includes("cause")) keys.push("cause")
	if (Array.isArray(e.errors) && Object.hasOwn(e, "errors") && !keys.includes("errors")) keys.push("errors")
	s = stack ? (stack.startsWith(name) ? stack : s + "\n" + stack) : "[" + s + "]"
	return ctx.indentation ? s.replaceAll("\n", "\n" + " ".repeat(ctx.indentation)) : s
}

function raw(ctx, v, depth, kind) {
	const name = kind ? "" : nameOf(v)
	let tag = kind ? "" : v[Symbol.toStringTag]
	if (typeof tag !== "string" || tag === name || Object.prototype.propertyIsEnumerable.call(v, Symbol.toStringTag)) tag = ""
	let keys = ctx.showHidden ? Object.getOwnPropertyNames(v) : Object.keys(v)
	if (!kind) for (const s of Object.getOwnPropertySymbols(v)) if (ctx.showHidden || Object.prototype.propertyIsEnumerable.call(v, s)) keys.push(s)
	let base = "", braces = ["{", "}"], items = () => [], list = false
	const indexed = () => { keys = keys.filter((k) => typeof k === "symbol" || !/^(0|[1-9]\d*)$/.test(k)) }

	if (kind === "bytes" || kind === "slice" || Array.isArray(v)) {
		list = true
		indexed()
		if (kind) keys = keys.filter((k) => k !== "length")
		const p = !kind && (name !== "Array" || tag !== "") ? prefix(name, tag, "Array", "(" + v.length + ")") : ""
		braces = [p + "[", "]"]
		if (v.length === 0 && keys.length === 0) return braces[0] + "]"
		items = () => arrayItems(ctx, v, depth)
	} else if (kind) {
		if (typeof v === "function") return ctx.stylize("[Function" + (v.name ? ": " + v.name : " (Go)") + "]", "special")
		if (keys.length === 0) return "{}"
	} else if (types.isSet(v)) {
		const p = prefix(name, tag, "Set", "(" + v.size + ")")
		items = () => [...Set.prototype.values.call(v)].map((x) => nested(ctx, () => format(ctx, x, depth)))
		if (v.size === 0 && keys.length === 0) return p + "{}"
		braces[0] = p + "{"
	} else if (types.isMap(v)) {
		const p = prefix(name, tag, "Map", "(" + v.size + ")")
		items = () => [...Map.prototype.entries.call(v)].map(([k, x]) => nested(ctx, () => format(ctx, k, depth) + " => " + format(ctx, x, depth)))
		if (v.size === 0 && keys.length === 0) return p + "{}"
		braces[0] = p + "{"
	} else if (types.isTypedArray(v)) {
		list = true
		indexed()
		braces = [prefix(name, tag, "TypedArray", "(" + v.length + ")") + "[", "]"]
		if (v.length === 0 && keys.length === 0) return braces[0] + "]"
		items = () => arrayItems(ctx, v, depth)
	} else if (types.isArgumentsObject(v)) {
		list = true
		indexed()
		braces = ["[Arguments] [", "]"]
		items = () => arrayItems(ctx, v, depth)
	} else if (typeof v === "function") {
		base = functionBase(v, name)
		if (keys.length === 0) return ctx.stylize(base, "special")
	} else if (types.isRegExp(v)) {
		base = RegExp.prototype.toString.call(v)
		if (keys.length === 0 || depth > ctx.depth) return ctx.stylize(base, "regexp")
	} else if (types.isDate(v)) {
		base = Number.isNaN(+v) ? "Invalid Date" : v.toISOString()
		if (keys.length === 0) return ctx.stylize(base, "date")
	} else if (v instanceof Error) {
		base = errorBase(ctx, v, keys)
		if (keys.length === 0) return base
	} else if (types.isAnyArrayBuffer(v)) {
		const bytes = Array.from(new Uint8Array(v, 0, Math.min(50, v.byteLength)), (b) => b.toString(16).padStart(2, "0")).join(" ")
		braces[0] = prefix(name, tag, "ArrayBuffer") + "{"
		items = () => ["[Uint8Contents]: <" + bytes + (v.byteLength > 50 ? " ... " + (v.byteLength - 50) + " more bytes" : "") + ">", "[byteLength]: " + format(ctx, v.byteLength, depth)]
	} else if (types.isDataView(v)) {
		braces[0] = prefix(name, tag, "DataView") + "{"
		items = () => ["byteLength", "byteOffset", "buffer"].map((k) => "[" + k + "]: " + nested(ctx, () => format(ctx, v[k], depth)))
	} else if (types.isBoxedPrimitive(v)) {
		const type = Object.prototype.toString.call(v.valueOf()).slice(8, -1)
		if (type === "String") indexed()
		base = "[" + type + (name && name !== type ? " (" + name + ")" : "") + ": " + primitive({ ...ctx, stylize: (s) => s }, v.valueOf(), true) + "]"
		if (keys.length === 0) return ctx.stylize(base, type.toLowerCase())
	} else if (v instanceof WeakSet || v instanceof WeakMap) {
		braces[0] = prefix(name, tag, "WeakSet") + "{"
		items = () => [ctx.stylize("<items unknown>", "special")]
	} else {
		const p = name === "Object" && tag === "" ? "" : prefix(name, tag, "Object")
		if (keys.length === 0 && !(v instanceof Promise)) return p + "{}"
		braces[0] = p + "{"
	}

	if (depth > ctx.depth) return ctx.stylize("[" + (kind ? "Object" : Array.isArray(v) ? "Array" : (name ?? "Object: null prototype") + (tag ? " [" + tag + "]" : "")) + "]", "special")

	depth++ // for the items and properties below
	ctx.seen.push(v)
	ctx.level = depth
	let output
	const indentation = ctx.indentation
	try {
		output = items()
		for (const k of keys) output.push(property(ctx, v, k, depth, list, kind))
	} finally {
		ctx.seen.pop()
		ctx.indentation = indentation
	}
	if (ctx.circular?.has(v)) {
		const ref = ctx.stylize("<ref *" + ctx.circular.get(v) + ">", "special")
		base = base === "" ? ref : ref + " " + base
	}
	if (ctx.sorted && !list) output.sort(typeof ctx.sorted === "function" ? ctx.sorted : undefined)
	return layout(ctx, output, base, braces, list, depth, v)
}

// nested formats something shown two columns further in.
function nested(ctx, f) {
	ctx.indentation += 2
	try { return f() } finally { ctx.indentation -= 2 }
}

function arrayItems(ctx, v, depth) {
	const out = [], n = Math.min(Math.max(0, ctx.maxArrayLength), v.length)
	let i = 0
	for (; i < v.length && out.length < n; i++) {
		if (Array.isArray(v) && !(i in v)) {
			let j = i
			while (j < v.length && !(j in v)) j++
			out.push(ctx.stylize("<" + (j - i) + " empty item" + (j - i > 1 ? "s" : "") + ">", "undefined"))
			i = j - 1
			continue
		}
		out.push(nested(ctx, () => format(ctx, v[i], depth)))
	}
	const more = v.length - i
	if (more > 0) out.push("... " + more + " more item" + (more > 1 ? "s" : ""))
	return out
}

function property(ctx, v, key, depth, list, kind) {
	const d = kind ? { value: v[key], enumerable: true } : Object.getOwnPropertyDescriptor(v, key) ?? { value: v[key], enumerable: true }
	let s
	if ("value" in d) s = nested(ctx, () => format(ctx, d.value, depth))
	else if (d.get && ctx.getters) {
		const label = d.set ? "[Getter/Setter" : "[Getter"
		try {
			const got = d.get.call(v)
			s = nested(ctx, () => format(ctx, got, depth))
			s = got !== null && typeof got === "object" ? label + "] " + s : label + ": " + s + "]"
		} catch (e) {
			s = label + ": <Inspection threw (" + e.message + ")>]"
		}
	} else s = ctx.stylize(d.get ? (d.set ? "[Getter/Setter]" : "[Getter]") : d.set ? "[Setter]" : "undefined", d.get || d.set ? "special" : "undefined")
	let name
	if (typeof key === "symbol") name = ctx.stylize(key.toString(), "symbol")
	else if (key === "__proto__") name = "['__proto__']"
	else if (!d.enumerable) name = "[" + key + "]"
	else name = identifier.test(key) ? ctx.stylize(key, "name") : ctx.stylize(quote(key), "string")
	return name + ": " + s
}

// columns lines up the items of a long list.
function columns(ctx, output, v) {
	let total = 0, longest = 0, n = output.length
	if (v.length > ctx.maxArrayLength) n-- // "... more items" stays on its own line
	const lengths = new Array(n)
	for (let i = 0; i < n; i++) {
		lengths[i] = width(output[i])
		total += lengths[i] + 2
		longest = Math.max(longest, lengths[i])
	}
	const actual = longest + 2
	if (actual * 3 + ctx.indentation >= ctx.breakLength || !(total / actual > 5 || longest <= 6)) return output
	const bias = Math.max(actual - 3 - Math.sqrt(actual - total / output.length), 1)
	const count = Math.min(Math.round(Math.sqrt(2.5 * bias * n) / bias), Math.floor((ctx.breakLength - ctx.indentation) / actual), ctx.compact * 4, 15)
	if (count <= 1) return output
	const widths = []
	for (let i = 0; i < count; i++) {
		let w = 0
		for (let j = i; j < n; j += count) w = Math.max(w, lengths[j])
		widths.push(w + 2)
	}
	const numbers = Array.prototype.every.call(v, (x) => typeof x === "number" || typeof x === "bigint")
	const out = []
	for (let i = 0; i < n; i += count) {
		const end = Math.min(i + count, n)
		let row = ""
		for (let j = i; j < end; j++) {
			const last = j === end - 1, cell = output[j] + (last ? "" : ", "), pad = widths[j - i] - (last ? 2 : 0) - lengths[j] - (last ? 0 : 2)
			row += numbers ? " ".repeat(Math.max(0, pad)) + cell : last ? cell : cell + " ".repeat(Math.max(0, pad))
		}
		out.push(row)
	}
	if (n < output.length) out.push(output[n])
	return out
}

function layout(ctx, output, base, braces, list, depth, v) {
	const start = base ? base + " " : ""
	if (ctx.compact === true) return start + braces[0] + " " + output.join(", ") + " " + braces[1]
	if (typeof ctx.compact === "number" && ctx.compact >= 1) {
		const entries = output.length
		if (list && entries > 6) output = columns(ctx, output, v)
		if (ctx.level - depth < ctx.compact && entries === output.length) {
			let length = output.length * 2 + ctx.indentation + braces[0].length + base.length + 10
			for (const o of output) length += width(o)
			const joined = output.join(", ")
			if (length <= ctx.breakLength && !joined.includes("\n") && !base.includes("\n")) {
				return start + braces[0] + (joined ? " " + joined + " " : "") + braces[1]
			}
		}
	}
	const line = "\n" + " ".repeat(ctx.indentation)
	return start + braces[0] + line + "  " + output.join("," + line + "  ") + line + braces[1]
}

// ---- format ----

function formatString(v) {
	if (typeof v === "bigint") return v + "n"
	if (typeof v === "number") return Object.is(v, -0) ? "-0" : String(v)
	if (v === null || typeof v !== "object") return typeof v === "function" && !Object.hasOwn(v, "toString") ? Function.prototype.toString.call(v) : String(v)
	if (goKind(v)) return inspect(v, { depth: 0, compact: 3 })
	if (types.isDate(v)) return Number.isNaN(+v) ? "Invalid Date" : v.toISOString()
	const own = v[Symbol.toPrimitive] ?? (v.toString !== Object.prototype.toString && v.toString !== Array.prototype.toString ? v.toString : undefined)
	return typeof own === "function" ? String(v) : inspect(v, { depth: 0, compact: 3 })
}
function formatValues(...args) { return formatWithOptions({}, ...args) }
function formatWithOptions(options, ...args) {
	let out = "", next = 0
	if (typeof args[0] === "string") {
		if (args.length === 1) return args[0]
		next = 1
		out = args[0].replace(/%([sdifjoOc%])/g, (all, c) => {
			if (c === "%") return "%"
			if (next >= args.length) return all
			const v = args[next++]
			switch (c) {
				case "s": return formatString(v)
				case "d": return typeof v === "bigint" ? v + "n" : typeof v === "symbol" || (typeof v === "object" && v !== null) ? "NaN" : String(Object.is(Number(v), -0) ? "-0" : Number(v))
				case "i": return typeof v === "bigint" ? v + "n" : typeof v === "symbol" || (typeof v === "object" && v !== null) ? "NaN" : String(parseInt(v))
				case "f": return typeof v === "symbol" ? "NaN" : String(parseFloat(v))
				case "j":
					try { return JSON.stringify(v) } catch (e) { if (/circular/i.test(e.message)) return "[Circular]"; throw e }
				case "o": return inspect(v, { ...options, showHidden: true, depth: 4 })
				case "O": return inspect(v, options)
			}
			return "" // %c: CSS
		})
	}
	const rest = args.slice(next).map((v) => (typeof v === "string" ? v : inspect(v, { ...options, compact: 3, colors: options.colors ?? false })))
	return next ? [out, ...rest].join(" ") : rest.join(" ")
}

Object.assign(inspect, { custom, defaultOptions: defaults, colors, styles })
module.exports = { inspect, format: formatValues, formatWithOptions, colors }
