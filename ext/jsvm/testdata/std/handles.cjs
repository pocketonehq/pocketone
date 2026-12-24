// Open files and file streams, in a temporary folder: like cases.cjs, checked against Node's own output (handles.golden).
"use strict"
const out = globalThis.__print ?? ((s) => console.log(s))
const fs = require("node:fs"), path = require("path"), util = require("util"), events = require("events")
const fsp = fs.promises, { pipeline, finished } = require("stream/promises"), { text } = require("stream/consumers"), { Transform, Readable } = require("stream")
const dir = fs.mkdtempSync(path.join(require("os").tmpdir(), "p1-"))
const p = (n) => path.join(dir, n)
const show = (v) => (typeof v === "string" ? JSON.stringify(v) : util.inspect(v, { depth: 4, breakLength: Infinity, compact: 10 })).replaceAll(dir, "DIR")
const cases = []
const t = (name, f) => cases.push([name, f])
const failed = (e) => ["throws", e.name, e.code, e.syscall, e.message].join(" ")

t("openSync", () => {
	const fd = fs.openSync(p("a"), "w+"), b = Buffer.alloc(4)
	const l = [typeof fd, fs.writeSync(fd, "héllo"), fs.writeSync(fd, Buffer.from("-xyz-"), 1, 3), fs.writeSync(fd, "HE", 0), fs.readSync(fd, b, 0, 4, 2), b.toString("latin1"), fs.readSync(fd, b), fs.fstatSync(fd).size]
	fs.ftruncateSync(fd, 3); fs.fsyncSync(fd); fs.closeSync(fd)
	return [...l, fs.readFileSync(p("a"), "latin1")]
})
t("read shapes", () => { const fd = fs.openSync(p("a")); const b = Buffer.alloc(3); const l = [fs.readSync(fd, b, { position: 1, length: 1 }), fs.readSync(fd, b, { offset: 1 }), String(b)]; fs.closeSync(fd); return l })
t("write string encoding", () => { const fd = fs.openSync(p("e"), "w"); fs.writeSync(fd, "aGk=", null, "base64"); fs.closeSync(fd); return fs.readFileSync(p("e"), "utf8") })
t("readv", () => { const fd = fs.openSync(p("v"), "w+"); const n = fs.writevSync(fd, [Buffer.from("ab"), Buffer.from("cde")]); const x = Buffer.alloc(2), y = Buffer.alloc(8); const m = fs.readvSync(fd, [x, y], 0); fs.closeSync(fd); return [n, m, String(x), y.toString("utf8", 0, 3)] })
t("append mode", () => { const fd = fs.openSync(p("v"), "a"); fs.writeSync(fd, "+"); fs.closeSync(fd); return fs.readFileSync(p("v"), "utf8") })
t("closed", () => { const fd = fs.openSync(p("a")); fs.closeSync(fd); fs.readSync(fd, Buffer.alloc(1)) })
t("missing", () => fs.openSync(p("none")))
t("bad flags", () => fs.openSync(p("a"), "q"))
t("bad fd", () => fs.closeSync("x"))
t("bad offset", () => { const fd = fs.openSync(p("a")); try { fs.readSync(fd, Buffer.alloc(2), 1, 5, 0) } finally { fs.closeSync(fd) } })
t("fd as path", () => { const fd = fs.openSync(p("w"), "w+"); fs.writeFileSync(fd, "one"); fs.appendFileSync(fd, "two"); fs.closeSync(fd); const r = fs.openSync(p("w")); const s = fs.readFileSync(r, "utf8"); fs.closeSync(r); return s })
t("callbacks", () => new Promise((done, no) => fs.open(p("a"), (e, fd) => { if (e) return no(e); fs.read(fd, Buffer.alloc(2), 0, 2, 0, (e, n, b) => fs.close(fd, (e) => done([n, String(b), e]))) })))
t("callback error", () => new Promise((done) => fs.open(p("none"), "r", (e, fd) => done([e.code, fd]))))
t("promisified", async () => { const fd = await util.promisify(fs.open)(p("a"), "r"); const r = await util.promisify(fs.read)(fd, Buffer.alloc(2), 0, 2, 0); await util.promisify(fs.close)(fd); return [r.bytesRead, Object.keys(r)] })
t("handle", async () => {
	const h = await fsp.open(p("h"), "w+")
	const l = [typeof h.fd, (await h.write("hello")).bytesWritten, { ...await h.read(Buffer.alloc(3), 0, 3, 1) }, (await h.stat()).size, h.constructor.name]
	await h.truncate(2); await h.sync(); await h.appendFile("!")
	const closed = events.once(h, "close"); await h.close(); await closed
	return [...l, h.fd, await fsp.readFile(p("h"), "utf8")]
})
t("handle closed", async () => { const h = await fsp.open(p("h")); await h.close(); await h.close(); return (await h.read(Buffer.alloc(1))).bytesRead })
t("handle readFile", async () => { const h = await fsp.open(p("a")); try { return [await h.readFile("latin1"), (await fsp.readFile(h)).length] } finally { await h.close() } })
t("writeFile pieces", async () => { await fsp.writeFile(p("it"), Readable.from(["a", "b"])); await fsp.writeFile(p("it2"), (function* () { yield "x"; yield Buffer.from("y") })()); return [fs.readFileSync(p("it"), "utf8"), fs.readFileSync(p("it2"), "utf8")] })

