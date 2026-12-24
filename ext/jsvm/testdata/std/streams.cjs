// Streams, zlib, Blob, abort signals and fetch's classes: like cases.cjs, checked against Node's own output
// (streams.golden). Compressed bytes differ between Node's zlib and Go's, so only what they decompress to is compared.
"use strict"
const out = globalThis.__print ?? ((s) => console.log(s))
const util = require("util"), zlib = require("node:zlib"), events = require("events"), fs = require("fs")
const { Readable, Writable, Duplex, Transform, PassThrough, pipeline, finished, addAbortSignal, compose } = require("node:stream")
const sp = require("stream/promises"), consumers = require("stream/consumers"), web = require("stream/web")
const show = (v) => (typeof v === "string" ? JSON.stringify(v) : util.inspect(v, { depth: 4, breakLength: Infinity, compact: 10 }))
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
const cases = []
const t = (name, f) => cases.push([name, f])
const err = (e) => "throws " + e?.name + " " + (e?.code ?? "") + " " + e?.message
const caught = async (f) => { try { return ["ok", await f()] } catch (e) { return err(e) } }

// ---- abort ----
t("abort", () => {
	const c = new AbortController(), log = []
	c.signal.addEventListener("abort", (e) => log.push(e.type, e.target === c.signal))
	c.signal.onabort = () => log.push("on")
	log.push(c.signal.aborted, c.signal.reason)
	c.abort(); c.abort("again")
	return [...log, c.signal.aborted, c.signal.reason.name, c.signal.reason.code, c.signal.reason.message]
})
t("abort reason", () => { const c = new AbortController(); c.abort(5); return [c.signal.reason, AbortSignal.abort().reason.name, AbortSignal.abort("x").reason] })
t("throwIfAborted", () => AbortSignal.abort(new RangeError("no")).throwIfAborted())
t("any", () => { const a = new AbortController(), b = new AbortController(), s = AbortSignal.any([a.signal, b.signal]); let n = 0; s.addEventListener("abort", () => n++); b.abort("b"); a.abort("a"); return [s.aborted, s.reason, n, AbortSignal.any([]).aborted] })
t("timeout", async () => { const s = AbortSignal.timeout(5); await events.once(s, "abort"); return [s.reason.name, s.reason.code, s.reason instanceof DOMException] })
t("signal ctor", () => new AbortSignal())
t("aborted", async () => { const c = new AbortController(); const p = util.aborted(c.signal, {}); c.abort(); return (await p)?.type })
t("event options", () => { const c = new AbortController(), e = new EventTarget(); let n = 0; e.addEventListener("x", () => n++, { signal: c.signal }); e.dispatchEvent(new Event("x")); c.abort(); e.dispatchEvent(new Event("x")); return n })

// ---- Blob ----
t("blob", async () => {
	const b = new Blob(["héllo", new Uint8Array([33, 34]), new Blob(["x"])], { type: "Text/Plain" })
	return [b.size, b.type, await b.text(), await b.slice(1, 3).text(), b.slice(-1, undefined, "a/b").type, new Uint8Array(await b.arrayBuffer()).length, String(b), (await b.bytes()).length]
})
t("blob endings", async () => [new Blob(["a\r\nb"]).size, new Blob([1, null, {}]).size, new Blob().size])
t("blob bad", () => new Blob("abc"))
t("blob stream", async () => { const parts = []; for await (const c of new Blob(["abc", "def"]).stream()) parts.push(Buffer.from(c).toString()); return parts.join("") })
t("file", async () => { const f = new File(["abc"], "n.txt", { type: "text/x", lastModified: 5 }); return [f.name, f.size, f.type, f.lastModified, f instanceof Blob, String(f), await f.text(), typeof new File([], "q").lastModified] })
t("file bad", () => new File(["a"]))
t("buffer.Blob", () => [require("buffer").Blob === Blob, require("buffer").File === File])

