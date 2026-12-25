package jsvm

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// What goja_nodejs gives plugins/jsvm, on this engine: CommonJS require() (relative paths, node_modules, .json,
// index.js, package.json "main"), its built-in modules (nodemods.go), process.env/argv/platform, and Buffer.

const nodeJS = `
(() => {
	const cache = Object.create(null)
	const makeRequire = (dir) => function require(spec) {
		const m = __resolveModule(dir, String(spec))
		if (!m) throw new Error("Cannot find module '" + spec + "' from '" + dir + "'")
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

	const encodings = new Set(["utf8", "utf-8", "ascii", "base64", "base64url", "hex", "latin1", "binary"])
	class Buffer extends Uint8Array {
		static from(v, enc) {
			if (typeof v === "string") return Buffer.__wrap(__bufDecode(v, String(enc || "utf8")))
			if (v instanceof ArrayBuffer) return new Buffer(v)
			return Buffer.__wrap(Array.from(v))
		}
		static alloc(n, fill, enc) {
			const b = new Buffer(n)
			if (typeof fill !== "string") return fill === undefined ? b : b.fill(fill)
			const from = Buffer.from(fill, enc)
			if (from.length > 0) for (let i = 0; i < n; i++) b[i] = from[i % from.length]
			return b
		}
		static isBuffer(v) { return v instanceof Buffer }
		static byteLength(s, enc) { return __bufDecode(String(s), enc || "utf8").length }
		static concat(list, total) {
			const out = new Buffer(total === undefined ? list.reduce((a, b) => a + b.length, 0) : total)
			let o = 0
			for (const b of list) {
				if (o >= out.length) break
				out.set(b.length > out.length - o ? b.subarray(0, out.length - o) : b, o)
				o += b.length
			}
			return out
		}
		static __wrap(bytes) { const b = new Buffer(bytes.length); for (let i = 0; i < bytes.length; i++) b[i] = bytes[i]; return b }
		toString(enc, start, end) {
			if (enc !== undefined && !encodings.has(String(enc).toLowerCase())) {
				throw Object.assign(new TypeError("Unknown encoding: " + enc), { code: "ERR_UNKNOWN_ENCODING" })
			}
			const from = Math.max(Math.trunc(start) || 0, 0)
			const to = end === undefined ? this.length : Math.max(Math.trunc(end) || 0, 0)
			return __bufEncode(Array.from(from > 0 || to < this.length ? this.subarray(from, Math.max(from, to)) : this), String(enc || "utf8"))
		}
		toJSON() { return { type: "Buffer", data: Array.from(this) } }
	}
	__bufferMethods(Buffer)
	Object.defineProperty(globalThis, "Buffer", { value: Buffer, writable: true, configurable: true })
	Object.defineProperty(globalThis, "process", { value: __process, writable: true, configurable: true })
})();
`

type resolvedModule struct {
	Path   string `json:"path"`
	Dir    string `json:"dir"`
	Source string `json:"source"`
	ESM    bool   `json:"esm"`
}

// bindNode installs require, process and Buffer. load reads a module file by its path (disk by default, or an
// extension's js.Moduler source); root is __hooks.
func bindNode(vm *VM, root string, load func(string) ([]byte, error)) error {
	vm.mods = &moduleState{root: root, load: load, base: map[string]string{}, loading: map[string]*loading{}}
	vm.installLoading()
	vm.setHidden("__resolveModule", vm.nativeValue(func(c *call) (any, error) {
		dir, spec := c.str(0), c.str(1)
		found, src, ok := vm.mods.resolve(dir, spec, false)
		if !ok {
			return nil, nil
		}
		if vm.mods.isESM(found) {
			return &resolvedModule{Path: found, Dir: filepath.Dir(found), ESM: true}, nil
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

	vm.setHidden("__bufDecode", vm.nativeValue(func(c *call) (any, error) {
		s, enc := c.str(0), strings.ToLower(c.str(1))
		var b []byte
		switch enc {
		case "base64", "base64url":
			b = decodeBase64(s)
		case "hex":
			b, _ = hex.DecodeString(s) // up to the first byte that isn't hex, as Node does
		case "latin1", "binary":
			for _, r := range s {
				b = append(b, byte(r))
			}
		default:
			b = []byte(s)
		}
		out := make([]any, len(b))
		for i, x := range b {
			out[i] = int64(x)
		}
		return vm.jsArray(out)
	}, false))

	vm.setHidden("__bufEncode", vm.nativeValue(func(c *call) (any, error) {
		v, err := c.into(0, nil)
		if err != nil {
			return nil, err
		}
		items, _ := v.Interface().([]any)
		b := make([]byte, len(items))
		for i, x := range items {
			switch n := x.(type) {
			case int64:
				b[i] = byte(n)
			case float64:
				b[i] = byte(n)
			}
		}
		switch strings.ToLower(c.str(1)) {
		case "base64":
			return base64.StdEncoding.EncodeToString(b), nil
		case "base64url":
			return base64.RawURLEncoding.EncodeToString(b), nil
		case "hex":
			return hex.EncodeToString(b), nil
		case "latin1", "binary":
			r := make([]rune, len(b))
			for i, x := range b {
				r[i] = rune(x)
			}
			return string(r), nil
		}
		return string(b), nil
	}, false))

	env := map[string]any{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	argv := make([]any, len(os.Args))
	for i, a := range os.Args {
		argv[i] = a
	}
	proc, err := vm.jsPlain(map[string]any{"env": env, "argv": argv, "platform": runtime.GOOS})
	if err != nil {
		return err
	}
	vm.setHidden("__process", proc)
	buf, err := vm.evalValue(bufferJS, "<buffer>")
	if err != nil {
		return err
	}
	vm.setHidden("__bufferMethods", buf)
	return vm.evalHere(nodeJS, "<node>")
}

// decodeBase64 reads base64 as Node does: either alphabet, with or without padding, line breaks skipped, up to the
// first character that isn't base64.
func decodeBase64(s string) []byte {
	clean := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '+', c == '/':
			clean = append(clean, c)
		case c == '-':
			clean = append(clean, '+')
		case c == '_':
			clean = append(clean, '/')
		case c == ' ', c == '\n', c == '\r', c == '\t':
		default:
			i = len(s)
		}
	}
	if len(clean)%4 == 1 {
		clean = clean[:len(clean)-1] // 6 bits don't make a byte
	}
	b, _ := base64.RawStdEncoding.DecodeString(string(clean))
	return b
}

// evalValue is evalHere returning the script's value, which the caller owns.
func (vm *VM) evalValue(code, file string) (JSValue, error) {
	cc, cf := C.CString(code), C.CString(file)
	defer C.free(cc)
	defer C.free(cf)
	r := C.avm_eval(vm.ctx, cc, uint64(len(code)), cf)
	if C.avm_is_exception(r) != 0 {
		return C.avm_undefined(), vm.exception()
	}
	return r, nil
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

func (vm *VM) jsArray(items []any) (JSValue, error) { return vm.jsPlain(items) }

var _ = errors.New
var _ fs.FS
