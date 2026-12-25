package kv_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/extkit/js"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return kv.New() })
}

func newApp(t *testing.T) *tests.TestApp {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New()}, nil, nil); err != nil {
		t.Fatal(err)
	}
	return app
}

type settings struct {
	Title   string `json:"title"`
	Minutes int    `json:"minutes"`
}

// The typed functions, through the contract: values round-trip and a missing name is not found.
func TestValues(t *testing.T) {
	app := newApp(t)
	var s settings
	if found, err := kvv1.GetObject(app, "storytime/settings", &s); err != nil || found {
		t.Fatalf("missing: found=%v err=%v", found, err)
	}
	if err := kvv1.SetObject(app, "storytime/settings", settings{"Story Time", 10}); err != nil {
		t.Fatal(err)
	}
	if found, err := kvv1.GetObject(app, "storytime/settings", &s); err != nil || !found || s != (settings{"Story Time", 10}) {
		t.Fatalf("round trip: %+v found=%v err=%v", s, found, err)
	}
	if v, _, _ := kvv1.GetString(app, "storytime/settings"); v != `{"title":"Story Time","minutes":10}` {
		t.Fatalf("stored text: %s", v)
	}
	if err := kvv1.SetInt(app, "storytime/count", 42); err != nil {
		t.Fatal(err)
	}
	if n, found, err := kvv1.GetInt(app, "storytime/count"); err != nil || !found || n != 42 {
		t.Fatalf("int: %d %v %v", n, found, err)
	}
	if _, _, err := kvv1.GetInt(app, "storytime/settings"); err == nil {
		t.Fatal("an object read as a number")
	}
	l, err := kvv1.List(app, "storytime/")
	if err != nil || len(l) != 2 || l[0].Name != "storytime/count" || l[1].Name != "storytime/settings" {
		t.Fatalf("list: %+v %v", l, err)
	}
	for range 2 { // deleting twice is fine
		if err := kvv1.Delete(app, "storytime/count"); err != nil {
			t.Fatal(err)
		}
	}
	if _, found, err := kvv1.GetInt(app, "storytime/count"); err != nil || found {
		t.Fatalf("deleted value still there: %v", err)
	}
	if err := kvv1.SetString(app, "", "x"); !errors.Is(err, kvv1.ErrInvalidName) {
		t.Errorf("no name: %v", err)
	}
	if err := kvv1.SetString(app, "big", strings.Repeat("x", 1<<20+1)); !errors.Is(err, kvv1.ErrTooLarge) {
		t.Errorf("too large: %v", err)
	}
}

// Any string comes back as it was: SQLite's JSON column would turn "007" into 7.
func TestStringsAsTheyAre(t *testing.T) {
	app := newApp(t)
	for _, v := range []string{"", " ", "hello", "42", "-1", "007", "+1", "1.0", "1.50", "1e3", " 5 ", ".5", "9223372036854775808",
		"1e999", "0x10", "null", "true", `"quoted"`, `{"a": 1}`, "ünïcode", "Infinity", "0\x001"} {
		for range 2 { // new, then replaced
			if err := kvv1.SetString(app, "v", v); err != nil {
				t.Fatalf("%q: %v", v, err)
			}
			if got, found, err := kvv1.GetString(app, "v"); err != nil || !found || got != v {
				t.Errorf("%q came back as %q (found %v, %v)", v, got, found, err)
			}
		}
	}
}

