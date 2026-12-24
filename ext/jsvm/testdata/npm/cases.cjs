// Seven npm packages doing their usual work. As with std/cases.cjs, Node wrote cases.golden.
"use strict"
const out = globalThis.__print ?? ((s) => console.log(s))
const util = require("util")
const t = (name, f) => {
	let r
	try { r = f() } catch (e) { r = "throws " + e.name + ": " + e.message }
	out(name + ": " + (typeof r === "string" ? r : util.inspect(r, { depth: 6 })))
}

const uuid = require("uuid")
t("uuid", () => {
	const v5 = uuid.v5("hello.example.com", uuid.v5.DNS)
	return [v5, uuid.v3("x", uuid.v3.URL), uuid.validate(uuid.v4()), uuid.version(uuid.v7()), uuid.version(uuid.v1()), uuid.stringify(uuid.parse(v5)) === v5, uuid.v4() !== uuid.v4()]
})

const { nanoid, customAlphabet } = require("nanoid")
t("nanoid", () => [nanoid().length, nanoid(5).length, /^[ab]{8}$/.test(customAlphabet("ab", 8)()), new Set(Array.from({ length: 500 }, () => nanoid())).size])

const Joi = require("joi")
const schema = Joi.object({
	name: Joi.string().trim().min(2).required(), email: Joi.string().email(), age: Joi.number().integer().min(0), site: Joi.string().uri(),
	tags: Joi.array().items(Joi.string()).unique(), when: Joi.date().iso(), ip: Joi.string().ip(), id: Joi.string().guid(),
	kind: Joi.string().valid("a", "b").default("a"), extra: Joi.when("kind", { is: "b", then: Joi.required(), otherwise: Joi.forbidden() }),
}).with("age", "name")
t("joi ok", () => schema.validate({ name: " Ben ", email: "ben@example.com", age: "42", site: "https://example.com/x", tags: ["a", "b"], when: "2026-12-23T00:00:00Z", ip: "10.0.0.1", id: "550e8400-e29b-41d4-a716-446655440000" }))
t("joi bad", () => schema.validate({ name: "B", email: "nope", age: -1.5, site: "x", tags: ["a", "a"], when: "x", ip: "1.2.3", kind: "b", more: 1 }, { abortEarly: false }).error.details.map((d) => d.message))
t("joi attempt", () => Joi.attempt("x", Joi.number()))

const md = require("markdown-it")({ html: true, linkify: true, typographer: true })
t("markdown-it", () => md.render("# Hi *there*\n\n- a\n- b `c`\n\n> \"quoted\" -- https://example.com/ä?b=ü\n\n| a | b |\n|--|:-:|\n| 1 | 2 |\n\n```js\nconst a = 1 < 2\n```\n[x](http://münchen.de/a%20b \"t\") &copy; ~~no~~ 😀\n"))

const yaml = require("js-yaml")
t("js-yaml", () => {
	const v = yaml.load("a: 1\nb: [x, 2.5, true, null]\nc: &r\n  d: 2026-12-23\n  e: |\n    two\n    lines\nf: *r\nh: 0x1F\n")
	return [v, yaml.dump({ list: [1, { a: "é: x" }], text: "a\nb\n", none: null, date: new Date(0) }), yaml.loadAll("---\na\n---\nb\n")]
})
t("js-yaml bad", () => yaml.load("a: [1, 2\nb: 3"))

const matter = require("gray-matter")
t("gray-matter", () => {
	const m = matter("---\ntitle: Hello\ntags: [a, b]\n---\nSome *body*\n<!-- more -->\nrest\n", { excerpt: true, excerpt_separator: "<!-- more -->" })
	return [m.data, m.content, m.excerpt, m.stringify({ title: "New" }), matter('---json\n{"a": 1}\n---\nx').data, Buffer.isBuffer(m.orig)]
})

