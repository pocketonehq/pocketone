package superdash_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	superdashv1 "pocketone.dev/ext/contracts/superdash/pages/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	robotstxt "pocketone.dev/ext/robots-txt"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

// folder is an extension with one folder of pages.
type folder struct {
	ext, name string
	files     map[string]string
}

func (p folder) Name() string { return p.ext }
func (p folder) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("superdash.pages/v1")}
}
func (p folder) Register(app core.App, _ extkit.Config) error {
	superdashv1.Contract.Provide(app, superdashv1.Pages{Name: p.name, Files: mapFS(p.files)})
	return nil
}

func mapFS(files map[string]string) fs.FS {
	out := fstest.MapFS{}
	for name, text := range files {
		out[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return out
}

type want struct {
	path        string
	as          func(*http.Request)
	status      int
	has, hasNot []string
}

const forEveryone = `, allow: () => true }`

func TestFolders(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil,
		folder{"ext-notes", "notes", map[string]string{
			"+superdash.ts": `export default { menu: [{ heading: 'Notes & such', tabs: [{ label: '<One>', path: 'one' }, { label: 'Two', path: 'a b/two?' }] }]` + forEveryone,
			"index.ets":     "<p>the index</p>",
			"one.ets":       "<p>body for <%= ctx.auth.email() %></p>",
			"deep/x.ets":    "<% meta('title', '<Deep>'); data.parents = [{ label: 'Up', href: '/_/notes/one' }] %>deep",
			"a b/two?.ets":  "two", "app.css": "a{}",
			"one/deeper.ets": "<% meta('title', 'Deeper') %>",
			"one/thing.ets":  "<% meta('title', 'Thing'); data.parents = [{ label: 'Up', href: '/_/notes/one' }]; data.tabs = [{ label: 'Its first', href: '/_/notes/one/thing', current: true }, { label: 'Its second', href: '/_/notes/one/thing/2' }] %>",
			"one/view.ets":   "<% meta('title', 'Second look'); data.tabs = [{ label: 'First look', href: '/_/notes/one' }, { label: 'Second look', href: '/_/notes/one/view?x=1', current: true }] %>",
			"missing.ts":     "export const load = (ctx) => { throw ctx.httpError(404) }", "missing.ets": "",
			"refused.ets": "<% throw ctx.httpError(409, 'It <changed>.') %>",
			"bad.ets":     "<% nope.nope %>",
		}},
		folder{"ext-broken", "broken", map[string]string{"+superdash.ts": "throw new Error('menu failure')", "x.ets": "broken's x"}},
		folder{"ext-plain", "plain", map[string]string{"index.ets": "no +superdash.ts"}},
		folder{"ext-truthy", "truthy", map[string]string{"+superdash.ts": "export default { allow: async () => true }", "index.ets": "a promise isn't a yes"}},
	)
	user, super := s.SignedIn(devusers.UserEmail), s.SignedIn(devusers.SuperuserEmail)
	check(s,
		want{"/_/", user, 200, []string{"<h2>Features</h2>", `<a href="/_/notes/one">Notes &amp; such</a>`},
			[]string{`" aria-current="true"`, "nothing here", "<h2>Data</h2>", ">Settings</a>"}},
		want{"/_/notes/one", user, 200, []string{"<h1>Notes &amp; such</h1>", "<p>body for " + devusers.UserEmail + "</p>",
			`<a href="/_/notes/one" aria-current="page">Notes &amp; such</a>`, `<a href="/_/notes/one" aria-current="page">&lt;One&gt;</a>`,
			`<a href="/_/notes/a%20b/two%3F">Two</a>`, "<title>&lt;One&gt; - "}, []string{"<h2>&lt;One&gt;"}},
		want{"/_/notes/one/deeper", user, 200, []string{`<a href="/_/notes/one" aria-current="true">Notes`, `<a href="/_/notes/one">Notes &amp; such</a><span aria-hidden="true">/</span><a href="/_/notes/one">&lt;One&gt;</a>`, "<h1>Deeper</h1>"}, []string{`class="tabs"`}},
		// one row of tabs: a thing's own take the place of the area's, and ways to look at a tab are a switch below it
		want{"/_/notes/one/thing", user, 200, []string{`<a href="/_/notes/one">Notes &amp; such</a><span aria-hidden="true">/</span><a href="/_/notes/one">Up</a>`, "<h1>Thing</h1>", `<nav class="tabs" aria-label="Thing">`, `<a href="/_/notes/one/thing" aria-current="page">Its first</a>`}, []string{`<nav class="tabs" aria-label="Notes`}},
		want{"/_/notes/one/view", user, 200, []string{"<h1>Notes &amp; such</h1>", `<nav class="tabs" aria-label="Notes &amp; such">`, `<nav class="views" aria-label="&lt;One&gt;">`, "<title>Second look - "}, []string{"<h2>Second look", `class="crumbs"`}},
		want{"/_/notes/a%20b/two%3F", user, 200, []string{"<title>Two - ", `<a href="/_/notes/one" aria-current="true">Notes`, `two%3F" aria-current="page"`}, nil},
		want{"/_/notes/deep/x", user, 200, []string{`<a href="/_/notes/one">Up</a><span aria-hidden="true">/</span></nav>`, "<h1>&lt;Deep&gt;</h1>"}, nil},
		want{"/_/notes/", user, 200, []string{"<p>the index</p>"}, nil},
		want{"/_/notes/nope", user, 404, []string{"<h1>Not found</h1>", "Notes &amp; such"}, nil},
		want{"/_/notes/missing", user, 404, []string{"<h1>Not found</h1>", "Notes &amp; such"}, nil},
		want{"/_/notes/refused", user, 409, []string{"It &lt;changed&gt;.", "Notes &amp; such"}, nil},
		want{"/_/notes/bad", user, 500, []string{"Something went wrong", "Notes &amp; such"}, []string{"nope"}},
		want{"/_/notes/app.css", user, 200, []string{"a{}"}, nil},
		want{"/_/notes/app.css", nil, 401, nil, []string{"a{}"}},
		want{"/_/broken/x", super, 500, []string{"Something went wrong", "Notes &amp; such"}, []string{"menu failure", "broken's x"}},
		want{"/_/plain", super, 200, []string{"no +superdash.ts"}, nil},
		want{"/_/plain", user, 404, nil, []string{"no +superdash.ts"}},
		want{"/_/truthy", super, 404, nil, []string{"isn't a yes"}},
		want{"/_/notes/one", nil, 401, []string{`name="password"`}, []string{"body for", "Notes"}},
	)

	// a token in the header, which may be limited to some scopes, isn't a session
	rec, err := s.App.FindAuthRecordByEmail(core.CollectionNameSuperusers, devusers.SuperuserEmail)
	if err != nil {
		t.Fatal(err)
	}
	token, err := rec.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	check(s, want{"/_/notes/one", func(r *http.Request) { r.Header.Set("Authorization", token) }, 401, nil, nil})
}

// The app's own files: a new folder, a replaced page, and the one file it can't replace.
func TestAppFolder(t *testing.T) {
	t.Parallel()
	notes := folder{"ext-notes", "notes", map[string]string{
		"+superdash.ts": `export default { menu: [{ heading: 'Notes', tabs: [{ label: 'Notes' }] }]` + forEveryone,
		"index.ts":      "export const load = () => ({ from: 'the extension' })",
		"index.ets":     "built in",
	}}
	files := func(s *superdashtest.Site) {
		s.Write("orders/+superdash.ts", `export default { menu: [{ heading: 'Shop', tabs: [{ label: 'Orders' }] }] , allow: (ctx) => ctx.auth.collection().name === 'users' }`)
		s.Write("orders/index.ets", "<p>orders for <%= ctx.auth.email() %></p>")
		s.Write("index.tsx", "export default () => <p>home by the app</p>")
		s.Write("notes/index.ets", "replaced, with data from <%= data.from %>")
		s.Write("+middleware.ts", "export default (ctx, next) => next()")
	}
	s := superdashtest.New(t, nil, notes)
	files(s)
	user, super := s.SignedIn(devusers.UserEmail), s.SignedIn(devusers.SuperuserEmail)
	check(s,
		want{"/_/orders", user, 200, []string{"<h1>Orders</h1>", "orders for " + devusers.UserEmail, `aria-current="page">Shop</a>`}, nil},
		want{"/_/orders", super, 404, nil, []string{"orders for", "Shop"}},
		want{"/_/notes", user, 200, []string{"replaced, with data from the extension", "Shop"}, []string{"built in"}},
		want{"/_/collections", user, 404, nil, []string{"_superusers"}},
		want{"/_/", user, 200, []string{"home by the app", "Shop"}, nil},
	)

	off := superdashtest.New(t, extkit.Config{{"app_pages": false}}, notes)
	files(off)
	user = off.SignedIn(devusers.UserEmail)
	check(off, want{"/_/orders", user, 404, nil, []string{"Shop"}}, want{"/_/notes", user, 200, []string{"built in"}, []string{"replaced"}})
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

// Extensions Superdash knows nothing about bring their pages, and share its sidebar items.
func TestHeadings(t *testing.T) {
	t.Parallel()
	placed := func(name string, order int) folder {
		return folder{"ext-" + name, name, map[string]string{"mail.ets": "", "own.ets": "", "+superdash.ts": fmt.Sprintf(
			`export default { menu: [{ heading: 'Own', order: %d, tabs: [{ label: '%s in Own', path: 'own' }] }, { heading: 'Mail', order: %[1]d, tabs: [{ label: '%[2]s in Mail', path: 'mail' }] }] }`, order, name)}}
	}
	s := superdashtest.New(t, nil, placed("late", 30), placed("early", 5))
	super := s.SignedIn(devusers.SuperuserEmail)
	page := s.Body(s.Do("GET", "/_/late/mail", nil, super))
	inOrder(t, page, "<h2>Data</h2>", `/_/collections/">Collections</a>`, ">Database</a>", "<h2>Features</h2>", ` aria-current="true">Mail</a>`, ">Own</a>",
		"<h2>System</h2>", ">Logs</a>", ">Backups</a>", ">Scheduled jobs</a>", `/_/application/">Settings</a>`, "</nav>",
		"<h1>Mail</h1>", ">early in Mail</a>", ` aria-current="page">late in Mail</a>`, "</nav>", `<a class="setup" href="/_/mail/">`)
	page, _, _ = strings.Cut(page, `<dialog class="finder"`) // which lists every page
	if strings.Contains(page, "in Own") || strings.Contains(page, "Billing") {
		t.Error("shows another item's tabs, or Billing in an app without the extension")
	}
	inOrder(t, s.Body(s.Do("GET", "/_/early/own", nil, super)), "<h1>Own</h1>", ">early in Own</a>", ">late in Own</a>")
}

// Settings lists its pages by group, the usual groups first. A page there has its own title and no tabs.
func TestSettingsGroups(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil,
		folder{"ext-relay", "relay", map[string]string{"index.ets": "the relay", "below.ets": "<% meta('title', 'Below') %>", "+superdash.ts": `export default { menu: [{ heading: 'Settings', group: 'Mail', order: 90, tabs: [{ label: 'Relay' }] }, { heading: 'Settings', group: 'Zoo', tabs: [{ label: 'Zebras', path: 'zebras' }] }] }`}},
		folder{"ext-extra", "extra", map[string]string{"index.ets": "reached from Logs", "+superdash.ts": `export default { menu: [{ heading: 'Logs', tabs: [] }] }`}},
	)
	super := s.SignedIn(devusers.SuperuserEmail)
	inOrder(t, s.Body(s.Do("GET", "/_/relay/", nil, super)), `/_/application/" aria-current="true">Settings</a>`, `<nav class="groups" aria-label="Settings">`,
		"<h2>App</h2>", ">General</a>", "<h2>Access</h2>", "<h2>Mail</h2>", ">Sender and server</a>", `/_/relay/" aria-current="page">Relay</a>`, "<h2>Server</h2>", ">Requests</a>", "<h2>Zoo</h2>", ">Zebras</a>", "</nav>", "<h1>Relay</h1>", "the relay")
	check(s,
		want{"/_/relay/", super, 200, nil, []string{`class="tabs"`, `class="crumbs"`}},
		want{"/_/relay/below", super, 200, []string{`<a href="/_/relay/">Relay</a>`, "<h1>Below</h1>"}, nil},
		// a folder without tabs of its own still belongs to its item
		want{"/_/extra/", super, 200, []string{`/_/logs/" aria-current="true">Logs</a>`, "reached from Logs"}, nil},
	)
}

// "Go to" gets the collections' names, for superusers only.
func TestCollectionNames(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	check(s,
		want{"/_/collections/all-names", s.SignedIn(devusers.SuperuserEmail), 200, []string{`"users"`, `"_superusers"`}, nil},
		want{"/_/collections/all-names", s.SignedIn(devusers.UserEmail), 404, nil, []string{"_superusers"}},
		want{"/_/", s.SignedIn(devusers.UserEmail), 200, nil, []string{"data-collections"}})
}

var menuHref = regexp.MustCompile(`<li><a href="([^"]+)"`)

// Every sidebar item and tab of Superdash's own folders opens a page, for superusers only.
func TestBuiltin(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	todo, seen := []string{"/_/"}, map[string]bool{"/_/": true}
	for len(todo) > 0 {
		at := todo[0]
		todo = todo[1:]
		res := s.Do("GET", at, nil, super)
		page := s.Body(res)
		if res.StatusCode != 200 || (at != "/_/" && !strings.Contains(page, `<a href="`+at+`" aria-current="page"`)) {
			t.Errorf("%s: %d", at, res.StatusCode)
		}
		for _, l := range menuHref.FindAllStringSubmatch(page, -1) {
			if !seen[l[1]] {
				seen[l[1]] = true
				todo = append(todo, l[1])
			}
		}
		if res := s.Do("GET", at, nil, user); at != "/_/" && res.StatusCode != 404 {
			t.Errorf("%s for a user: %d", at, res.StatusCode)
		}
	}
	if len(seen) != 13 {
		t.Errorf("%d pages: %v", len(seen), seen)
	}
}

func TestRobotsTxt(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil, kv.New(), settings.New(), robotstxt.New())
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/robots-txt/"
	check(s, want{at, super, 200, []string{`href="/robots.txt" target="_blank"`, "More options", `<option value="list" selected>`, `<textarea id="private"`}, []string{"Saved."}},
		want{at, s.SignedIn(devusers.UserEmail), 404, nil, []string{"textarea"}})

	form := s.Form(at, super).With("searchEngines", "hide", "aiAnswers", "allow", "aiTraining", "block", "signalUserAgents", "*", "private", "/account\r\n/staff", "disallow", "/search")
	post := func(form url.Values, set func(*http.Request)) *http.Response {
		return s.Do("POST", at, form, func(r *http.Request) { super(r); set(r) })
	}
	if res := post(form, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }); res.StatusCode != 403 {
		t.Errorf("a form from another site: %d", res.StatusCode)
	}
	if res := s.Do("POST", at, form, nil); res.StatusCode != 401 {
		t.Errorf("signed out: %d", res.StatusCode)
	}
	if got := s.Body(s.Do("GET", "/robots.txt", nil, nil)); strings.Contains(got, "GPTBot") {
		t.Errorf("a refused form was saved:\n%s", got)
	}
	res := post(form, func(*http.Request) {})
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != at {
		t.Fatalf("save: %d to %q\n%s", res.StatusCode, res.Header.Get("Location"), s.Body(res))
	}
	after := func(r *http.Request) {
		super(r)
		for _, c := range res.Cookies() {
			r.AddCookie(c)
		}
	}
	check(s, want{at, after, 200, []string{"Saved.", `<option value="hide" selected>`, "/account\n/staff</textarea>"}, nil},
		want{"/robots.txt", nil, 200, []string{"GPTBot", "Disallow: /search"}, nil})

	form = s.Form(at, super).With("searchEngines", "nope")
	if res := post(form, func(*http.Request) {}); res.StatusCode != 400 || !strings.Contains(s.Body(res), `role="alert"`) {
		t.Errorf("a refused value: %d", res.StatusCode)
	}
}

