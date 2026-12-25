package jsvm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// What goja_nodejs gives plugins/jsvm, on this engine: CommonJS require() (relative paths, node_modules, .json,
// index.js, package.json "main") and process. std.go adds Node's built-in modules, Buffer and the web standard globals.

const nodeJS = `
(() => {
	const cache = Object.create(null)
	const makeRequire = (dir) => {
		const require = (spec) => load(dir, String(spec))
		require.resolve = (spec) => {
			const m = __resolveModule(dir, String(spec))
			if (!m) throw notFound(dir, spec)
			return m.path.startsWith("node:") ? String(spec) : m.path
		}
		return require
	}
	const notFound = (dir, spec) => String(spec).startsWith("node:")
		? Object.assign(new Error("No such built-in module: " + spec), { code: "ERR_UNKNOWN_BUILTIN_MODULE" })
		: Object.assign(new Error("Cannot find module '" + spec + "' from '" + dir + "'"), { code: "MODULE_NOT_FOUND" })
	const load = (dir, spec) => {
		const b = __builtin(spec)
		if (b) return b.exports
		const m = __resolveModule(dir, spec)
		if (!m) throw notFound(dir, spec)
		if (m.esm) return __requireESM(m.path)
		for (let c; (c = cache[m.path]); ) {
			if (c.loaded) return c.exports
			const again = __waitModule(m.path)
			if (again === false) return c.exports
			if (again === undefined && cache[m.path] === c) delete cache[m.path] // it threw: load it anew, as Node does
		}
		const mod = { id: m.path, filename: m.path, exports: {}, loaded: false }
		cache[m.path] = mod
		if (m.path.endsWith(".json")) {
			mod.exports = JSON.parse(m.source)
		} else if (m.path.endsWith(".wasm")) {
			__runModule(m.path, () => {
				mod.exports = __loadWasm(__moduleBytes(m.path), m.path, makeRequire(m.dir))
				mod.loaded = true
			})
		} else {
			__runModule(m.path, () => {
				const fn = __compileModule(m.path, "(function (exports, require, module, __filename, __dirname) {" + m.source + "\n})")
				fn.call(mod.exports, mod.exports, makeRequire(m.dir), mod, m.path, m.dir)
				mod.loaded = true
			})
		}
		mod.loaded = true
		return mod.exports
	}
	Object.defineProperty(globalThis, "require", { value: makeRequire(__hooks), writable: true, configurable: true })
	// import of a CommonJS module: the same instance require() returns
	Object.defineProperty(globalThis, "__requireAbs", { value: makeRequire("/"), configurable: true })
	Object.defineProperty(globalThis, "__makeRequire", { value: makeRequire, configurable: true })

	Object.defineProperty(globalThis, "process", { value: __process, writable: true, configurable: true })
	// import.meta.resolve in a module of the folder dir
	Object.defineProperty(globalThis, "__metaResolve", { configurable: true, value: (dir) => function resolve(spec) {
		spec = String(spec)
		if (/^[a-z][a-z0-9+.-]+:/i.test(spec)) return spec.startsWith("node:") ? spec : new URL(spec).href
		const { pathToFileURL } = load(dir, "node:url")
		if (/^\.{0,2}\//.test(spec)) return new URL(spec, pathToFileURL(dir + "/")).href
		const m = __resolveModule(dir, spec, true)
		if (!m) throw notFound(dir, spec)
		return m.path.startsWith("node:") ? m.path : pathToFileURL(m.path).href
	} })
})();
`

type resolvedModule struct {
	Path   string `json:"path"`
	Dir    string `json:"dir"`
	Source string `json:"source"`
	ESM    bool   `json:"esm"`
}

