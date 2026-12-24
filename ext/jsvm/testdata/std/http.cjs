// Node's http client against the server in testdata/npm/api.cjs's style: the output is checked against Node's own.
"use strict"
const out = globalThis.__print ?? ((s) => console.log(s))
const util = require("util"), http = require("node:http"), https = require("https"), { once } = require("events"), { Readable } = require("stream"), { text } = require("stream/consumers")
const show = (v) => (typeof v === "string" ? JSON.stringify(v) : util.inspect(v, { depth: 5, breakLength: Infinity, compact: 10, sorted: true }))
const cases = []
const t = (name, f) => cases.push([name, f])
const base = () => globalThis.__api
const failed = (f) => { try { f(); return "ok" } catch (e) { return e.name + " " + e.code + " " + e.message } }
const answer = (req) => new Promise((resolve, reject) => req.on("response", async (res) => resolve([res.statusCode, JSON.parse(await text(res))])).on("error", reject))

t("get", () => new Promise((r) => http.get(base() + "/echo?a=1", { headers: { "X-A": "é", "x-b": ["1", "2"] } }, async (res) => {
	const closed = Promise.all([once(res, "close"), once(res.req, "close")])
	const body = JSON.parse(await text(res))
	await closed
	r([res instanceof http.IncomingMessage, res.statusCode, res.statusMessage, res.httpVersion, res.headers["set-cookie"], res.headers["x-joined"], res.headersDistinct["x-joined"], res.headers["content-type"], res.complete, body])
})))
t("post whole", () => { const req = http.request(base() + "/echo", { method: "post", headers: { "content-type": "text/plain" } }); req.end("héllo"); return answer(req) })
t("post pieces", () => { const req = http.request(new URL(base() + "/echo"), { method: "POST" }); req.write("one "); req.write(Buffer.from("two ")); req.end("three"); return answer(req) })
t("post length", () => { const req = http.request(base() + "/echo", { method: "PUT", headers: { "Content-Length": 6 } }); req.write("abc"); req.end("def"); return answer(req) })
t("pipe", () => { const req = http.request(base() + "/echo", { method: "POST" }); Readable.from(["a", "b", "c"]).pipe(req); return answer(req) })
t("options", () => { const u = new URL(base()); const req = http.request({ hostname: u.hostname, port: u.port, path: "/echo", auth: "ben:pw" }); req.end(); return answer(req) })
t("headers", () => { const req = http.request(base() + "/echo", { headers: { A: 1 } }); req.setHeader("B-b", ["x", "y"]); req.appendHeader("a", "2"); const r = [req.getHeader("a"), req.getHeaderNames().sort(), req.getRawHeaderNames().sort(), req.hasHeader("B-B"), req.headersSent, req.method, req.path, req.protocol, req.host]; req.removeHeader("a"); r.push(req.getHeader("a"), failed(() => req.setHeader("a b", 1)), failed(() => req.setHeader("a", "\n")), failed(() => req.setHeader("a"))); req.on("error", () => {}); req.destroy(); return r })
t("not followed", () => new Promise((r) => http.get(base() + "/redirect", (res) => { res.resume(); r([res.statusCode, res.headers.location]) })))
t("no content", () => new Promise((r) => http.get(base() + "/empty", async (res) => r([res.statusCode, await text(res)]))))
t("head", () => new Promise((r) => http.request(base() + "/echo", { method: "HEAD" }, async (res) => r([res.statusCode, await text(res)])).end()))
t("streamed", () => new Promise((r) => http.get(base() + "/slow", async (res) => { let n = 0; for await (const c of res) n += c.length; r([n, res.complete]) })))
t("destroy", async () => { const events = []; const req = http.get(base() + "/hang"); for (const n of ["error", "close", "abort"]) req.on(n, (e) => events.push([n, e?.code, e?.message])); await new Promise((r) => setTimeout(r, 20)); req.destroy(); await once(req, "close"); return events })
t("destroy with an error", async () => { const req = http.get(base() + "/hang"); req.destroy(new Error("mine")); const [e] = await once(req, "error"); return e.message })
t("abort in the body", () => new Promise((r) => { const events = []; const req = http.get(base() + "/slow", (res) => { res.on("aborted", () => events.push("aborted")).on("error", (e) => events.push(e.code)).on("close", () => { events.push("close"); r([events, res.complete]) }); res.once("data", () => req.destroy()) }) }))
t("signal", async () => { const ac = new AbortController(); const req = http.get(base() + "/hang", { signal: ac.signal }); setTimeout(() => ac.abort(), 10); const [e] = await once(req, "error"); return [e.name, e.code] })
t("timeout", async () => { const req = http.get(base() + "/hang", { timeout: 20 }); await once(req, "timeout"); req.on("error", () => {}); req.destroy(); return req.destroyed })
t("refused", async () => { const [e] = await once(http.get("http://127.0.0.1:1/"), "error"); return e.code })
t("bad", () => [failed(() => http.get("https://a.b/")), failed(() => https.get("http://a.b/")), failed(() => http.get({ path: "/a b" })), failed(() => http.request({ method: "A B" })), failed(() => http.get({ host: 5 })).slice(0, 30)])
t("agents", () => [http.globalAgent.protocol, https.globalAgent.defaultPort, new https.Agent({ keepAlive: true }).keepAlive, new http.Agent({ maxSockets: 3 }).maxSockets, http.STATUS_CODES[404], http.METHODS.length > 30])

globalThis.__finished = (async () => {
	for (const [name, f] of cases) {
		let r
		try { r = show(await f()) } catch (e) { r = "throws " + e.name + " " + (e.code ?? "") + " " + e.message }
		out(name + ": " + r)
	}
})()
