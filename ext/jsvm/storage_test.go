package jsvm

import (
	"strings"
	"testing"
)

// sessionStorage is the web's Storage: any key, text values, items as properties, and not in a worker.
func TestSessionStorage(t *testing.T) {
	vm, lines := nodeVM(t, t.TempDir())
	run(t, vm, `(() => {
		const s = sessionStorage, p = (...a) => __print(a.join(" "))
		const fails = (f) => { try { f(); return "worked" } catch (e) { return e.name } }
		p(s.length, s.getItem("x"), s.x, s.key(0), "x" in s, String(s), s instanceof Storage, fails(() => new Storage()))
		for (const k of ["b", "a", "", "é/:'!", "toString"]) s.setItem(k, "v" + k)
		s.n = 5; s.o = { a: 1 }
		p(typeof s.n, s.n, s.o, s.getItem("toString"), typeof s.toString)
		p(s.length, JSON.stringify(Object.keys(s)), s.key(0), s.key(99), s.getItem("é/:'!"))
		p(JSON.stringify({ ...s }), Object.hasOwn(s, "n"), Object.hasOwn(s, "nope"), "n" in s)
		delete s.n; s.removeItem("a"); s.removeItem("nope")
		p(s.n, s.length, fails(() => s.setItem("k")), fails(() => { "use strict"; s.big = "v".repeat(6 << 20) }), s.big)
		s.clear()
		// room given back is room to use again
		for (let i = 0; i < 5; i++) { s.big = "v".repeat(5 << 19); s.big = "w"; s.removeItem("big") }
		p(s.length, fails(() => s.setItem("k", "v".repeat((5 << 20) - 1))), fails(() => s.setItem("l", "")))
	})()`)
	want := `0    false [object Storage] true TypeError
string 5 [object Object] vtoString function
7 ["b","a","","é/:'!","n","o"] b  vé/:'!
{"b":"vb","a":"va","":"v","é/:'!":"vé/:'!","n":"5","o":"[object Object]"} true false true
 5 TypeError QuotaExceededError 
0 worked QuotaExceededError`
	if got := strings.Join(*lines, "\n"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestNoStorageInAWorker(t *testing.T) {
	vm, lines := workerVM(t, VMConfig{})
	runFinished(t, vm, `globalThis.__finished = (async () => {
		__print(await ask(echo(), { cmd: "eval", code: "[typeof Storage, typeof sessionStorage, 'sessionStorage' in self].join()" }))
	})()`)
	if got := strings.Join(*lines, "\n"); got != "undefined,undefined,false" {
		t.Error(got)
	}
}
