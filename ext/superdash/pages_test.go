package superdash

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	robotstxt "pocketone.dev/ext/robots-txt"
	"pocketone.dev/ext/settings"
)

// plugin is an extension with one plugin.
type plugin struct {
	ext, name string
	files     map[string]string
}

func (p plugin) Name() string { return p.ext }
func (p plugin) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("dashboard.plugin/v1")}
}
func (p plugin) Register(app core.App, _ extkit.Config) error {
	pluginv1.Contract.Provide(app, pluginv1.Plugin{Name: p.name, Files: mapFS(p.files)})
	return nil
}

func mapFS(files map[string]string) fs.FS {
	out := fstest.MapFS{}
	for name, text := range files {
		out[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return out
}

func (s *site) signedIn(email string) func(*http.Request) {
	s.t.Helper()
	c := session(s.do("POST", LoginPath, creds(email, devusers.Password), nil))
	if c == nil {
		s.t.Fatalf("%s: not signed in", email)
	}
	return func(r *http.Request) { r.AddCookie(c) }
}

// write adds a file of the app's own.
func (s *site) write(name, text string) {
	s.t.Helper()
	file := filepath.Join(s.pages, AppFolder, name)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		s.t.Fatal(err)
	}
}

type want struct {
	path        string
	as          func(*http.Request)
	status      int
	has, hasNot []string
}

func (s *site) check(cases ...want) {
	s.t.Helper()
	for _, c := range cases {
		res := s.do("GET", c.path, nil, c.as)
		page := body(s.t, res)
		if res.StatusCode != c.status {
			s.t.Errorf("%s: status %d, want %d", c.path, res.StatusCode, c.status)
		}
		for _, w := range c.has {
			if !strings.Contains(page, w) {
				s.t.Errorf("%s: lacks %q in\n%s", c.path, w, page)
			}
		}
		for _, w := range c.hasNot {
			if strings.Contains(page, w) {
				s.t.Errorf("%s: shows %q", c.path, w)
			}
		}
	}
}

const forEveryone = `, allow: () => true }`

func TestPlugins(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil,
		plugin{"ext-notes", "notes", map[string]string{
			"+plugin.ts":   `export default { menu: [{ heading: 'Notes & such', tabs: [{ label: '<One>', path: 'one' }, { label: 'Two', path: 'a b/two?' }] }]` + forEveryone,
			"index.ets":    "<p>the index</p>",
			"one.ets":      "<p>body for <%= ctx.auth.email() %></p>",
			"deep/x.ets":   "<% meta('title', '<Deep>'); data.parents = [{ label: 'Up', href: '/_/notes/one' }] %>deep",
			"a b/two?.ets": "two", "app.css": "a{}",
			"one/deeper.ets": "<% meta('title', 'Deeper') %>",
			"missing.ts":     "export const load = (ctx) => { throw ctx.httpError(404) }", "missing.ets": "",
			"refused.ets": "<% throw ctx.httpError(409, 'It <changed>.') %>",
			"bad.ets":     "<% nope.nope %>",
		}},
		plugin{"ext-broken", "broken", map[string]string{"+plugin.ts": "throw new Error('menu failure')", "x.ets": "broken's x"}},
		plugin{"ext-plain", "plain", map[string]string{"index.ets": "no +plugin.ts"}},
		plugin{"ext-truthy", "truthy", map[string]string{"+plugin.ts": "export default { allow: async () => true }", "index.ets": "a promise isn't a yes"}},
	)
	user, super := s.signedIn(devusers.UserEmail), s.signedIn(devusers.SuperuserEmail)
	s.check(
		want{"/_/", user, 200, []string{"<h2>Features</h2>", `<a href="/_/notes/one">Notes &amp; such</a>`},
			[]string{` aria-current="`, "nothing here", "&lt;One&gt;", "<h2>Data</h2>", "<h2>Settings</h2>"}},
		want{"/_/notes/one", user, 200, []string{"<h1>Notes &amp; such</h1>", "<p>body for " + devusers.UserEmail + "</p>",
			`<a href="/_/notes/one" aria-current="page">Notes &amp; such</a>`, `<a href="/_/notes/one" aria-current="page">&lt;One&gt;</a>`,
			`<a href="/_/notes/a%20b/two%3F">Two</a>`, "<title>&lt;One&gt; - "}, []string{"<h2>&lt;One&gt;"}},
		want{"/_/notes/one/deeper", user, 200, []string{`<a href="/_/notes/one" aria-current="true">&lt;One&gt;</a>`, "<h2>Deeper</h2>"}, nil},
		want{"/_/notes/a%20b/two%3F", user, 200, []string{"<title>Two - ", `<a href="/_/notes/one" aria-current="true">Notes`, `two%3F" aria-current="page"`}, nil},
		want{"/_/notes/deep/x", user, 200, []string{`<h1><a href="/_/notes/one">Up</a> <span class="muted">&gt;</span> &lt;Deep&gt;</h1>`}, nil},
		want{"/_/notes/", user, 200, []string{"<p>the index</p>"}, nil},
		want{"/_/notes/nope", user, 404, []string{"<h1>Not found</h1>", "Notes &amp; such"}, nil},
		want{"/_/notes/missing", user, 404, []string{"<h1>Not found</h1>", "Notes &amp; such"}, nil},
		want{"/_/notes/refused", user, 409, []string{"It &lt;changed&gt;.", "Notes &amp; such"}, nil},
		want{"/_/notes/bad", user, 500, []string{"Something went wrong", "Notes &amp; such"}, []string{"nope"}},
		want{"/_/notes/app.css", user, 200, []string{"a{}"}, nil},
		want{"/_/notes/app.css", nil, 401, nil, []string{"a{}"}},
		want{"/_/broken/x", super, 500, []string{"Something went wrong", "Notes &amp; such"}, []string{"menu failure", "broken's x"}},
		want{"/_/plain", super, 200, []string{"no +plugin.ts"}, nil},
		want{"/_/plain", user, 404, nil, []string{"no +plugin.ts"}},
		want{"/_/truthy", super, 404, nil, []string{"isn't a yes"}},
		want{"/_/notes/one", nil, 401, []string{`name="password"`}, []string{"body for", "Notes"}},
	)

	// a token in the header, which may be limited to some scopes, isn't a session
	rec, err := s.app.FindAuthRecordByEmail(core.CollectionNameSuperusers, devusers.SuperuserEmail)
	if err != nil {
		t.Fatal(err)
	}
	token, err := rec.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	s.check(want{"/_/notes/one", func(r *http.Request) { r.Header.Set("Authorization", token) }, 401, nil, nil})
}