const mime = require("mime-types")
t("mime-types", () => [mime.lookup("a/b.json"), mime.lookup(".md"), mime.lookup("x.unknownext"), mime.contentType("a.html"), mime.extension("image/png"), mime.charset("text/plain")])

const csv = require("csv-parse/sync")
t("csv-parse", () => csv.parse("\ufeffname;n\n\"a;\"\"b\"\"\";1\n é ;2\n", { columns: true, delimiter: ";", bom: true, trim: true, cast: true }))
t("csv-parse bad", () => csv.parse("a,b\n1,2,3\n"))

const jwt = require("jsonwebtoken"), keys = require("node:crypto")
t("jsonwebtoken", () => {
	const token = jwt.sign({ id: 7, iat: 1700000000 }, "secret", { subject: "ben", issuer: "p1" })
	return [token, jwt.verify(token, "secret", { issuer: "p1" }), jwt.decode(token, { complete: true }).header]
})
t("jsonwebtoken keys", () => [["rsa", { modulusLength: 2048 }, "RS256"], ["rsa", { modulusLength: 2048 }, "PS256"], ["ec", { namedCurve: "P-256" }, "ES256"]].map(([type, o, algorithm]) => {
	const { publicKey, privateKey } = keys.generateKeyPairSync(type, { ...o, publicKeyEncoding: { type: "spki", format: "pem" }, privateKeyEncoding: { type: "pkcs8", format: "pem" } })
	return jwt.verify(jwt.sign({ a: 1, iat: 1 }, privateKey, { algorithm }), publicKey)
}))
t("jsonwebtoken bad", () => [() => jwt.verify("a.b.c", "x"), () => jwt.verify(jwt.sign({ iat: 1 }, "a"), "b"), () => jwt.verify(jwt.sign({ iat: 1 }, "a", { expiresIn: 5 }), "a")].map((f) => { try { return f() } catch (e) { return e.name + ": " + e.message } }))

const iconv = require("iconv-lite")
t("iconv-lite", () => [iconv.decode(Buffer.from([0x93, 0xfa, 0x96, 0x7b]), "shift_jis"), iconv.encode("naïve €", "win1252"), iconv.decode(iconv.encode("中文 текст", "gb18030"), "gb18030"), iconv.encode("hé", "utf16-be"), iconv.encodingExists("nope")])

// the rest is asynchronous
const later = []
const ta = (name, f) => later.push(async () => {
	let r
	try { r = await f() } catch (e) { r = "throws " + e.name + ": " + e.message }
	t(name, () => r)
})

const { Readable, pipeline } = require("node:stream")
ta("csv-parse stream", async () => {
	const rows = []
	for await (const r of Readable.from(["a,b\n1", ",2\n3,4\n"]).pipe(require("csv-parse").parse({ from: 2 }))) rows.push(r)
	return rows
})
ta("iconv-lite stream", async () => {
	let s = ""
	for await (const c of Readable.from([Buffer.from([0x93]), Buffer.from([0xfa, 0x96, 0x7b])]).pipe(iconv.decodeStream("shift_jis"))) s += c
	return s
})

const xml = require("xml2js")
ta("xml2js", async () => {
	const v = await xml.parseStringPromise('<?xml version="1.0"?><a x="1"><b>one &amp; two</b><b>three</b><c/><!-- no --><d><![CDATA[<raw>]]></d></a>')
	return [v, new xml.Builder().buildObject(v)]
})
ta("xml2js bad", () => xml.parseStringPromise("<a><b></a>"))

