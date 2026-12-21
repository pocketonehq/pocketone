package pages

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// TestSignInMFA runs PocketBase's two-step sign-in through ctx.session: the first method answers with
// e.response.mfaId and remembers it in the pb_mfa cookie; a second, different method finishes the sign-in.
func TestSignInMFA(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"+config.js": "module.exports = { plugins: ['auth'] }",
		"pw.ts": `module.exports = { post(ctx) {
			const b = ctx.req.body()
			try { ctx.session.signInWithPassword(b.email, b.password, b.mfaId ? { mfaId: b.mfaId } : {}) }
			catch (e) { return ctx.res.json({ error: e.message, status: e.status, mfaId: e.response && e.response.mfaId, auth: !!ctx.auth }) }
			return ctx.res.json({ ok: true, auth: !!ctx.auth })
		} }`,
		"anon.ts": `module.exports = { post(ctx) {
			try { ctx.session.signInAnonymously() } catch (e) { return ctx.res.json({ error: e.message }) }
			return ctx.res.json({ ok: true })
		} }`,
		"otp.ts": `module.exports = { post(ctx) {
			const b = ctx.req.body()
			try { ctx.session.signInWithOTP(b.id, b.code, b.mfaId ? { mfaId: b.mfaId } : {}) }
			catch (e) { return ctx.res.json({ error: e.message, status: e.status, mfaId: e.response && e.response.mfaId }) }
			return ctx.res.json({ ok: true, auth: !!ctx.auth })
		} }`,
		"out.ts": `module.exports = { post(ctx) { ctx.session.signOut(); return ctx.res.json({ ok: true }) } }`,
	})
	h, p := newServer(t, dir)
	users, _ := p.app.FindCollectionByNameOrId("users")
	users.OTP.Enabled = true
	if err := p.app.Save(users); err != nil {
		t.Fatal(err)
	}
	user, _ := p.app.FindAuthRecordByEmail(users, "test@example.com")

	type result struct {
		Error  string `json:"error"`
		Status int    `json:"status"`
		MfaId  string `json:"mfaId"`
		OK     bool   `json:"ok"`
		Auth   bool   `json:"auth"`
	}
	jar := map[string]string{}
	post := func(path, body string) result {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		var parts []string
		for k, v := range jar {
			parts = append(parts, k+"="+v)
		}
		req.Header.Set("Cookie", strings.Join(parts, "; "))
		h.ServeHTTP(rec, req)
		for _, c := range rec.Result().Cookies() {
			if c.MaxAge < 0 || c.Value == "" {
				delete(jar, c.Name)
			} else {
				jar[c.Name] = c.Value
			}
		}
		var out result
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s: %v: %s", path, err, rec.Body.String())
		}
		return out
	}
	newOTP := func() string {
		t.Helper()
		otp := core.NewOTP(p.app)
		otp.SetCollectionRef(users.Id)
		otp.SetRecordRef(user.Id)
		otp.SetPassword("123456")
		if err := p.app.Save(otp); err != nil {
			t.Fatal(err)
		}
		return otp.Id
	}
	const creds = `{"email":"test@example.com","password":"1234567890"}`

	// MFA on for everyone: the password is step one
	setMFA(t, p, true, "")
	r := post("/pw", creds)
	if r.Status != http.StatusUnauthorized || r.MfaId == "" || r.Auth || !strings.Contains(r.Error, "second sign-in step") {
		t.Fatalf("password, step one: %+v", r)
	}
	if jar[mfaCookie] == "" || jar[authCookie] != "" {
		t.Fatalf("step one cookies: %v", jar)
	}
	// a wrong password is PocketBase's 400, and starts nothing
	if r := post("/pw", `{"email":"test@example.com","password":"nope"}`); r.Status != http.StatusBadRequest || r.MfaId != "" {
		t.Fatalf("wrong password: %+v", r)
	}
	// the OTP finishes it, with the mfaId from the cookie
	if r := post("/otp", `{"id":"`+newOTP()+`","code":"123456"}`); !r.OK || !r.Auth {
		t.Fatalf("OTP, step two: %+v", r)
	}
	if jar[mfaCookie] != "" || jar[authCookie] == "" {
		t.Fatalf("step two cookies: %v", jar)
	}
	post("/out", "")

	// the same method twice isn't a second factor: password again restarts step one instead of failing
	if r := post("/pw", creds); r.MfaId == "" {
		t.Fatalf("restart, step one: %+v", r)
	}
	first := jar[mfaCookie]
	if r := post("/pw", creds); r.Status != http.StatusUnauthorized || r.MfaId == "" || jar[mfaCookie] == first {
		t.Fatalf("password twice: %+v", r)
	}

	// an mfaId in the options wins over the cookie
	delete(jar, mfaCookie)
	step1 := post("/pw", creds)
	delete(jar, mfaCookie)
	if r := post("/otp", `{"id":"`+newOTP()+`","code":"123456"}`); r.MfaId == "" || r.Auth {
		t.Fatalf("OTP without the mfaId is a new step one: %+v", r)
	}
	delete(jar, mfaCookie)
	if r := post("/otp", `{"id":"`+newOTP()+`","code":"123456","mfaId":"`+step1.MfaId+`"}`); !r.OK || !r.Auth {
		t.Fatalf("explicit mfaId: %+v", r)
	}
	post("/out", "")

	// anonymous accounts have no second method
	before, _ := p.app.CountRecords(users)
	if r := post("/anon", ""); !strings.Contains(r.Error, "requires MFA") {
		t.Fatalf("anonymous with MFA: %+v", r)
	}
	if after, _ := p.app.CountRecords(users); after != before {
		t.Fatalf("anonymous sign-in left a record behind: %d -> %d", before, after)
	}

	// MFA rule that matches this user: two steps; one that doesn't: one
	setMFA(t, p, true, `email = "test@example.com"`)
	if r := post("/pw", creds); r.MfaId == "" {
		t.Fatalf("matching MFA rule: %+v", r)
	}
	post("/out", "")
	setMFA(t, p, true, `email = "someone-else@example.com"`)
	if r := post("/pw", creds); !r.Auth {
		t.Fatalf("non-matching MFA rule: %+v", r)
	}
	if r := post("/anon", ""); !r.OK {
		t.Fatalf("anonymous, rule doesn't match: %+v", r)
	}

	// MFA off: plain sign-in
	setMFA(t, p, false, "")
	post("/out", "")
	if r := post("/pw", creds); !r.Auth {
		t.Fatalf("no MFA: %+v", r)
	}
}
