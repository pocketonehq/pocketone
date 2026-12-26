package superdash_test

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestColorScheme(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	user := s.SignedIn(devusers.UserEmail)
	const auto, dark = `<html lang="en">`, `<html lang="en" data-scheme="dark">`
	pressed := func(value string) string { return `name="scheme" value="` + value + `" aria-pressed="true"` }

	s.Page("/_/nope?a=1&b=%22", user, 404, []string{auto, pressed("")}, []string{pressed("dark")})

	set := func(scheme, back string) *http.Response {
		return s.Do("POST", superdash.ColorSchemePath, url.Values{"scheme": {scheme}}, func(r *http.Request) {
			user(r)
			r.Header.Set("Referer", back)
		})
	}
	res := set("dark", "http://example.com/_/nope?a=1&b=%22")
	if to := res.Header.Get("Location"); res.StatusCode != http.StatusSeeOther || to != "/_/nope?a=1&b=%22" {
		t.Errorf("%d to %q", res.StatusCode, to)
	}
	cookies := res.Cookies()
	if len(cookies) != 1 || cookies[0].Path != "/_/" || cookies[0].SameSite != http.SameSiteLaxMode || !cookies[0].HttpOnly || cookies[0].MaxAge <= 0 {
		t.Fatalf("cookies %v", cookies)
	}
	s.Page("/_/", superdashtest.After(user, res), 200, []string{dark, pressed("dark")}, []string{pressed("")})
	s.Page(superdash.LoginPath, superdashtest.After(nil, res), 200, []string{dark, "Sign in"}, nil)
	s.Page(superdash.LoginPath+"/forgot", superdashtest.After(nil, res), 200, []string{dark}, nil)

	for _, scheme := range []string{"", "junk"} {
		if c := set(scheme, "/_/").Cookies(); len(c) != 1 || c[0].MaxAge >= 0 {
			t.Errorf("%q: cookies %v", scheme, c)
		}
	}
	s.Page("/_/", func(r *http.Request) {
		user(r)
		r.AddCookie(&http.Cookie{Name: cookies[0].Name, Value: "junk"})
	}, 200, []string{auto, pressed("")}, []string{"junk"})

	for _, back := range []string{"", "https://evil.example/x", "http://example.com//evil.example/_/", `http://example.com/\evil.example/_/`, "http://example.com/_/../x", "http://example.com/_/%2e%2e//evil.example", "http://example.com/_/login/otp", "javascript:alert(1)", "http://%zz"} {
		if to := set("light", back).Header.Get("Location"); to != superdash.HomePath {
			t.Errorf("from %q it leads to %q", back, to)
		}
	}
	crossSite := s.Do("POST", superdash.ColorSchemePath, url.Values{"scheme": {"dark"}}, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") })
	if crossSite.StatusCode != http.StatusForbidden {
		t.Errorf("from another site: %d", crossSite.StatusCode)
	}
}

// The choice only works on colors that follow color-scheme.
func TestStylesFollowTheScheme(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	scheme := regexp.MustCompile(`@media[^{]*prefers-color-scheme`)
	for _, file := range []string{"superdash.css", "collections/collections.css", "collections/editor.css", "schema/schema.css", "api-preview/api-preview.css"} {
		if css := s.Page("/_/"+file, super, 200, nil, nil); scheme.MatchString(css) || strings.Contains(file, "edit") && !strings.Contains(css, "[data-scheme=dark]") {
			t.Errorf("%s doesn't follow the header's choice", file)
		}
	}
}
