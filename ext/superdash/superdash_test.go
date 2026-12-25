package superdash

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/pages"
)

type site struct {
	t   *testing.T
	app *tests.TestApp
	h   http.Handler
	// pages is the app's pb_pages.
	pages string
}

// newSite serves an app the way apis.Serve does, PocketBase's own dashboard included, with the devusers accounts.
func newSite(t *testing.T, layers extkit.Config, more ...extkit.Extension) *site {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	cheapPasswords(t, app)
	if err := devusers.Ensure(app); err != nil {
		t.Fatal(err)
	}
	setMFA(t, app, false) // the test app's users collection has it on
	plan := func(string) extkit.Config { return layers }
	dir := t.TempDir()
	jsvm.MustRegister(app, jsvm.Config{HooksDir: filepath.Join(dir, "pb_hooks"), MigrationsDir: filepath.Join(dir, "pb_migrations"), TypesDir: dir})
	s := &site{t: t, app: app, pages: filepath.Join(dir, "pb_pages")}
	exts := append([]extkit.Extension{New(Config{}), pages.New(pages.Config{Dir: s.pages, RescanInterval: time.Nanosecond})}, more...)
	if _, err := extkit.Setup(app, exts, plan, nil); err != nil {
		t.Fatal(err)
	}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	err = app.OnServe().Trigger(&core.ServeEvent{App: app, Router: r}, func(e *core.ServeEvent) error {
		// the wildcard PocketBase mounts its dashboard on, which Superdash's routes must live beside
		e.Router.GET("/_/{path...}", func(e *core.RequestEvent) error { return e.String(http.StatusOK, "stock") })
		s.h, err = e.Router.BuildMux()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// cheapPasswords lowers the hashing cost of the test app's passwords: every sign-in checks several, and at the real
// cost under -race the tests take a minute.
func cheapPasswords(t *testing.T, app core.App) {
	t.Helper()
	cols, err := app.FindAllCollections(core.CollectionTypeAuth)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cols {
		c.Fields.GetByName(core.FieldNamePassword).(*core.PasswordField).Cost = bcrypt.MinCost
		if err := app.Save(c); err != nil {
			t.Fatal(err)
		}
		// PocketBase checks a failed sign-in against an existing record, so the seeded hashes count too
		recs, err := app.FindAllRecords(c)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range recs {
			r.SetPassword("1234567890")
			if err := app.SaveNoValidate(r); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func setMFA(t *testing.T, app core.App, on bool) {
	t.Helper()
	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	col.OTP.Enabled, col.MFA.Enabled, col.MFA.Rule = true, on, ""
	if err := app.Save(col); err != nil {
		t.Fatal(err)
	}
}

func (s *site) do(method, path string, form url.Values, set func(*http.Request)) *http.Response {
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if set != nil {
		set(req)
	}
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	return rec.Result()
}

func body(t *testing.T, res *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func creds(identity, password string) url.Values {
	return url.Values{"identity": {identity}, "password": {password}}
}

func session(res *http.Response) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == sessionCookie {
			return c
		}
	}
	return nil
}

func TestSignIn(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)

	if page := body(t, s.do("GET", "/_/", nil, nil)); !strings.Contains(page, `name="identity"`) || strings.Contains(page, "users") {
		t.Errorf("the sign-in page:\n%s", page)
	}
	if got := body(t, s.do("GET", "/_/assets/x.js", nil, nil)); got != "stock" {
		t.Errorf("PocketBase's dashboard files: %q", got)
	}

	if res := s.do("GET", LoginPath, nil, nil); res.Header.Get("Location") != HomePath { // a reload after a failed sign-in
		t.Errorf("GET %s: %d", LoginPath, res.StatusCode)
	}

	for _, c := range []struct{ collection, email, has, hasNot string }{
		{core.CollectionNameSuperusers, devusers.SuperuserEmail, "(superuser)", "nothing here"},
		{"users", devusers.UserEmail, "(users)", "/_classic/\">"},
	} {
		res := s.do("POST", LoginPath, creds(c.email, devusers.Password), nil)
		cookie := session(res)
		if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != HomePath || cookie == nil {
			t.Fatalf("%s: status %d, location %q, cookie %v", c.collection, res.StatusCode, res.Header.Get("Location"), cookie)
		}
		if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != HomePath || cookie.MaxAge <= 0 {
			t.Errorf("%s: cookie %v", c.collection, cookie)
		}
		home := body(t, s.do("GET", "/_/", nil, func(r *http.Request) { r.AddCookie(cookie) }))
		if !strings.Contains(home, c.email) || !strings.Contains(home, c.has) || strings.Contains(home, c.hasNot) {
			t.Errorf("%s: home page:\n%s", c.collection, home)
		}
		// the cookie is the dashboard's: it signs nothing in on the API
		if res := s.do("GET", "/api/collections", nil, func(r *http.Request) { r.AddCookie(cookie) }); res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: the API with only the cookie: %d", c.collection, res.StatusCode)
		}
	}

	out := session(s.do("POST", LogoutPath, url.Values{}, nil))
	if out == nil || out.MaxAge >= 0 || out.Value != "" {
		t.Errorf("sign out: cookie %v", out)
	}
}

func TestSignInRefused(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	for name, c := range map[string]struct {
		form   url.Values
		status int
	}{
		"wrong password":        {creds(devusers.UserEmail, "nope"), http.StatusUnauthorized},
		"no such account":       {creds("nobody@example.com", devusers.Password), http.StatusUnauthorized},
		"nothing typed":         {creds("", ""), http.StatusUnauthorized},
		"escapes what you type": {creds(`"><script>x`, "nope"), http.StatusUnauthorized},
	} {
		res := s.do("POST", LoginPath, c.form, nil)
		if res.StatusCode != c.status || session(res) != nil {
			t.Errorf("%s: status %d (want %d), cookie %v", name, res.StatusCode, c.status, session(res))
		}
		if strings.Contains(body(t, res), "<script>x") {
			t.Errorf("%s: unescaped input", name)
		}
	}

	for _, path := range []string{LoginPath, LogoutPath} {
		res := s.do("POST", path, creds(devusers.UserEmail, devusers.Password), func(r *http.Request) {
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		})
		if res.StatusCode != http.StatusForbidden || session(res) != nil {
			t.Errorf("%s from another site: %d", path, res.StatusCode)
		}
	}
}

// A collection with MFA on can't finish signing in here yet: the password alone must not be enough.
func TestMFANotBypassed(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	setMFA(t, s.app, true)
	res := s.do("POST", LoginPath, creds(devusers.UserEmail, devusers.Password), nil)
	if res.StatusCode != http.StatusForbidden || session(res) != nil || !strings.Contains(body(t, res), "second sign-in step") {
		t.Errorf("status %d, cookie %v", res.StatusCode, session(res))
	}
}

// The superuser IP allowlist covers the session cookie as it does the API's token.
func TestSuperuserIPs(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	cookie := session(s.do("POST", LoginPath, creds(devusers.SuperuserEmail, devusers.Password), nil))
	s.app.Settings().SuperuserIPs = []string{"10.9.9.9"}
	res := s.do("GET", "/_/", nil, func(r *http.Request) { r.AddCookie(cookie) })
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("home from another address: %d", res.StatusCode)
	}
	if res := s.do("POST", LoginPath, creds(devusers.SuperuserEmail, devusers.Password), nil); session(res) != nil || res.StatusCode != http.StatusForbidden {
		t.Errorf("superuser sign-in from another address: %d", res.StatusCode)
	}
	if res := s.do("POST", LoginPath, creds(devusers.UserEmail, devusers.Password), nil); session(res) == nil {
		t.Errorf("a regular user from another address: %d", res.StatusCode)
	}
}

func TestCollectionsSetting(t *testing.T) {
	t.Parallel()
	s := newSite(t, extkit.Config{{"collections": []any{"clients"}}})
	if res := s.do("POST", LoginPath, creds(devusers.UserEmail, devusers.Password), nil); session(res) != nil {
		t.Error("a collection that isn't listed signed in")
	}
	if res := s.do("POST", LoginPath, creds(devusers.SuperuserEmail, devusers.Password), nil); session(res) == nil {
		t.Error("superusers can always sign in")
	}
}

// One email in two collections: the password says which account is meant, and the superuser wins when it fits both.
func TestSameEmailTwice(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	rec, err := s.app.FindAuthRecordByEmail("users", devusers.UserEmail)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ userPassword, typed, want string }{
		{"user-password", devusers.Password, "(superuser)"},
		{"user-password", "user-password", "(users)"},
		{devusers.Password, devusers.Password, "(superuser)"},
	} {
		rec.SetEmail(devusers.SuperuserEmail)
		rec.SetPassword(c.userPassword)
		if err := s.app.Save(rec); err != nil {
			t.Fatal(err)
		}
		cookie := session(s.do("POST", LoginPath, creds(devusers.SuperuserEmail, c.typed), nil))
		if cookie == nil {
			t.Fatalf("%+v: not signed in", c)
		}
		if home := body(t, s.do("GET", "/_/", nil, func(r *http.Request) { r.AddCookie(cookie) })); !strings.Contains(home, c.want) {
			t.Errorf("%+v: home page:\n%s", c, home)
		}
	}
}

func TestClassic(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	res := s.do("GET", ClassicPath, nil, nil)
	page := body(t, res)
	_, script, ok := strings.Cut(page, `src="./assets/`)
	if res.StatusCode != http.StatusOK || !ok {
		t.Fatalf("classic: %d\n%s", res.StatusCode, page)
	}
	script, _, _ = strings.Cut(script, `"`)
	// what the page loads and calls, from its own address
	base, _ := url.Parse("http://example.com" + ClassicPath)
	for _, ref := range []string{"./assets/" + script, "../api/health", "../_/extensions.js"} {
		u, err := base.Parse(ref)
		if err != nil {
			t.Fatal(err)
		}
		if res := s.do("GET", u.Path, nil, nil); res.StatusCode != http.StatusOK {
			t.Errorf("%s from the classic dashboard (%s): %d", ref, u.Path, res.StatusCode)
		}
	}
	// PocketBase's policy, copied because it isn't exported: this fails when upstream changes it
	stock := s.do("GET", "/_/extensions.js", nil, nil).Header.Get("Content-Security-Policy")
	if got := res.Header.Get("Content-Security-Policy"); got != stock {
		t.Errorf("classicCSP is out of date:\n got %s\nwant %s", got, stock)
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
	if _, err := extkit.Setup(app, []extkit.Extension{New(Config{})}, nil, nil); err != nil {
		t.Fatal(err)
	}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	s := &site{t: t, app: app}
	err = app.OnServe().Trigger(&core.ServeEvent{App: app, Router: r}, func(e *core.ServeEvent) error {
		e.Router.GET("/_/{path...}", func(e *core.RequestEvent) error { return e.String(http.StatusOK, "stock") })
		s.h, err = e.Router.BuildMux()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/_/", LoginPath} {
		if got := body(t, s.do("GET", path, nil, nil)); got != "stock" {
			t.Errorf("%s: %q", path, got)
		}
	}
}
