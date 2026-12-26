package bulkmail

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"net/textproto"
	"slices"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/mailer"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"pocketone.dev/ext/extkit"
)

const (
	maxAttempts      = 3
	brakeMinSends    = 100
	brakeFailureRate = 0.05
	idleTick         = 15 * time.Second
	// idleWait is how long a sender with nothing to send sleeps; starting, resuming or editing a campaign wakes it
	// sooner. When instances run as isolates (Pocker), each running one has a sender, so idle ones must cost next
	// to nothing.
	idleWait = 5 * time.Minute
)

// Start runs a campaign: its first run (or a scheduled one) queues the audience and starts sending, or waits for
// the campaign's scheduled_at. Starting a campaign whose last run is done starts that run again, which queues only
// addresses that aren't in its ledger yet ("send to new matches").
func (bm *BulkMail) Start(id string) (*core.Record, error) {
	return bm.StartLimit(id, 0)
}

// StartLimit is [BulkMail.Start] that queues at most limit new recipients (0 = everyone), for sending a run in
// steps: each call adds the next limit addresses that aren't in its ledger yet.
func (bm *BulkMail) StartLimit(id string, limit int) (*core.Record, error) {
	c, err := bm.campaign(id)
	if err != nil {
		return nil, err
	}
	if bm.cfg.Daily == NoBulkMail {
		return nil, errNotAllowed
	}
	runs, err := bm.runsOf(c.Id)
	if err != nil {
		return nil, err
	}
	run := activeRun(runs)
	switch {
	case run != nil && run.GetString("status") == StatusSending:
		return c, nil
	case run == nil && c.GetString("status") == StatusCanceled:
		return nil, errors.New("this campaign was canceled; duplicate it to send again")
	case run == nil && len(runs) > 0:
		run = runs[len(runs)-1] // the last run is done: send it to new matches
	}
	if err := bm.validateCampaign(c); err != nil {
		return nil, err
	}
	if run == nil {
		if run, err = bm.newRun(c, 1, c.GetDateTime("scheduled_at")); err != nil {
			return nil, err
		}
	} else if run.GetDateTime("started_at").IsZero() {
		run.Set("scheduled_at", c.GetDateTime("scheduled_at")) // a run that hasn't started goes out when the campaign says
	}
	return bm.startRun(c, run, limit)
}

// startRun starts run now, or schedules it when its time is still ahead.
func (bm *BulkMail) startRun(c, run *core.Record, limit int) (*core.Record, error) {
	now := bm.cfg.Now().UTC()
	if at := run.GetDateTime("scheduled_at"); !at.IsZero() && at.Time().After(now) && run.GetDateTime("started_at").IsZero() {
		err := bm.updateRun(run, nil, func(_ core.App, f *core.Record) error {
			f.Set("status", StatusScheduled)
			f.Set("status_reason", "")
			f.Set("scheduled_at", at)
			return nil
		})
		if err != nil {
			return nil, err
		}
		bm.poke()
		return bm.campaign(c.Id)
	}
	if err := bm.queueAndSend(c, run, limit); err != nil {
		return nil, err
	}
	return bm.campaign(c.Id)
}

func (bm *BulkMail) queueAndSend(c, run *core.Record, limit int) error {
	if err := bm.checkSend(c); err != nil {
		return err
	}
	from := run.GetString("status")
	bm.forgetVars(c.Id)
	if _, err := bm.resolveVars(c); err != nil {
		return err
	}
	if err := bm.queue(c, run, limit); err != nil {
		return err
	}
	// before the run turns sending: from then on the sender may finish it and save its own copy
	reason := ""
	if err := bm.scheduleNextRun(c, run); err != nil {
		// the ledger is queued, so this run still goes out; say so on it rather than fail the start
		bm.app.Logger().Error("bulkmail: schedule the next run", "campaign", c.Id, "error", err)
		reason = "Couldn't schedule the next run: " + err.Error()
	}
	// only if nobody paused or canceled it while the audience was being queued
	err := bm.updateRun(run, []string{from}, func(tx core.App, f *core.Record) error {
		f.Set("status", StatusSending)
		f.Set("status_reason", reason)
		if f.GetDateTime("started_at").IsZero() {
			f.Set("started_at", bm.cfg.Now().UTC())
		}
		f.Set("finished_at", "")
		return setCounters(tx, f)
	})
	if err != nil {
		if errors.Is(err, errStatusChanged) {
			_ = bm.refreshCounters(run) // count the rows just queued
		}
		return err
	}
	bm.poke()
	return nil
}

