package pages

import (
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

// TestAuthKitMFA: with MFA and OTP on, the auth starter's password login is step one; it emails a code, and the
// code form finishes the sign-in.
func TestAuthKitMFA(t *testing.T) {
	h, p := newServer(t, "starters/auth/pb_pages")
	setMFA(t, p, true, "")
	users, _ := p.app.FindCollectionByNameOrId("users")
	users.OTP.Enabled = true
	if err := p.app.Save(users); err != nil {
		t.Fatal(err)
	}
	mailer := p.app.(*tests.TestApp).TestMailer

	jar := map[string]string{}
	do := func(path string, form url.Values) (int, string) {
		t.Helper()
		req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		var parts []string
		for k, v := range jar {
			parts = append(parts, k+"="+v)
		}
		req.Header.Set("Cookie", strings.Join(parts, "; "))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		for _, c := range rec.Result().Cookies() {
			if c.MaxAge < 0 || c.Value == "" {
				delete(jar, c.Name)
			} else {
				jar[c.Name] = c.Value
			}
		}
		return rec.Code, rec.Body.String()
	}

	// the fixture's password is all digits, so it reaches the page as a number (PocketBase's form parsing)
	code, body := do("/auth/login", url.Values{"mode": {"password"}, "identity": {"test@example.com"}, "password": {"1234567890"}})
	if code != 200 || !strings.Contains(body, "second step") || jar["pb_auth"] != "" || jar[mfaCookie] == "" {
		t.Fatalf("step one: %d %s (cookies %v)", code, body, jar)
	}
	m := regexp.MustCompile(`name="otpId" value="([^"]+)"`).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("no code form: %s", body)
	}
	deadline := time.Now().Add(3 * time.Second)
	for mailer.TotalSend() < 1 {
		if time.Now().After(deadline) {
			t.Fatal("no OTP email")
		}
		time.Sleep(10 * time.Millisecond)
	}
	otp := regexp.MustCompile(`<strong>(\d+)</strong>`).FindStringSubmatch(mailer.LastMessage().HTML)
	if otp == nil {
		t.Fatalf("no code in %q", mailer.LastMessage().HTML)
	}

	code, body = do("/auth/login/otp", url.Values{"mode": {"otp-confirm"}, "otpId": {m[1]}, "otpCode": {otp[1]}, "identity": {"test@example.com"}})
	if code != 302 || jar["pb_auth"] == "" || jar[mfaCookie] != "" {
		t.Fatalf("step two: %d %s (cookies %v)", code, body, jar)
	}
}
