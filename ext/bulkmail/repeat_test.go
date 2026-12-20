package bulkmail

import (
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func TestRepeatingCampaign(t *testing.T) {
	start := time.Date(2026, 12, 8, 16, 0, 0, 0, time.UTC)
	clock := start.Add(-time.Hour)
	app, bm := newApp(t, Config{Rate: 1000, Now: func() time.Time { return clock }})
	users := verifiedUsers(t, app)
	c := newCampaign(t, app, map[string]any{
		"scheduled_at": start, "repeat_days": 7, "repeat_until": start.Add(15 * 24 * time.Hour),
	})
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}

	// three runs a week apart, all of one campaign; none after repeat_until
	for i := range 3 {
		clock = start.Add(time.Duration(i)*7*24*time.Hour + time.Minute)
		drain(t, bm)
		runs, err := bm.runsOf(c.Id)
		if err != nil {
			t.Fatal(err)
		}
		run := runs[i]
		if run.GetInt("n") != i+1 || run.GetString("status") != StatusDone || run.GetInt("sent") != len(users) {
			t.Fatalf("run %d: #%d %s, sent %d of %d", i, run.GetInt("n"), run.GetString("status"), run.GetInt("sent"), len(users))
		}
		if i == 2 {
			if len(runs) != 3 {
				t.Fatalf("%d runs after the last, want 3 (none after repeat_until)", len(runs))
			}
			break
		}
		next := runs[i+1]
		if want := start.Add(time.Duration(i+1) * 7 * 24 * time.Hour); len(runs) != i+2 || next.GetString("status") != StatusScheduled ||
			!next.GetDateTime("scheduled_at").Time().Equal(want) || next.GetInt("sent") != 0 {
			t.Fatalf("run %d: next run is %s at %s, want scheduled at %s", i, next.GetString("status"), next.GetDateTime("scheduled_at"), want)
		}
		// the campaign shows the run that's waiting, and the totals so far
		c, _ = bm.campaign(c.Id)
		if c.GetString("status") != StatusScheduled || !c.GetDateTime("scheduled_at").Time().Equal(next.GetDateTime("scheduled_at").Time()) ||
			c.GetInt("sent") != (i+1)*len(users) {
			t.Fatalf("campaign after run %d: %s at %s, sent %d", i, c.GetString("status"), c.GetDateTime("scheduled_at"), c.GetInt("sent"))
		}
	}
	if got := app.TestMailer.TotalSend(); got != 3*len(users) {
		t.Fatalf("sent %d messages, want %d (three runs)", got, 3*len(users))
	}
	c, _ = bm.campaign(c.Id)
	if c.GetString("status") != StatusDone || c.GetInt("sent") != 3*len(users) {
		t.Fatalf("campaign: %s, sent %d", c.GetString("status"), c.GetInt("sent"))
	}
	if n, _ := app.CountRecords(CampaignsId); n != 1 {
		t.Fatalf("%d campaigns, want 1", n)
	}

	// starting it again sends the last run to new matches; it doesn't fork the series
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	if n, _ := app.CountRecords(RunsId); n != 3 {
		t.Fatalf("%d runs after a restart, want 3", n)
	}
}

func TestCancelEndsTheSeries(t *testing.T) {
	start := time.Date(2026, 12, 8, 16, 0, 0, 0, time.UTC)
	clock := start.Add(time.Minute)
	app, bm := newApp(t, Config{Rate: 1000, Now: func() time.Time { return clock }})
	c := newCampaign(t, app, map[string]any{"scheduled_at": start, "repeat_days": 7})
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	drain(t, bm) // run 1 done, run 2 scheduled
	c, err := bm.Cancel(c.Id)
	if err != nil {
		t.Fatal(err)
	}
	runs, _ := bm.runsOf(c.Id)
	if c.GetString("status") != StatusCanceled || len(runs) != 2 || runs[0].GetString("status") != StatusDone ||
		runs[1].GetString("status") != StatusCanceled {
		t.Fatalf("after cancel: campaign %s, %d runs", c.GetString("status"), len(runs))
	}
	clock = start.Add(8 * 24 * time.Hour)
	drain(t, bm)
	if runs, _ := bm.runsOf(c.Id); len(runs) != 2 {
		t.Fatalf("%d runs after the canceled one's time, want 2", len(runs))
	}
}

