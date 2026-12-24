package jsvm

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"pocketone.dev/wazero"
	"pocketone.dev/wazero/experimental"
)

// Compiled WebAssembly is kept on disk, in wazero's file cache: a module's first use compiles it (about 0.3 s for each
// MB), later ones load it in milliseconds, also after a restart. wazero keys the files by the module's bytes and by its
// own version, and never deletes one, so wasmPrune does: files nobody wrote for cacheMaxAge, and the oldest ones past
// cacheMaxBytes.

const (
	cacheMaxAge   = 30 * 24 * time.Hour
	cacheMaxBytes = 512 << 20
)

type wasmCache struct {
	wazero.CompilationCache
	dir string
	mu  sync.Mutex
	new int // bytes of modules compiled since the last prune
}

var (
	wasmCachesMu sync.Mutex
	wasmCaches   = map[string]*wasmCache{} // one per folder, for the life of the process
)

// wasmCacheIn opens the cache in dir, shared by every VM that names the same folder.
func wasmCacheIn(dir string) (*wasmCache, error) {
	wasmCachesMu.Lock()
	defer wasmCachesMu.Unlock()
	if c, ok := wasmCaches[dir]; ok {
		return c, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	wasmPrune(dir, cacheMaxAge, cacheMaxBytes)
	c, err := wazero.NewCompilationCacheWithDir(dir)
	if err != nil {
		return nil, err
	}
	wasmCaches[dir] = &wasmCache{CompilationCache: c, dir: dir}
	return wasmCaches[dir], nil
}

func wasmPrune(dir string, maxAge time.Duration, maxBytes int64) {
	type file struct {
		path string
		info fs.FileInfo
	}
	var files []file
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				files = append(files, file{path, info})
			}
		}
		return nil
	})
	slices.SortFunc(files, func(a, b file) int { return b.info.ModTime().Compare(a.info.ModTime()) }) // the newest first
	cutoff := time.Now().Add(-maxAge)
	for _, f := range files {
		if maxBytes -= f.info.Size(); maxBytes < 0 || f.info.ModTime().Before(cutoff) {
			_ = os.Remove(f.path)
		}
	}
}

// compiled is called after a module of n bytes was compiled: machine code is some 5 times as large.
func (c *wasmCache) compiled(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.new += n; c.new > cacheMaxBytes/16 {
		c.new = 0
		wasmPrune(c.dir, cacheMaxAge, cacheMaxBytes)
	}
}

// wasmCompiling keeps VMs from compiling the same module at the same moment: with a shared cache, wazero (v1.12) puts a
// module it loads from the cache folder in its shared engine before the module is ready, and another compiling the same
// bytes then crashes (https://github.com/wazero/wazero/issues/2547; once a wazero release has the fix, this can go).
var (
	wasmCompilingMu sync.Mutex
	wasmCompiling   = map[[32]byte]*wasmCompileLock{}
)

type wasmCompileLock struct {
	slot  chan struct{}
	users int // those holding or waiting for it
}

// wasmLargeTurn is held while a large module compiles, which takes some 30 times its size in memory: one at a time in
// the process.
var wasmLargeTurn = make(chan struct{}, 1)

const wasmLarge = 1 << 20

// wasmCompileCode compiles code in w's runtime, or loads it from its cache.
func (w *wasmVM) compileCode(ctx context.Context, code []byte) (wazero.CompiledModule, error) {
	if w.wall > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeoutCause(ctx, w.wall, fmt.Errorf("compiling took over %s", w.wall))
		defer cancel()
	}
	ctx = experimental.WithCompilationWorkers(ctx, 2) // with more than one it can stop between two functions
	if len(code) >= wasmLarge {
		select {
		case wasmLargeTurn <- struct{}{}:
			defer func() { <-wasmLargeTurn }()
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		}
	}
	if w.cache == nil {
		return w.compileNow(ctx, code)
	}
	sum := sha256.Sum256(code)
	wasmCompilingMu.Lock()
	l := wasmCompiling[sum]
	if l == nil {
		l = &wasmCompileLock{slot: make(chan struct{}, 1)}
		wasmCompiling[sum] = l
	}
	l.users++
	wasmCompilingMu.Unlock()
	defer func() {
		wasmCompilingMu.Lock()
		if l.users--; l.users == 0 {
			delete(wasmCompiling, sum)
		}
		wasmCompilingMu.Unlock()
	}()
	select {
	case l.slot <- struct{}{}:
		defer func() { <-l.slot }()
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	}
	defer w.cache.compiled(len(code))
	return w.compileNow(ctx, code)
}

func (w *wasmVM) compileNow(ctx context.Context, code []byte) (wazero.CompiledModule, error) {
	m, err := w.rt.CompileModule(ctx, code)
	if err != nil && ctx.Err() != nil {
		err = context.Cause(ctx)
	}
	return m, err
}

// wasmCompile compiles a module for JS, whose errors are CompileErrors.
func (vm *VM) wasmCompile(ctx context.Context, w *wasmVM, code []byte) (*wasmModule, error) {
	if most := vm.cfg.MemoryLimit / 4; int64(len(code)) > most {
		return nil, fmt.Errorf("the module is %d bytes, over the limit of %d (a quarter of the app's memory)", len(code), most)
	}
	info, code, err := parseWasm(code, uint64(vm.cfg.MemoryLimit)/4/8)
	if err != nil {
		return nil, err
	}
	if err := vm.slowTurn(ctx); err != nil {
		return nil, err
	}
	defer func() { <-vm.slow }()
	m, err := w.compileCode(ctx, code)
	if err != nil {
		return nil, err
	}
	for i, s := range info.custom {
		info.custom[i].data = slices.Clone(s.data)
	}
	return &wasmModule{info: info, compiled: m, code: code}, nil
}

// wasmCode is a module on its way to another VM, which compiles it for itself (or loads it from the cache).
type wasmCode struct {
	info *wasmInfo
	code []byte
}