// Pause stops the run that's sending (or waiting for its time) until Resume.
func (bm *BulkMail) Pause(id string) (*core.Record, error) {
	c, run, err := bm.campaignRun(id)
	if err != nil {
		return nil, err
	}
	if run != nil {
		switch run.GetString("status") {
		case StatusSending, StatusScheduled:
			if err := bm.setStatus(run, StatusPaused, "Paused by a superuser.", StatusSending, StatusScheduled); err != nil {
				return nil, err
			}
			return bm.campaign(c.Id)
		}
	}
	return nil, fmt.Errorf("can't pause a %s campaign", c.GetString("status"))
}

// Resume continues a paused run.
func (bm *BulkMail) Resume(id string) (*core.Record, error) {
	c, run, err := bm.campaignRun(id)
	if err != nil {
		return nil, err
	}
	if run == nil || run.GetString("status") != StatusPaused {
		return nil, fmt.Errorf("can't resume a %s campaign", c.GetString("status"))
	}
	if bm.cfg.Daily == NoBulkMail {
		return nil, errNotAllowed
	}
	if run.GetDateTime("started_at").IsZero() { // paused while scheduled
		if err := bm.validateCampaign(c); err != nil {
			return nil, err
		}
		return bm.startRun(c, run, 0)
	}
	if err := bm.checkSend(c); err != nil {
		return nil, err
	}
	if err := bm.setStatus(run, StatusSending, "", StatusPaused); err != nil {
		return nil, err
	}
	bm.poke()
	return bm.campaign(c.Id)
}

// Cancel ends a campaign: its unfinished runs stop for good (queued recipients are marked skipped) and no more
// runs are scheduled.
func (bm *BulkMail) Cancel(id string) (*core.Record, error) {
	c, err := bm.campaign(id)
	if err != nil {
		return nil, err
	}
	runs, err := bm.runsOf(c.Id)
	if err != nil {
		return nil, err
	}
	canceled := 0
	for _, run := range runs {
		if s := run.GetString("status"); s == StatusDone || s == StatusCanceled {
			continue
		}
		// one transaction: the sender sees the run either still sending with its queue, or canceled without it
		err := bm.updateRun(run, nil, func(tx core.App, f *core.Record) error {
			if s := f.GetString("status"); s == StatusDone || s == StatusCanceled {
				return errStatusChanged
			}
			_, err := tx.DB().Update(SendsCollection,
				dbx.Params{"status": SendSkipped, "reason": "campaign canceled", "updated": types.NowDateTime().String()},
				dbx.HashExp{"run": f.Id, "status": SendQueued}).Execute()
			if err != nil {
				return err
			}
			f.Set("finished_at", bm.cfg.Now().UTC())
			f.Set("status", StatusCanceled)
			f.Set("status_reason", "Canceled by a superuser.")
			return setCounters(tx, f)
		})
		if errors.Is(err, errStatusChanged) {
			continue
		}
		if err != nil {
			return nil, err
		}
		canceled++
	}
	if canceled == 0 {
		return nil, fmt.Errorf("can't cancel a %s campaign", c.GetString("status"))
	}
	return bm.campaign(c.Id)
}

// Preview renders the campaign for one audience member (the first match, or the given address if it matches).
func (bm *BulkMail) Preview(id string, email string) (*mailer.Message, error) {
	c, err := bm.campaign(id)
	if err != nil {
		return nil, err
	}
	if c.GetString("status") != StatusSending { // a run keeps the vars it started with
		bm.forgetVars(c.Id)
	}
	r, err := bm.pickRecipient(c, email)
	if err != nil {
		return nil, err
	}
	return bm.buildMessage(c, r)
}

// Test sends the campaign, rendered for one audience member, to to (default: the campaign's test_to). It writes
// no ledger rows and ignores suppressions, limits and status.
func (bm *BulkMail) Test(id string, to string) error {
	return bm.testCampaign(id, to, "")
}

// testCampaign is [BulkMail.Test] with a last fallback address: the caller's own email, for a test sent from the
// dashboard or the API without an address and with no test_to on the campaign.
func (bm *BulkMail) testCampaign(id, to, fallback string) error {
	c, err := bm.campaign(id)
	if err != nil {
		return err
	}
	if to == "" {
		to = c.GetString("test_to")
	}
	if to == "" {
		to = fallback
	}
	var addrs []mail.Address
	for _, a := range strings.Split(to, ",") {
		if e := NormalizeEmail(a); e != "" {
			addrs = append(addrs, mail.Address{Address: e})
		}
	}
	if len(addrs) == 0 {
		return errors.New("set a test address (test_to)")
	}
	if err := bm.checkMarketing(c); err != nil {
		return err
	}
	bm.forgetVars(c.Id)
	r, err := bm.pickRecipient(c, "")
	if err != nil {
		return err
	}
	msg, err := bm.buildMessage(c, r)
	if err != nil {
		return err
	}
	msg.To = addrs
	msg.Subject = "[TEST] " + msg.Subject
	return bm.mailClient().Send(msg)
}