// kinds is an extension with a setting of every kind the form can show.
type kinds struct{ saved, tested json.RawMessage }

func (*kinds) Name() string { return "kinds" }
func (k *kinds) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("superdash.pages/v1"), WorksWith: extkit.IDs("settings/v1")}
}
func (k *kinds) Register(app core.App, _ extkit.Config) error {
	settingsv1.Add(app, k)
	superdashv1.Contract.Provide(app, superdashv1.Pages{Name: "kinds", Files: mapFS(map[string]string{
		"index.ts": "import settings from 'settings'; export default settings('kinds')", "index.ets": "<%- include('settings') %>"})})
	return nil
}
func (k *kinds) Info() settingsv1.Info {
	return settingsv1.Info{Extension: "kinds", Title: "Kinds", Fields: []settingsv1.Field{
		{Key: "on", Label: "On", Type: settingsv1.FieldBool}, {Key: "off", Label: "Off", Type: settingsv1.FieldBool},
		{Key: "n", Label: "N", Type: settingsv1.FieldNumber}, {Key: "s", Label: "S", Type: settingsv1.FieldText, Help: "<help>"},
		{Key: "key", Label: "Key", Type: settingsv1.FieldSecret, ShowIf: "off", OnRemove: "It stops."}, {Key: "hook", Label: "Hook", Type: settingsv1.FieldReadOnly},
	}, Testable: true, TestIf: "off", Notices: []settingsv1.Notice{{Page: "application", Text: "Said <here>.", Copy: "copy me"}}}
}
func (k *kinds) Get(context.Context) (json.RawMessage, error) { return k.saved, nil }
func (k *kinds) Test(_ context.Context, v json.RawMessage) error {
	if k.tested = v; !strings.Contains(string(v), `"s":"good"`) {
		return errors.New("It's <bad>.")
	}
	return nil
}
func (k *kinds) Save(_ context.Context, v json.RawMessage) (json.RawMessage, error) {
	k.saved = v
	return v, nil
}

