// Files, through fsOp (stdfs.go): the *Sync functions run it on the loop, the others off it.
"use strict"
const { Buffer } = require("buffer")
const { URL, fileURLToPath } = require("internal/url")
const { callbackLast } = require("internal/util")
const { unavailable } = require("internal/stub")
const { codes: { ERR_INVALID_ARG_TYPE, ERR_INVALID_ARG_VALUE } } = require("internal/errors")
const op = native("fsOp"), toBuffer = native("toBuffer")

const constants = {
	F_OK: 0, X_OK: 1, W_OK: 2, R_OK: 4, COPYFILE_EXCL: 1, COPYFILE_FICLONE: 2, COPYFILE_FICLONE_FORCE: 4,
	...native("fsConstants")(),
	S_IFMT: 0o170000, S_IFREG: 0o100000, S_IFDIR: 0o040000, S_IFCHR: 0o020000, S_IFBLK: 0o060000, S_IFIFO: 0o010000, S_IFLNK: 0o120000, S_IFSOCK: 0o140000,
	S_IRWXU: 0o700, S_IRUSR: 0o400, S_IWUSR: 0o200, S_IXUSR: 0o100, S_IRWXG: 0o070, S_IRGRP: 0o040, S_IWGRP: 0o020, S_IXGRP: 0o010,
	S_IRWXO: 0o007, S_IROTH: 0o004, S_IWOTH: 0o002, S_IXOTH: 0o001,
}
const { O_RDONLY, O_WRONLY, O_RDWR, O_CREAT, O_EXCL, O_TRUNC, O_APPEND, O_SYNC } = constants
const flags = {
	r: O_RDONLY, "r+": O_RDWR, w: O_TRUNC | O_CREAT | O_WRONLY, "w+": O_TRUNC | O_CREAT | O_RDWR, a: O_APPEND | O_CREAT | O_WRONLY, "a+": O_APPEND | O_CREAT | O_RDWR,
	wx: O_TRUNC | O_CREAT | O_WRONLY | O_EXCL, "wx+": O_TRUNC | O_CREAT | O_RDWR | O_EXCL, ax: O_APPEND | O_CREAT | O_WRONLY | O_EXCL, "ax+": O_APPEND | O_CREAT | O_RDWR | O_EXCL,
	as: O_APPEND | O_CREAT | O_WRONLY | O_SYNC,
}
const errnos = { ...require("os").constants.errno, ENOTEMPTY: 39, ELOOP: 40, ENAMETOOLONG: 36 }

// ---- arguments ----

const pathOf = (p, name = "path") => {
	if (p instanceof URL) p = fileURLToPath(p)
	else if (p instanceof Uint8Array) p = Buffer.from(p).toString()
	else if (typeof p !== "string") throw new ERR_INVALID_ARG_TYPE(name, ["string", "Buffer", "URL"], p)
	if (p.includes("\0")) throw new ERR_INVALID_ARG_VALUE(name, p, "must be a string, Uint8Array, or URL without null bytes")
	return p
}
const optionsOf = (o) => (typeof o === "string" ? { encoding: o } : o ?? {})
const flagOf = (f, fallback) => {
	if (typeof f === "number") return f
	const n = flags[f ?? fallback]
	if (n === undefined) throw new ERR_INVALID_ARG_VALUE("flags", f)
	return n
}
const modeOf = (m, fallback) => {
	if (m === undefined || m === null) return fallback
	const n = typeof m === "string" ? parseInt(m, 8) : m
	if (typeof n !== "number" || Number.isNaN(n)) throw new ERR_INVALID_ARG_VALUE("mode", m)
	return n
}
const dataOf = (d, encoding) => {
	if (typeof d === "string") return Buffer.from(d, encoding ?? "utf8")
	if (ArrayBuffer.isView(d)) return Buffer.from(d.buffer, d.byteOffset, d.byteLength)
	throw new ERR_INVALID_ARG_TYPE("data", ["string", "Buffer", "TypedArray", "DataView"], d)
}
const msOf = (t) => {
	const n = t instanceof Date ? t.getTime() : Number(t) * 1e3
	if (Number.isNaN(n)) throw new ERR_INVALID_ARG_VALUE("time", t)
	return n
}
const text = (s, o) => (o.encoding === "buffer" ? Buffer.from(s) : s)

// ---- results ----