func (bm *BulkMail) pickRecipient(c *core.Record, email string) (Recipient, error) {
	a, err := ParseAudience(c.Get("audience"))
	if err != nil {
		return Recipient{}, err
	}
	email = NormalizeEmail(email)
	var found *Recipient
	errFound := errors.New("found")
	err = bm.EachRecipient(a, func(r Recipient) error {
		e := NormalizeEmail(r.Email)
		if e == "" || (email != "" && e != email) {
			return nil
		}
		r.Email = e
		found = &r
		return errFound
	})
	if err != nil && !errors.Is(err, errFound) {
		return Recipient{}, err
	}
	if found == nil {
		if email != "" {
			return Recipient{Email: email, Data: map[string]any{"email": email}}, nil
		}
		return Recipient{}, errors.New("the audience matches nobody")
	}
	return *found, nil
}

func (bm *BulkMail) validateCampaign(c *core.Record) error {
	if strings.TrimSpace(c.GetString("subject")) == "" {
		return errors.New("the campaign needs a subject")
	}
	if strings.TrimSpace(c.GetString("html")) == "" && strings.TrimSpace(c.GetString("text")) == "" {
		return errors.New("the campaign needs a body")
	}
	if _, err := ParseAudience(c.Get("audience")); err != nil {
		return err
	}
	if err := validateRepeat(c); err != nil {
		return err
	}
	for _, f := range []string{"subject", "html", "text"} {
		if _, err := parseTemplate(c.GetString(f)); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
	}
	if from, _ := bm.from(c); from.Address == "" {
		return errors.New("set a sender address in Settings → Mail → Sender and server")
	}
	return bm.checkSend(c)
}

// errNoPostal: bulk mail that isn't transactional must show a postal address (CAN-SPAM and the Gmail/Yahoo bulk
// sender rules), so nothing sends without one.
var errNoPostal = errors.New("set a postal address in Settings → Mail → Bulk mail first: every campaign that isn't transactional shows it")

// errNoTopic: an unsubscribe link removes the reader from its campaign's topic only. Without a topic it would have
// to remove them from everything, so nothing that isn't transactional sends without one.
var errNoTopic = errors.New("choose a topic, or mark it transactional: its unsubscribe link removes the reader from that topic only")

// checkMarketing refuses a campaign or mail template that isn't transactional while it has no topic or the postal
// address is empty.
func (bm *BulkMail) checkMarketing(c *core.Record) error {
	if c.GetBool("transactional") {
		return nil
	}
	if bm.topicFor(c) == nil {
		return errNoTopic
	}
	return bm.postalGate()
}

// postalGate is the postal address check alone.
func (bm *BulkMail) postalGate() error {
	s, err := bm.Settings()
	if err != nil {
		return err
	}
	if strings.TrimSpace(s.PostalAddress) == "" {
		return errNoPostal
	}
	return nil
}

// checkSend is what a campaign needs before it sends (not for a test send): the postal address, and bounce reporting.
func (bm *BulkMail) checkSend(c *core.Record) error {
	if err := bm.checkMarketing(c); err != nil {
		return err
	}
	return bm.checkReporting(c)
}

// marketingGate is checkSend for mail that isn't transactional.
func (bm *BulkMail) marketingGate() error {
	if err := bm.postalGate(); err != nil {
		return err
	}
	return bm.reportingGate()
}

// ledger is every address in run's ledger, whatever became of it.
func (bm *BulkMail) ledger(run *core.Record) (map[string]bool, error) {
	var emails []string
	if err := bm.app.DB().Select("email").From(SendsCollection).
		Where(dbx.HashExp{"run": run.Id}).Column(&emails); err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(emails))
	for _, e := range emails {
		seen[e] = true
	}
	return seen, nil
}

