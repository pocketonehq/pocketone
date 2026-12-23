package remotes

import (
	"bytes"
	"context"
	"io"
	"regexp"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	remoteclient "pocketone.dev/ext/contracts/remote/v1/remoteclient"
)

const (
	suEmail    = "test@example.com"
	suPassword = "1234567890"
)

// mfaApp is a real app whose superusers need a second factor, with one-time codes on or off.
func mfaApp(t *testing.T, codes bool) (*tests.TestApp, *remoteclient.Client) {
	t.Helper()
	isolate(t)
	app, url := newApp(t)
	su, err := app.FindCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatal(err)
	}
	su.MFA.Enabled = true
	su.OTP.Enabled = codes
	if !codes { // PocketBase wants two methods on for MFA
		su.OAuth2.Enabled = true
	}
	if err := app.Save(su); err != nil {
		t.Fatal(err)
	}
	return app, &remoteclient.Client{Remote: &remoteclient.Remote{Name: "local", URL: url}, HTTP: remoteclient.NewHTTPClient()}
}

// typed is a person at the prompt: each read past what's typed asks answer for the next line.
type typed struct {
	buf    bytes.Buffer
	answer func(n int) string
	n      int
}

func (p *typed) Read(b []byte) (int, error) {
	if p.buf.Len() == 0 {
		p.n++
		p.buf.WriteString(p.answer(p.n) + "\n")
	}
	return p.buf.Read(b)
}

// login signs in at the prompt (not in the browser), typing codes(1), codes(2), ... when asked for a code.
func login(t *testing.T, cl *remoteclient.Client, email string, codes func(n int) string) (*remoteclient.LoginResult, string, error) {
	t.Helper()
	var out bytes.Buffer
	res, err := remoteclient.Login(t.Context(), cl, remoteclient.LoginOptions{
		Prompt: &typed{answer: func(n int) string {
			if n == 1 {
				return email
			}
			return codes(n - 1)
		}},
		Password: func(string) (string, error) { return suPassword, nil },
		Out:      &out,
	})
	return res, out.String(), err
}

var codeInMail = regexp.MustCompile(`\b\d{6,}\b`)

// mailedCode waits for the one-time code's email (PocketBase sends it in the background).
func mailedCode(t *testing.T, app *tests.TestApp) string {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if app.TestMailer.TotalSend() == 0 {
			continue
		}
		if code := codeInMail.FindString(app.TestMailer.FirstMessage().HTML); code != "" {
			return code
		}
		t.Fatal("no code in the email")
	}
	t.Fatal("no email after 10 s")
	return ""
}

func superuser(t *testing.T, app *tests.TestApp) *core.Record {
	t.Helper()
	r, err := app.FindAuthRecordByEmail(core.CollectionNameSuperusers, suEmail)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// expireCode backdates the superuser's code, once PocketBase has noted who it mailed it to (a save just after the
// send, which would put the date back).
func expireCode(t *testing.T, app *tests.TestApp) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		otps, err := app.FindAllOTPsByRecord(superuser(t, app))
		if err != nil || len(otps) != 1 {
			t.Fatalf("%d codes, %v", len(otps), err)
		}
		if otps[0].SentTo() == "" {
			continue
		}
		if _, err := app.DB().NewQuery("UPDATE _otps SET created = '2020-01-01 00:00:00.000Z'").Execute(); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatal("the code wasn't marked as sent after 10 s")
}

func TestLoginWithMFA(t *testing.T) {
	app, cl := mfaApp(t, true)
	var code string
	res, out, err := login(t, cl, suEmail, func(n int) string {
		if n == 1 {
			return "nope" // a typo gets another try with the same email
		}
		code = mailedCode(t, app)
		return " " + code + "\r"
	})
	if err != nil {
		t.Fatal(err)
	}
	if otps, err := app.FindAllOTPsByRecord(superuser(t, app)); err != nil || len(otps) != 0 {
		t.Fatalf("%d codes left, so more than one was asked for (%v)", len(otps), err)
	}
	c := res.Credential
	if c.Via != "password" || c.Email != suEmail || c.Collection != core.CollectionNameSuperusers {
		t.Fatalf("signed in as %s %s via %s", c.Collection, c.Email, c.Via)
	}
	if d := time.Until(c.Expires); d < remoteclient.PasswordTokenTTL-time.Minute || d > remoteclient.PasswordTokenTTL+time.Minute {
		t.Fatalf("expires in %s", d)
	}
	for _, want := range []string{"multi-factor", "to email a one-time code to " + suEmail, "wrong or expired", "Logged in to"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	for what, secret := range map[string]string{"password": suPassword, "code": code, "token": c.Token} {
		if strings.Contains(out, secret) {
			t.Errorf("the output shows the %s", what)
		}
	}
	saved, err := remoteclient.LoadCredentials()
	if err != nil || saved.ByURL[cl.Remote.URL] == nil {
		t.Fatalf("not saved: %v", err)
	}
	signed := *cl
	signed.Token = saved.ByURL[cl.Remote.URL].Token
	if w, err := signed.Whoami(t.Context()); err != nil || w.Auth == nil || w.Auth.Email != suEmail {
		t.Fatalf("the saved token doesn't sign in: %v", err)
	}
}

func TestLoginWithMFAFailures(t *testing.T) {
	tokenHelp := []string{"Impersonate", "--token-stdin"}
	t.Run("wrong codes", func(t *testing.T) {
		_, cl := mfaApp(t, true)
		asked := 0
		_, _, err := login(t, cl, suEmail, func(n int) string { asked = n; return "nope" })
		wantError(t, err, append(tokenHelp, "wrong or expired")...)
		if asked != 3 {
			t.Fatalf("asked %d times", asked)
		}
	})
	t.Run("expired code", func(t *testing.T) {
		app, cl := mfaApp(t, true)
		_, _, err := login(t, cl, suEmail, func(n int) string {
			code := mailedCode(t, app)
			if n == 1 {
				expireCode(t, app)
			}
			return code
		})
		wantError(t, err, append(tokenHelp, "wrong or expired")...)
	})
	t.Run("the email fails", func(t *testing.T) {
		app, cl := mfaApp(t, true)
		app.OnMailerRecordOTPSend().BindFunc(func(*core.MailerRecordEvent) error { return io.ErrClosedPipe })
		_, _, err := login(t, cl, suEmail, func(int) string { return "" })
		wantError(t, err, append(tokenHelp, "no code entered")...)
	})
	t.Run("codes off", func(t *testing.T) {
		_, cl := mfaApp(t, false)
		_, _, err := login(t, cl, suEmail, func(int) string { t.Fatal("asked for a code"); return "" })
		wantError(t, err, append(tokenHelp, "multi-factor", "not configured to allow OTP")...)
	})
	t.Run("nowhere to ask", func(t *testing.T) {
		_, cl := mfaApp(t, true)
		_, err := remoteclient.PasswordLogin(t.Context(), cl, suEmail, suPassword)
		wantError(t, err, append(tokenHelp, "multi-factor")...)
	})
	t.Run("too many codes", func(t *testing.T) {
		_, cl := mfaApp(t, true)
		prev := remoteclient.RetrySleep
		remoteclient.RetrySleep = func(context.Context, time.Duration) error { return nil }
		defer func() { remoteclient.RetrySleep = prev }()
		var err error
		for range 2 { // PocketBase refuses the sixth in three minutes
			_, _, err = login(t, cl, suEmail, func(int) string { return "nope" })
		}
		wantError(t, err, "Too many attempts")
	})
}

func wantError(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("signed in")
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("error lacks %q: %v", p, err)
		}
	}
}
