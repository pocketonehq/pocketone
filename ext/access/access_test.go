package access

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	accessv1 "pocketone.dev/ext/contracts/access/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/kv"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return New() },
		conformance.Options{Deps: []extkit.Extension{kv.New()}})
}

type world struct {
	app        *tests.TestApp
	alice, bob *core.Record
}

// newWorld: users with a role field; billing's default gives users "billing"; pocketone.yaml gives billing admins
// refunds and every owner's billing reads.
func newWorld(t *testing.T) *world {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	users.Fields.Add(&core.TextField{Name: "role"})
	if err := app.Save(users); err != nil {
		t.Fatal(err)
	}
	layer := extkit.Config{{"rows": []map[string]any{
		{"who": "users", "where": "role = 'billing_admin'", "grant": []string{"billing:refunds", "billing:read@all"}},
	}}}
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), New()}, func(name string) extkit.Config {
		if name == Name {
			return layer
		}
		return nil
	}, nil); err != nil {
		t.Fatal(err)
	}
	accessv1.AddDefault(app, "billing", accessv1.Default{Name: "owners", Who: "users", Grant: []string{"billing"},
		Description: "Owners manage their own billing."})
	w := &world{app: app}
	mk := func(email, role string) *core.Record {
		u := core.NewRecord(users)
		u.SetEmail(email)
		u.SetPassword("password123")
		u.Set("role", role)
		if err := app.Save(u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	w.alice, w.bob = mk("alice@example.com", ""), mk("bob@example.com", "billing_admin")
	return w
}

func (w *world) grants(t *testing.T, a extkit.Auth) []string {
	t.Helper()
	gs, err := extkit.GrantsOf(context.Background(), w.app, a)
	if err != nil {
		t.Fatal(err)
	}
	out := gs.Strings()
	slices.Sort(out)
	return out
}

func as(r *core.Record) extkit.Auth {
	return extkit.Auth{Kind: "record", ID: r.Id, Collection: r.Collection().Name, RecordID: r.Id}
}

func TestPolicyLayers(t *testing.T) {
	w := newWorld(t)
	if got := w.grants(t, as(w.alice)); !slices.Equal(got, []string{"billing"}) {
		t.Errorf("alice: %v", got)
	}
	if got := w.grants(t, as(w.bob)); !slices.Equal(got, []string{"billing", "billing:read@all", "billing:refunds"}) {
		t.Errorf("bob: %v", got)
	}
	if got := w.grants(t, extkit.Auth{Kind: "superuser", Collection: core.CollectionNameSuperusers, RecordID: "x"}); !slices.Equal(got, []string{"*@all"}) {
		t.Errorf("superuser: %v", got)
	}
	if got := w.grants(t, extkit.Auth{}); len(got) != 0 {
		t.Errorf("anonymous: %v", got)
	}
	// a token narrows its principal's grants, never widens them
	tok := as(w.bob)
	tok.Kind, tok.Scopes = "token", []string{"billing:read", "kv"}
	if got := w.grants(t, tok); !slices.Equal(got, []string{"billing:read", "billing:read@all"}) {
		t.Errorf("bob's token: %v", got)
	}
}

func TestRoleChangeAppliesNextCall(t *testing.T) {
	w := newWorld(t)
	_ = w.grants(t, as(w.alice)) // cached
	w.alice.Set("role", "billing_admin")
	if err := w.app.Save(w.alice); err != nil {
		t.Fatal(err)
	}
	if got := w.grants(t, as(w.alice)); !slices.Contains(got, "billing:refunds") {
		t.Errorf("alice after promotion: %v", got)
	}
	w.alice.Set("role", "")
	if err := w.app.Save(w.alice); err != nil {
		t.Fatal(err)
	}
	if got := w.grants(t, as(w.alice)); slices.Contains(got, "billing:refunds") {
		t.Errorf("alice after demotion: %v", got)
	}
}

func section(t *testing.T, w *world) settingsSection {
	t.Helper()
	p, ok := accessv1.Contract.Of(w.app)
	if !ok {
		t.Fatal("no access/v1 provider")
	}
	return settingsSection{p.(*Policy)}
}

func TestSettingsSwitchesOffDefaultsAndAddsRows(t *testing.T) {
	w := newWorld(t)
	s := section(t, w)
	ctx := context.Background()
	// switch billing's default off, add a row
	in := `{"row:billing.owners": false, "row:yaml.1": true, "rows": "users where role = 'support' => kv:read\n* => llm:usage"}`
	if _, err := s.Save(ctx, json.RawMessage(in)); err != nil {
		t.Fatal(err)
	}
	if got := w.grants(t, as(w.alice)); !slices.Equal(got, []string{"llm:usage"}) {
		t.Errorf("alice with billing's default off: %v", got)
	}
	if got := w.grants(t, as(w.bob)); !slices.Contains(got, "billing:refunds") || slices.Contains(got, "billing") {
		t.Errorf("bob: %v", got)
	}
	raw, err := s.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	_ = json.Unmarshal(raw, &got)
	if got["row:billing.owners"] != false || got["row:yaml.1"] != true ||
		got["rows"] != "users where role = 'support' => kv:read\n* => llm:usage" {
		t.Errorf("get: %v", got)
	}
	rows, _ := s.p.Rows(ctx)
	if rows[0].ID != "superusers" || rows[0].Source != accessv1.SourceFixed {
		t.Errorf("the superusers row isn't first and fixed: %+v", rows[0])
	}
	// the fixed row isn't a field: nothing in Settings can switch it off
	for _, f := range s.Info().Fields {
		if strings.Contains(f.Key, "superusers") {
			t.Errorf("Settings offers %s", f.Key)
		}
	}
}

func TestSettingsRefusesBadRows(t *testing.T) {
	w := newWorld(t)
	s := section(t, w)
	for _, rows := range []string{
		"_superusers => kv",                 // superusers are fixed
		"posts => kv",                       // not an auth collection
		"users where nosuchfield = 1 => kv", // filter doesn't run
		"users => Billing",                  // not a scope
		"users billing",                     // no =>
		"* where role = 'x' => kv",          // a filter needs one collection
		"users =>",                          // grants nothing
	} {
		b, _ := json.Marshal(map[string]any{"rows": rows})
		if _, err := s.Save(context.Background(), b); err == nil {
			t.Errorf("%q was accepted", rows)
		}
	}
}