// queue resolves the audience into run's ledger rows. Existing rows (any status) are left alone.
func (bm *BulkMail) queue(c, run *core.Record, limit int) error {
	a, err := ParseAudience(c.Get("audience"))
	if err != nil {
		return err
	}
	skip, err := bm.skipCheck(c.GetBool("transactional"), campaignTopic(c))
	if err != nil {
		return err
	}
	seen, err := bm.ledger(run)
	if err != nil {
		return err
	}

	sends, err := bm.app.FindCollectionByNameOrId(SendsId)
	if err != nil {
		return err
	}
	queued := 0
	errLimit := errors.New("limit")

	var batch []*core.Record
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		err := bm.app.RunInTransaction(func(tx core.App) error {
			for _, r := range batch {
				if err := tx.SaveNoValidate(r); err != nil {
					return err
				}
			}
			return nil
		})
		batch = batch[:0]
		return err
	}

	err = bm.EachRecipient(a, func(r Recipient) error {
		e := NormalizeEmail(r.Email)
		if e == "" || seen[e] {
			return nil
		}
		seen[e] = true
		rec := core.NewRecord(sends)
		rec.Set("campaign", c.Id)
		rec.Set("run", run.Id)
		rec.Set("email", e)
		rec.Set("record_ref", r.RecordRef)
		if a.SQL != "" {
			// an SQL row can't be looked up again at send time, so the send keeps it
			data := make(map[string]any, len(r.Data))
			for k, v := range r.Data {
				if k != "email" {
					data[k] = v
				}
			}
			rec.Set("data", data)
		}
		rec.Set("status", SendQueued)
		if why := skip(e); why != "" {
			rec.Set("status", SendSkipped)
			rec.Set("reason", why)
		} else {
			queued++
		}
		batch = append(batch, rec)
		if limit > 0 && queued >= limit {
			if err := flush(); err != nil {
				return err
			}
			return errLimit
		}
		if len(batch) >= 200 {
			return flush()
		}
		return nil
	})
	if err != nil && !errors.Is(err, errLimit) {
		return err
	}
	return flush()
}

// errStatusChanged is updateRun's answer when someone else changed the run's status first.
var errStatusChanged = errors.New("the campaign's status changed")

// updateRun changes a run without overwriting what others saved since run was loaded: in one transaction it
// reloads the record, applies set to the fresh copy and saves that, brings its campaign's summary up to date, then
// loads the saved fields into run. With only, it changes nothing unless the run's status is still one of them, and
// returns errStatusChanged (run then holds the current fields). Every write to a run goes through here: the sender
// holds a record for the length of a send, and saving that copy whole would undo a Pause or Cancel made meanwhile.
func (bm *BulkMail) updateRun(run *core.Record, only []string, set func(tx core.App, fresh *core.Record) error) error {
	var fresh *core.Record
	err := bm.app.RunInTransaction(func(tx core.App) error {
		var err error
		fresh, err = tx.FindRecordById(RunsId, run.Id)
		if err != nil {
			return err
		}
		if len(only) > 0 && !slices.Contains(only, fresh.GetString("status")) {
			return errStatusChanged
		}
		if err := set(tx, fresh); err != nil {
			return err
		}
		if err := tx.Save(fresh); err != nil {
			return err
		}
		return syncCampaign(tx, fresh.GetString("campaign"))
	})
	if fresh != nil && (err == nil || errors.Is(err, errStatusChanged)) {
		run.Load(fresh.FieldsData())
	}
	return err
}

// setCounters recounts the run f's ledger into its counters (not saved).
func setCounters(tx core.App, f *core.Record) error {
	var rows []struct {
		Status string `db:"status"`
		N      int    `db:"n"`
	}
	err := tx.DB().Select("status", "COUNT(*) AS n").From(SendsCollection).
		Where(dbx.HashExp{"run": f.Id}).GroupBy("status").All(&rows)
	if err != nil {
		return err
	}
	counts := map[string]int{}
	for _, r := range rows {
		counts[r.Status] = r.N
	}
	f.Set("queued", counts[SendQueued])
	f.Set("sent", counts[SendSent])
	f.Set("skipped", counts[SendSkipped])
	f.Set("failed", counts[SendFailed])
	return nil
}

// refreshCounters recounts the run's ledger into its counters, whatever its status.
func (bm *BulkMail) refreshCounters(run *core.Record) error {
	return bm.updateRun(run, nil, setCounters)
}

// setStatus sets a run's status and reason (and finished_at for done). With only, it does so only while the
// status is still one of them (else errStatusChanged).
func (bm *BulkMail) setStatus(run *core.Record, status, reason string, only ...string) error {
	return bm.updateRun(run, only, func(_ core.App, f *core.Record) error {
		f.Set("status", status)
		f.Set("status_reason", reason)
		if status == StatusDone {
			f.Set("finished_at", bm.cfg.Now().UTC())
		}
		return nil
	})
}

func (bm *BulkMail) campaign(id string) (*core.Record, error) {
	c, err := bm.app.FindRecordById(CampaignsId, id)
	if err != nil {
		return nil, fmt.Errorf("campaign %q not found", id)
	}
	return c, nil
}

// campaignRun is the campaign and its active run (nil when none: see [activeRun]).
func (bm *BulkMail) campaignRun(id string) (*core.Record, *core.Record, error) {
	c, err := bm.campaign(id)
	if err != nil {
		return nil, nil, err
	}
	runs, err := bm.runsOf(c.Id)
	if err != nil {
		return nil, nil, err
	}
	return c, activeRun(runs), nil
}

