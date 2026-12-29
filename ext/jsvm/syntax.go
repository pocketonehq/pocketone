package jsvm

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// CheckSyntax parses the hook and migration files an app in the folder dir loads when it starts, and the files their
// import statements name, the way the engine does with these settings. It runs none of them. found gets each file with
// a syntax error: its path relative to dir (slash-separated), the line (0 when unknown) and the error. whenRun is true
// for a migration that is parsed only when it runs, so its error stops the start only while it hasn't been applied.
//
// Only a syntax error counts: a file it can't read or resolve, or that needs more memory or nesting than it allows, is
// left out, and so is what require() and import() load. It reads nothing outside dir.
func (s Settings) CheckSyntax(ctx context.Context, dir string, found func(file string, line int, message string, whenRun bool)) error {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	c := &syntaxCheck{dir: dir, root: root, seen: map[string]bool{}, found: found}
	defer c.close()
	for _, d := range []struct {
		name, pattern string
		migrations    bool
	}{{"pb_hooks", hooksPattern, false}, {"pb_migrations", migrationsPattern, true}} {
		files, err := c.list(d.name, d.pattern)
		if err != nil {
			return err
		}
		for _, name := range files {
			if err := ctx.Err(); err != nil {
				return err
			}
			src, err := c.read(filepath.Join(dir, d.name, name))
			if err != nil {
				continue
			}
			if err := c.file(d.name, name, src, d.migrations, s.strict()); err != nil {
				return err
			}
		}
	}
	return nil
}

type syntaxCheck struct {
	dir   string // absolute
	root  *os.Root
	vm    *VM // nil until a file needs one
	seen  map[string]bool
	found func(file string, line int, message string, whenRun bool)
}

func (c *syntaxCheck) close() {
	if c.vm != nil {
		c.vm.Close()
		c.vm = nil
	}
}

// list is the names of the files directly in folder that match pattern, sorted; none when it isn't there.
func (c *syntaxCheck) list(folder, pattern string) ([]string, error) {
	entries, err := fs.ReadDir(c.root.FS(), folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	re := regexp.MustCompile(pattern)
	var out []string
	for _, e := range entries {
		if !e.IsDir() && re.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	return out, nil
}

// read reads a regular file in the app's folder by its absolute path.
func (c *syntaxCheck) read(path string) ([]byte, error) {
	rel, err := filepath.Rel(c.dir, path)
	if err != nil {
		return nil, err
	}
	info, err := c.root.Stat(rel)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s isn't a file", rel)
	}
	return c.root.ReadFile(rel)
}

// file parses one hook or migration file as registerHooks and loadMigration run it.
func (c *syntaxCheck) file(folder, name string, src []byte, migration, strict bool) error {
	if c.vm == nil {
		vm, err := New(VMConfig{MemoryLimit: 512 << 20}, func(vm *VM) error {
			vm.parseOnly = true
			vm.mods = &moduleState{root: filepath.Join(c.dir, "pb_hooks"), load: c.read, base: map[string]string{}, loading: map[string]*loading{}}
			return nil
		})
		if err != nil {
			return err
		}
		c.vm = vm
	}
	label, module := folder+"/"+name, isModuleFile(name)
	above := 0 // the lines the engine adds above a migration script
	if migration && !module {
		above = 1
	}
	var bad error
	err := c.vm.Do(func() {
		vm, code := c.vm, string(src)
		if isTS(name) {
			format := tsScript
			if module {
				format = tsESM
			}
			if code, bad = vm.transpile(code, label, format, above); bad != nil {
				return
			}
		}
		ok := false
		switch {
		case module:
			vm.mods.base[label] = filepath.Join(c.dir, folder)
			var m uintptr
			if m, bad = vm.compileParsed(code, label); bad == errThrown {
				bad = nil
			}
			if bad != nil {
				return
			}
			ok = m != 0
		case migration:
			ok = C.avm_parse(vm.ctx, "(function(){\n"+code+"\n})()", label, false)
		default:
			ok = C.avm_parse(vm.ctx, code, label, strict)
		}
		if !ok {
			bad = vm.exception()
		}
	})
	if err != nil {
		return err
	}
	if bad == nil {
		return nil
	}
	c.close() // a module that failed may have left half of its imports behind
	c.report(bad, label, above, bytes.Count(src, []byte("\n"))+1, migration && !module && migrateCall.Match(src))
	return nil
}

func (c *syntaxCheck) report(err error, label string, above, lines int, whenRun bool) {
	var file, message string
	var line int
	var ts *tsError
	var js *JSError
	switch {
	case errors.As(err, &ts):
		file, line = ts.file, ts.line
		message = strings.ReplaceAll(err.Error(), c.dir+string(filepath.Separator), "")
	case errors.As(err, &js) && strings.HasPrefix(js.Message, "SyntaxError: ") && !engineLimit.MatchString(js.Message):
		message = js.Message
		file = label
		if m := stackPos.FindStringSubmatch(topFrame(js.Stack)); m != nil {
			line, _ = strconv.Atoi(m[2])
		}
		// a path may hold spaces, which stackPos stops at
		if at := topFrame(js.Stack); strings.HasPrefix(at, c.dir) {
			file = at[:strings.LastIndex(at[:strings.LastIndex(at, ":")], ":")]
		}
		if file == label && above > 0 && !isTS(label) {
			line = min(max(line-above, 1), lines) // or on the line the engine adds below
		}
	default:
		return
	}
	if filepath.IsAbs(file) {
		rel, err := filepath.Rel(c.dir, file)
		if err != nil {
			return
		}
		file = filepath.ToSlash(rel)
	}
	if !c.seen[file] {
		c.seen[file] = true
		c.found(file, line, message, whenRun)
	}
}

// engineLimit is a file too big or too deep for the check, which QuickJS may also call a syntax error.
var engineLimit = regexp.MustCompile(`stack overflow|out of memory`)

// parseModule is loadModule for a VM that only parses. A module that isn't there, or isn't code, is an empty one.
func (vm *VM) parseModule(path string) (uintptr, error) {
	src, ok := vm.mods.read(path)
	ext := filepath.Ext(path)
	if !ok || ext == ".json" || ext == ".wasm" {
		return vm.compileParsed("", path)
	}
	code, esm := string(src), vm.mods.isESM(path)
	if isTS(path) {
		format := tsCommonJS
		if esm {
			format = tsESM
		}
		var err error
		if code, err = vm.transpile(code, path, format, 0); err != nil {
			vm.parseErr = err
			return 0, err
		}
	}
	if esm {
		return vm.compileParsed(code, path)
	}
	if !C.avm_parse(vm.ctx, "(function (exports, require, module, __filename, __dirname) {"+code+"\n})", path, false) {
		return 0, errThrown
	}
	return vm.compileParsed("", path)
}

// compileParsed compiles an ES module that never runs: 0 with the exception pending, or the error of a TypeScript file
// it imports.
func (vm *VM) compileParsed(code, name string) (uintptr, error) {
	if m := C.avm_compile_module(vm.ctx, code, name, nil); m != 0 {
		return m, nil
	}
	if err := vm.parseErr; err != nil {
		return 0, err
	}
	return 0, errThrown
}
