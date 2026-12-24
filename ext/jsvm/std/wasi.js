// WASI preview 1 over this engine's fs, crypto and clocks: Node's WASI class, and WASI.run for a whole program.
"use strict"
const fs = require("fs"), path = require("path")
const { randomFillSync } = require("crypto")
const { codes: { ERR_INVALID_ARG_TYPE, ERR_INVALID_ARG_VALUE, ERR_WASI_ALREADY_STARTED } } = require("internal/errors")
const { validateBoolean, validateFunction, validateInteger, validateObject, validateString } = require("internal/validators")
const { WebAssembly } = require("internal/wasm")
const now = native("now")
const { constants } = fs

const BADF = 8, EXIST = 20, INVAL = 28, IO = 29, ISDIR = 31, NOENT = 44, NOTDIR = 54, NOTSUP = 58, SPIPE = 70, NOTCAPABLE = 76
const ERRNO = {
	E2BIG: 1, EACCES: 2, EAGAIN: 6, EBADF: BADF, EBUSY: 10, EDQUOT: 19, EEXIST: EXIST, EFBIG: 22, EILSEQ: 25, EINTR: 27,
	EINVAL: INVAL, EIO: IO, EISDIR: ISDIR, ELOOP: 32, EMFILE: 33, EMLINK: 34, ENAMETOOLONG: 37, ENFILE: 41, ENODEV: 43,
	ENOENT: NOENT, ENOMEM: 48, ENOSPC: 51, ENOSYS: 52, ENOTDIR: NOTDIR, ENOTEMPTY: 55, ENOTSUP: NOTSUP, ENOTTY: 59,
	ENXIO: 60, EOVERFLOW: 61, EPERM: 63, EPIPE: 64, ERANGE: 68, EROFS: 69, ESPIPE: SPIPE, ETXTBSY: 74, EXDEV: 75,
}
const CHAR = 2, DIR = 3, FILE = 4, LINK = 7
const RIGHTS = 0x1fffffffn, READ = 1n << 1n, WRITE = 1n << 6n
const text = new TextDecoder(), bytes = new TextEncoder()
const exited = Symbol("exit")

class Errno { constructor(n) { this.n = n } }
const fail = (n) => { throw new Errno(n) }
const typeOf = (s) => (s.isDirectory() ? DIR : s.isFile() ? FILE : s.isSymbolicLink() ? LINK : s.isCharacterDevice() ? CHAR : 0)
const ns = (ms) => BigInt(Math.round(ms * 1e6))
const seconds = (t) => Number(t) / 1e9
const inside = (root, p) => p === root || p.startsWith(root.endsWith(path.sep) ? root : root + path.sep)

// What a program's fd 0, 1 and 2 are when they aren't files: nothing to read, and the app's log.
const noInput = { read: () => 0 }
const toLog = (log) => {
	let rest = "", decoder = new TextDecoder()
	return {
		write(b) {
			rest += decoder.decode(b, { stream: true })
			const end = rest.lastIndexOf("\n")
			if (end >= 0) { console[log](rest.slice(0, end)); rest = rest.slice(end + 1) }
		},
		end() { if (rest !== "") { console[log](rest); rest = "" } },
	}
}

class System {
	memory
	#args
	#env
	#fds = new Map()

