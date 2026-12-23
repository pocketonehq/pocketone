package pocker

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	"golang.org/x/crypto/bcrypt"
	"pocketone.dev/ext/contracts/instance/source/v1/sourcetest"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/multisite"
)

// The host accepts an instance's own superusers, and only that instance's. The test set has no ext/api-tokens.
func TestSuperuserAuth(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	// the same person on both instances, record id and token key included, as a host syncs an owner
	su := []Superuser{{ID: "su0000000000001", Email: "admin@example.com", PasswordHash: string(hash), TokenKey: strings.Repeat("k", 50)}}
	insts := []Instance{
		{ID: "a", Hosts: []string{"a.test"}, Superusers: su},
		{ID: "b", Hosts: []string{"b.test"}, Superusers: su},
		{ID: "asleep", Hosts: []string{"asleep.test"}, Superusers: su},
		{ID: "off", Hosts: []string{"off.test"}, Superusers: su, Blocked: &Blocked{Status: 503, Message: "powered off"}},
	}
	_, scope := sourcetest.Scope(insts...)
	var m *Manager
	var last extkit.Auth
	asked := 0
	m = NewManager(scope, ManagerOptions{Standard: testStandard, PBRoot: t.TempDir(),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		InstanceRoutes: []func(http.Handler) http.Handler{func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/ask" {
					next.ServeHTTP(w, r)
					return
				}
				asked++
				last = m.SuperuserAuth()(r)
			})
		}}})
	runManager(t, m)

	askFrom := func(host, authorization, addr string) extkit.Auth {
		t.Helper()
		last = extkit.Auth{}
		r := httptest.NewRequest(http.MethodGet, "http://"+host+"/ask", nil)
		r.Header.Set("Authorization", authorization)
		if addr != "" {
			r.RemoteAddr = addr + ":1234"
		}
		m.ServeHTTP(httptest.NewRecorder(), r)
		return last
	}
	accepted := func(what, host, authorization string) {
		t.Helper()
		if a := askFrom(host, authorization, ""); a.Kind != "superuser" || a.Collection != "_superusers" || a.RecordID != su[0].ID || a.Email != su[0].Email {
			t.Errorf("%s: refused (%+v)", what, a)
		}
	}
	refused := func(what, host, authorization string) {
		t.Helper()
		before := asked
		if a := askFrom(host, authorization, ""); a.Kind != "" {
			t.Errorf("%s: accepted as %+v", what, a)
		}
		if asked != before+1 {
			t.Errorf("%s: the check never ran", what)
		}
	}
	post := func(host, path, token, body string) map[string]any {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "http://"+host+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", token)
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("POST %s: %d %s", path, w.Code, w.Body)
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	appOf := func(id string) core.App {
		t.Helper()
		app, _, ok := m.InstanceApp(id)
		if !ok {
			t.Fatalf("%s isn't running", id)
		}
		return app
	}

	login := post("a.test", "/api/collections/_superusers/auth-with-password", "", `{"identity":"admin@example.com","password":"password"}`)["token"].(string)
	impersonate := post("a.test", "/api/collections/_superusers/impersonate/"+su[0].ID, login, `{"duration":3600}`)["token"].(string)
	accepted("password login", "a.test", login)
	accepted("impersonate token", "a.test", "Bearer "+impersonate)

	a := appOf("a")
	rec, err := a.FindRecordById(core.CollectionNameSuperusers, su[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Collection().Id != superusersID {
		t.Fatalf("_superusers id is %q, not %q", rec.Collection().Id, superusersID)
	}

	// refused without starting a sleeping instance
	expired, err := security.NewJWT(map[string]any{"id": rec.Id, "type": "auth", "collectionId": superusersID},
		rec.TokenKey()+rec.Collection().AuthToken.Secret, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	users, err := a.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	user := core.NewRecord(users)
	user.SetEmail("user@example.com")
	user.SetPassword("password")
	if err := a.Save(user); err != nil {
		t.Fatal(err)
	}
	userToken, _ := user.NewAuthToken()
	fileToken, _ := rec.NewFileToken()
	for what, tok := range map[string]string{"none": "", "junk": "junk", "three parts": "a.b.c", "an API token": "pbt_abc",
		"basic": "Basic YTpi", "a user's": userToken, "a file token": fileToken, "expired": expired} {
		refused(what+" (its own instance)", "a.test", tok)
		refused(what+" (asleep)", "asleep.test", tok)
	}
	if m.Running("asleep") {
		t.Fatal("a token that can't be a superuser's started a sleeping instance")
	}

	// another instance's, though the superuser has the same id and token key there
	refused("a's token on b", "b.test", login)
	refused("a's impersonate token on b", "b.test", impersonate)

	// tampered: another signature, other claims under a's signature, and alg none
	parts := strings.Split(login, ".")
	other, _ := security.NewJWT(map[string]any{"id": rec.Id, "type": "auth", "collectionId": superusersID}, "guess", time.Hour)
	refused("signed with another key", "a.test", other)
	refused("another token's claims", "a.test", strings.Split(impersonate, ".")[0]+"."+strings.Split(other, ".")[1]+"."+parts[2])
	refused("alg none", "a.test", "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0."+parts[1]+".")

	// a well-formed token does start a sleeping instance, which then refuses it
	refused("a's token (asleep)", "asleep.test", login)
	if !m.Running("asleep") {
		t.Fatal("a superuser-shaped token should have started the instance")
	}

	// the blocked answer comes before the check; the check itself won't start one either
	if a := askFrom("off.test", login, ""); a.Kind != "" || m.Running("off") {
		t.Fatalf("blocked: %+v, running %v", a, m.Running("off"))
	}
	if app, _ := m.enterApp(t.Context(), insts[3]); app != nil || m.Running("off") {
		t.Fatal("a blocked instance started")
	}

	// the instance's superuser IPs apply, as on its own API
	a.Settings().SuperuserIPs = []string{"203.0.113.7", "198.51.100.0/24"}
	for addr, want := range map[string]string{"203.0.113.7": "superuser", "198.51.100.9": "superuser", "203.0.113.8": ""} {
		if got := askFrom("a.test", login, addr); got.Kind != want {
			t.Errorf("from %s: %+v, want %q", addr, got, want)
		}
	}
	a.Settings().SuperuserIPs = nil
	accepted("no IP list again", "a.test", login)

	// a password change ends every earlier token
	rec.SetPassword("another-password")
	if err := a.Save(rec); err != nil {
		t.Fatal(err)
	}
	refused("login from before the password change", "a.test", login)
	refused("impersonate token from before the password change", "a.test", impersonate)
}

// Outside the host's instance routes there's no instance to ask.
func TestSuperuserAuthNeedsAnInstance(t *testing.T) {
	m := NewManager(sourcetest.ScopeOf(), ManagerOptions{Standard: testStandard, PBRoot: t.TempDir()})
	r := httptest.NewRequest(http.MethodGet, "http://a.test/", nil)
	r.Header.Set("Authorization", "x")
	if _, ok := multisite.InstanceOf(r); ok {
		t.Fatal("an instance out of nowhere")
	}
	if a := m.SuperuserAuth()(r); a.Kind != "" {
		t.Fatalf("%+v", a)
	}
}