// The store is flat: a name is the _params row's id, whatever it looks like.
func TestFlat(t *testing.T) {
	app := newApp(t)
	for _, name := range []string{"plain", "_ext/secret", "kv:x", "has space", "100%_"} {
		if err := kvv1.SetString(app, name, "v"); err != nil {
			t.Fatalf("%q: %v", name, err)
		}
		p := &core.Param{}
		if err := app.ModelQuery(p).Model(name, p); err != nil {
			t.Errorf("no _params row %q: %v", name, err)
		}
	}
	if l, err := kvv1.List(app, "100%"); err != nil || len(l) != 1 {
		t.Errorf("list 100%%: %+v %v", l, err)
	}
	if l, err := kvv1.List(app, ""); err != nil || len(l) < 6 { // PocketBase's settings row too
		t.Errorf("list: %+v %v", l, err)
	}

	// PocketBase's own settings are a value like any other: changing them takes effect, deleting them is refused
	var ps map[string]any
	if found, err := kvv1.GetObject(app, "settings", &ps); err != nil || !found {
		t.Fatalf("settings: %v %v", found, err)
	}
	ps["meta"].(map[string]any)["appName"] = "Renamed"
	if err := kvv1.SetObject(app, "settings", ps); err != nil {
		t.Fatal(err)
	}
	if got := app.Settings().Meta.AppName; got != "Renamed" {
		t.Errorf("app name %q", got)
	}
	if err := kvv1.SetString(app, "settings", "oops"); err == nil {
		t.Error("stored settings PocketBase can't load")
	}
	if err := app.ReloadSettings(); err != nil || app.Settings().Meta.AppName != "Renamed" {
		t.Errorf("after a refused value: %q %v", app.Settings().Meta.AppName, err)
	}
	if err := kvv1.Delete(app, "settings"); err == nil {
		t.Error("deleted PocketBase's settings")
	}
}

// memory is another kv/v1 provider.
type memory struct{ m map[string]string }

func (memory) Name() string { return "memory" }
func (memory) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("kv/v1")}
}
func (p memory) Register(app core.App, _ extkit.Config) error {
	kvv1.Contract.Provide(app, p)
	return nil
}
func (p memory) Get(_ context.Context, name string) (string, bool, error) {
	v, ok := p.m[name]
	return v, ok, nil
}
func (p memory) Set(_ context.Context, name, value string) error {
	p.m[name] = value
	return nil
}
func (p memory) Delete(_ context.Context, name string) error {
	delete(p.m, name)
	return nil
}
func (memory) List(context.Context, string) ([]kvv1.Entry, error) { return nil, nil }

// With another provider, every read and write goes to it and none to _params; with none, they fail.
func TestAnotherProvider(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	other := memory{map[string]string{}}
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), other}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := kvv1.SetInt(app, "x", 1); err != nil {
		t.Fatal(err)
	}
	if n, found, err := kvv1.GetInt(app, "x"); err != nil || !found || n != 1 || other.m["x"] != "1" {
		t.Fatalf("other provider: %d %v %v %v", n, found, err, other.m)
	}
	if err := app.ModelQuery(&core.Param{}).Model("x", &core.Param{}); err == nil {
		t.Fatal("written to _params too")
	}

	none, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer none.Cleanup()
	if _, err := extkit.Setup(none, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := kvv1.GetString(none, "x"); !errors.Is(err, kvv1.ErrNoProvider) {
		t.Fatalf("no provider: %v", err)
	}
}

// The store has a value's dates, and refuses an empty name.
func TestStore(t *testing.T) {
	app := newApp(t)
	s, ctx := kvv1.Contract.Must(app), context.Background()
	if err := s.Set(ctx, "a/b", `[1, 2]`); err != nil {
		t.Fatal(err)
	}
	if l, err := s.List(ctx, "a/"); err != nil || len(l) != 1 || l[0].Value != `[1, 2]` || l[0].Created.IsZero() || l[0].Updated.IsZero() {
		t.Fatalf("list: %+v %v", l, err)
	}
	if err := s.Set(ctx, "", "x"); !errors.Is(err, kvv1.ErrInvalidName) {
		t.Fatalf("no name: %v", err)
	}
	if err := s.Set(ctx, "big", strings.Repeat("x", 1<<20+1)); !errors.Is(err, kvv1.ErrTooLarge) {
		t.Fatalf("too large: %v", err)
	}
}