func TestSettingsForm(t *testing.T) {
	t.Parallel()
	k := &kinds{saved: json.RawMessage(`{"on":false,"off":true,"n":1,"s":"\"><b>","other":"kept","keySet":true,"hook":"/api/hook"}`)}
	s := superdashtest.New(t, nil, settings.New(), k)
	super := s.SignedIn(devusers.SuperuserEmail)
	check(s, want{"/_/kinds/", super, 200, []string{`name="off" checked>`, `name="n" value="1"`, `value="&#34;&gt;&lt;b&gt;"`, "&lt;help&gt;",
		`type="password" id="key" name="key"`, "Set. Type to replace it.", "It stops.", `data-show-if="off"`, `value="/api/hook" readonly`, `data-copy="/api/hook"`, ">Test</button>"},
		[]string{`name="on" checked`}})
	typed := s.Form("/_/kinds/", super).With("on", "on", "n", "2.5", "s", "1.0")
	typed.Del("off")
	if res := s.Do("POST", "/_/kinds/", typed, super); res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save: %d\n%s", res.StatusCode, s.Body(res))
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

	// a secret: kept when it's left empty, removed when that's ticked, and never sent back
	if key, sent := got["key"]; key != "" || !sent || strings.Contains(string(k.saved), "hook") || strings.Contains(string(k.saved), "keySet") {
		t.Errorf("an empty secret: %s", k.saved)
	}
	k.saved = json.RawMessage(`{"off":true,"n":1,"keySet":true}`)
	f := s.Form("/_/kinds/", super)
	s.Saved(s.Do("POST", "/_/kinds/", f.With("remove.key", "on"), super))
	if !strings.Contains(string(k.saved), `"key":null`) {
		t.Errorf("a removed secret: %s", k.saved)
	}
	k.saved = json.RawMessage(`{"off":true,"n":1,"keySet":true}`)
	page := s.Body(s.Do("POST", "/_/kinds/", s.Form("/_/kinds/", super).With("action", "test", "key", "hush", "s", "typed"), super))
	if !strings.Contains(page, "It&#39;s &lt;bad&gt;.") || !strings.Contains(page, `value="typed"`) || strings.Contains(page, "hush") || !strings.Contains(string(k.tested), "hush") {
		t.Errorf("a test that fails, with %s:\n%s", k.tested, page)
	}
	if page := s.Body(s.Do("POST", "/_/kinds/", s.Form("/_/kinds/", super).With("action", "test", "s", "good"), super)); !strings.Contains(page, "It works.") {
		t.Errorf("a test that passes:\n%s", page)
	}

	// what someone else saved meanwhile isn't overwritten without asking
	f = s.Form("/_/kinds/", super)
	k.saved = json.RawMessage(`{"n":7}`)
	again := s.Refused(s.Do("POST", "/_/kinds/", f.With("n", "8"), super), "Someone else changed this")
	s.Saved(s.Do("POST", "/_/kinds/", superdashtest.ReadForm(t, again).Values, super))
	if !strings.Contains(string(k.saved), `"n":8`) {
		t.Errorf("saved the second time: %s", k.saved)
	}
}