// The app's own files: a new plugin, a replaced page, and the one file it can't replace.
func TestAppFolder(t *testing.T) {
	t.Parallel()
	notes := plugin{"ext-notes", "notes", map[string]string{
		"+plugin.ts": `export default { menu: [{ heading: 'Notes', tabs: [{ label: 'Notes' }] }]` + forEveryone,
		"index.ts":   "export const load = () => ({ from: 'the extension' })",
		"index.ets":  "built in",
	}}
	files := func(s *site) {
		s.write("orders/+plugin.ts", `export default { menu: [{ heading: 'Shop', tabs: [{ label: 'Orders' }] }] , allow: (ctx) => ctx.auth.collection().name === 'users' }`)
		s.write("orders/index.ets", "<p>orders for <%= ctx.auth.email() %></p>")
		s.write("index.tsx", "export default () => <p>home by the app</p>")
		s.write("notes/index.ets", "replaced, with data from <%= data.from %>")
		s.write("+middleware.ts", "export default (ctx, next) => next()")
	}
	s := newSite(t, nil, notes)
	files(s)
	user, super := s.signedIn(devusers.UserEmail), s.signedIn(devusers.SuperuserEmail)
	s.check(
		want{"/_/orders", user, 200, []string{"<h1>Orders</h1>", "orders for " + devusers.UserEmail, `aria-current="page">Shop</a>`}, nil},
		want{"/_/orders", super, 404, nil, []string{"orders for", "Shop"}},
		want{"/_/notes", user, 200, []string{"replaced, with data from the extension", "Shop"}, []string{"built in"}},
		want{"/_/collections", user, 404, nil, []string{"_superusers"}},
		want{"/_/", user, 200, []string{"home by the app", "Shop"}, nil},
	)

	off := newSite(t, extkit.Config{{"app_pages": false}}, notes)
	files(off)
	user = off.signedIn(devusers.UserEmail)
	off.check(want{"/_/orders", user, 404, nil, []string{"Shop"}}, want{"/_/notes", user, 200, []string{"built in"}, []string{"replaced"}})
}

