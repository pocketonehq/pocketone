package sessions_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	scopesv1 "pocketone.dev/ext/contracts/scopes/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/sessions"
)

type item struct {
	ID, Platform string
	Current      bool
	Created      time.Time
	ExpiresAt    int64
}

func (f *fixture) list(t *testing.T, tok string) []item {
	t.Helper()
	r := f.request("GET", base+"list", tok, nil).want(t, 200)
	var result struct{ Items []item }
	dec := json.NewDecoder(bytes.NewReader(r.body))
	dec.DisallowUnknownFields()
	check(t, dec.Decode(&result))
	for _, it := range result.Items {
		require(t, sidFormat.MatchString(it.ID) && !it.Created.IsZero() && it.Created.Location() == time.UTC && it.ExpiresAt > time.Now().Unix(), "invalid session summary")
		row := f.row(t, it.ID)
		require(t, it.Platform == row.GetString("platform") && it.ExpiresAt == int64(row.GetInt("expires_at")) && it.Created.Equal(row.GetDateTime("created").Time()), "summary differs from storage")
	}
	return result.Items
}

func empty(t *testing.T, r response) {
	t.Helper()
	r.want(t, 200)
	var v map[string]any
	check(t, json.Unmarshal(r.body, &v))
	require(t, v != nil && len(v) == 0, "expected empty JSON object")
}

func TestSelfService(t *testing.T) {
	f := newFixture(t)
	a, b, c := f.login(t, ""), f.login(t, "mobile"), f.login(t, "desktop")
	x, y, z := sid(t, f.user, a), sid(t, f.user, b), sid(t, f.user, c)
	f.exec(t, "UPDATE %s SET created=CASE WHEN platform='web' THEN '2025-01-01 00:00:00.000Z' ELSE '2025-01-02 00:00:00.000Z' END")
	items := f.list(t, a)
	require(t, len(items) == 3 && items[0].ID == min(y, z) && items[1].ID == max(y, z) && items[2].ID == x, "order by creation then ID")
	for _, it := range items {
		require(t, it.Current == (it.ID == x), "incorrect current flag")
	}
	empty(t, f.revoke(a, y))
	f.revoke(a, y).want(t, 404)
	f.read(b).want(t, 401)
	f.refresh(b).want(t, 401)
	empty(t, f.logout(a))
	f.logout(a).want(t, 401)
	f.read(c).want(t, 200)
	empty(t, f.revoke(c, z))
	f.count(t, 0)
}

func TestOwnership(t *testing.T) {
	f := newFixture(t)
	other := addUser(t, f.App, f.user.Collection(), "", "other@example.test")
	a := f.login(t, "")
	b := f.sign(other.Email(), password).token(t)
	foreign := sid(t, other, b)
	items := f.list(t, a)
	require(t, len(items) == 1, "expected exactly one session")
	require(t, items[0].ID == sid(t, f.user, a), "foreign session listed")
	miss := f.revoke(a, strings.Repeat("z", 32)).want(t, 404)
	r := f.revoke(a, foreign).want(t, 404)
	require(t, bytes.Equal(miss.body, r.body), "target existence disclosed")
	f.request("GET", users+"records/"+other.Id, b, nil).want(t, 200)
	f.read(a).want(t, 200)
	f.count(t, 2)
}

func TestLogoutUsesCaller(t *testing.T) {
	f := newFixture(t)
	a, b := f.login(t, ""), f.login(t, "desktop")
	r := f.request("POST", base+"logout", a, map[string]string{"id": sid(t, f.user, b), "platform": "desktop"})
	if r.code == 400 {
		f.read(a).want(t, 200)
	} else {
		empty(t, r)
		f.read(a).want(t, 401)
	}
	f.read(b).want(t, 200)
}

func TestCollections(t *testing.T) {
	a := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
	check(t, a.Bootstrap())
	t.Cleanup(func() { check(t, a.ResetBootstrapState()) })
	staff := core.NewAuthCollection("staff")
	staff.AuthAlert.Enabled = false
	check(t, a.Save(staff))
	u, err := a.FindCollectionByNameOrId("users")
	check(t, err)
	owner := addUser(t, a, u, memberID, email)
	employee := addUser(t, a, staff, "", email)
	x := sessions.New(sessions.Config{Collections: []string{u.Id, staff.Name}, Limits: sessions.Limits{Web: 1}})
	check(t, install(a, x))
	f := &fixture{App: a, handler: serve(t, a), user: owner}
	first := f.login(t, "")
	second := f.request("POST", "/api/collections/staff/auth-with-password", "", map[string]string{"identity": email, "password": password}).token(t)
	f.read(first).want(t, 200)
	f.revoke(first, sid(t, employee, second)).want(t, 404)
	require(t, len(f.list(t, second)) == 1, "session leaked across auth collections")
	f.login(t, "")
	f.request("POST", "/api/collections/staff/auth-refresh", second, nil).want(t, 200)
}

func toggle(t *testing.T, f *fixture, enabled bool, grant string) {
	t.Helper()
	input := map[string]any{"rows": grant}
	for _, r := range scopesv1.Defaults(f.App) {
		if r.Extension == "sessions" {
			input["row:"+r.ID] = enabled
		}
	}
	require(t, len(input) > 1, "missing scopes default")
	raw, err := json.Marshal(input)
	check(t, err)
	_, err = writable(t, f.App, "scopes").Save(t.Context(), raw)
	check(t, err)
}

