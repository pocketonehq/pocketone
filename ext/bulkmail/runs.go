package bulkmail

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// A campaign is what you write and schedule; a run is one send of it, with its own ledger, status and counters. A
// campaign that doesn't repeat has one run; a repeating one gets a run each time it repeats. The campaign record's
// status, status_reason, started_at, finished_at and counters sum up its runs ([syncCampaign]), so the records API
// and bulkmail/v1 show a campaign as before.

// runsOf is the campaign's runs, first first.
func (bm *BulkMail) runsOf(campaignId string) ([]*core.Record, error) {
	return runsIn(bm.app, campaignId)
}

func runsIn(app core.App, campaignId string) ([]*core.Record, error) {
	return app.FindRecordsByFilter(RunsId, "campaign = {:c}", "n", 0, 0, dbx.Params{"c": campaignId})
}

// activeRun is the run a campaign's actions act on: the one sending, else the one paused, else the one waiting for
// its time. nil when every run is done or canceled (or there's none).
func activeRun(runs []*core.Record) *core.Record {
	for _, status := range []string{StatusSending, StatusPaused, StatusScheduled} {
		for _, r := range runs {
			if r.GetString("status") == status {
				return r
			}
		}
	}
	return nil
}

// newRun creates the campaign's run number n, due at (zero: when started). It isn't scheduled or sending yet: its
// caller starts it.
func (bm *BulkMail) newRun(c *core.Record, n int, at types.DateTime) (*core.Record, error) {
	col, err := bm.app.FindCollectionByNameOrId(RunsId)
	if err != nil {
		return nil, err
	}
	run := core.NewRecord(col)
	run.Set("campaign", c.Id)
	run.Set("n", n)
	run.Set("status", StatusScheduled)
	run.Set("scheduled_at", at)
	err = bm.app.RunInTransaction(func(tx core.App) error {
		if err := tx.Save(run); err != nil {
			return err
		}
		return syncCampaign(tx, c.Id)
	})
	return run, err
}

// syncCampaign brings a campaign's summary up to date with its runs and saves it.
func syncCampaign(tx core.App, campaignId string) error {
	c, err := tx.FindRecordById(CampaignsId, campaignId)
	if err != nil {
		return err
	}
	if err := syncCampaignRecord(tx, c); err != nil {
		return err
	}
	return tx.Save(c)
}

// syncCampaignRecord sets c's summary from its runs (not saved): the active run's status and reason (else the last
// run's), when the first run started and the last finished, the runs' counters added up, and, while the active run
// waits for its time, that time as scheduled_at. A campaign with no runs is left as it is.
func syncCampaignRecord(tx core.App, c *core.Record) error {
	runs, err := runsIn(tx, c.Id)
	if err != nil || len(runs) == 0 {
		return err
	}
	shown := activeRun(runs)
	if shown == nil {
		shown = runs[len(runs)-1]
		c.Set("finished_at", shown.GetDateTime("finished_at"))
	} else {
		c.Set("finished_at", "")
		if shown.GetString("status") == StatusScheduled {
			c.Set("scheduled_at", shown.GetDateTime("scheduled_at"))
		}
	}
	c.Set("status", shown.GetString("status"))
	c.Set("status_reason", shown.GetString("status_reason"))
	c.Set("started_at", "")
	for _, r := range runs {
		if at := r.GetDateTime("started_at"); !at.IsZero() {
			c.Set("started_at", at)
			break
		}
	}
	for _, f := range []string{"queued", "sent", "skipped", "failed"} {
		n := 0
		for _, r := range runs {
			n += r.GetInt(f)
		}
		c.Set(f, n)
	}
	return nil
}

// moveScheduledRun follows an edit to a campaign's scheduled_at: a run waiting for its time (not yet started) goes
// out at the new time instead.
func (bm *BulkMail) moveScheduledRun(c *core.Record) error {
	runs, err := bm.runsOf(c.Id)
	if err != nil {
		return err
	}
	run := activeRun(runs)
	if run == nil || run.GetString("status") != StatusScheduled || !run.GetDateTime("started_at").IsZero() {
		return nil
	}
	at := c.GetDateTime("scheduled_at")
	if at.Equal(run.GetDateTime("scheduled_at")) {
		return nil
	}
	if at.IsZero() { // cleared: it goes out now
		at = types.NowDateTime()
	}
	return bm.updateRun(run, []string{StatusScheduled}, func(_ core.App, f *core.Record) error {
		f.Set("scheduled_at", at)
		return nil
	})
}
