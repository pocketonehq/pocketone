package sessions_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

func TestMigration(t *testing.T) {
	x := managed(1)
	steps := x.Migrations()
	require(t, len(steps) == 1 && steps[0].Name == "0001_records" && steps[0].Down != nil, "missing reversible 0001_records")
	f := start(t, x)
	schema := func() string {
		c, err := f.FindCollectionByNameOrId(table)
		check(t, err)
		require(t, c.System && c.Type == core.CollectionTypeBase && c.ListRule == nil && c.ViewRule == nil && c.CreateRule == nil && c.UpdateRule == nil && c.DeleteRule == nil, "expected locked system collection")
		names := []string{"id", "collection_id", "record_id", "platform", "seq", "expires_at", "created", "updated"}
		require(t, len(c.Fields) == len(names), "unexpected fields")
		for _, name := range names {
			field := c.Fields.GetByName(name)
			require(t, field != nil && field.GetSystem() && field.GetId() != "", "missing or unprotected "+name)
			switch name {
			case "id":
				v, ok := field.(*core.TextField)
				require(t, ok && v.Required && v.PrimaryKey && v.Min == 32 && v.Max == 32, "SID primary key")
			case "collection_id", "record_id":
				v, ok := field.(*core.TextField)
				require(t, ok && v.Required, name)
			case "platform":
				v, ok := field.(*core.SelectField)
				require(t, ok && v.Required && v.MaxSelect == 1, "platform")
				values := slices.Clone(v.Values)
				slices.Sort(values)
				require(t, slices.Equal(values, []string{"desktop", "mobile", "web"}), "invalid platforms")
			case "seq", "expires_at":
				v, ok := field.(*core.NumberField)
				require(t, ok && v.Required && v.OnlyInt && v.Min != nil && *v.Min == 1, name)
			case "created", "updated":
				v, ok := field.(*core.AutodateField)
				require(t, ok && v.OnCreate && v.OnUpdate == (name == "updated"), name)
			}
		}
		var indexes []struct {
			Name   string
			Unique int
		}
		check(t, f.DB().NewQuery("SELECT name, [unique] FROM pragma_index_list('_sessions_records') WHERE origin='c'").All(&indexes))
		foundGroup, foundExpiry := false, false
		for _, idx := range indexes {
			require(t, strings.Contains(idx.Name, "_sessions_"), "index outside extension namespace")
			var columns []string
			check(t, f.DB().NewQuery("SELECT name FROM pragma_index_info({:idx}) ORDER BY seqno").Bind(map[string]any{"idx": idx.Name}).Column(&columns))
			switch strings.Join(columns, ",") {
			case "collection_id,record_id,platform,seq":
				foundGroup = idx.Unique == 1
			case "expires_at":
				foundExpiry = idx.Unique == 0
			}
		}
		require(t, foundGroup && foundExpiry, "missing group or expiry index")
		b, err := json.Marshal(c.Fields)
		check(t, err)
		return c.Id + string(b)
	}
	before := schema()
	a := f.login(t, "")
	f.request("GET", "/api/collections/"+table+"/records", a, nil).want(t, 403)
	again, err := extkit.MigrateUp(f.App, x.Name(), steps)
	check(t, err)
	require(t, len(again) == 0, "migration applied twice")
	f.count(t, 1)
	down, err := extkit.MigrateDown(f.App, x.Name(), steps, 1)
	check(t, err)
	require(t, slices.Equal(down, []string{"0001_records"}) && !f.HasTable(table), "rollback left session table")
	_, err = f.FindRecordById("users", memberID)
	check(t, err)
	up, err := extkit.MigrateUp(f.App, x.Name(), steps)
	check(t, err)
	require(t, slices.Equal(down, up) && before == schema(), "schema changed after reinstall")
	f.count(t, 0)
}