func TestPluginNames(t *testing.T) {
	t.Parallel()
	for names, ok := range map[string]bool{"notes": true, "my-notes": true, "assets": false, "login": false, "collections": false, "No": false, "a/b": false, "": false, "a a": false} {
		app, err := tests.NewTestApp()
		if err != nil {
			t.Fatal(err)
		}
		var exts []extkit.Extension
		for i, n := range strings.Split(names, " ") {
			exts = append(exts, plugin{fmt.Sprint("ext-", i), n, nil})
		}
		if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := sources(app); (err == nil) != ok {
			t.Errorf("%q: %v", names, err)
		}
		app.Cleanup()
	}
}

// inOrder fails the test unless page has every one of want, in that order.
func inOrder(t *testing.T, page string, want ...string) {
	t.Helper()
	at := 0
	for _, w := range want {
		i := strings.Index(page[at:], w)
		if i < 0 {
			t.Fatalf("%s is missing or out of order in\n%s", w, page)
		}
		at += i
	}
}

// Extensions Superdash knows nothing about bring their plugins, and share its sidebar items.
func TestHeadings(t *testing.T) {
	t.Parallel()
	placed := func(name string, order int) plugin {
		return plugin{"ext-" + name, name, map[string]string{"mail.ets": "", "own.ets": "", "+plugin.ts": fmt.Sprintf(
			`export default { menu: [{ heading: 'Own', order: %d, tabs: [{ label: '%s in Own', path: 'own' }] }, { heading: 'Mail', order: %[1]d, tabs: [{ label: '%[2]s in Mail', path: 'mail' }] }] }`, order, name)}}
	}
	s := newSite(t, nil, placed("late", 30), placed("early", 5))
	super := s.signedIn(devusers.SuperuserEmail)
	page := body(t, s.do("GET", "/_/late/mail", nil, super))
	inOrder(t, page, "<h2>Data</h2>", `/_/collections/">Collections</a>`, ">Database</a>", "<h2>Features</h2>", ` aria-current="true">Mail</a>`, ">Own</a>",
		"<h2>Settings</h2>", ">Site</a>", ">Access</a>", ">System</a>", "</nav>",
		"<h1>Mail</h1>", ">early in Mail</a>", ">Sender and server</a>", ` aria-current="page">late in Mail</a>`, "</nav>")
	if strings.Contains(page, "in Own") || strings.Contains(page, "Billing") {
		t.Error("shows another item's tabs, or Billing in an app without the extension")
	}
	inOrder(t, body(t, s.do("GET", "/_/early/own", nil, super)), "<h1>Own</h1>", ">early in Own</a>", ">late in Own</a>")
}

var menuHref = regexp.MustCompile(`<li><a href="([^"]+)"`)

// Every sidebar item and tab of Superdash's own plugins opens a page, for superusers only.
func TestBuiltin(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	super, user := s.signedIn(devusers.SuperuserEmail), s.signedIn(devusers.UserEmail)
	todo, seen := []string{"/_/"}, map[string]bool{"/_/": true}
	for len(todo) > 0 {
		at := todo[0]
		todo = todo[1:]
		res := s.do("GET", at, nil, super)
		page := body(t, res)
		if res.StatusCode != 200 || (at != "/_/" && !strings.Contains(page, `<a href="`+at+`" aria-current="page"`)) {
			t.Errorf("%s: %d", at, res.StatusCode)
		}
		for _, l := range menuHref.FindAllStringSubmatch(page, -1) {
			if !seen[l[1]] {
				seen[l[1]] = true
				todo = append(todo, l[1])
			}
		}
		if res := s.do("GET", at, nil, user); at != "/_/" && res.StatusCode != 404 {
			t.Errorf("%s for a user: %d", at, res.StatusCode)
		}
	}
	if len(seen) != 16 {
		t.Errorf("%d pages: %v", len(seen), seen)
	}
}

