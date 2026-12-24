// Rebuilds node_modules.zip and cases.golden: node pack.cjs, in a folder holding this file, cases.cjs and package.json.
// The zip holds only the files the cases load, with each package's package.json and licence.
const fs = require("fs"), path = require("path"), { execFileSync } = require("child_process")
process.chdir(__dirname)
execFileSync("npm", ["install", "--ignore-scripts", "--no-audit", "--no-fund"], { stdio: "inherit" })
const lines = []
globalThis.__print = (s) => lines.push(s)
require("./cases.cjs")
fs.writeFileSync("cases.golden", lines.join("\n") + "\n")
const files = new Set()
for (const f of Object.keys(require.cache)) {
	const rel = path.relative(__dirname, f)
	if (!rel.startsWith("node_modules")) continue
	files.add(rel)
	// what an ES module imports isn't in require.cache: take the code beside it
	const pkg = path.join(rel.match(/^.*node_modules\/(@[^/]+\/)?[^/]+/)[0], "package.json")
	if (JSON.parse(fs.readFileSync(pkg)).type === "module") {
		const dir = path.dirname(rel)
		for (const n of fs.readdirSync(dir, { recursive: true })) if (/^[\w/-]+\.js$/.test(n)) files.add(path.join(dir, n))
	}
	for (let d = path.dirname(rel); path.basename(d) !== "node_modules"; d = path.dirname(d)) {
		for (const n of fs.readdirSync(d)) if (n === "package.json" || /^licen[cs]e/i.test(n)) files.add(path.join(d, n))
	}
}
fs.rmSync("node_modules.zip", { force: true })
execFileSync("zip", ["-q", "-X", "node_modules.zip", ...[...files].sort()])
fs.rmSync("node_modules", { recursive: true })
