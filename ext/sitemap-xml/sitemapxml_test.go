package sitemapxml

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	robotstxtv1 "pocketone.dev/ext/contracts/robotstxt/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	sitemapxmlv1 "pocketone.dev/ext/contracts/sitemapxml/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
)

func newApp(t *testing.T, public string, setup func(app core.App), more ...extkit.Extension) (*tests.TestApp, http.Handler) {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if public == "" {
		public = t.TempDir()
	}
	if _, err := extkit.Setup(app, append([]extkit.Extension{kv.New(), New(Config{PublicDir: public})}, more...), nil, nil); err != nil {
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

func get(t *testing.T, h http.Handler, method, p string) (int, string, http.Header) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, p, nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String(), rec.Header()
}

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func locs(body string) []string {
	var out []string
	for _, part := range strings.Split(body, "<loc>")[1:] {
		out = append(out, strings.SplitN(part, "</loc>", 2)[0])
	}
	return out
}

func TestEmptyIs404(t *testing.T) {
	app, h := newApp(t, "", nil)
	if code, _, _ := get(t, h, http.MethodGet, "/sitemap.xml"); code != http.StatusNotFound {
		t.Errorf("no URLs: %d", code)
	}
	b, _ := sitemapxmlv1.Contract.Of(app)
	ev := &core.RequestEvent{}
	ev.Request = httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	if b.Listed(ev) {
		t.Error("listed with no URLs")
	}
}

func TestSources(t *testing.T) {
	public := t.TempDir()
	write(t, public, map[string]string{
		"index.html": "", "about.html": "", "docs/index.html": "", "docs/a.htm": "", "404.html": "",
		"app.js": "", ".hidden/x.html": "", "_drafts/y.html": "", "account/me.html": "",
	})
	when := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	_, h := newApp(t, public, func(app core.App) {
		robotstxtv1.Private(app, "/account", "test")
		sitemapxmlv1.Add(app, sitemapxmlv1.Source{Name: "test", Entries: func(e *core.RequestEvent) ([]sitemapxmlv1.Entry, error) {
			return []sitemapxmlv1.Entry{{Path: "/blog/a&b", LastMod: when}, {Path: "/about.html"}, {Loc: "https://cdn.example/x"}, {Loc: "ftp://nope"}}, nil
		}})
	})
	code, body, hdr := get(t, h, http.MethodGet, "/sitemap.xml")
	if code != http.StatusOK || !strings.HasPrefix(hdr.Get("Content-Type"), "application/xml") {
		t.Fatalf("%d %v\n%s", code, hdr, body)
	}
	got := strings.Join(locs(body), " ")
	want := "https://example.com/about.html https://example.com/docs/a.htm https://example.com/docs/ https://example.com/ https://example.com/blog/a&amp;b https://cdn.example/x"
	if got != want {
		t.Errorf("locs\n%s\nwant\n%s", got, want)
	}
	if !strings.Contains(body, "<lastmod>2026-12-01T10:00:00Z</lastmod>") || !strings.HasPrefix(body, "<?xml") {
		t.Errorf("body:\n%s", body)
	}
}

func TestSettingsAndNoIndex(t *testing.T) {
	public := t.TempDir()
	write(t, public, map[string]string{"index.html": ""})
	app, h := newApp(t, public, nil)
	sec, _ := settingsv1.SectionOf(app, Name)
	v, _ := json.Marshal(Settings{SkipPublic: true, URLs: "/pricing\nhttps://other.example/p\n"})
	if _, err := sec.(settingsv1.Saver).Save(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	if _, body, _ := get(t, h, http.MethodGet, "/sitemap.xml"); strings.Join(locs(body), " ") != "https://example.com/pricing https://other.example/p" {
		t.Errorf("settings:\n%s", body)
	}

	// a robots.txt provider that says the app isn't to be indexed empties the sitemap
	_, h2 := newApp(t, public, nil, noIndexExt{})
	if code, _, _ := get(t, h2, http.MethodGet, "/sitemap.xml"); code != http.StatusNotFound {
		t.Errorf("not indexable: %d", code)
	}
}

type noIndex struct{}

type noIndexExt struct{}

func (noIndexExt) Name() string { return "test-robots" }
func (noIndexExt) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("robotstxt/v1")}
}
func (noIndexExt) Register(app core.App, _ extkit.Config) error {
	robotstxtv1.Contract.Provide(app, noIndex{})
	return nil
}

