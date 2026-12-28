package sessions_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
)

func TestNativeControl(t *testing.T) {
	f := start(t, nil)
	a := f.login(t, "web")
	f.login(t, "web")
	f.read(a).want(t, 200)
	f.refresh(a).want(t, 200)
	require(t, claims(t, f.user, a)["sid"] == nil, "unexpected native session claim")
	f.request("GET", base+"list", a, nil).want(t, 404)
}

func TestClaims(t *testing.T) {
	f := newFixture(t)
	var original string
	f.OnRecordAuthRequest("users").Bind(&hook.Handler[*core.RecordAuthRequestEvent]{Priority: -10000, Func: func(e *core.RecordAuthRequestEvent) error {
		original = e.Token
		e.Response.Header().Add("X-Probe", "before")
		return e.Next()
	}})
	f.OnRecordAuthRequest("users").Bind(&hook.Handler[*core.RecordAuthRequestEvent]{Priority: 10000, Func: func(e *core.RecordAuthRequestEvent) error {
		e.Response.Header().Add("X-Probe", "after")
		return e.Next()
	}})
	r := f.sign(email, password)
	tok := r.token(t)
	require(t, strings.Join(r.header.Values("X-Probe"), ",") == "before,after", "lost response headers")
	before, after := claims(t, f.user, original), claims(t, f.user, tok)
	id := sid(t, f.user, tok)
	delete(after, "sid")
	require(t, reflect.DeepEqual(before, after), "native claims changed")
	row := f.row(t, id)
	require(t, row.GetString("collection_id") == f.user.Collection().Id && row.GetString("record_id") == memberID && row.GetString("platform") == "web" && row.GetInt("seq") == 1 && int(after["exp"].(float64)) == row.GetInt("expires_at"), "wrong login metadata")
	f.read(tok).want(t, 200)
	f.read("Bearer "+tok).want(t, 200)
	f.read(original).want(t, 401)
	f.request("GET", users+"records/"+memberID, original, nil, "X-Session-ID", id).want(t, 401)
	f.request("GET", "/api/health", "", nil).want(t, 200)
	f.sign(email, "invalid").want(t, 400)
	f.read(tok).want(t, 200)
	f.count(t, 1)
}

func TestManagedCredentials(t *testing.T) {
	f := newFixture(t)
	a := f.login(t, "")
	native, err := f.user.NewAuthToken()
	check(t, err)
	f.read(native).want(t, 401)
	f.refresh(native).want(t, 401)
	m := claims(t, f.user, a)
	for _, bad := range []any{"", 123, strings.Repeat("z", 32)} {
		m["sid"] = bad
		tok, err := security.NewJWT(m, f.user.TokenKey()+f.user.Collection().AuthToken.Secret, time.Minute)
		check(t, err)
		f.read(tok).want(t, 401)
	}
	f.read(a).want(t, 200)
	f.count(t, 1)
}

func TestPlatform(t *testing.T) {
	f := newFixture(t)
	a := f.login(t, "")
	for _, h := range [][]string{{platform, ""}, {platform, "other"}, {platform, "web,desktop"}, {platform, "web", platform, "web"}} {
		f.sign(email, password, h...).want(t, 400)
	}
	d, m := f.login(t, "desktop"), f.login(t, "mobile")
	for _, tok := range []string{a, d, m} {
		f.read(tok).want(t, 200)
	}
	f.login(t, "web")
	f.read(a).want(t, 401)
	f.refresh(a).want(t, 401)
	f.read(d).want(t, 200)
	f.read(m).want(t, 200)
	f.count(t, 3)
}

func TestRefresh(t *testing.T) {
	f := newFixture(t)
	a := f.login(t, "desktop")
	id := sid(t, f.user, a)
	row := f.row(t, id)
	old := row.GetInt("expires_at")
	for _, expiry := range []int{int(time.Now().Unix()) + 90, old + 3600} {
		row.Set("expires_at", expiry)
		check(t, f.Save(row))
		next := f.refresh(a, platform, "mobile").token(t)
		require(t, sid(t, f.user, next) == id, "refresh changed SID")
		row = f.row(t, id)
		require(t, row.GetInt("expires_at") == max(expiry, int(claims(t, f.user, next)["exp"].(float64))) && row.GetString("platform") == "desktop" && row.GetInt("seq") == 1, "refresh changed slot or lifetime")
		f.read(next).want(t, 200)
		a = next
	}
	f.count(t, 1)
}

func TestOTP(t *testing.T) {
	f := newFixture(t)
	tok := f.otp(t, "").token(t)
	f.read(tok).want(t, 200)
	require(t, f.row(t, sid(t, f.user, tok)).GetString("platform") == "mobile", "otp platform")
}

