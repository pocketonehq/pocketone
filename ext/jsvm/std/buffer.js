"use strict"
const { codes: {
	ERR_INVALID_ARG_TYPE, ERR_INVALID_ARG_VALUE, ERR_OUT_OF_RANGE, ERR_BUFFER_OUT_OF_BOUNDS, ERR_INVALID_BUFFER_SIZE, ERR_UNKNOWN_ENCODING,
} } = require("internal/errors")
const { atob, btoa } = require("internal/encoding")
const encode = native("encode"), decode = native("decode"), byteLengthUTF8 = native("byteLength")
const compareBytes = native("compare"), indexOfBytes = native("indexOf"), toBuffer = native("toBuffer"), goKind = native("goKind")
const kMaxLength = 2 ** 31 - 1
const inspectCustom = Symbol.for("nodejs.util.inspect.custom")

const encodings = {
	utf8: "utf8", "utf-8": "utf8", latin1: "latin1", binary: "latin1", ascii: "ascii", hex: "hex", base64: "base64", base64url: "base64url",
	ucs2: "utf16le", "ucs-2": "utf16le", utf16le: "utf16le", "utf-16le": "utf16le",
}
const encodingOf = (e) => {
	if (e === undefined || e === null || e === "" || e === "utf8") return "utf8"
	const n = encodings[String(e).toLowerCase()]
	if (!n) throw new ERR_UNKNOWN_ENCODING(e)
	return n
}
// encoding a string: ascii takes latin1's bytes and base64 reads both alphabets, as in Node
const toBytes = (s, e) => {
	e = encodingOf(e)
	return encode(s, e === "ascii" ? "latin1" : e === "base64url" ? "base64" : e)
}

class FastBuffer extends Uint8Array {}

// a function, not a class: older packages call Buffer(...) without new
function Buffer(arg, encodingOrOffset, length) {
	if (typeof arg === "number") {
		if (typeof encodingOrOffset === "string") throw new ERR_INVALID_ARG_TYPE("string", "string", arg)
		return Buffer.alloc(arg)
	}
	return Buffer.from(arg, encodingOrOffset, length)
}
Object.setPrototypeOf(Buffer, Uint8Array)
Buffer.prototype = FastBuffer.prototype
Object.defineProperty(Buffer.prototype, "constructor", { value: Buffer, writable: true, configurable: true })
Object.defineProperty(Buffer, Symbol.species, { configurable: true, get: () => FastBuffer })

const define = (o, members) => {
	for (const [k, value] of Object.entries(members)) Object.defineProperty(o, k, { value, writable: true, configurable: true, enumerable: true })
}
const checkSize = (n) => {
	if (typeof n !== "number") throw new ERR_INVALID_ARG_TYPE("size", "number", n)
	if (!(n >= 0 && n <= kMaxLength)) throw new ERR_OUT_OF_RANGE("size", ">= 0 && <= " + kMaxLength, n)
}
const isBytes = (v) => v instanceof Uint8Array
const needBytes = (v, name) => {
	if (!isBytes(v)) throw new ERR_INVALID_ARG_TYPE(name, ["Buffer", "Uint8Array"], v)
}

