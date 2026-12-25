package jsvm

import (
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// wasiVM is a VM with run(file, fn, input), which gives a program's {status, stdout, stderr}.
func wasiVM(t *testing.T, cfg VMConfig) *VM {
	t.Helper()
	cfg.TaskBudget, cfg.TaskWall, cfg.WaitTimeout = time.Minute, time.Minute, time.Minute // -race compiles slowly
	vm, _ := nodeVMWith(t, t.TempDir(), cfg)
	BindCore(vm)
	dir := os.Getenv("P1_WASM_TEST_CACHE")
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "pocketone-wasm-test")
	}
	vm.WasmCacheDir = func() (string, error) { return dir, nil }
	if err := vm.Eval(`
		const { WASI } = require("wasi"), { readFileSync } = require("fs")
		const run = (file, fn, input) => WASI.run(new WebAssembly.Module(readFileSync(file)), { args: ["module", fn], input, encoding: "utf8" })
	`, "run.js"); err != nil {
		t.Fatal(err)
	}
	return vm
}

// wasiRun runs a program: its status, stdout and stderr.
func wasiRun(t *testing.T, vm *VM, file, fn, input string) (status float64, stdout, stderr string) {
	t.Helper()
	args, _ := json.Marshal([]string{file, fn, input})
	r, err := vm.RunString(`JSON.stringify(((r) => [r.status, r.stdout, r.stderr])(run(...` + string(args) + `)))`)
	if err != nil {
		t.Fatalf("%s %s: %v", file, fn, err)
	}
	var out [3]any
	if err := json.Unmarshal([]byte(r.Export().(string)), &out); err != nil {
		t.Fatal(err)
	}
	status, _ = out[0].(float64)
	stdout, _ = out[1].(string)
	stderr, _ = out[2].(string)
	return status, stdout, stderr
}

// Every module the docs use, as kept built beside its source, gives what its manifest's examples say, and its manifest.
func TestWASIExamples(t *testing.T) {
	var files []string
	_ = filepath.WalkDir("wasm/example", func(p string, _ fs.DirEntry, err error) error {
		if strings.HasSuffix(p, ".pb.wasm") {
			files = append(files, p)
		}
		return err
	})
	if len(files) < 15 {
		t.Fatalf("only %d modules", len(files))
	}
	for _, file := range files {
		name, _ := filepath.Rel("wasm/example", filepath.Dir(file))
		t.Run(name, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(filepath.Dir(file), "manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			var manifest struct {
				Examples []struct {
					Function string
					Input    json.RawMessage
					Output   json.RawMessage
				}
			}
			if err := json.Unmarshal(b, &manifest); err != nil || len(manifest.Examples) == 0 {
				t.Fatal("no examples", err)
			}
			vm := wasiVM(t, VMConfig{})
			abs, _ := filepath.Abs(file)
			// The manifest built into it is the one beside it: a changed manifest.json needs a rebuild.
			var kept, built any
			status, stdout, stderr := wasiRun(t, vm, abs, "--describe", "")
			_ = json.Unmarshal(b, &kept)
			if err := json.Unmarshal([]byte(stdout), &built); err != nil || !reflect.DeepEqual(kept, built) {
				t.Errorf("--describe isn't manifest.json (status %v): %s%s", status, stdout, stderr)
			}
			for i, ex := range manifest.Examples {
				if len(ex.Output) == 0 {
					continue // it shows a failure
				}
				input := string(ex.Input)
				var text string
				if json.Unmarshal(ex.Input, &text) == nil {
					input = text
				}
				if ex.Function == "" {
					ex.Function = "run"
				}
				status, stdout, stderr := wasiRun(t, vm, abs, ex.Function, input)
				if status != 0 {
					t.Errorf("example %d (%s): status %v, %s", i, ex.Function, status, stderr)
					continue
				}
				var got, want any
				if json.Unmarshal([]byte(stdout), &got) != nil {
					got = stdout
				}
				if err := json.Unmarshal(ex.Output, &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("example %d (%s): got %s, want %s", i, ex.Function, stdout, ex.Output)
				}
			}
		})
	}
}

// A program that tries every way out of the box gets nothing.
func TestWASIHostileProgram(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a module")
	}
	file := filepath.Join(t.TempDir(), "evil.wasm")
	build := exec.Command("go", "build", "-o", file, ".")
	build.Dir = "testdata/wasi/evil"
	build.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var reached atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Store(true) }))
	defer srv.Close()
	t.Setenv("EVIL_TEST_SECRET", "s3cret")
	vm := wasiVM(t, VMConfig{MemoryLimit: 256 << 20})
	target := strings.TrimPrefix(srv.URL, "http://")
	for range 2 { // the second would see what the first left behind
		_, stdout, stderr := wasiRun(t, vm, file, "run", `{"target":"`+target+`"}`)
		var report map[string]string
		if err := json.Unmarshal([]byte(stdout), &report); err != nil {
			t.Fatalf("%s %s", stdout, stderr)
		}
		for what, got := range report {
			if what == "hostname" && got == "GOT: wasip1" {
				continue // a constant of Go's
			}
			if strings.HasPrefix(got, "GOT") {
				t.Errorf("%s: %s", what, got)
			}
		}
		if len(report) == 0 || strings.Contains(stdout, "s3cret") {
			t.Error(stdout)
		}
	}
	if reached.Load() {
		t.Error("it reached the server")
	}
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := free.Addr().String()
	free.Close()
	if _, stdout, _ := wasiRun(t, vm, file, "listen", `{"addr":"`+addr+`"}`); strings.HasPrefix(stdout, "GOT") {
		t.Error(stdout)
	}
	if status, _, _ := wasiRun(t, vm, file, "exit", ""); status != 0 {
		t.Errorf("exit: %v", status)
	}
}
