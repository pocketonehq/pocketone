package superdash_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/logger"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash"
	"pocketone.dev/ext/superdash/superdashtest"
)

// visitor is a browser: it keeps its cookies.
type visitor struct {
	s       *superdashtest.Site
	cookies map[string]string
	with    func(*http.Request) // what every request has
}

func visit(s *superdashtest.Site) *visitor { return &visitor{s: s, cookies: map[string]string{}} }

func (v *visitor) do(method, path string, form url.Values) *http.Response {
	v.s.T.Helper()
	res := v.s.Do(method, path, form, func(r *http.Request) {
		for name, value := range v.cookies {
			r.AddCookie(&http.Cookie{Name: name, Value: value})
		}
		if v.with != nil {
			v.with(r)
		}
	})
	for _, c := range res.Cookies() {
		if c.MaxAge < 0 {
			delete(v.cookies, c.Name)
		} else {
			v.cookies[c.Name] = c.Value
		}
	}
	return res
}

func (v *visitor) post(path string, pairs ...string) *http.Response {
	v.s.T.Helper()
	form := url.Values{}
	for i := 0; i < len(pairs); i += 2 {
		form.Set(pairs[i], pairs[i+1])
	}
	return v.do("POST", path, form)
}

func (v *visitor) signedIn() bool { return v.cookies["pb_superdash"] != "" }

// sees checks an answer's status and page.
func (v *visitor) sees(res *http.Response, status int, has string, hasNot ...string) string {
	v.s.T.Helper()
	page := v.s.Body(res)
	if res.StatusCode != status || !strings.Contains(page, has) {
		v.s.T.Errorf("status %d, want %d with %q in\n%s", res.StatusCode, status, has, page)
	}
	for _, w := range hasNot {
		if strings.Contains(page, w) {
			v.s.T.Errorf("shows %q", w)
		}
	}
	return page
}

// goes checks where an answer sends the browser.
func (v *visitor) goes(res *http.Response, to string) {
	v.s.T.Helper()
	if at := res.Header.Get("Location"); res.StatusCode != http.StatusSeeOther || at != to {
		v.s.T.Fatalf("status %d to %q, want %q\n%s", res.StatusCode, at, to, v.s.Body(res))
	}
}

// forge puts a sign-in under way in the cookie, as someone who edits their cookies could.
func (v *visitor) forge(flow map[string]any) {
	b, err := json.Marshal(flow)
	if err != nil {
		v.s.T.Fatal(err)
	}
	v.cookies["pb_superdash_signin"] = base64.RawURLEncoding.EncodeToString(b)
}

