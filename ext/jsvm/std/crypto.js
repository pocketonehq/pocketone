"use strict"
const { Buffer } = require("buffer")
const { crypto: webcrypto } = require("internal/misc")
const { callbackLast } = require("internal/util")
const { validateString, validateFunction, validateInteger } = require("internal/validators")
const { codes: { ERR_INVALID_ARG_TYPE, ERR_OUT_OF_RANGE, ERR_CRYPTO_TIMING_SAFE_EQUAL_LENGTH, ERR_CRYPTO_HASH_FINALIZED, ERR_CRYPTO_INVALID_DIGEST, ERR_CRYPTO_INVALID_KEYLEN, ERR_CRYPTO_INVALID_SCRYPT_PARAMS, ERR_INCOMPATIBLE_OPTION_PAIR } } = require("internal/errors")
const hashNew = native("hashNew"), hashUpdate = native("hashUpdate"), hashSum = native("hashSum"), hashCopy = native("hashCopy")
const random = native("randomBytes"), fillRandom = native("randomFill"), sameBytes = native("timingSafeEqual"), names = native("hashes")

const bytes = (v, name, encoding = "utf8") => {
	if (typeof v === "string") return Buffer.from(v, encoding === "buffer" ? "utf8" : encoding)
	if (ArrayBuffer.isView(v) || v instanceof ArrayBuffer) return v
	throw new ERR_INVALID_ARG_TYPE(name, ["string", "Buffer", "TypedArray", "DataView"], v)
}
const output = (b, encoding) => (encoding === undefined || encoding === null || encoding === "buffer" ? b : b.toString(encoding))

// functions, not classes: Hash("md5") works without new
function Hash(algorithm, state = undefined) {
	if (!(this instanceof Hash)) return new Hash(algorithm, state)
	validateString(algorithm, "algorithm")
	hidden(this, { algorithm, state: state ?? hashNew(algorithm), done: false })
}
function Hmac(algorithm, key) {
	if (!(this instanceof Hmac)) return new Hmac(algorithm, key)
	validateString(algorithm, "hmac")
	hidden(this, { algorithm, state: hashNew(algorithm, bytes(key, "key")), done: false })
}
const kState = Symbol("state")
const hidden = (o, value) => Object.defineProperty(o, kState, { value })

const methods = {
	update(data, encoding) {
		if (this[kState].done) throw new ERR_CRYPTO_HASH_FINALIZED()
		hashUpdate(this[kState].state, bytes(data, "data", encoding))
		return this
	},
	digest(encoding) {
		if (this[kState].done) throw new ERR_CRYPTO_HASH_FINALIZED()
		this[kState].done = true
		return output(Buffer.from(hashSum(this[kState].state)), encoding)
	},
}
Object.assign(Hash.prototype, methods, {
	copy() {
		const s = this[kState]
		if (s.done) throw new ERR_CRYPTO_HASH_FINALIZED()
		return new Hash(s.algorithm, hashCopy(s.state, s.algorithm))
	},
})
Object.assign(Hmac.prototype, methods)

function randomBytes(size, callback) {
	validateInteger(size, "size", 0, 2 ** 26)
	if (callback === undefined) return Buffer.from(random(size))
	validateFunction(callback, "callback")
	callbackLast(Promise.resolve().then(() => Buffer.from(random(size))), callback)
}

const part = (buf, offset = 0, size = undefined) => {
	const b = buf instanceof ArrayBuffer ? new Uint8Array(buf) : ArrayBuffer.isView(buf) ? new Uint8Array(buf.buffer, buf.byteOffset, buf.byteLength) : null
	if (!b) throw new ERR_INVALID_ARG_TYPE("buf", ["ArrayBuffer", "ArrayBufferView"], buf)
	const unit = buf.BYTES_PER_ELEMENT ?? 1
	offset *= unit
	const end = size === undefined ? b.length : offset + size * unit
	if (!(offset >= 0 && offset <= b.length)) throw new ERR_OUT_OF_RANGE("offset", ">= 0 && <= " + b.length, offset)
	if (!(end >= offset && end <= b.length)) throw new ERR_OUT_OF_RANGE("size + offset", "<= " + b.length, end)
	return b.subarray(offset, end)
}
function randomFillSync(buf, offset, size) {
	fillRandom(part(buf, offset, size))
	return buf
}
function randomFill(buf, offset, size, callback) {
	if (typeof offset === "function") { callback = offset; offset = size = undefined }
	else if (typeof size === "function") { callback = size; size = undefined }
	validateFunction(callback, "callback")
	const p = part(buf, offset, size)
	callbackLast(Promise.resolve().then(() => { fillRandom(p); return buf }), callback)
}

function randomInt(min, max, callback) {
	if (max === undefined || typeof max === "function") { callback = max; max = min; min = 0 }
	if (!Number.isSafeInteger(min)) throw new ERR_INVALID_ARG_TYPE("min", "a safe integer", min)
	if (!Number.isSafeInteger(max)) throw new ERR_INVALID_ARG_TYPE("max", "a safe integer", max)
	const range = max - min, limit = 2 ** 48
	if (!(range > 0 && range < limit)) throw new ERR_OUT_OF_RANGE("max", "greater than the value of \"min\" (" + min + "), by less than 2^48", max)
	const top = limit - (limit % range) // above it, some results would come up more often
	let v
	do v = Buffer.from(random(6)).readUIntBE(0, 6)
	while (v >= top)
	v = min + (v % range)
	if (callback === undefined) return v
	queueMicrotask(() => callback(null, v))
}

