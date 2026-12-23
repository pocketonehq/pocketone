package jsvm

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pocketone.dev/ext/extkit/js"
)

// test262Skip are the features QuickJS's own test262.conf leaves out ("feature=skip"): it doesn't implement them.
var test262Skip = strings.Fields(`arbitrary-module-namespace-names Array.fromAsync Atomics.waitAsync await-dictionary
	canonical-tz decorators explicit-resource-management immutable-arraybuffer import-bytes import-defer import-text
	joint-iteration legacy-regexp nonextensible-applies-to-private ShadowRealm source-phase-imports
	source-phase-imports-module-source tail-call-optimization Temporal`)

type test262Meta struct {
	flags, includes, features []string
	negative                  string // the error's type
}

var (
	metaRe  = regexp.MustCompile(`(?s)/\*---(.*?)---\*/`)
	listRe  = regexp.MustCompile(`(?m)^(flags|includes|features):[ \t]*(?:\[([^\]]*)\]|((?:\n[ \t]+-[^\n]*)+))`)
	negRe   = regexp.MustCompile(`(?m)^negative:[ \t]*(?:\n[ \t]+[^\n]*)*?\n[ \t]+type:[ \t]*(\w+)`)
	assertR = regexp.MustCompile(`(?m)^((?:assert(?:\.\w+)* = )?function \w*\([^)]*\) \{)`)
)

func parse262(src string) (m test262Meta) {
	b := metaRe.FindStringSubmatch(src)
	if b == nil {
		return
	}
	y := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(b[1])
	for _, l := range listRe.FindAllStringSubmatch(y, -1) {
		items := strings.FieldsFunc(l[2]+l[3], func(r rune) bool { return r == ',' || r == '\n' || r == ' ' || r == '\t' })
		items = slices.DeleteFunc(items, func(s string) bool { return s == "-" })
		switch l[1] {
		case "flags":
			m.flags = items
		case "includes":
			m.includes = items
		case "features":
			m.features = items
		}
	}
	if n := negRe.FindStringSubmatch(y); n != nil {
		m.negative = n[1]
	}
	return
}

