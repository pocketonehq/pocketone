package jsvm

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// nodeVM is a VM with require, process and the built-ins, as Register sets one up. __print collects into the result.
func nodeVM(t testing.TB, dir string) (*VM, *[]string) {
	t.Helper()
	return nodeVMWith(t, dir, VMConfig{})
}

func nodeVMWith(t testing.TB, dir string, cfg VMConfig) (*VM, *[]string) {
	t.Helper()
	cfg.Blocking, cfg.Shared = PBBlocking, PBShared
	vm := newVM(t, cfg)
	vm.Log = func(a ...any) { t.Log(a...) }
	lines := &[]string{}
	if err := vm.Do(func() {
		vm.setGo("__hooks", dir)
		if err := bindNode(vm, dir, os.ReadFile); err != nil {
			t.Fatal(err)
		}
		vm.setFunc("__print", func(c *call) (any, error) {
			if os.Getenv("STD_LOG") != "" {
				t.Log(c.str(0))
			}
			*lines = append(*lines, c.str(0))
			return nil, nil
		})
	}); err != nil {
		t.Fatal(err)
	}
	return vm, lines
}

// The web globals and Node modules give what Node gives (testdata/std/cases.cjs says how the expected output is made).
func TestStdMatchesNode(t *testing.T) {
	dir, err := filepath.Abs("testdata/std")
	if err != nil {
		t.Fatal(err)
	}
	vm, lines := nodeVM(t, dir)
	if err := vm.Eval(`require("./cases.cjs")`, "main.pb.js"); err != nil {
		t.Fatal(err)
	}
	compareLines(t, *lines, "testdata/std/cases.golden")
}

// Node's fs, in its blocking, promise and callback forms, and what else is asynchronous, does what Node's does.
func TestFsMatchesNode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the expected output has POSIX modes and errors")
	}
	dir, err := filepath.Abs("testdata/std")
	if err != nil {
		t.Fatal(err)
	}
	vm, lines := nodeVM(t, dir)
	runFinished(t, vm, `require("./fs.cjs")`)
	compareLines(t, *lines, "testdata/std/fs.golden")
}

// Streams, zlib, Blob, abort signals and fetch's classes do what Node's do.
func TestStreamsMatchNode(t *testing.T) {
	dir, err := filepath.Abs("testdata/std")
	if err != nil {
		t.Fatal(err)
	}
	vm, lines := nodeVM(t, dir)
	runFinished(t, vm, `require("./streams.cjs")`)
	compareLines(t, *lines, "testdata/std/streams.golden")
}

// Open files and file streams do what Node's do.
func TestHandlesMatchNode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the expected output has POSIX errors")
	}
	dir, err := filepath.Abs("testdata/std")
	if err != nil {
		t.Fatal(err)
	}
	vm, lines := nodeVM(t, dir)
	runFinished(t, vm, `require("./handles.cjs")`)
	compareLines(t, *lines, "testdata/std/handles.golden")
}

// Keys, signatures, ciphers and crypto.subtle do what Node's do.
func TestCryptoMatchesNode(t *testing.T) {
	dir, err := filepath.Abs("testdata/std")
	if err != nil {
		t.Fatal(err)
	}
	vm, lines := nodeVM(t, dir)
	runFinished(t, vm, `require("./crypto.cjs")`)
	compareLines(t, *lines, "testdata/std/crypto.golden")
}

// http and https requests do what Node's do.
func TestHTTPMatchesNode(t *testing.T) {
	stop := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/redirect":
			w.Header().Set("Location", "/echo")
			w.WriteHeader(302)
			return
		case "/empty":
			w.WriteHeader(204)
			return
		case "/hang":
			select {
			case <-stop:
			case <-r.Context().Done():
			}
			return
		case "/slow":
			for range 5 {
				io.WriteString(w, strings.Repeat("x", 1000))
				w.(http.Flusher).Flush()
				time.Sleep(5 * time.Millisecond)
			}
			return
		}
		h := w.Header()
		h.Set("Content-Type", "application/json")
		h["Set-Cookie"], h["X-Joined"] = []string{"a=1", "b=2"}, []string{"1", "2"}
		length := ""
		if r.ContentLength > 0 {
			length = fmt.Sprint(r.ContentLength)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"method": r.Method, "url": r.URL.RequestURI(), "body": string(b), "type": r.Header.Get("Content-Type"),
			"length": length, "a": latin1String(r.Header.Get("X-A")), "b": strings.Join(r.Header.Values("X-B"), ", "), "auth": r.Header.Get("Authorization")})
	}))
	defer s.Close()
	defer close(stop)
	dir, err := filepath.Abs("testdata/std")
	if err != nil {
		t.Fatal(err)
	}
	vm, lines := nodeVM(t, dir)
	runFinished(t, vm, `globalThis.__api = "`+s.URL+`"; require("./http.cjs")`)
	compareLines(t, *lines, "testdata/std/http.golden")
}

