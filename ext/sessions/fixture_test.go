package sessions_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	apitokens "pocketone.dev/ext/api-tokens"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/scopes"
	"pocketone.dev/ext/sessions"
	"pocketone.dev/ext/standard"
)

const (
	table    = "_sessions_records"
	users    = "/api/collections/users/"
	base     = "/api/_c/sessions/v1/"
	platform = "X-Session-Platform"
	email    = "member@example.test"
	password = "fixture-password"
	memberID = "member000000001"
)

var sidFormat = regexp.MustCompile("^[a-z0-9]{32}$")

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func require(t *testing.T, ok bool, msg string) {
	t.Helper()
	if !ok {
		t.Fatal(msg)
	}
}

func managed(limit int) *sessions.Extension {
	return sessions.New(sessions.Config{Collections: []string{"users"}, Limits: sessions.Limits{Web: limit, Mobile: limit, Desktop: limit}})
}

type fixture struct {
	core.App
	handler http.Handler
	user    *core.Record
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	return start(t, managed(1))
}

func install(app core.App, x extkit.Extension) error {
	exts := []extkit.Extension{kv.New(), scopes.New()}
	if x != nil {
		exts = append(exts, x)
	}
	_, err := extkit.Setup(app, exts, nil, nil)
	return err
}

func start(t *testing.T, x extkit.Extension) *fixture {
	t.Helper()
	app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
	check(t, install(app, x))
	return boot(t, app)
}

func observeDB(t *testing.T, observe func(*dbx.DB)) *fixture {
	t.Helper()
	a := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir(), DBConnect: func(path string) (*dbx.DB, error) {
		db, err := core.DefaultDBConnect(path)
		if err == nil && strings.HasSuffix(path, "data.db") {
			observe(db)
		}
		return db, err
	}})
	check(t, install(a, managed(1)))
	return boot(t, a)
}

func integrated(t *testing.T) *fixture {
	x := managed(1)
	set := standard.New()
	set.APITokens = apitokens.New(apitokens.Config{Collections: []string{core.CollectionNameSuperusers, "users"}})
	set.Add(x)
	dir := t.TempDir()
	app := set.NewApp(pocketbase.Config{DefaultDataDir: dir + "/pb_data", HideStartBanner: true}, jsvm.Config{HooksDir: dir + "/pb_hooks", HooksPoolSize: 1})
	return boot(t, app)
}

func boot(t *testing.T, app core.App) *fixture {
	t.Helper()
	check(t, app.Bootstrap())
	t.Cleanup(func() {
		check(t, app.OnTerminate().Trigger(&core.TerminateEvent{App: app}, func(e *core.TerminateEvent) error { return e.App.ResetBootstrapState() }))
	})
	c, err := app.FindCollectionByNameOrId("users")
	check(t, err)
	c.Fields.GetByName("password").(*core.PasswordField).Cost = 4
	c.AuthAlert.Enabled = false
	c.OTP.Enabled = true
	check(t, app.Save(c))
	u := addUser(t, app, c, memberID, email)
	return &fixture{App: app, user: u, handler: serve(t, app)}
}

func serve(t *testing.T, app core.App) http.Handler {
	t.Helper()
	router, err := apis.NewRouter(app)
	check(t, err)
	check(t, app.OnServe().Trigger(&core.ServeEvent{App: app, Router: router}))
	h, err := router.BuildMux()
	check(t, err)
	return h
}

func addUser(t *testing.T, a core.App, c *core.Collection, id, address string) *core.Record {
	t.Helper()
	u := core.NewRecord(c)
	u.Id = id
	u.SetEmail(address)
	u.SetPassword(password)
	u.SetVerified(true)
	check(t, a.Save(u))
	return u
}

type response struct {
	code   int
	body   []byte
	header http.Header
}

func (r response) want(t *testing.T, code int) response {
	t.Helper()
	if r.code != code {
		var e struct{ Message string }
		_ = json.Unmarshal(r.body, &e)
		t.Fatalf("status %d, want %d (%s)", r.code, code, e.Message)
	}
	return r
}

func (r response) token(t *testing.T) string {
	t.Helper()
	r.want(t, 200)
	var data struct{ Token string }
	check(t, json.Unmarshal(r.body, &data))
	require(t, data.Token != "", "missing token")
	return data.Token
}

func (r response) failed(t *testing.T) {
	t.Helper()
	if r.code < 400 || bytes.Contains(r.body, []byte("eyJ")) || len(r.header.Values("Set-Cookie")) > 0 {
		t.Fatalf("failed auth published credentials or success (status %d)", r.code)
	}
}

func (f *fixture) request(method, path, token string, body any, headers ...string) response {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			panic(err)
		}
	}
	r := httptest.NewRequest(method, path, &buf)
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", token)
	}
	for i := 0; i < len(headers); i += 2 {
		r.Header.Add(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	return response{w.Code, w.Body.Bytes(), w.Header()}
}

func (f *fixture) sign(address, pw string, h ...string) response {
	return f.request("POST", users+"auth-with-password", "", map[string]string{"identity": address, "password": pw}, h...)
}

func (f *fixture) login(t *testing.T, p string) string {
	t.Helper()
	if p == "" {
		return f.sign(email, password).token(t)
	}
	return f.sign(email, password, platform, p).token(t)
}

func (f *fixture) read(tok string) response {
	return f.request("GET", users+"records/"+memberID, tok, nil)
}

func (f *fixture) refresh(tok string, h ...string) response {
	return f.request("POST", users+"auth-refresh", tok, nil, h...)
}

func (f *fixture) logout(tok string) response {
	return f.request("POST", base+"logout", tok, struct{}{})
}

func (f *fixture) revoke(tok, id string) response {
	return f.request("POST", base+"revoke", tok, map[string]string{"id": id})
}

func (f *fixture) admin(t *testing.T) string {
	t.Helper()
	c, err := f.FindCollectionByNameOrId(core.CollectionNameSuperusers)
	check(t, err)
	u := addUser(t, f.App, c, "", "admin@example.test")
	tok, err := u.NewAuthToken()
	check(t, err)
	return tok
}

func claims(t *testing.T, u *core.Record, tok string) map[string]any {
	t.Helper()
	m, err := security.ParseJWT(tok, u.TokenKey()+u.Collection().AuthToken.Secret)
	check(t, err)
	return m
}

func sid(t *testing.T, u *core.Record, tok string) string {
	t.Helper()
	id, _ := claims(t, u, tok)["sid"].(string)
	require(t, sidFormat.MatchString(id), "missing or invalid signed sid")
	return id
}

func (f *fixture) row(t *testing.T, id string) *core.Record {
	t.Helper()
	r, err := f.FindRecordById(table, id)
	check(t, err)
	return r
}

func (f *fixture) count(t *testing.T, want int) {
	t.Helper()
	n, err := f.CountRecords(table)
	check(t, err)
	if int(n) != want {
		t.Fatalf("got %d sessions, want %d", n, want)
	}
}

func (f *fixture) otp(t *testing.T, mfa string) response {
	t.Helper()
	o := core.NewOTP(f.App)
	o.SetCollectionRef(f.user.Collection().Id)
	o.SetRecordRef(f.user.Id)
	o.SetPassword("147852")
	check(t, f.Save(o))
	return f.request("POST", users+"auth-with-otp", "", map[string]string{"otpId": o.Id, "password": "147852", "mfaId": mfa}, platform, "mobile")
}

func (f *fixture) exec(t *testing.T, sql string) {
	t.Helper()
	_, err := f.DB().NewQuery(fmt.Sprintf(sql, table)).Execute()
	check(t, err)
}
