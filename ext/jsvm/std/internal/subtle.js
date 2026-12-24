// crypto.subtle (Web Cryptography API), over the same keys as Node's crypto.
"use strict"
const { DOMException, codes: { ERR_ILLEGAL_CONSTRUCTOR } } = require("internal/errors")
const { isAnyArrayBuffer } = require("internal/types")
const { Buffer } = require("buffer")
const { go, dataOf } = require("internal/keys")
const keyInfo = native("keyInfo"), hashNew = native("hashNew"), hashUpdate = native("hashUpdate"), hashSum = native("hashSum")
const random = native("randomBytes"), sameBytes = native("timingSafeEqual"), derive = native("kdf"), toBuffer = native("toBuffer")

const fail = (name, message) => new DOMException(message, name)
const unsupported = (what = "Unrecognized algorithm name") => fail("NotSupportedError", what)
// what the caller passed is copied before anything is awaited
const bytesOf = (v, name) => {
	if (ArrayBuffer.isView(v)) return new Uint8Array(v.buffer.slice(v.byteOffset, v.byteOffset + v.byteLength))
	if (isAnyArrayBuffer(v)) return new Uint8Array(v.slice(0))
	throw new TypeError(name + " must be a buffer")
}
const plain = (b) => b.buffer.slice(b.byteOffset, b.byteOffset + b.length)

const hashes = { "SHA-1": 160, "SHA-256": 256, "SHA-384": 384, "SHA-512": 512, "SHA3-256": 256, "SHA3-384": 384, "SHA3-512": 512 }
const names = ["AES-CBC", "AES-CTR", "AES-GCM", "AES-KW", "HMAC", "RSASSA-PKCS1-v1_5", "RSA-PSS", "RSA-OAEP", "ECDSA", "ECDH", "Ed25519", "X25519", "HKDF", "PBKDF2", "ChaCha20-Poly1305", ...Object.keys(hashes)]
const byLower = Object.fromEntries(names.map((n) => [n.toLowerCase(), n]))
const algorithmOf = (a) => {
	const o = typeof a === "string" ? { name: a } : { ...a }
	if (a !== null && typeof a === "object") for (const k in a) o[k] = a[k]
	if (o.name === undefined) throw new TypeError("Algorithm: name is missing")
	o.name = byLower[String(o.name).toLowerCase()]
	if (!o.name) throw unsupported()
	return o
}
const hashOf = (h) => {
	if (h === undefined) throw new TypeError("hash is missing")
	const { name } = algorithmOf(h)
	if (!hashes[name]) throw unsupported()
	return name
}

// what each algorithm's keys may do
const usagesOf = {
	"AES-CBC": ["encrypt", "decrypt", "wrapKey", "unwrapKey"], "AES-KW": ["wrapKey", "unwrapKey"], HMAC: ["sign", "verify"],
	"RSASSA-PKCS1-v1_5": { public: ["verify"], private: ["sign"] }, "RSA-OAEP": { public: ["encrypt", "wrapKey"], private: ["decrypt", "unwrapKey"] },
	ECDH: { public: [], private: ["deriveKey", "deriveBits"] }, HKDF: ["deriveKey", "deriveBits"],
}
Object.assign(usagesOf, {
	"AES-CTR": usagesOf["AES-CBC"], "AES-GCM": usagesOf["AES-CBC"], "ChaCha20-Poly1305": usagesOf["AES-CBC"], "RSA-PSS": usagesOf["RSASSA-PKCS1-v1_5"], ECDSA: usagesOf["RSASSA-PKCS1-v1_5"],
	Ed25519: usagesOf["RSASSA-PKCS1-v1_5"], X25519: usagesOf.ECDH, PBKDF2: usagesOf.HKDF,
})
const order = ["encrypt", "decrypt", "sign", "verify", "deriveKey", "deriveBits", "wrapKey", "unwrapKey"]