func TestSchemaValidation(t *testing.T) {
	f := newFixture(t)
	c, err := f.FindCollectionByNameOrId(table)
	check(t, err)
	fresh := func() *core.Record {
		r := core.NewRecord(c)
		r.Id = strings.Repeat("a", 32)
		r.Set("collection_id", f.user.Collection().Id)
		r.Set("record_id", memberID)
		r.Set("platform", "web")
		r.Set("seq", 1)
		r.Set("expires_at", time.Now().Unix()+120)
		return r
	}
	for _, bad := range []struct {
		key   string
		value any
	}{{"id", "short"}, {"id", strings.Repeat("X", 32)}, {"record_id", ""}, {"collection_id", ""}, {"platform", "other"}, {"seq", 0}, {"seq", 1.5}, {"expires_at", -1}, {"expires_at", 2.5}} {
		r := fresh()
		r.Set(bad.key, bad.value)
		if err := f.Save(r); err == nil || !strings.Contains(err.Error(), bad.key) {
			t.Errorf("invalid %s accepted or failed on another field: %v", bad.key, err)
		}
	}
	r := fresh()
	check(t, f.Save(r))
	other := fresh()
	other.Id = strings.Repeat("b", 32)
	require(t, f.Save(other) != nil, "duplicate sequence accepted")
	other = fresh()
	other.Id = strings.Repeat("c", 32)
	other.Set("platform", "desktop")
	check(t, f.Save(other))
}

func TestExpiry(t *testing.T) {
	f := newFixture(t)
	a, b := f.login(t, ""), f.login(t, "mobile")
	r := f.row(t, sid(t, f.user, a))
	r.Set("expires_at", time.Now().Unix())
	check(t, f.Save(r))
	f.read(a).want(t, 401)
	f.refresh(a).want(t, 401)
	f.revoke(b, r.Id).want(t, 404)
	require(t, len(f.list(t, b)) == 1, "expired session listed")
	f.read(b).want(t, 200)
}

func TestUnlimited(t *testing.T) {
	f := start(t, managed(0))
	a := f.login(t, "")
	f.exec(t, `WITH RECURSIVE n(i) AS (VALUES(2) UNION ALL SELECT i+1 FROM n WHERE i<1201)
INSERT INTO %s (id,collection_id,record_id,platform,seq,expires_at,created,updated)
SELECT lower(hex(randomblob(16))),collection_id,record_id,platform,i,CASE WHEN i=2 THEN 1 ELSE expires_at END,created,updated FROM _sessions_records,n WHERE seq=1`)
	b := f.login(t, "")
	f.read(a).want(t, 200)
	f.count(t, 1201)
	require(t, f.row(t, sid(t, f.user, b)).GetInt("seq") == 1202, "wrong unlimited sequence")
}

func TestCleanup(t *testing.T) {
	// Observe the work per statement without prescribing a batch size.
	var batches atomic.Int64
	f := observeDB(t, func(db *dbx.DB) {
		db.ExecLogFunc = func(_ context.Context, _ time.Duration, q string, result sql.Result, err error) {
			if err == nil && strings.Contains(q, table) && strings.Contains(strings.ToUpper(q), "DELETE") {
				if n, err := result.RowsAffected(); err == nil && n > 0 {
					batches.Add(1)
				}
			}
		}
	})
	tok := f.login(t, "")
	f.exec(t, `WITH RECURSIVE n(i) AS (VALUES(2) UNION ALL SELECT i+1 FROM n WHERE i<10002)
INSERT INTO %s (id,collection_id,record_id,platform,seq,expires_at,created,updated)
SELECT lower(hex(randomblob(16))),collection_id,record_id,platform,i,1,created,updated FROM _sessions_records,n WHERE seq=1`)
	f.count(t, 10002)
	for _, job := range f.Cron().Jobs() {
		if strings.HasPrefix(job.Id(), extkit.CronPrefix+"sessions_") {
			s := strings.Fields(job.Expression())
			require(t, job.Expression() == "@hourly" || len(s) == 5 && strings.Join(s[1:], " ") == "* * * *" && !strings.ContainsAny(s[0], "*-,/"), "expected hourly cleanup")
			batches.Store(0)
			job.Run()
			f.count(t, 1)
			require(t, batches.Load() > 1, "cleanup did not split expired rows into batches")
			f.read(tok).want(t, 200)
			return
		}
	}
	t.Fatal("missing cleanup job")
}

func TestLimitReduction(t *testing.T) {
	f := start(t, managed(0))
	a, b, c := f.login(t, ""), f.login(t, ""), f.login(t, "")
	mobile := f.login(t, "mobile")
	limits(t, f, 2)
	f.refresh(a).want(t, 200)
	f.sign(email, "wrong").want(t, 400)
	f.count(t, 4)
	f.exec(t, "UPDATE %s SET created='2025-01-01 00:00:00.000Z'")
	next := f.login(t, "")
	f.read(a).want(t, 401)
	f.read(b).want(t, 401)
	for _, tok := range []string{c, next, mobile} {
		f.read(tok).want(t, 200)
	}
	f.count(t, 3)
}
