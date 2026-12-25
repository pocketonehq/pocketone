package llmstxt

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	llmstxtv1 "pocketone.dev/ext/contracts/llmstxt/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
)

// newApp registers the extension, runs setup (more routes, sections) and returns the app and its router.
func newApp(t *testing.T, setup func(app core.App), more ...extkit.Extension) (*tests.TestApp, http.Handler) {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if _, err := extkit.Setup(app, append([]extkit.Extension{kv.New(), New()}, more...), nil, nil); err != nil {
		t.Fatal(err)
	}
	if setup != nil {
		setup(app)
	}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	var h http.Handler
	if err := app.OnServe().Trigger(&core.ServeEvent{App: app, Router: r}, func(e *core.ServeEvent) error {
		h, err = e.Router.BuildMux()
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return app, h
}

func fetch(t *testing.T, h http.Handler, method string) (int, string, http.Header) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, llmstxtv1.Path, nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String(), rec.Header()
}

func TestSectionsMerge(t *testing.T) {
	_, h := newApp(t, func(app core.App) {
		app.Settings().Meta.AppName = "Acme Notes"
		llmstxtv1.Add(app, llmstxtv1.Section{Heading: "Docs", Content: "- [API](https://acme.example/api)"})
		llmstxtv1.Add(app, llmstxtv1.Section{Heading: "MCP", Render: func(e *core.RequestEvent) (string, error) {
			return "Connect to " + extkit.Origin(e) + "/mcp", nil
		}})
		llmstxtv1.Add(app, llmstxtv1.Section{Heading: " Docs ", Content: "- [Guide](https://acme.example/guide)\n"})
		llmstxtv1.Add(app, llmstxtv1.Section{Heading: "Empty", Content: "  "})
		llmstxtv1.Add(app, llmstxtv1.Section{Heading: "Broken", Source: "test", Render: func(*core.RequestEvent) (string, error) {
			return "", errors.New("boom")
		}})
	})
	code, body, hdr := fetch(t, h, http.MethodGet)
	want := "# Acme Notes\n\n" +
		"## Docs\n\n- [API](https://acme.example/api)\n\n- [Guide](https://acme.example/guide)\n\n" +
		"## MCP\n\nConnect to https://example.com/mcp\n"
	if code != http.StatusOK || body != want {
		t.Fatalf("%d\n%s\nwant\n%s", code, body, want)
	}
	if !strings.HasPrefix(hdr.Get("Content-Type"), "text/plain") || hdr.Get("Cache-Control") == "" {
		t.Errorf("headers: %v", hdr)
	}
	if code, _, _ := fetch(t, h, http.MethodHead); code != http.StatusOK {
		t.Errorf("HEAD: %d", code)
	}
	if code, body, _ := fetch(t, h, http.MethodPost); code == http.StatusOK {
		t.Errorf("POST answered: %s", body)
	}
}

func TestPreamble(t *testing.T) {
	app, h := newApp(t, func(app core.App) {
		app.Settings().Meta.AppName = "Acme"
		llmstxtv1.Add(app, llmstxtv1.Section{Heading: "MCP", Content: "x"})
	})
	sec, ok := settingsv1.SectionOf(app, Name)
	if !ok {
		t.Fatal("no settings section")
	}
	if sec.Info().Fields[0].Type != settingsv1.FieldTextarea {
		t.Errorf("preamble field: %+v", sec.Info().Fields)
	}
	save := func(preamble string) {
		t.Helper()
		v, _ := json.Marshal(Settings{Preamble: preamble})
		if _, err := sec.(settingsv1.Saver).Save(context.Background(), v); err != nil {
			t.Fatal(err)
		}
	}

	save("> Notes for teams.\n")
	var stored Settings
	if found, err := kvv1.GetObject(app, "_llms-txt/settings", &stored); err != nil || !found || stored.Preamble != "> Notes for teams.\n" {
		t.Errorf("kv/v1 _llms-txt/settings: %v %v %+v", found, err, stored)
	}
	if _, body, _ := fetch(t, h, http.MethodGet); body != "# Acme\n\n> Notes for teams.\n\n## MCP\n\nx\n" {
		t.Errorf("preamble:\n%s", body)
	}
	save("# Acme Notes, for agents\n\nRead the docs first.")
	if _, body, _ := fetch(t, h, http.MethodGet); body != "# Acme Notes, for agents\n\nRead the docs first.\n\n## MCP\n\nx\n" {
		t.Errorf("preamble with its own heading:\n%s", body)
	}
}

// The app's own llms.txt wins: a route, or a pb_public file served by the catch-all `pocketbase serve` adds.
func TestAppsOwnFileWins(t *testing.T) {
	_, h := newApp(t, func(app core.App) {
		app.OnServe().BindFunc(func(se *core.ServeEvent) error {
			se.Router.GET(llmstxtv1.Path, func(e *core.RequestEvent) error { return e.String(http.StatusOK, "# Mine\n") })
			return se.Next()
		})
	})
	if _, body, _ := fetch(t, h, http.MethodGet); body != "# Mine\n" {
		t.Errorf("route: %s", body)
	}

	public := t.TempDir()
	file := filepath.Join(public, "llms.txt")
	if err := os.WriteFile(file, []byte("# From pb_public\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, h2 := newApp(t, func(app core.App) {
		app.OnServe().BindFunc(func(se *core.ServeEvent) error {
			se.Router.GET("/{path...}", apis.Static(os.DirFS(public), false))
			return se.Next()
		})
	})
	if _, body, _ := fetch(t, h2, http.MethodGet); body != "# From pb_public\n" {
		t.Errorf("pb_public: %s", body)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if code, body, _ := fetch(t, h2, http.MethodGet); code != http.StatusOK || !strings.HasPrefix(body, "# ") {
		t.Errorf("no file: %d %s", code, body)
	}
}

type otherBuilder struct{}

func (otherBuilder) Build(*core.RequestEvent) (string, error) { return "other", nil }

// other is another extension providing llmstxt/v1 (serving it its own way).
type other struct{}

func (other) Name() string { return "other-llms-txt" }
func (other) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("llmstxt/v1")}
}
func (other) Register(app core.App, _ extkit.Config) error {
	llmstxtv1.Contract.Provide(app, otherBuilder{})
	return nil
}

