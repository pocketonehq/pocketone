// The URL Standard's classes; weburl.go parses.
"use strict"
const { codes: { ERR_INVALID_URL, ERR_INVALID_ARG_TYPE, ERR_INVALID_URL_SCHEME, ERR_INVALID_FILE_URL_PATH, ERR_INVALID_FILE_URL_HOST } } = require("internal/errors")
const { isWindows } = require("internal/util")
const parse = native("urlParse"), setPart = native("urlSet"), percentDecode = native("percentDecode")
const inspectCustom = Symbol.for("nodejs.util.inspect.custom")

// parts by index, as webURL.parts gives them
const HREF = 0, ORIGIN = 1, PROTOCOL = 2, USERNAME = 3, PASSWORD = 4, HOST = 5, HOSTNAME = 6, PORT = 7, PATHNAME = 8, SEARCH = 9, HASH = 10

const wellFormed = (v) => String(v).toWellFormed()

// application/x-www-form-urlencoded
const decodeForm = (s) => (/[%+]/.test(s) ? percentDecode(s.replaceAll("+", " ")) : s)
const parseForm = (s) => {
	const list = []
	for (const part of s.split("&")) {
		if (!part) continue
		const i = part.indexOf("=")
		list.push(i < 0 ? [decodeForm(part), ""] : [decodeForm(part.slice(0, i)), decodeForm(part.slice(i + 1))])
	}
	return list
}
const encodeForm = (s) => encodeURIComponent(s).replace(/[!'()~]|%20/g, (c) => (c === "%20" ? "+" : "%" + c.charCodeAt(0).toString(16).toUpperCase()))

let attach, refresh // reach the private fields from URL

class URLSearchParams {
	#list = []
	#url = null
	static {
		attach = (p, url) => { p.#url = url }
		refresh = (p, query) => { p.#list = parseForm(query) }
	}
	constructor(init = undefined) {
		if (init === undefined || init === null) return
		if (typeof init === "object" || typeof init === "function") {
			const iter = init[Symbol.iterator]
			if (typeof iter === "function") {
				for (const pair of init) {
					if (pair === null || typeof pair !== "object" || typeof pair[Symbol.iterator] !== "function") {
						throw Object.assign(new TypeError("Each query pair must be an iterable [name, value] tuple"), { code: "ERR_INVALID_TUPLE" })
					}
					const p = [...pair]
					if (p.length !== 2) throw Object.assign(new TypeError("Each query pair must be an iterable [name, value] tuple"), { code: "ERR_INVALID_TUPLE" })
					this.#list.push([wellFormed(p[0]), wellFormed(p[1])])
				}
			} else {
				const seen = new Map()
				for (const k of Object.keys(init)) seen.set(wellFormed(k), wellFormed(init[k]))
				this.#list = [...seen]
			}
			return
		}
		init = wellFormed(init)
		this.#list = parseForm(init[0] === "?" ? init.slice(1) : init)
	}
	#changed() {
		if (this.#url) this.#url(this.toString())
	}
	get size() { return this.#list.length }
	append(name, value) {
		this.#list.push([wellFormed(name), wellFormed(value)])
		this.#changed()
	}
	delete(name, value = undefined) {
		name = wellFormed(name)
		if (value !== undefined) value = wellFormed(value)
		this.#list = this.#list.filter((p) => p[0] !== name || (value !== undefined && p[1] !== value))
		this.#changed()
	}
	get(name) {
		name = wellFormed(name)
		const p = this.#list.find((p) => p[0] === name)
		return p ? p[1] : null
	}
	getAll(name) {
		name = wellFormed(name)
		return this.#list.filter((p) => p[0] === name).map((p) => p[1])
	}
	has(name, value = undefined) {
		name = wellFormed(name)
		if (value !== undefined) value = wellFormed(value)
		return this.#list.some((p) => p[0] === name && (value === undefined || p[1] === value))
	}
	set(name, value) {
		name = wellFormed(name)
		value = wellFormed(value)
		const first = this.#list.find((p) => p[0] === name)
		if (first) {
			first[1] = value
			this.#list = this.#list.filter((p) => p === first || p[0] !== name)
		} else {
			this.#list.push([name, value])
		}
		this.#changed()
	}
	sort() {
		this.#list.sort((a, b) => (a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0))
		this.#changed()
	}
	forEach(callback, thisArg = undefined) {
		if (typeof callback !== "function") throw new ERR_INVALID_ARG_TYPE("callback", "function", callback)
		for (const [k, v] of this) callback.call(thisArg, v, k, this)
	}
	*entries() { for (let i = 0; i < this.#list.length; i++) yield [this.#list[i][0], this.#list[i][1]] }
	*keys() { for (let i = 0; i < this.#list.length; i++) yield this.#list[i][0] }
	*values() { for (let i = 0; i < this.#list.length; i++) yield this.#list[i][1] }
	toString() { return this.#list.map(([k, v]) => encodeForm(k) + "=" + encodeForm(v)).join("&") }
	[inspectCustom](depth, options, inspect) {
		const items = this.#list.map(([k, v]) => inspect(k, options) + " => " + inspect(v, options))
		return "URLSearchParams {" + (items.length ? " " + items.join(", ") + " " : "") + "}"
	}
	get [Symbol.toStringTag]() { return "URLSearchParams" }
}
Object.defineProperty(URLSearchParams.prototype, Symbol.iterator, { value: URLSearchParams.prototype.entries, writable: true, configurable: true })

class URL {
	#p
	#params = null
	constructor(input, base = undefined) {
		if (arguments.length === 0) throw Object.assign(new TypeError('The "url" argument must be specified'), { code: "ERR_MISSING_ARGS" })
		input = String(input)
		if (base !== undefined) base = String(base)
		const p = parse(input, base ?? "", base !== undefined)
		if (!p) throw new ERR_INVALID_URL(input, base)
		this.#p = p
	}
	static canParse(input, base = undefined) {
		return !!parse(String(input), base === undefined ? "" : String(base), base !== undefined)
	}
	static parse(input, base = undefined) {
		try { return new URL(input, base) } catch { return null }
	}
	#set(name, v) {
		this.#p = setPart(this.#p[HREF], name, String(v))
		if (this.#params && name === "search") refresh(this.#params, this.#p[SEARCH].slice(1))
	}
	get href() { return this.#p[HREF] }
	set href(v) {
		const p = parse(String(v), "", false)
		if (!p) throw new ERR_INVALID_URL(String(v))
		this.#p = p
		if (this.#params) refresh(this.#params, p[SEARCH].slice(1))
	}
	get origin() { return this.#p[ORIGIN] }
	get protocol() { return this.#p[PROTOCOL] }
	set protocol(v) { this.#set("protocol", v) }
	get username() { return this.#p[USERNAME] }
	set username(v) { this.#set("username", v) }
	get password() { return this.#p[PASSWORD] }
	set password(v) { this.#set("password", v) }
	get host() { return this.#p[HOST] }
	set host(v) { this.#set("host", v) }
	get hostname() { return this.#p[HOSTNAME] }
	set hostname(v) { this.#set("hostname", v) }
	get port() { return this.#p[PORT] }
	set port(v) { this.#set("port", v) }
	get pathname() { return this.#p[PATHNAME] }
	set pathname(v) { this.#set("pathname", v) }
	get search() { return this.#p[SEARCH] }
	set search(v) { this.#set("search", v) }
	get hash() { return this.#p[HASH] }
	set hash(v) { this.#set("hash", v) }
	get searchParams() {
		if (!this.#params) {
			this.#params = new URLSearchParams(this.#p[SEARCH])
			attach(this.#params, (query) => { this.#p = setPart(this.#p[HREF], "search", query) })
		}
		return this.#params
	}
	toString() { return this.#p[HREF] }
	toJSON() { return this.#p[HREF] }
	[inspectCustom](depth, options, inspect) {
		if (depth < 0) return "[URL]"
		const o = {}
		for (const k of ["href", "origin", "protocol", "username", "password", "host", "hostname", "port", "pathname", "search", "searchParams", "hash"]) o[k] = this[k]
		return "URL " + inspect(o, options)
	}
	get [Symbol.toStringTag]() { return "URL" }
}
for (const C of [URL, URLSearchParams]) {
	for (const [k, d] of Object.entries(Object.getOwnPropertyDescriptors(C.prototype))) {
		if (k !== "constructor") Object.defineProperty(C.prototype, k, { ...d, enumerable: true })
	}
}

// ---- Node's url module ----

const isURL = (v) => v instanceof URL

function fileURLToPath(path, options = undefined) {
	const windows = options?.windows ?? isWindows
	if (typeof path === "string") path = new URL(path)
	else if (!isURL(path)) throw new ERR_INVALID_ARG_TYPE("path", ["string", "URL"], path)
	if (path.protocol !== "file:") throw new ERR_INVALID_URL_SCHEME("file")
	const name = path.pathname
	if (windows ? /%2f|%5c/i.test(name) : /%2f/i.test(name)) {
		throw new ERR_INVALID_FILE_URL_PATH("must not include encoded " + (windows ? "\\ or / characters" : "/ characters"))
	}
	if (!windows) {
		if (path.hostname !== "") throw new ERR_INVALID_FILE_URL_HOST(process.platform)
		return decodeURIComponent(name)
	}
	const p = decodeURIComponent(name.replaceAll("/", "\\"))
	if (path.hostname !== "") return "\\\\" + path.hostname + p
	if (!/^\\[a-z]:/i.test(p)) throw new ERR_INVALID_FILE_URL_PATH("must be absolute")
	return p.slice(1)
}

const pathChars = { "%": "%25", "\\": "%5C", "\n": "%0A", "\r": "%0D", "\t": "%09", "?": "%3F", "#": "%23" }

function pathToFileURL(file, options = undefined) {
	const windows = options?.windows ?? isWindows
	const path = windows ? require("path").win32 : require("path").posix
	let p = path.resolve(file)
	if (/[\\/]$/.test(file) && !p.endsWith(path.sep)) p += path.sep
	let host = ""
	if (windows) {
		const unc = /^\\\\([^\\]+)(\\.*)$/.exec(p)
		if (unc) [, host, p] = unc
		else p = "/" + p
		p = p.replaceAll("\\", "/")
	}
	return new URL("file://" + host + p.replace(/[%\\\n\r\t?#]/g, (c) => pathChars[c]))
}

function urlToHttpOptions(url) {
	const o = {
		__proto__: null, ...url, protocol: url.protocol,
		hostname: url.hostname && url.hostname[0] === "[" ? url.hostname.slice(1, -1) : url.hostname,
		hash: url.hash, search: url.search, pathname: url.pathname, path: (url.pathname || "") + (url.search || ""), href: url.href,
	}
	if (url.port !== "") o.port = Number(url.port)
	if (url.username || url.password) o.auth = decodeURIComponent(url.username) + ":" + decodeURIComponent(url.password)
	return o
}

const domainToASCII = native("domainToASCII"), domainToUnicode = native("domainToUnicode")

module.exports = {
	URL, URLSearchParams, isURL, fileURLToPath, pathToFileURL, urlToHttpOptions,
	fileURLToPathBuffer: (p, o) => require("buffer").Buffer.from(fileURLToPath(p, o)),
	domainToASCII: (d) => domainToASCII(String(d)),
	domainToUnicode: (d) => domainToUnicode(String(d)),
	toASCII: (d) => domainToASCII(String(d)),
	// url.format(new URL(...), { fragment, unicode, search, auth })
	formatURL(url, fragment, unicode, search, auth) {
		const u = new URL(url.href)
		if (!fragment) u.hash = ""
		if (!search) u.search = ""
		if (!auth) u.username = u.password = ""
		return unicode && u.hostname ? u.href.replace(u.hostname, domainToUnicode(u.hostname)) : u.href
	},
	unsafeProtocol: new Set(["javascript", "javascript:"]),
	hostlessProtocol: new Set(["javascript", "javascript:"]),
	slashedProtocol: new Set(["http", "http:", "https", "https:", "ftp", "ftp:", "gopher", "gopher:", "file", "file:", "ws", "ws:", "wss", "wss:"]),
}