// Only code in the app reaches the store: a superuser has no route to it, and there's no scope, tool or command for it.
func TestNotServed(t *testing.T) {
	factory := func(t testing.TB) *tests.TestApp {
		app, err := tests.NewTestApp()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := extkit.Setup(app, []extkit.Extension{kv.New()}, nil, nil); err != nil {
			t.Fatal(err)
		}
		_ = kvv1.SetInt(app, "seed", 1)
		return app
	}
	app := newApp(t)
	su, err := app.FindAuthRecordByEmail(core.CollectionNameSuperusers, "test@example.com")
	if err != nil {
		t.Fatal(err)
	}
	tok, err := su.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	for _, url := range []string{"/api/_c/kv/v1", "/api/_c/kv/v1/get?name=seed"} {
		(&tests.ApiScenario{Name: url, Method: http.MethodGet, URL: url, Headers: map[string]string{"Authorization": tok},
			ExpectedStatus: 404, ExpectedContent: []string{`"status":404`}, TestAppFactory: factory}).Test(t)
	}
	for _, w := range extkit.Wires() {
		if w.ID == "kv/v1" {
			t.Error("kv/v1 has operations")
		}
	}
}

const hooks = `onRecordCreate((e) => {
  const missing = $kv.get("js/none")
  $kv.set("js/settings", { title: "Story Time", minutes: 10, voices: ["alloy"] })
  const back = $kv.get("js/settings")
  const fromGo = $kv.get("go/value")
  $kv.set("js/n", 42)
  const names = $kv.list("js/").map((x) => x.name)
  $kv.delete("js/n")
  let noName = ""
  try { $kv.set("", 1) } catch (err) { noName = String(err) }
  e.record.set("result", JSON.stringify({ missing, back, fromGo, names, after: $kv.get("js/n"), noName,
    empty: $kv.get("go/empty"), text: $kv.get("go/text"), listed: $kv.list("go/") }))
  e.next()
}, "probes")
`