// campaignOf is the campaign an unsubscribe link or a feedback report names: by its id, or (for mail sent before
// runs) by the id of the campaign record that is now one of its runs.
func (bm *BulkMail) campaignOf(id string) (*core.Record, error) {
	if c, err := bm.app.FindRecordById(CampaignsId, id); err == nil {
		return c, nil
	}
	run, err := bm.app.FindRecordById(RunsId, id)
	if err != nil {
		return nil, fmt.Errorf("campaign %q not found", id)
	}
	return bm.campaign(run.GetString("campaign"))
}

// from is the campaign's sender, else the app's (Settings → Mail → Sender and server).
func (bm *BulkMail) from(c *core.Record) (mail.Address, error) {
	addr := mail.Address{Name: c.GetString("from_name"), Address: c.GetString("from_address")}
	if addr.Address == "" {
		addr.Address = bm.app.Settings().Meta.SenderAddress
		if addr.Name == "" {
			addr.Name = bm.app.Settings().Meta.SenderName
		}
	}
	return addr, nil
}

// mailSource is what a message is rendered from: a campaign or a mail template.
type mailSource struct {
	kind          string // "campaign" or "template": the {{campaign.*}} or {{template.*}} placeholder
	id, name      string
	header        string // the header that names it in the message, for feedback
	subject, html string
	text          string
	from          mail.Address
	transactional bool
	topic         *core.Record // nil: none (or transactional)
	vars          map[string]any
}

// campaignSource is a campaign as a mailSource.
func (bm *BulkMail) campaignSource(c *core.Record) (mailSource, error) {
	vars, err := bm.resolveVars(c)
	if err != nil {
		return mailSource{}, err
	}
	from, err := bm.from(c)
	if err != nil {
		return mailSource{}, err
	}
	src := mailSource{kind: "campaign", id: c.Id, name: c.GetString("name"), header: campaignHeader,
		subject: c.GetString("subject"), html: c.GetString("html"), text: c.GetString("text"), from: from,
		transactional: c.GetBool("transactional"), vars: vars}
	if !src.transactional {
		src.topic = bm.topicFor(c)
	}
	return src, nil
}

// buildMessage renders one recipient's campaign message.
func (bm *BulkMail) buildMessage(c *core.Record, r Recipient) (*mailer.Message, error) {
	src, err := bm.campaignSource(c)
	if err != nil {
		return nil, err
	}
	return bm.renderMessage(src, r)
}

// renderMessage renders one recipient's message with the footer and List-Unsubscribe headers. A transactional
// source gets neither, and its unsubscribe_url is empty: an account notice isn't something to opt out of.
func (bm *BulkMail) renderMessage(src mailSource, r Recipient) (*mailer.Message, error) {
	s, err := bm.Settings()
	if err != nil {
		return nil, err
	}
	from := src.from

	unsub, manage, topicName := "", "", ""
	if !src.transactional {
		unsub = bm.UnsubscribeURL(r.Email, src.id)
		manage = bm.SettingsURL(r.Email)
		if src.topic != nil {
			topicName = src.topic.GetString("name")
		}
	}
	data := map[string]any{}
	for k, v := range src.vars {
		data[k] = v
	}
	record := r.Data
	if record == nil {
		record = map[string]any{}
	}
	data["record"] = record
	data["email"] = r.Email
	data["unsubscribe_url"] = unsub
	data["settings_url"] = manage
	data["topic"] = topicName
	data[src.kind] = map[string]any{"id": src.id, "name": src.name}

	subject, err := renderTemplate(src.subject, data, false)
	if err != nil {
		return nil, fmt.Errorf("subject: %w", err)
	}
	htmlBody, err := renderTemplate(src.html, data, true)
	if err != nil {
		return nil, fmt.Errorf("html: %w", err)
	}
	text, err := renderTemplate(src.text, data, false)
	if err != nil {
		return nil, fmt.Errorf("text: %w", err)
	}
	if strings.TrimSpace(text) == "" {
		text = htmlToText(htmlBody)
	}
	headers := map[string]string{src.header: src.id}
	if !src.transactional {
		data["app_name"] = bm.app.Settings().Meta.AppName
		footHTML, footText, err := renderFooter(bm.footer(s), data, s.PostalAddress)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(htmlBody) != "" {
			htmlBody += footHTML
		}
		text += footText
		if src.topic != nil {
			headers["List-Id"] = bm.listID(src.topic)
		}
		// the footer's Unsubscribe link: mail apps show their own Unsubscribe button and POST to it (RFC 8058)
		headers["List-Unsubscribe"] = "<" + unsub + ">"
		headers["List-Unsubscribe-Post"] = "List-Unsubscribe=One-Click"
	}
	domain := "localhost"
	if i := strings.LastIndex(from.Address, "@"); i >= 0 {
		domain = from.Address[i+1:]
	}
	headers["Message-ID"] = "<bm." + security.PseudorandomString(20) + "@" + domain + ">"

	return &mailer.Message{
		From:    from,
		To:      []mail.Address{{Address: r.Email}},
		Subject: strings.TrimSpace(strings.ReplaceAll(subject, "\n", " ")),
		HTML:    htmlBody,
		Text:    text,
		Headers: headers,
	}, nil
}

