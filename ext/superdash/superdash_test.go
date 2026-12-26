package superdash_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/superdash"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSignIn(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)

	if page := s.Body(s.Do("GET", superdash.LoginPath, nil, nil)); !strings.Contains(page, `name="identity"`) || strings.Contains(page, "<small>users</small>") {
		t.Errorf("the sign-in page:\n%s", page)
	}
	if got := s.Body(s.Do("GET", "/_/assets/x.js", nil, nil)); got != "stock" {
		t.Errorf("PocketBase's dashboard files: %q", got)
	}

	for _, c := range []struct{ collection, email, has, hasNot string }{
		{core.CollectionNameSuperusers, devusers.SuperuserEmail, "<small>Superuser</small>", "nothing here"},
		{"users", devusers.UserEmail, "<small>users</small>", "/_/switch"},
	} {
		res := s.Do("POST", superdash.LoginPath, creds(c.email, devusers.Password), nil)
		cookie := session(res)
		if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != superdash.HomePath || cookie == nil {
			t.Fatalf("%s: status %d, location %q, cookie %v", c.collection, res.StatusCode, res.Header.Get("Location"), cookie)
		}
		if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != superdash.HomePath || cookie.MaxAge <= 0 {
			t.Errorf("%s: cookie %v", c.collection, cookie)
		}
		home := s.Body(s.Do("GET", "/_/", nil, func(r *http.Request) { r.AddCookie(cookie) }))
		if !strings.Contains(home, c.email) || !strings.Contains(home, c.has) || strings.Contains(home, c.hasNot) {
			t.Errorf("%s: home page:\n%s", c.collection, home)
		}
		// the cookie is the dashboard's: it signs nothing in on the API
		if res := s.Do("GET", "/api/collections", nil, func(r *http.Request) { r.AddCookie(cookie) }); res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: the API with only the cookie: %d", c.collection, res.StatusCode)
		}
	}

	out := session(s.Do("POST", superdash.LogoutPath, url.Values{}, nil))
	if out == nil || out.MaxAge >= 0 || out.Value != "" {
		t.Errorf("sign out: cookie %v", out)
	}
}

func TestSignInRefused(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	for name, c := range map[string]struct {
		form   url.Values
		status int
	}{
		"wrong password":        {creds(devusers.UserEmail, "nope"), http.StatusUnauthorized},
		"no such account":       {creds("nobody@example.com", devusers.Password), http.StatusUnauthorized},
		"nothing typed":         {creds("", ""), http.StatusUnauthorized},
		"escapes what you type": {creds(`"><script>x`, "nope"), http.StatusUnauthorized},
	} {
		res := s.Do("POST", superdash.LoginPath, c.form, nil)
		if res.StatusCode != c.status || session(res) != nil {
			t.Errorf("%s: status %d (want %d), cookie %v", name, res.StatusCode, c.status, session(res))
		}
		if strings.Contains(s.Body(res), "<script>x") {
			t.Errorf("%s: unescaped input", name)
		}
	}

	for _, path := range []string{superdash.LoginPath, superdash.LogoutPath} {
		res := s.Do("POST", path, creds(devusers.UserEmail, devusers.Password), func(r *http.Request) {
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		})
		if res.StatusCode != http.StatusForbidden || session(res) != nil {
			t.Errorf("%s from another site: %d", path, res.StatusCode)
		}
	}
}

// The superuser IP allowlist covers the session cookie as it does the API's token.
func TestSuperuserIPs(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	cookie := session(s.Do("POST", superdash.LoginPath, creds(devusers.SuperuserEmail, devusers.Password), nil))
	s.App.Settings().SuperuserIPs = []string{"10.9.9.9"}
	res := s.Do("GET", "/_/", nil, func(r *http.Request) { r.AddCookie(cookie) })
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("home from another address: %d", res.StatusCode)
	}
	if res := s.Do("POST", superdash.LoginPath, creds(devusers.SuperuserEmail, devusers.Password), nil); session(res) != nil || res.StatusCode != http.StatusForbidden {
		t.Errorf("superuser sign-in from another address: %d", res.StatusCode)
	}
	if res := s.Do("POST", superdash.LoginPath, creds(devusers.UserEmail, devusers.Password), nil); session(res) == nil {
		t.Errorf("a regular user from another address: %d", res.StatusCode)
	}
}