// $kv in pb_hooks: values round-trip through JSON, a missing name is null, Go and JS see the same store.
func TestJS(t *testing.T) {
	app := newApp(t)
	c := core.NewBaseCollection("probes")
	c.Fields.Add(&core.TextField{Name: "result", Max: 10000})
	if err := app.Save(c); err != nil {
		t.Fatal(err)
	}
	if err := kvv1.SetObject(app, "go/value", map[string]bool{"ok": true}); err != nil {
		t.Fatal(err)
	}
	_ = kvv1.SetString(app, "go/empty", "")
	_ = kvv1.SetString(app, "go/text", "not JSON")
	dir := filepath.Join(t.TempDir(), "pb_hooks")
	_ = os.MkdirAll(dir, 0o755)
	if err := os.WriteFile(filepath.Join(dir, "main.pb.js"), []byte(hooks), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := jsvm.Register(app, jsvm.Config{HooksDir: dir, OnInit: func(rt js.Runtime) { kv.New().BindJS(app, rt) }}); err != nil {
		t.Fatal(err)
	}
	if err := app.OnBootstrap().Trigger(&core.BootstrapEvent{App: app}, func(*core.BootstrapEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	r := core.NewRecord(c)
	if err := app.Save(r); err != nil {
		t.Fatal(err)
	}
	var out struct {
		Missing any
		Back    settings
		FromGo  map[string]bool
		Names   []string
		After   any
		NoName  string
		Empty   any
		Text    any
		Listed  []struct {
			Name  string
			Value any
		}
	}
	if err := json.Unmarshal([]byte(r.GetString("result")), &out); err != nil {
		t.Fatalf("result %q: %v", r.GetString("result"), err)
	}
	if out.Missing != nil || out.Back != (settings{"Story Time", 10}) || !out.FromGo["ok"] ||
		strings.Join(out.Names, ",") != "js/n,js/settings" || out.After != nil || !strings.Contains(out.NoName, "needs a name") {
		t.Fatalf("from JS: %+v", out)
	}
	if out.Empty != "" || out.Text != "not JSON" || len(out.Listed) != 3 || out.Listed[1].Value != "not JSON" {
		t.Fatalf("Go's strings from JS: %+v", out)
	}
	var s struct {
		Voices []string `json:"voices"`
	}
	if found, err := kvv1.GetObject(app, "js/settings", &s); err != nil || !found || len(s.Voices) != 1 {
		t.Fatalf("JS's value from Go: %+v %v %v", s, found, err)
	}
}

// Upgrading: rows named kv:<name> get their plain names, and the rows three extensions kept before kv/v1 get theirs.
// A name that's taken keeps its row.
func TestPlainNames(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	created := "2026-11-22 10:00:00.000Z"
	for id, v := range map[string]string{
		"kv:storytime/settings": `{"n":1}`, "kv:_billing/settings": `{"n":2}`,
		"kv:settings": `{"mine":true}`, "kv:taken": `"old"`, "taken": `"new"`, "kv:": `0`, "KV:other": `1`,
		"llm": `{"n":3}`, "kv:llm": `"a user's own"`, // never moved: the first row becomes _llm/settings, then this is llm
		"bulkmail": `{"stale":true}`, "kv:_bulkmail/settings": `{"n":4}`, // moved, with a leftover
	} {
		if _, err := app.DB().NewQuery("INSERT INTO _params (id, value, created, updated) VALUES ({:id}, {:v}, {:c}, {:c})").
			Bind(dbx.Params{"id": id, "v": v, "c": created}).Execute(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New()}, nil, nil); err != nil {
		t.Fatal(err)
	}
	all, err := kvv1.List(app, "")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, e := range all {
		if e.Name != "settings" {
			got[e.Name] = e.Value
			if want, _ := types.ParseDateTime(created); !e.Created.Equal(want.Time()) || !e.Updated.Equal(want.Time()) {
				t.Errorf("%s: times changed: %v %v", e.Name, e.Created, e.Updated)
			}
		}
	}
	want := map[string]string{
		"storytime/settings": `{"n":1}`, "_billing/settings": `{"n":2}`,
		"kv:settings": `{"mine":true}`, "kv:taken": `"old"`, "taken": `"new"`, "kv:": `0`, "KV:other": `1`,
		"_llm/settings": `{"n":3}`, "llm": `"a user's own"`, "_bulkmail/settings": `{"n":4}`,
	}
	if !maps.Equal(got, want) {
		t.Errorf("rows after upgrading:\n got %v\nwant %v", got, want)
	}
	if app.Settings().Meta.AppName == "" || app.ReloadSettings() != nil {
		t.Error("PocketBase's settings changed")
	}
}

// The rename also happens in an app that registers extensions one by one, and before the app's own bootstrap hooks,
// whenever they were bound.
func TestPlainNamesFirst(t *testing.T) {
	seed := func(t *testing.T) string {
		app, err := tests.NewTestApp()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(app.Cleanup)
		if _, err := app.DB().NewQuery(`INSERT INTO _params (id, value) VALUES ('kv:my/settings', '"kept"')`).Execute(); err != nil {
			t.Fatal(err)
		}
		return app.DataDir()
	}
	for name, register := range map[string]func(core.App) error{
		"Setup": func(app core.App) error {
			_, err := extkit.Setup(app, []extkit.Extension{kv.New()}, nil, nil)
			return err
		},
		"MustRegister": func(app core.App) error { extkit.MustRegister(app, kv.New()); return nil },
	} {
		t.Run(name, func(t *testing.T) {
			app := core.NewBaseApp(core.BaseAppConfig{DataDir: seed(t)})
			if err := register(app); err != nil {
				t.Fatal(err)
			}
			var got string
			app.OnBootstrap().BindFunc(func(e *core.BootstrapEvent) error {
				if err := e.Next(); err != nil {
					return err
				}
				_, err := kvv1.GetObject(e.App, "my/settings", &got)
				return err
			})
			if err := app.Bootstrap(); err != nil {
				t.Fatal(err)
			}
			defer app.ResetBootstrapState()
			if got != "kept" {
				t.Fatalf("read %q in a bootstrap hook", got)
			}
		})
	}
}

// Given a transaction's app, reads and writes are part of the transaction.
func TestTransaction(t *testing.T) {
	app := newApp(t)
	if err := kvv1.SetInt(app, "gone", 1); err != nil {
		t.Fatal(err)
	}
	for _, fail := range []error{errors.New("undo"), nil} {
		done := make(chan error, 1)
		go func() {
			done <- app.RunInTransaction(func(tx core.App) error {
				if err := kvv1.SetInt(tx, "n", 1); err != nil {
					return err
				}
				if n, found, err := kvv1.GetInt(tx, "n"); err != nil || !found || n != 1 {
					t.Errorf("read inside: %d %v %v", n, found, err)
				}
				if l, err := kvv1.List(tx, "n"); err != nil || len(l) != 1 {
					t.Errorf("list inside: %+v %v", l, err)
				}
				if err := kvv1.Delete(tx, "gone"); err != nil {
					return err
				}
				return fail
			})
		}()
		select {
		case err := <-done:
			if !errors.Is(err, fail) {
				t.Fatal(err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("hung")
		}
		_, n, _ := kvv1.GetInt(app, "n")
		_, gone, _ := kvv1.GetInt(app, "gone")
		if committed := fail == nil; n != committed || gone == committed {
			t.Fatalf("after (error %v): n stored %v, gone still there %v", fail, n, gone)
		}
	}
}

// $kv is part of the transaction its caller runs in: a runInTransaction callback's (sync, async, nested, in a function Go
// calls back) or a hook's. A call outside it isn't, even while one is open.
func TestJSTransaction(t *testing.T) {
	app := newApp(t)
	c := core.NewBaseCollection("probes")
	c.Fields.Add(&core.TextField{Name: "result", Max: 10000})
	if err := app.Save(c); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "pb_hooks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.pb.js"), []byte(`
		const add = (tx, result) => tx.save(new Record(tx.findCollectionByNameOrId("probes"), { result }))
		const undo = (n) => { if (n === "undone") throw new Error("undo") }
		const expectUndo = (err) => { if (!String(err).includes("undo")) throw err }
		const refused = (name, f) => {
			try { f() } catch (err) {
				if (String(err).includes("outside the transaction")) return
				throw err
			}
			throw new Error(name + " wasn't refused")
		}
		onRecordCreateExecute((e) => {
			$kv.set("hook/" + e.record.get("result"), 1)
			e.next()
		}, "probes")
		const tasks = {
			sync(n) { $app.runInTransaction((tx) => {
				add(tx, n)
				$kv.set("sync/" + n, 1)
				if ($kv.get("sync/" + n) !== 1 || $kv.list("sync/" + n).length !== 1) throw new Error("not read back")
				$kv.set("sync/gone", 1); $kv.delete("sync/gone")
				undo(n)
			}) },
			async async(n) { await $app.runInTransaction.async(async (tx) => {
				await sleep.async(5)
				$kv.set("async/" + n, 1)
				await new Promise((done) => setTimeout(done, 5))
				$kv.set("timer/" + n, 1)
				undo(n)
			}) },
			nested(n) { $app.runInTransaction((tx) => {
				tx.runInTransaction((tx2) => { $kv.set("inner/" + n, 1) })
				$kv.set("outer/" + n, 1)
				undo(n)
			}) },
			callback(n) { $app.runInTransaction((tx) => {
				callMe(() => { $kv.set("callback/" + n, 1) })
				undo(n)
			}) },
			aux(n) { $app.auxRunInTransaction((tx) => { $kv.set("aux/" + n, 1); $app.save(new Record($app.findCollectionByNameOrId("probes"), { result: "aux" + n })) }) },
			auxInside(n) { $app.runInTransaction((tx) => {
				$app.auxRunInTransaction(() => { $kv.set("auxInside/" + n, 1) })
				undo(n)
			}) },
			ownContext(n) { $app.runInTransaction((tx) => {
				withCtx(new TimeoutContext(5), "ctx/" + n)
				undo(n)
			}) },
		}
		cronAdd("run", "0 0 1 1 *", async () => {
			for (const n of ["kept", "undone"]) {
				for (const name of Object.keys(tasks)) {
					try { await tasks[name](n) } catch (err) { try { expectUndo(err) } catch (_) { throw new Error(name + ": " + err) } }
				}
			}

			// outside, while a transaction is open
			let seen, opened
			const open = new Promise((r) => { opened = r })
			const tx = $app.runInTransaction.async(async () => { $kv.set("overlap", 1); opened(); await sleep.async(50) })
			await open
			seen = $kv.get("overlap")
			await tx
			if (seen !== null || $kv.get("overlap") !== 1) throw new Error("overlap: saw " + seen)

			// left behind by a callback: runs once the transaction is over, so outside it
			let later
			$app.runInTransaction(() => { later = sleep.async(30).then(() => $kv.set("later", 1)) })
			await later

			// a context made in a transaction doesn't keep it
			let ctx
			$app.runInTransaction(() => { ctx = new TimeoutContext(5); withCtx(ctx, "ctx/first") })
			withCtx(ctx, "ctx/second")

			// a write through the app outside the transaction, which would hang
			$app.runInTransaction((tx) => {
				const r = new Record(tx.findCollectionByNameOrId("probes"), { result: "x" })
				refused("save", () => $app.save(r))
				refused("runInTransaction", () => $app.runInTransaction(() => {}))
				refused("delete", () => $app.delete(r))
				if ($app.findCollectionByNameOrId("probes").name !== "probes") throw new Error("reads must work")
				tx.save(r)
			})
			$app.save(new Record($app.findCollectionByNameOrId("probes"), { result: "after" }))
			$kv.set("done", 1)
		})`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := jsvm.Register(app, jsvm.Config{HooksDir: dir, OnInit: func(rt js.Runtime) {
		kv.New().BindJS(app, rt)
		_ = rt.Set("callMe", js.Blocking{Funcs: func(f func() error) error { return f() }})
		_ = rt.Set("withCtx", js.Blocking{Funcs: func(ctx context.Context, name string) error {
			return kvv1.SetString(extkit.AppFor(ctx, app), name, "1")
		}})
	}}); err != nil {
		t.Fatal(err)
	}
	if err := app.OnBootstrap().Trigger(&core.BootstrapEvent{App: app}, func(*core.BootstrapEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	ran := make(chan struct{})
	go func() {
		defer close(ran)
		for _, j := range app.Cron().Jobs() {
			if j.Id() == "run" {
				j.Run()
			}
		}
	}()
	select {
	case <-ran:
	case <-time.After(20 * time.Second):
		t.Fatal("hung")
	}
	l, err := kvv1.List(app, "")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range l {
		if e.Name != "settings" {
			names = append(names, e.Name)
		}
	}
	want := "async/kept,aux/kept,aux/undone,auxInside/kept,callback/kept,ctx/first,ctx/kept,ctx/second,done," +
		"hook/after,hook/auxkept,hook/auxundone,hook/kept,hook/x,inner/kept,later,outer/kept,overlap,sync/kept,timer/kept"
	if got := strings.Join(names, ","); got != want {
		t.Fatalf("stored\n%s, want\n%s", got, want)
	}
}

// A call lasts no longer than its app's context allows, even a write that waits for its own caller's transaction.
func TestTimeLimit(t *testing.T) {
	app := newApp(t)
	done := make(chan error, 1)
	go func() {
		done <- app.RunInTransaction(func(core.App) error {
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			return kvv1.SetInt(app.WithContext(ctx), "n", 1) // the outer app: it can't finish
		})
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %v, want the deadline", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("hung")
	}
	if err := kvv1.SetInt(app, "n", 2); err != nil {
		t.Fatal(err)
	}
}