	constructor(args, env, preopens, stdio) {
		const zero = (s) => bytes.encode(s + "\0")
		this.#args = args.map(zero)
		this.#env = env.map(zero)
		stdio.forEach((s, i) => this.#fds.set(i, typeof s === "object" ? { stream: s, type: CHAR } : { fd: s, type: CHAR, given: true }))
		for (const [name, dir] of preopens) {
			const root = fs.realpathSync(dir)
			if (!fs.statSync(root).isDirectory()) throw Object.assign(new Error("ENOTDIR: not a directory, uvwasi_init"), { code: "ENOTDIR" })
			this.#add({ type: DIR, dir: root, root, name: bytes.encode(name) })
		}
	}

	#add(entry) {
		let n = 3
		while (this.#fds.has(n)) n++
		this.#fds.set(n, entry)
		return n
	}
	end() {
		for (const e of this.#fds.values()) {
			if (e.stream) e.stream.end?.()
			else if (e.fd !== undefined && !e.given) try { fs.closeSync(e.fd) } catch {}
		}
		this.#fds.clear()
	}

	get #view() { return new DataView(this.memory.buffer) }
	#bytes(p, n) { return new Uint8Array(this.memory.buffer, p >>> 0, n >>> 0) }
	#entry(fd) { return this.#fds.get(fd) ?? fail(BADF) }
	#dir(fd) { const e = this.#entry(fd); return e.type === DIR ? e : fail(NOTDIR) }
	#file(fd) { const e = this.#entry(fd); return e.type === DIR ? fail(BADF) : e }
	#buffers(iovs, n) {
		const v = this.#view, out = []
		for (let i = 0, p = iovs >>> 0; i < n; i++, p += 8) out.push(this.#bytes(v.getUint32(p, true), v.getUint32(p + 4, true)))
		return out
	}

	// The host's path of p in fd's folder. Nothing outside the folder the program was given is reachable, by "..", an
	// absolute path or a link.
	#path(fd, p, n, follow) {
		const e = this.#dir(fd), rel = text.decode(this.#bytes(p, n))
		if (rel === "" || rel.includes("\0")) fail(rel === "" ? NOENT : INVAL)
		if (path.isAbsolute(rel)) fail(NOTCAPABLE)
		const full = path.join(e.dir, rel)
		if (!inside(e.root, full)) fail(NOTCAPABLE)
		if (full === e.root) return full
		const real = path.join(fs.realpathSync(path.dirname(full)), path.basename(full))
		if (!inside(e.root, real)) fail(NOTCAPABLE)
		let link = false
		try { link = fs.lstatSync(real).isSymbolicLink() } catch (err) { if (err.code !== "ENOENT") throw err }
		if (!link || !follow) return real
		const target = fs.realpathSync(real)
		return inside(e.root, target) ? target : fail(NOTCAPABLE)
	}

