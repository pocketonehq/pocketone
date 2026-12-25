package jsvm

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	"pocketone.dev/ext/extkit"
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
		__print(await ask(echo(), { cmd: "eval", code: "[typeof Storage, typeof sessionStorage, typeof localStorage, 'localStorage' in self].join()" }))
	})()`)
	if got := strings.Join(*lines, "\n"); got != "undefined,undefined,undefined,false" {
		t.Error(got)
	}
}

// memStore provides kv/v1 from memory; it takes values up to 100 bytes. (ext/kv's tests run localStorage on the real
// store, transactions included.)
type memStore struct {
	mu sync.Mutex
	m  map[string]string
}

func (s *memStore) List(_ context.Context, _ extkit.Auth, in kvv1.ListInput) (l kvv1.Listing, _ error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.m {
		if strings.HasPrefix(k, in.Prefix) {
			l.Entries = append(l.Entries, kvv1.Entry{Name: k, Value: v})
		}
	}
	slices.SortFunc(l.Entries, func(a, b kvv1.Entry) int { return strings.Compare(a.Name, b.Name) })
	return l, nil
}

func (s *memStore) Get(_ context.Context, _ extkit.Auth, in kvv1.Key) (kvv1.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[in.Name]
	if !ok {
		return kvv1.Entry{}, kvv1.ErrNotFound
	}
	return kvv1.Entry{Name: in.Name, Value: v}, nil
}

func (s *memStore) Set(_ context.Context, _ extkit.Auth, in kvv1.SetInput) (kvv1.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(in.Value) > 100 {
		return kvv1.Entry{}, kvv1.ErrTooLarge
	}
	s.m[in.Name] = in.Value
	return kvv1.Entry{Name: in.Name, Value: in.Value}, nil
}

func (s *memStore) Delete(_ context.Context, _ extkit.Auth, in kvv1.Key) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, in.Name)
	return nil
}

// localStorage is the same Storage over whatever provides kv/v1, and touches only its own names there.
func TestLocalStorage(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	store := &memStore{m: map[string]string{"settings": "the app's"}}
	kvv1.Contract.Provide(app, store)
	vm, lines := nodeVM(t, t.TempDir())
	vm.App = app
	run(t, vm, `(() => {
		const s = localStorage, p = (...a) => __print(a.join(" "))
		const fails = (f) => { try { f(); return "worked" } catch (e) { return e.name + (e instanceof DOMException) } }
		p(s.length, s.getItem("x"), s.x, s.key(0), "x" in s, s instanceof Storage, s === localStorage, s.settings)
		for (const k of ["b", "a", "", "é/:'!", "toString"]) s.setItem(k, "v" + k)
		s.n = 5; s.o = { a: 1 }
		p(typeof s.n, s.n, s.o, s.getItem("toString"), typeof s.toString)
		p(s.length, JSON.stringify(Object.keys(s)), s.key(1), s.key(99), s.getItem("é/:'!"))
		p(Object.hasOwn(s, "n"), Object.hasOwn(s, "nope"), "n" in s)
		delete s.n; s.removeItem("a"); s.removeItem("nope")
		p(s.n, s.length, fails(() => s.setItem("k")), fails(() => { s.big = "v".repeat(101) }), s.big)
	})()`)
	want := `0    false true true 
string 5 [object Object] vtoString function
7 ["","a","b","n","o","é/:'!"] a  vé/:'!
true false true
 5 TypeErrorfalse QuotaExceededErrortrue `
	if got := strings.Join(*lines, "\n"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if v := store.m["localStorage/b"]; v != "vb" || len(store.m) != 6 {
		t.Errorf("stored: %q", store.m)
	}
	run(t, vm, `localStorage.clear()`)
	if len(store.m) != 1 || store.m["settings"] == "" {
		t.Errorf("after clear: %q", store.m)
	}
}

// Without a store, or before the app's database is open, using localStorage throws; having the global doesn't.
func TestLocalStorageWithoutAStore(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	vm, lines := nodeVM(t, t.TempDir())
	const try = `for (const f of [() => localStorage.getItem("a"), () => localStorage.a, () => { localStorage.a = 1 }, () => localStorage.length, () => localStorage.clear()]) {
		try { f(); __print("worked") } catch (e) { __print(e.message) }
	}
	__print(typeof localStorage)`
	run(t, vm, try)
	vm.App = app
	run(t, vm, try)
	closed := strings.Repeat("localStorage: the app's database isn't open yet. Use localStorage in a hook, a route or a job\n", 5) + "object\n"
	none := strings.Repeat("localStorage keeps its items in the app's key-value store, and this app has none: nothing provides kv/v1\n", 5) + "object\n"
	if got := strings.Join(*lines, "\n") + "\n"; got != closed+none {
		t.Errorf("got:\n%s", got)
	}
}
