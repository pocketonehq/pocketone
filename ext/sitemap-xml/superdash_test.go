package sitemapxml_test

import (
	"net/http"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	sitemapxml "pocketone.dev/ext/sitemap-xml"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSuperdash(t *testing.T) {
	const at = "/_/sitemap-xml/"
	s := superdashtest.New(t, nil, kv.New(), settings.New(), sitemapxml.New(sitemapxml.Config{PublicDir: t.TempDir()}))
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page(at, super, 200, []string{`name="skipPublic"`, `<textarea id="urls"`, "There's no /sitemap.xml now"}, []string{"<pre", `href="/sitemap.xml"`})
	s.Page(at, s.SignedIn(devusers.UserEmail), 404, nil, []string{"skipPublic"})
	if res := s.Do("GET", "/api/_ext/sitemap-xml/file", nil, nil); res.StatusCode != 401 {
		t.Errorf("a guest's preview: %d", res.StatusCode)
	}

	s.Saved(s.Do("POST", at, s.Form(at, super).With("skipPublic", "on", "urls", "/pricing\r\n/a<b>"), super))
	if got, err := sitemapxml.LoadSettings(s.App); err != nil || !got.SkipPublic || got.URLs != "/pricing\n/a<b>" {
		t.Fatalf("saved %+v, %v", got, err)
	}
	s.Page(at, super, 200, []string{`href="/sitemap.xml"`, "&lt;loc&gt;http://example.com/pricing&lt;/loc&gt;", "/a&lt;b&gt;</textarea>"}, []string{"There's no /sitemap.xml", "<loc>", "/a<b>"})

	old := s.Form(at, super)
	s.Saved(s.Do("POST", at, s.Form(at, super).With("urls", "/theirs"), super))
	page := s.Refused(s.Do("POST", at, old.With("urls", "/mine"), super), "Someone else changed this")
	if f := superdashtest.ReadForm(t, page); f.Values.Get("urls") != "/mine" {
		t.Errorf("what was typed is gone: %v", f.Values)
	}
}

// The page shows the app's own file when it has one, and says so.
func TestSuperdashOwnFile(t *testing.T) {
	s := superdashtest.New(t, nil, kv.New(), settings.New(), sitemapxml.New(sitemapxml.Config{PublicDir: t.TempDir()}), route{"/sitemap.xml", "my own file"})
	s.Page("/_/sitemap-xml/", s.SignedIn(devusers.SuperuserEmail), 200, []string{"<pre tabindex=\"0\">my own file</pre>", "Your app serves its own /sitemap.xml"}, nil)
}

// route is an app that serves a file of its own.
type route struct{ path, text string }

func (route) Name() string { return "own-file" }

func (r route) Register(app core.App, _ extkit.Config) error {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET(r.path, func(e *core.RequestEvent) error { return e.String(http.StatusOK, r.text) })
		return se.Next()
	})
	return nil
}
