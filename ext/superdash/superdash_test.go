package superdash_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/superdash"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSignIn(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)

	if page := s.Body(s.Do("GET", "/_/", nil, nil)); !strings.Contains(page, `name="identity"`) || strings.Contains(page, ">users</span>") {
		t.Errorf("the sign-in page:\n%s", page)
	}
	if got := s.Body(s.Do("GET", "/_/assets/x.js", nil, nil)); got != "stock" {
		t.Errorf("PocketBase's dashboard files: %q", got)
	}

	if res := s.Do("GET", superdash.LoginPath, nil, nil); res.Header.Get("Location") != superdash.HomePath { // a reload after a failed sign-in
		t.Errorf("GET %s: %d", superdash.LoginPath, res.StatusCode)
	}

	for _, c := range []struct{ collection, email, has, hasNot string }{
		{core.CollectionNameSuperusers, devusers.SuperuserEmail, ">superuser</span>", "nothing here"},
		{"users", devusers.UserEmail, ">users</span>", "/_/switch"},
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
		{"user-password", devusers.Password, ">superuser</span>"},
		{"user-password", "user-password", ">users</span>"},
		{devusers.Password, devusers.Password, ">superuser</span>"},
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

// A cookie decides which dashboard opens at /_/. Superdash's own pages open either way.
func TestSwitch(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page("/_/", super, 200, []string{`action="/_/switch"`, `name="to" value="stock"`, "Go back to the old superadmin"}, nil)
	to := func(which string) *http.Cookie {
		t.Helper()
		res := s.Do("POST", superdash.SwitchPath, url.Values{"to": {which}}, nil)
		if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/_/" || len(res.Cookies()) != 1 {
			t.Fatalf("to %s: %d, %q, %v", which, res.StatusCode, res.Header.Get("Location"), res.Cookies())
		}
		return res.Cookies()[0]
	}
	stock := to("stock")
	if !stock.HttpOnly || stock.Path != "/_/" || stock.MaxAge <= 0 {
		t.Errorf("cookie %v", stock)
	}
	for name, sign := range map[string]func(*http.Request){"signed in": super, "signed out": func(*http.Request) {}} {
		old := func(r *http.Request) { sign(r); r.AddCookie(stock) }
		if res := s.Do("GET", "/_/", nil, old); s.Body(res) != "stock" || res.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s, /_/ isn't PocketBase's: %d, %v", name, res.StatusCode, res.Header)
		}
	}
	s.Page("/_/logs/", func(r *http.Request) { super(r); r.AddCookie(stock) }, 200, []string{"Search the logs"}, nil)
	if back := to("superdash"); back.MaxAge >= 0 || back.Value != "" {
		t.Errorf("back: cookie %v", back)
	}
	if res := s.Do("POST", superdash.SwitchPath, url.Values{"to": {"stock"}}, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }); res.StatusCode != http.StatusForbidden {
		t.Errorf("from another site: %d", res.StatusCode)
	}
	if js := s.Body(s.Do("GET", "/_/extensions.js", nil, nil)); !strings.Contains(js, "Try the new Superdash!") {
		t.Errorf("PocketBase's dashboard has no way to Superdash:\n%s", js)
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