func (noIndex) Build(*core.RequestEvent) (string, error) { return "", nil }
func (noIndex) Indexable() bool                          { return false }

func TestIndex(t *testing.T) {
	old := MaxURLs
	MaxURLs = 2
	defer func() { MaxURLs = old }()
	_, h := newApp(t, "", func(app core.App) {
		sitemapxmlv1.Add(app, sitemapxmlv1.Source{Name: "test", Entries: func(*core.RequestEvent) ([]sitemapxmlv1.Entry, error) {
			return []sitemapxmlv1.Entry{{Path: "/1"}, {Path: "/2"}, {Path: "/3"}}, nil
		}})
	})
	_, body, _ := get(t, h, http.MethodGet, "/sitemap.xml")
	if !strings.Contains(body, "<sitemapindex") || strings.Join(locs(body), " ") != "https://example.com/sitemap-1.xml https://example.com/sitemap-2.xml" {
		t.Fatalf("index:\n%s", body)
	}
	if _, body, _ := get(t, h, http.MethodGet, "/sitemap-2.xml"); strings.Join(locs(body), " ") != "https://example.com/3" {
		t.Errorf("part 2:\n%s", body)
	}
	if code, _, _ := get(t, h, http.MethodGet, "/sitemap-3.xml"); code != http.StatusNotFound {
		t.Errorf("part 3: %d", code)
	}
}

func TestAppsOwnFileWins(t *testing.T) {
	public := t.TempDir()
	write(t, public, map[string]string{"sitemap.xml": "<mine/>", "index.html": ""})
	app, h := newApp(t, public, func(app core.App) {
		app.OnServe().BindFunc(func(se *core.ServeEvent) error {
			se.Router.GET("/{path...}", apis.Static(os.DirFS(public), false))
			return se.Next()
		})
	})
	if _, body, _ := get(t, h, http.MethodGet, "/sitemap.xml"); body != "<mine/>" {
		t.Errorf("pb_public: %s", body)
	}
	b, _ := sitemapxmlv1.Contract.Of(app)
	if !b.Listed(nil) {
		t.Error("the app's own sitemap isn't listed")
	}
}

func TestBindJS(t *testing.T) {
	var app core.App
	_, h := newApp(t, "", func(a core.App) { app = a })
	vm := jsVM(t, func(rt js.Runtime) { BindJS(app, rt) })
	if _, err := vm.RunString(`
		$sitemapXml.add('/a')
		$sitemapXml.add(['/b', { path: '/c', lastmod: '2026-11-30' }])
		$sitemapXml.add((req) => [req.origin + '/d', '/e'])
		$sitemapXml.add(() => { throw new Error('nope') })
	`); err != nil {
		t.Fatal(err)
	}
	_, body, _ := get(t, h, http.MethodGet, "/sitemap.xml")
	if got := strings.Join(locs(body), " "); got != "https://example.com/a https://example.com/b https://example.com/c https://example.com/d https://example.com/e" {
		t.Errorf("js:\n%s", body)
	}
	if !strings.Contains(body, "<lastmod>2026-11-30T00:00:00Z</lastmod>") {
		t.Errorf("lastmod:\n%s", body)
	}
	if _, err := vm.RunString(`$sitemapXml.add({ lastmod: '2026-01-01' })`); err == nil {
		t.Error("an entry without a path was taken")
	}
}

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
