package jsvm

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"pocketone.dev/ext/extkit/js"
)

// QuickJS's own tests (testdata/quickjs) pass on our VM, and also when the test is set aside at each of its assertions
// while other JS runs on the same VM.
func TestQuickJSOwnTests(t *testing.T) {
	files, err := filepath.Glob("testdata/quickjs/test_*.js")
	if err != nil || len(files) != 5 {
		t.Fatal(files, err)
	}
	assertFn := regexp.MustCompile(`(?m)^(function assert\w*\([^)]*\)\s*\{)`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimSuffix(filepath.Base(f), ".js")
		t.Run(name, func(t *testing.T) { runQuickJSTest(t, name, string(b), nil) })
		t.Run(name+"/set aside at each assertion", func(t *testing.T) {
			src := assertFn.ReplaceAllString(string(b), "$1 __pause();")
			if src == string(b) {
				t.Fatal("no assert function to instrument")
			}
			var n atomic.Int64
			runQuickJSTest(t, name, src, &n)
			if n.Load() < 5 {
				t.Fatalf("set aside %d times", n.Load())
			}
			t.Logf("set aside %d times", n.Load())
		})
	}
}

func runQuickJSTest(t *testing.T, name, src string, pauses *atomic.Int64) {
	vm := newVM(t, VMConfig{MemoryLimit: 512 << 20, TaskBudget: time.Minute, TaskWall: 2 * time.Minute, WaitTimeout: 3 * time.Minute})
	var l logs
	vm.Log = l.add
	if err := vm.Run(func(rt js.Runtime) error {
		return rt.Set("__pause", js.Blocking{Funcs: func() {
			n := pauses.Add(1)
			done := make(chan error, 1)
			go func() {
				_, err := vm.RunString(`__other()`)
				if n%50 == 1 {
					_ = vm.Do(func() { C.JS_RunGC(vm.a) })
				}
				done <- err
			}()
			if err := <-done; err != nil {
				t.Errorf("the other JS: %v", err)
			}
		}})
	}); err != nil {
		t.Fatal(err)
	}
	vm.setGC()
	// what qjs has and the tests use, and the JS that runs beside them
	if err := vm.Eval(`var std = { gc: __gc }, os = { setTimeout, platform: "linux" }, print = console.log
		var __other = ((E) => () => {
			const o = { a: [1, 2, { b: 3 }] }; o.self = o
			let s = ""; for (const c of "abc") s += c
			let m; try { try { throw new E("x") } finally { s += "f" } } catch (e) { m = e.message }
			if (s + m + o.self.a[2].b + /b(c)/.exec("abc")[1] !== "abcfx3c") throw new E("wrong")
		})(Error)`, "host.js"); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(src, name+".js"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond) // test_builtin's timers
	if err := vm.Eval(``, "x.js"); err != nil {
		t.Fatal(err)
	}
	if s := l.String(); strings.Contains(s, "failed") {
		t.Fatalf("logged %s", s)
	}
}

// setGC gives JS __gc(), QuickJS's cycle collector.
func (vm *VM) setGC() {
	_ = vm.Do(func() {
		vm.setNative("__gc", func(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
			C.JS_RunGC(vm.a)
			return C.avm_undefined()
		})
	})
}
