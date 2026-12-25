package jsvm

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"crypto/subtle"
	"embed"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"os"
	"os/user"
	"path"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Web standard globals (URL, TextEncoder, ...) and Node's built-in modules (fs, path, ...).
//
// Their JS is in std/, one file per module, compiled when first used: a global is an accessor that loads its module
// and replaces itself, and require("fs") or import from "node:fs" loads std/fs.js. The parts that need Go (bytes,
// files, hashes, URL parsing) are native functions std files get from native(name).

//go:embed std
var stdFS embed.FS

// stdStubs are Node modules that load but don't work: their members, by module. A package that imports one it never
// uses still loads; calling a member throws.
var stdStubs = func() map[string][]string {
	b, err := stdFS.ReadFile("std/stubs.json")
	if err != nil {
		panic(err)
	}
	var m map[string][]string
	if err := json.Unmarshal(b, &m); err != nil {
		panic(err)
	}
	return m
}()

// builtinModule is the name of the Node module spec asks for ("fs" for "fs" and "node:fs").
func builtinModule(spec string) (string, bool) {
	name, _ := strings.CutPrefix(spec, "node:")
	if _, ok := stdStubs[name]; ok {
		return name, true
	}
	if strings.HasPrefix(name, "internal") || path.Clean("/"+name) != "/"+name || strings.HasSuffix(name, ".js") {
		return "", false
	}
	if _, err := stdFS.Open("std/" + name + ".js"); err == nil {
		return name, true
	}
	return "", false
}

