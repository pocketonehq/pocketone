package superdash_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSuperusers(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	const at, add = "/_/superusers", "/_/superusers/new"
	me, err := s.App.FindAuthRecordByEmail(core.CollectionNameSuperusers, devusers.SuperuserEmail)
	if err != nil {
		t.Fatal(err)
	}
	mine := at + "/" + me.Id
	check(s, want{at, super, 200, []string{mine + `">` + devusers.SuperuserEmail + `</a> <small>(you)`, "/_/collections/_superusers/sign-in"}, nil}, want{at, user, 404, nil, nil},
		want{add, user, 404, nil, nil}, want{mine, user, 404, nil, nil}, want{mine + "/delete", user, 404, nil, nil}, want{at + "/nope", super, 404, nil, nil})

	// one more
	form := s.Form(add, super)
	create := func(email, password, again string) *http.Response {
		return s.Do("POST", add, form.With("email", email, "password", password, "passwordConfirm", again), super)
	}
	page := s.Refused(create("new@example.com", "longenough1", "different1"), `id="passwordConfirm-error"`)
	if strings.Contains(page, "longenough1") || !strings.Contains(page, `value="new@example.com"`) {
		t.Error("the password is on the page, or the email is lost")
	}
	s.Refused(create(devusers.SuperuserEmail, "longenough1", "longenough1"), `id="email-error"`)
	s.Saved(create("new@example.com", "longenough1", "longenough1"))
	rec, err := s.App.FindAuthRecordByEmail(core.CollectionNameSuperusers, "new@example.com")
	if err != nil || !rec.ValidatePassword("longenough1") {
		t.Fatalf("not added: %v", err)
	}
	other := at + "/" + rec.Id
	signIn := func(email, password string) func(*http.Request) {
		t.Helper()
		res := s.Do("POST", superdash.LoginPath, url.Values{"identity": {email}, "password": {password}}, nil)
		if len(res.Cookies()) == 0 {
			t.Fatalf("%s can't sign in", email)
		}
		return superdashtest.After(nil, res)
	}
	them := signIn("new@example.com", "longenough1")

	// someone else's: signed out, renamed, a new password
	s.Do("POST", other, url.Values{"action": {"signout"}}, super) // it's a page of its own, which asks
	check(s, want{at, them, 200, nil, nil}, want{other + "/signout", super, 200, []string{"new@example.com", "every device"}, []string{"stay signed in"}},
		want{mine + "/signout", super, 200, []string{"stay signed in"}, nil}, want{other + "/signout", user, 404, nil, nil})
	res := s.Do("POST", other+"/signout", nil, super)
	s.Saved(res)
	check(s, want{at, them, 401, nil, nil}, want{other, superdashtest.After(super, res), 200, []string{"Signed new@example.com out everywhere."}, []string{"This is the account"}})
	f := s.Form(other, super)
	s.Saved(s.Do("POST", other, f.With("email", "renamed@example.com"), super))
	s.Refused(s.Do("POST", other, f.With("email", "again@example.com"), super), "Someone else changed this")
	if r := s.Record(core.CollectionNameSuperusers, rec.Id); r.Email() != "renamed@example.com" || !r.ValidatePassword("longenough1") {
		t.Errorf("renamed: %v", r.Email())
	}
	page = s.Refused(s.Do("POST", other, s.Form(other, super).With("password", "short", "passwordConfirm", "short"), super), `id="password-error"`)
	if strings.Contains(page, `value="short"`) {
		t.Error("the password is on the page")
	}
	s.Saved(s.Do("POST", other, s.Form(other, super).With("password", "longenough2", "passwordConfirm", "longenough2"), super))
	them = signIn("renamed@example.com", "longenough2")

	// your own: this browser stays signed in, with a session like the one it had, and the others don't
	elsewhere := s.SignedIn(devusers.SuperuserEmail)
	res = s.Do("POST", mine, s.Form(mine, super).With("password", "longenough3", "passwordConfirm", "longenough3"), super)
	s.Saved(res)
	check(s, want{at, super, 401, nil, nil}, want{at, elsewhere, 401, nil, nil})
	super = superdashtest.After(nil, res)
	check(s, want{mine, super, 200, []string{"Saved " + devusers.SuperuserEmail, "This is the account"}, nil})
	old := s.Do("POST", superdash.LoginPath, url.Values{"identity": {devusers.SuperuserEmail}, "password": {"longenough3"}}, nil).Cookies()[0]
	for _, c := range res.Cookies() {
		if c.Name == old.Name && (c.Path != old.Path || c.MaxAge != old.MaxAge || c.HttpOnly != old.HttpOnly || c.SameSite != old.SameSite || c.Secure != old.Secure) {
			t.Errorf("the session cookie is %v, not like %v", c, old)
		}
	}
	res = s.Do("POST", mine+"/signout", nil, super)
	s.Saved(res)
	check(s, want{at, super, 401, nil, nil})
	super = superdashtest.After(nil, res)
	check(s, want{mine, super, 200, []string{"Signed out everywhere else."}, nil})
	// and from the record's page
	res = s.Do("POST", "/_/collections/_superusers/records/"+me.Id+"/signout", nil, super)
	s.Saved(res)
	super = superdashtest.After(nil, res)
	check(s, want{at, super, 200, nil, nil})

	// deleting: the others, yourself, never the last
	recs, err := s.App.FindAllRecords(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range recs {
		if r.Id != me.Id && r.Id != rec.Id {
			s.Saved(s.Do("POST", at+"/"+r.Id+"/delete", nil, super))
		}
	}
	check(s, want{mine + "/delete", super, 200, []string{"you'll be signed out"}, nil}, want{other + "/delete", super, 200, []string{"renamed@example.com"}, []string{"you'll be signed out"}})
	if res := s.Do("POST", mine+"/delete", nil, super); res.StatusCode != 303 || res.Header.Get("Location") != "/_/" {
		t.Errorf("deleting yourself: %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	check(s, want{superdash.LoginPath, super, 200, []string{`name="password"`}, nil})
	s.Refused(s.Do("POST", other+"/delete", nil, them), "only existing superuser")
	if n, _ := s.App.CountRecords(core.CollectionNameSuperusers); n != 1 {
		t.Errorf("%d superusers", n)
	}
}
