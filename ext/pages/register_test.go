package pages

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRegister: ctx.session.register creates the account through PocketBase's create-record API (the create rule
// applies) and signs in through auth-with-password (MFA applies).
func TestRegister(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"+config.js": "module.exports = { plugins: ['auth'] }",
		"reg.ts": `module.exports = { post(ctx) {
			const b = ctx.req.body()
			try { ctx.session.register(b.email, b.password, { verify: false }) }
			catch (e) { return ctx.res.json({ error: e.message, status: e.status, mfaId: e.response && e.response.mfaId, auth: !!ctx.auth }) }
			return ctx.res.json({ ok: true, auth: !!ctx.auth })
		} }`,
	})
	h, p := newServer(t, dir)
	setMFA(t, p, false, "")
	users, _ := p.app.FindCollectionByNameOrId("users")
	post := func(email string) string {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/reg", strings.NewReader(`{"email":"`+email+`","password":"password123"}`))
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		return rec.Body.String()
	}

	if body := post("new1@example.com"); !strings.Contains(body, `"auth":true`) {
		t.Fatalf("register: %s", body)
	}
	// a taken email is PocketBase's validation error
	if body := post("new1@example.com"); !strings.Contains(body, `"status":400`) || strings.Contains(body, `"auth":true`) {
		t.Fatalf("register twice: %s", body)
	}

	// MFA on: the account is made, and signing in is step one
	setMFA(t, p, true, "")
	if body := post("new2@example.com"); !strings.Contains(body, `"mfaId":"`) || strings.Contains(body, `"auth":true`) {
		t.Fatalf("register with MFA: %s", body)
	}
	if _, err := p.app.FindAuthRecordByEmail(users, "new2@example.com"); err != nil {
		t.Fatalf("register with MFA made no account: %v", err)
	}
	setMFA(t, p, false, "")

	// the collection's create rule decides who may sign up (null: superusers only)
	users, _ = p.app.FindCollectionByNameOrId("users")
	users.CreateRule = nil
	if err := p.app.Save(users); err != nil {
		t.Fatal(err)
	}
	if body := post("new3@example.com"); !strings.Contains(body, `"status":403`) {
		t.Fatalf("register, create rule null: %s", body)
	}
}
