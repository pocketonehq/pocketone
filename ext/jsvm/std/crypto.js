"use strict"
const { Buffer } = require("buffer")
const { crypto: webcrypto } = require("internal/misc")
const lazyStream = require("internal/lazystream")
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
// secretBytes is a secret given as bytes, a string or a KeyObject
const secretBytes = (k, encoding) => {
	if (k !== null && typeof k === "object" && !ArrayBuffer.isView(k) && !(k instanceof ArrayBuffer)) {
		const keys = require("internal/keys")
		if (typeof CryptoKey === "function" && k instanceof CryptoKey) k = keys.KeyObject.from(k)
		if (keys.isKey(k)) {
			if (k.type !== "secret") throw Object.assign(new TypeError("Invalid key object type " + k.type + ", expected secret."), { code: "ERR_CRYPTO_INVALID_KEY_OBJECT_TYPE" })
			return k.export()
		}
	}
	return bytes(k, "key", encoding)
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
	hidden(this, { algorithm, state: hashNew(algorithm, secretBytes(key)), done: false })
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
for (const Class of [Hash, Hmac]) lazyStream(Class, { write: function (chunk, encoding) { methods.update.call(this, chunk, encoding) }, flush() { return Buffer.from(hashSum(this[kState].state)) } })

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

// ---- ciphers (stdcipher.go) ----

const cipherNew = native("cipherNew"), cipherUpdate = native("cipherUpdate"), cipherFinal = native("cipherFinal"), cipherSet = native("cipherSet"), cipherTag = native("cipherTag"), cipherInfo = native("cipherInfo")
const { check, dataOf, secret, readKey, publicOf, handleOf, make, isKey, go, call, KeyObject } = require("internal/keys")
const { ERR_INVALID_ARG_VALUE } = require("internal/errors").codes
const stateError = (what) => Object.assign(new Error("Invalid state for operation " + what), { code: "ERR_CRYPTO_INVALID_STATE" })

function setup(self, encrypt, algorithm, key, iv, options) {
	validateString(algorithm, "cipher")
	const info = cipherInfo(algorithm)
	if (!info) throw Object.assign(new Error("Unknown cipher"), { code: "ERR_CRYPTO_UNKNOWN_CIPHER" })
	key = handleOf(isKey(key) ? key : secret(secretBytes(key)))
	const z = cipherNew(algorithm, key, iv === null ? new Uint8Array(0) : bytes(iv, "iv"), encrypt, options?.authTagLength ?? 0)
	if (typeof z.code === "string") check(z)
	hidden(self, { z, aead: info[0] === "gcm" || info[0] === "chacha20-poly1305", length: options?.authTagLength, done: false })
}
function Cipheriv(algorithm, key, iv, options) {
	if (!(this instanceof Cipheriv)) return new Cipheriv(algorithm, key, iv, options)
	setup(this, true, algorithm, key, iv, options)
}
function Decipheriv(algorithm, key, iv, options) {
	if (!(this instanceof Decipheriv)) return new Decipheriv(algorithm, key, iv, options)
	setup(this, false, algorithm, key, iv, options)
}
const cipherMethods = {
	update(data, inputEncoding, outputEncoding) {
		return output(dataOf(cipherUpdate(this[kState].z, bytes(data, "data", inputEncoding))), outputEncoding)
	},
	final(encoding) {
		const b = dataOf(cipherFinal(this[kState].z))
		this[kState].done = true
		return output(b, encoding)
	},
	setAutoPadding(on = true) { cipherSet(this[kState].z, "padding", !!on); return this },
	setAAD(data, options) {
		if (!this[kState].aead) throw stateError("setAAD")
		cipherSet(this[kState].z, "aad", bytes(data, "buffer", options?.encoding))
		return this
	},
}
Object.assign(Cipheriv.prototype, cipherMethods, {
	getAuthTag() {
		const r = cipherTag(this[kState].z)
		if (!r.ok || !this[kState].aead) throw stateError("getAuthTag")
		return dataOf(r)
	},
})
Object.assign(Decipheriv.prototype, cipherMethods, {
	setAuthTag(tag, encoding) {
		const s = this[kState]
		if (!s.aead) throw stateError("setAuthTag")
		tag = bytes(tag, "buffer", encoding)
		if (s.length ? tag.byteLength !== s.length : ![4, 8, 12, 13, 14, 15, 16].includes(tag.byteLength)) {
			throw Object.assign(new TypeError("Invalid authentication tag length: " + tag.byteLength), { code: "ERR_CRYPTO_INVALID_AUTH_TAG" })
		}
		cipherSet(s.z, "tag", tag)
		return this
	},
})
for (const Class of [Cipheriv, Decipheriv]) lazyStream(Class, { write: cipherMethods.update, flush() { return cipherMethods.final.call(this) } })

function getCipherInfo(name, options) {
	const info = cipherInfo(typeof name === "string" ? name : "")
	if (!info) return undefined
	const [mode, keyLength, iv] = info
	if (options?.keyLength !== undefined && options.keyLength !== keyLength || options?.ivLength !== undefined && iv >= 0 && options.ivLength !== iv) return undefined
	const out = { mode: mode === "chacha20-poly1305" ? "stream" : mode, name: name.toLowerCase(), keyLength }
	if (mode === "cbc" || mode === "ecb") out.blockSize = 16
	if (iv) out.ivLength = options?.ivLength ?? (iv < 0 ? 12 : iv)
	return out
}

// ---- signatures ----

const constants = { RSA_PKCS1_PADDING: 1, RSA_NO_PADDING: 3, RSA_PKCS1_OAEP_PADDING: 4, RSA_PKCS1_PSS_PADDING: 6, RSA_PSS_SALTLEN_DIGEST: -1, RSA_PSS_SALTLEN_MAX_SIGN: -2, RSA_PSS_SALTLEN_AUTO: -2 }
const signOptions = (key) => {
	const { padding = 1, saltLength = -2, dsaEncoding = "der" } = key !== null && typeof key === "object" && !isKey(key) && !ArrayBuffer.isView(key) ? key : {}
	if (![1, 6].includes(padding)) throw new ERR_INVALID_ARG_VALUE("options.padding", padding)
	if (!["der", "ieee-p1363"].includes(dsaEncoding)) throw new ERR_INVALID_ARG_VALUE("options.dsaEncoding", dsaEncoding)
	return [padding === 6 ? "pss" : "pkcs1", saltLength, dsaEncoding === "ieee-p1363"]
}
const digestName = (algorithm) => {
	if (algorithm === null || algorithm === undefined) return ""
	validateString(algorithm, "algorithm")
	return algorithm
}
const later = (f, args, callback, finish) => {
	validateFunction(callback, "callback")
	callbackLast(go[f].async(...args).then((r) => finish(check(r))), callback)
}
function sign(algorithm, data, key, callback) {
	if (!key) throw Object.assign(new Error("No key provided to sign"), { code: "ERR_CRYPTO_SIGN_KEY_REQUIRED" })
	const args = [handleOf(readKey(key, "private")), digestName(algorithm), bytes(data, "data"), ...signOptions(key)]
	return callback === undefined ? dataOf(go.keySign(...args)) : later("keySign", args, callback, dataOf)
}
function verify(algorithm, data, key, signature, callback) {
	const args = [handleOf(readKey(key, "public")), digestName(algorithm), bytes(data, "data"), ...signOptions(key), bytes(signature, "signature")]
	return callback === undefined ? check(go.keyVerify(...args)).ok : later("keyVerify", args, callback, (r) => r.ok)
}

const gather = {
	update(data, encoding) {
		const b = bytes(data, "data", encoding)
		this[kState].parts.push(Buffer.from(ArrayBuffer.isView(b) ? new Uint8Array(b.buffer, b.byteOffset, b.byteLength) : new Uint8Array(b)))
		return this
	},
}
const digests = (self, algorithm) => {
	validateString(algorithm, "algorithm")
	try { hashNew(algorithm) } catch { throw Object.assign(new TypeError("Invalid digest: " + algorithm), { code: "ERR_CRYPTO_INVALID_DIGEST" }) }
	hidden(self, { algorithm, parts: [], done: false })
}
const collected = (s, what) => {
	if (s.done) throw stateError(what)
	s.done = true
	return Buffer.concat(s.parts)
}
function Sign(algorithm) {
	if (!(this instanceof Sign)) return new Sign(algorithm)
	digests(this, algorithm)
}
Object.assign(Sign.prototype, gather, {
	sign(key, encoding) { return output(sign(this[kState].algorithm, collected(this[kState], "sign"), key), encoding) },
})
function Verify(algorithm) {
	if (!(this instanceof Verify)) return new Verify(algorithm)
	digests(this, algorithm)
}
Object.assign(Verify.prototype, gather, {
	verify(key, signature, encoding) { return verify(this[kState].algorithm, collected(this[kState], "verify"), key, bytes(signature, "signature", encoding)) },
})
for (const Class of [Sign, Verify]) lazyStream(Class, { write: gather.update, writeOnly: true })

// ---- RSA encryption ----

const rsa = (op, what) => (key, buffer) => {
	const o = key !== null && typeof key === "object" && !isKey(key) && !ArrayBuffer.isView(key) ? key : {}
	const padding = o.padding ?? (op === "publicEncrypt" || op === "privateDecrypt" ? 4 : 1)
	if (![1, 4].includes(padding)) throw new ERR_INVALID_ARG_VALUE("options.padding", padding)
	let k = readKey(key, what)
	return dataOf(go.rsaCrypt(op, handleOf(k), padding === 4 ? "oaep" : "pkcs1", o.oaepHash ?? "", o.oaepLabel === undefined ? null : bytes(o.oaepLabel, "options.oaepLabel"), bytes(buffer, "buffer", o.encoding)))
}

// ---- making keys ----

const curveOf = (name) => { validateString(name, "options.namedCurve"); return name }
const pairArgs = (type, options) => {
	validateString(type, "type")
	switch (type) {
	case "rsa": case "rsa-pss":
		validateInteger(options?.modulusLength, "options.modulusLength", 0)
		return ["rsa", options.modulusLength, options.publicExponent ?? 65537, ""]
	case "ec": return ["ec", 0, 0, curveOf(options?.namedCurve)]
	case "ed25519": case "x25519": return [type, 0, 0, ""]
	}
	throw new ERR_INVALID_ARG_VALUE("type", type, "must be a supported key type")
}
const pairOf = (r, options) => {
	check(r)
	const out = { publicKey: make(r.public), privateKey: make(r.key) }
	for (const k of ["publicKey", "privateKey"]) if (options?.[k + "Encoding"]) out[k] = out[k].export(options[k + "Encoding"])
	return out
}
const generateKeyPairSync = (type, options) => pairOf(go.keyGenerate(...pairArgs(type, options)), options)
function generateKeyPair(type, options, callback) {
	if (typeof options === "function") { callback = options; options = undefined }
	const args = pairArgs(type, options)
	validateFunction(callback, "callback")
	go.keyGenerate.async(...args).then((r) => pairOf(r, options)).then(({ publicKey, privateKey }) => queueMicrotask(() => callback(null, publicKey, privateKey)), (e) => queueMicrotask(() => callback(e)))
}
Object.defineProperty(generateKeyPair, Symbol.for("nodejs.util.promisify.custom"), { value: async (type, options) => pairOf(await go.keyGenerate.async(...pairArgs(type, options)), options) })
function generateKeySync(type, options) {
	if (type !== "hmac" && type !== "aes") throw new ERR_INVALID_ARG_VALUE("type", type, "must be a supported key type")
	validateInteger(options?.length, "options.length", 8, 2 ** 26)
	if (type === "aes" && ![128, 192, 256].includes(options.length)) throw new ERR_INVALID_ARG_VALUE("options.length", options.length, "must be one of: 128, 192, 256")
	return secret(random(Math.floor(options.length / 8)))
}
function generateKey(type, options, callback) {
	validateFunction(callback, "callback")
	callbackLast(Promise.resolve(generateKeySync(type, options)), callback)
}

// ---- key agreement ----

function diffieHellman(options) {
	const { privateKey, publicKey } = options ?? {}
	if (!isKey(privateKey)) throw new ERR_INVALID_ARG_VALUE("options.privateKey", privateKey)
	if (!isKey(publicKey)) throw new ERR_INVALID_ARG_VALUE("options.publicKey", publicKey)
	return dataOf(go.keyAgree(handleOf(privateKey), handleOf(publicKey)))
}
const curveSizes = { prime256v1: 32, "p-256": 32, secp256r1: 32, secp384r1: 48, "p-384": 48, secp521r1: 66, "p-521": 66, secp224r1: 28 }
class ECDH {
	#curve
	#size
	#key
	constructor(curve) {
		validateString(curve, "curve")
		this.#size = curveSizes[curve.toLowerCase()]
		if (!this.#size) throw Object.assign(new TypeError("Invalid EC curve name"), { code: "ERR_CRYPTO_INVALID_CURVE" })
		this.#curve = curve
	}
	#need() {
		if (!this.#key) throw Object.assign(new Error("Failed to get ECDH private key"), { code: "ERR_CRYPTO_ECDH_INVALID_PRIVATE_KEY" })
		return this.#key
	}
	generateKeys(encoding, format) { this.#key = generateKeyPairSync("ec", { namedCurve: this.#curve }).privateKey; return this.getPublicKey(encoding, format) }
	computeSecret(other, inputEncoding, outputEncoding) {
		let r
		try { r = check(go.keyRead("raw", this.#curve, bytes(other, "otherPublicKey", inputEncoding), null, false)) } catch { throw Object.assign(new Error("Public key is not valid for specified curve"), { code: "ERR_CRYPTO_ECDH_INVALID_PUBLIC_KEY" }) }
		return output(dataOf(go.keyAgree(handleOf(this.#need()), r.key)), outputEncoding)
	}
	getPrivateKey(encoding) { return output(dataOf(go.keyWrite(handleOf(this.#need()), "raw", "", "", null)), encoding) }
	getPublicKey(encoding, format = "uncompressed") {
		const b = dataOf(go.keyWrite(handleOf(publicOf(this.#need())), "raw", "", "", null))
		return output(format === "compressed" ? Buffer.concat([Buffer.from([2 + (b.at(-1) & 1)]), b.subarray(1, 1 + this.#size)]) : b, encoding)
	}
	setPrivateKey(key, encoding) {
		const b = Buffer.from(bytes(key, "key", encoding)), raw = Buffer.alloc(this.#size)
		b.copy(raw, Math.max(0, this.#size - b.length))
		this.#key = make(call("keyRead", "raw", this.#curve, raw, null, true).key)
		return this
	}
}

module.exports = {
	pbkdf2, pbkdf2Sync, hkdf, hkdfSync, scrypt, scryptSync,
	createHash: (algorithm) => new Hash(algorithm), createHmac: (algorithm, key) => new Hmac(algorithm, key),
	Hash, Hmac,
	hash: (algorithm, data, encoding = "hex") => new Hash(algorithm).update(data).digest(encoding),
	getHashes: () => names(),
	randomBytes, rng: randomBytes, pseudoRandomBytes: randomBytes, randomFill, randomFillSync, randomInt,
	randomUUID: () => webcrypto.randomUUID(),
	getRandomValues: (view) => webcrypto.getRandomValues(view),
	timingSafeEqual, webcrypto, subtle: webcrypto.subtle, constants,
	KeyObject, createSecretKey: (key, encoding) => secret(bytes(key, "key", encoding)),
	createPrivateKey(key) {
		if (isKey(key)) throw new ERR_INVALID_ARG_TYPE("key", ["string", "ArrayBuffer", "Buffer", "TypedArray", "DataView", "Object"], key)
		return readKey(key, "private")
	}, createPublicKey: (key) => publicOf(readKey(key, "public")),
	Cipheriv, Decipheriv, createCipheriv: (...args) => new Cipheriv(...args), createDecipheriv: (...args) => new Decipheriv(...args), getCipherInfo,
	Sign, Verify, createSign: (algorithm) => new Sign(algorithm), createVerify: (algorithm) => new Verify(algorithm), sign, verify,
	publicEncrypt: rsa("publicEncrypt", "public"), privateDecrypt: rsa("privateDecrypt", "private"), privateEncrypt: rsa("privateEncrypt", "private"), publicDecrypt: rsa("publicDecrypt", "public"),
	generateKeyPair, generateKeyPairSync, generateKey, generateKeySync,
	ECDH, createECDH: (curve) => new ECDH(curve), diffieHellman,
	getCiphers: () => ["cbc", "ctr", "ecb", "gcm"].flatMap((m) => [128, 192, 256].map((n) => "aes-" + n + "-" + m)).concat("chacha20-poly1305").sort(),
	getCurves: () => ["prime256v1", "secp224r1", "secp384r1", "secp521r1"],
}
for (const name of ["createDiffieHellman", "createDiffieHellmanGroup", "getDiffieHellman"]) module.exports[name] = require("internal/stub").unavailable("crypto." + name)
