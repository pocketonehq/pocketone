package robotstxt

import (
	"context"
	"encoding/json"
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
	robotstxtv1 "pocketone.dev/ext/contracts/robotstxt/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	sitemapxmlv1 "pocketone.dev/ext/contracts/sitemapxml/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
)

func newApp(t *testing.T, setup func(app core.App), more ...extkit.Extension) (*tests.TestApp, http.Handler) {
	t.Helper()
	return newAppWith(t, nil, setup, more...)
}

// newAppWith is newApp with a host's settings layers for this extension.
func newAppWith(t *testing.T, layer extkit.Config, setup func(app core.App), more ...extkit.Extension) (*tests.TestApp, http.Handler) {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if _, err := extkit.Setup(app, append([]extkit.Extension{kv.New(), New()}, more...), func(name string) extkit.Config {
		if name == Name {
			return layer
		}
		return nil
	}, nil); err != nil {
		t.Fatal(err)
	}
	if setup != nil {
		setup(app)
	}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	r.GET("/page", func(e *core.RequestEvent) error { return e.String(http.StatusOK, "hi") })
	r.GET("/account/settings", func(e *core.RequestEvent) error { return e.String(http.StatusOK, "mine") })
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

// form is the page as it opens.
func form(t *testing.T, app core.App) Form {
	t.Helper()
	sec, ok := settingsv1.SectionOf(app, Name)
	if !ok {
		t.Fatal("no settings section")
	}
	raw, err := sec.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var f Form
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func saveForm(app core.App, f Form) error {
	sec, _ := settingsv1.SectionOf(app, Name)
	v, _ := json.Marshal(f)
	_, err := sec.(settingsv1.Saver).Save(context.Background(), v)
	return err
}

// save opens the page, makes change and saves.
func save(t *testing.T, app core.App, change func(f *Form)) {
	t.Helper()
	f := form(t, app)
	change(&f)
	if err := saveForm(app, f); err != nil {
		t.Fatal(err)
	}
}

func TestDefault(t *testing.T) {
	_, h := newApp(t, nil)
	code, body, hdr := get(t, h, http.MethodGet, "/robots.txt")
	if code != http.StatusOK || body != "User-agent: *\nContent-Signal: search=yes, ai-input=yes, ai-train=no\nDisallow: /_/\n" {
		t.Fatalf("%d\n%s", code, body)
	}
	if !strings.HasPrefix(hdr.Get("Content-Type"), "text/plain") || hdr.Get("Cache-Control") == "" {
		t.Errorf("headers: %v", hdr)
	}
	if code, _, _ := get(t, h, http.MethodHead, "/robots.txt"); code != http.StatusOK {
		t.Errorf("HEAD: %d", code)
	}
	if code, _, _ := get(t, h, http.MethodPost, "/robots.txt"); code == http.StatusOK {
		t.Error("POST answered")
	}
	if _, _, hdr := get(t, h, http.MethodGet, "/page"); hdr.Get("X-Robots-Tag") != "" {
		t.Errorf("an ordinary page is noindex: %v", hdr)
	}
}

func TestRulesSettingsAndPrivate(t *testing.T) {
	app, h := newApp(t, func(app core.App) {
		robotstxtv1.Add(app, robotstxtv1.Rule{Disallow: "/mcp", Source: "mcp"})
		robotstxtv1.Add(app, robotstxtv1.Rule{UserAgent: "Googlebot", Allow: "/api/files/"})
		robotstxtv1.Add(app, robotstxtv1.Rule{Sitemap: "https://cdn.example/s.xml"})
		robotstxtv1.Add(app, robotstxtv1.Rule{Disallow: "/mcp"}) // a duplicate
	})
	save(t, app, func(f *Form) {
		f.Private, f.Disallow, f.AITraining = "/account\n\n  /admin/ ", "/search", AIBlock
	})

	_, body, _ := get(t, h, http.MethodGet, "/robots.txt")
	want := "User-agent: *\nContent-Signal: search=yes, ai-input=yes, ai-train=no\nDisallow: /_/\nDisallow: /mcp\nDisallow: /account\nDisallow: /admin/\nDisallow: /search\n\n" +
		"User-agent: Googlebot\nAllow: /api/files/\n\n" +
		"User-agent: GPTBot\nUser-agent: ClaudeBot\nUser-agent: Google-Extended\nUser-agent: Applebot-Extended\n" +
		"User-agent: CCBot\nUser-agent: Bytespider\nUser-agent: meta-externalagent\nDisallow: /\n\n" +
		"Sitemap: https://cdn.example/s.xml\n"
	if body != want {
		t.Fatalf("got\n%s\nwant\n%s", body, want)
	}
	if got := robotstxtv1.PrivatePrefixes(app); strings.Join(got, ",") != "/account,/admin/" {
		t.Errorf("private: %v", got)
	}
	if _, _, hdr := get(t, h, http.MethodGet, "/account/settings"); hdr.Get("X-Robots-Tag") == "" {
		t.Error("a private page isn't noindex")
	}
	if _, _, hdr := get(t, h, http.MethodGet, "/page"); hdr.Get("X-Robots-Tag") != "" {
		t.Error("an ordinary page is noindex")
	}
	var stored Settings
	if found, err := kvv1.GetObject(app, settingsKey, &stored); err != nil || !found || !stored.BlockAITraining {
		t.Errorf("kv/v1: %v %v %+v", found, err, stored)
	}
	bad := form(t, app)
	bad.Private = "not a path"
	if err := saveForm(app, bad); err == nil {
		t.Error("a prefix with a space was saved")
	}
}

func TestNoIndex(t *testing.T) {
	app, h := newApp(t, nil)
	save(t, app, func(f *Form) { f.SearchEngines = SearchHide })
	if robotstxtv1.Indexable(app) {
		t.Error("Indexable with noIndex on")
	}
	if _, _, hdr := get(t, h, http.MethodGet, "/page"); !strings.HasPrefix(hdr.Get("X-Robots-Tag"), "noindex") {
		t.Errorf("noIndex: %v", hdr)
	}
	// robots.txt still lets crawlers in, so they can see the header
	if _, body, _ := get(t, h, http.MethodGet, "/robots.txt"); strings.Contains(body, "Disallow: /\n") {
		t.Errorf("robots.txt closes the app:\n%s", body)
	} else if !strings.Contains(body, "Content-Signal: search=no, ai-input=yes, ai-train=no\n") {
		t.Errorf("noIndex doesn't say search=no:\n%s", body)
	}
}

type sitemap struct{ listed bool }

func (s sitemap) Entries(*core.RequestEvent) ([]sitemapxmlv1.Entry, error) { return nil, nil }
func (s sitemap) Listed(*core.RequestEvent) bool                           { return s.listed }

type sitemapExt struct{ listed bool }

func (sitemapExt) Name() string { return "test-sitemap" }
func (sitemapExt) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("sitemapxml/v1")}
}
func (s sitemapExt) Register(app core.App, _ extkit.Config) error {
	sitemapxmlv1.Contract.Provide(app, sitemap(s))
	return nil
}

