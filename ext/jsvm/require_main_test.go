package jsvm

import "testing"

// A package whose "exports" names only an ES module, with a CommonJS "main" beside it (pocketbase-js-sdk-jsvm, used
// by the PocketPages 0.x js-sdk and auth plugins): require() gets the CommonJS build, as PocketBase's goja require()
// did, so bundled `new (__toESM(require(pkg)).default)()` still constructs the class. import still gets the ES build.
func TestRequirePrefersCommonJSMainOverESMOnlyExports(t *testing.T) {
	_, h, err := esmAppWith(t, map[string]string{
		"pb_hooks/node_modules/sdk/package.json": `{"name": "sdk", "main": "./dist/sdk.cjs.js",
			"exports": {".": "./dist/sdk.es.mjs", "./cjs": "./dist/sdk.cjs.js"}}`,
		"pb_hooks/node_modules/sdk/dist/sdk.cjs.js": `"use strict"; class Client { kind() { return "cjs" } }; module.exports = Client`,
		"pb_hooks/node_modules/sdk/dist/sdk.es.mjs": `export default class Client { kind() { return "esm" } }; export const extra = 1`,
		// what tsdown/esbuild emit for `import PocketBase from "sdk"` in a CommonJS bundle
		"pb_hooks/node_modules/plugin/index.js": `
			var __toESM = (mod) => (mod && mod.__esModule ? mod : { default: mod })
			const sdk = __toESM(require("sdk"))
			module.exports = () => new sdk.default().kind()
		`,
		"pb_hooks/main.pb.js": `
			routerAdd("GET", "/req", (e) => e.json(200, { kind: require("plugin")(), type: typeof require("sdk") }))
		`,
		"pb_hooks/esm.pb.mjs": `
			import Client from "sdk"
			routerAdd("GET", "/imp", (e) => e.json(200, { kind: new Client().kind() }))
		`,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var r struct{ Kind, Type string }
	if code := getJSON(t, h, "/req", &r); code != 200 || r.Kind != "cjs" || r.Type != "function" {
		t.Fatalf("require: %d %+v", code, r)
	}
	var i struct{ Kind string }
	if code := getJSON(t, h, "/imp", &i); code != 200 || i.Kind != "esm" {
		t.Fatalf("import: %d %+v", code, i)
	}
}