func TestMovingTheScheduleMovesTheWaitingRun(t *testing.T) {
	start := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	app, bm := newApp(t, Config{Rate: 1000})
	c := newCampaign(t, app, map[string]any{"scheduled_at": start})
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	c, _ = bm.campaign(c.Id)
	later := start.Add(24 * time.Hour)
	c.Set("scheduled_at", later)
	if err := app.Save(c); err != nil {
		t.Fatal(err)
	}
	runs, _ := bm.runsOf(c.Id)
	if len(runs) != 1 || !runs[0].GetDateTime("scheduled_at").Time().Equal(later) {
		t.Fatalf("run at %s, want %s", runs[0].GetDateTime("scheduled_at"), later)
	}
}

func TestRepeatAfterALateStartKeepsTheTimeOfDay(t *testing.T) {
	sched := time.Date(2026, 12, 8, 16, 0, 0, 0, time.UTC)
	clock := sched.Add(9 * 24 * time.Hour) // started nine days late
	app, bm := newApp(t, Config{Rate: 1000, Now: func() time.Time { return clock }})
	c := newCampaign(t, app, map[string]any{"scheduled_at": sched, "repeat_days": 7})
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	runs, err := bm.runsOf(c.Id)
	if err != nil || len(runs) != 2 {
		t.Fatalf("%d runs: %v", len(runs), err)
	}
	if want := sched.Add(14 * 24 * time.Hour); !runs[1].GetDateTime("scheduled_at").Time().Equal(want) {
		t.Fatalf("next run at %s, want %s", runs[1].GetDateTime("scheduled_at"), want)
	}
}

func TestRepeatValidation(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	c := newCampaign(t, app, map[string]any{"repeat_until": time.Now().Add(time.Hour)})
	if _, err := bm.Start(c.Id); err == nil {
		t.Fatal("repeat_until without repeat_days was accepted")
	}
}

func TestEnsureSchemaAddsNewFields(t *testing.T) {
	app, _ := newApp(t, Config{})
	col, err := app.FindCollectionByNameOrId(CampaignsId)
	if err != nil {
		t.Fatal(err)
	}
	col.Fields.RemoveById("bmc_repeat_days") // a collection made by an older version
	if err := app.Save(col); err != nil {
		t.Fatal(err)
	}
	if err := EnsureSchema(app); err != nil {
		t.Fatal(err)
	}
	col, _ = app.FindCollectionByNameOrId(CampaignsId)
	if f := col.Fields.GetById("bmc_repeat_days"); f == nil || f.Type() != core.FieldTypeNumber {
		t.Fatal("repeat_days wasn't added back")
	}
}

func TestDeleteCampaign(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	c := newCampaign(t, app, nil)
	run := newTestRun(t, app, c, StatusSending)
	if err := app.Delete(c); err == nil || !strings.Contains(err.Error(), "pause or cancel it first") {
		t.Fatalf("deleting a sending campaign: %v, want refused", err)
	}
	if err := bm.updateRun(run, nil, func(_ core.App, r *core.Record) error {
		r.Set("status", StatusDone)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	sends, err := app.FindCollectionByNameOrId(SendsCollection)
	if err != nil {
		t.Fatal(err)
	}
	send := core.NewRecord(sends)
	send.Set("campaign", c.Id)
	send.Set("run", run.Id)
	send.Set("email", "a@example.com")
	send.Set("status", "sent")
	if err := app.Save(send); err != nil {
		t.Fatal(err)
	}
	if err := app.Delete(c); err != nil {
		t.Fatalf("deleting a finished campaign: %v", err)
	}
	for _, table := range []string{RunsCollection, SendsCollection} {
		var n int
		if err := app.DB().Select("COUNT(*)").From(table).Where(dbx.HashExp{"campaign": c.Id}).Row(&n); err != nil || n != 0 {
			t.Fatalf("%s left: %d (%v)", table, n, err)
		}
	}
}