// A page for PocketBase's own settings, which one of the app's own files can make too.
func TestAppSettings(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil, settings.New(), &kinds{saved: json.RawMessage(`{}`)})
	s.Write("own/index.ts", `import settings from 'appsettings'
export default settings([
	{ key: 'meta.appName', label: 'Name', type: 'text', required: true }, { key: 'smtp.enabled', label: 'SMTP', type: 'bool' }, { key: 'smtp.port', label: 'Port', type: 'number', showIf: 'smtp.enabled' },
	{ key: 'smtp.password', label: 'Password', type: 'secret' }, { key: 'superuserIPs', label: 'IPs', type: 'lines' },
], { notices: 'application' })`)
	s.Write("own/index.ets", "<%- include('appsettings') %>")
	super, at := s.SignedIn(devusers.SuperuserEmail), "/_/own/"
	s.Page(at, super, 200, []string{"<strong>Kinds</strong>: Said &lt;here&gt;.", `data-copy="copy me"`, "Not set"}, nil)
	f := s.Form(at, super)
	s.Saved(s.Do("POST", at, f.With("meta.appName", "Shop", "smtp.password", "hush", "superuserIPs", " 192.0.2.1 \r\n\r\n10.0.0.0/8"), super))
	if now := s.App.Settings(); now.Meta.AppName != "Shop" || now.SMTP.Password != "hush" || strings.Join(now.SuperuserIPs, " ") != "192.0.2.1 10.0.0.0/8" || now.Meta.SenderAddress == "" {
		t.Errorf("saved: %+v", now)
	}
	s.Refused(s.Do("POST", at, f.With("meta.appName", "Late"), super), "Someone else changed this")
	s.App.Settings().SuperuserIPs = nil // the test's requests come from another address
	s.Page(at, super, 200, []string{"Set. Type to replace it."}, []string{"hush"})
	page := s.Refused(s.Do("POST", at, s.Form(at, super).With("meta.appName", ""), super), "Cannot be blank")
	if !strings.Contains(page, `id="meta.appName-error"`) {
		t.Errorf("the error isn't at its field:\n%s", page)
	}
	s.Saved(s.Do("POST", at, s.Form(at, super).With("remove.smtp.password", "on"), super))
	if s.App.Settings().SMTP.Password != "" {
		t.Error("the password is still there")
	}
}

func check(s *superdashtest.Site, cases ...want) {
	s.T.Helper()
	for _, c := range cases {
		s.Page(c.path, c.as, c.status, c.has, c.hasNot)
	}
}
