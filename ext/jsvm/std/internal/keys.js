// Keys and what is done with them, over stdkeys.go and stdcipher.go: shared by Node's crypto and crypto.subtle.
"use strict"
const { Buffer } = require("buffer")
const { codes: { ERR_INVALID_ARG_TYPE, ERR_INVALID_ARG_VALUE } } = require("internal/errors")
const { isAnyArrayBuffer } = require("internal/types")
const toBuffer = native("toBuffer"), keyInfo = native("keyInfo"), keyEqual = native("keyEqual")
const go = Object.fromEntries(["keyRead", "keyWrite", "keyPublic", "keySign", "keyVerify", "rsaCrypt", "keyAgree", "cipherAll"].map((n) => [n, native(n)]))
go.keyGenerate = native("keyGenerate")

const check = (r) => {
	if (r.message === "" && r.code === "") return r
	const Base = /KEYLEN$|^ERR_OUT_OF/.test(r.code) ? RangeError : /^ERR_CRYPTO_INVALID|^ERR_INVALID/.test(r.code) ? TypeError : Error
	const e = new Base(r.message)
	if (r.code) e.code = r.code
	throw e
}
const dataOf = (r) => Buffer.from(toBuffer(check(r).data))
const call = (name, ...args) => check(go[name](...args))
const bytes = (v, name, encoding = "utf8") => {
	if (typeof v === "string") return Buffer.from(v, encoding === "buffer" ? "utf8" : encoding)
	if (ArrayBuffer.isView(v) || isAnyArrayBuffer(v)) return v
	throw new ERR_INVALID_ARG_TYPE(name, ["string", "ArrayBuffer", "Buffer", "TypedArray", "DataView"], v)
}

const nodeCurves = { "P-224": "secp224r1", "P-256": "prime256v1", "P-384": "secp384r1", "P-521": "secp521r1" }
let handleOf, make

class KeyObject {
	#handle
	#info
	static {
		handleOf = (k) => k.#handle
		make = (handle) => {
			const info = keyInfo(handle)
			const k = new { secret: SecretKeyObject, public: PublicKeyObject, private: PrivateKeyObject }[info[0]](make)
			k.#handle = handle
			k.#info = info
			return k
		}
	}
	constructor(token) { if (token !== make) throw new ERR_INVALID_ARG_VALUE("type", token) }
	static from(key) {
		const { handleOfCryptoKey } = require("internal/subtle")
		const h = handleOfCryptoKey(key)
		if (!h) throw new ERR_INVALID_ARG_TYPE("key", "CryptoKey", key)
		return make(h)
	}
	get type() { return this.#info[0] }
	get symmetricKeySize() { return this.#info[0] === "secret" ? this.#info[2] : undefined }
	get asymmetricKeyType() { return this.#info[1] || undefined }
	get asymmetricKeyDetails() {
		const [, type, bits, curve, exponent] = this.#info
		return type === "rsa" ? { modulusLength: bits, publicExponent: BigInt(exponent) } : type === "ec" ? { namedCurve: nodeCurves[curve] } : type ? {} : undefined
	}
	equals(other) {
		if (!(other instanceof KeyObject)) throw new ERR_INVALID_ARG_TYPE("otherKeyObject", "KeyObject", other)
		return this.type === other.type && this.asymmetricKeyType === other.asymmetricKeyType && keyEqual(this.#handle, other.#handle)
	}
	export(options = {}) {
		if (options === null || typeof options !== "object") throw new ERR_INVALID_ARG_TYPE("options", "Object", options)
		const { format, type, cipher, passphrase } = options
		if (format === "jwk") return JSON.parse(dataOf(go.keyWrite(this.#handle, "jwk", "", "", null)).toString())
		if (this.type === "secret") {
			if (format !== undefined && format !== "buffer") throw new ERR_INVALID_ARG_VALUE("options.format", format)
			return dataOf(go.keyWrite(this.#handle, "raw", "", "", null))
		}
		if (format !== "pem" && format !== "der") throw new ERR_INVALID_ARG_VALUE("options.format", format)
		if (!(this.type === "public" ? ["spki", "pkcs1"] : ["pkcs8", "pkcs1", "sec1"]).includes(type)) throw new ERR_INVALID_ARG_VALUE("options.type", type)
		const b = dataOf(go.keyWrite(this.#handle, format, type, cipher ?? "", passphrase === undefined ? null : bytes(passphrase, "options.passphrase")))
		return format === "pem" ? b.toString() : b
	}
	toCryptoKey(algorithm, extractable, usages) { return require("internal/subtle").fromHandle(this.#handle, algorithm, extractable, usages) }
	get [Symbol.toStringTag]() { return "KeyObject" }
}
class SecretKeyObject extends KeyObject {}
class PublicKeyObject extends KeyObject {}
class PrivateKeyObject extends KeyObject {}

const isKey = (v) => v instanceof KeyObject
const secret = (b) => make(check(go.keyRead("raw", "secret", b, null, false)).key)

// readKey takes a key in any form Node does, for what: "private", or "public" (a private key does, for its public half)
const readKey = (input, what, name = "key") => {
	const cryptoKey = (v) => typeof CryptoKey === "function" && v instanceof CryptoKey
	let k = input, options = {}
	if (k !== null && typeof k === "object" && !isKey(k) && !cryptoKey(k) && !ArrayBuffer.isView(k) && !isAnyArrayBuffer(k)) {
		options = k
		k = k.key
	}
	if (cryptoKey(k)) k = KeyObject.from(k)
	if (isKey(k)) {
		if (k.type === "secret" || what === "private" && k.type !== "private") {
			throw Object.assign(new TypeError("Invalid key object type " + k.type + ", expected " + (what === "private" ? "private" : "private or public") + "."), { code: "ERR_CRYPTO_INVALID_KEY_OBJECT_TYPE" })
		}
		return k
	}
	let { format = "pem", type = "", passphrase, encoding } = options
	if (format === "jwk") k = JSON.stringify(k)
	else if (typeof k !== "string" && !ArrayBuffer.isView(k) && !isAnyArrayBuffer(k)) throw new ERR_INVALID_ARG_TYPE(name, ["string", "ArrayBuffer", "Buffer", "TypedArray", "DataView", "KeyObject", "CryptoKey"], k)
	const isPrivate = what === "private" || ["pkcs8", "sec1"].includes(type)
	const key = make(check(go.keyRead(format, type, bytes(k, name, encoding), passphrase === undefined || passphrase === null ? null : bytes(passphrase, "passphrase"), isPrivate)).key)
	if (what === "private" && key.type !== "private") throw Object.assign(new Error("Failed to read private key"), { code: "ERR_OSSL_UNSUPPORTED" })
	return key
}
const publicOf = (k) => (k.type === "public" ? k : make(call("keyPublic", handleOf(k)).key))

module.exports = { KeyObject, SecretKeyObject, PublicKeyObject, PrivateKeyObject, isKey, secret, readKey, publicOf, handleOf, make, go, check, call, dataOf, bytes }
