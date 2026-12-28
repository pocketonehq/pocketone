package sessions_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	settings "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/scopes"
	"pocketone.dev/ext/sessions"
)

func TestContracts(t *testing.T) {
	x := managed(1)
	require(t, x.Name() == "sessions", "wrong name")
	c := x.Contracts()
	same := func(got []extkit.ContractID, want ...string) bool {
		if len(got) != len(want) {
			return false
		}
		for _, id := range want {
			if !slices.Contains(got, extkit.ContractID(id)) {
				return false
			}
		}
		return true
	}
	require(t, same(c.Implements, "sessions/v1", "superdash.pages/v1"), "unexpected providers")
	require(t, same(c.Requires, "kv/v1") && len(c.Defaults) == 0, "unexpected dependencies")
	require(t, same(c.WorksWith, "settings/v1", "scopes/v1", "api-tokens/v1"), "unexpected optional contracts")
	plan, err := extkit.Resolve([]extkit.Extension{x}, nil, func(extkit.ContractID) bool { return false })
	check(t, err)
	require(t, len(plan.On) == 0 && plan.Off["sessions"] != "", "no missing KV diagnostic")
	f := start(t, x)
	require(t, slices.Contains(extkit.Provided(f.App), "sessions/v1"), "missing provider")
}

func TestOperations(t *testing.T) {
	ops := map[string]string{"list": "list_sessions", "logout": "end_session", "revoke": "revoke_session"}
	for _, w := range extkit.Wires() {
		if w.ID != "sessions/v1" {
			continue
		}
		for _, op := range w.Ops {
			require(t, op.Name != "" && op.Name == ops[op.Path] && !op.Public && !op.RawIn && op.Out == extkit.OutJSON && !op.NoCommand, "unexpected operation "+op.Name)
			if op.Path == "list" {
				require(t, op.Method == "GET" && op.Scope == "sessions" && op.Read && !op.Destructive, "list permissions")
			} else {
				require(t, op.Method == "POST" && op.Scope == "sessions:revoke" && !op.Read && op.Destructive, "write permissions")
			}
			if op.Path == "revoke" {
				require(t, op.Owned == "id", "revoke must resolve owner")
			}
			delete(ops, op.Path)
		}
	}
	if len(ops) != 0 {
		t.Fatalf("missing operations %v", ops)
	}
}

func TestUnmanagedDefault(t *testing.T) {
	f := start(t, sessions.New(sessions.Config{}))
	a := f.login(t, "")
	f.login(t, "")
	f.read(a).want(t, 200)
	require(t, claims(t, f.user, a)["sid"] == nil, "implicitly managed users")
	f.count(t, 0)
}

func TestOnlyRequiredProvider(t *testing.T) {
	app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
	_, err := extkit.Setup(app, []extkit.Extension{kv.New(), managed(1)}, nil, nil)
	check(t, err)
	f := boot(t, app)
	a := f.login(t, "")
	b := f.login(t, "")
	f.read(a).want(t, 401)
	f.read(b).want(t, 200)
	f.request("GET", base+"list", b, nil).want(t, 403)
	f.logout(b).want(t, 403)
	f.read(b).want(t, 200)
}

func TestCollectionResolution(t *testing.T) {
	for _, tc := range []struct {
		name string
		refs []string
		ok   bool
	}{
		{"name", []string{"users"}, true},
		{"id", []string{"_pb_users_auth_"}, true},
		{"missing", []string{"missing"}, false},
		{"blank", []string{" "}, false},
		{"base", []string{"ordinary"}, false},
		{"superuser", []string{core.CollectionNameSuperusers}, false},
		{"superuser ID", nil, false},
		{"duplicate", []string{"users", "users"}, false},
		{"alias", []string{"users", "_pb_users_auth_"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
			check(t, a.Bootstrap())
			t.Cleanup(func() { check(t, a.ResetBootstrapState()) })
			check(t, a.Save(core.NewBaseCollection("ordinary")))
			if tc.refs == nil {
				c, err := a.FindCollectionByNameOrId(core.CollectionNameSuperusers)
				check(t, err)
				tc.refs = []string{c.Id}
			}
			r, err := apis.NewRouter(a)
			check(t, err)
			_, err = extkit.Setup(a, []extkit.Extension{kv.New(), sessions.New(sessions.Config{Collections: tc.refs})}, nil, nil)
			if err == nil {
				err = a.OnServe().Trigger(&core.ServeEvent{App: a, Router: r})
			}
			if (err == nil) != tc.ok {
				t.Fatalf("expected valid=%v, got %v", tc.ok, err)
			}
		})
	}
}