define(Buffer, {
	poolSize: 8192,
	from(value, encodingOrOffset, length) {
		if (typeof value === "string") return new FastBuffer(toBytes(value, encodingOrOffset))
		if (value !== null && typeof value === "object") {
			if (value instanceof ArrayBuffer || (typeof SharedArrayBuffer === "function" && value instanceof SharedArrayBuffer)) {
				const offset = +encodingOrOffset || 0
				if (offset > value.byteLength) throw Object.assign(new RangeError('"offset" is outside of buffer bounds'), { code: "ERR_BUFFER_OUT_OF_BOUNDS" })
				if (length !== undefined && !((length = Math.max(+length || 0, 0)) <= value.byteLength - offset)) {
					throw Object.assign(new RangeError('"length" is outside of buffer bounds'), { code: "ERR_BUFFER_OUT_OF_BOUNDS" })
				}
				return new FastBuffer(value, offset, length)
			}
			if (goKind(value) === "bytes") return new FastBuffer(toBuffer(value))
			const v = value.valueOf?.()
			if (v !== null && v !== undefined && v !== value && (typeof v === "string" || typeof v === "object")) {
				return Buffer.from(v, encodingOrOffset, length)
			}
			if (typeof value.length === "number" || typeof value[Symbol.iterator] === "function") {
				return typeof value.length === "number" ? FastBuffer.from({ length: value.length }, (_, i) => value[i]) : new FastBuffer([...value])
			}
			if (value.type === "Buffer" && Array.isArray(value.data)) return new FastBuffer(value.data)
			if (typeof value[Symbol.toPrimitive] === "function") {
				const s = value[Symbol.toPrimitive]("string")
				if (typeof s === "string") return new FastBuffer(toBytes(s, encodingOrOffset))
			}
		}
		throw new ERR_INVALID_ARG_TYPE("first argument", ["string", "Buffer", "ArrayBuffer", "Array"], value)
	},
	of(...items) { return new FastBuffer(items) },
	alloc(size, fill, encoding) {
		checkSize(size)
		const b = new FastBuffer(size)
		return fill !== undefined && fill !== 0 && size > 0 ? b.fill(fill, encoding) : b
	},
	allocUnsafe(size) { checkSize(size); return new FastBuffer(size) },
	allocUnsafeSlow(size) { checkSize(size); return new FastBuffer(size) },
	isBuffer: (v) => v instanceof Buffer,
	isEncoding: (e) => typeof e === "string" && e.length > 0 && Object.hasOwn(encodings, e.toLowerCase()),
	byteLength(value, encoding) {
		if (typeof value !== "string") {
			if (ArrayBuffer.isView(value) || value instanceof ArrayBuffer) return value.byteLength
			throw new ERR_INVALID_ARG_TYPE("string", ["string", "Buffer", "ArrayBuffer"], value)
		}
		switch (encodings[String(encoding ?? "utf8").toLowerCase()] ?? "utf8") {
			case "utf8": return byteLengthUTF8(value)
			case "utf16le": return value.length * 2
			case "hex": return value.length >>> 1
			case "base64": case "base64url": return ((value.length - (/=*$/.exec(value.slice(-2))[0].length)) * 3) >>> 2
		}
		return value.length
	},
	concat(list, length) {
		if (!Array.isArray(list)) throw new ERR_INVALID_ARG_TYPE("list", "Array", list)
		list.forEach((b, i) => needBytes(b, "list[" + i + "]"))
		if (length === undefined) length = list.reduce((n, b) => n + b.length, 0)
		const out = Buffer.alloc(length)
		let at = 0
		for (let b of list) {
			if (at >= length) break
			if (b.length > length - at) b = b.subarray(0, length - at)
			out.set(b, at)
			at += b.length
		}
		return out
	},
	compare(a, b) {
		needBytes(a, "buf1")
		needBytes(b, "buf2")
		return compareBytes(a, b)
	},
	copyBytesFrom(view, offset = 0, length = undefined) {
		if (!ArrayBuffer.isView(view) || view instanceof DataView) throw new ERR_INVALID_ARG_TYPE("view", "TypedArray", view)
		const part = view.slice(offset, length === undefined ? undefined : offset + length)
		return new FastBuffer(part.buffer, part.byteOffset, part.byteLength)
	},
})

const clamp = (v, fallback, max) => {
	if (v === undefined) return fallback
	v = Math.trunc(+v) || 0
	return v < 0 ? 0 : v > max ? max : v
}
const intSize = (n) => {
	if (typeof n !== "number") throw new ERR_INVALID_ARG_TYPE("byteLength", "number", n)
	if (!Number.isInteger(n) || n < 1 || n > 6) throw new ERR_OUT_OF_RANGE("byteLength", ">= 1 and <= 6", n)
}
const bounds = (buf, offset, size) => {
	if (typeof offset !== "number") throw new ERR_INVALID_ARG_TYPE("offset", "number", offset)
	if (!Number.isInteger(offset)) throw new ERR_OUT_OF_RANGE("offset", "an integer", offset)
	if (buf.length < size) throw new ERR_BUFFER_OUT_OF_BOUNDS()
	if (offset < 0 || offset + size > buf.length) throw new ERR_OUT_OF_RANGE("offset", ">= 0 and <= " + (buf.length - size), offset)
}