t("streams", async () => {
	const w = fs.createWriteStream(p("s")), l = []
	for (const e of ["open", "ready", "finish", "close"]) w.on(e, () => l.push(e))
	l.push(w.pending, w.write("abc")); w.write(Buffer.from("def")); w.end("ghi")
	await finished(w)
	await new Promise((r) => setTimeout(r, 5))
	return [...l, w.bytesWritten, w.path, fs.readFileSync(p("s"), "utf8")]
})
t("read stream", async () => { const r = fs.createReadStream(p("s")), l = []; for (const e of ["open", "ready", "end", "close"]) r.on(e, () => l.push(e)); r.on("data", (c) => l.push(String(c))); await events.once(r, "close"); return [...l, r.bytesRead, r.destroyed] })
t("read range", async () => [await text(fs.createReadStream(p("s"), { start: 2, end: 5 })), await text(fs.createReadStream(p("s"), { start: 7 })), await text(fs.createReadStream(p("s"), { end: 1, encoding: "utf8" })), await text(fs.createReadStream(p("s"), { highWaterMark: 2 }))])
t("read encoding", async () => { const l = []; for await (const c of fs.createReadStream(p("s"), "hex")) l.push(c); return l })
t("read missing", async () => text(fs.createReadStream(p("none"))))
t("write no folder", async () => { const w = fs.createWriteStream(path.join(dir, "no", "x")); w.end("x"); await finished(w) })
t("write flags", async () => { const w = fs.createWriteStream(p("s"), { flags: "a" }); w.end("+++"); await finished(w); const z = fs.createWriteStream(p("s"), { flags: "r+", start: 1 }); z.end("ZZ"); await finished(z); return fs.readFileSync(p("s"), "utf8") })
t("bad range", () => fs.createReadStream(p("s"), { start: 5, end: 2 }))
t("bad path", () => fs.createReadStream(5))
t("copy big", async () => {
	const b = Buffer.from(Array.from({ length: 300000 }, (_, i) => (i * 7) & 255))
	fs.writeFileSync(p("big"), b)
	await pipeline(fs.createReadStream(p("big")), new Transform({ transform(c, e, cb) { cb(null, c.map((x) => x ^ 1)) } }), fs.createWriteStream(p("big2")))
	return fs.readFileSync(p("big2")).equals(b.map((x) => x ^ 1))
})
t("gzip file", async () => { const z = require("zlib"); await pipeline(fs.createReadStream(p("big")), z.createGzip(), fs.createWriteStream(p("big.gz"))); let n = 0; for await (const c of fs.createReadStream(p("big.gz")).pipe(z.createGunzip())) n += c.length; return n })
t("handle streams", async () => { const h = await fsp.open(p("s")); const s = await text(h.createReadStream()); return [s, h.fd] })
t("ReadStream", () => { const r = new fs.ReadStream(p("s")); r.destroy(); return [r instanceof fs.ReadStream, r instanceof Readable, fs.ReadStream.name] })
t("destroy early", async () => { const r = fs.createReadStream(p("big")); for await (const c of r) break; await new Promise((r) => setTimeout(r, 20)); return [r.destroyed, r.fd] })
t("opendir", async () => { const d = await fsp.opendir(dir), l = []; for await (const e of d) l.push(e.name + e.isFile()); return l.sort().join() })
t("opendirSync", () => { const d = fs.opendirSync(dir); const e = d.readSync(); d.closeSync(); return [e.constructor.name, d.path] })
t("opendir closed", () => { const d = fs.opendirSync(dir); d.closeSync(); d.readSync() })
t("openAsBlob", async () => (await (await fs.openAsBlob(p("e"))).text()))

globalThis.__finished = (async () => {
	for (const [name, f] of cases) {
		let r, timer
		try { r = show(await Promise.race([Promise.resolve().then(f), new Promise((_, no) => { timer = setTimeout(() => no(new Error("timed out")), 3000) })])) } catch (e) { r = failed(e).replaceAll(dir, "DIR") }
		clearTimeout(timer)
		out(name + ": " + r)
	}
	fs.rmSync(dir, { recursive: true })
})()
