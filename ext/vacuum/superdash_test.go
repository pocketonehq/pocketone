package vacuum_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	vacuumv1 "pocketone.dev/ext/contracts/vacuum/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
	"pocketone.dev/ext/vacuum"
)

const page = "/_/vacuum/"

func TestSuperdashSchedule(t *testing.T) {
	s := superdashtest.New(t, nil, settings.New(), vacuum.New())
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page(page, super, 200, []string{"data.db", "auxiliary.db", "Not run yet.", "Every 30 days", "Compact now"}, []string{"isn't built yet", "Next run"})
	s.Saved(s.Do("POST", page, s.Form(page, super).With("enabled", "on", "every", "24h"), super))
	if got, err := vacuum.LoadSettings(s.App); err != nil || !got.Enabled || got.Every != "24h" {
		t.Fatalf("saved %+v, %v", got, err)
	}
	s.Page(page, super, 200, []string{"Next run: 20", `value="24h" selected`}, nil)

	s.Refused(s.Do("POST", page, s.Form(page, super).With("every", "5m"), super), "at least an hour")
	if got, _ := vacuum.LoadSettings(s.App); got.Every != "24h" {
		t.Fatalf("a refused schedule was saved: %+v", got)
	}
	s.Page(page, s.SignedIn(devusers.UserEmail), 404, nil, nil)
}

func TestSuperdashCompactNow(t *testing.T) {
	s := superdashtest.New(t, nil, settings.New(), vacuum.New())
	super := s.SignedIn(devusers.SuperuserEmail)
	for _, q := range []string{"CREATE TABLE bloat (b BLOB)", "WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < 400) INSERT INTO bloat SELECT randomblob(10000) FROM n", "DELETE FROM bloat", "PRAGMA wal_checkpoint(TRUNCATE)"} {
		if _, err := s.App.DB().NewQuery(q).Execute(); err != nil {
			t.Fatal(err)
		}
	}
	size := func() int64 {
		st, err := os.Stat(filepath.Join(s.App.DataDir(), "data.db"))
		if err != nil {
			t.Fatal(err)
		}
		return st.Size()
	}
	before := size()
	res := s.Do("POST", page, map[string][]string{"action": {"compact"}}, super)
	s.Saved(res)
	if after := size(); before-after < 1_000_000 {
		t.Fatalf("%d bytes, then %d", before, after)
	}
	s.Page(page, superdashtest.After(super, res), 200, []string{"Finished.", "MB given back to the disk."}, []string{"Not run yet"})
}

// hosted attaches the app to a host that compacts its apps' databases itself. It registers before vacuum.
type hosted struct{ status vacuumv1.Status }

func (hosted) Name() string { return "hosted" }

func (h hosted) Register(app core.App, _ extkit.Config) error {
	host := extkit.NewScope("multisite")
	vacuumv1.Contract.ProvideForInstances(host, func(string) vacuumv1.Vacuum { return h })
	extkit.AttachHost(app, host, "a")
	return nil
}

func (h hosted) Status(context.Context, extkit.Auth) (vacuumv1.Status, error) { return h.status, nil }

func TestSuperdashOnAHost(t *testing.T) {
	h := hosted{vacuumv1.Status{Provider: "host", Enabled: true, Every: "24h", Last: &vacuumv1.Run{Error: "disk <full>"}}}
	s := superdashtest.New(t, nil, h, settings.New(), vacuum.New())
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page(page, super, 200, []string{"Your host compacts", "Only the host can change these.", "failed: disk &lt;full&gt;"}, []string{"Compact now", "disk <full>"})
}