// ---- web streams ----
t("readable stream", async () => {
	const s = new ReadableStream({ start(c) { c.enqueue("a"); c.enqueue("b"); c.close() } })
	const r = s.getReader()
	return [s.locked, await r.read(), await r.read(), await r.read(), String(s)]
})
t("stream iterate", async () => { const l = []; let i = 0; for await (const c of new ReadableStream({ pull(c) { i < 4 ? c.enqueue(i++) : c.close() } })) l.push(c); return l })
t("stream cancel", async () => { let why; const s = new ReadableStream({ pull(c) { c.enqueue(1) }, cancel(r) { why = r } }); for await (const c of s) break; await new ReadableStream({ cancel(r) { why = [why, r] } }).cancel("done"); return why })
t("stream error", () => caught(async () => { const r = new ReadableStream({ start(c) { c.error(new Error("bad")) } }).getReader(); await r.read() }))
t("pipe", async () => {
	const l = []
	await new ReadableStream({ start(c) { [1, 2, 3].forEach((x) => c.enqueue(x)); c.close() } })
		.pipeThrough(new TransformStream({ transform(x, c) { c.enqueue(x * 2); c.enqueue("|") }, flush(c) { c.enqueue("end") } }))
		.pipeTo(new WritableStream({ write(x) { l.push(x) }, close() { l.push("closed") } }))
	return l
})
t("tee", async () => { const [a, b] = ReadableStream.from(["x", "y"]).tee(); return [await Array.fromAsync?.(a) ?? await toArray(a), await toArray(b)].map(String) })
const toArray = async (s) => { const l = []; for await (const c of s) l.push(c); return l }
t("byob", async () => {
	const s = new ReadableStream({ type: "bytes", start(c) { c.enqueue(new Uint8Array([1, 2, 3, 4, 5])); c.close() } })
	const r = s.getReader({ mode: "byob" })
	const a = await r.read(new Uint8Array(3)), b = await r.read(new Uint8Array(3))
	return [a, b, (await r.read(new Uint8Array(3))).done]
})
t("writer", async () => { const l = []; const w = new WritableStream({ write(c) { l.push(c) } }, new CountQueuingStrategy({ highWaterMark: 2 })).getWriter(); l.push(w.desiredSize); w.write("a"); await w.ready; await w.write("b"); await w.close(); return l })
t("text streams", async () => {
	const enc = await toArray(ReadableStream.from(["hé", "llo"]).pipeThrough(new TextEncoderStream()))
	const b = Buffer.from("a€b")
	return [Buffer.concat(enc).toString(), (await toArray(ReadableStream.from([b.subarray(0, 2), b.subarray(2)]).pipeThrough(new TextDecoderStream()))).join("|")]
})
t("compression stream", async () => {
	const l = []
	for (const f of ["gzip", "deflate", "deflate-raw"]) {
		const z = Buffer.concat(await toArray(new Blob(["hello ".repeat(1000)]).stream().pipeThrough(new CompressionStream(f))))
		l.push(z.length < 200, (await new Response(new Blob([z]).stream().pipeThrough(new DecompressionStream(f))).text()).length)
	}
	return l
})
t("compression bad format", () => { try { new CompressionStream("zip") } catch (e) { return e instanceof TypeError } })
t("decompression bad data", async () => { try { await toArray(new Blob(["nonsense"]).stream().pipeThrough(new DecompressionStream("gzip"))) } catch (e) { return e instanceof TypeError || e.code } })
t("same classes", () => [web.ReadableStream === ReadableStream, web.TransformStream === TransformStream, web.CompressionStream === CompressionStream, web.TextDecoderStream === TextDecoderStream])