ta("pdfkit", async () => {
	const PDF = require("pdfkit"), zlib = require("node:zlib")
	const doc = new PDF({ size: "A5", info: { Title: "Test", CreationDate: new Date(0) } })
	doc.fontSize(20).text("Hello PDF", 50, 60).moveTo(50, 90).lineTo(200, 90).stroke()
	doc.addPage().font("Times-Roman").text("Second page: " + "word ".repeat(60), { align: "justify" })
	doc.end()
	const parts = []
	for await (const c of doc) parts.push(c)
	const b = Buffer.concat(parts), s = b.toString("latin1")
	// what the pages draw, not how zlib packed it
	const drawn = [...s.matchAll(/stream\n([\s\S]*?)\nendstream/g)].map((m) => { try { return zlib.inflateSync(Buffer.from(m[1], "latin1")).toString("latin1") } catch { return "" } })
	return [s.slice(0, 8), s.trimEnd().slice(-5), (s.match(/\/Type \/Page\b/g) ?? []).length, keys.createHash("sha256").update(drawn.join("|")).digest("hex"), drawn[0].slice(0, 120)]
})

ta("openai", async () => {
	const OpenAI = require("openai"), client = new OpenAI({ apiKey: "k", baseURL: globalThis.__api + "/v1", maxRetries: 0 })
	const words = []
	for await (const part of await client.chat.completions.create({ model: "m", stream: true, messages: [{ role: "user", content: "hi" }] })) words.push(part.choices[0].delta.content)
	const failed = await client.models.list().catch((e) => [e.constructor.name, e.status, e.message])
	const file = await client.files.create({ file: await OpenAI.toFile(Buffer.from("text"), "a.txt"), purpose: "assistants" })
	return [words, failed, file.method, file.url, file.body]
})

ta("jose", async () => {
	const jose = await import("jose"), key = new TextEncoder().encode("0123456789abcdef0123456789abcdef")
	const token = await new jose.SignJWT({ id: 7 }).setProtectedHeader({ alg: "HS256" }).setIssuedAt(1700000000).setIssuer("p1").sign(key)
	const list = [token, (await jose.jwtVerify(token, key, { issuer: "p1" })).payload]
	for (const alg of ["RS256", "PS384", "ES256", "EdDSA"]) {
		const { publicKey, privateKey } = await jose.generateKeyPair(alg, { extractable: true })
		const jwk = await jose.exportJWK(publicKey)
		const jwks = jose.createLocalJWKSet({ keys: [{ ...jwk, alg, kid: "k" }] })
		const again = await jose.importPKCS8(await jose.exportPKCS8(privateKey), alg)
		list.push((await jose.jwtVerify(await new jose.SignJWT({ alg }).setProtectedHeader({ alg, kid: "k" }).sign(again), jwks)).payload)
	}
	const secret = new Uint8Array(32).fill(7)
	const box = await new jose.EncryptJWT({ b: 2 }).setProtectedHeader({ alg: "dir", enc: "A256GCM" }).encrypt(secret)
	const kw = await new jose.CompactEncrypt(key).setProtectedHeader({ alg: "PBES2-HS256+A128KW", enc: "A128CBC-HS256" }).encrypt(secret)
	return [...list, (await jose.jwtDecrypt(box, secret)).payload, Buffer.from((await jose.compactDecrypt(kw, secret, { keyManagementAlgorithms: ["PBES2-HS256+A128KW"] })).plaintext).toString(), await jose.jwtVerify(token + "x", key).catch((e) => e.code)]
})

const api = () => globalThis.__api
const FormData2 = require("form-data")
ta("form-data", async () => {
	const form = new FormData2()
	form.append("a", "1")
	form.append("file", Buffer.from("hello"), { filename: "x.txt", contentType: "text/plain" })
	form.append("stream", Readable.from(["one ", "two"]), { filename: "s.bin", knownLength: 7 })
	const res = await new Promise((resolve, reject) => form.submit(api() + "/form", (e, r) => (e ? reject(e) : resolve(r))))
	let s = ""
	for await (const c of res) s += c
	return [res.statusCode, JSON.parse(s).body, res.headers["x-type"]]
})