func TestSitemapLine(t *testing.T) {
	_, h := newApp(t, nil, sitemapExt{listed: true})
	if _, body, _ := get(t, h, http.MethodGet, "/robots.txt"); !strings.HasSuffix(body, "\nSitemap: https://example.com/sitemap.xml\n") {
		t.Errorf("listed:\n%s", body)
	}
	_, h2 := newApp(t, nil, sitemapExt{listed: false})
	if _, body, _ := get(t, h2, http.MethodGet, "/robots.txt"); strings.Contains(body, "Sitemap:") {
		t.Errorf("empty sitemap listed:\n%s", body)
	}
}

func TestAppsOwnFileWins(t *testing.T) {
	public := t.TempDir()
	if err := os.WriteFile(filepath.Join(public, "robots.txt"), []byte("User-agent: *\nDisallow: /\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	app, h := newApp(t, func(app core.App) {
		app.OnServe().BindFunc(func(se *core.ServeEvent) error {
			se.Router.GET("/{path...}", apis.Static(os.DirFS(public), false))
			return se.Next()
		})
	})
	if _, body, _ := get(t, h, http.MethodGet, "/robots.txt"); body != "User-agent: *\nDisallow: /\n" {
		t.Errorf("pb_public: %s", body)
	}
	sec, _ := settingsv1.SectionOf(app, Name)
	if !strings.Contains(sec.Info().Description, "its own") {
		t.Errorf("the form doesn't say the app serves its own file: %s", sec.Info().Description)
	}
}

