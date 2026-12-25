"use strict"

// What import and require() of a .wasm file give. bytes is the file, filename its path, require the require() of its
// folder.
//
// A WASI program (it has a _start) gives run and runJSON, which run it with an input and return what it prints, and
// module, the compiled WebAssembly.Module. Any other file gives what it exports, as in Node, with its own imports
// loaded as modules; wasm-pack's packages are made this way.

const { WebAssembly } = require("internal/wasm")
const { WASI } = require("wasi")

const isWASI = (name) => name === "wasi_snapshot_preview1" || name === "wasi_unstable"

module.exports = (bytes, filename, load) => {
	const module = new WebAssembly.Module(bytes)
	const imports = [...new Set(WebAssembly.Module.imports(module).map((i) => i.module))]
	if (imports.some(isWASI) && WebAssembly.Module.exports(module).some((e) => e.name === "_start")) return program(module, filename)
	const given = {}
	let wasi
	for (const name of imports) {
		if (isWASI(name)) {
			wasi ??= new WASI({ version: "preview1" })
			given[name] = wasi.wasiImport
		} else given[name] = load(name)
	}
	const instance = new WebAssembly.Instance(module, given)
	if (wasi) wasi.initialize(instance)
	return instance.exports
}

function program(module, filename) {
	const name = filename.replace(/^.*[\\/]/, "").replace(/(\.pb)?\.wasm$/, "")
	const run = (input, fn = "run") => {
		const { status, stdout, stderr } = WASI.run(module, { args: [name, String(fn)], input, encoding: "utf8" })
		if (status !== 0) throw Object.assign(new Error(`${name}: ${stderr.trim() || "exited with status " + status}`), { status, stdout, stderr })
		return stdout
	}
	const runJSON = (input, fn) => JSON.parse(run(JSON.stringify(input), fn))
	return { run, runJSON, module }
}
