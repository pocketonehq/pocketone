package jsvm

import "strings"

// The modules PocketBase's engine builds in (goja_nodejs): require("util"), require("buffer"), require("process") and
// require("console"), each also as "node:...". They have what goja_nodejs gives them: util is format. A package of the
// same name in node_modules wins, unless the name has the node: prefix.
var builtinModules = map[string]string{
	"buffer":  `module.exports = { Buffer: globalThis.Buffer }`,
	"console": `module.exports = globalThis.console`,
	"process": `module.exports = globalThis.process`,
	"util": `exports.format = function format(f, ...args) {
		let n = 0
		let out = f === undefined ? "" : String(f)
		out = out.replace(/%([^])/gu, (all, c) => {
			if (n >= args.length) return all
			switch (c) {
				case "s": return String(args[n++])
				case "d": return String(Number(args[n++]))
				case "j": return String(JSON.stringify(args[n++]))
				case "%": return "%"
			}
			return all
		})
		for (; n < args.length; n++) out += " " + String(args[n])
		return out
	}`,
}

const nodePrefix = "node:"

// builtinModule is the source of the built-in module spec names, under the one path both its names share.
func builtinModule(spec string) (path string, src []byte, ok bool) {
	name := strings.TrimPrefix(spec, nodePrefix)
	s, ok := builtinModules[name]
	return nodePrefix + name, []byte(s), ok
}

// bufferJS adds goja_nodejs's Buffer methods (read and write numbers, write, equals) to the Buffer class it's called
// with. Offsets and ranges are checked as there, with Node's error codes.
const bufferJS = `
((Buffer) => {
	"use strict"
	const coded = (E, code, msg) => Object.assign(new E(msg), { code })
	const range = (name, v) => coded(RangeError, "ERR_OUT_OF_RANGE", 'The value of "' + name + '" is out of range. Received ' + String(v))
	const type = (name, want) => coded(TypeError, "ERR_INVALID_ARG_TYPE", 'The "' + name + '" argument must be of type ' + want + ".")
	const num = (name, v) => { if (typeof v !== "number") throw type(name, "number"); return v }
	const int = (name, v) => { if (!Number.isInteger(num(name, v))) throw range(name, v); return v }
	const at = (b, offset, size) => {
		const o = offset === undefined ? 0 : int("offset", offset)
		if (o < 0 || o + size > b.length) throw range("offset", o)
		return o
	}
	const lengths = (b, offset, n) => {
		int("offset", offset)
		if (int("byteLength", n) < 1 || n > 6) throw range("byteLength", n)
		return at(b, offset, n)
	}
	const view = (b) => new DataView(b.buffer, b.byteOffset, b.byteLength)
	const def = (name, fn) => {
		const names = name.includes("UInt") ? [name, name.replace("UInt", "Uint")] : [name]
		for (const n of names) Object.defineProperty(Buffer.prototype, n, { value: fn, writable: true, configurable: true })
	}
	// name in Buffer, name in DataView, bytes, the values it takes
	const kinds = [
		["Int8", "Int8", 1, -128, 127], ["UInt8", "Uint8", 1, 0, 255],
		["Int16", "Int16", 2, -32768, 32767], ["UInt16", "Uint16", 2, 0, 65535],
		["Int32", "Int32", 4, -2147483648, 2147483647], ["UInt32", "Uint32", 4, 0, 4294967295],
		["Float", "Float32", 4], ["Double", "Float64", 8],
		["BigInt64", "BigInt64", 8, -(2n ** 63n), 2n ** 63n - 1n], ["BigUInt64", "BigUint64", 8, 0n, 2n ** 64n - 1n],
	]
	for (const [name, dv, size, min, max] of kinds) {
		for (const end of size === 1 ? [""] : ["BE", "LE"]) {
			const le = end === "LE", big = name.startsWith("Big")
			def("read" + name + end, function (offset) { return view(this)["get" + dv](at(this, offset, size), le) })
			def("write" + name + end, function (value, offset) {
				if (big) {
					if (typeof value !== "bigint") throw type("value", "BigInt")
				} else if (min === undefined) num("value", value)
				else int("value", value)
				const o = at(this, offset, size)
				if (min !== undefined ? value < min || value > max : size === 4 && Number.isFinite(value) && Math.abs(value) > 3.4028234663852886e38) throw range("value", value)
				view(this)["set" + dv](o, value, le)
				return o + size
			})
		}
	}
	for (const end of ["BE", "LE"]) {
		// the i-th byte from the most significant one
		const pos = end === "BE" ? (o, i, n) => o + i : (o, i, n) => o + n - 1 - i
		const read = (b, o, n) => { let v = 0; for (let i = 0; i < n; i++) v = v * 256 + b[pos(o, i, n)]; return v }
		const write = (b, v, o, n) => {
			if (v < 0) v += 2 ** (8 * n)
			for (let i = n - 1; i >= 0; i--) { b[pos(o, i, n)] = v % 256; v = Math.floor(v / 256) }
			return o + n
		}
		def("readUInt" + end, function (offset, n) { return read(this, lengths(this, offset, n), n) })
		def("readInt" + end, function (offset, n) {
			const v = read(this, lengths(this, offset, n), n)
			return v >= 2 ** (8 * n - 1) ? v - 2 ** (8 * n) : v
		})
		def("writeUInt" + end, function (value, offset, n) {
			int("value", value)
			const o = lengths(this, offset, n)
			if (value < 0 || value >= 2 ** (8 * n)) throw range("value", value)
			return write(this, value, o, n)
		})
		def("writeInt" + end, function (value, offset, n) {
			int("value", value)
			const o = lengths(this, offset, n)
			if (value < -(2 ** (8 * n - 1)) || value >= 2 ** (8 * n - 1)) throw range("value", value)
			return write(this, value, o, n)
		})
	}
	def("write", function (string, offset, length, enc) {
		if (typeof string !== "string") throw type("string", "string")
		const o = at(this, offset, 0)
		const bytes = Buffer.from(string, enc)
		const n = Math.min(bytes.length, this.length - o, length === undefined ? Infinity : Math.max(int("length", length), 0))
		this.set(bytes.subarray(0, n), o)
		return n
	})
	def("equals", function (other) {
		if (!(other instanceof Uint8Array)) throw type("otherBuffer", "Buffer or Uint8Array")
		return this.length === other.length && this.every((x, i) => x === other[i])
	})
	Object.defineProperty(Buffer, "poolSize", { value: 8192, writable: true, configurable: true })
})
`
