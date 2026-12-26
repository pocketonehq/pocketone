package apitokens_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/api-tokens"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

const newToken = "/_/api-tokens/new"

// site is an app with some scopes: notes and notes:read share a row, files takes values, staff only superusers may hold.
func site(t *testing.T, cfg apitokens.Config) (*superdashtest.Site, *apitokens.Tokens, func(*http.Request)) {
	t.Helper()
	s := superdashtest.New(t, nil, apitokens.New(cfg))
	if err := apitokens.EnsureSchema(s.App); err != nil { // the test app is already bootstrapped
		t.Fatal(err)
	}
	tk := apitokens.For(s.App)
	for _, sc := range []apitokens.Scope{
		{Name: "notes", Title: "Notes <all>", Description: "Change notes", Paths: []string{"/api/notes/"}},
		{Name: "notes:read", Title: "Notes <all>", Description: "Read notes", Paths: []string{"/api/notes/"}, Methods: []string{"GET"}},
		{Name: "files", Title: "Files", Description: "Your files", Paths: []string{"/api/files/"}, Values: &apitokens.ScopeValues{Description: "a file id"}},
		{Name: "staff", Title: "Staff", Description: "The staff area", Paths: []string{"/api/staff/"}, Collections: []string{core.CollectionNameSuperusers}},
	} {
		tk.MustRegisterScope(sc)
	}
	return s, tk, s.SignedIn(devusers.SuperuserEmail)
}

// secretOn is the token the page shows, which has to be there once.
func secretOn(t *testing.T, page string) string {
	t.Helper()
	_, rest, found := strings.Cut(page, `<pre id="token" tabindex="0">`+apitokens.Prefix)
	if !found {
		t.Fatalf("no token in\n%s", page)
	}
	random, _, _ := strings.Cut(rest, `<`)
	secret := apitokens.Prefix + random
	if strings.Count(page, secret) != 1 {
		t.Fatal("the token is on the page more than once")
	}
	return secret
}

func TestSuperdashCreate(t *testing.T) {
	s, tk, super := site(t, apitokens.Config{})
	s.Page("/_/api-tokens/", super, 200, []string{"No API tokens yet.", newToken}, []string{"isn't built yet"})
	s.Page(newToken, super, 200, []string{"Notes &lt;all&gt;", "Read notes", "Change notes", "This app", "Only these (a file id)", `data-held="_superusers"`}, []string{"Notes <all>"})

	res := s.Do("POST", newToken, s.Form(newToken, super).With("name", "<b>ci</b>", "days", "2", "level.notes", "R", "level.files", "W", "only.files", "abc, def"), super)
	page := s.Body(res)
	if res.StatusCode != 200 || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 {
		t.Fatalf("status %d, headers %v\n%s", res.StatusCode, res.Header, page)
	}
	secret := secretOn(t, page)
	info, err := tk.Verify(secret)
	if err != nil {
		t.Fatal(err)
	}
	scopes := slices.Sorted(slices.Values(info.Scopes))
	if info.Owner.Email() != devusers.SuperuserEmail || !slices.Equal(scopes, []string{"files=abc", "files=def", "notes:read"}) {
		t.Fatalf("owner %s, scopes %v", info.Owner.Email(), scopes)
	}
	if left := info.Token.GetDateTime("expires").Time().Sub(info.Token.GetDateTime("created").Time()).Hours(); left < 47.9 || left > 48.1 {
		t.Fatalf("expires in %v hours", left)
	}
	s.Page("/_/api-tokens/", super, 200,
		[]string{"&lt;b&gt;ci&lt;/b&gt;", secret[:10] + "…", devusers.SuperuserEmail, "Notes &lt;all&gt; (read only)", "Files: abc", "Never"},
		[]string{secret, "<b>ci"})
	s.Page("/_/api-tokens/"+info.Token.Id, super, 200, []string{"&lt;b&gt;ci", "<code>files=abc</code>", "Your files", "Read notes", "/revoke"}, []string{secret, "<b>ci"})
	s.Page(newToken, super, 200, nil, []string{secret})
}