// --- the sender -------------------------------------------------------------------------------------------------

// StartSender runs the background sender (idempotent). [Register] calls it on serve.
func (bm *BulkMail) StartSender() {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	if bm.stop != nil {
		return
	}
	bm.stop = make(chan struct{})
	bm.stopped = make(chan struct{})
	stop, stopped := bm.stop, bm.stopped
	extkit.Go(bm.app, "bulkmail sender", func(ctx context.Context) { bm.loop(ctx, stop, stopped) })
}

// StopSender ends the background sender and waits for the message in flight.
func (bm *BulkMail) StopSender() {
	bm.mu.Lock()
	stop, stopped := bm.stop, bm.stopped
	bm.stop, bm.stopped = nil, nil
	bm.mu.Unlock()
	if stop != nil {
		close(stop)
		<-stopped
	}
}

func (bm *BulkMail) poke() {
	select {
	case bm.wake <- struct{}{}:
	default:
	}
}

func (bm *BulkMail) loop(ctx context.Context, stop, stopped chan struct{}) {
	defer close(stopped)
	for {
		if ctx.Err() != nil {
			return // the app is stopping: its databases close once this returns
		}
		wait, err := bm.Step()
		if err != nil {
			bm.app.Logger().Error("bulkmail: sender", "error", err)
			wait = idleTick
		}
		t := time.NewTimer(wait)
		select {
		case <-stop:
			t.Stop()
			return
		case <-ctx.Done():
			t.Stop()
			return
		case <-bm.wake:
			t.Stop()
		case <-t.C:
		}
	}
}