let make, inside
class CryptoKey {
	#k
	static {
		make = (handle, type, algorithm, extractable, usages) => {
			return new CryptoKey(make, { handle, type, algorithm, extractable: type === "public" || !!extractable, usages: order.filter((u) => usages.includes(u)) })
		}
		inside = (k) => (k !== null && typeof k === "object" && #k in k ? k.#k : undefined)
	}
	constructor(token, k) {
		if (token !== make) throw new ERR_ILLEGAL_CONSTRUCTOR()
		this.#k = k
	}
	get type() { return this.#k.type }
	get extractable() { return this.#k.extractable }
	get algorithm() { return this.#k.algorithm }
	get usages() { return this.#k.usages }
	[Symbol.for("nodejs.util.inspect.custom")](depth, options) {
		const { type, extractable, algorithm, usages } = this
		return depth < 0 ? this : "CryptoKey " + require("util").inspect({ type, extractable, algorithm, usages }, { ...options, depth: options.depth === null ? null : options.depth - 1 })
	}
	get [Symbol.toStringTag]() { return "CryptoKey" }
}
const keyOf = (k, algorithm, usage) => {
	const i = inside(k)
	if (!i) throw new TypeError("key is not a CryptoKey")
	if (algorithm && i.algorithm.name !== algorithm.name) throw fail("InvalidAccessError", "Key algorithm mismatch")
	if (usage && !i.usages.includes(usage)) throw fail("InvalidAccessError", "Unable to use this key to " + usage)
	return i
}
const checkUsages = (name, type, usages) => {
	const allowed = Array.isArray(usagesOf[name]) ? usagesOf[name] : usagesOf[name][type === "secret" ? "private" : type]
	usages = [...usages].map(String)
	for (const u of usages) if (!order.includes(u)) throw new TypeError("'" + u + "' is not a valid key usage")
	if (!usages.every((u) => allowed.includes(u))) throw fail("SyntaxError", "Unsupported key usage for a " + name + " key")
	if (type !== "public" && !usages.length) throw fail("SyntaxError", "Usages cannot be empty when importing or generating a " + type + " key.")
	return usages
}

const result = (r, name = "OperationError", message = "The operation failed for an operation-specific reason") => {
	if (r.code !== "" || r.message !== "") throw r.code === "ERR_CRYPTO_UNSUPPORTED_OPERATION" ? unsupported(r.message) : new DOMException(message, { name, cause: new Error(r.message) })
	return r
}
const bufferOf = (r) => plain(dataOf(result(r)))

// ---- keys ----

const curves = ["P-256", "P-384", "P-521"]
const aesLength = (n) => {
	if (![128, 192, 256].includes(n)) throw fail("OperationError", "Invalid key length")
	return n
}
const hmacBlock = (hash) => (hash.startsWith("SHA3") ? { 256: 1088, 384: 832, 512: 576 }[hashes[hash]] : hashes[hash] > 256 ? 1024 : 512)

// describe is the algorithm a key carries
const describe = (a, handle) => {
	const [, type, size, curve, exponent] = keyInfo(handle)
	const wrong = () => fail("DataError", "Invalid key type")
	switch (a.name) {
	case "HMAC": return { name: a.name, length: a.length ?? size * 8, hash: { name: hashOf(a.hash) } }
	case "HKDF": case "PBKDF2": return { name: a.name }
	case "ChaCha20-Poly1305": if (size !== 32) throw fail("DataError", "Invalid key length"); return { name: a.name }
	case "ECDSA": case "ECDH":
		if (type !== "ec") throw wrong()
		if (a.namedCurve !== undefined && a.namedCurve !== curve) throw fail("DataError", "Named curve mismatch")
		return { name: a.name, namedCurve: curve }
	case "Ed25519": case "X25519": if (type !== a.name.toLowerCase()) throw wrong(); return { name: a.name }
	}
	if (a.name.startsWith("RSA")) {
		if (type !== "rsa") throw wrong()
		let e = exponent.toString(16)
		return { name: a.name, modulusLength: size, publicExponent: Uint8Array.fromHex(e.length % 2 ? "0" + e : e), hash: { name: hashOf(a.hash) } }
	}
	if (type !== "" || ![16, 24, 32].includes(size)) throw fail("DataError", "Invalid key length")
	return { name: a.name, length: size * 8 }
}
const isSecret = (name) => Array.isArray(usagesOf[name])
const jwkAlg = (a) => {
	const h = a.hash?.name.slice(-3).replace("A-1", "1"), n = (a.hash?.name === "SHA-1" ? "1" : h)
	switch (a.name) {
	case "HMAC": return "HS" + n
	case "RSASSA-PKCS1-v1_5": return "RS" + n
	case "RSA-PSS": return "PS" + n
	case "RSA-OAEP": return n === "1" ? "RSA-OAEP" : "RSA-OAEP-" + n
	case "Ed25519": return "Ed25519"
	}
	return a.name.startsWith("AES-") ? "A" + a.length + a.name.slice(4) : undefined
}

function importSync(format, data, a, extractable, usages) {
	const secret = isSecret(a.name)
	let r, type
	if (a.name.startsWith("EC") && !curves.includes(a.namedCurve)) throw unsupported("Unrecognized namedCurve")
	if (format === "jwk") {
		if (data === null || typeof data !== "object" || ArrayBuffer.isView(data)) throw new TypeError("keyData must be a JSON Web Key")
		if (data.kty === undefined) throw fail("DataError", "Invalid keyData")
		if (data.ext === false && extractable) throw fail("DataError", "JWK \"ext\" Parameter and extractable mismatch")
		if (data.key_ops !== undefined && ![...usages].every((u) => data.key_ops.includes(u))) throw fail("DataError", "Key operations and usage mismatch")
		const kty = secret ? "oct" : a.name.startsWith("RSA") ? "RSA" : a.name.startsWith("EC") ? "EC" : "OKP"
		if (data.kty !== kty) throw fail("DataError", "Invalid JWK \"kty\" Parameter")
		if (kty === "OKP" && data.crv !== a.name || kty === "EC" && data.crv !== a.namedCurve) throw fail("DataError", "JWK \"crv\" Parameter and algorithm name mismatch")
		type = secret ? "secret" : data.d === undefined ? "public" : "private"
		r = go.keyRead("jwk", "", Buffer.from(JSON.stringify(data)), null, false)
	} else {
		data = bytesOf(data, "keyData")
		if (format === "raw" || format === "raw-secret" || format === "raw-public") {
			if (!secret && a.name.startsWith("RSA")) throw unsupported("Unable to import RSA key with format raw")
			type = secret ? "secret" : "public"
			r = go.keyRead("raw", secret ? "secret" : a.namedCurve ?? a.name, data, null, false)
		} else if ((format === "spki" || format === "pkcs8") && !secret) {
			type = format === "spki" ? "public" : "private"
			r = go.keyRead("der", format, data, null, type === "private")
		} else if (["spki", "pkcs8"].includes(format)) throw unsupported("Unable to import " + a.name + " key with format " + format)
		else throw new TypeError("'" + format + "' is not a valid key format")
	}
	const handle = result(r, "DataError", "Invalid keyData").key
	const algorithm = describe(a, handle)
	if (a.name === "HMAC" && !keyInfo(handle)[2]) throw fail("DataError", "Zero-length key is not supported")
	if ((a.name === "HKDF" || a.name === "PBKDF2") && extractable) throw fail("SyntaxError", a.name + " keys are not extractable")
	if (format === "jwk" && data.alg !== undefined && jwkAlg(algorithm) && data.alg !== jwkAlg(algorithm) && !(a.name === "Ed25519" && data.alg === "EdDSA")) throw fail("DataError", "JWK \"alg\" does not match the requested algorithm")
	return make(handle, type, algorithm, extractable, checkUsages(a.name, type, usages))
}

function exportSync(format, key) {
	const k = keyOf(key)
	if (!k.extractable) throw fail("InvalidAccessError", "key is not extractable")
	const bad = () => unsupported("Unable to export " + k.algorithm.name + " " + k.type + " key using " + format + " format")
	if (format === "jwk") {
		const j = JSON.parse(dataOf(result(go.keyWrite(k.handle, "jwk", "", "", null))).toString())
		const alg = jwkAlg(k.algorithm)
		return { ...j, key_ops: [...k.usages], ext: k.extractable, ...(alg ? { alg } : {}) }
	}
	if (format.startsWith("raw")) {
		if (k.type === "private" || k.algorithm.name.startsWith("RSA")) throw bad()
		return bufferOf(go.keyWrite(k.handle, "raw", "", "", null))
	}
	if (format !== (k.type === "public" ? "spki" : k.type === "private" ? "pkcs8" : "")) {
		if (format !== "spki" && format !== "pkcs8") throw new TypeError("'" + format + "' is not a valid key format")
		throw bad()
	}
	return bufferOf(go.keyWrite(k.handle, "der", format, "", null))
}

const generate = async (a, extractable, usages) => {
	const { name } = a
	if (isSecret(name)) {
		if (name === "HKDF" || name === "PBKDF2") throw unsupported()
		let bits = name === "ChaCha20-Poly1305" ? 256 : a.length
		if (name === "HMAC") bits ??= hmacBlock(hashOf(a.hash))
		else if (name !== "ChaCha20-Poly1305") aesLength(bits)
		if (!(bits > 0)) throw fail("OperationError", "Zero-length key is not supported")
		usages = checkUsages(name, "secret", usages)
		const handle = result(go.keyRead("raw", "secret", new Uint8Array(random(Math.ceil(bits / 8))), null, false)).key
		return make(handle, "secret", describe(a, handle), extractable, usages)
	}
	usages = [...usages].map(String)
	const all = [...usagesOf[name].public, ...usagesOf[name].private]
	if (!usages.every((u) => all.includes(u))) throw fail("SyntaxError", "Unsupported key usage for a " + name + " key")
	const mine = (t) => usages.filter((u) => usagesOf[name][t].includes(u))
	if (!mine("private").length) throw fail("SyntaxError", "Usages cannot be empty when creating a key.")
	let args
	if (name.startsWith("RSA")) {
		hashOf(a.hash)
		args = ["rsa", a.modulusLength, Number("0x" + bytesOf(a.publicExponent, "publicExponent").toHex()), ""]
	} else if (name.startsWith("EC")) {
		if (!curves.includes(a.namedCurve)) throw unsupported("Unrecognized namedCurve")
		args = ["ec", 0, 0, a.namedCurve]
	} else args = [name.toLowerCase(), 0, 0, ""]
	const r = result(await go.keyGenerate.async(...args))
	return { publicKey: make(r.public, "public", describe(a, r.public), true, mine("public")), privateKey: make(r.key, "private", describe(a, r.key), extractable, mine("private")) }
}

// ---- operations ----

const goHash = (name) => name.toLowerCase().replace("sha-", "sha")
const crypt = async (a, k, data, encrypt) => {
	const { name } = a, bits = k.algorithm.length
	if (name === "RSA-OAEP") {
		return bufferOf(await go.rsaCrypt.async(encrypt ? "publicEncrypt" : "privateDecrypt", k.handle, "oaep", goHash(k.algorithm.hash.name), a.label === undefined ? null : bytesOf(a.label, "label"), data))
	}
	const run = async (cipher, iv, aad = null, tag = 0) => bufferOf(await go.cipherAll.async(cipher, k.handle, iv, data, aad, tag, encrypt))
	const iv = (what, size) => {
		const b = bytesOf(a[what], "algorithm." + what)
		if (size && b.length !== size) throw fail("OperationError", "algorithm." + what + " must contain exactly " + size + " bytes")
		return b
	}
	switch (name) {
	case "AES-CBC": return run("aes-" + bits + "-cbc", iv("iv", 16))
	case "AES-CTR":
		// Go counts in all 128 bits: the same unless the counter's own part runs over
		if (!(a.length > 0 && a.length <= 128)) throw fail("OperationError", "AES-CTR algorithm.length must be between 1 and 128")
		{
			const c = iv("counter", 16)
			const mask = (1n << BigInt(a.length)) - 1n, start = BigInt("0x" + c.toHex()) & mask, blocks = BigInt(Math.ceil(data.length / 16))
			if (blocks > mask + 1n) throw fail("OperationError", "The data is too long for the counter's length")
			const first = mask + 1n - start
			if (blocks <= first) return run("aes-" + bits + "-ctr", c)
			const cut = Number(first) * 16, rest = data.subarray(cut), back = (BigInt("0x" + c.toHex()) & ~mask).toString(16).padStart(32, "0")
			data = data.subarray(0, cut)
			const one = new Uint8Array(await run("aes-" + bits + "-ctr", c))
			data = rest
			const two = new Uint8Array(await run("aes-" + bits + "-ctr", Uint8Array.fromHex(back)))
			return plain(Buffer.concat([one, two]))
		}
	case "AES-GCM": case "ChaCha20-Poly1305": {
		const tag = a.tagLength ?? 128
		if (!(name === "AES-GCM" ? [32, 64, 96, 104, 112, 120, 128] : [128]).includes(tag)) throw fail("OperationError", tag + " is not a valid " + name + " tag length")
		return run(name === "AES-GCM" ? "aes-" + bits + "-gcm" : "chacha20-poly1305", iv("iv", name === "AES-GCM" ? 0 : 12), a.additionalData === undefined ? null : bytesOf(a.additionalData, "algorithm.additionalData"), tag / 8)
	}
	}
	throw unsupported()
}
const signArgs = (a, k, data) => {
	const hash = a.name === "ECDSA" ? hashOf(a.hash) : k.algorithm.hash?.name
	if (a.name === "RSA-PSS" && a.saltLength === undefined) throw new TypeError("algorithm.saltLength is missing")
	return [k.handle, hash ? goHash(hash) : "", data, a.name === "RSA-PSS" ? "pss" : "pkcs1", a.saltLength ?? 0, true]
}
const hmac = (k, data) => {
	const h = hashNew(goHash(k.algorithm.hash.name), dataOf(go.keyWrite(k.handle, "raw", "", "", null)))
	hashUpdate(h, data)
	return hashSum(h)
}
const signing = (a) => { if (!["HMAC", "RSASSA-PKCS1-v1_5", "RSA-PSS", "ECDSA", "Ed25519"].includes(a.name)) throw unsupported() }

const bitsFrom = async (a, k, length) => {
	if (a.name === "ECDH" || a.name === "X25519") {
		const other = inside(a.public)
		if (!other) throw new TypeError("algorithm.public is not a CryptoKey")
		if (other.type !== "public") throw fail("InvalidAccessError", "algorithm.public must be a public key")
		if (other.algorithm.name !== k.algorithm.name || other.algorithm.namedCurve !== k.algorithm.namedCurve) throw fail("InvalidAccessError", "Named curve mismatch")
		const b = bufferOf(await go.keyAgree.async(k.handle, other.handle))
		if (length === null || length === undefined) return b
		if (length > b.byteLength * 8) throw fail("OperationError", "derived bit length is too small")
		const out = b.slice(0, Math.ceil(length / 8))
		if (length % 8) new Uint8Array(out)[out.byteLength - 1] &= 0xff << (8 - length % 8)
		return out
	}
	if (length === null || length === undefined || length % 8) throw fail("OperationError", "length must be a multiple of 8")
	const hash = goHash(hashOf(a.hash)), secret = dataOf(go.keyWrite(k.handle, "raw", "", "", null)), salt = bytesOf(a.salt, "algorithm.salt")
	const none = new Uint8Array(0)
	if (a.name === "PBKDF2" && !(a.iterations > 0)) throw fail("OperationError", "iterations cannot be zero")
	if (!length) return none.buffer
	const r = a.name === "HKDF" ? await derive.async("hkdf", hash, secret, salt, bytesOf(a.info, "algorithm.info"), 0, 0, 0, length / 8)
		: await derive.async("pbkdf2", hash, secret, salt, none, a.iterations, 0, 0, length / 8)
	if (r.code) throw fail("OperationError", "The key's length is out of range")
	return toBuffer(r.data)
}

let real = false
class SubtleCrypto {
	constructor() { if (real) throw new ERR_ILLEGAL_CONSTRUCTOR() }
	async digest(algorithm, data) {
		const name = hashOf(algorithm)
		const h = hashNew(goHash(name))
		hashUpdate(h, ArrayBuffer.isView(data) || isAnyArrayBuffer(data) ? data : bytesOf(data, "data"))
		return hashSum(h)
	}
	async importKey(format, keyData, algorithm, extractable, keyUsages) { return importSync(String(format), keyData, algorithmOf(algorithm), extractable, keyUsages) }
	async exportKey(format, key) { return exportSync(String(format), key) }
	async generateKey(algorithm, extractable, keyUsages) { return generate(algorithmOf(algorithm), extractable, keyUsages) }
	async encrypt(algorithm, key, data) { const a = algorithmOf(algorithm); return crypt(a, keyOf(key, a, "encrypt"), bytesOf(data, "data"), true) }
	async decrypt(algorithm, key, data) { const a = algorithmOf(algorithm); return crypt(a, keyOf(key, a, "decrypt"), bytesOf(data, "data"), false) }
	async sign(algorithm, key, data) {
		const a = algorithmOf(algorithm)
		signing(a)
		const k = keyOf(key, a, "sign")
		data = bytesOf(data, "data")
		return a.name === "HMAC" ? hmac(k, data) : bufferOf(await go.keySign.async(...signArgs(a, k, data)))
	}
	async verify(algorithm, key, signature, data) {
		const a = algorithmOf(algorithm)
		signing(a)
		const k = keyOf(key, a, "verify")
		data = bytesOf(data, "data")
		signature = bytesOf(signature, "signature")
		if (a.name === "HMAC") {
			const mine = new Uint8Array(hmac(k, data))
			return mine.length === signature.length && sameBytes(mine, signature)
		}
		return result(await go.keyVerify.async(...signArgs(a, k, data), signature)).ok
	}
	async deriveBits(algorithm, baseKey, length = null) { const a = algorithmOf(algorithm); return bitsFrom(a, keyOf(baseKey, a, "deriveBits"), length) }
	async deriveKey(algorithm, baseKey, derivedKeyType, extractable, keyUsages) {
		const a = algorithmOf(algorithm), to = algorithmOf(derivedKeyType)
		const k = keyOf(baseKey, a, "deriveKey")
		const length = to.name.startsWith("AES-") ? aesLength(to.length) : to.name === "HMAC" ? to.length ?? hmacBlock(hashOf(to.hash)) : to.name === "ChaCha20-Poly1305" ? 256 : null
		return importSync("raw", await bitsFrom(a, k, length), to, extractable, keyUsages)
	}
	async wrapKey(format, key, wrappingKey, wrapAlgorithm) {
		const a = algorithmOf(wrapAlgorithm), k = keyOf(wrappingKey, a, "wrapKey")
		let data = exportSync(String(format), key)
		data = format === "jwk" ? new Uint8Array(Buffer.from(JSON.stringify(data))) : new Uint8Array(data)
		return a.name === "AES-KW" ? bufferOf(go.cipherAll("aes-kw", k.handle, null, data, null, 0, true)) : crypt(a, k, data, true)
	}
	async unwrapKey(format, wrappedKey, unwrappingKey, unwrapAlgorithm, unwrappedKeyAlgorithm, extractable, keyUsages) {
		const a = algorithmOf(unwrapAlgorithm), k = keyOf(unwrappingKey, a, "unwrapKey"), to = algorithmOf(unwrappedKeyAlgorithm)
		const wrapped = bytesOf(wrappedKey, "wrappedKey")
		let data = a.name === "AES-KW" ? bufferOf(go.cipherAll("aes-kw", k.handle, null, wrapped, null, 0, false)) : await crypt(a, k, wrapped, false)
		if (format === "jwk") {
			try { data = JSON.parse(Buffer.from(data).toString()) } catch { throw fail("DataError", "Invalid wrapped JWK key") }
		}
		return importSync(String(format), data, to, extractable, keyUsages)
	}
	get [Symbol.toStringTag]() { return "SubtleCrypto" }
}
const subtle = new SubtleCrypto()
real = true

module.exports = {
	subtle, SubtleCrypto, CryptoKey,
	handleOfCryptoKey: (k) => inside(k)?.handle,
	fromHandle(handle, algorithm, extractable, usages) {
		const a = algorithmOf(algorithm)
		return make(handle, keyInfo(handle)[0], describe(a, handle), extractable, usages)
	},
}