// ---- Node streams ----
t("readable", async () => { const l = []; const r = new Readable({ read() { this.push("a"); this.push("b"); this.push(null) } }); r.on("data", (c) => l.push(c)).on("end", () => l.push("end")).on("close", () => l.push("close")); await events.once(r, "close"); return l })
t("readable encoding", async () => { const b = Buffer.from("a€b"); const r = Readable.from([b.subarray(0, 2), b.subarray(2)], { objectMode: false }); r.setEncoding("utf8"); return (await toArray(r)).join("|") })
t("readable.read", async () => { const r = Readable.from([Buffer.from("abcdef")], { objectMode: false }); await events.once(r, "readable"); return [r.read(2), r.read(1), r.read(), r.read()].map((x) => x && String(x)) })
t("readable props", () => { const r = new Readable({ read() {} }); r.push("abc"); return [r.readableLength, r.readableHighWaterMark, r.readableFlowing, r.readableEnded, r.destroyed, r.readableObjectMode, r.push("d")] })
t("writable", async () => { const l = []; const w = new Writable({ write(c, e, cb) { l.push([String(c), e]); setImmediate(cb) }, final(cb) { l.push("final"); cb() } }); l.push(w.write("a"), w.write(Buffer.from("b"))); w.end("c"); await sp.finished(w); return [...l, w.writableFinished] })
t("backpressure", async () => { const w = new Writable({ highWaterMark: 3, write(c, e, cb) { setImmediate(cb) } }); const l = [w.write("ab"), w.write("cd"), w.writableNeedDrain]; await events.once(w, "drain"); return [...l, w.writableLength] })
t("cork", async () => { const l = []; const w = new Writable({ writev(chunks, cb) { l.push(chunks.map((c) => String(c.chunk))); cb() } }); w.cork(); w.write("a"); w.write("b"); w.uncork(); w.end(); await sp.finished(w); return l })
t("transform", async () => { const up = new Transform({ transform(c, e, cb) { cb(null, String(c).toUpperCase()) }, flush(cb) { this.push("!"); cb() } }); up.write("ab"); up.end("cd"); return consumers.text(up) })
t("pipeline", async () => { const l = []; await sp.pipeline(Readable.from(["a", "b"]), async function* (src) { for await (const c of src) yield c + c }, new Writable({ objectMode: true, write(c, e, cb) { l.push(c); cb() } })); return l })
t("pipeline callback", () => new Promise((r) => pipeline(Readable.from(["a"]), new PassThrough(), (e) => r(e ?? "no error")).resume()))
t("pipeline error", () => caught(() => sp.pipeline(new Readable({ read() { this.destroy(new Error("broken")) } }), new PassThrough())))
t("pipeline abort", () => caught(() => { const c = new AbortController(); setTimeout(() => c.abort(), 5); return sp.pipeline(new Readable({ read() {} }), new PassThrough(), { signal: c.signal }) }))
t("addAbortSignal", () => caught(async () => { const c = new AbortController(); const r = addAbortSignal(c.signal, new Readable({ read() {} })); c.abort(); for await (const x of r); }))
t("finished premature", () => caught(() => { const r = new Readable({ read() {} }); setImmediate(() => r.destroy()); return sp.finished(r) }))
t("write after end", () => new Promise((r) => { const w = new Writable({ write(c, e, cb) { cb() } }); w.on("error", (e) => r(err(e))); w.end(); w.write("x") }))
t("write null", () => new Writable({ write() {} }).write(null))
t("destroy", async () => { const r = new Readable({ read() {}, destroy(e, cb) { cb(e) } }); const p = events.once(r, "error"); r.destroy(new Error("x")); const [e] = await p; return [e.message, r.destroyed, r.errored === e] })
t("duplex", async () => { const d = new Duplex({ read() {}, write(c, e, cb) { this.push(String(c) + "."); cb() }, final(cb) { this.push(null); cb() } }); d.write("a"); d.end("b"); return (await toArray(d)).map(String) })
t("operators", async () => [await Readable.from([1, 2, 3, 4]).filter((x) => x % 2).map((x) => x * 10).toArray(), await Readable.from([1, 2, 3]).reduce((a, b) => a + b, 0), await Readable.from([1, 2, 3]).take(2).toArray(), await Readable.from([1, 2]).some((x) => x > 1)])
t("unshift", async () => { const r = Readable.from([Buffer.from("cd")], { objectMode: false }); r.unshift("ab"); return consumers.text(r) })
t("consumers", async () => [await consumers.json(Readable.from(['{"a":', "1}"])), await consumers.buffer(Readable.from([Buffer.from("x")])), (await consumers.arrayBuffer(Readable.from([Buffer.from("xy")]))).byteLength, (await consumers.blob(Readable.from(["abc"]))).size])
t("toWeb", async () => (await toArray(Readable.toWeb(Readable.from([Buffer.from("a"), Buffer.from("b")], { objectMode: false })))).map((x) => Buffer.from(x).toString()).join(""))
t("fromWeb", async () => consumers.text(Readable.fromWeb(ReadableStream.from(["a", "b"]))))
t("writable toWeb", async () => { const l = []; const w = Writable.toWeb(new Writable({ write(c, e, cb) { l.push(String(c)); cb() } })).getWriter(); await w.write(Buffer.from("q")); await w.close(); return l })
t("old style", () => { const Old = require("stream"); function My() { Old.call(this) } util.inherits(My, Old); return [new My() instanceof events, Old.Readable === Readable, Old.Stream === Old, new My().pipe !== undefined] })
t("iterate destroy", async () => { const r = Readable.from([1, 2, 3]); for await (const x of r) break; await sleep(0) /* QuickJS leaves the loop before the iterator has finished */; return r.destroyed })
t("pipe unpipe", async () => { const r = new PassThrough(), w = new PassThrough(); r.pipe(w); r.write("a"); await sleep(1); r.unpipe(w); r.write("b"); await sleep(1); return String(w.read()) })
t("compose", async () => consumers.text(compose(new Transform({ transform(c, e, cb) { cb(null, c + "1") } }), new Transform({ transform(c, e, cb) { cb(null, c + "2") } })).end("x")))
t("large", async () => { let n = 0; await sp.pipeline(Readable.from((function* () { for (let i = 0; i < 200; i++) yield Buffer.alloc(10000, i) })()), new PassThrough(), new Writable({ write(c, e, cb) { n += c.length; cb() } })); return n })
t("inspect", () => [util.inspect(new PassThrough()).slice(0, 13), Object.prototype.toString.call(new Readable())])
t("exports", () => Object.keys(require("stream")).filter((k) => !k.startsWith("_") && k !== "Stream").sort().join())

