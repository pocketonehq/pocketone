// The web's file system (WHATWG File System): navigator.storage.getDirectory(), a folder of the app's own, over fs.js.
// Handles hold a path in it, as a list of names. webfs.go keeps the locks the app and its workers share.
"use strict"
const fs = require("fs"), path = require("path")
const { DOMException } = require("internal/errors")
const { DiskPart, fileOf } = require("internal/blob")
const { WritableStream } = require("internal/webstreams")
const folder = native("webfsDir"), validName = native("webfsValidName"), mimeType = native("webfsMimeType")
const lock = native("webfsLock"), unlock = native("webfsUnlock"), locked = native("webfsLocked")

const own = Symbol("own")
let root, files, temp
const ready = async () => {
	if (files) return
	const dir = folder()
	if (!dir) throw new DOMException("There is no storage folder here", "SecurityError")
	root ??= (async () => {
		for (const d of ["files", "tmp"]) await fs.promises.mkdir(path.join(dir, d), { recursive: true })
		temp = path.join(dir, "tmp")
		// what a crash left of files that were being written
		for (const name of await fs.promises.readdir(temp)) {
			const p = path.join(temp, name), s = await fs.promises.stat(p).catch(() => null)
			if (s && Date.now() - s.mtimeMs > 864e5) await fs.promises.rm(p, { force: true })
		}
		files = path.join(dir, "files")
	})().finally(() => { root = undefined })
	return root
}

const names = { ENOENT: "NotFoundError", EISDIR: "TypeMismatchError", ENOTDIR: "TypeMismatchError", ENOTEMPTY: "InvalidModificationError", ENOSPC: "QuotaExceededError", EMFILE: "InvalidStateError" }
const messages = { NotFoundError: "The file or folder doesn't exist", TypeMismatchError: "It is a folder where a file was asked for, or a file where a folder was", InvalidModificationError: "The folder isn't empty" }
const domError = (e) => {
	if (e instanceof DOMException || !e?.code || typeof e.code !== "string") return e
	const name = names[e.code] ?? "NoModificationAllowedError"
	return new DOMException(messages[name] ?? e.code, name)
}
const attempt = async (f) => { try { return await f() } catch (e) { throw domError(e) } }
const lockOr = (p, kind) => { if (!lock(p, kind)) throw new DOMException("The file is open elsewhere", "NoModificationAllowedError") }

