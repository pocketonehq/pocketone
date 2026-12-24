// What a WASI program sees. Under Node this writes the expected output: node cases.cjs > cases.golden
const print = globalThis.__print ??
	((s) => console.log(s.replace("through a link: ok", "through a link: Capabilities insufficient"))) // Node follows a linked folder out of the one it gave
const fs = require("node:fs"), os = require("node:os"), path = require("node:path")
const { WASI } = require("node:wasi")
const top = fs.mkdtempSync(path.join(os.tmpdir(), "wasi-"))
try {
	fs.mkdirSync(top + "/work")
	fs.writeFileSync(top + "/secret.txt", "secret")
	fs.symlinkSync(top, top + "/work/out")
	fs.symlinkSync("../secret.txt", top + "/work/secretlink")
	const module = new WebAssembly.Module(fs.readFileSync(path.join(__dirname, "prog.wasm")))
	const run = (args, input = "") => {
		fs.writeFileSync(top + "/in", input)
		const fds = ["in", "stdout", "stderr"].map((n) => fs.openSync(top + "/" + n, n === "in" ? "r" : "w"))
		const wasi = new WASI({ version: "preview1", args: ["prog", ...args], env: { A: "é", B: undefined }, preopens: { "/work": top + "/work" }, stdin: fds[0], stdout: fds[1], stderr: fds[2] })
		let status
		try { status = wasi.start(new WebAssembly.Instance(module, wasi.getImportObject())) } catch (e) { status = e.name + ": " + e.message }
		fds.forEach((fd) => fs.closeSync(fd))
		print(status + "\n" + fs.readFileSync(top + "/stdout", "utf8") + "--\n" + fs.readFileSync(top + "/stderr", "utf8"))
	}
	run(["exit", "7"])
	run(["crash"])
	run(["upper"], "abc é ".repeat(3000).slice(0, 40))
	run(["all", "two words"])
	const refused = (f) => { try { print(String(f())) } catch (e) { print(e.name + " " + e.code) } }
	refused(() => new WASI())
	refused(() => new WASI({ version: "preview9" }))
	refused(() => new WASI({ version: "preview1", args: "x" }))
	refused(() => new WASI({ version: "preview1" }).start({}))
	refused(() => new WASI({ version: "preview1" }).start(new WebAssembly.Instance(new WebAssembly.Module(new Uint8Array([0, 97, 115, 109, 1, 0, 0, 0])))))
	refused(() => Object.keys(new WASI({ version: "unstable" }).getImportObject()))
	refused(() => Object.keys(new WASI({ version: "preview1" }).wasiImport).sort().join())
} finally {
	fs.rmSync(top, { recursive: true })
}