// Step does one unit of sender work (send one mail template message, start a due scheduled campaign, or send one
// campaign message) and returns how long to wait before the next. Mail template sends go first: a welcome shouldn't
// wait behind a 5,000-person campaign. Exported so hosts and tests can drive the sender without the goroutine.
func (bm *BulkMail) Step() (time.Duration, error) {
	now := bm.cfg.Now().UTC()

	if bm.cfg.Daily != NoBulkMail {
		send, err := bm.nextTemplateSend(now)
		if err != nil {
			return 0, err
		}
		if send != nil {
			sentToday, err := bm.sentToday()
			if err != nil {
				return 0, err
			}
			if sentToday >= bm.cfg.Daily {
				tomorrow := now.Truncate(24 * time.Hour).Add(24 * time.Hour)
				return min(tomorrow.Sub(now), idleTick*4), nil
			}
			bm.sendTemplateOne(send)
			return time.Duration(float64(time.Second) / bm.cfg.Rate), nil
		}
	}

	// due scheduled runs start now
	// (a run without a time is being started by Start right now)
	due, err := bm.app.FindRecordsByFilter(RunsId, "status = 'scheduled' && scheduled_at != '' && scheduled_at <= {:now}",
		"scheduled_at", 1, 0, dbx.Params{"now": now.Format(types.DefaultDateLayout)})
	if err != nil {
		return 0, err
	}
	if len(due) > 0 {
		run := due[0]
		c, err := bm.campaign(run.GetString("campaign"))
		if err != nil {
			return 0, err
		}
		if err := bm.queueAndSend(c, run, 0); err != nil && !errors.Is(err, errStatusChanged) {
			_ = bm.setStatus(run, StatusPaused, "Couldn't start: "+err.Error(), StatusScheduled)
		}
		return 0, nil
	}
	// a campaign saved as scheduled through the records API, never started: its first run starts now
	var unstarted []string
	err = bm.app.DB().Select("id").From(CampaignsCollection).
		Where(dbx.NewExp("status = 'scheduled' AND scheduled_at != '' AND scheduled_at <= {:now}", dbx.Params{"now": now.Format(types.DefaultDateLayout)})).
		AndWhere(dbx.NewExp("NOT EXISTS (SELECT 1 FROM " + RunsCollection + " r WHERE r.campaign = " + CampaignsCollection + ".id AND r.status IN ('scheduled', 'sending', 'paused'))")).
		Limit(1).Column(&unstarted)
	if err != nil {
		return 0, err
	}
	if len(unstarted) > 0 {
		if _, err := bm.Start(unstarted[0]); err != nil {
			if c, cerr := bm.campaign(unstarted[0]); cerr == nil {
				c.Set("status", StatusPaused)
				c.Set("status_reason", "Couldn't start: "+err.Error())
				_ = bm.app.Save(c)
			}
		}
		return 0, nil
	}

	sending, err := bm.app.FindRecordsByFilter(RunsId, "status = 'sending'", "started_at", 0, 0)
	if err != nil {
		return 0, err
	}
	if len(sending) == 0 {
		next, err := bm.app.FindRecordsByFilter(RunsId, "status = 'scheduled'", "scheduled_at", 1, 0)
		if err != nil {
			return 0, err
		}
		wait := idleWait
		if len(next) > 0 {
			wait = min(wait, next[0].GetDateTime("scheduled_at").Time().Sub(now))
		}
		if due, ok := bm.nextTemplateDue(now); ok { // a held send coming due
			wait = min(wait, due.Sub(now))
		}
		if wait < idleWait {
			return max(wait, time.Second), nil
		}
		return idleWait, nil
	}

	if bm.cfg.Daily == NoBulkMail {
		return idleTick, nil
	}
	sentToday, err := bm.sentToday()
	if err != nil {
		return 0, err
	}
	if sentToday >= bm.cfg.Daily {
		tomorrow := now.Truncate(24 * time.Hour).Add(24 * time.Hour)
		for _, run := range sending {
			if !strings.HasPrefix(run.GetString("status_reason"), "Daily limit") {
				_ = bm.setStatus(run, StatusSending, fmt.Sprintf("Daily limit of %d reached; continues after midnight UTC.", bm.cfg.Daily), StatusSending)
			}
		}
		return min(tomorrow.Sub(now), idleTick*4), nil
	}

	// oldest running run first, one message per step
	for _, run := range sending {
		// read the status again right before sending: a Pause or Cancel since the list was loaded stops it here
		run, err := bm.app.FindRecordById(RunsId, run.Id)
		if err != nil || run.GetString("status") != StatusSending {
			continue
		}
		c, err := bm.campaign(run.GetString("campaign"))
		if err != nil {
			continue
		}
		send, err := bm.nextSend(run.Id, now)
		if err != nil {
			return 0, err
		}
		if send == nil {
			if pending, err := bm.hasQueued(run.Id); err != nil {
				return 0, err
			} else if !pending {
				err := bm.updateRun(run, []string{StatusSending}, func(tx core.App, f *core.Record) error {
					f.Set("status", StatusDone)
					f.Set("status_reason", "")
					f.Set("finished_at", bm.cfg.Now().UTC())
					return setCounters(tx, f)
				})
				if err != nil && !errors.Is(err, errStatusChanged) {
					return 0, err
				}
			}
			continue // only rows waiting for a retry
		}
		// the postal address was cleared, or bounce reporting stopped working, mid-send: stop until it's back
		if err := bm.checkSend(c); err != nil {
			_ = bm.setStatus(run, StatusPaused, "Paused: "+err.Error()+". Then resume.", StatusSending)
			continue
		}
		if strings.HasPrefix(run.GetString("status_reason"), "Daily limit") {
			if err := bm.setStatus(run, StatusSending, "", StatusSending); err != nil {
				continue // paused or canceled just now
			}
		}
		bm.sendOne(c, run, send)
		return bm.interval(c), nil
	}
	return idleTick, nil // only rows waiting for a retry (backoff is minutes)
}

func (bm *BulkMail) interval(c *core.Record) time.Duration {
	rate := bm.cfg.Rate
	if r := c.GetFloat("rate_per_sec"); r > 0 && r < rate {
		rate = r
	}
	return time.Duration(float64(time.Second) / rate)
}