func TestInvalidLimit(t *testing.T) {
	a := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
	err := install(a, managed(-1))
	var bad *extkit.Error
	if !errors.As(err, &bad) || bad.Code != "invalid_limits" || bad.Status != 400 {
		t.Fatalf("register with negative limit: got %v, want invalid_limits (400)", err)
	}
}

// Reopen the same database with fresh extension values. A name that changes
// during the first run must not change the configured identity.
func TestManagedRestart(t *testing.T) {
	dir := t.TempDir()
	var id, token string
	run := func(t *testing.T, refs []string) *fixture {
		t.Helper()
		a := core.NewBaseApp(core.BaseAppConfig{DataDir: dir})
		check(t, install(a, sessions.New(sessions.Config{Collections: refs})))
		check(t, a.Bootstrap())
		t.Cleanup(func() { check(t, a.ResetBootstrapState()) })
		return &fixture{App: a, handler: serve(t, a)}
	}
	if !t.Run("unmanaged", func(t *testing.T) {
		f := run(t, nil)
		c, err := f.FindCollectionByNameOrId("users")
		check(t, err)
		id = c.Id
		c.AuthAlert.Enabled = false
		c.Fields.GetByName("password").(*core.PasswordField).Cost = 4
		check(t, f.Save(c))
		addUser(t, f.App, c, memberID, email)
		token = f.login(t, "")
		f.read(token).want(t, 200)
	}) {
		return
	}
	if !t.Run("enable", func(t *testing.T) {
		f := run(t, []string{id})
		f.read(token).want(t, 401)
		token = f.login(t, "")
		c, err := f.FindCollectionByNameOrId(id)
		check(t, err)
		c.Name = "members"
		check(t, f.Save(c))
	}) {
		return
	}
	if !t.Run("renamed", func(t *testing.T) {
		f := run(t, []string{id})
		require(t, len(f.list(t, token)) == 1, "lost session on restart")
		empty(t, f.logout(token))
		f.request("GET", "/api/collections/members/records/"+memberID, token, nil).want(t, 401)
	}) {
		return
	}
	t.Run("disable", func(t *testing.T) {
		f := run(t, nil)
		f.request("GET", "/api/collections/members/records/"+memberID, token, nil).want(t, 200)
	})
}

func TestLayerIsolation(t *testing.T) {
	refs := []string{"users"}
	x := sessions.New(sessions.Config{Collections: refs, Limits: sessions.Limits{Web: 1, Desktop: 1}})
	refs[0] = "missing"
	layer := func(v map[string]any) *fixture {
		a := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
		_, err := extkit.Setup(a, []extkit.Extension{kv.New(), scopes.New(), x}, func(name string) extkit.Config {
			if name == "sessions" {
				return extkit.Config{v}
			}
			return nil
		}, nil)
		check(t, err)
		return boot(t, a)
	}
	a := layer(map[string]any{"collections": []string{}})
	b := layer(map[string]any{"limits": map[string]int{"web": 0}})
	c := layer(nil)
	require(t, claims(t, a.user, a.login(t, ""))["sid"] == nil, "empty list ignored")
	a.count(t, 0)
	w, d := b.login(t, "web"), b.login(t, "desktop")
	b.login(t, "web")
	b.login(t, "desktop")
	b.read(w).want(t, 200)
	b.read(d).want(t, 401)
	first := c.login(t, "")
	last := c.login(t, "")
	c.read(first).want(t, 401)
	c.read(w).want(t, 401)
	b.read(w).want(t, 200)
	s := open(t, c, last)
	toggle(t, b, false, "")
	b.request("GET", base+"list", w, nil).want(t, 403)
	require(t, len(c.list(t, last)) == 1, "grant leaked between apps")
	b.login(t, "desktop")
	s.live(t)
}

type section interface {
	settings.Section
	settings.Saver
}

func writable(t *testing.T, a core.App, name string) section {
	t.Helper()
	s, ok := settings.SectionOf(a, name)
	require(t, ok, "missing "+name+" settings")
	w, ok := s.(section)
	require(t, ok, "read-only "+name)
	return w
}