// mailed waits for an email to an address, which PocketBase sends in the background, and finds something in it.
func mailed(s *superdashtest.Site, to, pattern string) string {
	s.T.Helper()
	for range 200 {
		for _, m := range s.App.TestMailer.Messages() {
			if found := regexp.MustCompile(pattern).FindStringSubmatch(m.HTML); found != nil && m.To[0].Address == to {
				s.App.TestMailer.Reset()
				return found[1]
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	s.T.Fatalf("no email to %s with %s", to, pattern)
	return ""
}

const aCode = `\b(\d{8})\b`

// change saves the users collection with something changed.
func change(s *superdashtest.Site, f func(*core.Collection)) {
	s.T.Helper()
	c := s.Collection("users")
	f(c)
	if err := s.App.Save(c); err != nil {
		s.T.Fatal(err)
	}
}

func mfaOn(c *core.Collection) { c.OTP.Enabled, c.MFA.Enabled, c.MFA.Rule = true, true, "" }

func user(s *superdashtest.Site) *core.Record {
	s.T.Helper()
	r, err := s.App.FindAuthRecordByEmail("users", devusers.UserEmail)
	if err != nil {
		s.T.Fatal(err)
	}
	return r
}

func TestMFA(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	change(s, mfaOn)

	// a password, then a one-time password, and on to the page that was asked for
	v := visit(s)
	v.sees(v.do("GET", "/_/logs/?q=a+b", nil), 401, `name="password"`)
	v.goes(v.post("/_/login", "identity", devusers.UserEmail, "password", devusers.Password), "/_/login")
	if v.signedIn() {
		t.Fatal("the password alone signed in")
	}
	v.sees(v.do("GET", "/_/login", nil), 200, `name="code"`, devusers.UserEmail)
	code := mailed(s, devusers.UserEmail, aCode)
	v.sees(v.post("/_/login/code", "code", "nope"), 401, "wrong or too old")
	v.goes(v.post("/_/login/code", "code", " "+code+" "), "/_/logs/?q=a+b")
	if !v.signedIn() || v.cookies["pb_superdash_signin"] != "" {
		t.Error("not signed in, or the sign-in is still under way")
	}

	// the other way round
	v = visit(s)
	v.goes(v.post("/_/login/otp", "email", devusers.UserEmail), "/_/login")
	v.goes(v.post("/_/login/code", "code", mailed(s, devusers.UserEmail, aCode)), "/_/login")
	if v.signedIn() {
		t.Fatal("the one-time password alone signed in")
	}
	v.sees(v.do("GET", "/_/login", nil), 200, `name="password"`, "one-time password")
	v.sees(v.post("/_/login", "identity", devusers.UserEmail, "password", "nope"), 401, "Wrong")
	v.goes(v.post("/_/login", "identity", devusers.UserEmail, "password", devusers.Password), "/_/")
	if !v.signedIn() {
		t.Error("not signed in")
	}
}

func TestMFANotBypassed(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	change(s, mfaOn)
	other := s.Add("users", map[string]any{"email": "other@example.com", "verified": true})
	other.SetPassword(devusers.Password)
	if err := s.App.SaveNoValidate(other); err != nil {
		t.Fatal(err)
	}
	first := func() *visitor {
		v := visit(s)
		v.goes(v.post("/_/login", "identity", devusers.UserEmail, "password", devusers.Password), "/_/login")
		return v
	}
	refused := func(v *visitor, why string) {
		t.Helper()
		if v.signedIn() {
			t.Error("signed in: " + why)
		}
	}

	// the second step by itself
	v := visit(s)
	v.goes(v.post("/_/login/code", "code", "12345678"), "/_/login")
	refused(v, "no first step")

	// the password twice
	v = first()
	v.post("/_/login", "identity", devusers.UserEmail, "password", devusers.Password)
	refused(v, "one method twice")

	// someone else's second step: nothing is even tried outside the account that began
	v = first()
	mfa, err := s.App.FindAllMFAsByRecord(user(s))
	if err != nil || len(mfa) == 0 {
		t.Fatal(err)
	}
	s.App.TestMailer.Reset()
	w := visit(s)
	w.goes(w.post("/_/login/otp", "email", "other@example.com"), "/_/login")
	code := mailed(s, "other@example.com", aCode)
	otps, err := s.App.FindAllOTPsByRecord(other)
	if err != nil || len(otps) == 0 {
		t.Fatal(err)
	}
	w.forge(map[string]any{"mfa": mfa[0].Id, "otps": []any{map[string]any{"c": other.Collection().Id, "id": otps[0].Id}}})
	w.post("/_/login/code", "code", code)
	refused(w, "with another account's first step")

	// a made-up first step
	w = visit(s)
	w.forge(map[string]any{"mfa": "aaaaaaaaaaaaaaa"})
	w.goes(w.post("/_/login", "identity", devusers.UserEmail, "password", devusers.Password), "/_/login")
	refused(w, "made-up first step")
	w.sees(w.do("GET", "/_/login", nil), 200, "took too long")

	// a first step from too long ago
	v = first()
	if _, err := s.App.NonconcurrentDB().NewQuery("UPDATE _mfas SET created = '2020-01-01 00:00:00.000Z'").Execute(); err != nil {
		t.Fatal(err)
	}
	v.goes(v.post("/_/login/code", "code", mailed(s, devusers.UserEmail, aCode)), "/_/login")
	refused(v, "an old first step")
	v.sees(v.do("GET", "/_/login", nil), 200, "took too long")

	// a cookie that isn't one
	v = visit(s)
	v.cookies["pb_superdash_signin"] = "!!"
	v.sees(v.do("GET", "/_/login", nil), 200, `name="password"`)
}

func TestOTP(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	change(s, func(c *core.Collection) { c.OTP.Enabled = true })
	v := visit(s)
	v.sees(v.do("GET", "/_/login", nil), 200, "/_/login/otp")
	v.sees(v.do("GET", "/_/login/otp", nil), 200, `name="email"`)
	v.sees(v.post("/_/login/otp", "email", "<nope>"), 400, "&lt;nope&gt;")
	v.goes(v.post("/_/login/otp", "email", devusers.UserEmail), "/_/login")
	known := v.sees(v.do("GET", "/_/login", nil), 200, `name="code"`)
	code := mailed(s, devusers.UserEmail, aCode)

	// an address without an account gets the same pages, however many tries
	w := visit(s)
	w.goes(w.post("/_/login/otp", "email", "nobody@example.com"), "/_/login")
	unknown := w.sees(w.do("GET", "/_/login", nil), 200, `name="code"`)
	nonce := regexp.MustCompile(`nonce="[^"]+"`)
	same := func(a, b string) bool {
		return nonce.ReplaceAllString(strings.ReplaceAll(a, devusers.UserEmail, "X"), "") == nonce.ReplaceAllString(strings.ReplaceAll(b, "nobody@example.com", "X"), "")
	}
	if !same(known, unknown) {
		t.Errorf("the page tells whether an account exists:\n%s\n%s", known, unknown)
	}

	v.goes(v.post("/_/login/code", "code", code), "/_/")
	if !v.signedIn() {
		t.Error("not signed in")
	}
	v = visit(s)
	v.goes(v.post("/_/login/otp", "email", devusers.UserEmail), "/_/login")
	code = mailed(s, devusers.UserEmail, aCode)
	for range 7 {
		if a, b := v.post("/_/login/code", "code", "1"), w.post("/_/login/code", "code", "1"); a.StatusCode != b.StatusCode || !same(s.Body(a), s.Body(b)) {
			t.Error("the number of tries tells whether an account exists")
		}
	}
	v.sees(v.post("/_/login/code", "code", code), 401, "too many tries")
	if v.signedIn() {
		t.Error("the right code after too many tries signed in")
	}
}

// provider is an OAuth2 provider that signs everyone in as one account.
func provider(t *testing.T, email string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	challenge := ""
	mux.HandleFunc("GET /auth", func(w http.ResponseWriter, r *http.Request) {
		challenge = r.URL.Query().Get("code_challenge")
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		if r.PostFormValue("code") != "good" || security.S256Challenge(r.PostFormValue("code_verifier")) != challenge || r.PostFormValue("redirect_uri") != "http://example.com/api/oauth2-redirect" {
			http.Error(w, `{"error":"invalid_grant"}`, 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"a","token_type":"bearer"}`)
	})
	mux.HandleFunc("GET /me", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"sub": "1", "email": email, "email_verified": true})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestOAuth2(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	at := provider(t, devusers.UserEmail)
	providers(s, true, core.OAuth2ProviderConfig{Name: "oidc", DisplayName: "<Ours>", ClientId: "id", ClientSecret: "oidc secret",
		AuthURL: at.URL + "/auth", TokenURL: at.URL + "/token", UserInfoURL: at.URL + "/me"})
	button := "/_/login/oauth2/" + s.Collection("users").Id + "/oidc"

	// start leaves for the provider, and returns the state it was given
	start := func(v *visitor) string {
		t.Helper()
		page := v.sees(v.do("GET", "/_/crons/", nil), 401, button, "oidc secret", "<Ours>")
		if !strings.Contains(page, "Continue with &lt;Ours&gt;") || !strings.Contains(page, `src="data:image/svg`) {
			t.Errorf("the button:\n%s", page)
		}
		res := v.do("GET", button, nil)
		to, err := url.Parse(res.Header.Get("Location"))
		if err != nil || res.StatusCode != 303 || !strings.HasPrefix(to.String(), at.URL+"/auth?") {
			t.Fatalf("%d to %s", res.StatusCode, to)
		}
		if got := to.Query()["redirect_uri"]; len(got) != 1 || got[0] != "http://example.com/api/oauth2-redirect" {
			t.Errorf("redirect_uri %v", got)
		}
		if res, err := at.Client().Get(to.String()); err != nil {
			t.Fatal(err)
		} else {
			res.Body.Close()
		}
		return to.Query().Get("state")
	}
	back := func(v *visitor, state, code string) *http.Response {
		t.Helper()
		// as from another site, with PocketBase's own address in between
		res := v.do("GET", "/api/oauth2-redirect?"+url.Values{"state": {state}, "code": {code}}.Encode(), nil)
		next := res.Header.Get("Location")
		if res.StatusCode != 303 || !strings.HasPrefix(next, "/_/login/oauth2?") {
			t.Fatalf("%d to %s", res.StatusCode, next)
		}
		return v.do("GET", next, nil)
	}

	v := visit(s)
	state := start(v)
	v.goes(back(v, state, "good"), "/_/crons/")
	if !v.signedIn() {
		t.Fatal("not signed in")
	}

	// a stranger's answer: signing someone in to the attacker's account needs the attacker's state in their browser
	attacker := visit(s)
	stolen := start(attacker)
	victim := visit(s)
	victim.goes(back(victim, stolen, "good"), "/_/login")
	victim.sees(victim.do("GET", "/_/login", nil), 200, "started in another browser")
	started := visit(s)
	start(started)
	started.goes(back(started, stolen, "good"), "/_/login")
	if victim.signedIn() || started.signedIn() {
		t.Error("someone else's state signed in")
	}

	// a bad code, a cancelled one, and one answer used twice
	v = visit(s)
	state = start(v)
	v.goes(back(v, state, "bad"), "/_/login")
	v.sees(v.do("GET", "/_/login", nil), 200, "couldn&#39;t sign in here")
	v.goes(back(v, state, "good"), "/_/login")
	v = visit(s)
	v.goes(back(v, start(v), ""), "/_/login")
	v.sees(v.do("GET", "/_/login", nil), 200, "cancelled")
	if v.signedIn() {
		t.Error("signed in")
	}

	// Apple posts its answer, without the cookies
	v = visit(s)
	state = start(v)
	res := s.Do("POST", "/api/oauth2-redirect", url.Values{"state": {state}, "code": {"good"}}, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") })
	v.goes(v.do("GET", res.Header.Get("Location"), nil), "/_/crons/")

	// PocketBase's own sign-ins still end at PocketBase
	if res := s.Do("GET", "/api/oauth2-redirect?state=abc&code=x", nil, nil); res.StatusCode != 400 {
		t.Errorf("someone else's state: %d", res.StatusCode)
	}
	if res := s.Do("POST", "/api/oauth2-redirect", url.Values{"state": {"abc"}, "code": {"x"}}, nil); res.StatusCode != 400 {
		t.Errorf("someone else's posted state: %d", res.StatusCode)
	}

	// another site can't start one, and there's only what the collection has
	v = visit(s)
	v.with = func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }
	v.goes(v.do("GET", button, nil), "/_/")
	v.with = nil
	v.goes(v.do("GET", "/_/login/oauth2/users/nope", nil), "/_/login")

	// as the second step, which isn't enough by itself
	change(s, mfaOn)
	v = visit(s)
	v.goes(back(v, start(v), "good"), "/_/login")
	if v.signedIn() {
		t.Fatal("OAuth2 alone signed in")
	}
	v.goes(v.post("/_/login", "identity", devusers.UserEmail, "password", devusers.Password), "/_/crons/")
	if !v.signedIn() {
		t.Error("not signed in")
	}
}

// After signing in, only the dashboard's own pages can be next.
func TestReturnAddress(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	in := func(v *visitor) *http.Response {
		return v.post("/_/login", "identity", devusers.SuperuserEmail, "password", devusers.Password)
	}
	for next, want := range map[string]string{
		"/_/logs/?q=a%26b": "/_/logs/?q=a%26b", "/_/logs/#x": "/_/logs/", "": "/_/",
		"https://evil.test/_/": "/_/", "//evil.test/_/": "/_/", `/\evil.test`: "/_/", `/_/\evil.test`: "/_/", "javascript:alert(1)": "/_/",
		"/_/../api/x": "/_/", "/_/%2e%2e/api/x": "/_/", "/_/..": "/_/", "/api/files": "/_/", "/_/login/oauth2?code=x": "/_/", "/_/logout": "/_/",
		"/_/\t/evil.test": "/_/", "_/logs": "/_/", "https:/_/x": "/_/",
	} {
		v := visit(s)
		v.forge(map[string]any{"next": next})
		if got := in(v).Header.Get("Location"); got != want {
			t.Errorf("%q leads to %q, want %q", next, got, want)
		}
	}
	// opening the sign-in page itself starts over; what a page loads by itself isn't where to go
	v := visit(s)
	v.do("GET", "/_/logs/", nil)
	v.with = func(r *http.Request) { r.Header.Set("Sec-Fetch-Dest", "empty") }
	v.do("GET", "/_/crons/", nil)
	v.with = nil
	v.sees(v.post("/_/login", "identity", devusers.SuperuserEmail, "password", "nope"), 401, "Wrong")
	v.goes(in(v), "/_/logs/")
	v = visit(s)
	v.do("GET", "/_/logs/", nil)
	v.do("GET", "/_/login", nil)
	v.goes(in(v), "/_/")
	// signing in always makes a new session
	v = visit(s)
	v.cookies["pb_superdash"] = "planted"
	in(v)
	if got := v.cookies["pb_superdash"]; got == "planted" || got == "" {
		t.Errorf("session %q", got)
	}
}

const (
	verify = "/_/login/confirm-verification"
	reset  = "/_/login/confirm-password-reset"
	email  = "/_/login/confirm-email-change"
	setup  = "/_/login/pbinstall"
)

// expired is a link's token that was good until a minute ago.
func expired(t *testing.T, r *core.Record, kind, secret string) string {
	t.Helper()
	token, err := security.NewJWT(map[string]any{"type": kind, "id": r.Id, "collectionId": r.Collection().Id, "email": r.Email(), "newEmail": "new@example.com"}, r.TokenKey()+secret, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// The links in PocketBase's emails are for every auth collection's accounts, also those that can't use the dashboard.
func TestEmailLinks(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	s.LetIn("users", false)
	u := user(s)
	u.SetVerified(false)
	if err := s.App.Save(u); err != nil {
		t.Fatal(err)
	}
	v := visit(s)
	v.post("/_/login", "identity", devusers.UserEmail, "password", devusers.Password)
	if v.signedIn() {
		t.Fatal("a collection that isn't allowed")
	}
	// someone else is signed in to the dashboard in the same browser
	v.goes(v.post("/_/login", "identity", devusers.SuperuserEmail, "password", devusers.Password), "/_/")
	session := v.cookies["pb_superdash"]

	c := u.Collection()
	bad := []string{"", "x", "a.b.c"}
	for _, l := range []struct {
		path string
		bad  []string
	}{
		{verify, append(bad, expired(t, u, core.TokenTypeVerification, c.VerificationToken.Secret))},
		{reset, append(bad, expired(t, u, core.TokenTypePasswordReset, c.PasswordResetToken.Secret))},
		{email, append(bad, expired(t, u, core.TokenTypeEmailChange, c.EmailChangeToken.Secret))},
	} {
		wrongKind, err := u.NewFileToken()
		if err != nil {
			t.Fatal(err)
		}
		for _, token := range append(l.bad, wrongKind) {
			v.sees(v.post(l.path, "token", token), 400, "has expired or was already used")
			v.sees(v.post(l.path, "token", token, "password", "new password", "passwordConfirm", "new password"), 400, "has expired or was already used")
		}
		v.goes(v.do("GET", l.path, nil), "/_/login")
	}

	// verification, asked for again with an old link
	v.sees(v.post(verify, "token", expired(t, u, core.TokenTypeVerification, c.VerificationToken.Secret), "resend", "1"), 200, "a new link is on its way")
	token := mailed(s, devusers.UserEmail, `/_/#/auth/confirm-verification/([\w.-]+)`)
	v.sees(v.post(verify, "token", token), 200, devusers.UserEmail+" is confirmed", "Sign in to the dashboard")
	if !user(s).Verified() {
		t.Error("not verified")
	}

	// a new password
	if token, _ = user(s).NewPasswordResetToken(); token == "" {
		t.Fatal("no token")
	}
	page := v.sees(v.post(reset, "token", token), 200, "For "+devusers.UserEmail)
	form := superdashtest.ReadForm(t, page)
	page = v.sees(v.do("POST", reset, form.With("password", "secret one", "passwordConfirm", "secret two")), 400, `id="passwordConfirm-error"`, "secret one", "secret two")
	form = superdashtest.ReadForm(t, page)
	v.sees(v.do("POST", reset, form.With("password", "x", "passwordConfirm", "x")), 400, `id="password-error"`)
	v.sees(v.do("POST", reset, form.With("password", "new password", "passwordConfirm", "new password")), 200, "password is changed", "Sign in to the dashboard")
	if !user(s).ValidatePassword("new password") {
		t.Error("the password isn't changed")
	}
	v.sees(v.post(reset, "token", token), 400, "already used", "Ask for a new link")

	// a new address
	if token, _ = user(s).NewEmailChangeToken("new@example.com"); token == "" {
		t.Fatal("no token")
	}
	form = superdashtest.ReadForm(t, v.sees(v.post(email, "token", token), 200, "new@example.com"))
	v.sees(v.do("POST", email, form.With("password", "wrong one")), 400, "Wrong password.", "wrong one")
	s.Add("users", map[string]any{"email": "taken@example.com"})
	taken, _ := user(s).NewEmailChangeToken("taken@example.com")
	v.sees(v.post(email, "token", taken, "password", "new password"), 400, "can&#39;t be changed to taken@example.com")
	v.sees(v.do("POST", email, form.With("password", "new password")), 200, "is changed")
	if s.Record("users", u.Id).Email() != "new@example.com" {
		t.Error("the address isn't changed")
	}
	v.sees(v.post(email, "token", token), 400, "already used")

	if v.cookies["pb_superdash"] != session {
		t.Error("the session was disturbed")
	}
}

func TestForgottenPassword(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	v := visit(s)
	v.sees(v.do("GET", "/_/login", nil), 200, "/_/login/forgot")
	v.sees(v.do("GET", "/_/login/forgot", nil), 200, `name="email"`)
	v.sees(v.post("/_/login/forgot", "email", "nope"), 400, "Enter an email address.")
	nonce := regexp.MustCompile(`nonce="[^"]+"`)
	pages := map[string]bool{}
	for _, address := range []string{"nobody@example.com", devusers.UserEmail, devusers.SuperuserEmail} {
		page := v.sees(v.post("/_/login/forgot", "email", address), 200, "on its way")
		pages[nonce.ReplaceAllString(strings.ReplaceAll(page, address, "X"), "")] = true
	}
	if len(pages) != 1 {
		t.Error("the page tells whether an account exists")
	}
	const link = `/_/#/auth/confirm-password-reset/([\w.-]+)`
	mailed(s, devusers.SuperuserEmail, link)
	v.post("/_/login/forgot", "email", "nobody@example.com")
	if n := s.App.TestMailer.TotalSend(); n != 0 {
		t.Errorf("%d emails to nobody", n)
	}
	admin, err := s.App.FindAuthRecordByEmail("_superusers", devusers.SuperuserEmail)
	if err != nil {
		t.Fatal(err)
	}
	token, err := admin.NewPasswordResetToken()
	if err != nil {
		t.Fatal(err)
	}
	v.sees(v.post(reset, "token", token, "password", "another password", "passwordConfirm", "another password"), 200, "Sign in to the dashboard")
	v.sees(v.post(reset, "token", token), 400, "Ask for a new link")
	v.goes(v.post("/_/login", "identity", devusers.SuperuserEmail, "password", "another password"), "/_/")
}

func installer(s *superdashtest.Site) (*core.Record, string) {
	s.T.Helper()
	r := s.Add("_superusers", map[string]any{"email": core.DefaultInstallerEmail})
	r.SetRandomPassword()
	if err := s.App.Save(r); err != nil {
		s.T.Fatal(err)
	}
	token, err := r.NewStaticAuthToken(30 * time.Minute)
	if err != nil {
		s.T.Fatal(err)
	}
	return r, token
}

func TestSetup(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	_, token := installer(s)
	v := visit(s)
	users, err := user(s).NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "x", users} {
		v.sees(v.post(setup, "token", bad), 400, "setup link has expired")
		v.sees(v.post(setup, "token", bad, "email", "me@example.com", "password", "password123", "passwordConfirm", "password123"), 400, "setup link has expired")
	}
	form := superdashtest.ReadForm(t, v.sees(v.post(setup, "token", token), 200, "Create the first superuser"))
	v.sees(v.do("POST", setup, form.With("email", "me@example.com", "password", "password123", "passwordConfirm", "other")), 400, `id="passwordConfirm-error"`, "password123")
	v.sees(v.do("POST", setup, form.With("email", "<me>", "password", "password123", "passwordConfirm", "password123")), 400, `id="email-error"`, "password123", "<me>")
	v.sees(v.do("POST", setup, form.With("email", "me@example.com", "password", "short", "passwordConfirm", "short")), 400, `id="password-error"`, `value="short"`)
	v.goes(v.do("POST", setup, form.With("email", "me@example.com", "password", "password123", "passwordConfirm", "password123")), "/_/")
	v.sees(v.do("GET", "/_/", nil), 200, "me@example.com")
	w := visit(s)
	w.sees(w.do("POST", setup, form.With("email", "two@example.com", "password", "password123", "passwordConfirm", "password123")), 400, "setup link has expired")
	if _, err := s.App.FindAuthRecordByEmail("_superusers", "two@example.com"); err == nil {
		t.Error("the link worked twice")
	}
}

func TestSetupFromBackup(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	_, token := installer(s)
	restored := make(chan string, 1)
	s.App.OnBackupRestore().BindFunc(func(e *core.BackupEvent) error { // the rest would restart the tests
		restored <- e.Name
		return nil
	})
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	if f, err := w.Create("data.db"); err != nil {
		t.Fatal(err)
	} else if _, err = f.Write(make([]byte, 1<<16)); err != nil {
		t.Fatal(err)
	}
	w.Close()
	send := func(token, name string, content []byte) *http.Response {
		f := &superdashtest.Form{Values: url.Values{"token": {token}}, Files: map[string]map[string][]byte{}}
		if name != "" {
			f.Attach("file", name, content)
		}
		return s.Send(setup+"/backup", func(*http.Request) {}, f)
	}
	restores := func(want string) {
		t.Helper()
		select {
		case name := <-restored:
			if name != want {
				t.Errorf("restored %q, want %q", name, want)
			}
		case <-time.After(10 * time.Second):
			t.Error("nothing was restored")
		}
	}
	v := visit(s)
	v.sees(send("x", "mine.zip", b.Bytes()), 400, "setup link has expired")
	v.sees(send(token, "", nil), 400, "Choose a backup")
	v.sees(send(token, "mine.zip", []byte("not a zip")), 400, `role="alert"`)
	v.sees(send(token, "mine.zip", b.Bytes()), 200, "Restoring mine.zip")
	restores("mine.zip")
	for s.App.Store().Has(core.StoreKeyActiveBackup) {
		time.Sleep(10 * time.Millisecond)
	}

	// in parts, as upload.js sends it, and then the form with the file's name
	v.sees(v.post(setup, "token", token), 200, `data-upload="`+setup+`/parts"`)
	v.sees(v.post(setup, "token", token), 200, `src="/_/upload.js"`)
	v.sees(v.do("GET", "/_/upload.js", nil), 200, "[data-upload]") // nobody is signed in
	with := func(token string) func(*http.Request) {
		return func(r *http.Request) { r.Header.Set("Authorization", token) }
	}
	start := fmt.Appendf(nil, `{"name":"parts.zip","size":%d}`, b.Len())
	users, err := user(s).NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "x", users} {
		if a := askPartsAt(s, setup+"/parts", "POST", "", start, with(bad)); a.status != 401 && a.status != 403 {
			t.Errorf("started with the token %q: %+v", bad, a)
		}
	}
	if a := askPartsAt(s, setup+"/parts", "POST", "", start, func(r *http.Request) { with(token)(r); r.Header.Set("Sec-Fetch-Site", "cross-site") }); a.status != 403 {
		t.Errorf("started from another site: %+v", a)
	}
	up := askPartsAt(s, setup+"/parts", "POST", "", start, with(token))
	if a := askPartsAt(s, setup+"/parts", "PUT", "?id="+up.ID+"&offset=0", b.Bytes(), with(token)); a.status != 200 || a.Received != b.Len() {
		t.Fatalf("the part: %+v", a)
	}
	for range 300 {
		if a := askPartsAt(s, setup+"/parts", "GET", "?id="+up.ID, nil, with(token)); a.Done {
			break
		} else if a.status != 200 || a.Message != "" {
			t.Fatalf("saving: %+v", a)
		}
		time.Sleep(100 * time.Millisecond)
	}
	uploaded := func(token, name string) *http.Response {
		var form bytes.Buffer
		w := multipart.NewWriter(&form) // the token comes first
		_ = w.WriteField("token", token)
		_ = w.WriteField("uploaded", name)
		w.Close()
		req := httptest.NewRequest("POST", setup+"/backup", &form)
		req.Header.Set("Content-Type", w.FormDataContentType())
		rec := httptest.NewRecorder()
		s.Handler.ServeHTTP(rec, req)
		return rec.Result()
	}
	v.sees(uploaded("x", "parts.zip"), 400, "setup link has expired")
	v.sees(uploaded(token, "none.zip"), 400, `role="alert"`)
	v.sees(uploaded(token, "parts.zip"), 200, "Restoring parts.zip")
	restores("parts.zip")
}

// Every form refuses another site's, and no page is kept or framed.
func TestAuthFormsOrigin(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	_, token := installer(s)
	paths := []string{"/_/login", "/_/login/otp", "/_/login/code", "/_/login/forgot", verify, reset, email, setup, setup + "/backup"}
	for _, path := range paths {
		for _, with := range []func(*http.Request){
			func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") },
			func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") },
			func(r *http.Request) { r.Header.Set("Origin", "https://evil.test") },
			func(r *http.Request) { r.Header.Set("Origin", "null") },
		} {
			v := visit(s)
			v.with = with
			if res := v.post(path, "token", token, "email", "evil@example.com", "password", "password123", "passwordConfirm", "password123", "identity", devusers.UserEmail); res.StatusCode != 403 || len(res.Cookies()) > 0 {
				t.Errorf("%s from another site: %d", path, res.StatusCode)
			}
		}
	}
	if _, err := s.App.FindAuthRecordByEmail("_superusers", "evil@example.com"); err == nil {
		t.Error("another site made a superuser")
	}
	for _, res := range []*http.Response{s.Do("GET", "/_/login/forgot", nil, nil), s.Do("POST", setup, url.Values{"token": {token}}, nil)} {
		h := res.Header
		if h.Get("Cache-Control") != "no-store" || h.Get("Referrer-Policy") != "same-origin" || !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Errorf("headers %v", h)
		}
	}
	res := s.Do("GET", "/_/logs/", nil, nil)
	if c := res.Cookies(); len(c) != 1 || !c[0].HttpOnly || c[0].SameSite != http.SameSiteLaxMode || c[0].Path != "/_/" {
		t.Errorf("cookies %v", c)
	}
}

// PocketBase's limits count the visitor's own address, not the app's.
func TestAuthLimits(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	change(s, func(c *core.Collection) { c.OTP.Enabled = true })
	_, token := installer(s)
	limits := &s.App.Settings().RateLimits
	limits.Enabled = true
	limits.Rules = nil
	for _, action := range []string{"requestOTP", "requestPasswordReset", "confirmVerification", "auth"} {
		limits.Rules = append(limits.Rules, core.RateLimitRule{Label: "*:" + action, MaxRequests: 1, Duration: 60})
	}
	from := func(address string) *visitor {
		v := visit(s)
		v.with = func(r *http.Request) { r.RemoteAddr = address + ":1234" }
		return v
	}
	verification, err := user(s).NewVerificationToken()
	if err != nil {
		t.Fatal(err)
	}
	for path, form := range map[string][]string{
		"/_/login/otp": {"email", "nobody@example.com"}, "/_/login/forgot": {"email", "nobody@example.com"}, verify: {"token", verification},
		"/_/login": {"identity", "nobody@example.com", "password", "nope"},
	} {
		first := from("10.0.0.1").post(path, form...).StatusCode
		if got := from("10.0.0.1").post(path, form...).StatusCode; got != 429 || first == 429 {
			t.Errorf("%s: %d, then %d", path, first, got)
		}
		if got := from("10.0.0.2").post(path, form...).StatusCode; got != first {
			t.Errorf("%s from another address: %d", path, got)
		}
	}

	// so does the superuser IP allowlist, also for a setup link
	limits.Enabled = false
	s.App.Settings().SuperuserIPs = []string{"10.0.0.1"}
	form := []string{"token", token, "email", "me@example.com", "password", "password123", "passwordConfirm", "password123"}
	if v := from("10.0.0.2"); v.post(setup, form...).StatusCode == 303 || v.signedIn() {
		t.Error("set up from another address")
	}
	if v := from("10.0.0.1"); v.post(setup, form...).StatusCode != 303 || !v.signedIn() {
		t.Error("not set up from the allowed address")
	}
}

// No token or code is in the app's logs.
func TestAuthSecretsNotLogged(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	at := provider(t, devusers.UserEmail)
	providers(s, true, core.OAuth2ProviderConfig{Name: "oidc", ClientId: "id", ClientSecret: "s", AuthURL: at.URL + "/auth", TokenURL: at.URL + "/token", UserInfoURL: at.URL + "/me"})
	_, install := installer(s)
	u := user(s)
	token, err := u.NewPasswordResetToken()
	if err != nil {
		t.Fatal(err)
	}
	s.App.Settings().Logs.MaxDays = 1
	v := visit(s)
	v.post(setup, "token", install)
	v.post(reset, "token", token)
	v.post(reset, "token", token, "password", "typed-secret", "passwordConfirm", "x")
	old := expired(t, u, core.TokenTypeVerification, u.Collection().VerificationToken.Secret)
	v.post(verify, "token", old)
	v.do("GET", "/_/login/oauth2/"+u.Collection().Id+"/oidc", nil)
	raw, err := base64.RawURLEncoding.DecodeString(v.cookies["pb_superdash_signin"])
	if err != nil {
		t.Fatal(err)
	}
	var flow struct{ OAuth2 struct{ S string } }
	if err := json.Unmarshal(raw, &flow); err != nil || flow.OAuth2.S == "" {
		t.Fatalf("no state in %s", raw)
	}
	res := v.do("GET", "/api/oauth2-redirect?code=code-in-url&state="+flow.OAuth2.S, nil)
	v.do("GET", res.Header.Get("Location"), nil)
	v.do("GET", "/_/login", nil)
	time.Sleep(200 * time.Millisecond) // PocketBase logs in the background
	_ = s.App.Logger().Handler().(*logger.BatchHandler).WriteAll(context.WithValue(context.Background(), logger.BlockKey, true))
	var logs []*core.Log
	if err := s.App.LogQuery().All(&logs); err != nil {
		t.Fatal(err)
	}
	all := ""
	for _, l := range logs {
		all += l.Message + " " + l.Data.String() + "\n"
	}
	if !strings.Contains(all, reset) {
		t.Fatalf("the requests aren't logged:\n%s", all)
	}
	for _, secret := range []string{install, token, old, "typed-secret", "code-in-url", flow.OAuth2.S} {
		if strings.Contains(all, secret) {
			t.Errorf("%q is logged:\n%s", secret, all)
		}
	}
}

// The pages superdash.js opens for the addresses of PocketBase's dashboard.
func TestOldAddresses(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	for _, path := range []string{"collections/", "collections/users/?q=verified%3Dtrue&sort=-created", "collections/users/records/" + user(s).Id,
		"collections/" + s.Collection("users").Id + "/", "logs/?q=x&superusers=1", "application/", "mail/", "storage/", "backups/", "crons/", "schema/export", "schema/export/import", "sql/", "login/forgot"} {
		s.Page(superdash.HomePath+path, super, 200, nil, nil)
	}
}