func (bm *BulkMail) nextSend(runId string, now time.Time) (*core.Record, error) {
	rows, err := bm.app.FindRecordsByFilter(SendsId,
		"run = {:r} && status = 'queued' && (retry_at = '' || retry_at <= {:now})", "created", 1, 0,
		dbx.Params{"r": runId, "now": now.Format(types.DefaultDateLayout)})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (bm *BulkMail) hasQueued(runId string) (bool, error) {
	var n int
	err := bm.app.DB().Select("COUNT(*)").From(SendsCollection).
		Where(dbx.HashExp{"run": runId, "status": SendQueued}).Row(&n)
	return n > 0, err
}

func (bm *BulkMail) sentToday() (int, error) {
	start := bm.cfg.Now().UTC().Truncate(24 * time.Hour)
	var n int
	total := 0
	// campaign and mail template sends share the daily limit
	for _, table := range []string{SendsCollection, TemplateSendsCollection} {
		err := bm.app.DB().Select("COUNT(*)").From(table).
			Where(dbx.HashExp{"status": SendSent}).
			AndWhere(dbx.NewExp("sent_at >= {:start}", dbx.Params{"start": start.Format(types.DefaultDateLayout)})).
			Row(&n)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		total += n
	}
	return total, nil
}

func (bm *BulkMail) sendOne(c, run, send *core.Record) {
	now := bm.cfg.Now().UTC()
	email := send.GetString("email")
	send.Set("attempts", send.GetInt("attempts")+1)

	fail := func(err error, permanent bool) {
		send.Set("reason", err.Error())
		if permanent || send.GetInt("attempts") >= maxAttempts {
			send.Set("status", SendFailed)
		} else {
			backoff := time.Duration(send.GetInt("attempts")*send.GetInt("attempts")) * time.Minute
			send.Set("retry_at", now.Add(backoff))
		}
		bm.saveSend(run, send)
	}

	// a suppression added after queueing still wins
	if bm.suppressedNow(email, c.GetBool("transactional")) {
		send.Set("status", SendSkipped)
		send.Set("reason", "suppressed")
		bm.saveSend(run, send)
		return
	}
	// and so does an unsubscribe from the campaign's topic
	if topic := campaignTopic(c); topic != "" {
		out, err := bm.IsUnsubscribedFrom(email, topic)
		if err != nil {
			bm.app.Logger().Warn("bulkmail: topic check failed; skipping the address", "email", email, "error", err)
		}
		if out || err != nil {
			send.Set("status", SendSkipped)
			send.Set("reason", reasonTopicUnsubscribed)
			bm.saveSend(run, send)
			return
		}
	}

	skip := func(reason string) {
		send.Set("status", SendSkipped)
		send.Set("reason", reason)
		bm.saveSend(run, send)
	}

	// an SQL audience renders from the row saved when it was queued; a collection or view audience is checked again:
	// whoever was deleted or stopped matching since queueing is skipped
	r := Recipient{Email: email, RecordRef: send.GetString("record_ref"), Data: map[string]any{}}
	col, id, _ := strings.Cut(r.RecordRef, ":")
	switch {
	case col == "sql" || col == "":
		if b := []byte(send.GetString("data")); len(b) > 0 && string(b) != "null" {
			if err := json.Unmarshal(b, &r.Data); err != nil {
				fail(fmt.Errorf("invalid data: %w", err), true)
				return
			}
		}
		if col == "sql" {
			r.Data["id"] = id
		}
		r.Data["email"] = email
	default:
		a, err := ParseAudience(c.Get("audience"))
		if err != nil {
			fail(err, true)
			return
		}
		rec, err := bm.findMember(a, id, email)
		if err != nil {
			fail(err, false)
			return
		}
		if rec == nil {
			skip("no longer in the audience")
			return
		}
		r.Data = recordData(rec)
	}

	msg, err := bm.buildMessage(c, r)
	if err != nil {
		fail(err, true)
		return
	}

	event := &SendEvent{App: bm.app, Campaign: c, Run: run, Send: send, Message: msg}
	err = bm.OnSend.Trigger(event, func(e *SendEvent) error {
		return bm.mailClient().Send(e.Message)
	})
	if err != nil {
		fail(err, isPermanent(err))
		return
	}

	send.Set("status", SendSent)
	send.Set("reason", "")
	send.Set("sent_at", now)
	send.Set("message_id", msg.Headers["Message-ID"])
	bm.saveSend(run, send)
}

func (bm *BulkMail) saveSend(run, send *core.Record) {
	if err := bm.app.Save(send); err != nil {
		bm.app.Logger().Error("bulkmail: save send", "error", err, "send", send.Id)
	}
	if err := bm.refreshCounters(run); err != nil {
		bm.app.Logger().Error("bulkmail: counters", "error", err, "run", run.Id)
		return
	}
	// auto-brake: stop a run that's mostly failing before it burns the sender's reputation
	done := run.GetInt("sent") + run.GetInt("failed")
	if done >= brakeMinSends && float64(run.GetInt("failed"))/float64(done) > brakeFailureRate {
		_ = bm.setStatus(run, StatusPaused, fmt.Sprintf("Paused automatically: %d of %d sends failed. Check the failures, then resume.",
			run.GetInt("failed"), done), StatusSending)
	}
}

// isPermanent reports whether an SMTP error is a 5xx (don't retry).
func isPermanent(err error) bool {
	var tp *textproto.Error
	if errors.As(err, &tp) {
		return tp.Code >= 500
	}
	return false
}