func TestGrants(t *testing.T) {
	f := newFixture(t)
	a, b := f.login(t, ""), f.login(t, "mobile")
	id := sid(t, f.user, b)
	toggle(t, f, false, "")
	f.request("GET", base+"list", a, nil).want(t, 403)
	for _, grant := range []string{"sessions:read", "sessions"} {
		toggle(t, f, false, "users => "+grant)
		require(t, len(f.list(t, a)) == 2, "list denied with "+grant)
		f.revoke(a, id).want(t, 403)
		f.logout(a).want(t, 403)
	}
	toggle(t, f, true, "")
	empty(t, f.revoke(a, id))
}

func TestStorageError(t *testing.T) {
	f := newFixture(t)
	a := f.login(t, "")
	target := sid(t, f.user, a)
	s := open(t, f, a)
	f.exec(t, "CREATE TRIGGER fail_revoke BEFORE DELETE ON %s BEGIN SELECT RAISE(ABORT,'fixture_db_error'); END")
	for _, r := range []response{f.revoke(a, target), f.logout(a)} {
		r.want(t, 500)
		for _, s := range []string{"fixture_db_error", table, "fail_revoke"} {
			require(t, !bytes.Contains(r.body, []byte(s)), "storage details leaked")
		}
	}
	f.read(a).want(t, 200)
	f.count(t, 1)
	s.live(t)
}

func TestNoInteractiveAuthority(t *testing.T) {
	f := integrated(t)
	a := f.login(t, "")
	admin := f.admin(t)
	r := f.request("POST", "/api/_c/api-tokens/v1", admin, map[string]any{"name": "fixture", "scopes": []string{}}).want(t, 200)
	token := r.token(t)
	require(t, strings.HasPrefix(token, "pbt_"), "no API token")
	member := f.request("POST", "/api/_c/api-tokens/v1", a, map[string]any{"name": "member", "scopes": []string{}}).token(t)
	f.read(member).want(t, 200)
	f.request("GET", base+"list", member, nil).want(t, 403)
	f.logout(member).want(t, 403)
	for _, auth := range []string{admin, token} {
		f.request("GET", "/api/collections/users/records", auth, nil).want(t, 200)
		f.request("GET", base+"list", auth, nil).want(t, 403)
		f.logout(auth).want(t, 403)
	}
	f.read(a).want(t, 200)
	f.count(t, 1)
}

func TestInProcessCalls(t *testing.T) {
	f := newFixture(t)
	a := f.login(t, "")
	target := sid(t, f.user, a)
	n := 0
	for _, tool := range extkit.ProvidedTools(f.App) {
		if tool.Contract != "sessions/v1" {
			continue
		}
		n++
		args := json.RawMessage("{}")
		if tool.Op == "revoke_session" {
			args, _ = json.Marshal(map[string]string{"id": target})
		}
		for _, auth := range []extkit.Auth{extkit.Internal, {Kind: "record", Collection: "users", ID: memberID, RecordID: memberID, Via: "http"}} {
			_, err := tool.Call(t.Context(), auth, args)
			var apiErr *extkit.Error
			require(t, errors.As(err, &apiErr) && apiErr.Status == 403, "missing interactive context for "+tool.Op)
		}
	}
	require(t, n == 3, "expected three contract tools")
	f.read(a).want(t, 200)
	f.count(t, 1)
}

func TestMCP(t *testing.T) {
	f := integrated(t)
	a := f.login(t, "")
	tok := f.request("POST", "/api/_c/api-tokens/v1", f.admin(t), map[string]any{"name": "mcp", "scopes": []string{}}).token(t)
	rpc := func(method string, params any) []byte {
		return f.request("POST", "/mcp", "Bearer "+tok, map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}, "Accept", "application/json, text/event-stream").want(t, 200).body
	}
	type tool struct {
		Name        string
		Annotations struct{ DestructiveHint, ReadOnlyHint bool }
	}
	var out struct{ Result struct{ Tools []tool } }
	check(t, json.Unmarshal(rpc("tools/list", map[string]any{}), &out))
	for _, name := range []string{"sessions_list_sessions", "sessions_end_session", "sessions_revoke_session"} {
		index := slices.IndexFunc(out.Result.Tools, func(x tool) bool { return x.Name == name })
		require(t, index >= 0, "tool missing "+name)
		h := out.Result.Tools[index].Annotations
		require(t, h.ReadOnlyHint == (name == "sessions_list_sessions") && h.DestructiveHint != h.ReadOnlyHint, "tool hints "+name)
		args := map[string]string{}
		if name == "sessions_revoke_session" {
			args["id"] = sid(t, f.user, a)
		}
		var reply struct{ Result struct{ IsError bool } }
		check(t, json.Unmarshal(rpc("tools/call", map[string]any{"name": name, "arguments": args}), &reply))
		require(t, reply.Result.IsError, "MCP call succeeded without a session")
	}
	f.read(a).want(t, 200)
	f.count(t, 1)
}
