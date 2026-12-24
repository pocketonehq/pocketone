// Keys, signatures, ciphers and crypto.subtle: like cases.cjs, checked against Node's own output (crypto.golden).
// keys.json holds test keys, and signatures and encrypted text Node made with them.
"use strict"
const out = globalThis.__print ?? ((s) => console.log(s))
const util = require("util"), c = require("node:crypto"), keys = require("./keys.json")
const { text, buffer } = require("stream/consumers")
const show = (v) => (typeof v === "string" ? JSON.stringify(v) : util.inspect(v, { depth: 5, breakLength: Infinity, compact: 10, sorted: true }))
const cases = []
const t = (name, f) => cases.push([name, f])
const data = Buffer.from("the data"), b64 = (s) => Buffer.from(s, "base64")
const failed = (f) => { try { f(); return "ok" } catch (e) { return e.name + " " + e.code } }
const failedAsync = async (f) => { try { await f(); return "ok" } catch (e) { return e.name.replace("Exception", "Error") } }

t("private keys", () => ["rsa", "rsa1", "ec", "ec384", "ec521", "sec1", "ed", "x"].map((n) => { const k = c.createPrivateKey(keys[n]); return [k.type, k.asymmetricKeyType, k.asymmetricKeyDetails, k.symmetricKeySize] }))
t("export", () => [["rsa", "pkcs8"], ["rsa1", "pkcs1"], ["ec", "pkcs8"], ["sec1", "sec1"], ["ed", "pkcs8"], ["x", "pkcs8"]].map(([n, type]) => c.createPrivateKey(keys[n]).export({ type, format: "pem" }) === keys[n]))
t("export public", () => ["rsaPub", "ecPub", "ec521Pub", "edPub", "xPub"].map((n) => c.createPublicKey(keys[n]).export({ type: "spki", format: "pem" }) === keys[n]))
t("public of private", () => ["rsa", "ec", "ed", "x"].map((n) => [c.createPublicKey(keys[n]).export({ type: "spki", format: "pem" }) === keys[n + "Pub"], c.createPublicKey(c.createPrivateKey(keys[n])).equals(c.createPublicKey(keys[n + "Pub"]))]))
t("encrypted", () => ["rsaEnc", "rsaOld"].map((n) => c.createPrivateKey({ key: keys[n], passphrase: "pw" }).equals(c.createPrivateKey(keys.rsa))))
t("encrypted errors", () => [failed(() => c.createPrivateKey(keys.rsaEnc)).startsWith("Error"), failed(() => c.createPrivateKey({ key: keys.rsaEnc, passphrase: "no" })).startsWith("Error")])
t("encrypt a key", () => { const p = c.createPrivateKey(keys.ec).export({ type: "pkcs8", format: "pem", cipher: "aes-256-cbc", passphrase: "x" }); return [p.split("\n")[0], c.createPrivateKey({ key: p, passphrase: "x" }).equals(c.createPrivateKey(keys.ec))] })
t("der", () => { const d = c.createPrivateKey(keys.ec).export({ type: "pkcs8", format: "der" }); return [Buffer.isBuffer(d), c.createPrivateKey({ key: d, format: "der", type: "pkcs8" }).equals(c.createPrivateKey(keys.ec))] })
t("jwk", () => ["rsa", "rsaPub", "ec", "ecPub", "ec521", "ed", "edPub", "x"].map((n) => { const k = n.endsWith("Pub") ? c.createPublicKey(keys[n]) : c.createPrivateKey(keys[n]); const j = k.export({ format: "jwk" }); return [j, (n.endsWith("Pub") ? c.createPublicKey : c.createPrivateKey)({ key: j, format: "jwk" }).equals(k)] }))
t("secret", () => { const k = c.createSecretKey("hello", "utf8"); return [k.type, k.symmetricKeySize, k.export(), k.export({ format: "jwk" }), k.equals(c.createSecretKey(Buffer.from("hello"))), k instanceof c.KeyObject, String(k)] })
t("key errors", () => [failed(() => c.createPrivateKey("nope")).startsWith("Error"), failed(() => c.createPrivateKey(5)), failed(() => c.createPublicKey(c.createSecretKey(data))), failed(() => c.createPrivateKey(c.createPublicKey(keys.rsaPub))), failed(() => c.createPrivateKey(keys.rsa).export({ format: "pem", type: "spki" })), failed(() => new c.KeyObject("x"))].map(String))
t("verify node's", () => [c.verify("sha256", data, keys.rsaPub, b64(keys.sigs.rsa)), c.verify("RSA-SHA256", data, { key: keys.rsaPub, padding: 6, saltLength: 32 }, b64(keys.sigs.pss)), c.verify("sha256", data, keys.ecPub, b64(keys.sigs.ec)), c.verify("sha384", data, { key: keys.ec384, dsaEncoding: "ieee-p1363" }, b64(keys.sigs.p1363)), c.verify("sha256", Buffer.from("x"), keys.rsaPub, b64(keys.sigs.rsa)), c.verify("sha256", data, keys.ecPub, Buffer.from("junk"))])
t("sign", () => [c.sign("sha256", data, keys.rsa).toString("base64") === keys.sigs.rsa, c.sign(null, data, keys.ed).toString("base64"), c.sign("sha256", data, { key: keys.ec, dsaEncoding: "ieee-p1363" }).length, c.verify(null, data, keys.edPub, c.sign(null, data, keys.ed)), c.verify("sha512", data, keys.ec521Pub, c.sign("sha512", data, keys.ec521))])
t("sign pss", () => [undefined, c.constants.RSA_PSS_SALTLEN_DIGEST, 20].map((saltLength) => { const o = { padding: c.constants.RSA_PKCS1_PSS_PADDING, saltLength }; return c.verify("sha512", data, { key: keys.rsaPub, ...o }, c.sign("sha512", data, { key: keys.rsa, ...o })) }))
t("sign callback", () => new Promise((r) => c.sign("sha256", data, keys.rsa, (e, s) => c.verify("sha256", data, keys.rsaPub, s, (e2, ok) => r([e, e2, ok])))))
t("createSign", () => { const s = c.createSign("RSA-SHA256").update("the ").update("data"); const sig = s.sign(keys.rsa, "base64"); return [sig === keys.sigs.rsa, c.createVerify("SHA256").update(data).verify(keys.rsaPub, sig, "base64"), failed(() => s.sign(keys.rsa))] })
t("createSign stream", async () => { const s = c.createSign("sha256"); s.write("the "); s.end("data"); await require("events").once(s, "finish"); return s.sign(keys.rsa, "base64") === keys.sigs.rsa })
t("sign errors", () => [failed(() => c.createSign("nope")), failed(() => c.sign("sha256", data, keys.rsaPub)).startsWith("Error"), failed(() => c.sign("sha256", data, null))])
t("rsa decrypt", () => [String(c.privateDecrypt({ key: keys.rsa, oaepHash: "sha256" }, b64(keys.oaep))), String(c.privateDecrypt(keys.rsa, c.publicEncrypt(keys.rsaPub, data))), String(c.publicDecrypt(keys.rsaPub, c.privateEncrypt(keys.rsa, data))), c.privateEncrypt(keys.rsa, data).toString("base64")])
t("rsa decrypt bad", () => failed(() => c.privateDecrypt(keys.rsa, Buffer.alloc(256))).startsWith("Error"))
t("ecdh", () => { const a = c.createECDH("prime256v1"), b = c.createECDH("prime256v1"); a.setPrivateKey("0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20", "hex"); b.generateKeys(); return [a.getPublicKey("hex"), a.getPublicKey("hex", "compressed"), a.getPrivateKey("hex"), a.computeSecret(b.getPublicKey()).equals(b.computeSecret(a.getPublicKey(null, "compressed")))] })
t("diffieHellman", () => [["x", "x2"], ["ec", "ec2"]].map(([a, b]) => c.diffieHellman({ privateKey: c.createPrivateKey(keys[a]), publicKey: c.createPublicKey(keys[b + "Pub"]) }).toString("hex")))
t("generate", async () => {
	const l = []
	for (const [type, o] of [["rsa", { modulusLength: 1024 }], ["ec", { namedCurve: "secp384r1" }], ["ed25519"], ["x25519"]]) { const k = c.generateKeyPairSync(type, o); l.push([k.publicKey.type, k.privateKey.asymmetricKeyType, k.privateKey.asymmetricKeyDetails]) }
	const p = await util.promisify(c.generateKeyPair)("ec", { namedCurve: "P-256", publicKeyEncoding: { type: "spki", format: "pem" }, privateKeyEncoding: { type: "pkcs8", format: "pem" } })
	return [...l, p.publicKey.split("\n")[0], p.privateKey.split("\n")[0], c.generateKeySync("aes", { length: 256 }).symmetricKeySize, c.generateKeySync("hmac", { length: 100 }).symmetricKeySize]
})
t("hmac key object", () => c.createHmac("sha256", c.createSecretKey(Buffer.from("k"))).update("x").digest("hex"))

