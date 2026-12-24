// Files, in a temporary folder: like cases.cjs, checked against Node's own output (fs.golden).
"use strict"
const out = globalThis.__print ?? ((s) => console.log(s))
const fs = require("node:fs"), path = require("path"), util = require("util"), url = require("url")
const fsp = require("fs/promises")
const dir = fs.mkdtempSync(path.join(require("os").tmpdir(), "p1-"))
const clean = (s) => String(s).replaceAll(fs.realpathSync(dir), "DIR").replaceAll(dir, "DIR")
const show = (v) => clean(typeof v === "string" ? JSON.stringify(v) : util.inspect(v))
const failed = (e) => "throws " + [e.name, e.code, e.syscall, e.path, e.dest].join(" ") + " " + e.message
const p = (...a) => path.join(dir, ...a)

const steps = {
	write: (f) => f.writeFile(p("a.txt"), "héllo"),
	read: (f) => f.readFile(p("a.txt")),
	readText: (f) => f.readFile(p("a.txt"), "utf8"),
	readHex: (f) => f.readFile(p("a.txt"), { encoding: "hex" }),
	readURL: (f) => f.readFile(url.pathToFileURL(p("a.txt")), "utf8"),
	readBufferPath: (f) => f.readFile(Buffer.from(p("a.txt")), "utf8"),
	append: (f) => f.appendFile(p("a.txt"), Buffer.from(" more")),
	appendNew: (f) => f.appendFile(p("new.txt"), "x"),
	readAppended: (f) => f.readFile(p("a.txt"), "utf8"),
	writeBase64: (f) => f.writeFile(p("b.bin"), "aGk=", "base64"),
	writeView: (f) => f.writeFile(p("c.bin"), new Uint16Array([1, 258])),
	readView: (f) => f.readFile(p("c.bin")),
	writeExclusive: (f) => f.writeFile(p("a.txt"), "x", { flag: "wx" }),
	writeBadData: (f) => f.writeFile(p("a.txt"), 5),
	writeBadFlag: (f) => f.writeFile(p("a.txt"), "x", { flag: "nope" }),
	readMissing: (f) => f.readFile(p("nope")),
	readDir: (f) => f.readFile(dir).catch?.((e) => { throw e }),
	readNull: (f) => f.readFile("a\0b"),
	readNumber: (f) => f.readFile({}),
	writeNoFolder: (f) => f.writeFile(p("no", "x"), "x"),
	stat: async (f) => { const s = await f.stat(p("a.txt")); return [s.size, s.isFile(), s.isDirectory(), s.mtime instanceof Date, (s.mode & 0o777).toString(8), Math.abs(Date.now() - s.mtimeMs) < 60000, s.constructor.name] },
	statMissing: (f) => f.stat(p("nope")),
	mkdir: (f) => f.mkdir(p("d")),
	mkdirAgain: (f) => f.mkdir(p("d")),
	mkdirDeep: (f) => f.mkdir(p("x", "y", "z"), { recursive: true }),
	mkdirDeepAgain: (f) => f.mkdir(p("x", "y", "z"), { recursive: true }),
	mkdirNoParent: (f) => f.mkdir(p("q", "r")),
	mkdirOverFile: (f) => f.mkdir(p("a.txt"), { recursive: true }),
	copy: (f) => f.copyFile(p("a.txt"), p("x", "copy.txt")),
	copyExclusive: (f) => f.copyFile(p("a.txt"), p("x", "copy.txt"), fs.constants.COPYFILE_EXCL),
	copyOnItself: (f) => f.copyFile(p("a.txt"), p("a.txt")),
	stillThere: (f) => f.readFile(p("a.txt"), "utf8"),
	copyMissing: (f) => f.copyFile(p("nope"), p("z")),
	rename: (f) => f.rename(p("new.txt"), p("x", "y", "moved.txt")),
	renameMissing: (f) => f.rename(p("nope"), p("z")),
	symlink: (f) => f.symlink("a.txt", p("link")),
	readlink: (f) => f.readlink(p("link")),
	lstat: async (f) => [(await f.lstat(p("link"))).isSymbolicLink(), (await f.stat(p("link"))).isSymbolicLink()],
	realpath: (f) => f.realpath(p("x", "..", "link")),
	readdir: (f) => f.readdir(dir),
	readdirTypes: async (f) => (await f.readdir(dir, { withFileTypes: true })).map((e) => [e.name, e.isFile(), e.isDirectory(), e.isSymbolicLink(), e.parentPath === dir]),
	readdirRecursive: async (f) => (await f.readdir(dir, { recursive: true })).sort(),
	readdirFile: (f) => f.readdir(p("a.txt")),
	access: (f) => f.access(p("a.txt"), fs.constants.R_OK),
	accessMissing: (f) => f.access(p("nope")),
	chmod: (f) => f.chmod(p("a.txt"), 0o600),
	chmodded: async (f) => ((await f.stat(p("a.txt"))).mode & 0o777).toString(8),
	utimes: (f) => f.utimes(p("a.txt"), 1000, new Date(2000000)),
	utimed: async (f) => { const s = await f.stat(p("a.txt")); return [s.atimeMs, s.mtimeMs, s.mtime] },
	truncate: (f) => f.truncate(p("a.txt"), 3),
	truncated: (f) => f.readFile(p("a.txt")),
	unlinkDir: (f) => Promise.resolve().then(() => f.unlink(p("d"))).catch((e) => ["EPERM", "EISDIR"].includes(e.code)),
	rmdirFile: (f) => f.rmdir(p("a.txt")),
	rmdirFull: async (f) => { try { await f.rmdir(p("x")) } catch (e) { return e.code } },
	rmDir: async (f) => { try { await f.rm(p("x")) } catch (e) { return e.code } },
	rmMissing: async (f) => { try { await f.rm(p("nope")) } catch (e) { return e.code } },
	rmForce: (f) => f.rm(p("nope"), { force: true }),
	rmRecursive: (f) => f.rm(p("x"), { recursive: true }),
	rmLink: (f) => f.rm(p("link")),
	unlink: (f) => f.unlink(p("a.txt")),
	unlinkMissing: (f) => f.unlink(p("a.txt")),
	rmdir: (f) => f.rmdir(p("d")),
	left: (f) => f.readdir(dir),
	clean: async (f) => { for (const n of await f.readdir(dir)) await f.rm(p(n)) },
}
const pick = (get) => new Proxy({}, { get: (_, k) => get(k) })
const kinds = {
	sync: pick((k) => fs[k + "Sync"]),
	promises: pick((k) => fsp[k]),
	callback: pick((k) => (...args) => new Promise((resolve, reject) => fs[k](...args, (e, v) => (e ? reject(e) : resolve(v))))),
}
globalThis.__finished = (async () => {
	for (const [kind, f] of Object.entries(kinds)) {
		for (const [name, step] of Object.entries(steps)) {
			let r
			try { r = show(await step(f)) } catch (e) { r = clean(failed(e)) }
			out(kind + " " + name + ": " + r)
		}
	}
	out("exists: " + [fs.existsSync(dir), fs.existsSync(p("nope")), fs.existsSync(5), await util.promisify(fs.exists)(dir), fs.statSync(p("nope"), { throwIfNoEntry: false })])
	out("promisify: " + (await util.promisify(fs.readdir)(dir)))
	let order = []
	setTimeout(() => order.push("timeout")); setImmediate(() => order.push("immediate")); process.nextTick((v) => order.push(v), "tick"); queueMicrotask(() => order.push("micro"))
	await require("timers/promises").setTimeout(20)
	out("timers: " + [order.length, await require("timers/promises").setTimeout(1, "v")])
	const E = require("events"), e = new E()
	setTimeout(() => e.emit("x", 1, 2), 1)
	out("events once: " + (await E.once(e, "x")))
	setTimeout(() => { e.emit("y", 1); e.emit("y", 2) }, 1)
	const got = []
	for await (const [v] of E.on(e, "y")) { got.push(v); if (v === 2) break }
	out("events on: " + got + " " + e.listenerCount("y"))
	out("callbackify: " + (await new Promise((r) => util.callbackify(async (a) => a + 1)(1, (err, v) => r([err, v])))))
	const a = require("assert")
	await a.rejects(Promise.reject(new TypeError("x")), TypeError)
	out("rejects: " + (await a.rejects(async () => {}).catch((e) => e.code)))
	out("randomBytes: " + (await new Promise((r) => require("crypto").randomBytes(4, (err, b) => r([err, b.length])))))
	const c = require("crypto"), b64 = (b) => Buffer.from(b).toString("base64")
	out("kdf: " + [b64(await util.promisify(c.pbkdf2)("p", "s", 10, 16, "sha256")), b64(await util.promisify(c.hkdf)("sha256", "k", "s", "i", 16)), b64(await util.promisify(c.scrypt)("p", "s", 16)), b64(await util.promisify(c.scrypt)("p", "s", 16, { N: 1024 }))])
	out("kdf error: " + (await new Promise((r) => { try { c.pbkdf2("p", "s", 1, 8, "nope", (e) => r("callback " + e.code)) } catch (e) { r("thrown " + e.code) } })))
	for (const [kind, cp] of [["cpSync", async (...a) => fs.cpSync(...a)], ["cp", util.promisify(fs.cp)], ["promises.cp", fs.promises.cp]]) {
		const d = p("cp-" + kind), q = (...n) => path.join(d, ...n)
		const tree = (at) => fs.readdirSync(at, { recursive: true }).sort().map((n) => n + (fs.lstatSync(path.join(at, n)).isFile() ? "=" + fs.readFileSync(path.join(at, n)) : "")).join(" ")
		const attempt = async (name, ...a) => { let r; try { r = await cp(...a) } catch (e) { r = e.code } out(kind + " " + name + ": " + r + " | " + tree(d)) }
		fs.mkdirSync(q("a", "sub", "empty"), { recursive: true })
		fs.writeFileSync(q("a", "x"), "1"); fs.writeFileSync(q("a", "sub", "y"), "2", { mode: 0o640 }); fs.utimesSync(q("a", "x"), 1000, 2000)
		await attempt("file", q("a", "x"), q("new", "x"))
		await attempt("folder without recursive", q("a"), q("b"))
		await attempt("folder", q("a"), q("b"), { recursive: true, preserveTimestamps: true })
		out(kind + " kept: " + [fs.statSync(q("b", "x")).mtimeMs, (fs.statSync(q("b", "sub", "y")).mode & 0o777).toString(8)])
		fs.writeFileSync(q("b", "x"), "changed")
		await attempt("no force", q("a"), q("b"), { recursive: true, force: false })
		await attempt("error on exist", q("a", "x"), q("b", "x"), { force: false, errorOnExist: true })
		await attempt("force", q("a"), q("b"), { recursive: true })
		await attempt("filter", q("a"), q("f"), { recursive: true, filter: (s) => !s.endsWith("sub") })
		await attempt("into itself", q("a"), q("a", "sub", "in"), { recursive: true })
		await attempt("onto itself", q("a"), q("a"), { recursive: true })
		await attempt("folder onto file", q("a"), q("b", "x"), { recursive: true })
		await attempt("file onto folder", q("a", "x"), q("b", "sub"))
		await attempt("missing", q("zz"), q("yy"))
		fs.symlinkSync("x", q("a", "link"))
		await attempt("link", q("a"), q("l"), { recursive: true })
		out(kind + " link: " + path.relative(fs.realpathSync(d), fs.realpathSync(q("l", "link"))) + " " + fs.readFileSync(q("l", "link")))
		// Node 24's cpSync leaves links inside the folder as links
		if (kind !== "cpSync") await attempt("dereference", q("a"), q("m"), { recursive: true, dereference: true })
	}
	fs.rmSync(dir, { recursive: true })
	out("done")
})()