func limits(t *testing.T, f *fixture, n int) {
	t.Helper()
	raw, err := json.Marshal(map[string]int{"web": n, "desktop": 1, "mobile": 1})
	check(t, err)
	_, err = writable(t, f.App, "sessions").Save(t.Context(), raw)
	check(t, err)
}

func TestServeAgain(t *testing.T) {
	f := newFixture(t)
	hooks := func() [7]int {
		return [7]int{
			f.OnRecordAuthRefreshRequest().Length(), f.OnRecordAuthRequest().Length(),
			f.OnRecordUpdateExecute().Length(), f.OnRecordDeleteExecute().Length(), f.OnCollectionDeleteExecute().Length(),
			f.OnRealtimeSubscribeRequest().Length(), f.OnRealtimeMessageSend().Length(),
		}
	}
	before := hooks()
	a := f.login(t, "")
	f.handler = serve(t, f.App)
	if after := hooks(); after != before {
		t.Fatalf("app hooks grew on second serve: %v -> %v", before, after)
	}
	f.refresh(a).want(t, 200)
	f.login(t, "")
	f.read(a).want(t, 401)
	f.count(t, 1)
}

func TestSettings(t *testing.T) {
	x := managed(1)
	a, b := start(t, x), start(t, x)
	sa, sb := writable(t, a.App, "sessions"), writable(t, b.App, "sessions")
	get := func(s section) int {
		v, err := s.Get(t.Context())
		check(t, err)
		var out map[string]int
		check(t, json.Unmarshal(v, &out))
		require(t, len(out) == 3, "unexpected setting count")
		return out["web"]
	}
	for _, v := range []string{
		`null`, `{}`, `{"web":1,"desktop":1}`,
		`{"web":null,"desktop":1,"mobile":1}`,
		`{"web":1,"desktop":null,"mobile":1}`,
		`{"web":1,"desktop":1,"mobile":null}`,
		`{"web":-1,"desktop":0,"mobile":0}`,
		`{"web":1,"desktop":0.5,"mobile":0}`,
		`{"web":1,"desktop":0,"mobile":"one"}`,
	} {
		_, err := sa.Save(t.Context(), json.RawMessage(v))
		var bad *extkit.Error
		if !errors.As(err, &bad) || bad.Status != 400 {
			t.Errorf("save %s: got %v, want 400", v, err)
		}
	}
	require(t, get(sa) == 1, "invalid settings persisted")
	_, err := sb.Save(t.Context(), json.RawMessage(`{"web":0,"desktop":0,"mobile":0}`))
	check(t, err)
	require(t, get(sb) == 0, "explicit zero rejected")
	rollback := errors.New("rollback")
	err = a.RunInTransaction(func(tx core.App) error {
		for _, s := range []section{sa, sb} {
			_, e := s.Save(extkit.WithTx(t.Context(), tx), json.RawMessage(`{"web":3,"desktop":1,"mobile":1}`))
			if e != nil {
				return e
			}
		}
		return rollback
	})
	require(t, errors.Is(err, rollback) && get(sa) == 1 && get(sb) == 3, "wrong transaction or cross-app state")
}

func TestDashboards(t *testing.T) {
	f := integrated(t)
	a := f.login(t, "")
	admin := f.admin(t)
	const get = "/api/_c/settings/v1/get?extension=sessions"
	f.request("GET", get, a, nil).want(t, 403)
	f.request("POST", "/api/_c/settings/v1/save", a, map[string]any{"extension": "sessions", "values": map[string]int{"web": 5, "desktop": 5, "mobile": 5}}).want(t, 403)
	r := f.request("GET", get, admin, nil).want(t, 200)
	info := writable(t, f.App, "sessions").Info()
	require(t, len(info.Fields) == 3, "expected three settings")
	page := f.request(http.MethodGet, "/_/sessions/", "", nil, "Cookie", "pb_superdash="+admin).want(t, 200)
	for _, key := range []string{"web", "desktop", "mobile"} {
		require(t, slices.ContainsFunc(info.Fields, func(v settings.Field) bool { return v.Key == key && v.Type == settings.FieldNumber }), "number field "+key)
		require(t, strings.Contains(string(r.body), key) && strings.Contains(string(page.body), `name="`+key+`"`), "missing "+key)
	}
	guest := f.request("GET", "/_/sessions/", "", nil)
	require(t, !strings.Contains(string(guest.body), `name="desktop"`), "anonymous settings form")
	f.login(t, "")
	f.read(a).want(t, 401)
}