function timingSafeEqual(a, b) {
	for (const [v, name] of [[a, "buf1"], [b, "buf2"]]) {
		if (!ArrayBuffer.isView(v) && !(v instanceof ArrayBuffer)) throw new ERR_INVALID_ARG_TYPE(name, ["ArrayBuffer", "Buffer", "TypedArray", "DataView"], v)
	}
	if (a.byteLength !== b.byteLength) throw new ERR_CRYPTO_TIMING_SAFE_EQUAL_LENGTH()
	return sameBytes(a, b)
}

// ---- key derivation (stdkdf.go) ----

const deriveSync = native("kdfSync"), derive = native("kdf"), toBuffer = native("toBuffer")
const none = Buffer.alloc(0), MAX = 2 ** 31 - 1
const derived = (r) => {
	switch (r.code) {
	case "": return Buffer.from(toBuffer(r.data))
	case "ERR_CRYPTO_INVALID_KEYLEN": throw new ERR_CRYPTO_INVALID_KEYLEN()
	case "memory": throw new ERR_CRYPTO_INVALID_SCRYPT_PARAMS("N * r * 128 bytes is over this app's memory limit")
	case "work": throw new ERR_CRYPTO_INVALID_SCRYPT_PARAMS("N * r * p * 128 is over 1 GB, the most one call may do in PocketOne")
	default: throw new ERR_CRYPTO_INVALID_SCRYPT_PARAMS()
	}
}
const validateDigest = (name) => {
	validateString(name, "digest")
	try { hashNew(name) } catch { throw new ERR_CRYPTO_INVALID_DIGEST(name) }
}
// args checks a function's arguments and gives those of the Go call
const pair = (args, finish = (b) => b) => [
	(...a) => finish(derived(deriveSync(...args(...a)))),
	(...a) => {
		const callback = a.pop()
		const k = args(...a)
		validateFunction(callback, "callback")
		callbackLast(derive.async(...k).then((r) => finish(derived(r))), callback)
	},
]
const [pbkdf2Sync, pbkdf2] = pair((password, salt, iterations, keylen, digest) => {
	validateDigest(digest)
	password = bytes(password, "password")
	salt = bytes(salt, "salt")
	validateInteger(iterations, "iterations", 1, MAX)
	validateInteger(keylen, "keylen", 0, MAX)
	return ["pbkdf2", digest, password, salt, none, iterations, 0, 0, keylen]
})
const [hkdfSync, hkdf] = pair((digest, ikm, salt, info, length) => {
	validateDigest(digest)
	ikm = bytes(ikm, "ikm")
	salt = bytes(salt, "salt")
	info = bytes(info, "info")
	validateInteger(length, "length", 0, MAX)
	if (info.byteLength > 1024) throw new ERR_OUT_OF_RANGE("info", "must not contain more than 1024 bytes", info.byteLength)
	return ["hkdf", digest, ikm, salt, info, 0, 0, 0, length]
}, (b) => b.buffer.slice(b.byteOffset, b.byteOffset + b.length))
const [scryptSync, scrypt] = pair((password, salt, keylen, options) => {
	password = bytes(password, "password")
	salt = bytes(salt, "salt")
	validateInteger(keylen, "keylen", 0, MAX)
	const option = (long, short, fallback) => {
		if (options?.[long] !== undefined && options[short] !== undefined) throw new ERR_INCOMPATIBLE_OPTION_PAIR(short, long)
		const v = options?.[long] ?? options?.[short]
		if (v !== undefined) validateInteger(v, options[long] !== undefined ? long : short, 0, 2 ** 32 - 1)
		return v || fallback
	}
	const N = option("cost", "N", 16384), r = option("blockSize", "r", 8), p = option("parallelization", "p", 1)
	const maxmem = options?.maxmem || 32 * 1024 * 1024
	if (options?.maxmem !== undefined) validateInteger(options.maxmem, "maxmem", 0)
	if (N < 2 || !Number.isInteger(Math.log2(N)) || p * r >= 2 ** 30) throw new ERR_CRYPTO_INVALID_SCRYPT_PARAMS()
	// what OpenSSL counts: a block for each p, the table and two more
	if (128 * r * (p + N + 2) > maxmem) throw new ERR_CRYPTO_INVALID_SCRYPT_PARAMS("memory limit exceeded")
	return ["scrypt", "", password, salt, none, N, r, p, keylen]
})

module.exports = {
	pbkdf2, pbkdf2Sync, hkdf, hkdfSync, scrypt, scryptSync,
	createHash: (algorithm) => new Hash(algorithm), createHmac: (algorithm, key) => new Hmac(algorithm, key),
	Hash, Hmac,
	hash: (algorithm, data, encoding = "hex") => new Hash(algorithm).update(data).digest(encoding),
	getHashes: () => names(),
	randomBytes, rng: randomBytes, pseudoRandomBytes: randomBytes, randomFill, randomFillSync, randomInt,
	randomUUID: () => webcrypto.randomUUID(),
	getRandomValues: (view) => webcrypto.getRandomValues(view),
	timingSafeEqual, webcrypto, constants: {},
	getCiphers: () => [], getCurves: () => [],
}
for (const name of [
	"createCipheriv", "createDecipheriv", "createSign", "createVerify", "createPrivateKey", "createPublicKey", "createSecretKey", "createDiffieHellman",
	"createECDH", "generateKeyPair", "generateKeyPairSync", "generateKey", "generateKeySync", "sign", "verify", "publicEncrypt", "privateDecrypt", "privateEncrypt", "publicDecrypt",
]) module.exports[name] = require("internal/stub").unavailable("crypto." + name)
