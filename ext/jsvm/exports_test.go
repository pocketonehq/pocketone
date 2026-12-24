package jsvm

import (
	"strings"
	"testing"
)

// "exports" subpaths, patterns and conditions in the order they're written, "imports", and a package importing itself.
func TestPackageExports(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"node_modules/lib/package.json": `{"name": "lib", "version": "1.2.3", "main": "./main.cjs", "exports": {
			".": {"import": "./esm/index.mjs", "require": "./cjs/index.cjs"},
			"./sub": {"browser": "./no.js", "node": {"import": "./esm/sub.mjs", "require": "./cjs/sub.cjs"}, "default": "./no.js"},
			"./features/*": "./src/features/*.cjs", "./features/special/*": "./src/special/*.cjs", "./features/private/*": null,
			"./order": {"default": "./src/first.cjs", "require": "./src/second.cjs"},
			"./list": [{"browser": "./no.js"}, "./src/first.cjs"],
			"./outside": "./../../secret.js", "./package.json": "./package.json"},
			"imports": {"#dep": "other", "#inner/*": "./src/*.cjs", "#cond": {"import": "./esm/sub.mjs", "require": "./cjs/sub.cjs"}, "#out": "./../../secret.js"}}`,
		"node_modules/lib/esm/index.mjs":        `export { default as sub } from "lib/sub"; import cond from "#cond"; export { cond }; export const kind = "esm"`,
		"node_modules/lib/cjs/index.cjs":        `exports.kind = "cjs"; exports.sub = require("lib/sub"); exports.dep = require("#dep"); exports.inner = require("#inner/first"); try { require("#out") } catch (e) { exports.out = e.code }`,
		"node_modules/lib/esm/sub.mjs":          `export default "esm sub"`,
		"node_modules/lib/cjs/sub.cjs":          `module.exports = "cjs sub"`,
		"node_modules/lib/src/first.cjs":        `module.exports = "first"`,
		"node_modules/lib/src/second.cjs":       `module.exports = "second"`,
		"node_modules/lib/src/features/a.cjs":   `module.exports = "feature a"`,
		"node_modules/lib/src/features/b/c.cjs": `module.exports = "feature b/c"`,
		"node_modules/lib/src/special/x.cjs":    `module.exports = "special x"`,
		"node_modules/lib/unlisted.js":          `module.exports = "unlisted"`,
		"node_modules/secret.js":                `module.exports = "secret"`,
		"node_modules/other/index.js":           `module.exports = "other"`,
		"node_modules/@s/p/package.json":        `{"name": "@s/p", "exports": {".": "./i.js", "./deep/x": "./d.js"}}`,
		"node_modules/@s/p/i.js":                `module.exports = "scoped"`,
		"node_modules/@s/p/d.js":                `module.exports = "scoped deep"`,
		"node_modules/one/package.json":         `{"exports": "./only.js"}`,
		"node_modules/one/only.js":              `module.exports = "one"`,
		"import.mjs":                            `import * as lib from "lib"; import sub from "lib/sub"; export default [lib.kind, lib.sub, lib.cond, sub].join()`,
	})
	vm, lines := nodeVM(t, dir)
	runFinished(t, vm, `
		const l = require("lib")
		__print([l.kind, l.sub, l.dep, l.inner, l.out].join())
		__print([require("lib/sub"), require("lib/features/a"), require("lib/features/b/c"), require("lib/features/special/x"), require("lib/order"), require("lib/list")].join())
		__print([require("lib/package.json").version, require("lib/unlisted"), require("lib/unlisted.js"), require("@s/p"), require("@s/p/deep/x"), require("one")].join())
		for (const s of ["lib/outside", "lib/nope", "#dep", "one/nope"]) { try { __print("found " + require(s)) } catch (e) { __print(e.code) } }
		globalThis.__finished = import("./import.mjs").then((m) => __print(m.default))`)
	want := `cjs,cjs sub,other,first,MODULE_NOT_FOUND
cjs sub,feature a,feature b/c,special x,first,first
1.2.3,unlisted,unlisted,scoped,scoped deep,one
MODULE_NOT_FOUND
MODULE_NOT_FOUND
MODULE_NOT_FOUND
MODULE_NOT_FOUND
esm,esm sub,esm sub,esm sub`
	if got := strings.Join(*lines, "\n"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestImportMetaResolve(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"node_modules/p/package.json": `{"exports": {".": {"import": "./i.mjs", "default": "./c.js"}, "./data": "./d a.json"}}`,
		"node_modules/p/i.mjs":        ``, "node_modules/p/d a.json": `{}`,
		"lib/m.mjs": `const r = import.meta.resolve
			const root = r("../").slice(0, -1)
			__print([r("p"), r("p/data"), r("./not there.js"), r("../x.js")].map((s) => s.replace(root, "")).join(" "))
			__print([r("fs"), r("node:path"), r("https://example.com/a")].join(" "))
			try { r("missing") } catch (e) { __print(e.code) }`,
	})
	vm, lines := nodeVM(t, dir)
	runFinished(t, vm, `globalThis.__finished = import("./lib/m.mjs")`)
	if got := strings.Join(*lines, "|"); got != "/node_modules/p/i.mjs /node_modules/p/d%20a.json /lib/not%20there.js /x.js|node:fs node:path https://example.com/a|MODULE_NOT_FOUND" {
		t.Error(got)
	}
}