class Stats {
	constructor([mode, size, mtimeMs, atimeMs, ctimeMs, birthtimeMs, ino, dev, nlink, uid, gid]) {
		Object.assign(this, { dev, mode, nlink, uid, gid, rdev: 0, blksize: 4096, ino, size, blocks: Math.ceil(size / 512), atimeMs, mtimeMs, ctimeMs, birthtimeMs })
		for (const k of ["atime", "mtime", "ctime", "birthtime"]) this[k] = new Date(this[k + "Ms"])
	}
}
class Dirent {
	#type
	constructor(name, parentPath, type) {
		this.name = name
		this.parentPath = this.path = parentPath
		this.#type = type
	}
	static type(d) { return d.#type }
}
for (const [method, type, mode] of [
	["isFile", "f", "S_IFREG"], ["isDirectory", "d", "S_IFDIR"], ["isSymbolicLink", "l", "S_IFLNK"], ["isFIFO", "p", "S_IFIFO"],
	["isSocket", "s", "S_IFSOCK"], ["isCharacterDevice", "c", "S_IFCHR"], ["isBlockDevice", "b", "S_IFBLK"],
]) {
	Stats.prototype[method] = function () { return (this.mode & constants.S_IFMT) === constants[mode] }
	Dirent.prototype[method] = function () { return Dirent.type(this) === type }
}

const check = (r, syscall, path, dest) => {
	if (r.code === "") return r
	const where = (path === undefined ? "" : " '" + path + "'") + (dest === undefined ? "" : " -> '" + dest + "'")
	const e = new Error(r.code + ": " + r.message + ", " + syscall + where)
	if (errnos[r.code]) e.errno = -errnos[r.code]
	e.code = r.code
	e.syscall = syscall
	if (path !== undefined) e.path = path
	if (dest !== undefined) e.dest = dest
	throw e
}

// Each function is written once, as a generator that yields its file calls (or a promise, for cp's filter): run drives it on the loop, runAsync
// awaits each call.
const call = (name, a = "", { b = "", data = null, flag = 0, mode = 0, x = 0, y = 0 } = {}) => [name, a, b, data, flag, mode, x, y]
const run = (g) => {
	let s = g.next()
	while (!s.done) s = g.next(Array.isArray(s.value) ? op(...s.value) : s.value)
	return s.value
}
const runAsync = async (g) => {
	let s = g.next()
	while (!s.done) s = g.next(Array.isArray(s.value) ? await op.async(...s.value) : await s.value)
	return s.value
}

const api = {
	*readFile(path, options) {
		path = pathOf(path)
		const o = optionsOf(options)
		if (o.encoding && o.encoding !== "buffer" && !Buffer.isEncoding(o.encoding)) throw new ERR_INVALID_ARG_VALUE("encoding", o.encoding, "is invalid encoding")
		const r = yield call("read", path)
		if (r.code === "EISDIR") check(r, "read")
		check(r, "open", path)
		const b = Buffer.from(toBuffer(r.data))
		return o.encoding && o.encoding !== "buffer" ? b.toString(o.encoding) : b
	},
	*writeFile(path, data, options) {
		path = pathOf(path)
		const o = optionsOf(options)
		check(yield call("write", path, { data: dataOf(data, o.encoding), flag: flagOf(o.flag, "w"), mode: modeOf(o.mode, 0o666) }), "open", path)
	},
	*appendFile(path, data, options) {
		yield* api.writeFile(path, data, { flag: "a", ...optionsOf(options) })
	},
	*copyFile(from, to, mode = 0) {
		from = pathOf(from, "src")
		to = pathOf(to, "dest")
		check(yield call("copy", from, { b: to, flag: mode & constants.COPYFILE_EXCL }), "copyfile", from, to)
	},
	*truncate(path, length = 0) {
		path = pathOf(path)
		check(yield call("truncate", path, { x: length ?? 0 }), "open", path)
	},
	*stat(path, options) { return yield* stat("stat", path, options) },
	*lstat(path, options) { return yield* stat("lstat", path, options) },
	*access(path, mode = 0) {
		path = pathOf(path)
		const r = check(yield call("stat", path), "access", path)
		if (mode & constants.W_OK && !(r.stat[0] & 0o222)) check({ code: "EACCES", message: "permission denied" }, "access", path)
		if (mode & constants.X_OK && !(r.stat[0] & 0o111)) check({ code: "EACCES", message: "permission denied" }, "access", path)
	},
	*readdir(path, options) {
		path = pathOf(path)
		const o = optionsOf(options), out = [], sep = require("path").sep
		const dirs = [""]
		while (dirs.length) {
			const sub = dirs.shift(), dir = sub ? require("path").join(path, sub) : path
			const entries = check(yield call("readdir", dir), "scandir", dir).entries
			for (let i = 0; i < entries.length; i += 2) {
				const name = entries[i], rel = sub ? sub + sep + name : name
				out.push(o.withFileTypes ? new Dirent(text(name, o), dir, entries[i + 1]) : text(rel, o))
				if (o.recursive && entries[i + 1] === "d") dirs.push(rel)
			}
		}
		return out
	},
	*mkdir(path, options) {
		path = pathOf(path)
		const o = typeof options === "object" && options !== null ? options : { mode: options }
		let first
		if (o.recursive) { // Node returns the first folder it made
			const { dirname, resolve } = require("path")
			for (let p = resolve(path); ; p = dirname(p)) {
				if ((yield call("stat", p)).code !== "ENOENT") break
				first = p
				if (dirname(p) === p) break
			}
		}
		check(yield call(o.recursive ? "mkdirAll" : "mkdir", path, { mode: modeOf(o.mode, 0o777) }), "mkdir", path)
		return first
	},
	*mkdtemp(prefix, options) {
		prefix = pathOf(prefix, "prefix")
		return text(check(yield call("mkdtemp", prefix), "mkdtemp", prefix + "XXXXXX").text, optionsOf(options))
	},
	*rm(path, options) {
		path = pathOf(path)
		const i = yield call("lstat", path)
		if (i.code === "ENOENT" && options?.force) return
		check(i, "lstat", path)
		if ((i.stat[0] & constants.S_IFMT) !== constants.S_IFDIR) return check(yield call("unlink", path), "rm", path), undefined
		if (!options?.recursive) {
			const e = new Error("Path is a directory: rm returned EISDIR (is a directory) " + path)
			throw Object.assign(e, { name: "SystemError", code: "ERR_FS_EISDIR", path, syscall: "rm" })
		}
		check(yield call("removeAll", path), "rm", path)
	},
	*rmdir(path, options) {
		path = pathOf(path)
		check(yield call(options?.recursive ? "removeAll" : "rmdir", path), "rmdir", path)
	},
	*unlink(path) {
		path = pathOf(path)
		check(yield call("unlink", path), "unlink", path)
	},
	*rename(from, to) { yield* pair("rename", from, to, "oldPath", "newPath") },
	*link(from, to) { yield* pair("link", from, to, "existingPath", "newPath") },
	*symlink(target, path) { yield* pair("symlink", target, path, "target", "path") },
	*readlink(path, options) {
		path = pathOf(path)
		return text(check(yield call("readlink", path), "readlink", path).text, optionsOf(options))
	},
	*realpath(path, options) {
		path = pathOf(path)
		return text(check(yield call("realpath", path), "realpath", path).text, optionsOf(options))
	},
	*chmod(path, mode) {
		path = pathOf(path)
		check(yield call("chmod", path, { mode: modeOf(mode) }), "chmod", path)
	},
	*utimes(path, atime, mtime) {
		path = pathOf(path)
		check(yield call("utimes", path, { x: msOf(atime), y: msOf(mtime) }), "utime", path)
	},
}

// ---- cp ----

const cpError = (code, message, dest) => Object.assign(new Error(message + " " + dest), { name: "SystemError", code, syscall: "cp", path: dest })
const kindOf = (r) => (r.code === "" ? r.stat[0] & constants.S_IFMT : 0)
const same = (a, b) => a.code === "" && b.code === "" && a.stat[6] !== 0 && a.stat[6] === b.stat[6] && a.stat[7] === b.stat[7]

function* copyTree(src, dest, o, above) {
	const { join, dirname, resolve, isAbsolute } = require("path")
	if (o.filter) {
		const keep = yield o.filter(src, dest)
		if (typeof keep?.then === "function") throw new ERR_INVALID_ARG_VALUE("options.filter", keep, "must return a boolean, not a promise, in cpSync")
		if (!keep) return
	}
	const from = check(yield call(o.dereference ? "stat" : "lstat", src), o.dereference ? "stat" : "lstat", src)
	const to = yield call(o.dereference ? "stat" : "lstat", dest)
	if (to.code !== "ENOENT") check(to, "lstat", dest)
	const kind = kindOf(from), toDir = kindOf(to) === constants.S_IFDIR
	if (same(from, to)) throw cpError("ERR_FS_CP_EINVAL", "Invalid src or dest: src and dest cannot be the same", dest)
	if (kind === constants.S_IFDIR) {
		if (!o.recursive) throw cpError("ERR_FS_EISDIR", "Recursive option not enabled, cannot copy a directory:", src)
		if (kindOf(to) && !toDir) throw cpError("ERR_FS_CP_DIR_TO_NON_DIR", "Cannot overwrite non-directory with directory", dest)
		if (above.some((a) => same(a, from))) check({ code: "ELOOP", message: "too many symbolic links encountered" }, "cp", src)
		for (let p = resolve(dest); ; p = dirname(p)) { // a folder copied into itself would never end
			if (same(from, yield call("stat", p)) || p === resolve(src)) throw cpError("ERR_FS_CP_EINVAL", "Cannot copy " + src + " to a subdirectory of self", dest)
			if (dirname(p) === p) break
		}
		// the mode last, so a read-only folder can be filled
		if (!toDir) check(yield call("mkdirAll", dest, { mode: 0o777 }), "mkdir", dest)
		const entries = check(yield call("readdir", src), "scandir", src).entries
		for (let i = 0; i < entries.length; i += 2) yield* copyTree(join(src, entries[i]), join(dest, entries[i]), o, [...above, from])
		if (!toDir) check(yield call("chmod", dest, { mode: from.stat[0] & 0o777 }), "chmod", dest)
		return
	}
	if (toDir) throw cpError("ERR_FS_CP_NON_DIR_TO_DIR", "Cannot overwrite directory with non-directory", dest)
	if (kind !== constants.S_IFREG && kind !== constants.S_IFLNK) throw cpError("ERR_FS_CP_UNKNOWN", "Cannot copy a pipe, socket or device:", src)
	if (kindOf(to)) {
		if (!o.force) {
			if (o.errorOnExist) throw cpError("ERR_FS_CP_EEXIST", "Target already exists:", dest)
			return
		}
		check(yield call("unlink", dest), "unlink", dest)
	}
	if (kind === constants.S_IFLNK) {
		let target = check(yield call("readlink", src), "readlink", src).text
		if (!o.verbatimSymlinks && !isAbsolute(target)) target = resolve(dirname(src), target)
		check(yield call("symlink", target, { b: dest }), "symlink", target, dest)
		return
	}
	check(yield call("copy", src, { b: dest, flag: o.mode & constants.COPYFILE_EXCL }), "cp", src, dest)
	if (o.preserveTimestamps) check(yield call("utimes", dest, { x: from.stat[3], y: from.stat[2] }), "utime", dest)
}
api.cp = function* (src, dest, options) {
	src = pathOf(src, "src")
	dest = pathOf(dest, "dest")
	const o = { force: true, mode: 0, ...options }
	const parent = require("path").dirname(dest)
	check(yield call("lstat", src), "lstat", src)
	if (kindOf(yield call("stat", parent)) === 0) yield* api.mkdir(parent, { recursive: true })
	yield* copyTree(src, dest, o, [])
}

function* stat(name, path, options) {
	path = pathOf(path)
	if (options?.bigint) throw new ERR_INVALID_ARG_VALUE("options.bigint", true, "isn't supported")
	const r = yield call(name, path)
	if (options?.throwIfNoEntry === false && (r.code === "ENOENT" || r.code === "ENOTDIR")) return undefined
	return new Stats(check(r, name, path).stat)
}
function* pair(name, a, b, aName, bName) {
	a = pathOf(a, aName)
	b = pathOf(b, bName)
	check(yield call(name, a, { b }), name, a, b)
}

const fs = module.exports = { constants, ...Object.fromEntries(["F_OK", "R_OK", "W_OK", "X_OK"].map((k) => [k, constants[k]])), Stats, Dirent }
const promises = { constants }
const named = (name, f) => Object.defineProperty(f, "name", { value: name })
for (const [name, make] of Object.entries(api)) {
	fs[name + "Sync"] = named(name + "Sync", (...args) => run(make(...args)))
	promises[name] = named(name, (...args) => runAsync(make(...args)))
	fs[name] = named(name, (...args) => {
		const callback = args.pop()
		if (typeof callback !== "function") throw new ERR_INVALID_ARG_TYPE("cb", "function", callback)
		callbackLast(runAsync(make(...args)), callback)
	})
}
fs.existsSync = (path) => {
	try { return run(api.access(path)) === undefined } catch { return false }
}
fs.exists = (path, callback) => { runAsync(api.access(path)).then(() => queueMicrotask(() => callback(true)), () => queueMicrotask(() => callback(false))) }
Object.defineProperty(fs.exists, Symbol.for("nodejs.util.promisify.custom"), { value: (path) => new Promise((resolve) => fs.exists(path, resolve)) })
fs.realpathSync.native = fs.realpathSync
fs.realpath.native = fs.realpath
fs.promises = promises
for (const name of [
	"createReadStream", "createWriteStream", "open", "openSync", "close", "closeSync", "read", "readSync", "write", "writeSync", "fstat", "fstatSync",
	"fsync", "fsyncSync", "ftruncate", "ftruncateSync", "opendir", "opendirSync", "watch", "watchFile", "unwatchFile", "chown", "chownSync",
	"lchown", "lchownSync", "ReadStream", "WriteStream",
]) fs[name] = unavailable("fs." + name)
for (const name of ["open", "opendir", "watch", "chown", "lchown"]) promises[name] = async () => fs[name]()