	#putStat(p, s) {
		const v = this.#view
		p >>>= 0
		v.setBigUint64(p, BigInt(s.dev), true)
		v.setBigUint64(p + 8, BigInt(s.ino), true)
		v.setBigUint64(p + 16, 0n, true)
		v.setUint8(p + 16, typeOf(s))
		v.setBigUint64(p + 24, BigInt(s.nlink), true)
		v.setBigUint64(p + 32, BigInt(s.size), true)
		v.setBigUint64(p + 40, ns(s.atimeMs), true)
		v.setBigUint64(p + 48, ns(s.mtimeMs), true)
		v.setBigUint64(p + 56, ns(s.ctimeMs), true)
	}
	#strings(list, pointers, at) {
		const v = this.#view
		list.forEach((s, i) => {
			v.setUint32((pointers >>> 0) + i * 4, at, true)
			this.#bytes(at, s.length).set(s)
			at += s.length
		})
	}
	#sizes(list, count, size) {
		const v = this.#view
		v.setUint32(count >>> 0, list.length, true)
		v.setUint32(size >>> 0, list.reduce((n, s) => n + s.length, 0), true)
	}

	calls = {
		args_get: (pointers, at) => this.#strings(this.#args, pointers, at >>> 0),
		args_sizes_get: (count, size) => this.#sizes(this.#args, count, size),
		environ_get: (pointers, at) => this.#strings(this.#env, pointers, at >>> 0),
		environ_sizes_get: (count, size) => this.#sizes(this.#env, count, size),
		clock_res_get: (id, out) => {
			if (id > 3) fail(INVAL)
			this.#view.setBigUint64(out >>> 0, 1000n, true)
		},
		clock_time_get: (id, precision, out) => {
			if (id > 3) fail(INVAL)
			this.#view.setBigUint64(out >>> 0, ns(id === 0 ? Date.now() : now()), true)
		},
		random_get: (p, n) => { randomFillSync(this.#bytes(p, n)) },
		sched_yield: () => {},
		proc_exit: (code) => { throw { [exited]: code } },
		proc_raise: () => fail(NOTSUP),

		fd_advise: (fd) => { this.#file(fd) },
		fd_allocate: (fd, offset, length) => {
			const e = this.#file(fd)
			const end = Number(offset + length)
			if (e.fd === undefined) fail(SPIPE)
			if (fs.fstatSync(e.fd).size < end) fs.ftruncateSync(e.fd, end)
		},
		fd_close: (fd) => {
			const e = this.#entry(fd)
			this.#fds.delete(fd)
			if (e.stream) e.stream.end?.()
			else if (e.fd !== undefined && !e.given) fs.closeSync(e.fd)
		},
		fd_datasync: (fd) => { const e = this.#file(fd); if (e.fd > 2) fs.fdatasyncSync(e.fd) },
		fd_sync: (fd) => { const e = this.#file(fd); if (e.fd > 2) fs.fsyncSync(e.fd) },
		fd_fdstat_get: (fd, p) => {
			const e = this.#entry(fd), v = this.#view
			p >>>= 0
			v.setBigUint64(p, 0n, true)
			v.setUint8(p, e.type)
			v.setUint16(p + 2, e.append ? 1 : 0, true)
			const rights = e.type === CHAR ? RIGHTS & ~(1n << 2n | 1n << 5n) : RIGHTS // a terminal or pipe has no place to seek to
			v.setBigUint64(p + 8, rights, true)
			v.setBigUint64(p + 16, e.type === DIR ? RIGHTS : 0n, true)
		},
		fd_fdstat_set_flags: (fd, flags) => {
			const e = this.#file(fd)
			if (flags & ~5) fail(NOTSUP)
			e.append = (flags & 1) !== 0
		},
		fd_fdstat_set_rights: (fd) => { this.#entry(fd) },
		fd_filestat_get: (fd, p) => {
			const e = this.#entry(fd)
			if (e.dir !== undefined) return this.#putStat(p, fs.statSync(e.dir))
			if (e.type === FILE) return this.#putStat(p, fs.fstatSync(e.fd))
			this.#bytes(p, 64).fill(0)
			this.#view.setUint8((p >>> 0) + 16, e.type)
		},
		fd_filestat_set_size: (fd, size) => { const e = this.#file(fd); if (e.type !== FILE) fail(INVAL); fs.ftruncateSync(e.fd, Number(size)) },
		fd_filestat_set_times: (fd, atim, mtim, flags) => {
			const e = this.#entry(fd)
			if (e.dir === undefined && e.type !== FILE) fail(INVAL)
			const old = e.dir !== undefined ? fs.statSync(e.dir) : fs.fstatSync(e.fd)
			const [a, m] = times(old, atim, mtim, flags)
			if (e.dir !== undefined) fs.utimesSync(e.dir, a, m)
			else fs.futimesSync(e.fd, a, m)
		},
		fd_read: (fd, iovs, n, out) => {
			const e = this.#file(fd)
			let total = 0
			for (const b of this.#buffers(iovs, n)) {
				if (b.length === 0) continue
				const got = this.#read(e, b, e.type === FILE ? e.at : null)
				if (e.type === FILE) e.at += got
				total += got
				if (got < b.length) break
			}
			this.#view.setUint32(out >>> 0, total, true)
		},
		fd_pread: (fd, iovs, n, offset, out) => {
			const e = this.#file(fd)
			if (e.type !== FILE) fail(SPIPE)
			let total = 0
			for (const b of this.#buffers(iovs, n)) {
				if (b.length === 0) continue
				const got = this.#read(e, b, Number(offset) + total)
				total += got
				if (got < b.length) break
			}
			this.#view.setUint32(out >>> 0, total, true)
		},
		fd_write: (fd, iovs, n, out) => {
			const e = this.#file(fd)
			let total = 0
			for (const b of this.#buffers(iovs, n)) {
				if (b.length === 0) continue
				if (e.type === FILE && e.append) e.at = fs.fstatSync(e.fd).size
				const wrote = this.#write(e, b, e.type === FILE ? e.at : null)
				if (e.type === FILE) e.at += wrote
				total += wrote
			}
			this.#view.setUint32(out >>> 0, total, true)
		},
		fd_pwrite: (fd, iovs, n, offset, out) => {
			const e = this.#file(fd)
			if (e.type !== FILE) fail(SPIPE)
			let total = 0
			for (const b of this.#buffers(iovs, n)) if (b.length > 0) total += this.#write(e, b, Number(offset) + total)
			this.#view.setUint32(out >>> 0, total, true)
		},
		fd_seek: (fd, offset, whence, out) => {
			const e = this.#file(fd)
			if (e.type !== FILE) fail(SPIPE)
			const from = whence === 0 ? 0 : whence === 1 ? e.at : whence === 2 ? fs.fstatSync(e.fd).size : fail(INVAL)
			const at = from + Number(offset)
			if (at < 0) fail(INVAL)
			e.at = at
			this.#view.setBigUint64(out >>> 0, BigInt(at), true)
		},
		fd_tell: (fd, out) => {
			const e = this.#file(fd)
			if (e.type !== FILE) fail(SPIPE)
			this.#view.setBigUint64(out >>> 0, BigInt(e.at), true)
		},
		fd_prestat_get: (fd, p) => {
			const e = this.#entry(fd)
			if (e.name === undefined) fail(INVAL)
			this.#view.setUint32(p >>> 0, 0, true)
			this.#view.setUint32((p >>> 0) + 4, e.name.length, true)
		},
		fd_prestat_dir_name: (fd, p, n) => {
			const e = this.#entry(fd)
			if (e.name === undefined) fail(INVAL)
			if (n >>> 0 < e.name.length) fail(42)
			this.#bytes(p, e.name.length).set(e.name)
		},
		fd_readdir: (fd, p, n, cookie, out) => {
			const e = this.#dir(fd), buffer = this.#bytes(p, n)
			if (cookie === 0n || !e.list) e.list = fs.readdirSync(e.dir, { withFileTypes: true })
			let used = 0
			for (let i = Number(cookie); i < e.list.length && used < buffer.length; i++) {
				const name = bytes.encode(e.list[i].name), item = new Uint8Array(24 + name.length), v = new DataView(item.buffer)
				v.setBigUint64(0, BigInt(i + 1), true)
				v.setUint32(16, name.length, true)
				v.setUint8(20, typeOf(e.list[i]))
				item.set(name, 24)
				buffer.set(item.subarray(0, buffer.length - used), used)
				used = Math.min(used + item.length, buffer.length)
			}
			this.#view.setUint32(out >>> 0, used, true)
		},
		fd_renumber: (from, to) => {
			const e = this.#entry(from)
			this.#entry(to)
			if (from === to) return
			this.calls.fd_close(to)
			this.#fds.delete(from)
			this.#fds.set(to, e)
		},

		path_create_directory: (fd, p, n) => { fs.mkdirSync(this.#path(fd, p, n, false)) },
		path_filestat_get: (fd, flags, p, n, out) => {
			this.#putStat(out, fs.lstatSync(this.#path(fd, p, n, (flags & 1) !== 0)))
		},
		path_filestat_set_times: (fd, flags, p, n, atim, mtim, set) => {
			const full = this.#path(fd, p, n, (flags & 1) !== 0), old = fs.lstatSync(full)
			fs.lutimesSync(full, ...times(old, atim, mtim, set))
		},
		path_link: (from, flags, p, n, to, p2, n2) => {
			fs.linkSync(this.#path(from, p, n, (flags & 1) !== 0), this.#path(to, p2, n2, false))
		},
		path_open: (fd, follow, p, n, open, rights, inheriting, flags, out) => {
			const full = this.#path(fd, p, n, (follow & 1) !== 0), { root } = this.#dir(fd)
			let stat
			try { stat = fs.lstatSync(full) } catch (err) { if (err.code !== "ENOENT") throw err }
			if (stat?.isSymbolicLink()) fail(32)
			if (stat && (open & 5) === 5) fail(EXIST)
			if (!stat && !(open & 1)) fail(NOENT)
			if (stat && !stat.isDirectory() && open & 2) fail(NOTDIR)
			let entry
			if (stat?.isDirectory()) {
				if (rights & WRITE && !(open & 2)) fail(ISDIR)
				entry = { type: DIR, dir: full, root }
			} else {
				const write = (rights & WRITE) !== 0n || (open & 8) !== 0
				let mode = !write ? constants.O_RDONLY : rights & READ ? constants.O_RDWR : constants.O_WRONLY
				if (open & 1) mode |= constants.O_CREAT
				if (open & 4) mode |= constants.O_EXCL
				if (open & 8) mode |= constants.O_TRUNC
				entry = { type: FILE, fd: fs.openSync(full, mode, 0o666), at: 0, append: (flags & 1) !== 0 }
			}
			this.#view.setUint32(out >>> 0, this.#add(entry), true)
		},
		path_readlink: (fd, p, n, buffer, size, out) => {
			const target = bytes.encode(fs.readlinkSync(this.#path(fd, p, n, false))).subarray(0, size >>> 0)
			this.#bytes(buffer, target.length).set(target)
			this.#view.setUint32(out >>> 0, target.length, true)
		},
		path_remove_directory: (fd, p, n) => { fs.rmdirSync(this.#path(fd, p, n, false)) },
		path_rename: (fd, p, n, to, p2, n2) => { fs.renameSync(this.#path(fd, p, n, false), this.#path(to, p2, n2, false)) },
		path_symlink: (p, n, fd, p2, n2) => {
			const target = text.decode(this.#bytes(p, n)), at = this.#path(fd, p2, n2, false)
			if (path.isAbsolute(target) || !inside(this.#dir(fd).root, path.join(path.dirname(at), target))) fail(NOTCAPABLE)
			fs.symlinkSync(target, at)
		},
		path_unlink_file: (fd, p, n) => {
			const full = this.#path(fd, p, n, false)
			if (fs.lstatSync(full).isDirectory()) fail(ISDIR)
			fs.unlinkSync(full)
		},

		poll_oneoff: (subs, events, n, out) => {
			if (n === 0) fail(INVAL)
			const v = this.#view, ready = [], clocks = []
			for (let i = 0; i < n; i++) {
				const s = (subs >>> 0) + i * 48, user = v.getBigUint64(s, true), type = v.getUint8(s + 8)
				if (type !== 0) { ready.push([user, type, this.#fds.has(v.getUint32(s + 16, true)) ? 0 : BADF]); continue }
				const id = v.getUint32(s + 16, true), t = Number(v.getBigUint64(s + 24, true)) / 1e6
				const until = v.getUint16(s + 40, true) & 1 ? t - (id === 0 ? Date.now() : now()) : t
				clocks.push([user, Math.max(0, until)])
			}
			if (ready.length === 0) {
				const wait = Math.min(...clocks.map((c) => c[1]))
				if (wait > 0) sleepFor(wait)
				for (const [user, ms] of clocks) if (ms <= wait) ready.push([user, 0, 0])
			}
			const after = this.#view // the memory may have grown meanwhile
			ready.forEach(([user, type, error], i) => {
				const e = (events >>> 0) + i * 32
				this.#bytes(e, 32).fill(0)
				after.setBigUint64(e, user, true)
				after.setUint16(e + 8, error, true)
				after.setUint8(e + 10, type)
				if (type !== 0) after.setBigUint64(e + 16, 1n, true)
			})
			after.setUint32(out >>> 0, ready.length, true)
		},

		sock_accept: () => fail(NOTSUP),
		sock_recv: () => fail(NOTSUP),
		sock_send: () => fail(NOTSUP),
		sock_shutdown: () => fail(NOTSUP),
	}

	#read(e, b, at) {
		if (e.stream) return e.stream.read ? e.stream.read(b) : fail(BADF)
		return fs.readSync(e.fd, b, 0, b.length, at)
	}
	#write(e, b, at) {
		if (!e.stream) return fs.writeSync(e.fd, b, 0, b.length, at)
		if (!e.stream.write) fail(BADF)
		e.stream.write(b)
		return b.length
	}
}

const { sleep } = globalThis
const sleepFor = (ms) => sleep(Math.ceil(ms))
const times = (old, atim, mtim, flags) => {
	if ((flags & 3) === 3 || (flags & 12) === 12) fail(INVAL)
	const pick = (set, current, t, was) => (flags & set ? seconds(t) : flags & current ? Date.now() / 1000 : was / 1000)
	return [pick(1, 2, atim, old.atimeMs), pick(4, 8, mtim, old.mtimeMs)]
}

// Each call answers with an errno: what a system call here throws is the program's to handle.
const imports = (system) => Object.fromEntries(Object.entries(system.calls).map(([name, f]) => [name, {
	[name](...args) {
		if (!system.memory) throw Object.assign(new Error("wasi.start() has not been called"), { code: "ERR_WASI_NOT_STARTED" })
		try {
			f(...args)
			return 0
		} catch (e) {
			if (e instanceof Errno) return e.n
			if (e instanceof RangeError) return 61 // an address outside the program's memory
			if (typeof e?.code === "string" && e.syscall !== undefined) return ERRNO[e.code] ?? IO
			throw e
		}
	},
}[name]]))

const environment = (env) => Object.entries(env).filter(([, v]) => v !== undefined).map(([k, v]) => k + "=" + v)
const list = (v, name) => { if (!Array.isArray(v)) throw new ERR_INVALID_ARG_TYPE(name, "Array", v); return v.map(String) }

class WASI {
	#system
	#started = false
	#exit
	#name

	constructor(options = {}) {
		validateObject(options, "options")
		const { version, args = [], env = {}, preopens = {}, stdin = 0, stdout = 1, stderr = 2, returnOnExit = true } = options
		validateString(version, "options.version")
		if (version !== "preview1" && version !== "unstable") throw new ERR_INVALID_ARG_VALUE("options.version", version, "unsupported WASI version")
		this.#name = version === "unstable" ? "wasi_unstable" : "wasi_snapshot_preview1"
		const argv = list(args, "options.args")
		validateObject(env, "options.env")
		validateObject(preopens, "options.preopens")
		const stdio = Object.entries({ stdin, stdout, stderr }).map(([name, fd], i) => {
			validateInteger(fd, "options." + name, 0, 2147483647)
			return fd > 2 ? fd : fd === 0 ? noInput : toLog(fd === 1 ? "log" : "error")
		})
		validateBoolean(returnOnExit, "options.returnOnExit")
		this.#exit = returnOnExit
		this.#system = new System(argv, environment(env), Object.entries(preopens).map(([k, v]) => [k, String(v)]), stdio)
		this.wasiImport = imports(this.#system)
	}

	finalizeBindings(instance, { memory = instance?.exports?.memory } = {}) {
		if (this.#started) throw new ERR_WASI_ALREADY_STARTED()
		validateObject(instance, "instance")
		validateObject(instance.exports, "instance.exports")
		if (!(memory instanceof WebAssembly.Memory)) throw new ERR_INVALID_ARG_TYPE("instance.exports.memory", "WebAssembly.Memory", memory)
		this.#system.memory = memory
		this.#started = true
	}

	start(instance) {
		this.finalizeBindings(instance)
		const { _start, _initialize } = instance.exports
		validateFunction(_start, "instance.exports._start")
		if (_initialize !== undefined) throw new ERR_INVALID_ARG_TYPE("instance.exports._initialize", "undefined", _initialize)
		return finish(this.#system, _start, this.#exit)
	}

	initialize(instance) {
		this.finalizeBindings(instance)
		const { _start, _initialize } = instance.exports
		if (_start !== undefined) throw new ERR_INVALID_ARG_TYPE("instance.exports._start", "undefined", _start)
		if (_initialize === undefined) return
		validateFunction(_initialize, "instance.exports._initialize")
		_initialize()
	}

	getImportObject() { return { [this.#name]: this.wasiImport } }

	// Runs a whole WASI program, the way child_process.spawnSync runs a command: input is what it reads from stdin, and
	// the result has what it wrote and the status it exited with. Every run has memory of its own.
	static run(module, options = {}) {
		validateObject(options, "options")
		const { args = [], env = {}, preopens = {}, input, encoding } = options
		if (!(module instanceof WebAssembly.Module)) throw new ERR_INVALID_ARG_TYPE("module", "WebAssembly.Module", module)
		validateObject(env, "options.env")
		validateObject(preopens, "options.preopens")
		let rest = input === undefined || input === null ? new Uint8Array(0) : Buffer.from(input.buffer instanceof ArrayBuffer ? new Uint8Array(input.buffer, input.byteOffset, input.byteLength) : input)
		const stdin = { read(b) { const n = Math.min(b.length, rest.length); b.set(rest.subarray(0, n)); rest = rest.subarray(n); return n } }
		const kept = () => { const parts = []; return { write(b) { parts.push(b.slice()) }, all() { const b = Buffer.concat(parts); return encoding && encoding !== "buffer" ? b.toString(encoding) : b } } }
		const stdout = kept(), stderr = kept()
		const system = new System(list(args, "options.args"), environment(env), Object.entries(preopens).map(([k, v]) => [k, String(v)]), [stdin, stdout, stderr])
		try {
			const calls = imports(system)
			const { exports } = new WebAssembly.Instance(module, { wasi_snapshot_preview1: calls, wasi_unstable: calls })
			validateFunction(exports._start, "module's _start")
			system.memory = exports.memory
			const status = finish(system, exports._start, true)
			return { status, stdout: stdout.all(), stderr: stderr.all() }
		} catch (e) {
			// a program that crashed often says why on stderr first
			if (e instanceof WebAssembly.RuntimeError) { e.stdout = stdout.all(); e.stderr = stderr.all() }
			throw e
		} finally {
			system.end()
		}
	}
}

function finish(system, start, returns) {
	try {
		start()
		return 0
	} catch (e) {
		if (e === null || typeof e !== "object" || !(exited in e)) throw e
		if (!returns) process.exit(e[exited])
		return e[exited]
	} finally {
		system.end()
	}
}

module.exports = { WASI }