// Another llmstxt/v1 provider serves the file itself; this extension's middleware stays out of its way.
func TestReplacedProviderServesNothing(t *testing.T) {
	_, h := newApp(t, nil, other{})
	if code, _, _ := fetch(t, h, http.MethodGet); code != http.StatusNotFound {
		t.Errorf("answered for another provider: %d", code)
	}
}

func TestBindJS(t *testing.T) {
	var app core.App
	_, h := newApp(t, func(a core.App) { app = a })
	vm := jsVM(t, func(rt js.Runtime) { BindJS(app, rt) })
	if _, err := vm.RunString(`
		$llmsTxt.add("Docs", "- [Guide](/guide)")
		$llmsTxt.add("Live", (req) => "Served from " + req.origin + req.path)
		$llmsTxt.add("Throws", () => { throw new Error("nope") })
	`); err != nil {
		t.Fatal(err)
	}
	_, body, _ := fetch(t, h, http.MethodGet)
	for _, want := range []string{"## Docs\n\n- [Guide](/guide)\n", "## Live\n\nServed from https://example.com/llms.txt\n"} {
		if !strings.Contains(body, want) {
			t.Errorf("lacks %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "Throws") {
		t.Errorf("a throwing section is in:\n%s", body)
	}
	for _, bad := range []string{`$llmsTxt.add("", "x")`, `$llmsTxt.add("Docs")`} {
		if _, err := vm.RunString(bad); err == nil {
			t.Errorf("%s should throw", bad)
		}
	}

	// a reload: a fresh VM runs pb_hooks again, and its sections replace the old VM's
	vm2 := jsVM(t, func(rt js.Runtime) { BindJS(app, rt) })
	if _, err := vm2.RunString(`$llmsTxt.add("Docs", "- [Guide](/guide)")`); err != nil {
		t.Fatal(err)
	}
	if _, body, _ := fetch(t, h, http.MethodGet); strings.Count(body, "/guide") != 1 || strings.Contains(body, "## Live") {
		t.Errorf("after reload:\n%s", body)
	}
}

// jsVM is an ext/jsvm VM set up by bind.
func jsVM(t testing.TB, bind func(js.Runtime)) *jsvm.VM {
	t.Helper()
	vm, err := jsvm.New(jsvm.VMConfig{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vm.Close)
	if err := vm.Run(func(rt js.Runtime) error { bind(rt); return nil }); err != nil {
		t.Fatal(err)
	}
	return vm
}
