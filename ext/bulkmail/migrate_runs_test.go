package bulkmail

import (
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Before runs, each run of a repeating campaign was its own campaign record, linked by repeat_next, and a ledger row
// named only its campaign. 0002_runs makes a series one campaign with a run per old record.
func TestMigrateRuns(t *testing.T) {
	app, _ := newApp(t, Config{})

	// the old shape: repeat_next on campaigns, the ledger unique per campaign and address
	campaigns, _ := app.FindCollectionByNameOrId(CampaignsId)
	campaigns.Fields.Add(&core.TextField{Id: "bmc_repeat_next", Name: "repeat_next", Max: 100})
	if err := app.Save(campaigns); err != nil {
		t.Fatal(err)
	}
	sendsCol, _ := app.FindCollectionByNameOrId(SendsId)
	sendsCol.RemoveIndex("idx_bulkmail_sends_run_email")
	sendsCol.AddIndex("idx_bulkmail_sends_campaign_email", true, "campaign, email", "")
	if err := app.Save(sendsCol); err != nil {
		t.Fatal(err)
	}
	week := 7 * 24 * time.Hour
	t0 := time.Date(2026, 12, 6, 16, 0, 0, 0, time.UTC)
	old := func(fields map[string]any) *core.Record {
		return newCampaign(t, app, fields)
	}
	third := old(map[string]any{"name": "Weekly", "subject": "Week 3, edited", "status": StatusScheduled, "scheduled_at": t0.Add(2 * week), "repeat_days": 7})
	second := old(map[string]any{"name": "Weekly", "status": StatusDone, "scheduled_at": t0.Add(week), "repeat_days": 7,
		"started_at": t0.Add(week), "finished_at": t0.Add(week + time.Minute), "sent": 2, "repeat_next": third.Id})
	first := old(map[string]any{"name": "Weekly", "status": StatusDone, "scheduled_at": t0, "repeat_days": 7,
		"started_at": t0, "finished_at": t0.Add(time.Minute), "sent": 2, "repeat_next": second.Id})
	once := old(map[string]any{"name": "Once", "status": StatusDone, "started_at": t0, "sent": 1})
	draft := old(map[string]any{"name": "Draft"})
	ledger := func(campaign, email string) {
		r := core.NewRecord(sendsCol)
		r.Set("campaign", campaign)
		r.Set("email", email)
		r.Set("status", SendSent)
		if err := app.Save(r); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []*core.Record{first, second} {
		ledger(c.Id, "a@y.test")
		ledger(c.Id, "b@y.test")
	}
	ledger(once.Id, "a@y.test")

	if err := app.RunInTransaction(migrateRuns); err != nil {
		t.Fatal(err)
	}

	if n, _ := app.CountRecords(CampaignsId); n != 3 {
		t.Fatalf("%d campaigns, want 3 (the series, the one-off, the draft)", n)
	}
	weekly, err := app.FindRecordById(CampaignsId, first.Id)
	if err != nil {
		t.Fatal(err)
	}
	if weekly.GetString("subject") != "Week 3, edited" || weekly.GetString("status") != StatusScheduled ||
		weekly.GetInt("sent") != 4 || !weekly.GetDateTime("scheduled_at").Time().Equal(t0.Add(2*week)) {
		t.Fatalf("series: %q %s sent %d at %s", weekly.GetString("subject"), weekly.GetString("status"),
			weekly.GetInt("sent"), weekly.GetDateTime("scheduled_at"))
	}
	runs, _ := runsIn(app, weekly.Id)
	if len(runs) != 3 || runs[0].Id != first.Id || runs[1].Id != second.Id || runs[2].Id != third.Id ||
		runs[0].GetString("status") != StatusDone || runs[2].GetString("status") != StatusScheduled || runs[1].GetInt("sent") != 2 {
		t.Fatalf("series runs: %v", runs)
	}
	var n int
	_ = app.DB().Select("COUNT(*)").From(SendsCollection).AndWhere(dbxRun(second.Id)).Row(&n)
	if n != 2 {
		t.Fatalf("second run's ledger: %d rows, want 2", n)
	}
	if runs, _ := runsIn(app, once.Id); len(runs) != 1 || runs[0].GetInt("sent") != 1 {
		t.Fatalf("one-off: %d runs", len(runs))
	}
	if runs, _ := runsIn(app, draft.Id); len(runs) != 0 {
		t.Fatalf("draft: %d runs, want none", len(runs))
	}
	campaigns, _ = app.FindCollectionByNameOrId(CampaignsId)
	sendsCol, _ = app.FindCollectionByNameOrId(SendsId)
	if campaigns.Fields.GetByName("repeat_next") != nil || sendsCol.GetIndex("idx_bulkmail_sends_run_email") == "" ||
		sendsCol.GetIndex("idx_bulkmail_sends_campaign_email") != "" {
		t.Fatal("schema not migrated")
	}
}

func dbxRun(id string) dbx.Expression { return dbx.HashExp{"run": id} }