func TestCollectionsSetting(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, extkit.Config{{"collections": []any{"clients"}}})
	if res := s.Do("POST", superdash.LoginPath, creds(devusers.UserEmail, devusers.Password), nil); session(res) != nil {
		t.Error("a collection that isn't listed signed in")
	}
	if res := s.Do("POST", superdash.LoginPath, creds(devusers.SuperuserEmail, devusers.Password), nil); session(res) == nil {
		t.Error("superusers can always sign in")
	}
}

// One email in two collections: the password says which account is meant, and the superuser wins when it fits both.
func TestSameEmailTwice(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	rec, err := s.App.FindAuthRecordByEmail("users", devusers.UserEmail)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ userPassword, typed, want string }{
		{"user-password", devusers.Password, "<small>Superuser</small>"},
		{"user-password", "user-password", "<small>users</small>"},
		{devusers.Password, devusers.Password, "<small>Superuser</small>"},
	} {
		rec.SetEmail(devusers.SuperuserEmail)
		rec.SetPassword(c.userPassword)
		if err := s.App.Save(rec); err != nil {
			t.Fatal(err)
		}
		cookie := session(s.Do("POST", superdash.LoginPath, creds(devusers.SuperuserEmail, c.typed), nil))
		if cookie == nil {
			t.Fatalf("%+v: not signed in", c)
		}
		if home := s.Body(s.Do("GET", "/_/", nil, func(r *http.Request) { r.AddCookie(cookie) })); !strings.Contains(home, c.want) {
			t.Errorf("%+v: home page:\n%s", c, home)
		}
	}
}

// auth signs PocketBase's own dashboard in: it sends its token itself.
func auth(t *testing.T, s *superdashtest.Site, collection, email string) func(*http.Request) {
	t.Helper()
	rec, err := s.App.FindAuthRecordByEmail(collection, email)
	if err != nil {
		t.Fatal(err)
	}
	token, err := rec.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	return func(r *http.Request) { r.Header.Set("Authorization", token) }
}

// PocketBase's dashboard opens at /_/ until a superuser chooses Superdash, whose own pages open either way. The choice is
// the superuser's, in any browser.
func TestSwitch(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	stock := func(name, path string, as func(*http.Request), want bool) {
		t.Helper()
		res := s.Do("GET", path, nil, as)
		if got := s.Body(res) == "stock"; got != want || (want && res.Header.Get("Cache-Control") != "no-store") {
			t.Errorf("%s, %s is PocketBase's: %v, want %v (%v)", name, path, got, want, res.Header)
		}
	}
	ask := func(as func(*http.Request), to string, want bool) *http.Response {
		t.Helper()
		res := s.Do("POST", superdash.SwitchPath, url.Values{"to": {to}}, as)
		if got := s.Body(res); res.StatusCode != 200 || !strings.Contains(got, fmt.Sprintf(`"superdash":%v`, want)) || (session(res) != nil) != want {
			t.Errorf("to %q: %d %s, cookies %v", to, res.StatusCode, got, res.Cookies())
		}
		return res
	}
	dashboard := auth(t, s, core.CollectionNameSuperusers, devusers.SuperuserEmail)

	stock("signed out", "/_/", nil, true)
	ask(dashboard, "", false) // no choice yet
	super := superdashtest.After(nil, ask(dashboard, "superdash", true))
	stock("chose Superdash", "/_/", super, false)
	stock("a link made for PocketBase's", "/_/?classic", super, true)
	s.Page("/_/", super, 200, []string{`action="/_/switch"`, `name="to" value="stock"`, "Go back to the old superadmin"}, nil)
	stock("another browser, signed out", "/_/", nil, true)
	stock("another browser, once it asked", "/_/", superdashtest.After(nil, ask(dashboard, "", true)), false)

	if res := s.Do("POST", superdash.SwitchPath, url.Values{"to": {"stock"}}, super); res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/_/" {
		t.Errorf("back: %d, %q", res.StatusCode, res.Header.Get("Location"))
	}
	stock("went back", "/_/", super, true)
	ask(dashboard, "", false)
	s.Page("/_/logs/", super, 200, []string{"<h1>Logs</h1>"}, nil)

	// signing in on Superdash's own page chooses it, and signing in to see one of its pages doesn't
	res := s.Do("GET", "/_/logs/", nil, nil)
	res = s.Do("POST", superdash.LoginPath, creds(devusers.SuperuserEmail, devusers.Password), superdashtest.After(nil, res))
	if res.Header.Get("Location") != "/_/logs/" {
		t.Errorf("signed in to see a page: %q", res.Header.Get("Location"))
	}
	stock("signed in to see a page", "/_/", superdashtest.After(nil, res), true)
	stock("signed in on Superdash's page", "/_/", s.SignedIn(devusers.SuperuserEmail), false)

	// PocketBase's is for superusers only
	stock("a user", "/_/", s.SignedIn(devusers.UserEmail), false)

	for name, as := range map[string]func(*http.Request){
		"a user's token": auth(t, s, "users", devusers.UserEmail), "no token at all": func(r *http.Request) { r.Header.Set("Authorization", "nope") },
	} {
		if res := s.Do("POST", superdash.SwitchPath, url.Values{"to": {"superdash"}}, as); res.StatusCode != http.StatusUnauthorized || session(res) != nil {
			t.Errorf("%s: %d", name, res.StatusCode)
		}
	}
	if res := s.Do("POST", superdash.SwitchPath, url.Values{"to": {"stock"}}, func(r *http.Request) { super(r); r.Header.Set("Sec-Fetch-Site", "cross-site") }); res.StatusCode != http.StatusForbidden {
		t.Errorf("from another site: %d", res.StatusCode)
	}
	if js := s.Body(s.Do("GET", "/_/extensions.js", nil, nil)); !strings.Contains(js, "Try the new Superdash!") {
		t.Errorf("PocketBase's dashboard has no way to Superdash:\n%s", js)
	}
}

