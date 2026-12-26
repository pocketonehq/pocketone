package superdash_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash"
	"pocketone.dev/ext/superdash/superdashtest"
)

const signInAt = "/_/collections/users/sign-in"

// providers gives users these OAuth2 providers.
func providers(s *superdashtest.Site, enabled bool, list ...core.OAuth2ProviderConfig) {
	s.T.Helper()
	u := s.Collection("users")
	u.OAuth2.Enabled, u.OAuth2.Providers = enabled, list
	if err := s.App.Save(u); err != nil {
		s.T.Fatal(err)
	}
}

func names(c *core.Collection) string {
	var out []string
	for _, p := range c.OAuth2.Providers {
		out = append(out, p.Name)
	}
	return strings.Join(out, " ")
}

// noSecrets fails when a page of users has a secret of the collection's.
func noSecrets(s *superdashtest.Site, page string) {
	s.T.Helper()
	u := s.Collection("users")
	secrets := []string{u.AuthToken.Secret, u.PasswordResetToken.Secret, u.EmailChangeToken.Secret, u.VerificationToken.Secret, u.FileToken.Secret}
	for _, p := range u.OAuth2.Providers {
		secrets = append(secrets, p.ClientSecret)
	}
	for _, secret := range secrets {
		if secret != "" && strings.Contains(page, secret) {
			s.T.Errorf("a secret is on the page:\n%s", page)
		}
	}
}

func TestSignInMethods(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	u := s.Collection("users")
	u.Fields.Add(&core.TextField{Name: "handle"}, &core.TextField{Name: "secretname", Hidden: true}, &core.NumberField{Name: "points"})
	u.AddIndex("idx_handle", true, "handle", "handle != ''")
	u.AddIndex("idx_secretname", true, "secretname", "secretname != ''")
	u.AddIndex("idx_two", true, "handle, points", "handle != ''")
	if err := s.App.Save(u); err != nil {
		t.Fatal(err)
	}
	providers(s, true, core.OAuth2ProviderConfig{Name: "github", ClientId: "id<1>", ClientSecret: "github secret"}, core.OAuth2ProviderConfig{Name: "oidc", ClientId: "2", ClientSecret: "oidc secret", DisplayName: "<Ours>"})
	super := s.SignedIn(devusers.SuperuserEmail)
	post := func(v url.Values) *http.Response { return s.Do("POST", signInAt, v, super) }
	const id = "passwordAuth.identityFields"

	page := s.Page(signInAt, super, 200, []string{`aria-current="page">Sign-in</a>`, `value="handle"`, "id&lt;1&gt;", "&lt;Ours&gt;", "GitHub</a>", "/sign-in/emails/otp", `src="data:image/svg`},
		[]string{`name="` + id + `" value="secretname"`, `name="` + id + `" value="points"`})
	noSecrets(s, page)
	check(s, want{signInAt, s.SignedIn(devusers.UserEmail), 404, nil, nil}, want{"/_/collections/things/sign-in", super, 404, nil, nil},
		want{"/_/collections/things/schema", super, 200, nil, []string{"Sign-in</a>"}}, want{"/_/collections/users/schema", super, 200, []string{signInAt}, []string{"Sign-in options"}})

	// saving it as it is changes nothing
	export := func() string {
		data, err := s.Collection("users").DBExport(s.App)
		if err != nil {
			t.Fatal(err)
		}
		delete(data, "updated")
		return data["options"].(interface{ String() string }).String()
	}
	before := export()
	s.Saved(post(s.Form(signInAt, super).With()))
	if after := export(); after != before {
		t.Errorf("saving changed\n%s\nto\n%s", before, after)
	}

	f := s.Form(signInAt, super)
	f.Set(id, "email", "handle")
	s.Saved(post(f.With("otp.enabled", "on", "otp.duration", "99", "otp.length", "6", "mfa.enabled", "on", "mfa.duration", "300", "mfa.rule", "email != ''", "authAlert.enabled", "on",
		"oauth2.mappedFields.username", "handle")))
	c := s.Collection("users")
	if !slices.Equal(c.PasswordAuth.IdentityFields, []string{"email", "handle"}) || c.OTP.Duration != 99 || c.OTP.Length != 6 || !c.MFA.Enabled || c.MFA.Duration != 300 || c.MFA.Rule != "email != ''" || !c.AuthAlert.Enabled || c.OAuth2.MappedFields.Username != "handle" {
		t.Errorf("saved: %v %v %v %v", c.PasswordAuth, c.OTP, c.MFA, c.OAuth2.MappedFields)
	}
	if names(c) != "github oidc" || c.OAuth2.Providers[0].ClientSecret != "github secret" || c.OTP.EmailTemplate.Subject == "" || c.AuthToken.Secret != u.AuthToken.Secret {
		t.Errorf("the rest wasn't kept: %v", c.OAuth2.Providers)
	}

	// refused, with what was typed
	page = s.Refused(post(s.Form(signInAt, super).With("mfa.rule", "<nope> = 1")), `id="mfa.rule-error"`)
	if !strings.Contains(page, "&lt;nope&gt; = 1") {
		t.Error("the rule is lost")
	}
	f = s.Form(signInAt, super)
	f.Set(id)
	s.Refused(post(f.With()), `id="identity-error"`)
	v := s.Form(signInAt, super).With()
	for _, name := range []string{"passwordAuth.enabled", "otp.enabled"} {
		v.Del(name)
	}
	s.Refused(post(v), "at least 2 auth methods")

	// someone else changes it meanwhile
	f = s.Form(signInAt, super)
	c = s.Collection("users")
	c.OTP.Length = 9
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	s.Refused(post(f.With("otp.length", "5")), "Someone else changed this")
	if s.Collection("users").OTP.Length != 9 {
		t.Error("their change was replaced without asking")
	}
}