const key = Buffer.from(Array.from({ length: 32 }, (_, i) => i)), iv = key.subarray(0, 16), long = "0123456789".repeat(9)
for (const [name, k, v] of [["aes-256-cbc", 32, 16], ["aes-128-cbc", 16, 16], ["aes-192-ctr", 24, 16], ["aes-256-ecb", 32, 0], ["aes-256-gcm", 32, 12], ["aes-128-gcm", 16, 12], ["chacha20-poly1305", 32, 12], ["AES-256-CBC", 32, 16]]) {
	t("cipher " + name, () => {
		const aead = /gcm|poly/.test(name), o = aead ? { authTagLength: 16 } : undefined, n = v ? iv.subarray(0, v) : null
		const e = c.createCipheriv(name, key.subarray(0, k), n, o)
		if (aead) e.setAAD(Buffer.from("aad"))
		const parts = [e.update(long.slice(0, 5)), e.update(long.slice(5, 40), "utf8", "hex"), e.update(long.slice(40)), e.final("hex")]
		const all = Buffer.concat(parts.map((x) => (typeof x === "string" ? Buffer.from(x, "hex") : x)))
		const d = c.createDecipheriv(name, key.subarray(0, k), n, o)
		if (aead) { d.setAAD(Buffer.from("aad")); d.setAuthTag(e.getAuthTag()) }
		const back = d.update(all.subarray(0, 33), null, "utf8") + d.update(all.subarray(33), undefined, "utf8") + d.final("utf8")
		return [parts.map((p) => p.length), all.toString("hex"), aead && e.getAuthTag().toString("hex"), back === long]
	})
}
t("cipher no padding", () => { const e = c.createCipheriv("aes-128-cbc", iv, iv).setAutoPadding(false); const x = e.update(iv, null, "hex") + e.final("hex"); const f = c.createCipheriv("aes-128-cbc", iv, iv).setAutoPadding(false); f.update("abc"); return [x, failed(() => f.final())] })
t("cipher errors", () => [failed(() => c.createCipheriv("nope", key, iv)), failed(() => c.createCipheriv("aes-256-cbc", iv, iv)), failed(() => c.createCipheriv("aes-256-cbc", key, Buffer.alloc(3))), failed(() => { const d = c.createDecipheriv("aes-256-cbc", key, iv); d.update(Buffer.alloc(16)); d.final() }), failed(() => { const d = c.createDecipheriv("aes-256-gcm", key, iv.subarray(4)); d.setAuthTag(Buffer.alloc(16)); d.update("x"); d.final() }), failed(() => c.createCipheriv("aes-256-cbc", key, iv).getAuthTag())])
t("gcm other nonce", () => { const e = c.createCipheriv("aes-256-gcm", key, iv); const x = Buffer.concat([e.update("hello"), e.final()]); const d = c.createDecipheriv("aes-256-gcm", key, iv); d.setAuthTag(e.getAuthTag()); return [x.toString("hex"), e.getAuthTag().toString("hex"), Buffer.concat([d.update(x), d.final()]).toString()] })
t("cipher stream", async () => { const e = c.createCipheriv("aes-256-cbc", key, iv); e.write("hello "); e.end("world"); const x = await buffer(e); return [x.toString("hex"), await text(require("stream").Readable.from([x]).pipe(c.createDecipheriv("aes-256-cbc", key, iv)))] })
t("hash stream", async () => { const h = c.createHash("sha256"); h.setEncoding("hex"); h.write("ab"); h.end("c"); const s = await text(h); const g = c.createHash("md5"); require("stream").Readable.from(["abc"]).pipe(g); await require("events").once(g, "finish"); return [s, g.digest("hex"), g instanceof c.Hash, c.createHash("md5") instanceof c.Hash, c.createHash("md5") instanceof c.Hmac] })
t("cipher info", () => [c.getCipherInfo("aes-256-cbc")?.keyLength, c.getCipherInfo("aes-256-gcm")?.ivLength, c.getCipherInfo("nope")])