func TestBindJS(t *testing.T) {
	var app core.App
	_, h := newApp(t, func(a core.App) { app = a })
	vm := jsVM(t, func(rt js.Runtime) { BindJS(app, rt) })
	if _, err := vm.RunString(`
		$robotsTxt.add({ disallow: '/tmp/' })
		$robotsTxt.add({ userAgent: 'Bingbot', allow: '/x' })
		$robotsTxt.add({ sitemap: '/feeds/sitemap.xml' })
		$robotsTxt.private('/me')
	`); err != nil {
		t.Fatal(err)
	}
	_, body, _ := get(t, h, http.MethodGet, "/robots.txt")
	for _, want := range []string{"Disallow: /tmp/\n", "Disallow: /me\n", "User-agent: Bingbot\nAllow: /x\n", "Sitemap: https://example.com/feeds/sitemap.xml\n"} {
		if !strings.Contains(body, want) {
			t.Errorf("lacks %q:\n%s", want, body)
		}
	}
	if !robotstxtv1.IsPrivate(app, "/me/x") {
		t.Error("$robotsTxt.private isn't private")
	}
	for _, bad := range []string{`$robotsTxt.add('/x')`, `$robotsTxt.add({})`, `$robotsTxt.add({ nope: '/x' })`, `$robotsTxt.private('')`} {
		if _, err := vm.RunString(bad); err == nil {
			t.Errorf("%s should throw", bad)
		}
	}
	vm2 := jsVM(t, func(rt js.Runtime) { BindJS(app, rt) })
	_ = vm2
	if _, body, _ := get(t, h, http.MethodGet, "/robots.txt"); strings.Contains(body, "/tmp/") {
		t.Errorf("after a reload the old VM's rules stay:\n%s", body)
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

// jsonSource stands in for pocketone.yaml (the section has json tags beside its yaml ones).
type jsonSource map[string]string

func (s jsonSource) DecodeSection(name string, out any) (bool, error) {
	src, ok := s[name]
	if !ok {
		return false, nil
	}
	return true, json.Unmarshal([]byte(src), out)
}

func signalLine(t *testing.T, body string) string {
	t.Helper()
	for _, l := range strings.Split(body, "\n") {
		if strings.HasPrefix(l, "Content-Signal: ") {
			return strings.TrimPrefix(l, "Content-Signal: ")
		}
	}
	t.Fatalf("no Content-Signal line:\n%s", body)
	return ""
}

// Built-in defaults, then pocketone.yaml, then the host's layers, then the admin's settings.
func TestContentSignalLayers(t *testing.T) {
	extkit.SetSectionSource(jsonSource{Name: `{"content_signal": {"ai_train": true, "ai_input": false}}`})
	defer extkit.SetSectionSource(nil)

	_, h := newApp(t, nil)
	if _, body, _ := get(t, h, http.MethodGet, "/robots.txt"); signalLine(t, body) != "search=yes, ai-input=no, ai-train=yes" {
		t.Errorf("yaml:\n%s", body)
	}

	app, h := newAppWith(t, extkit.Config{{"content_signal": map[string]any{"ai_input": true}}}, nil)
	if _, body, _ := get(t, h, http.MethodGet, "/robots.txt"); signalLine(t, body) != "search=yes, ai-input=yes, ai-train=yes" {
		t.Errorf("host layer over yaml:\n%s", body)
	}

	// the form shows what applies now; saving it unchanged stores no override
	if f := form(t, app); f != (Form{SearchEngines: SearchList, AIAnswers: AIAllow, AITraining: AIAllow, SignalUserAgents: "*"}) {
		t.Fatalf("form: %+v", f)
	}
	save(t, app, func(*Form) {})
	if s, _ := LoadSettings(app); s != (Settings{}) {
		t.Errorf("an unchanged form stored overrides: %+v", s)
	}

	// the admin wins
	save(t, app, func(f *Form) { f.AITraining = AIAsk })
	if _, body, _ := get(t, h, http.MethodGet, "/robots.txt"); signalLine(t, body) != "search=yes, ai-input=yes, ai-train=no" {
		t.Errorf("admin over host:\n%s", body)
	}
	if s, _ := LoadSettings(app); s.AITrain == nil || *s.AITrain || s.Search != nil {
		t.Errorf("stored: %+v", s)
	}
}

// Every combination of choices is what the page shows after a save, and what the file says.
func TestChoices(t *testing.T) {
	app, h := newApp(t, nil)
	for _, search := range []string{SearchList, SearchAsk, SearchHide} {
		for _, answers := range []string{AIAllow, AIAsk} {
			for _, training := range []string{AIAllow, AIAsk, AIBlock} {
				save(t, app, func(f *Form) { f.SearchEngines, f.AIAnswers, f.AITraining = search, answers, training })
				if f := form(t, app); f.SearchEngines != search || f.AIAnswers != answers || f.AITraining != training {
					t.Errorf("saved %s %s %s, the page shows %+v", search, answers, training, f)
				}
				_, body, _ := get(t, h, http.MethodGet, "/robots.txt")
				want := ContentSignal{Search: search == SearchList, AIInput: answers == AIAllow, AITrain: training == AIAllow}.value()
				if got := signalLine(t, body); got != want {
					t.Errorf("%s %s %s: %s, want %s", search, answers, training, got, want)
				}
				if blocked := strings.Contains(body, "User-agent: GPTBot\n"); blocked != (training == AIBlock) {
					t.Errorf("%s: GPTBot blocked: %v", training, blocked)
				}
				_, _, hdr := get(t, h, http.MethodGet, "/page")
				if hidden := hdr.Get("X-Robots-Tag") != ""; hidden != (search == SearchHide) {
					t.Errorf("%s: noindex: %v", search, hidden)
				}
			}
		}
	}
	for _, bad := range []Form{{}, {SearchEngines: "yes", AIAnswers: AIAllow, AITraining: AIAsk}, {SearchEngines: SearchList, AIAnswers: AIBlock, AITraining: AIAsk}} {
		if err := saveForm(app, bad); err == nil {
			t.Errorf("saved %+v", bad)
		}
	}
}

// Dev mode keeps the app out of search whatever is saved, so the page says so.
func TestDevModeSaysSo(t *testing.T) {
	says := func(app core.App) bool {
		sec, _ := settingsv1.SectionOf(app, Name)
		return strings.Contains(sec.Info().Description, "dev mode")
	}
	app, _ := newApp(t, nil)
	if says(app) {
		t.Error("an ordinary app says it's in dev mode")
	}
	dev, err := tests.NewTestAppWithConfig(core.BaseAppConfig{DataDir: t.TempDir(), IsDev: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(dev.Cleanup)
	if _, err := extkit.Setup(dev, []extkit.Extension{kv.New(), New()}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if !says(dev) {
		t.Error("the page doesn't mention dev mode")
	}
}

// Settings saved by the five switches, which could disagree: the page shows what the file says, and saving it keeps the file.
func TestSwitchesSavedBefore(t *testing.T) {
	app, h := newApp(t, nil)
	yes := true
	if err := SaveSettings(app, Settings{BlockAITraining: true, NoIndex: true, AITrain: &yes, Search: &yes}); err != nil {
		t.Fatal(err)
	}
	_, before, _ := get(t, h, http.MethodGet, "/robots.txt")
	if signalLine(t, before) != "search=no, ai-input=yes, ai-train=no" {
		t.Errorf("%s", before)
	}
	if f := form(t, app); f.SearchEngines != SearchHide || f.AITraining != AIBlock {
		t.Errorf("the page shows %+v", f)
	}
	save(t, app, func(*Form) {})
	if _, after, _ := get(t, h, http.MethodGet, "/robots.txt"); after != before {
		t.Errorf("saving the page changed the file:\n%s\nto\n%s", before, after)
	}
}

// Agents other than * get a group of their own, with every crawler's rules copied in, since a crawler that finds its
// own group skips the * one.
func TestContentSignalUserAgents(t *testing.T) {
	app, h := newApp(t, nil)
	save(t, app, func(f *Form) { f.SignalUserAgents = "Googlebot\n  Bingbot \n\nGooglebot" })
	_, body, _ := get(t, h, http.MethodGet, "/robots.txt")
	want := "User-agent: *\nDisallow: /_/\n\nUser-agent: Googlebot\nUser-agent: Bingbot\nContent-Signal: search=yes, ai-input=yes, ai-train=no\nDisallow: /_/\n"
	if body != want {
		t.Errorf("got\n%s\nwant\n%s", body, want)
	}
	if s, _ := LoadSettings(app); s.SignalUserAgents == nil || *s.SignalUserAgents != "Googlebot\nBingbot" || s.Search != nil {
		t.Errorf("stored: %+v", s)
	}
}