// TestTest262 runs the scripts of test262, the JavaScript conformance suite, each in a VM of its own: once plainly, and
// once set aside at each of its assertions while other JS runs on the same VM. Both must give the same result. It takes a
// few minutes:
//
//	TEST262_DIR=<checkout of tc39/test262> go test -run TestTest262 -v -timeout 60m .
//
// TEST262_ONLY=built-ins/Array runs the files whose path contains that, TEST262_OUT=<file> gets the list of those that
// fail both ways. Use the commit QuickJS was checked against, which libquickjs's builder.json names. Expected to fail:
// QuickJS's known errors (its test262_errors.txt), and tests of arrays longer than our limit (arrayGuardJS).
func TestTest262(t *testing.T) {
	dir := os.Getenv("TEST262_DIR")
	if dir == "" {
		t.Skip("set TEST262_DIR to a checkout of tc39/test262")
	}
	only := os.Getenv("TEST262_ONLY")
	workers := max(runtime.NumCPU()-3, 1)
	harness := map[string]string{}
	if err := filepath.WalkDir(filepath.Join(dir, "harness"), func(f string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(f) != ".js" {
			return err
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		s := string(b)
		if n := filepath.Base(f); n == "assert.js" || n == "propertyHelper.js" || n == "compareArray.js" {
			s = assertR.ReplaceAllString(s, "$1 __pause();")
		}
		rel, err := filepath.Rel(filepath.Join(dir, "harness"), f)
		harness[filepath.ToSlash(rel)] = s // __pause() does nothing in the plain run
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var files []string
	_ = filepath.WalkDir(filepath.Join(dir, "test"), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "intl402" {
			return filepath.SkipDir
		}
		if strings.HasSuffix(p, ".js") && !strings.Contains(p, "_FIXTURE") && (only == "" || strings.Contains(p, only)) {
			files = append(files, p)
		}
		return nil
	})
	if len(files) == 0 {
		t.Fatal("no tests")
	}
	var mu sync.Mutex
	var failed []string
	skipped := map[string]int{}
	var ran, next, pauses atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= len(files) {
					return
				}
				if i%5000 == 0 {
					fmt.Printf("%s %d/%d\n", time.Now().Format("15:04:05"), i, len(files))
				}
				b, err := os.ReadFile(files[i])
				if err != nil {
					t.Error(err)
					return
				}
				src, rel := string(b), strings.TrimPrefix(files[i], dir+"/test/")
				m := parse262(src)
				why := ""
				for _, f := range m.features {
					if slices.Contains(test262Skip, f) || strings.HasPrefix(f, "Intl") || strings.HasPrefix(f, "intl") {
						why = "feature QuickJS leaves out"
					}
				}
				switch {
				case why != "":
				case slices.Contains(m.flags, "module") || slices.Contains(m.features, "dynamic-import"):
					why = "needs module files"
				case strings.Contains(strings.NewReplacer("$262.gc", "", "$262.detachArrayBuffer", "").Replace(src), "$262."):
					why = "needs a test host"
				}
				if why != "" {
					mu.Lock()
					skipped[why]++
					mu.Unlock()
					continue
				}
				for _, strict := range []bool{false, true} {
					if raw := slices.Contains(m.flags, "raw"); strict && (raw || slices.Contains(m.flags, "noStrict")) ||
						!strict && slices.Contains(m.flags, "onlyStrict") {
						continue
					}
					ran.Add(1)
					msg := run262(src, m, harness, strict, nil)
					if with := run262(src, m, harness, strict, &pauses); with != msg {
						t.Errorf("%s (strict: %v): %q with other JS running, %q without", rel, strict, with, msg)
					}
					if msg != "" {
						if strict {
							msg = "strict: " + msg
						}
						mu.Lock()
						failed = append(failed, rel+": "+msg)
						mu.Unlock()
					}
				}
			}
		}()
	}
	wg.Wait()
	sort.Strings(failed)
	t.Logf("%d tests, %d fail both ways, skipped %v; set aside %d times", ran.Load(), len(failed), skipped, pauses.Load())
	if out := os.Getenv("TEST262_OUT"); out != "" {
		if err := os.WriteFile(out, []byte(strings.Join(failed, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// run262 runs one test and says why it failed, "" if it passed. With pauses, other JS runs at its assertions, counted there.
func run262(src string, m test262Meta, harness map[string]string, strict bool, pauses *atomic.Int64) (msg string) {
	vm, err := New(VMConfig{MemoryLimit: 512 << 20, TaskBudget: 60 * time.Second, TaskWall: 120 * time.Second, WaitTimeout: 120 * time.Second}, nil)
	if err != nil {
		return "new VM: " + err.Error()
	}
	defer vm.Close()
	var mu sync.Mutex
	var out strings.Builder
	vm.Log = func(a ...any) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintln(&out, a...)
	}
	async := slices.Contains(m.flags, "async")
	if !slices.Contains(m.flags, "raw") {
		if err := vm.Eval(`var print = __log, $262 = { gc() {}, detachArrayBuffer(b) { if (!b.detached) b.transfer() }, global: globalThis }`, "host.js"); err != nil {
			return "host: " + err.Error()
		}
		if pauses == nil {
			if err := vm.Eval(`Object.defineProperty(globalThis, "__pause", { value() {}, configurable: true })`, "host.js"); err != nil {
				return "host: " + err.Error()
			}
		} else {
			finish, err := interleave262(vm, pauses)
			if err != nil {
				return "interleave: " + err.Error()
			}
			defer func() {
				if err := finish(); err != nil && msg == "" {
					msg = "the other JS: " + err.Error()
				}
			}()
		}
		inc := append([]string{"assert.js", "sta.js"}, m.includes...)
		if async {
			inc = append(inc, "doneprintHandle.js")
		}
		for _, f := range inc {
			if err := vm.Eval(harness[f], f); err != nil {
				return "harness " + f + ": " + err.Error()
			}
		}
	}
	if strict {
		src = "\"use strict\";\n" + src
	}
	err = vm.Eval(src, "test.js")
	if m.negative != "" {
		if err == nil {
			return "expected " + m.negative
		}
		if !strings.Contains(err.Error(), m.negative) {
			return "expected " + m.negative + ", got " + firstLine(err.Error())
		}
		return ""
	}
	if err != nil {
		return firstLine(err.Error())
	}
	if !async {
		return ""
	}
	for end := time.Now().Add(time.Second); ; time.Sleep(time.Millisecond) {
		mu.Lock()
		s := out.String()
		mu.Unlock()
		if strings.Contains(s, "Test262:AsyncTestComplete") {
			return ""
		}
		if i := strings.Index(s, "Test262:AsyncTestFailure"); i >= 0 {
			return firstLine(s[i:])
		}
		if time.Now().After(end) {
			return "async test never finished"
		}
	}
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	return s
}

// The other JS uses no name a test can replace: only syntax, and built-ins it took before the test ran.
const other262 = `(() => {
	const E = Error, apply = Reflect.apply, exec = RegExp.prototype.exec, parse = JSON.parse, str = JSON.stringify
	const hide = (k, v) => Object.defineProperty(globalThis, k, { value: v, configurable: true })
	const bad = (what) => { throw "other JS: " + what }
	const deep = (n, f) => n ? deep(n - 1, f) + 1 : f()
	hide("__other", (n) => {
		let a = { n, s: "s" + n, list: [n, n + 1, { n }] }
		const get = () => a.n
		a.n++
		if (get() !== n + 1) bad("closure")
		let seen = 0
		try { try { throw new E("e" + n) } finally { seen++ } } catch (e) { if (e.message !== "e" + n) bad("catch"); seen++ }
		if (seen !== 2) bad("finally")
		if (deep(20, () => n) !== n + 20) bad("recursion")
		const m = apply(exec, /(\d+)-(\w+)/, ["x" + n + "-abc"])
		if (m[1] !== "" + n || m[2] !== "abc") bad("regexp")
		const cycle = { a }; a.cycle = cycle
		return n
	})
	// waits deep in its own frames for the whole test, between a try and its finally
	hide("__parked", (n) => {
		let local = n, log = ""
		const bump = () => { local++ }
		hide("__bump", bump)
		const inner = (d) => {
			const keep = { d, s: "k" + d }
			let r
			if (d) r = inner(d - 1)
			else { try { __hold(); throw n } catch (e) { r = e; log += "c" } finally { log += "f" } }
			if (keep.s !== "k" + d) bad("lost locals")
			return r
		}
		if (inner(15) !== n) bad("thrown value")
		return local + log
	})
})()`

// interleave262 parks one call for the whole test and has __pause() run other JS on another goroutine and wait for it.
// The func it returns ends the parked call and says whether any of that JS went wrong.
func interleave262(vm *VM, pauses *atomic.Int64) (func() error, error) {
	hold, in := make(chan struct{}), make(chan struct{})
	var n atomic.Int64
	var failed atomic.Pointer[error]
	if err := vm.Run(func(rt js.Runtime) error {
		return errors.Join(
			rt.Set("__hold", js.Blocking{Funcs: func() { close(in); <-hold }}),
			// a test that asserts in a loop of thousands is suspended for the first ones only
			rt.Set("__pause", js.Blocking{Funcs: func() {
				i := n.Add(1)
				if i > 200 {
					return
				}
				pauses.Add(1)
				done := make(chan struct{})
				go func() { // another goroutine: a stack of its own beside the test's
					defer close(done)
					r, err := vm.RunString(fmt.Sprintf("__bump(); __other(%d)", i))
					if err == nil && r.Export() != i {
						err = fmt.Errorf("__other(%d) = %v", i, r.Export())
					}
					if err != nil {
						failed.CompareAndSwap(nil, &err)
					}
					if i%16 == 1 {
						_ = vm.Do(func() { C.JS_RunGC(vm.a) })
					}
				}()
				<-done
			}}))
	}); err != nil {
		return nil, err
	}
	if err := vm.Eval(other262, "other.js"); err != nil {
		return nil, err
	}
	res := make(chan error, 1)
	var got any
	go func() {
		r, err := vm.RunString("__parked(1000)")
		got = r.Export()
		res <- err
	}()
	select {
	case <-in:
	case err := <-res:
		return nil, fmt.Errorf("parked call returned: %v", err)
	}
	return func() error {
		close(hold)
		if err := <-res; err != nil {
			return fmt.Errorf("parked call: %w", err)
		}
		if want := fmt.Sprintf("%dcf", 1000+min(n.Load(), 200)); got != want {
			return fmt.Errorf("parked call: got %v, want %s", got, want)
		}
		if e := failed.Load(); e != nil {
			return *e
		}
		return nil
	}, nil
}
