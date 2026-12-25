package superdash

import (
	"errors"
	"html/template"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
)

// fake is an extension with one plugin.
type fake struct{ name string }

func (f fake) Name() string { return "fake-" + f.name }
func (f fake) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("dashboard.plugin/v1")}
}
func (f fake) Register(app core.App, _ extkit.Config) error {
	pluginv1.Contract.Provide(app, fakePlugin(f))
	return nil
}

type fakePlugin struct{ name string }

func (p fakePlugin) Name() string { return p.name }

func (p fakePlugin) Menu(e *core.RequestEvent) ([]pluginv1.Section, error) {
	if p.name == "broken" {
		return nil, errors.New("menu failure")
	}
	return []pluginv1.Section{{Heading: "Notes & such", Links: []pluginv1.Link{{Label: "<One>", Path: "one"}, {Label: "Two", Path: "a b/two?"}}}}, nil
}

func (p fakePlugin) Page(e *core.RequestEvent, path string) (*pluginv1.Page, error) {
	if p.name == "broken" {
		return nil, errors.New("page failure")
	}
	if path == "missing" {
		return nil, nil
	}
	return &pluginv1.Page{Title: "<" + path + ">", Body: "<p>body for " + template.HTML(e.Auth.Email()) + "</p>"}, nil
}

func (s *site) signedIn(email string) func(*http.Request) {
	s.t.Helper()
	c := session(s.do("POST", LoginPath, creds(email, devusers.Password), nil))
	if c == nil {
		s.t.Fatalf("%s: not signed in", email)
	}
	return func(r *http.Request) { r.AddCookie(c) }
}

func TestPlugins(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil, fake{"notes"}, fake{"broken"})
	user := s.signedIn(devusers.UserEmail)
	for _, c := range []struct {
		path        string
		as          func(*http.Request)
		status      int
		has, hasNot []string
	}{
		{"/_/", user, 200, []string{"<h2>Notes &amp; such</h2>", `<a href="/_/notes/one">&lt;One&gt;</a>`, `href="/_/notes/a%20b/two%3F"`},
			[]string{`aria-current="page"`, "nothing here"}},
		{"/_/notes/one", user, 200, []string{"<h1>&lt;one&gt;</h1>", "<p>body for " + devusers.UserEmail + "</p>", `<a href="/_/notes/one" aria-current="page">`,
			"<title>&lt;one&gt; - "}, nil},
		{"/_/notes/a%20b/two%3F", user, 200, []string{"&lt;a b/two?&gt;", `two%3F" aria-current="page"`}, nil},
		{"/_/notes/", user, 200, []string{"<h1>&lt;&gt;</h1>"}, nil},
		{"/_/notes/missing", user, 404, []string{"Not found", "Notes &amp; such"}, nil},
		{"/_/broken/x", user, 500, []string{"Something went wrong", "Notes &amp; such"}, []string{"page failure"}},
		{"/_/notes/one", nil, 401, []string{`name="password"`}, []string{"body for", "Notes"}},
	} {
		res := s.do("GET", c.path, nil, c.as)
		page := body(t, res)
		if res.StatusCode != c.status {
			t.Errorf("%s: status %d, want %d", c.path, res.StatusCode, c.status)
		}
		for _, w := range c.has {
			if !strings.Contains(page, w) {
				t.Errorf("%s: lacks %q", c.path, w)
			}
		}
		for _, w := range c.hasNot {
			if strings.Contains(page, w) {
				t.Errorf("%s: shows %q", c.path, w)
			}
		}
	}

	// a token in the header, which may be limited to some scopes, isn't a session
	rec, err := s.app.FindAuthRecordByEmail(core.CollectionNameSuperusers, devusers.SuperuserEmail)
	if err != nil {
		t.Fatal(err)
	}
	token, err := rec.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	res := s.do("GET", "/_/notes/one", nil, func(r *http.Request) { r.Header.Set("Authorization", token) })
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("with only an Authorization header: %d", res.StatusCode)
	}
}

func TestPluginNames(t *testing.T) {
	t.Parallel()
	for names, ok := range map[string]bool{"notes": true, "my-notes": true, "assets": false, "login": false, "No": false, "a/b": false, "": false, "a a": false} {
		app, err := tests.NewTestApp()
		if err != nil {
			t.Fatal(err)
		}
		var exts []extkit.Extension
		for _, n := range strings.Split(names, " ") {
			exts = append(exts, fake{n})
		}
		if len(exts) == 2 {
			exts[1] = twin{exts[1]}
		}
		if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := plugins(app); (err == nil) != ok {
			t.Errorf("%q: %v", names, err)
		}
		app.Cleanup()
	}
}

// twin is another extension whose plugin has the same name.
type twin struct{ extkit.Extension }

func (twin) Name() string { return "twin" }
func (twin) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("dashboard.plugin/v1")}
}

// placed is an extension whose plugin puts one link under each heading.
type placed struct {
	name     string
	order    int
	headings []string
}

func (p placed) Name() string { return "placed-" + p.name }
func (p placed) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("dashboard.plugin/v1")}
}
func (p placed) Register(app core.App, _ extkit.Config) error {
	s := pluginv1.Stub{Folder: p.name}
	for _, h := range p.headings {
		s.Pages = append(s.Pages, pluginv1.StubPage{Heading: h, Order: p.order, Label: p.name + " in " + h, Path: h, Now: "/"})
	}
	pluginv1.Contract.Provide(app, s)
	return nil
}

// Extensions Superdash knows nothing about report their plugins, and share its headings.
func TestHeadings(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil, placed{"late", 30, []string{"Own", pluginv1.HeadingMail}}, placed{"early", 5, []string{pluginv1.HeadingMail, "Own"}})
	page := body(t, s.do("GET", "/_/", nil, s.signedIn(devusers.SuperuserEmail)))
	at := 0
	for _, want := range []string{"<h2>Collections</h2>", "<h2>Database</h2>", "<h2>Mail</h2>", ">early in Mail<", ">Sender and server<", ">late in Mail<",
		"<h2>Site</h2>", "<h2>Access</h2>", "<h2>System</h2>", "<h2>Own</h2>", ">early in Own<", ">late in Own<"} {
		i := strings.Index(page[at:], want)
		if i < 0 {
			t.Fatalf("%s is missing or out of order", want)
		}
		at += i
	}
	if n := strings.Count(page, "<h2>"); n != 7 {
		t.Errorf("%d headings, want 7", n)
	}
	if strings.Contains(page, "Billing") {
		t.Error("shows Billing in an app without the extension")
	}
}

// Every link of Superdash's own plugins opens a page, for superusers only.
func TestBuiltin(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	super, user := s.signedIn(devusers.SuperuserEmail), s.signedIn(devusers.UserEmail)
	links := regexp.MustCompile(`<li><a href="([^"]+)"`).FindAllStringSubmatch(body(t, s.do("GET", "/_/", nil, super)), -1)
	if len(links) < 13 {
		t.Fatalf("%d links", len(links))
	}
	for _, l := range links {
		res := s.do("GET", l[1], nil, super)
		if page := body(t, res); res.StatusCode != 200 || strings.Count(page, `aria-current="page"`) != 1 {
			t.Errorf("%s: %d", l[1], res.StatusCode)
		}
		if res := s.do("GET", l[1], nil, user); res.StatusCode != 404 {
			t.Errorf("%s for a user: %d", l[1], res.StatusCode)
		}
	}
}