func builtinModules() []string {
	var names []string
	for n := range stdStubs {
		names = append(names, n)
	}
	for _, dir := range []string{"", "assert", "fs", "path", "stream", "timers", "util"} {
		es, _ := stdFS.ReadDir(path.Join("std", dir))
		for _, e := range es {
			if n, ok := strings.CutSuffix(path.Join(dir, e.Name()), ".js"); ok && !strings.HasPrefix(n, "internal") {
				names = append(names, n)
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// stdBootJS sets up the loader and the lazy globals.
const stdBootJS = `
((source, native, builtin) => {
	const cache = Object.create(null)
	const load = (name) => {
		if (cache[name]) return cache[name].exports
		const module = cache[name] = { exports: {} }
		try {
			__compileModule("node:" + name, "(function (exports, require, module, native) {" + source(name) + "\n})")
				.call(module.exports, module.exports, load, module, native)
		} catch (e) {
			delete cache[name]
			throw e
		}
		return module.exports
	}
	const hide = (name, value) => Object.defineProperty(globalThis, name, { value, writable: true, configurable: true })
	hide("__builtin", (spec) => { const name = builtin(spec); return name ? { exports: load(name) } : null })
	hide("__loadWasm", (bytes, filename, require) => load("internal/wasmfile")(bytes, filename, require)) // a .wasm file's exports
	const lazy = (module, names) => {
		for (const name of names.split(" ")) {
			Object.defineProperty(globalThis, name, {
				configurable: true,
				get() { const v = load(module)[name]; hide(name, v); return v },
				set(v) { hide(name, v) },
			})
		}
	}
	lazy("internal/url", "URL URLSearchParams")
	lazy("internal/encoding", "TextEncoder TextDecoder atob btoa")
	lazy("internal/clone", "structuredClone")
	lazy("internal/events", "Event EventTarget CustomEvent")
	lazy("internal/errors", "DOMException")
	lazy("internal/abort", "AbortController AbortSignal")
	lazy("internal/blob", "Blob File")
	lazy("internal/websocket", "WebSocket MessageEvent CloseEvent ErrorEvent")
	lazy("internal/wasm", "WebAssembly")
	lazy("internal/webfs", "FileSystemHandle FileSystemFileHandle FileSystemDirectoryHandle FileSystemWritableFileStream FileSystemSyncAccessHandle StorageManager")
	lazy("internal/storage", "Storage sessionStorage localStorage")
	lazy("internal/worker", "Worker MessageChannel MessagePort")
	hide("__startWorker", (path, name, port) => {
		for (const name of ["__startWorker", "Storage", "sessionStorage", "localStorage"]) delete globalThis[name] // as in browsers, no storage in a worker
		load("internal/worker").begin(path, name, port)
	})
	lazy("internal/subtle", "CryptoKey SubtleCrypto")
	lazy("internal/fetch", "fetch Headers Request Response")
	lazy("internal/formdata", "FormData")
	lazy("internal/webstreams", "ReadableStream ReadableStreamDefaultReader ReadableStreamBYOBReader ReadableStreamDefaultController " +
		"ReadableByteStreamController ReadableStreamBYOBRequest WritableStream WritableStreamDefaultWriter WritableStreamDefaultController " +
		"TransformStream TransformStreamDefaultController ByteLengthQueuingStrategy CountQueuingStrategy TextEncoderStream TextDecoderStream")
	lazy("zlib", "CompressionStream DecompressionStream")
	for (const name of ["dispose", "asyncDispose"]) {
		if (!Symbol[name]) Object.defineProperty(Symbol, name, { value: Symbol("Symbol." + name) })
	}
	// V8's, which Node packages call in their error classes
	Object.defineProperty(Error, "captureStackTrace", { configurable: true, writable: true, value: function captureStackTrace(o, upTo) {
		let lines = new Error().stack.split("\n").slice(1)
		if (typeof upTo === "function" && upTo.name) {
			const i = lines.findIndex((l) => l.trimStart().startsWith("at " + upTo.name + " "))
			if (i >= 0) lines = lines.slice(i + 1)
		}
		Object.defineProperty(o, "stack", { configurable: true, writable: true, value: lines.join("\n") })
	} })
	lazy("internal/misc", "performance navigator crypto setImmediate clearImmediate")
	lazy("buffer", "Buffer")
	hide("self", globalThis)
	hide("global", globalThis)
	const extra = () => load("internal/process")
	for (const name of ["cwd", "nextTick", "uptime", "hrtime", "memoryUsage", "emitWarning", "exit", "on", "once", "off",
		"addListener", "removeListener", "removeAllListeners", "emit", "listeners", "listenerCount", "umask"]) {
		process[name] = { [name](...a) { return extra()[name](...a) } }[name]
	}
	Object.defineProperty(process, Symbol.toStringTag, { configurable: true, value: "process" })
	Object.defineProperty(process.hrtime, "bigint", { value: () => extra().hrtime.bigint() })
	for (const name of ["pid", "stdout", "stderr"]) {
		Object.defineProperty(process, name, { configurable: true, enumerable: true, get: () => extra()[name] })
	}
})
`

// nodeVersion is the Node.js version process.version names: packages read it to pick features.
const nodeVersion = "22.0.0"

// nodePlatform and nodeArch are process.platform and process.arch: Node's names for Go's.
func nodePlatform() string {
	if runtime.GOOS == "windows" {
		return "win32"
	}
	return runtime.GOOS
}

func nodeArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	}
	return runtime.GOARCH
}

// stdError is an error of a built-in module's Go code: a plain Error in JS, as in Node, where other Go errors are GoErrors.
type stdError struct{ error }

func (e stdError) Unwrap() error { return e.error }

// plainErrors is fn, a Go func, with the error it returns as a stdError.
func plainErrors(fn any) any {
	f := reflect.ValueOf(fn)
	t := f.Type()
	last := t.NumOut() - 1
	if last < 0 || t.Out(last) != errorType {
		return fn
	}
	return reflect.MakeFunc(t, func(in []reflect.Value) []reflect.Value {
		call := f.Call
		if t.IsVariadic() {
			call = f.CallSlice
		}
		out := call(in)
		if err, _ := out[last].Interface().(error); err != nil {
			out[last] = reflect.ValueOf(new(error(stdError{err}))).Elem()
		}
		return out
	}).Interface()
}

func (vm *VM) bindStd() error {
	source := vm.nativeValue(func(c *call) (any, error) {
		name := c.str(0)
		if members, ok := stdStubs[name]; ok {
			m, _ := json.Marshal(members)
			return fmt.Sprintf("module.exports = require('internal/stub')(%q, %s)", name, m), nil
		}
		b, err := stdFS.ReadFile("std/" + name + ".js")
		return string(b), err
	}, false)
	native := vm.nativeValue(func(c *call) (any, error) {
		name := c.str(0)
		if f, ok := stdMakers[name]; ok {
			return plainErrors(f(vm)), nil
		}
		if fn, ok := stdFuncs[name]; ok {
			return plainErrors(fn), nil
		}
		fn, ok := stdNatives[name]
		if !ok {
			return nil, fmt.Errorf("no native %q", name)
		}
		return vm.nativeValue(func(c *call) (any, error) {
			v, err := fn(c)
			if err != nil {
				err = stdError{err}
			}
			return v, err
		}, false), nil
	}, false)
	builtin := vm.nativeValue(func(c *call) (any, error) {
		if name, ok := builtinModule(c.str(0)); ok {
			return name, nil
		}
		return nil, nil
	}, false)
	defer vm.free_(source)
	defer vm.free_(native)
	defer vm.free_(builtin)
	cc, cf := C.CString(stdBootJS), C.CString("<std>")
	defer C.free(cc)
	defer C.free(cf)
	fn := C.avm_eval(vm.ctx, cc, uint64(len(stdBootJS)), cf)
	if C.avm_is_exception(fn) != 0 {
		return vm.exception()
	}
	defer vm.free_(fn)
	args := []JSValue{source, native, builtin}
	r := C.avm_call(vm.ctx, fn, C.avm_undefined(), 3, &args[0])
	if C.avm_is_exception(r) != 0 {
		return vm.exception()
	}
	vm.free_(r)
	return nil
}

// view is argument i's bytes, valid until the native function returns (no JS runs before that).
func (c *call) view(i int) ([]byte, func(), error) {
	if i < len(c.args) {
		if b, free, ok := c.vm.viewBytes(c.args[i]); ok {
			return b, free, nil
		}
		if v, ok := c.goValue(i); ok {
			if b, ok := deref(v).Interface().([]byte); ok {
				return b, func() {}, nil
			}
		}
	}
	return nil, nil, errors.New("expected an ArrayBuffer, a typed array or bytes")
}

func (c *call) num(i int) int {
	if i >= len(c.args) {
		return 0
	}
	var f float64
	C.JS_ToFloat64(c.vm.ctx, &f, c.args[i])
	return int(f)
}

func (c *call) truthy(i int) bool { return i < len(c.args) && C.JS_ToBool(c.vm.ctx, c.args[i]) != 0 }

var stdHashes = map[string]func() hash.Hash{
	"md5": md5.New, "sha1": sha1.New, "sha224": sha256.New224, "sha256": sha256.New, "sha384": sha512.New384,
	"sha512": sha512.New, "sha512-224": sha512.New512_224, "sha512-256": sha512.New512_256,
	"sha3-224": func() hash.Hash { return sha3.New224() }, "sha3-256": func() hash.Hash { return sha3.New256() },
	"sha3-384": func() hash.Hash { return sha3.New384() }, "sha3-512": func() hash.Hash { return sha3.New512() },
}

func hashNamed(name string) (func() hash.Hash, error) {
	n := strings.ToLower(name)
	n = strings.TrimPrefix(n, "rsa-")
	if rest, ok := strings.CutPrefix(n, "sha-"); ok {
		n = "sha" + rest
	}
	if h, ok := stdHashes[strings.Replace(n, "/", "-", 1)]; ok {
		return h, nil
	}
	return nil, errors.New("Digest method not supported")
}

// hashState is a running hash JS holds between update calls.
type hashState struct{ h hash.Hash }

func (c *call) hash(i int) (*hashState, error) {
	if v, ok := c.goValue(i); ok {
		if h, ok := v.Interface().(*hashState); ok {
			return h, nil
		}
	}
	return nil, errors.New("not a hash")
}

const stdMaxRandom = 1 << 26

var stdStart = time.Now()

// stdMakers make a VM's own plain Go functions; like stdFuncs, they have .async.
var stdMakers = map[string]func(vm *VM) any{
	"fsOp": func(vm *VM) any {
		return func(op, a, b string, data []byte, flag int, perm uint32, x, y float64) *fsResult {
			return fsOp(vm.files(), vm.cfg.MemoryLimit, op, a, b, data, flag, perm, x, y)
		}
	},
	"fdOp": func(vm *VM) any {
		return func(op, p string, fd int, data []byte, flag int, perm uint32, n, at float64) *fsResult {
			return fdOp(vm.files(), vm.fdFiles(), vm.cfg.MemoryLimit, op, p, fd, data, flag, perm, n, at)
		}
	},
	"kdf":         (*VM).kdfAsync,
	"keyGenerate": (*VM).keyGenerateAsync,
}

// stdFuncs are plain Go functions, for their .async.
var stdFuncs = map[string]any{}

// stdNatives are the Go functions the std files use.
var stdNatives = map[string]nativeGo{
	// ---- bytes and text ----
	"encode": func(c *call) (any, error) { // (string, encoding) -> ArrayBuffer
		b, err := encodeString(c.str(0), c.str(1))
		if err != nil {
			return nil, err
		}
		return c.vm.newArrayBuffer(b), nil
	},
	"decode": func(c *call) (any, error) { // (bytes, encoding) -> string
		b, free, err := c.view(0)
		if err != nil {
			return nil, err
		}
		defer free()
		return c.vm.decodeBytes(b, c.str(1))
	},
	"kdfSync":    kdfSync,
	"byteLength": func(c *call) (any, error) { return len(wellFormed(c.str(0))), nil },
	"decodeText": func(c *call) (any, error) { // (bytes, label, fatal, ignoreBOM) -> string
		b, free, err := c.view(0)
		if err != nil {
			return nil, err
		}
		defer free()
		return decodeText(b, c.str(1), c.truthy(2), c.truthy(3))
	},
	"incompleteUTF8": func(c *call) (any, error) {
		b, free, err := c.view(0)
		if err != nil {
			return nil, err
		}
		defer free()
		return incompleteUTF8(b), nil
	},
	"encodingName": func(c *call) (any, error) { return encodingName(c.str(0)) },
	"toBuffer": func(c *call) (any, error) { // Go bytes -> ArrayBuffer
		b, free, err := c.view(0)
		if err != nil {
			return nil, err
		}
		defer free()
		return c.vm.newArrayBuffer(b), nil
	},
	"atob": func(c *call) (any, error) {
		b, err := forgivingBase64(c.str(0))
		if err != nil {
			return nil, nil // the caller throws
		}
		return c.vm.decodeBytes(b, "latin1")
	},
	"btoa": func(c *call) (any, error) {
		u := jsUnits(c.str(0))
		b := make([]byte, len(u))
		for i, x := range u {
			if x > 255 {
				return nil, nil // the caller throws
			}
			b[i] = byte(x)
		}
		return c.vm.decodeBytes(b, "base64")
	},
	// what kind of Go value a JS value is: "map", "slice", "bytes", "value", or "" for JS's own
	"goKind": func(c *call) (any, error) {
		v, ok := c.goValue(0)
		if !ok {
			return "", nil
		}
		v = deref(v)
		switch v.Kind() {
		case reflect.Map:
			return "map", nil
		case reflect.Slice, reflect.Array:
			if v.Type().Elem().Kind() == reflect.Uint8 && v.Kind() == reflect.Slice {
				return "bytes", nil
			}
			return "slice", nil
		}
		return "value", nil
	},
	"compare": func(c *call) (any, error) {
		a, freeA, err := c.view(0)
		if err != nil {
			return nil, err
		}
		defer freeA()
		b, freeB, err := c.view(1)
		if err != nil {
			return nil, err
		}
		defer freeB()
		return bytes.Compare(a, b), nil
	},
	"indexOf": func(c *call) (any, error) { // (bytes, needle, from, last)
		a, freeA, err := c.view(0)
		if err != nil {
			return nil, err
		}
		defer freeA()
		b, freeB, err := c.view(1)
		if err != nil {
			return nil, err
		}
		defer freeB()
		from := c.num(2)
		if c.truthy(3) {
			return bytes.LastIndex(a[:min(len(a), from+len(b))], b), nil
		}
		if from >= len(a) {
			return -1, nil
		}
		if i := bytes.Index(a[from:], b); i >= 0 {
			return from + i, nil
		}
		return -1, nil
	},

	// ---- URLs ----
	"urlParse": func(c *call) (any, error) { // (input, base or "") -> parts, or null
		var base *webURL
		if c.truthy(2) {
			var err error
			if base, err = parseWebURL(wellFormed(c.str(1)), nil); err != nil {
				return nil, nil
			}
		}
		u, err := parseWebURL(wellFormed(c.str(0)), base)
		if err != nil {
			return nil, nil
		}
		return c.vm.jsPlain(u.parts())
	},
	"urlSet": func(c *call) (any, error) { // (href, name, value) -> parts
		u, err := setURLPart(c.str(0), c.str(1), wellFormed(c.str(2)))
		if err != nil {
			return nil, err
		}
		return c.vm.jsPlain(u.parts())
	},
	"percentBytes":  func(c *call) (any, error) { return c.vm.newArrayBuffer(percentDecode(c.str(0))), nil },
	"percentDecode": func(c *call) (any, error) { return decodeUTF8(percentDecode(wellFormed(c.str(0))), true), nil },
	"domainToASCII": func(c *call) (any, error) {
		h, err := parseURLHost(c.str(0), false)
		if err != nil {
			return "", nil
		}
		return h, nil
	},
	"domainToUnicode": func(c *call) (any, error) {
		h, err := parseURLHost(c.str(0), false)
		if err != nil {
			return "", nil
		}
		u, _ := urlIDNA.ToUnicode(h)
		return u, nil
	},

	// ---- crypto ----
	"randomFill": func(c *call) (any, error) {
		b, free, err := c.view(0)
		if err != nil {
			return nil, err
		}
		defer free()
		_, err = rand.Read(b)
		return nil, err
	},
	"randomBytes": func(c *call) (any, error) {
		n := c.num(0)
		if n < 0 || n > stdMaxRandom {
			return nil, fmt.Errorf("size must be between 0 and %d", stdMaxRandom)
		}
		b := make([]byte, n)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		return c.vm.newArrayBuffer(b), nil
	},
	"hashes": func(c *call) (any, error) {
		var names []any
		for n := range stdHashes {
			names = append(names, n)
		}
		slices.SortFunc(names, func(a, b any) int { return strings.Compare(a.(string), b.(string)) })
		return c.vm.jsPlain(names)
	},
	"hashNew": func(c *call) (any, error) { // (name[, key])
		h, err := hashNamed(c.str(0))
		if err != nil {
			return nil, err
		}
		if c.len() < 2 {
			return &hashState{h()}, nil
		}
		k, free, err := c.view(1)
		if err != nil {
			return nil, err
		}
		defer free()
		return &hashState{hmac.New(h, k)}, nil
	},
	"hashUpdate": func(c *call) (any, error) {
		h, err := c.hash(0)
		if err != nil {
			return nil, err
		}
		b, free, err := c.view(1)
		if err != nil {
			return nil, err
		}
		defer free()
		h.h.Write(b)
		return nil, nil
	},
	"hashSum": func(c *call) (any, error) {
		h, err := c.hash(0)
		if err != nil {
			return nil, err
		}
		return c.vm.newArrayBuffer(h.h.Sum(nil)), nil
	},
	"hashCopy": func(c *call) (any, error) { // (hash, name)
		h, err := c.hash(0)
		if err != nil {
			return nil, err
		}
		n, err := hashNamed(c.str(1))
		if err != nil {
			return nil, err
		}
		m, ok := h.h.(encoding.BinaryMarshaler)
		if !ok {
			return nil, errors.New("this hash can't be copied")
		}
		state, err := m.MarshalBinary()
		if err != nil {
			return nil, err
		}
		cp := n()
		if err := cp.(encoding.BinaryUnmarshaler).UnmarshalBinary(state); err != nil {
			return nil, err
		}
		return &hashState{cp}, nil
	},
	"timingSafeEqual": func(c *call) (any, error) {
		a, freeA, err := c.view(0)
		if err != nil {
			return nil, err
		}
		defer freeA()
		b, freeB, err := c.view(1)
		if err != nil {
			return nil, err
		}
		defer freeB()
		return subtle.ConstantTimeCompare(a, b) == 1, nil
	},

	// ---- the process and its machine ----
	"fsConstants": func(c *call) (any, error) {
		return c.vm.jsPlain(map[string]any{"O_RDONLY": os.O_RDONLY, "O_WRONLY": os.O_WRONLY, "O_RDWR": os.O_RDWR,
			"O_CREAT": os.O_CREATE, "O_EXCL": os.O_EXCL, "O_TRUNC": os.O_TRUNC, "O_APPEND": os.O_APPEND, "O_SYNC": os.O_SYNC})
	},
	"isBuiltin": func(c *call) (any, error) { _, ok := builtinModule(c.str(0)); return ok, nil },
	"now": func(c *call) (any, error) { // ms since the process started
		return float64(time.Since(stdStart).Nanoseconds()) / 1e6, nil
	},
	"timeOrigin": func(c *call) (any, error) { return float64(stdStart.UnixNano()) / 1e6, nil },
	"cwd":        func(c *call) (any, error) { return c.vm.files().Getwd() },
	"tmpdir":     func(c *call) (any, error) { return c.vm.files().TempDir(), nil },
	"heap": func(c *call) (any, error) {
		used, total := C.avm_heap_size(c.vm.a), c.vm.cfg.MemoryLimit
		if total == unlimitedMemory {
			total = used
		}
		return c.vm.jsPlain([]any{used, total})
	},
	"builtins": func(c *call) (any, error) {
		var names []any
		for _, n := range builtinModules() {
			names = append(names, n)
		}
		return c.vm.jsPlain(names)
	},
	"host": func(c *call) (any, error) {
		cwd, _ := c.vm.files().Getwd()
		m := map[string]any{"platform": nodePlatform(), "arch": nodeArch(), "hostname": "localhost", "homedir": cwd,
			"username": "app", "cpus": 1, "pid": 1}
		if c.vm.FileSystem == nil { // the app has the machine to itself
			m["cpus"], m["pid"] = runtime.NumCPU(), os.Getpid()
			if h, err := os.Hostname(); err == nil {
				m["hostname"] = h
			}
			if h, err := os.UserHomeDir(); err == nil {
				m["homedir"] = h
			}
			if u, err := user.Current(); err == nil {
				m["username"] = u.Username
			}
		}
		return c.vm.jsPlain(m)
	},
}