let partsOf, kindOf
class FileSystemHandle {
	#kind; #parts
	static {
		partsOf = (h) => h.#parts
		kindOf = (h) => (h !== null && typeof h === "object" && #parts in h ? h.#kind : undefined)
	}
	constructor(token, kind, parts) {
		if (token !== own) throw Object.assign(new TypeError("Illegal constructor"), { code: "ERR_ILLEGAL_CONSTRUCTOR" })
		this.#kind = kind
		this.#parts = parts
	}
	get kind() { return this.#kind }
	get name() { return this.#parts.at(-1) ?? "" }
	async isSameEntry(other) {
		if (!kindOf(other)) throw new TypeError("isSameEntry: expected a FileSystemHandle")
		return other.#kind === this.#kind && other.#parts.join("/") === this.#parts.join("/")
	}
	get [Symbol.toStringTag]() { return "FileSystemHandle" }
}
const diskPath = (h) => path.join(files, ...partsOf(h))

class FileSystemFileHandle extends FileSystemHandle {
	getFile() {
		return attempt(async () => {
			await ready()
			const p = diskPath(this), s = await fs.promises.stat(p)
			if (!s.isFile()) throw new DOMException(messages.TypeMismatchError, "TypeMismatchError")
			return fileOf([new DiskPart(p, 0, s.size, s)], s.size, mimeType(this.name), this.name, Math.trunc(s.mtimeMs))
		})
	}
	createWritable(options = undefined) {
		return attempt(async () => {
			await ready()
			const to = diskPath(this)
			await fs.promises.access(to)
			lockOr(to, "writable")
			const from = path.join(temp, crypto.randomUUID())
			try {
				if (options?.keepExistingData) await fs.promises.copyFile(to, from)
				return new FileSystemWritableFileStream(own, await fs.promises.open(from, options?.keepExistingData ? "r+" : "w+"), from, to)
			} catch (e) {
				unlock(to)
				await fs.promises.rm(from, { force: true })
				throw e
			}
		})
	}
	get [Symbol.toStringTag]() { return "FileSystemFileHandle" }
}

class FileSystemDirectoryHandle extends FileSystemHandle {
	async #child(kind, name, options) {
		name = String(name)
		if (!validName(name)) throw new TypeError("Name is not allowed: " + JSON.stringify(name))
		await ready()
		const h = new (kind === "file" ? FileSystemFileHandle : FileSystemDirectoryHandle)(own, kind, [...partsOf(this), name])
		const p = diskPath(h)
		let s = await fs.promises.stat(p).catch((e) => { if (e.code !== "ENOENT" || !options?.create) throw e })
		if (!s) {
			await (kind === "file" ? fs.promises.appendFile(p, "") : fs.promises.mkdir(p)).catch((e) => { if (e.code !== "EEXIST") throw e }) // made meanwhile
			s = await fs.promises.stat(p)
		}
		if (kind === "file" ? !s.isFile() : !s.isDirectory()) throw new DOMException(messages.TypeMismatchError, "TypeMismatchError")
		return h
	}
	getFileHandle(name, options = undefined) { return attempt(() => this.#child("file", name, options)) }
	getDirectoryHandle(name, options = undefined) { return attempt(() => this.#child("directory", name, options)) }
	removeEntry(name, options = undefined) {
		return attempt(async () => {
			name = String(name)
			if (!validName(name)) throw new TypeError("Name is not allowed: " + JSON.stringify(name))
			await ready()
			const p = path.join(diskPath(this), name)
			const s = await fs.promises.lstat(p)
			if (locked(p)) throw new DOMException("The file, or one in the folder, is open", "NoModificationAllowedError")
			if (!s.isDirectory()) return fs.promises.unlink(p)
			return options?.recursive ? fs.promises.rm(p, { recursive: true }) : fs.promises.rmdir(p)
		})
	}
	async resolve(handle) {
		if (!kindOf(handle)) throw new TypeError("resolve: expected a FileSystemHandle")
		const mine = partsOf(this), its = partsOf(handle)
		return mine.every((n, i) => its[i] === n) ? its.slice(mine.length) : null
	}
	async *entries() {
		const list = await attempt(async () => { await ready(); return fs.promises.readdir(diskPath(this), { withFileTypes: true }) })
		for (const e of list) {
			const kind = e.isFile() ? "file" : e.isDirectory() ? "directory" : null
			if (kind) yield [e.name, new (kind === "file" ? FileSystemFileHandle : FileSystemDirectoryHandle)(own, kind, [...partsOf(this), e.name])]
		}
	}
	async *keys() { for await (const [name] of this.entries()) yield name }
	async *values() { for await (const [, handle] of this.entries()) yield handle }
	get [Symbol.toStringTag]() { return "FileSystemDirectoryHandle" }
}
Object.defineProperty(FileSystemDirectoryHandle.prototype, Symbol.asyncIterator, { value: FileSystemDirectoryHandle.prototype.entries, writable: true, configurable: true })

const sizeOf = (n, what) => {
	n = Number(n)
	if (!Number.isFinite(n) || n < 0) throw new TypeError(what + " must be a number, 0 or more")
	return Math.trunc(n)
}

// What is written goes to a file of its own, which replaces the real one at close.
class FileSystemWritableFileStream extends WritableStream {
	constructor(token, file, from, to) {
		if (token !== own) throw Object.assign(new TypeError("Illegal constructor"), { code: "ERR_ILLEGAL_CONSTRUCTOR" })
		let at = 0
		const discard = async () => {
			unlock(to)
			await file.close().catch(() => {})
			await fs.promises.rm(from, { force: true })
		}
		const write = async (chunk) => {
			let command = chunk
			if (chunk === null || typeof chunk !== "object" || ArrayBuffer.isView(chunk) || chunk instanceof ArrayBuffer || chunk instanceof Blob) command = { type: "write", data: chunk }
			const { type, data, position, size } = command
			switch (type) {
				case "seek":
					if (position === undefined || position === null) throw new DOMException("seek needs a position", "SyntaxError")
					at = sizeOf(position, "position")
					return
				case "truncate": {
					if (size === undefined || size === null) throw new DOMException("truncate needs a size", "SyntaxError")
					const n = sizeOf(size, "size")
					await file.truncate(n)
					at = Math.min(at, n)
					return
				}
				case "write": break
				default: throw new TypeError("write: type must be write, seek or truncate")
			}
			if (data === undefined || data === null) throw new DOMException("write needs data", "SyntaxError")
			if (position !== undefined && position !== null) at = sizeOf(position, "position")
			for await (const b of data instanceof Blob ? data.stream() : [data instanceof ArrayBuffer ? new Uint8Array(data) : ArrayBuffer.isView(data) ? data : Buffer.from(String(data))]) {
				let bytes = new Uint8Array(b.buffer, b.byteOffset, b.byteLength)
				while (bytes.length > 0) {
					const { bytesWritten } = await file.write(bytes, 0, bytes.length, at)
					at += bytesWritten
					bytes = bytes.subarray(bytesWritten)
				}
			}
		}
		super({
			write: (chunk) => attempt(() => write(chunk)).catch(async (e) => { await discard(); throw e }),
			close: () => attempt(async () => {
				try {
					await file.close()
					await fs.promises.rename(from, to)
				} finally { await discard() }
			}),
			abort: discard,
		})
	}
	async #do(chunk) {
		const w = this.getWriter()
		try { await w.write(chunk) } finally { w.releaseLock() }
	}
	write(data) { return this.#do(data) }
	seek(position) { return this.#do({ type: "seek", position }) }
	truncate(size) { return this.#do({ type: "truncate", size }) }
	get [Symbol.toStringTag]() { return "FileSystemWritableFileStream" }
}

const viewOf = (b) => {
	if (b instanceof ArrayBuffer) return new Uint8Array(b)
	if (ArrayBuffer.isView(b)) return new Uint8Array(b.buffer, b.byteOffset, b.byteLength)
	throw new TypeError("expected an ArrayBuffer or a view of one")
}
class FileSystemSyncAccessHandle {
	#fd; #path; #mode
	#at = 0
	constructor(token, fd, path, mode) {
		if (token !== own) throw Object.assign(new TypeError("Illegal constructor"), { code: "ERR_ILLEGAL_CONSTRUCTOR" })
		this.#fd = fd
		this.#path = path
		this.#mode = mode
	}
	get mode() { return this.#mode }
	#open(f) {
		if (this.#fd === undefined) throw new DOMException("The access handle is closed", "InvalidStateError")
		try { return f(this.#fd) } catch (e) { throw domError(e) }
	}
	read(buffer, options = undefined) { return this.#move(fs.readSync, viewOf(buffer), options) }
	write(buffer, options = undefined) { return this.#move(fs.writeSync, viewOf(buffer), options) }
	#move(f, b, options) {
		const at = options?.at === undefined ? this.#at : sizeOf(options.at, "at")
		return this.#open((fd) => {
			const n = b.length === 0 ? 0 : f(fd, b, 0, b.length, at)
			this.#at = at + n
			return n
		})
	}
	truncate(size) {
		const n = sizeOf(size, "size")
		this.#open((fd) => fs.ftruncateSync(fd, n))
		this.#at = Math.min(this.#at, n)
	}
	getSize() { return this.#open((fd) => fs.fstatSync(fd).size) }
	flush() { this.#open((fd) => fs.fsyncSync(fd)) }
	close() {
		if (this.#fd === undefined) return
		const fd = this.#fd
		this.#fd = undefined
		unlock(this.#path)
		fs.closeSync(fd)
	}
	get [Symbol.toStringTag]() { return "FileSystemSyncAccessHandle" }
}

// In workers only, as in browsers: its calls hold up the JS they run in.
if (globalThis.DedicatedWorkerGlobalScope) {
	Object.defineProperty(FileSystemFileHandle.prototype, "createSyncAccessHandle", { writable: true, configurable: true, value: function createSyncAccessHandle(options = undefined) {
		return attempt(async () => {
			const mode = options?.mode ?? "readwrite"
			if (!["readwrite", "read-only", "readwrite-unsafe"].includes(mode)) throw new TypeError("createSyncAccessHandle: unknown mode " + mode)
			await ready()
			const p = diskPath(this)
			await fs.promises.access(p)
			lockOr(p, mode === "readwrite" ? "" : mode)
			try {
				return new FileSystemSyncAccessHandle(own, fs.openSync(p, mode === "read-only" ? "r" : "r+"), p, mode)
			} catch (e) {
				unlock(p)
				throw e
			}
		})
	} })
}

class StorageManager {
	constructor(token) { if (token !== own) throw Object.assign(new TypeError("Illegal constructor"), { code: "ERR_ILLEGAL_CONSTRUCTOR" }) }
	getDirectory() { return attempt(async () => { await ready(); return new FileSystemDirectoryHandle(own, "directory", []) }) }
	async persist() { return true }
	async persisted() { return true }
	get [Symbol.toStringTag]() { return "StorageManager" }
}

module.exports = {
	FileSystemHandle, FileSystemFileHandle, FileSystemDirectoryHandle, FileSystemWritableFileStream, FileSystemSyncAccessHandle, StorageManager,
	storage: new StorageManager(own),
	// for structuredClone and postMessage
	handleParts: (v) => (kindOf(v) ? [kindOf(v), partsOf(v)] : undefined),
	handleFrom: (kind, parts) => new (kind === "file" ? FileSystemFileHandle : FileSystemDirectoryHandle)(own, kind, parts),
}