func TestSuperdashCreateForUser(t *testing.T) {
	s, tk, super := site(t, apitokens.Config{})
	page := s.Body(s.Do("POST", newToken, s.Form(newToken, super).With("name", "app", "ownerCollection", "users", "owner", devusers.UserEmail, "full", "on", "level.notes", "R"), super))
	info, err := tk.Verify(secretOn(t, page))
	if err != nil {
		t.Fatal(err)
	}
	if info.Owner.Email() != devusers.UserEmail || info.Owner.Collection().Name != "users" || len(info.Scopes) != 0 || !info.Token.GetDateTime("expires").IsZero() {
		t.Fatalf("owner %s, scopes %v, expires %s", info.Owner.Email(), info.Scopes, info.Token.GetString("expires"))
	}
	s.Page("/_/api-tokens/", super, 200, []string{"Everything its owner can do", devusers.UserEmail}, nil)
}

func TestSuperdashRefusals(t *testing.T) {
	s, tk, super := site(t, apitokens.Config{})
	form := s.Form(newToken, super)
	for _, c := range []struct {
		why  string
		with []string
	}{
		{"Choose what the token can do", nil},
		{"Enter how many days", []string{"full", "on", "days", "-1"}},
		{"Enter how many days", []string{"full", "on", "days", "soon"}},
		{"Enter the owner&#39;s email or id.", []string{"full", "on", "ownerCollection", "users"}},
		{"Owner not found.", []string{"full", "on", "ownerCollection", "users", "owner", "nobody@example.com"}},
		{"records can&#39;t hold the", []string{"ownerCollection", "users", "owner", devusers.UserEmail, "level.staff", "W"}},
	} {
		typed := append([]string{"name", "<i>kept", "only.files", "abc"}, c.with...)
		again := superdashtest.ReadForm(t, s.Refused(s.Do("POST", newToken, form.With(typed...), super), c.why)).Values
		for i := 0; i < len(typed); i += 2 {
			if again.Get(typed[i]) != typed[i+1] {
				t.Errorf("%s: %s is %q, typed %q", c.why, typed[i], again.Get(typed[i]), typed[i+1])
			}
		}
	}
	if all, err := tk.List(nil); err != nil || len(all) != 0 {
		t.Fatalf("%d tokens, %v", len(all), err)
	}
}

// In a build where superusers can't own tokens, the form starts with a collection that can.
func TestSuperdashOwnersOnlyUsers(t *testing.T) {
	s, _, super := site(t, apitokens.Config{Collections: []string{"users"}})
	if got := s.Form(newToken, super).Values.Get("ownerCollection"); got != "users" {
		t.Fatalf("starts with %q", got)
	}
}

func TestSuperdashRevoke(t *testing.T) {
	s, tk, super := site(t, apitokens.Config{})
	owner, err := s.App.FindAuthRecordByEmail("users", devusers.UserEmail)
	if err != nil {
		t.Fatal(err)
	}
	secret, rec, err := tk.Create(owner, apitokens.CreateOptions{Name: "<i>old", ClientId: "agent"})
	if err != nil {
		t.Fatal(err)
	}
	at := "/_/api-tokens/" + rec.Id + "/revoke"
	s.Page("/_/api-tokens/", super, 200, []string{at, "oauth: agent"}, nil)
	s.Page(at, super, 200, []string{"&lt;i&gt;old", "stops working", devusers.UserEmail}, []string{"<i>old"})
	if _, err := tk.Verify(secret); err != nil {
		t.Fatalf("opening the page revoked it: %v", err)
	}
	s.Saved(s.Do("POST", at, url.Values{}, super))
	if _, err := tk.Verify(secret); err != apitokens.ErrInvalid {
		t.Fatalf("still works: %v", err)
	}
	s.Page(at, super, 404, nil, nil)
}

func TestSuperdashSuperusersOnly(t *testing.T) {
	s, tk, super := site(t, apitokens.Config{})
	owner, err := s.App.FindAuthRecordByEmail("users", devusers.UserEmail)
	if err != nil {
		t.Fatal(err)
	}
	_, rec, err := tk.Create(owner, apitokens.CreateOptions{Name: "theirs"})
	if err != nil {
		t.Fatal(err)
	}
	s.Page("/_/api-tokens/nope", super, 404, nil, nil)
	user := s.SignedIn(devusers.UserEmail)
	s.Page("/_/api-tokens/", user, 404, nil, nil)
	s.Page(newToken, user, 404, nil, nil)
	s.Page("/_/api-tokens/"+rec.Id, user, 404, nil, []string{rec.GetString("prefix")})
}