function search(buf, value, offset, encoding, last) {
	if (typeof offset === "string") { encoding = offset; offset = undefined }
	offset = +offset
	if (Number.isNaN(offset)) offset = last ? buf.length : 0
	offset = Math.trunc(offset)
	if (offset < 0) offset += buf.length
	if (offset < 0) { if (last) return -1; offset = 0 }
	if (typeof value === "number") {
		value &= 255
		return last ? Uint8Array.prototype.lastIndexOf.call(buf, value, offset) : Uint8Array.prototype.indexOf.call(buf, value, offset)
	}
	if (typeof value === "string") value = new Uint8Array(toBytes(value, encoding))
	else needBytes(value, "value")
	if (value.length === 0) return Math.min(offset, buf.length)
	return indexOfBytes(buf, value, Math.min(offset, buf.length), last)
}

const swap = (buf, n) => {
	if (buf.length % n) throw new ERR_INVALID_BUFFER_SIZE(n * 8 + "-bits")
	for (let i = 0; i < buf.length; i += n) buf.subarray(i, i + n).reverse()
	return buf
}

define(Buffer.prototype, {
	toString(encoding, start, end) {
		if (arguments.length === 0) return decode(this, "utf8")
		start = clamp(start, 0, this.length)
		end = clamp(end, this.length, this.length)
		encoding = encodingOf(encoding)
		if (end <= start) return ""
		return decode(start === 0 && end === this.length ? this : this.subarray(start, end), encoding)
	},
	toJSON() { return { type: "Buffer", data: Array.from(this) } },
	equals(other) {
		needBytes(other, "otherBuffer")
		return this === other || (this.length === other.length && compareBytes(this, other) === 0)
	},
	compare(target, targetStart = 0, targetEnd = target?.length, sourceStart = 0, sourceEnd = this.length) {
		needBytes(target, "target")
		return compareBytes(this.subarray(sourceStart, Math.max(sourceStart, sourceEnd)), target.subarray(targetStart, Math.max(targetStart, targetEnd)))
	},
	copy(target, targetStart = 0, sourceStart = 0, sourceEnd = this.length) {
		needBytes(target, "target")
		targetStart = Math.trunc(+targetStart) || 0
		sourceStart = Math.trunc(+sourceStart) || 0
		if (targetStart < 0) throw new ERR_OUT_OF_RANGE("targetStart", ">= 0", targetStart)
		if (sourceStart < 0 || sourceStart > this.length) throw new ERR_OUT_OF_RANGE("sourceStart", ">= 0 && <= " + this.length, sourceStart)
		if (targetStart >= target.length) return 0
		const part = Uint8Array.prototype.subarray.call(this, sourceStart, Math.max(sourceStart, Math.min(clamp(sourceEnd, this.length, this.length), sourceStart + target.length - targetStart)))
		target.set(part, targetStart)
		return part.length
	},
	subarray(start, end) {
		const n = this.length
		const at = (v, d) => {
			if (v === undefined) return d
			v = Math.trunc(+v) || 0
			return v < 0 ? Math.max(0, v + n) : Math.min(v, n)
		}
		start = at(start, 0)
		end = at(end, n)
		return new FastBuffer(this.buffer, this.byteOffset + start, Math.max(0, end - start))
	},
	slice(start, end) { return this.subarray(start, end) },
	write(string, offset, length, encoding) {
		if (typeof string !== "string") throw new ERR_INVALID_ARG_TYPE("string", "string", string)
		if (typeof offset === "string") { encoding = offset; offset = length = undefined }
		else if (typeof length === "string") { encoding = length; length = undefined }
		offset ??= 0
		if (typeof offset !== "number") throw new ERR_INVALID_ARG_TYPE("offset", "number", offset)
		if (!Number.isInteger(offset) || offset < 0 || offset > this.length) throw new ERR_OUT_OF_RANGE("offset", ">= 0 && <= " + this.length, offset)
		const room = Math.min(length ?? Infinity, this.length - offset)
		let bytes = new Uint8Array(toBytes(string, encoding))
		if (bytes.length > room) {
			let n = room
			const e = encodingOf(encoding)
			if (e === "utf8") while (n > 0 && (bytes[n] & 0xc0) === 0x80) n-- // no partial characters
			else if (e === "utf16le") n -= n % 2
			bytes = bytes.subarray(0, n)
		}
		this.set(bytes, offset)
		return bytes.length
	},
	fill(value, offset, end, encoding) {
		if (typeof offset === "string") { encoding = offset; offset = end = undefined }
		else if (typeof end === "string") { encoding = end; end = undefined }
		offset ??= 0
		end ??= this.length
		if (!(offset >= 0 && offset <= this.length)) throw new ERR_OUT_OF_RANGE("offset", ">= 0 && <= " + this.length, offset)
		if (!(end >= 0 && end <= this.length)) throw new ERR_OUT_OF_RANGE("end", ">= 0 && <= " + this.length, end)
		if (typeof value !== "string" && !isBytes(value)) return Uint8Array.prototype.fill.call(this, value & 255, offset, end)
		const bytes = typeof value === "string" ? new Uint8Array(toBytes(value, encoding)) : value
		if (bytes.length === 0) {
			if (value.length > 0 || isBytes(value)) throw new ERR_INVALID_ARG_VALUE("value", value)
			return Uint8Array.prototype.fill.call(this, 0, offset, end)
		}
		if (end <= offset) return this
		const part = Uint8Array.prototype.subarray.call(this, offset, end)
		part.set(bytes.subarray(0, part.length))
		for (let n = bytes.length; n < part.length; n *= 2) part.copyWithin(n, 0, Math.min(n, part.length - n))
		return this
	},
	indexOf(value, offset, encoding) { return search(this, value, offset, encoding, false) },
	lastIndexOf(value, offset, encoding) { return search(this, value, offset, encoding, true) },
	includes(value, offset, encoding) { return search(this, value, offset, encoding, false) !== -1 },
	swap16() { return swap(this, 2) },
	swap32() { return swap(this, 4) },
	swap64() { return swap(this, 8) },
	toLocaleString(encoding, start, end) { return this.toString(encoding, start, end) },
	readUIntLE(offset, size) {
		intSize(size)
		bounds(this, offset, size)
		let v = 0
		for (let i = size - 1; i >= 0; i--) v = v * 256 + this[offset + i]
		return v
	},
	readUIntBE(offset, size) {
		intSize(size)
		bounds(this, offset, size)
		let v = 0
		for (let i = 0; i < size; i++) v = v * 256 + this[offset + i]
		return v
	},
	readIntLE(offset, size) {
		const v = this.readUIntLE(offset, size), half = 2 ** (8 * size - 1)
		return v >= half ? v - half * 2 : v
	},
	readIntBE(offset, size) {
		const v = this.readUIntBE(offset, size), half = 2 ** (8 * size - 1)
		return v >= half ? v - half * 2 : v
	},
})
Object.defineProperty(Buffer.prototype, inspectCustom, {
	configurable: true, writable: true,
	value() {
		const shown = Array.from(Uint8Array.prototype.subarray.call(this, 0, 50), (b) => b.toString(16).padStart(2, "0")).join(" ")
		const more = this.length > 50 ? " ... " + (this.length - 50) + " more byte" + (this.length > 51 ? "s" : "") : ""
		return "<Buffer" + " " + shown + more + ">"
	},
})
Object.defineProperty(Buffer.prototype, "parent", { enumerable: true, get() { return this instanceof Buffer ? this.buffer : undefined } })
Object.defineProperty(Buffer.prototype, "offset", { enumerable: true, get() { return this instanceof Buffer ? this.byteOffset : undefined } })

