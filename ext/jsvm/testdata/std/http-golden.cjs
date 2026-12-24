// Rebuilds http.golden: node http-golden.cjs. The Go test has the same server (httpAPI in std_test.go).
const http = require("http"), lines = []
globalThis.__print = (s) => lines.push(s)
const server = http.createServer((req, res) => {
	const parts = []
	req.on("data", (d) => parts.push(d)).on("end", () => {
		switch (req.url) {
		case "/redirect": return res.writeHead(302, { location: "/echo" }).end()
		case "/empty": return res.writeHead(204).end()
		case "/hang": return
		case "/slow": {
			let n = 0
			const next = () => (n++ < 5 ? (res.write("x".repeat(1000)), setTimeout(next, 5)) : res.end())
			return next()
		}
		}
		const h = req.headers
		res.setHeader("content-type", "application/json")
		res.setHeader("set-cookie", ["a=1", "b=2"])
		res.setHeader("x-joined", ["1", "2"])
		res.end(JSON.stringify({ method: req.method, url: req.url, body: Buffer.concat(parts).toString(), type: h["content-type"] ?? "", length: h["content-length"] ?? "", a: h["x-a"] ?? "", b: h["x-b"] ?? "", auth: h.authorization ?? "" }))
	})
}).listen(0, "127.0.0.1", async () => {
	globalThis.__api = "http://127.0.0.1:" + server.address().port
	require("./http.cjs")
	await globalThis.__finished
	server.close()
	server.closeAllConnections()
	require("fs").writeFileSync(__dirname + "/http.golden", lines.join("\n") + "\n")
})