func TestCollections(t *testing.T) {
	t.Parallel()
	const limit = 100
	s := newSite(t, nil)
	notes := core.NewBaseCollection("notes")
	notes.Fields.Add(&core.TextField{Name: "title"}, &core.TextField{Name: "margin", Hidden: true}, &core.BoolField{Name: "done"},
		&core.JSONField{Name: "extra"}, &core.SelectField{Name: "tags", Values: []string{"a", "b"}, MaxSelect: 2})
	if err := s.app.Save(notes); err != nil {
		t.Fatal(err)
	}
	for i := range limit + 1 {
		r := core.NewRecord(notes)
		r.Load(map[string]any{"title": fmt.Sprintf("<b>note %03d</b>", i), "margin": "in the margin", "extra": map[string]any{"k": i}, "tags": []string{"a", "b"}})
		if err := s.app.Save(r); err != nil {
			t.Fatal(err)
		}
	}
	view := core.NewViewCollection("note_titles")
	view.ViewQuery = "SELECT id, title FROM notes ORDER BY title"
	if err := s.app.Save(view); err != nil {
		t.Fatal(err)
	}
	super := s.signedIn(devusers.SuperuserEmail)

	all, err := s.app.FindAllCollections()
	if err != nil {
		t.Fatal(err)
	}
	list := body(t, s.do("GET", "/_/collections/", nil, super))
	names := regexp.MustCompile(`<a href="/_/collections/([^"]+)">([^<]+)</a>`).FindAllStringSubmatch(list, -1)
	if len(names) != len(all) || strings.Index(list, ">users<") > strings.Index(list, ">_superusers<") {
		t.Errorf("%d of %d collections:\n%s", len(names), len(all), list)
	}
	for _, m := range names { // each opens, and never shows a password hash or a token key
		res := s.do("GET", "/_/collections/"+m[1], nil, super)
		page := body(t, res)
		inOrder(t, page, "<title>"+m[2]+" - ", `<a href="/_/collections/" aria-current="true">Collections</a>`,
			`<h1><a href="/_/collections/">Collections</a> <span class="muted">&gt;</span> `+m[2]+`</h1>`)
		if strings.Contains(page, `class="tabs"`) {
			t.Error("an item with one page has tabs")
		}
		for _, secret := range []string{">password<", ">tokenKey<", "$2a$"} {
			if strings.Contains(page, secret) {
				t.Errorf("%s: shows %s", m[1], secret)
			}
		}
	}
	page := body(t, s.do("GET", "/_/collections/notes", nil, super))
	for want, n := range map[string]int{"<tr>": limit + 1, "The newest 100 of 101 records": 1, "&lt;b&gt;note 100&lt;/b&gt;": 1, "note 000": 0, "<b>note": 0,
		">margin</th>": 1, "in the margin": limit, "<td>false</td>": limit, "<td>a, b</td>": limit, "<td>{&#34;k&#34;:100}</td>": 1} {
		if got := strings.Count(page, want); got != n {
			t.Errorf("notes: %q %d times, want %d", want, got, n)
		}
	}
	coming := func(name string) string { return "/_classic/#/collections?collection=" + name }
	s.check(
		want{"/_/collections/notes", super, 200, []string{coming("notes"), "Add, edit"}, []string{"Sign in as"}},
		want{"/_/collections/users", super, 200, []string{coming("users"), "Add, edit", "Sign in as", devusers.UserEmail}, nil},
		want{"/_/collections/note_titles", super, 200, []string{coming("note_titles"), "The first 100 of 101 records", "note 000"}, []string{"note 100", "Add, edit"}},
		want{"/_/collections/nope", super, 404, nil, nil},
		want{"/_/collections/notes/x", super, 404, nil, nil},
	)
}