const writeInt = (buf, value, offset, size, min, max, little) => {
	value = +value
	if (value < min || value > max) throw new ERR_OUT_OF_RANGE("value", ">= " + min + " and <= " + max, value)
	bounds(buf, offset, size)
	if (value < 0) value += 2 ** (8 * size)
	for (let i = 0; i < size; i++) {
		buf[little ? offset + i : offset + size - 1 - i] = value % 256
		value = Math.floor(value / 256)
	}
	return offset + size
}
for (const little of [true, false]) {
	const end = little ? "LE" : "BE"
	define(Buffer.prototype, {
		["writeUInt" + end](value, offset, size) { intSize(size); return writeInt(this, value, offset, size, 0, 2 ** (8 * size) - 1, little) },
		["writeInt" + end](value, offset, size) { intSize(size); return writeInt(this, value, offset, size, -(2 ** (8 * size - 1)), 2 ** (8 * size - 1) - 1, little) },
	})
}

const view = (b) => new DataView(b.buffer, b.byteOffset, b.byteLength)
// [Buffer's name, DataView's name, bytes, lowest, highest]
for (const [name, dv, size, min, max] of [
	["UInt8", "Uint8", 1, 0, 255], ["Int8", "Int8", 1, -128, 127], ["UInt16", "Uint16", 2, 0, 65535], ["Int16", "Int16", 2, -32768, 32767],
	["UInt32", "Uint32", 4, 0, 2 ** 32 - 1], ["Int32", "Int32", 4, -(2 ** 31), 2 ** 31 - 1], ["Float", "Float32", 4], ["Double", "Float64", 8],
	["BigUInt64", "BigUint64", 8, 0n, 2n ** 64n - 1n], ["BigInt64", "BigInt64", 8, -(2n ** 63n), 2n ** 63n - 1n],
]) {
	for (const end of size === 1 ? [""] : ["LE", "BE"]) {
		const get = DataView.prototype["get" + dv], set = DataView.prototype["set" + dv], little = end === "LE"
		const read = function (offset = 0) { bounds(this, offset, size); return get.call(view(this), offset, little) }
		const write = function (value, offset = 0) {
			if (min !== undefined) {
				if (typeof min !== "bigint") value = +value
				if (value < min || value > max) throw new ERR_OUT_OF_RANGE("value", ">= " + min + " and <= " + max, value)
			}
			bounds(this, offset, size)
			set.call(view(this), offset, value, little)
			return offset + size
		}
		for (const n of name.includes("UInt") ? [name, name.replace("UInt", "Uint")] : [name]) define(Buffer.prototype, { ["read" + n + end]: read, ["write" + n + end]: write })
	}
}
for (const n of ["readUInt", "writeUInt"]) for (const e of ["LE", "BE"]) define(Buffer.prototype, { [n.replace("UInt", "Uint") + e]: Buffer.prototype[n + e] })

module.exports = {
	Buffer, atob, btoa, kMaxLength, kStringMaxLength: 2 ** 29 - 24, INSPECT_MAX_BYTES: 50,
	constants: { MAX_LENGTH: kMaxLength, MAX_STRING_LENGTH: 2 ** 29 - 24 },
	SlowBuffer: function SlowBuffer(size) { return Buffer.alloc(+size) },
	isUtf8(input) { try { new (require("internal/encoding").TextDecoder)("utf-8", { fatal: true }).decode(input); return true } catch { return false } },
	isAscii: (input) => (input instanceof ArrayBuffer ? new Uint8Array(input) : input).every((b) => b < 128),
	get Blob() { return require("internal/blob").Blob },
	get File() { return require("internal/blob").File },
	transcode: (source, from, to) => Buffer.from(Buffer.from(source).toString(from), to),
}