// ---- zlib ----
const text = "The quick brown fox. ".repeat(500), noise = Buffer.from(Array.from({ length: 70000 }, (_, i) => (i * i * 31 + (i >> 3)) & 255))
for (const [c, d] of [["gzip", "gunzip"], ["deflate", "inflate"], ["deflateRaw", "inflateRaw"], ["brotliCompress", "brotliDecompress"], ["gzip", "unzip"], ["deflate", "unzip"]]) {
	t(c + "/" + d, async () => {
		const p = util.promisify, z = zlib[c + "Sync"](text)
		const a = await p(zlib[c])(noise), create = (n) => zlib["create" + n[0].toUpperCase() + n.slice(1)]()
		const st = Readable.from([Buffer.from(text), noise]).pipe(create(c)).pipe(create(d))
		return [z.length < 300, zlib[d + "Sync"](z).toString() === text, (await p(zlib[d])(a)).equals(noise), (await consumers.buffer(st)).equals(Buffer.concat([Buffer.from(text), noise])), zlib[d + "Sync"](zlib[c + "Sync"]("")).length]
	})
}
const gz = Buffer.from("H4sIAAAAAAAAA8tIzcnJVyjPL8pJAQCFEUoNCwAAAA==", "base64")
t("known gzip", () => String(zlib.gunzipSync(gz)))
t("one byte at a time", async () => { const g = zlib.createGunzip(); for (const b of gz) g.write(Buffer.from([b])); g.end(); return consumers.text(g) })
t("levels", () => [0, 1, 6, 9].map((level) => { const z = zlib.deflateSync(text, { level }); return [z.length > text.length, String(zlib.inflateSync(z)) === text] }))
t("level bad", () => zlib.gzipSync("a", { level: 10 }))
t("windowBits bad", () => zlib.gzipSync("a", { windowBits: 20 }))
t("type bad", () => zlib.gzipSync(5))
t("strategy", () => String(zlib.inflateSync(zlib.deflateSync("abc", { strategy: zlib.constants.Z_HUFFMAN_ONLY }))))
t("dictionary", () => { const dictionary = Buffer.from("quick brown fox"); const z = zlib.deflateSync(text, { dictionary }); return String(zlib.inflateSync(z, { dictionary })) === text })
t("dictionary missing", () => zlib.inflateSync(zlib.deflateSync("abc", { dictionary: Buffer.from("abc") })))
t("dictionary wrong", () => zlib.inflateSync(zlib.deflateSync("abc", { dictionary: Buffer.from("abc") }), { dictionary: Buffer.from("x") }))
t("header bad", () => zlib.gunzipSync(Buffer.from("not gzip at all")))
t("header bad inflate", () => zlib.inflateSync(Buffer.from("not deflate")))
t("truncated", () => zlib.gunzipSync(gz.subarray(0, 20)))
t("truncated sync flush", () => zlib.gunzipSync(gz.subarray(0, -8), { finishFlush: zlib.constants.Z_SYNC_FLUSH }).toString())
t("checksum bad", () => { const b = Buffer.from(gz); b[b.length - 6] ^= 1; return zlib.gunzipSync(b) })
t("empty input", () => zlib.gunzipSync(Buffer.alloc(0)))
t("brotli truncated", () => zlib.brotliDecompressSync(zlib.brotliCompressSync(text).subarray(0, 20)))
t("brotli bad", () => zlib.brotliDecompressSync(Buffer.from("not brotli data here")).length)
t("error event", () => new Promise((r) => zlib.gunzip(Buffer.from("nope nope"), (e, b) => r([e.code, e.errno, e.message, b]))))
t("members", () => [String(zlib.gunzipSync(Buffer.concat([gz, gz]))), String(zlib.gunzipSync(Buffer.concat([gz, Buffer.alloc(10)])))])
t("garbage after", () => String(zlib.gunzipSync(Buffer.concat([gz, Buffer.from("garbage garbage")]))))
t("inflate garbage after", () => String(zlib.inflateSync(Buffer.concat([zlib.deflateSync("abc"), Buffer.from("garbage")]))))
t("maxOutputLength", () => zlib.gunzipSync(zlib.gzipSync(text), { maxOutputLength: 100 }))
t("flush", async () => { const g = zlib.createGzip(), d = zlib.createGunzip(), l = []; g.pipe(d); d.on("data", (c) => l.push(String(c))); g.write("one"); await new Promise((r) => g.flush(r)); for (let i = 0; i < 100 && !l.length; i++) await sleep(1); l.push("|"); g.end("two"); await sp.finished(d); return l.join("") })
t("bytesWritten", async () => { const d = zlib.createInflate(); const z = zlib.deflateSync("abc", { level: 0 }); d.end(Buffer.concat([z, Buffer.from("tail")])); await consumers.text(d); return d.bytesWritten === z.length })
t("info", () => { const r = zlib.gzipSync("abc", { info: true }); return [Buffer.isBuffer(r.buffer), r.engine instanceof zlib.Gzip] })
t("crc32", () => [zlib.crc32("hello"), zlib.crc32(Buffer.from("lo"), zlib.crc32("hel"))])
t("reset", async () => { const g = zlib.createDeflate(); g.reset(); g.end("abc"); return String(zlib.inflateSync(await consumers.buffer(g))) })
t("codes", () => [zlib.codes.Z_DATA_ERROR, zlib.codes["-3"], zlib.constants.Z_BEST_COMPRESSION, zlib.Z_SYNC_FLUSH])
t("instanceof", () => [zlib.createGzip() instanceof Transform, new zlib.Gzip() instanceof zlib.Gzip, zlib.Gzip() instanceof zlib.Gzip])