func TestRobotsTxt(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil, settings.New(), robotstxt.New())
	super := s.signedIn(devusers.SuperuserEmail)
	const at = "/_/robots-txt/"
	s.check(want{at, super, 200, []string{`<a href="/robots.txt">`, `<option value="list" selected>`, `<textarea id="private"`}, []string{"Saved."}},
		want{at, s.signedIn(devusers.UserEmail), 404, nil, []string{"textarea"}})

	form := url.Values{"searchEngines": {"hide"}, "aiAnswers": {"allow"}, "aiTraining": {"block"}, "signalUserAgents": {"*"}, "private": {"/account\r\n/staff"}, "disallow": {"/search"}}
	post := func(form url.Values, set func(*http.Request)) *http.Response {
		return s.do("POST", at, form, func(r *http.Request) { super(r); set(r) })
	}
	if res := post(form, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }); res.StatusCode != 403 {
		t.Errorf("a form from another site: %d", res.StatusCode)
	}
	if res := s.do("POST", at, form, nil); res.StatusCode != 401 {
		t.Errorf("signed out: %d", res.StatusCode)
	}
	if got := body(t, s.do("GET", "/robots.txt", nil, nil)); strings.Contains(got, "GPTBot") {
		t.Errorf("a refused form was saved:\n%s", got)
	}
	res := post(form, func(*http.Request) {})
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != at {
		t.Fatalf("save: %d to %q\n%s", res.StatusCode, res.Header.Get("Location"), body(t, res))
	}
	after := func(r *http.Request) {
		super(r)
		for _, c := range res.Cookies() {
			r.AddCookie(c)
		}
	}
	s.check(want{at, after, 200, []string{"Saved.", `<option value="hide" selected>`, "/account\n/staff</textarea>"}, nil},
		want{"/robots.txt", nil, 200, []string{"GPTBot", "Disallow: /search"}, nil})

	form.Set("searchEngines", "nope")
	if res := post(form, func(*http.Request) {}); res.StatusCode != 400 || !strings.Contains(body(t, res), `role="alert"`) {
		t.Errorf("a refused value: %d", res.StatusCode)
	}
}

// kinds is an extension with a setting of every kind the form can show.
type kinds struct{ saved json.RawMessage }

func (*kinds) Name() string { return "kinds" }
func (k *kinds) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("dashboard.plugin/v1"), WorksWith: extkit.IDs("settings/v1")}
}
func (k *kinds) Register(app core.App, _ extkit.Config) error {
	settingsv1.Add(app, k)
	pluginv1.Contract.Provide(app, pluginv1.Plugin{Name: "kinds", Files: mapFS(map[string]string{
		"index.ts": "export default require('settings')('kinds')", "index.ets": "<%- include('settings') %>"})})
	return nil
}
func (k *kinds) Info() settingsv1.Info {
	return settingsv1.Info{Extension: "kinds", Title: "Kinds", Fields: []settingsv1.Field{
		{Key: "on", Label: "On", Type: settingsv1.FieldBool}, {Key: "off", Label: "Off", Type: settingsv1.FieldBool},
		{Key: "n", Label: "N", Type: settingsv1.FieldNumber}, {Key: "s", Label: "S", Type: settingsv1.FieldText, Help: "<help>"},
	}}
}
func (k *kinds) Get(context.Context) (json.RawMessage, error) { return k.saved, nil }
func (k *kinds) Save(_ context.Context, v json.RawMessage) (json.RawMessage, error) {
	k.saved = v
	return v, nil
}

func TestSettingsForm(t *testing.T) {
	t.Parallel()
	k := &kinds{saved: json.RawMessage(`{"on":false,"off":true,"n":1,"s":"\"><b>","other":"kept"}`)}
	s := newSite(t, nil, settings.New(), k)
	super := s.signedIn(devusers.SuperuserEmail)
	s.check(want{"/_/kinds/", super, 200, []string{`name="off" checked>`, `name="n" value="1"`, `value="&#34;&gt;&lt;b&gt;"`, "&lt;help&gt;"}, []string{`name="on" checked`}})
	if res := s.do("POST", "/_/kinds/", url.Values{"on": {"on"}, "n": {"2.5"}, "s": {"1.0"}}, super); res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save: %d\n%s", res.StatusCode, body(t, res))
	}
	var got map[string]any
	if err := json.Unmarshal(k.saved, &got); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]any{"on": true, "off": false, "n": 2.5, "s": "1.0", "other": "kept"} {
		if got[key] != want {
			t.Errorf("%s: %#v, want %#v", key, got[key], want)
		}
	}
}