func challengeMFA(t *testing.T, f *fixture) (string, string) {
	t.Helper()
	a := f.login(t, "mobile")
	c := f.user.Collection()
	c.MFA.Enabled = true
	c.MFA.Duration = 120
	check(t, f.Save(c))
	r := f.sign(email, password, platform, "mobile").want(t, 401)
	var challenge struct{ MfaID, Token string }
	check(t, json.Unmarshal(r.body, &challenge))
	require(t, challenge.MfaID != "" && challenge.Token == "", "invalid challenge")
	f.read(a).want(t, 200)
	return a, challenge.MfaID
}

func TestNativeMFAControl(t *testing.T) {
	f := start(t, nil)
	a, id := challengeMFA(t, f)
	f.otp(t, id).token(t)
	f.read(a).want(t, 200)
}

func TestMFA(t *testing.T) {
	f := newFixture(t)
	a, id := challengeMFA(t, f)
	f.count(t, 1)
	tok := f.otp(t, id).token(t)
	f.read(a).want(t, 401)
	f.read(tok).want(t, 200)
	f.count(t, 1)
}

func TestRejectedAuth(t *testing.T) {
	for _, mode := range []string{"downstream", "status", "truncated", "token", "overflow", "unknown", "blank", "outer transaction"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			a := f.login(t, "")
			priority := 10000
			if mode == "unknown" || mode == "blank" || mode == "outer transaction" {
				priority = -10000
			}
			called := false
			f.OnRecordAuthRequest("users").Bind(&hook.Handler[*core.RecordAuthRequestEvent]{Priority: priority, Func: func(e *core.RecordAuthRequestEvent) error {
				called = true
				switch mode {
				case "unknown", "blank":
					e.AuthMethod = ""
					if mode == "unknown" {
						e.AuthMethod = "fixture"
					}
					return e.Next()
				case "outer transaction":
					return f.RunInTransaction(func(tx core.App) error {
						prev := e.App
						e.App = tx
						defer func() { e.App = prev }()
						return e.Next()
					})
				}
				e.Response.Header().Add("Set-Cookie", "stage=only")
				switch mode {
				case "status":
					return e.JSON(http.StatusConflict, map[string]string{"token": e.Token})
				case "truncated":
					_, err := e.Response.Write([]byte(`{"token":"` + e.Token))
					return err
				case "token":
					return e.JSON(200, map[string]string{"token": "wrong", "meta": e.Token})
				case "overflow":
					return e.JSON(200, map[string]string{"token": e.Token, "meta": strings.Repeat("a", 4<<20)})
				default:
					if err := e.Next(); err != nil {
						return err
					}
					return errors.New("downstream refused")
				}
			}})
			r := f.sign(email, password)
			require(t, called, "fixture hook not reached")
			r.failed(t)
			f.read(a).want(t, 200)
			f.count(t, 1)
		})
	}
}

func TestAuthResponseLimit(t *testing.T) {
	f := newFixture(t)
	f.OnRecordAuthRequest("users").Bind(&hook.Handler[*core.RecordAuthRequestEvent]{Priority: 10000, Func: func(e *core.RecordAuthRequestEvent) error {
		b, err := json.Marshal(map[string]string{"token": e.Token})
		if err != nil {
			return err
		}
		e.Response.WriteHeader(http.StatusCreated)
		_, err = e.Response.Write(append(b, bytes.Repeat([]byte(" "), (4<<20)-len(b))...))
		return err
	}})
	r := f.sign(email, password).want(t, http.StatusCreated)
	require(t, len(r.body) == 4<<20, "response truncated")
	var data struct{ Token string }
	check(t, json.Unmarshal(r.body, &data))
	f.read(data.Token).want(t, 200)
	f.row(t, sid(t, f.user, data.Token))
}

func TestIssueFailure(t *testing.T) {
	f := newFixture(t)
	a := f.login(t, "")
	s := open(t, f, a)
	f.exec(t, "CREATE TRIGGER fail_issue BEFORE INSERT ON %s BEGIN SELECT RAISE(ABORT,'fixture_write_error'); END")
	f.sign(email, password).failed(t)
	f.read(a).want(t, 200)
	f.count(t, 1)
	s.live(t)
}

func TestImpersonation(t *testing.T) {
	f := newFixture(t)
	r := f.request("POST", users+"impersonate/"+memberID, f.admin(t), map[string]int{"duration": 60})
	if r.code == 200 {
		tok := r.token(t)
		require(t, claims(t, f.user, tok)["sid"] == nil, "impersonation created a session")
		f.read(tok).want(t, 401)
	} else {
		r.want(t, 403)
	}
	f.count(t, 0)
}