// Each superuser has their own choice, and it goes when they do.
func TestChoiceIsEachSuperusers(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	other := s.Add(core.CollectionNameSuperusers, map[string]any{"email": "other@example.com", "password": devusers.Password})
	s.SignedIn(devusers.SuperuserEmail)
	names := func() (out []string) {
		entries, err := kvv1.List(s.App, "_superdash/prefs/")
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			out = append(out, strings.TrimPrefix(e.Name, "_superdash/prefs/")+" "+e.Value)
		}
		return out
	}
	first, err := s.App.FindAuthRecordByEmail(core.CollectionNameSuperusers, devusers.SuperuserEmail)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(); !slices.Equal(got, []string{first.Id + ` {"dashboard":"superdash"}`}) {
		t.Errorf("saved: %q", got)
	}
	if res := s.Do("POST", superdash.SwitchPath, nil, auth(t, s, core.CollectionNameSuperusers, other.Email())); !strings.Contains(s.Body(res), "false") {
		t.Error("another superuser has the first one's choice")
	}
	if err := s.App.Delete(first); err != nil {
		t.Fatal(err)
	}
	if got := names(); len(got) != 0 {
		t.Errorf("after the superuser is deleted: %q", got)
	}
}

// The sign-in page has an address of its own, since /_/ is PocketBase's dashboard for whoever is signed out.
func TestSignInPage(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	s.Page(superdash.LoginPath, nil, 200, []string{`name="identity"`}, nil)
	if res := s.Do("GET", superdash.LoginPath, nil, s.SignedIn(devusers.UserEmail)); res.Header.Get("Location") != superdash.HomePath {
		t.Errorf("signed in already: %d", res.StatusCode)
	}
	if res := s.Do("POST", superdash.LogoutPath, url.Values{}, nil); res.Header.Get("Location") != superdash.LoginPath {
		t.Errorf("signing out leads to %q", res.Header.Get("Location"))
	}
	for _, path := range []string{"/new", "/confirm-verification"} {
		if res := s.Do("GET", superdash.LoginPath+path, nil, nil); res.Header.Get("Location") != superdash.LoginPath {
			t.Errorf("%s leads to %q", path, res.Header.Get("Location"))
		}
	}
}

// Without Pages there's nothing to serve the dashboard's pages, so PocketBase's stays.
func TestWithoutPages(t *testing.T) {
	t.Parallel()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if _, err := extkit.Setup(app, []extkit.Extension{superdash.New(superdash.Config{})}, nil, nil); err != nil {
		t.Fatal(err)
	}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	s := &superdashtest.Site{T: t, App: app}
	err = app.OnServe().Trigger(&core.ServeEvent{App: app, Router: r}, func(e *core.ServeEvent) error {
		e.Router.GET("/_/{path...}", func(e *core.RequestEvent) error { return e.String(http.StatusOK, "stock") })
		s.Handler, err = e.Router.BuildMux()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/_/", superdash.LoginPath} {
		if got := s.Body(s.Do("GET", path, nil, nil)); got != "stock" {
			t.Errorf("%s: %q", path, got)
		}
	}
}

func creds(identity, password string) url.Values {
	return url.Values{"identity": {identity}, "password": {password}}
}

func session(res *http.Response) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == "pb_superdash" {
			return c
		}
	}
	return nil
}
