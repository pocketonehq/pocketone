package bulkmail

import (
	"errors"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// repeatFields are a campaign's content, audience and settings: what the 0002_runs migration takes from the latest
// run of an old series (when each run was its own campaign).
var repeatFields = []string{
	"name", "subject", "html", "text", "from_name", "from_address", "audience", "vars", "rate_per_sec", "test_to",
	"repeat_days", "repeat_until", "transactional", "topic", "scheduled_at",
}

func validateRepeat(c *core.Record) error {
	if c.GetInt("repeat_days") < 0 {
		return errors.New("repeat every can't be negative")
	}
	if c.GetInt("repeat_days") == 0 && !c.GetDateTime("repeat_until").IsZero() {
		return errors.New("set how often it repeats, or clear repeat until")
	}
	return nil
}

// nextRunAt is when the run after run goes out: repeat_days after run's scheduled time (or after now, for a run
// sent right away), moved past now in whole steps. ok is false when c doesn't repeat or the next run would come
// after repeat_until.
func nextRunAt(c, run *core.Record, now time.Time) (at time.Time, ok bool) {
	days := c.GetInt("repeat_days")
	if days <= 0 {
		return time.Time{}, false
	}
	step := time.Duration(days) * 24 * time.Hour
	base := now
	if s := run.GetDateTime("scheduled_at"); !s.IsZero() {
		base = s.Time()
	}
	at = base.Add(step)
	for !at.After(now) { // a run that started late (paused, or the app was down) keeps the series' time of day
		at = at.Add(step)
	}
	if until := c.GetDateTime("repeat_until"); !until.IsZero() && at.After(until.Time()) {
		return time.Time{}, false
	}
	return at.UTC(), true
}

// scheduleNextRun schedules the run after run, which just started, for a repeating campaign: repeat_days later,
// with its own ledger (so its audience is resolved again when it starts and everyone who still matches gets it).
// Once per run: nothing happens when a later run exists. Canceling the campaign ends the series.
func (bm *BulkMail) scheduleNextRun(c, run *core.Record) error {
	var later int
	if err := bm.app.DB().Select("COUNT(*)").From(RunsCollection).
		Where(dbx.HashExp{"campaign": c.Id}).AndWhere(dbx.NewExp("n > {:n}", dbx.Params{"n": run.GetInt("n")})).
		Row(&later); err != nil {
		return err
	}
	if later > 0 {
		return nil
	}
	at, ok := nextRunAt(c, run, bm.cfg.Now().UTC())
	if !ok {
		return nil
	}
	dt, err := types.ParseDateTime(at)
	if err != nil {
		return err
	}
	_, err = bm.newRun(c, run.GetInt("n")+1, dt)
	return err
}