// ---- crypto.subtle ----
const s = globalThis.crypto.subtle, hex = (b) => Buffer.from(b).toString("hex")
t("same", () => [c.webcrypto.subtle === s, c.subtle === s, String(s), typeof CryptoKey])
t("digest", async () => [hex(await s.digest("SHA-256", data)), hex(await s.digest({ name: "sha-1" }, data)), await failedAsync(() => s.digest("MD5", data)), await failedAsync(() => s.digest("SHA-256", "x"))])
t("subtle hmac", async () => { const k = await s.importKey("raw", key, { name: "HMAC", hash: "SHA-256" }, true, ["sign", "verify"]); const x = await s.sign("HMAC", k, data); return [k, hex(x), await s.verify("HMAC", k, x, data), await s.verify("HMAC", k, x, key), await s.exportKey("jwk", k)] })
for (const [name, extra] of [["AES-CBC", { iv }], ["AES-GCM", { iv: iv.subarray(4), additionalData: data }], ["AES-GCM", { iv, tagLength: 96 }], ["AES-CTR", { counter: Buffer.from("fffffffffffffffffffffffffffffffe", "hex"), length: 8 }]].filter((x) => x[1].tagLength !== 96 || true)) {
	t("subtle " + name, async () => { const k = await s.importKey("raw", key, name, false, ["encrypt", "decrypt"]); const x = await s.encrypt({ name, ...extra }, k, Buffer.from(long)); return [hex(x), Buffer.from(await s.decrypt({ name, ...extra }, k, x)).toString() === long, await failedAsync(() => s.exportKey("raw", k)), await failedAsync(() => s.decrypt({ name, ...extra }, k, data)) !== "ok" || name === "AES-CTR"] })
}
const pem = (n) => Buffer.from(keys[n].replace(/-----.*?-----|\n/g, ""), "base64")
t("subtle rsa", async () => {
	const l = []
	for (const [a, use] of [[{ name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" }, ["sign", "verify"]], [{ name: "RSA-PSS", hash: "SHA-256", saltLength: 32 }, ["sign", "verify"]], [{ name: "RSA-OAEP", hash: "SHA-256" }, ["decrypt", "encrypt"]]]) {
		const priv = await s.importKey("pkcs8", pem("rsa"), a, true, [use[0]]), pub = await s.importKey("spki", pem("rsaPub"), a, true, [use[1]])
		l.push(pub.algorithm, hex(await s.exportKey("pkcs8", priv)) === hex(pem("rsa")), (await s.exportKey("jwk", pub)).alg)
		if (use[0] === "sign") l.push(await s.verify(a, pub, await s.sign(a, priv, data), data), await s.verify(a, pub, b64(a.saltLength ? keys.sigs.pss : keys.sigs.rsa), data))
		else l.push(Buffer.from(await s.decrypt(a, priv, b64(keys.oaep))).toString(), Buffer.from(await s.decrypt(a, priv, await s.encrypt(a, pub, data))).toString())
	}
	return l
})
t("subtle ecdsa", async () => { const a = { name: "ECDSA", namedCurve: "P-384", hash: "SHA-384" }, pub = await s.importKey("spki", pem("ec384Pub"), a, true, ["verify"]), priv = await s.importKey("pkcs8", pem("ec384"), a, true, ["sign"]); const x = await s.sign(a, priv, data); return [x.byteLength, await s.verify(a, pub, x, data), await s.verify(a, pub, b64(keys.sigs.p1363), data), await s.exportKey("jwk", pub), hex(await s.exportKey("raw", pub)).length] })
t("subtle ed25519", async () => { const priv = await s.importKey("pkcs8", pem("ed"), "Ed25519", true, ["sign"]), pub = await s.importKey("spki", pem("edPub"), "Ed25519", true, ["verify"]); const x = await s.sign("Ed25519", priv, data); return [hex(x), await s.verify("Ed25519", pub, x, data), hex(await s.exportKey("raw", pub))] })
t("subtle ecdh", async () => { const l = []; for (const [n, a] of [["ec", { name: "ECDH", namedCurve: "P-256" }], ["x", { name: "X25519" }]]) { const priv = await s.importKey("pkcs8", pem(n), a, false, ["deriveBits", "deriveKey"]), pub = await s.importKey("spki", pem(n + "2Pub"), a, false, []); l.push(hex(await s.deriveBits({ name: a.name, public: pub }, priv, 256)), (await s.deriveKey({ name: a.name, public: pub }, priv, { name: "AES-GCM", length: 128 }, true, ["encrypt"])).algorithm) } return l })
t("subtle kdf", async () => { const l = []; for (const a of [{ name: "PBKDF2", salt: iv, iterations: 100, hash: "SHA-256" }, { name: "HKDF", salt: iv, info: data, hash: "SHA-512" }]) { const k = await s.importKey("raw", key, a.name, false, ["deriveBits", "deriveKey"]); l.push(hex(await s.deriveBits(a, k, 256)), hex(await s.exportKey("raw", await s.deriveKey(a, k, { name: "HMAC", hash: "SHA-256", length: 256 }, true, ["sign"])))) } return l })
t("subtle wrap", async () => { const kw = await s.importKey("raw", iv, "AES-KW", false, ["wrapKey", "unwrapKey"]), k = await s.importKey("raw", key, "AES-GCM", true, ["encrypt"]); const w = await s.wrapKey("raw", k, kw, "AES-KW"); const u = await s.unwrapKey("raw", w, kw, "AES-KW", "AES-GCM", true, ["encrypt"]); return [hex(w), hex(await s.exportKey("raw", u)), await failedAsync(() => s.unwrapKey("raw", key, kw, "AES-KW", "AES-GCM", true, ["encrypt"]))] })
t("subtle generate", async () => { const l = []; for (const [a, u] of [[{ name: "AES-GCM", length: 256 }, ["encrypt"]], [{ name: "HMAC", hash: "SHA-512" }, ["sign"]], [{ name: "ECDSA", namedCurve: "P-256" }, ["sign", "verify"]], [{ name: "Ed25519" }, ["sign", "verify"]], [{ name: "RSA-PSS", modulusLength: 1024, publicExponent: new Uint8Array([1, 0, 1]), hash: "SHA-256" }, ["sign", "verify"]]]) { const k = await s.generateKey(a, false, u); l.push(k instanceof CryptoKey ? k : { ...k }) }; return l })
t("subtle errors", async () => [await failedAsync(() => s.importKey("raw", iv.subarray(1), "AES-CBC", true, ["encrypt"])), await failedAsync(() => s.importKey("raw", iv, "AES-CBC", true, ["sign"])), await failedAsync(() => s.importKey("raw", iv, "nope", true, [])), await failedAsync(() => s.importKey("raw", iv, "AES-CBC", true, [])), await failedAsync(async () => s.encrypt({ name: "AES-CBC", iv }, await s.importKey("raw", iv, "AES-CBC", true, ["decrypt"]), data)), await failedAsync(async () => s.encrypt({ name: "AES-CBC", iv: data }, await s.importKey("raw", iv, "AES-CBC", true, ["encrypt"]), data)), await failedAsync(() => s.importKey("spki", data, { name: "ECDSA", namedCurve: "P-256" }, true, ["verify"])), await failedAsync(() => new CryptoKey())])
t("key object and crypto key", async () => { const k = await s.importKey("raw", key, "AES-GCM", true, ["encrypt"]); const o = c.KeyObject.from(k); const back = c.createSecretKey(key).toCryptoKey({ name: "HMAC", hash: "SHA-256" }, false, ["sign"]); return [o.symmetricKeySize, back.algorithm] })

globalThis.__finished = (async () => {
	for (const [name, f] of cases) {
		let r
		try { r = show(await f()) } catch (e) { r = "throws " + e.name + " " + (e.code ?? "") + " " + e.message }
		out(name + ": " + r)
	}
})()