// PocketBase has its own rules for superusers, and the page says what it kept.
func TestSignInSuperusers(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/collections/_superusers/sign-in"
	check(s, want{at, super, 200, []string{"only have it together"}, []string{"OAuth2 providers", "oauth2.enabled"}},
		want{at + "/new-provider", super, 404, nil, nil}, want{at + "/providers/google", super, 404, nil, nil},
		want{at + "/tokens", super, 200, []string{"Password reset"}, []string{"Email verification"}}, want{at + "/tokens/verificationToken", super, 404, nil, nil})
	v := s.Form(at, super).With("otp.enabled", "on")
	v.Del("passwordAuth.enabled")
	v.Del("mfa.enabled")
	v.Set("mfa.duration", "300")
	res := s.Do("POST", at, v, super)
	s.Saved(res)
	check(s, want{at, superdashtest.After(super, res), 200, []string{"PocketBase keeps", "Sign in with a password", "Ask for two different methods"}, nil})
	if c := s.Collection("_superusers"); !c.PasswordAuth.Enabled || !c.MFA.Enabled || !c.OTP.Enabled {
		t.Errorf("%v %v %v", c.PasswordAuth, c.MFA, c.OTP)
	}
}

func TestSignInProviders(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	providers(s, false)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	at := func(name string) string { return signInAt + "/providers/" + name }
	save := func(name string, pairs ...string) *http.Response {
		return s.Do("POST", at(name), s.Form(at(name), super).With(pairs...), super)
	}
	get := func(name string) core.OAuth2ProviderConfig {
		t.Helper()
		p, ok := s.Collection("users").OAuth2.GetProviderConfig(name)
		if !ok {
			t.Fatalf("no %s", name)
		}
		return p
	}
	check(s, want{signInAt + "/new-provider", super, 200, []string{"/sign-in/providers/google", "/sign-in/providers/oidc3"}, nil},
		want{signInAt + "/new-provider?q=git+Hub", super, 200, []string{"/providers/github"}, []string{"/providers/google"}},
		want{signInAt + "/new-provider?q=zzz", super, 200, []string{"No providers found"}, nil},
		want{at("google"), super, 200, []string{"/api/oauth2-redirect</code>"}, nil},
		want{at("nope"), super, 404, nil, nil}, want{at("google"), user, 404, nil, nil}, want{signInAt + "/new-provider", user, 404, nil, nil})

	// the first one turns OAuth2 on
	page := s.Refused(save("google", "clientId", "kept <id>"), `id="clientSecret-error"`)
	if !strings.Contains(page, "kept &lt;id&gt;") || s.Collection("users").OAuth2.Enabled {
		t.Error("what was typed is lost, or it was saved")
	}
	s.Saved(save("google", "clientId", "g", "clientSecret", "google secret"))
	if u := s.Collection("users"); !u.OAuth2.Enabled || get("google").ClientSecret != "google secret" {
		t.Errorf("google: %v", u.OAuth2)
	}
	// every kind with options of its own
	s.Saved(save("oidc", "clientId", "o", "clientSecret", "oidc secret", "authURL", "https://a.test/auth", "tokenURL", "https://a.test/token", "extra.jwksURL", "https://a.test/keys", "extra.issuers", "one\r\ntwo\r\n"))
	if p := get("oidc"); p.DisplayName != "OIDC" || p.PKCE == nil || !*p.PKCE || p.Extra["jwksURL"] != "https://a.test/keys" || len(p.Extra["issuers"].([]any)) != 2 {
		t.Errorf("oidc: %+v", p)
	}
	s.Saved(save("microsoft", "clientId", "m", "clientSecret", "ms secret", "authURL", "https://m.test/auth", "tokenURL", "https://m.test/token", "extra.idTokenEmailClaim", "email"))
	s.Saved(save("gitlab", "clientId", "l", "clientSecret", "gitlab secret", "userInfoURL", "https://l.test/me"))
	s.Saved(save("lark", "clientId", "k", "clientSecret", "lark secret", "site", "larksuite.com", "after", ""))
	if p := get("lark"); p.AuthURL != "https://accounts.larksuite.com/open-apis/authen/v1/authorize" || p.UserInfoURL != "https://open.larksuite.com/open-apis/authen/v1/user_info" {
		t.Errorf("lark: %+v", p)
	}
	check(s, want{at("lark"), super, 200, []string{`value="larksuite.com" selected`}, nil}, want{at("microsoft"), super, 200, []string{`value="email" selected`}, nil})
	if got := names(s.Collection("users")); got != "lark google oidc microsoft gitlab" {
		t.Errorf("order: %s", got)
	}

	// changing one keeps its secret and everything of the others
	before := s.Collection("users").OAuth2.Providers
	v := s.Form(at("oidc"), super).With("displayName", "Ours", "extra.issuers", "", "clientId", "o2", "after", "gitlab")
	v.Del("pkce")
	s.Saved(s.Do("POST", at("oidc"), v, super))
	u := s.Collection("users")
	if got := names(u); got != "lark google microsoft gitlab oidc" {
		t.Errorf("moved: %s", got)
	}
	if p := get("oidc"); p.ClientSecret != "oidc secret" || p.ClientId != "o2" || p.DisplayName != "Ours" || *p.PKCE || p.Extra["jwksURL"] != "https://a.test/keys" || len(p.Extra["issuers"].([]any)) != 0 {
		t.Errorf("oidc: %+v", p)
	}
	for _, was := range before {
		now := get(was.Name)
		if was.Name != "oidc" && (now.ClientId != was.ClientId || now.ClientSecret != was.ClientSecret || now.AuthURL != was.AuthURL || now.TokenURL != was.TokenURL || now.UserInfoURL != was.UserInfoURL || now.Extra["idTokenEmailClaim"] != was.Extra["idTokenEmailClaim"]) {
			t.Errorf("%s was reset: %+v", was.Name, now)
		}
	}
	s.Saved(save("google", "clientSecret", "google secret 2"))
	if get("google").ClientSecret != "google secret 2" {
		t.Error("the new secret wasn't saved")
	}
	page = s.Refused(save("oidc", "authURL", "not a url", "clientSecret", "typed secret"), `id="authURL-error"`)
	if strings.Contains(page, "typed secret") {
		t.Error("the secret is on the page")
	}
	for _, p := range u.OAuth2.Providers {
		noSecrets(s, s.Page(at(p.Name), super, 200, []string{"Set. Type to replace it."}, []string{"remove.clientSecret"}))
	}

	// two people at one provider
	f := s.Form(at("google"), super)
	s.Saved(save("google", "clientId", "theirs"))
	s.Refused(s.Do("POST", at("google"), f.With("clientId", "mine"), super), "Someone else changed this")

	// removing them, down to the last, which turns OAuth2 off
	check(s, want{at("google") + "/delete", super, 200, []string{"Remove <strong>google"}, []string{"only provider"}}, want{at("github") + "/delete", super, 404, nil, nil})
	for _, name := range strings.Fields(names(u)) {
		s.Saved(s.Do("POST", at(name)+"/delete", nil, super))
		if u = s.Collection("users"); u.OAuth2.Enabled != (len(u.OAuth2.Providers) > 0) || strings.Contains(names(u), name) {
			t.Errorf("after removing %s: %v %v", name, u.OAuth2.Enabled, names(u))
		}
	}
}

