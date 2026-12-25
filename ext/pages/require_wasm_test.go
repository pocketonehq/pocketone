package pages

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A page requires a .wasm file by name from _private/ or by path, and one that changes is loaded again.
func TestRequireWasm(t *testing.T) {
	file := func(name string) string {
		t.Helper()
		b, err := os.ReadFile("../jsvm/testdata/wasmfile/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	dir := writeTree(t, map[string]string{
		"_private/prog.wasm": file("echo.wasm"),
		"_private/lib.wasm":  file("lib.wasm"),
		"_private/lib_bg.js": `module.exports = { twice: (n) => n * 2 }`,
		"echo.ts": `const { run } = require('prog.wasm')
const lib = require('./_private/lib.wasm')
module.exports = { get: (ctx: any) => ctx.res.json({ echo: run('hi'), lib: lib.run(4) }) }`,
	})
	h, p := newServer(t, dir)
	get := func(want string) {
		t.Helper()
		for i := 1; i <= 4; i++ {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", "/echo", nil))
			if got := rec.Body.String(); rec.Code != 200 || got != want {
				t.Fatalf("request %d: %d %s, want %s", i, rec.Code, got, want)
			}
		}
	}
	get(`{"echo":"hi","lib":9}`)

	prog := filepath.Join(dir, "_private", "prog.wasm")
	if err := os.WriteFile(prog, []byte(file("lib.wasm")), 0o644); err != nil { // now the library, whose run takes a number
		t.Fatal(err)
	}
	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(prog, later, later); err != nil {
		t.Fatal(err)
	}
	p.refresh(true)
	get(`{"echo":1,"lib":9}`)
}
