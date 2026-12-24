// Rebuilds node_modules.zip and cases.golden: node pack.cjs, in a folder holding this file, cases.cjs and package.json.
// The zip holds only the files the cases load, with each package's package.json and licence, and SQLite's browser
// build, which a test in webfs_test.go runs.
const fs = require("fs"), path = require("path"), { execFileSync } = require("child_process")
process.chdir(__dirname)
execFileSync("npm", ["install", "--ignore-scripts", "--no-audit", "--no-fund"], { stdio: "inherit" })
const lines = [], loaded = new Set()
require("module").registerHooks({ load(url, context, next) { if (url.startsWith("file:")) loaded.add(require("url").fileURLToPath(url)); return next(url, context) } })
// data files the packages read
const { readFileSync } = fs
fs.readFileSync = (f, ...args) => { loaded.add(f instanceof URL ? require("url").fileURLToPath(f) : path.resolve(f)); return readFileSync(f, ...args) }
globalThis.__print = (s) => lines.push(s)
const server = require("http").createServer(require("./api.cjs"))
server.listen(0, "127.0.0.1", async () => {
	globalThis.__api = "http://127.0.0.1:" + server.address().port
	require("./cases.cjs")
	await globalThis.__finished
	server.close()
	server.closeAllConnections()
	fs.writeFileSync("cases.golden", lines.join("\n") + "\n")
	pack()
})
function pack() {
	const files = new Set()
	const sqlite = path.join(__dirname, "node_modules/@sqlite.org/sqlite-wasm/dist")
	for (const f of fs.readdirSync(sqlite)) if (/^(index|sqlite3-(bundler|worker1-promiser)).*\.mjs$|\.wasm$/.test(f)) loaded.add(path.join(sqlite, f))
	for (const f of loaded) {
		const rel = path.relative(__dirname, f)
		if (!rel.startsWith("node_modules")) continue
		files.add(rel)
		for (let d = path.dirname(rel); path.basename(d) !== "node_modules"; d = path.dirname(d)) {
			for (const n of fs.readdirSync(d)) if (n === "package.json" || /^licen[cs]e/i.test(n)) files.add(path.join(d, n))
		}
	}
	fs.rmSync("node_modules.zip", { force: true })
	execFileSync("zip", ["-q", "-X", "node_modules.zip", ...[...files].sort()])
	fs.rmSync("node_modules", { recursive: true })
}