func TestSignInApple(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	providers(s, false)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = signInAt + "/providers/apple"
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	send := func(pairs ...string) *http.Response {
		return s.Do("POST", at, s.Form(at, super).With(pairs...), super)
	}
	page := s.Refused(send("clientId", "app.test", "teamId", "short", "keyId", "ABCDEFGHIJ", "privateKey", pemKey), `id="teamId-error"`)
	if strings.Contains(page, "BEGIN PRIVATE KEY-----\n") || !strings.Contains(page, "ABCDEFGHIJ") {
		t.Errorf("the key is on the page, or the rest is lost\n%s", page)
	}
	s.Refused(send("clientId", "app.test"), `id="clientSecret-error"`)
	s.Saved(send("clientId", "app.test", "teamId", "ABCDEFGHIJ", "keyId", "ABCDEFGHIJ", "privateKey", pemKey))
	p, _ := s.Collection("users").OAuth2.GetProviderConfig("apple")
	if strings.Count(p.ClientSecret, ".") != 2 || p.ClientId != "app.test" {
		t.Errorf("apple: %+v", p)
	}
	noSecrets(s, s.Page(at, super, 200, []string{"Set. Type to replace it."}, []string{"remove.clientSecret"}))
}

func TestSignInEmails(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	template := map[string]func(*core.Collection) core.EmailTemplate{
		"verification":   func(c *core.Collection) core.EmailTemplate { return c.VerificationTemplate },
		"password-reset": func(c *core.Collection) core.EmailTemplate { return c.ResetPasswordTemplate },
		"email-change":   func(c *core.Collection) core.EmailTemplate { return c.ConfirmEmailChangeTemplate },
		"otp":            func(c *core.Collection) core.EmailTemplate { return c.OTP.EmailTemplate },
		"login-alert":    func(c *core.Collection) core.EmailTemplate { return c.AuthAlert.EmailTemplate },
	}
	otp := s.Collection("users").OTP
	for name, get := range template {
		at := signInAt + "/emails/" + name
		subject, body := "", ""
		for field := range s.Form(at, super).Values {
			if strings.HasSuffix(field, ".subject") {
				subject = field
			} else if strings.HasSuffix(field, ".body") {
				body = field
			}
		}
		s.Saved(s.Do("POST", at, s.Form(at, super).With(subject, name+" for {APP_NAME}", body, "<p>\r\nhello "+name+"</p>"), super))
		if got := get(s.Collection("users")); got.Subject != name+" for {APP_NAME}" || got.Body != "<p>\nhello "+name+"</p>" {
			t.Errorf("%s: %q", name, got)
		}
		if page := s.Refused(s.Do("POST", at, s.Form(at, super).With(subject, "", body, "<b>typed</b>"), super), `.subject-error"`); !strings.Contains(page, "&lt;b&gt;typed&lt;/b&gt;") {
			t.Errorf("%s: what was typed is lost", name)
		}
		// a test of it
		s.App.TestMailer.Reset()
		res := s.Do("POST", at, url.Values{"action": {"test"}, "to": {"me@example.com"}}, super)
		if page := s.Body(res); res.StatusCode != 200 || !strings.Contains(page, "Sent to me@example.com.") {
			t.Errorf("%s: %d\n%s", name, res.StatusCode, page)
		}
		if m := s.App.TestMailer.LastMessage(); m.To == nil || m.To[0].Address != "me@example.com" || !strings.Contains(m.HTML, "hello "+name) {
			t.Errorf("%s: sent %v %q", name, m.To, m.HTML)
		}
	}
	if now := s.Collection("users").OTP; now.Enabled != otp.Enabled || now.Duration != otp.Duration || now.Length != otp.Length {
		t.Errorf("the one-time password's other options changed: %v", now)
	}
	res := s.Do("POST", signInAt+"/emails/otp", url.Values{"action": {"test"}, "to": {"<nope>"}}, super)
	if page := s.Body(res); res.StatusCode != 400 || !strings.Contains(page, `value="&lt;nope&gt;"`) || !strings.Contains(page, `class="err"`) {
		t.Errorf("a bad address: %d\n%s", res.StatusCode, page)
	}
	check(s, want{signInAt + "/emails/otp", super, 200, []string{"{OTP_ID}", devusers.SuperuserEmail}, []string{"{TOKEN}"}}, want{signInAt + "/emails/nope", super, 404, nil, nil},
		want{signInAt + "/emails/otp", s.SignedIn(devusers.UserEmail), 404, nil, nil})
}