ta("node-fetch", async () => {
	const { default: fetch, FormData, AbortError } = await import("node-fetch")
	const r = await fetch(api() + "/echo", { method: "POST", body: JSON.stringify({ é: 1 }), headers: { "Content-Type": "application/json" } })
	const list = [r.status, r.ok, r.headers.get("x-type"), (await r.json()).body]
	const f = new FormData()
	f.set("k", "v")
	list.push((await (await fetch(api() + "/echo", { method: "POST", body: f })).json()).body)
	const ac = new AbortController()
	setTimeout(() => ac.abort(), 1)
	list.push(await fetch(api() + "/v1/chat/completions", { method: "POST", body: '{"stream":true}', signal: ac.signal }).then((r) => r.text()).catch((e) => [e.name, e instanceof AbortError]))
	const s = await fetch(api() + "/v1/chat/completions", { method: "POST", body: '{"stream":true}' })
	let n = ""
	for await (const c of s.body) n += c
	return [...list, n, await fetch("http://127.0.0.1:1/").catch((e) => [e.name, e.code])]
})

ta("axios", async () => {
	const axios = require("axios")
	const r = await axios.post(api() + "/echo", { a: [1, "é"] }, { params: { q: "x y" }, headers: { "X-T": 1 } })
	const bad = await axios.get(api() + "/v1/models").catch((e) => [e.name, e.code, e.response.status, e.response.data.error.message])
	const s = await axios.post(api() + "/v1/chat/completions", { stream: true }, { responseType: "stream" })
	let n = 0
	for await (const c of s.data) n += c.length
	return [r.status, r.data.method, r.data.body, bad, n, (await axios.postForm(api() + "/f", { x: 1 })).data.body, await axios.get("http://127.0.0.1:1/").catch((e) => e.code)]
})

// packages with WebAssembly of their own
ta("sql.js", async () => {
	const SQL = await require("sql.js")()
	const db = new SQL.Database()
	db.run("create table t (a int, b text); insert into t values (1, 'x'), (2, 'héllo')")
	const s = db.prepare("select * from t where a > $a")
	s.bind({ $a: 1 })
	s.step()
	db.create_function("twice", (x) => x * 2)
	const again = new SQL.Database(db.export())
	const got = [s.getAsObject(), db.exec("select twice(21)"), again.exec("select count(*), max(b) from t")]
	s.free()
	db.close()
	again.close()
	return got
})

ta("hash-wasm", async () => {
	const h = require("hash-wasm")
	const argon = { password: "p", salt: "saltsalt", parallelism: 1, iterations: 2, memorySize: 512, hashLength: 16, outputType: "hex" }
	return [await h.blake3("abc"), await h.argon2id(argon), await h.xxhash64("a"), await h.sha3("é")]
})

ta("yoga-layout", async () => {
	const { loadYoga } = await import("yoga-layout/load")
	const Y = await loadYoga()
	const root = Y.Node.create(), child = Y.Node.create()
	root.setWidth(100)
	root.setHeight(50)
	child.setFlexGrow(1)
	root.insertChild(child, 0)
	child.setMeasureFunc(() => ({ width: 5, height: 5 }))
	root.calculateLayout(undefined, undefined)
	return child.getComputedLayout()
})

ta("comlink", async () => {
	const Comlink = require("comlink")
	const { port1, port2 } = new MessageChannel()
	class Counter { constructor(n) { this.n = n } add(k) { return (this.n += k) } }
	Comlink.expose({ Counter, list: { a: [1, 2] }, async each(items, f) { const out = []; for (const i of items) out.push(await f(i)); return out }, fail() { throw new RangeError("no") }, sum: (b) => new Uint8Array(b).reduce((x, y) => x + y) }, port1)
	const it = Comlink.wrap(port2)
	const c = await new it.Counter(5)
	const b = new Uint8Array([1, 2, 3]).buffer
	const got = [await c.add(2), await c.n, await it.list.a, await it.each([1, 2], Comlink.proxy((x) => x * 10)), await it.fail().catch((e) => [e.name, e.message]), await it.sum(Comlink.transfer(b, [b])), b.byteLength]
	port1.close()
	port2.close()
	return got
})

globalThis.__finished = (async () => { for (const f of later) await f() })()
