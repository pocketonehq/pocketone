// The server the npm cases talk to, for pack.cjs; the Go test has the same one (npmAPI in std_test.go).
module.exports = (req, res) => {
	const parts = []
	req.on("data", (d) => parts.push(d)).on("end", async () => {
		const body = Buffer.concat(parts).toString()
		if (req.url === "/v1/chat/completions" && JSON.parse(body).stream) {
			res.setHeader("content-type", "text/event-stream")
			for (const word of ["Hel", "lo ", "wörld"]) {
				res.write("data: " + JSON.stringify({ choices: [{ index: 0, delta: { content: word } }] }) + "\n\n")
				await new Promise((r) => setTimeout(r, 5))
			}
			return res.end("data: [DONE]\n\n")
		}
		if (req.url === "/v1/models") {
			res.statusCode = 401
			res.setHeader("content-type", "application/json")
			return res.end('{"error":{"message":"bad key","type":"auth","code":"nope"}}')
		}
		res.setHeader("content-type", "application/json")
		res.setHeader("x-type", (req.headers["content-type"] ?? "").replace(/boundary=.*/, "boundary=..."))
		res.end(JSON.stringify({ method: req.method, url: req.url, body: body.replace(/-{4,}[\w-]+/g, "--...") }))
	})
}