func latin1String(s string) string {
	r := make([]rune, 0, len(s))
	for _, b := range []byte(s) {
		r = append(r, rune(b))
	}
	return string(r)
}

// runFinished runs code, which leaves a promise in __finished, and waits for that promise.
func runFinished(t *testing.T, vm *VM, code string) {
	t.Helper()
	done := make(chan string, 1)
	if err := vm.Do(func() {
		vm.setFunc("__done1", func(c *call) (any, error) { done <- c.str(0); return nil, nil })
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(code+"\n__finished.then(() => __done1(''), (e) => __done1(String(e) + e.stack))", "main.pb.js"); err != nil {
		t.Fatal(err)
	}
	select {
	case msg := <-done:
		if msg != "" {
			t.Fatal(msg)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the test script didn't finish in 20 s")
	}
}

// Real npm packages work: uuid, nanoid, joi, markdown-it, js-yaml, gray-matter, mime-types, csv-parse, jsonwebtoken, xml2js,
// iconv-lite, pdfkit, openai, sql.js, yoga-layout and comlink among them, with everything they depend on, do in the engine what they do in Node (testdata/npm; pack.cjs says how it is made).
func TestNpmPackages(t *testing.T) {
	dir := npmDir(t)
	cases, err := os.ReadFile("testdata/npm/cases.cjs")
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{"cases.cjs": string(cases)})
	vm, lines := nodeVMWith(t, dir, VMConfig{MemoryLimit: 128 << 20, TaskBudget: time.Minute, TaskWall: time.Minute}) // two take 16 MB and more for their WebAssembly; the race detector is slow
	runFinished(t, vm, `globalThis.__api = "`+npmAPI(t)+`"; require("./cases.cjs")`)
	compareLines(t, *lines, "testdata/npm/cases.golden")
}

// npmDir is a folder with testdata/npm's node_modules.
func npmDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	z, err := zip.OpenReader("testdata/npm/node_modules.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if err := os.CopyFS(dir, z); err != nil {
		t.Fatal(err)
	}
	return dir
}

// npmAPI is testdata/npm/api.cjs.
func npmAPI(t *testing.T) string {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		switch {
		case r.URL.Path == "/v1/chat/completions" && strings.Contains(string(b), `"stream":true`):
			w.Header().Set("Content-Type", "text/event-stream")
			for _, word := range []string{"Hel", "lo ", "wörld"} {
				fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":%q}}]}\n\n", word)
				w.(http.Flusher).Flush()
				time.Sleep(5 * time.Millisecond)
			}
			io.WriteString(w, "data: [DONE]\n\n")
		case r.URL.Path == "/v1/models":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(401)
			io.WriteString(w, `{"error":{"message":"bad key","type":"auth","code":"nope"}}`)
		default:
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Type", regexp.MustCompile(`boundary=.*`).ReplaceAllString(r.Header.Get("Content-Type"), "boundary=..."))
			body := regexp.MustCompile(`-{4,}[\w-]+`).ReplaceAllString(string(b), "--...")
			var out bytes.Buffer
			e := json.NewEncoder(&out)
			e.SetEscapeHTML(false)
			_ = e.Encode(map[string]string{"method": r.Method, "url": r.URL.Path, "body": body})
			w.Write(out.Bytes())
		}
	}))
	t.Cleanup(s.Close)
	return s.URL
}

// compareLines compares what cases printed with what Node printed. STD_OUT names a file to keep the output in.
func compareLines(t *testing.T, lines []string, golden string) {
	t.Helper()
	b, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.Join(lines, "\n"), "\n")
	want := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	bad := 0
	for i := range max(len(got), len(want)) {
		g, w := "(nothing)", "(nothing)"
		if i < len(got) {
			g = got[i]
		}
		if i < len(want) {
			w = want[i]
		}
		if g != w {
			if bad++; bad <= 60 {
				t.Errorf("line %d\n got  %s\n node %s", i+1, g, w)
			}
		}
	}
	if bad > 0 {
		if p := os.Getenv("STD_OUT"); p != "" {
			_ = os.WriteFile(p, []byte(strings.Join(got, "\n")+"\n"), 0o644)
		}
		t.Errorf("%d lines differ", bad)
	}
}
