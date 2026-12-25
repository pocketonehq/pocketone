package standard_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	_ "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/standard"
)

// newApp is a fresh single app the way the stock binary builds one: the set, then pb_hooks, then the seal, then
// bootstrap. It returns the app, its startup lines and its HTTP handler.
func newApp(t *testing.T, set *standard.Set, hooks map[string]string) (*pocketbase.PocketBase, http.Handler) {
	t.Helper()
	dir := t.TempDir()
	hooksDir := filepath.Join(dir, "pb_hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, src := range hooks {
		if err := os.WriteFile(filepath.Join(hooksDir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: filepath.Join(dir, "pb_data"), HideStartBanner: true})
	if err := set.Register(app, jsvm.Config{HooksDir: hooksDir, HooksPoolSize: 1}); err != nil {
		t.Fatal(err)
	}
	if err := app.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = app.OnTerminate().Trigger(&core.TerminateEvent{App: app}, func(e *core.TerminateEvent) error {
			return e.App.ResetBootstrapState()
		})
	})
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.OnServe().Trigger(&core.ServeEvent{App: app, Router: r}, func(*core.ServeEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	mux, err := r.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	return app, mux
}

func get(t *testing.T, h http.Handler, path string) (int, string, http.Header) {
	return do(t, h, http.MethodGet, path)
}

func do(t *testing.T, h http.Handler, method, path string) (int, string, http.Header) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)))
	b, _ := io.ReadAll(rec.Body)
	return rec.Code, string(b), rec.Header()
}

func TestEveryAppHasTheStandardSet(t *testing.T) {
	hooks := map[string]string{"probe.pb.js": `$app.store().set("js", typeof $mcp + "," + typeof $apiTokens + "," + typeof $bulkmail)`}
	app, h := newApp(t, standard.New(), hooks)

	if got := app.Store().Get("js"); got != "object,object,object" {
		t.Fatalf("pb_hooks globals: %v", got)
	}
	code, _, hdr := do(t, h, http.MethodPost, "/mcp")
	if code != http.StatusUnauthorized || !strings.Contains(hdr.Get("WWW-Authenticate"), "resource_metadata") {
		t.Fatalf("/mcp: %d %q", code, hdr.Get("WWW-Authenticate"))
	}
	if code, body, _ := get(t, h, "/.well-known/oauth-authorization-server"); code != 200 || !strings.Contains(body, "authorization_endpoint") {
		t.Fatalf("oauth metadata: %d %s", code, body)
	}
}

func TestStartupLines(t *testing.T) {
	set := standard.New()
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: t.TempDir(), HideStartBanner: true})
	plan, err := set.Prepare(app, nil)
	if err != nil {
		t.Fatal(err)
	}
	lines, err := set.Finish(app, plan)
	if err != nil {
		t.Fatal(err)
	}
	// on, in dependency order: oauth-server keeps its signing key in kv/v1 and issues through api-tokens, so it comes
	// after both
	on := lines[0]
	if !strings.HasPrefix(on, "standard: on: settings, templates, cache, ") || !strings.Contains(on, "deploy") ||
		!strings.Contains(on, ", kv, ") || strings.Index(on, " oauth-server,") < strings.Index(on, " kv,") ||
		strings.Index(on, " oauth-server,") < strings.Index(on, " api-tokens,") {
		t.Fatalf("lines %q", lines)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "api-tokens/v1 ← api-tokens") {
		t.Fatalf("lines %q", lines)
	}
}

// Without a provider of kv/v1, the extensions that keep their settings there are off, and the startup lines say why.
func TestKVOffTurnsItsUsersOff(t *testing.T) {
	set := standard.New()
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: t.TempDir(), HideStartBanner: true})
	plan, err := set.Prepare(app, func(name string) extkit.Config {
		if name == "kv" {
			return extkit.Config{{"enabled": false}}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	lines, err := set.Finish(app, plan)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(lines, "\n")
	t.Log(all)
	for _, name := range []string{"access", "api-url", "llms-txt", "robots-txt", "sitemap-xml", "bulkmail", "ses", "llm", "llm-search", "oauth-server"} {
		if strings.Contains(lines[0]+",", " "+name+",") {
			t.Errorf("%s is on without kv/v1", name)
		}
	}
	if !strings.Contains(all, "kv/v1") {
		t.Error("no line says kv/v1 is missing")
	}
}

func TestRemotesOffTurnsDeployOff(t *testing.T) {
	set := standard.New()
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: t.TempDir(), HideStartBanner: true})
	layers := func(name string) extkit.Config {
		if name == "remotes" {
			return extkit.Config{{"enabled": false}}
		}
		return nil
	}
	plan, err := set.Prepare(app, layers)
	if err != nil {
		t.Fatal(err)
	}
	lines, err := set.Finish(app, plan)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(lines, "\n")
	for _, want := range []string{"remotes off: enabled: false", "deploy off: needs remote/v1, which nothing provides"} {
		if !strings.Contains(all, want) {
			t.Fatalf("missing %q in\n%s", want, all)
		}
	}
	if strings.Contains(lines[0], "deploy") || !strings.Contains(lines[0], "mcp") {
		t.Fatalf("on: %s", lines[0])
	}
}

func TestMembersCantBeRemoved(t *testing.T) {
	set := standard.New()
	set.Litestream = nil
	_, err := set.Prepare(pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: t.TempDir()}), nil)
	if err == nil || !strings.Contains(err.Error(), "Set.Litestream is nil; members can be reconfigured, not removed") {
		t.Fatalf("err = %v", err)
	}
}

type extra struct{ name string }

func (e extra) Name() string { return e.name }
func (e extra) Register(app core.App, _ extkit.Config) error {
	app.Store().Set("extra:"+e.name, true)
	return nil
}

func TestExtras(t *testing.T) {
	set := standard.New().Add(extra{"hello"})
	app, _ := newApp(t, set, nil)
	if app.Store().Get("extra:hello") != true {
		t.Fatal("extra didn't register")
	}

	dup := standard.New().Add(extra{"litestream"})
	_, err := dup.Prepare(pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: t.TempDir()}), nil)
	if err == nil || !strings.Contains(err.Error(), `two extensions are named "litestream"`) {
		t.Fatalf("err = %v", err)
	}
}

// limitsHook takes some 100 MB of JS memory: over the engine's default limit, 64 MiB.
const limitsHook = `
routerAdd("GET", "/limits", (e) => {
	try {
		const a = []
		for (let i = 0; i < 100; i++) a.push(new Uint8Array(1 << 20))
		return e.string(200, "took " + a.length + " MB")
	} catch (err) { return e.string(200, String(err)) }
})`

// The one app of its process has no JS limits, as on PocketBase's engine, except those it sets.
func TestSingleAppHasNoJSLimits(t *testing.T) {
	_, h := newApp(t, standard.New(), map[string]string{"limits.pb.js": limitsHook})
	if code, body, _ := get(t, h, "/limits"); code != 200 || body != "took 100 MB" {
		t.Fatalf("%d %.200s", code, body)
	}
}