// ---- fetch's classes ----
t("headers", () => { const h = new Headers({ "X-B": " 2 ", a: 1 }); h.append("a", "3"); h.append("Set-Cookie", "x=1"); h.append("set-cookie", "y=2"); return [[...h], h.get("A"), h.get("no"), h.has("x-b"), h.getSetCookie(), [...h.keys()]] })
t("headers from", () => [[...new Headers([["b", "1"], ["a", "2"]])], [...new Headers(new Headers({ q: "r" }))], [...new Headers(new Map([["m", "n"]]))]])
for (const f of [() => new Headers({ "a b": 1 }), () => new Headers({ a: "x\ny" }), () => new Headers([["a"]]), () => new Headers({ a: "€" })]) t("headers bad", () => { try { f() } catch (e) { return e.name } return "ok" })
t("response", async () => { const r = new Response("hé", { status: 201, statusText: "Made", headers: { x: "y" } }); return [r.status, r.statusText, r.ok, r.type, r.url, r.redirected, [...r.headers], r.bodyUsed, await r.text(), r.bodyUsed] })
t("response twice", async () => { const r = new Response("a"); await r.text(); try { await r.text() } catch (e) { return e.name } })
t("response bodies", async () => {
	const l = []
	for (const b of [new Uint8Array([104, 105]), new Uint8Array([104, 105]).buffer, new URLSearchParams({ a: "b c" }), new Blob(["bl"], { type: "x/y" }), ReadableStream.from([Buffer.from("s1"), Buffer.from("s2")]), null, ""]) {
		const r = new Response(b)
		l.push(r.headers.get("content-type"), r.body === null, await r.text())
	}
	return l
})
t("response reads", async () => [await new Response('{"a":[1]}').json(), (await new Response("abc").arrayBuffer()).byteLength, (await new Response("abc", { headers: { "content-type": "a/b" } }).blob()).type, (await new Response("abc").bytes()).length])
t("response json bad", async () => { try { await new Response("{").json() } catch (e) { return e.name } })
t("response statics", async () => [await Response.json({ a: 1 }, { status: 202 }).text(), Response.json(1).headers.get("content-type"), Response.redirect("http://a.b/c", 301).headers.get("location"), Response.error().type, Response.error().status])
for (const f of [() => new Response("", { status: 100 }), () => new Response("a", { status: 204 }), () => Response.redirect("http://a", 200), () => new Response("", { statusText: "\n" }), () => Response.redirect("nope")]) t("response bad", () => { try { f() } catch (e) { return e.name } return "ok" })
t("response clone", async () => { const r = new Response(ReadableStream.from([Buffer.from("ab"), Buffer.from("cd")])), c = r.clone(); return [await r.text(), await c.text(), await new Response("x").clone().text()] })
t("response body stream", async () => { const r = new Response("abc"); const g = r.body.getReader(); const x = await g.read(); return [Buffer.from(x.value).toString(), (await g.read()).done, r.bodyUsed] })
t("request", async () => { const r = new Request("http://a.b/c?d#e", { method: "post", body: "x", headers: { q: "1" } }); return [r.url, r.method, [...r.headers], r.redirect, r.signal.aborted, await r.text(), r.bodyUsed] })
t("request from request", async () => { const a = new Request("http://a.b/", { method: "PUT", body: "x" }), b = new Request(a, { headers: { z: "1" } }); return [b.method, a.bodyUsed, [...b.headers].length, await b.text()] })
t("request clone", async () => { const a = new Request("http://a.b/", { method: "PATCH", body: "x" }), b = a.clone(); return [b.method, await a.text(), await b.text()] })
for (const f of [() => new Request("/rel"), () => new Request("http://a.b", { body: "x" }), () => new Request("http://a.b", { method: "a b" }), () => new Request("http://u:p@a.b"), () => new Request("http://a.b", { redirect: "x" }), () => new Request("http://a.b", { method: "POST", body: new ReadableStream() }), () => new Request("http://a.b", { method: "TRACE" })]) t("request bad", () => { try { f() } catch (e) { return e.name } return "ok" })
t("form data", async () => {
	const f = new FormData()
	f.append("a", "1"); f.append("a", 2); f.append("f", new Blob(["x"])); f.set("g", new File(["y"], "y.txt")); f.append("h", new Blob(["z"]), "named")
	return [[...f.keys()], f.get("a"), f.getAll("a"), f.get("f").name, f.get("g").name, f.get("h").name, f.has("q"), f.get("q"), f.get("f") instanceof File, String(f)]
})
t("form data change", () => { const f = new FormData(); f.append("a", "1"); f.append("b", "2"); f.append("a", "3"); f.set("a", "4"); const l = []; f.forEach((v, k) => l.push(k + v)); f.delete("a"); return [l, [...f]] })
t("form data body", async () => {
	const f = new FormData(); f.append('n"\n', "v\r\nw"); f.append("file", new Blob(["data"], { type: "a/b" }), "é.bin")
	const r = new Response(f), type = r.headers.get("content-type"), raw = await r.text(), boundary = type.split("boundary=")[1]
	const back = await new Response(raw, { headers: { "content-type": type } }).formData()
	return [raw.replaceAll(boundary, "B").replace(/content-type/ig, "Content-Type"), [...back.keys()], back.get("file").name, back.get("file").type, await back.get("file").text()]
})
t("form data urlencoded", async () => [...await new Response(new URLSearchParams("a=1&b=%20x&a=2")).formData()])
t("form data bad", async () => { try { await new Response("x").formData() } catch (e) { return e.name } })
t("fetch data url", async () => { const r = await fetch("data:text/html;base64,aGk="); const q = await fetch("data:,a%20b"); return [r.status, r.headers.get("content-type"), await r.text(), q.headers.get("content-type"), await q.text()] })
t("fetch bad", async () => { const l = []; for (const u of ["ftp://x", "/x", "nope:"]) try { await fetch(u) } catch (e) { l.push(e.name, !!e.cause) } return l })
t("fetch aborted", async () => { try { await fetch("http://localhost:1/", { signal: AbortSignal.abort() }) } catch (e) { return e.name } })
t("fetch refused", async () => { try { await fetch("http://127.0.0.1:1/") } catch (e) { return [e.name, e.message, !!e.cause] } })
t("tags", () => [new Headers(), new Request("http://a"), new Response(), new FormData(), new AbortController(), new AbortController().signal, new WritableStream(), new TransformStream(), new CompressionStream("gzip")].map(String))
t("globals", () => ["AbortController", "Blob", "ReadableStream", "FormData"].map((n) => Object.getOwnPropertyDescriptor(globalThis, n).enumerable + typeof globalThis[n]))

globalThis.__finished = (async () => {
	for (const [name, f] of cases) {
		let r, timer
		try { r = show(await Promise.race([Promise.resolve().then(f), new Promise((_, no) => { timer = setTimeout(() => no(new Error("timed out")), 3000) })])) } catch (e) { r = err(e) }
		clearTimeout(timer)
		out(name + ": " + r)
	}
})()