func TestSignInTokens(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	const at = signInAt + "/tokens"
	before := s.Collection("users")
	noSecrets(s, s.Page(at, super, 200, []string{"Email verification, in seconds"}, nil))
	s.Saved(s.Do("POST", at, s.Form(at, super).With("fileToken.duration", "600"), super))
	if c := s.Collection("users"); c.FileToken.Duration != 600 || c.FileToken.Secret != before.FileToken.Secret || c.AuthToken != before.AuthToken {
		t.Error("the duration wasn't saved, or something else changed")
	}
	s.Refused(s.Do("POST", at, s.Form(at, super).With("authToken.duration", "1"), super), `id="authToken.duration-error"`)

	check(s, want{at + "/authToken", super, 200, []string{"has to sign in again"}, []string{"You stay signed in"}}, want{at + "/nope", super, 404, nil, nil},
		want{at, user, 404, nil, nil}, want{"/_/", user, 200, []string{devusers.UserEmail}, nil})
	s.Saved(s.Do("POST", at+"/authToken", nil, super))
	if c := s.Collection("users"); c.AuthToken.Secret == before.AuthToken.Secret || len(c.AuthToken.Secret) < 30 || c.AuthToken.Duration != before.AuthToken.Duration || c.PasswordResetToken != before.PasswordResetToken {
		t.Error("the secret wasn't changed, or something else was")
	}
	check(s, want{superdash.LoginPath, user, 200, []string{`name="password"`}, nil}, want{at, super, 200, nil, nil})

	// superusers' own: this browser stays signed in
	const own = "/_/collections/_superusers/sign-in/tokens"
	check(s, want{own + "/authToken", super, 200, []string{"You stay signed in"}, nil})
	res := s.Do("POST", own+"/authToken", nil, super)
	s.Saved(res)
	check(s, want{own, super, 401, nil, nil}, want{own, superdashtest.After(nil, res), 200, []string{"Ended every token"}, nil})
}