// bindNode installs require, process, Node's built-in modules and the web standard globals. load reads a module file by its path (disk by default, or an
// extension's js.Moduler source); root is __hooks.
func bindNode(vm *VM, root string, load func(string) ([]byte, error)) error {
	vm.mods = &moduleState{root: root, load: load, base: map[string]string{}, loading: map[string]*loading{}}
	vm.installLoading()
	vm.setHidden("__resolveModule", vm.nativeValue(func(c *call) (any, error) {
		dir, spec := c.str(0), c.str(1)
		if c.truthy(2) { // as an import, the path only
			if found, _, ok := vm.mods.resolve(dir, spec, true); ok {
				return &resolvedModule{Path: found}, nil
			}
			return nil, nil
		}
		found, src, ok := vm.mods.resolve(dir, spec, false)
		if !ok {
			return nil, nil
		}
		if strings.HasPrefix(found, "node:") {
			return &resolvedModule{Path: found}, nil
		}
		if vm.mods.isESM(found) {
			return &resolvedModule{Path: found, Dir: filepath.Dir(found), ESM: true}, nil
		}
		if filepath.Ext(found) == ".wasm" { // __moduleBytes reads it
			return &resolvedModule{Path: found, Dir: filepath.Dir(found)}, nil
		}
		code := string(src)
		if isTS(found) {
			var err error
			if code, err = vm.transpile(code, found, tsCommonJS, 0); err != nil {
				return nil, err
			}
		}
		return &resolvedModule{Path: found, Dir: filepath.Dir(found), Source: code}, nil
	}, false))

	vm.setHidden("__moduleBytes", vm.nativeValue(func(c *call) (any, error) {
		b, ok := vm.mods.read(c.str(0))
		if !ok {
			return nil, fmt.Errorf("Cannot read module '%s'", c.str(0))
		}
		return vm.newArrayBuffer(b), nil
	}, false))

	// require() of an ES module: its namespace, when it finishes loading synchronously (no top-level await)
	vm.setHidden("__requireESM", vm.nativeValue(func(c *call) (any, error) {
		p := c.str(0)
		q, _ := json.Marshal(p)
		code := "import(" + string(q) + ")"
		cc, cf := C.CString(code), C.CString("<require>")
		defer C.free(cc)
		defer C.free(cf)
		r := C.avm_eval(vm.ctx, cc, uint64(len(code)), cf)
		if C.avm_is_exception(r) != 0 {
			return nil, vm.exception()
		}
		defer vm.free_(r)
		vm.runJobs()
		switch C.avm_promise_state(vm.ctx, r) {
		case C.JS_PROMISE_FULFILLED:
			return C.avm_promise_result(vm.ctx, r), nil
		case C.JS_PROMISE_REJECTED:
			C.JS_Throw(vm.ctx, C.avm_promise_result(vm.ctx, r))
			return nil, vm.exception()
		}
		return nil, fmt.Errorf("require() of ES module %s, which uses top-level await: use await import()", p)
	}, false))

	vm.setHidden("__compileModule", vm.nativeValue(func(c *call) (any, error) {
		file, src := c.str(0), c.str(1)
		cs := C.CString(src)
		cf := C.CString(file)
		defer C.free(cs)
		defer C.free(cf)
		r := C.avm_eval(vm.ctx, cs, uint64(len(src)), cf)
		if C.avm_is_exception(r) != 0 {
			return nil, vm.exception()
		}
		return r, nil
	}, false))

	env := map[string]any{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	if vm.process != "" {
		env = map[string]any{}
	}
	argv := make([]any, len(os.Args))
	for i, a := range os.Args {
		argv[i] = a
	}
	proc, err := vm.jsPlain(map[string]any{"env": env, "argv": argv, "platform": nodePlatform(), "arch": nodeArch(),
		"title": "pocketone", "version": "v" + nodeVersion, "versions": map[string]any{"node": nodeVersion},
		"release": map[string]any{"name": "node"}, "execArgv": []any{}, "execPath": ""})
	if err != nil {
		return err
	}
	vm.setHidden("__process", proc)
	if vm.process != "" { // a worker's env and argv are copies of its app's
		if err := vm.evalHere("Object.assign(__process, "+vm.process+")", "<worker>"); err != nil {
			return err
		}
	}
	if err := vm.evalHere(nodeJS, "<node>"); err != nil {
		return err
	}
	return vm.bindStd()
}

// jsPlain converts plain Go data (maps, slices, primitives) into plain JS values through JSON.
func (vm *VM) jsPlain(v any) (JSValue, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return C.avm_undefined(), err
	}
	cs := C.CString(string(b))
	defer C.free(cs)
	r := vm.parseJSONC(cs, uint64(len(b)), cGoFile)
	if C.avm_is_exception(r) != 0 {
		return C.avm_undefined(), vm.exception()
	}
	return r, nil
}
