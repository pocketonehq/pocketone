package bulkmail

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"reflect"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/mailer"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// Mail templates are mail that code sends to whoever it names, when it names them: a welcome when an account is
// verified, a notice when a talk is accepted. A template has a subject, a body, default vars and a topic (or is
// transactional), but no audience, schedule or rate; campaigns have those.
//
//	$bulkmail.send("welcome", { to: user, key: user.id })
//
// Send only inserts rows in _bulkmail_template_sends, so it works inside a transaction: nothing goes out unless it
// commits. The sender sends them ahead of campaign rows, under the same rate, daily limit and brakes.

// templateHeader names the mail template in every message it sends, so a provider's report can name it.
const templateHeader = "X-Bulkmail-Template"

// SendInput is what [BulkMail.Send] sends a mail template with.
type SendInput struct {
	// To is who gets it: a *core.Record (its email field; {{record.*}} renders from it), an email address, a
	// [SendFilter] (or a map with collection, filter, params and optionally email_field), a map with collection and
	// id (a record), or a slice of these. An address named twice gets one message.
	To any
	// Key makes it once-only: a template sends once per (template, key, address). A repeat queues nothing and counts
	// as skipped. Empty: every call sends.
	Key string
	// Vars are merged over the template's default vars ({{name}} in its subject and body).
	Vars map[string]any
	// Hold delays the sends, leaving time to cancel them under the template's Sends (default: none).
	Hold time.Duration
	// App, when set, is where the sends are written: pass a transaction's app to send inside it, so a rollback
	// sends nothing.
	App core.App
}

// SendFilter names recipients by a filter on a collection. Params are bound ({:name}), never pasted in.
type SendFilter struct {
	Collection string         `json:"collection"`
	Filter     string         `json:"filter"`
	Params     map[string]any `json:"params"`
	// EmailField is the field that holds the address (default: an auth collection's email, else "email").
	EmailField string `json:"email_field"`
}

// SendResult counts what a [BulkMail.Send] did: queued (or held) sends, and addresses skipped (suppressed,
// unsubscribed from the topic, or already sent with this key).
type SendResult struct {
	Queued  int `json:"queued"`
	Skipped int `json:"skipped"`
}

// Send queues a mail template (by name or id) for the recipients in.To and returns how many it queued and
// skipped. A template that isn't transactional can't send without the postal address (Settings → Mail → Bulk mail).
func (bm *BulkMail) Send(template string, in SendInput) (SendResult, error) {
	var res SendResult
	if bm.cfg.Daily == NoBulkMail {
		return res, errNotAllowed
	}
	if in.Hold < 0 {
		return res, errors.New("hold can't be negative")
	}
	app := in.App
	if app == nil {
		app = bm.app
	}
	tpl, err := findMailTemplate(app, template)
	if err != nil {
		return res, err
	}
	if err := bm.validateTemplate(tpl); err != nil {
		return res, fmt.Errorf("mail template %q: %w", tpl.GetString("name"), err)
	}
	if in.To == nil {
		return res, errors.New("say who gets it: to")
	}
	recipients, err := resolveTo(app, in.To)
	if err != nil {
		return res, err
	}
	skip, err := bm.skipFor(tpl, len(recipients))
	if err != nil {
		return res, err
	}
	col, err := app.FindCollectionByNameOrId(TemplateSendsId)
	if err != nil {
		return res, err
	}

	now := bm.cfg.Now().UTC()
	status := SendQueued
	if in.Hold > 0 {
		status = SendHeld
	}
	vars := in.Vars
	if vars == nil {
		vars = map[string]any{}
	}
	for _, r := range recipients {
		if in.Key != "" {
			var n int
			if err := app.DB().Select("COUNT(*)").From(TemplateSendsCollection).
				Where(dbx.HashExp{"template": tpl.Id, "key": in.Key, "email": r.Email}).Row(&n); err != nil {
				return res, err
			}
			if n > 0 {
				res.Skipped++
				continue
			}
		}
		row := core.NewRecord(col)
		row.Set("template", tpl.Id)
		row.Set("key", in.Key)
		row.Set("email", r.Email)
		row.Set("record", r.RecordRef)
		row.Set("vars", vars)
		row.Set("status", status)
		row.Set("due", now.Add(in.Hold))
		if why := skip(r.Email); why != "" {
			row.Set("status", SendSkipped)
			row.Set("reason", why)
		}
		if err := app.SaveNoValidate(row); err != nil {
			if in.Key != "" && strings.Contains(err.Error(), "UNIQUE") { // a concurrent send with the same key won
				res.Skipped++
				continue
			}
			return res, err
		}
		if row.GetString("status") == SendSkipped {
			res.Skipped++
		} else {
			res.Queued++
		}
	}
	bm.poke() // inside a transaction the sender may look too early; the create hook pokes it again after commit
	return res, nil
}

// findMailTemplate finds a mail template by record id, else by name.
func findMailTemplate(app core.App, ref string) (*core.Record, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, errors.New("name the mail template to send")
	}
	if r, err := app.FindRecordById(TemplatesId, ref); err == nil {
		return r, nil
	}
	r, err := app.FindFirstRecordByData(TemplatesId, "name", ref)
	if err != nil {
		return nil, fmt.Errorf("no mail template named %q", ref)
	}
	return r, nil
}

// validateTemplate is what a mail template needs to send: content that parses, a sender, and (unless it's
// transactional) the postal address. Bounce reporting isn't checked here: unverified, sends queue and wait.
func (bm *BulkMail) validateTemplate(t *core.Record) error {
	if strings.TrimSpace(t.GetString("subject")) == "" {
		return errors.New("it needs a subject")
	}
	if strings.TrimSpace(t.GetString("html")) == "" && strings.TrimSpace(t.GetString("text")) == "" {
		return errors.New("it needs a body")
	}
	for _, f := range []string{"subject", "html", "text"} {
		if _, err := parseTemplate(t.GetString(f)); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
	}
	if _, err := templateVars(t, nil); err != nil {
		return err
	}
	if bm.templateFrom().Address == "" {
		return errors.New("set a sender address in Settings → Mail → Sender and server")
	}
	return bm.checkMarketing(t)
}

// skipFor returns why an address doesn't get the template now ("" if it does): suppressed, or unsubscribed from its
// topic. For many recipients it loads the lists once.
func (bm *BulkMail) skipFor(t *core.Record, n int) (func(email string) string, error) {
	transactional, topic := t.GetBool("transactional"), campaignTopic(t)
	if n > 20 {
		return bm.skipCheck(transactional, topic)
	}
	return func(email string) string {
		return bm.skipNow(email, transactional, topic)
	}, nil
}

// skipNow checks one address against the suppressions and the topic's unsubscribes.
func (bm *BulkMail) skipNow(email string, transactional bool, topic string) string {
	if bm.suppressedNow(email, transactional) {
		return "suppressed"
	}
	if topic != "" {
		out, err := bm.IsUnsubscribedFrom(email, topic)
		if err != nil {
			bm.app.Logger().Warn("bulkmail: topic check failed; skipping the address", "email", email, "error", err)
		}
		if out || err != nil {
			return reasonTopicUnsubscribed
		}
	}
	return ""
}

// resolveTo turns a send's `to` into recipients, one per address.
func resolveTo(app core.App, to any) ([]Recipient, error) {
	var out []Recipient
	seen := map[string]bool{}
	add := func(r Recipient) {
		r.Email = NormalizeEmail(r.Email)
		if r.Email == "" || seen[r.Email] {
			return
		}
		seen[r.Email] = true
		out = append(out, r)
	}
	var walk func(v any) error
	walk = func(v any) error {
		switch x := v.(type) {
		case nil:
			return nil
		case *core.Record:
			r, err := recordRecipient(x, "")
			if err != nil {
				return err
			}
			add(r)
		case string:
			e := NormalizeEmail(x)
			if e == "" {
				return fmt.Errorf("%q isn't an email address", x)
			}
			add(Recipient{Email: e, Data: map[string]any{"email": e}})
		case SendFilter:
			return eachFiltered(app, x, add)
		case *SendFilter:
			return eachFiltered(app, *x, add)
		case map[string]any:
			col, _ := x["collection"].(string)
			if col == "" {
				return errors.New("to: an object needs a collection")
			}
			field, _ := x["email_field"].(string)
			if id, _ := x["id"].(string); id != "" {
				rec, err := app.FindRecordById(col, id)
				if err != nil {
					return fmt.Errorf("to: no record %s in %s", id, col)
				}
				r, err := recordRecipient(rec, field)
				if err != nil {
					return err
				}
				add(r)
				return nil
			}
			f := SendFilter{Collection: col, EmailField: field}
			f.Filter, _ = x["filter"].(string)
			if p, ok := x["params"].(map[string]any); ok {
				f.Params = p
			} else if x["params"] != nil {
				return errors.New("to: params must be an object")
			}
			return eachFiltered(app, f, add)
		default:
			rv := reflect.ValueOf(v)
			if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
				return fmt.Errorf("to: can't send to a %T", v)
			}
			for i := 0; i < rv.Len(); i++ {
				if err := walk(rv.Index(i).Interface()); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return out, walk(to)
}

// recordRecipient is a record as a recipient: its email field (default: an auth record's email, else "email").
func recordRecipient(rec *core.Record, field string) (Recipient, error) {
	if field == "" {
		field = "email"
	}
	email := recordEmail(rec, field)
	if rec.Collection().IsAuth() && field == "email" {
		email = rec.Email()
	}
	r := Recipient{Email: email, RecordRef: rec.Collection().Name + ":" + rec.Id, Data: recordData(rec)}
	if NormalizeEmail(email) == "" {
		return r, fmt.Errorf("to: record %s in %s has no email address in %s", rec.Id, rec.Collection().Name, field)
	}
	return r, nil
}

// eachFiltered adds the records a filter matches; those without an address are left out.
func eachFiltered(app core.App, f SendFilter, add func(Recipient)) error {
	if strings.TrimSpace(f.Collection) == "" {
		return errors.New("to: a filter needs a collection")
	}
	recs, err := app.FindRecordsByFilter(f.Collection, f.Filter, "", 0, 0, dbx.Params(f.Params))
	if err != nil {
		return fmt.Errorf("to: %s: %w", f.Collection, err)
	}
	for _, rec := range recs {
		if r, err := recordRecipient(rec, f.EmailField); err == nil {
			add(r)
		}
	}
	return nil
}

// templateVars is the template's default vars with extra merged over them.
func templateVars(t *core.Record, extra map[string]any) (map[string]any, error) {
	vars := map[string]any{}
	if b := []byte(t.GetString("vars")); len(b) > 0 && string(b) != "null" {
		if err := json.Unmarshal(b, &vars); err != nil {
			return nil, fmt.Errorf("invalid vars: %w", err)
		}
	}
	for k, v := range extra {
		vars[k] = v
	}
	return vars, nil
}

// templateFrom is the sender of mail templates: the app's (Settings → Mail → Sender and server).
func (bm *BulkMail) templateFrom() mail.Address {
	return mail.Address{Name: bm.app.Settings().Meta.SenderName, Address: bm.app.Settings().Meta.SenderAddress}
}

// templateSource is a mail template as a mailSource, with extra vars over its own.
func (bm *BulkMail) templateSource(t *core.Record, extra map[string]any) (mailSource, error) {
	vars, err := templateVars(t, extra)
	if err != nil {
		return mailSource{}, err
	}
	src := mailSource{kind: "template", id: t.Id, name: t.GetString("name"), header: templateHeader,
		subject: t.GetString("subject"), html: t.GetString("html"), text: t.GetString("text"),
		from: bm.templateFrom(), transactional: t.GetBool("transactional"), vars: vars}
	if !src.transactional {
		src.topic = bm.topicFor(t)
	}
	return src, nil
}

// previewRecipient is who a preview or test renders for: to resolved (a record or an address), else a stand-in.
func (bm *BulkMail) previewRecipient(to any) (Recipient, error) {
	if s, ok := to.(string); to == nil || (ok && strings.TrimSpace(s) == "") {
		return Recipient{Email: "someone@example.com", Data: map[string]any{"email": "someone@example.com"}}, nil
	}
	rs, err := resolveTo(bm.app, to)
	if err != nil {
		return Recipient{}, err
	}
	if len(rs) == 0 {
		return Recipient{}, errors.New("that matches nobody")
	}
	return rs[0], nil
}

// PreviewTemplate renders a mail template for one recipient (a record, an address, or a stand-in when to is empty),
// with vars over its defaults.
func (bm *BulkMail) PreviewTemplate(template string, to any, vars map[string]any) (*mailer.Message, error) {
	t, err := findMailTemplate(bm.app, template)
	if err != nil {
		return nil, err
	}
	r, err := bm.previewRecipient(to)
	if err != nil {
		return nil, err
	}
	src, err := bm.templateSource(t, vars)
	if err != nil {
		return nil, err
	}
	return bm.renderMessage(src, r)
}

// TestTemplate sends a mail template, rendered for about (as [BulkMail.PreviewTemplate]), to the addresses in to,
// marked as a test. It writes no sends and ignores suppressions, limits and Pause.
func (bm *BulkMail) TestTemplate(template, to string, about any) error {
	var addrs []mail.Address
	for _, a := range strings.Split(to, ",") {
		if e := NormalizeEmail(a); e != "" {
			addrs = append(addrs, mail.Address{Address: e})
		}
	}
	if len(addrs) == 0 {
		return errors.New("say where the test goes")
	}
	t, err := findMailTemplate(bm.app, template)
	if err != nil {
		return err
	}
	if err := bm.checkMarketing(t); err != nil {
		return err
	}
	msg, err := bm.PreviewTemplate(t.Id, about, nil)
	if err != nil {
		return err
	}
	msg.To = addrs
	msg.Subject = "[TEST] " + msg.Subject
	return bm.mailClient().Send(msg)
}

// CancelTemplateSend cancels a held or queued send of a mail template.
func (bm *BulkMail) CancelTemplateSend(id string) (*core.Record, error) {
	var row *core.Record
	err := bm.app.RunInTransaction(func(tx core.App) error {
		var err error
		row, err = tx.FindRecordById(TemplateSendsId, id)
		if err != nil {
			return fmt.Errorf("send %q not found", id)
		}
		if s := row.GetString("status"); s != SendQueued && s != SendHeld {
			return fmt.Errorf("can't cancel a %s send", s)
		}
		row.Set("status", SendCanceled)
		row.Set("reason", "Canceled by a superuser.")
		return tx.Save(row)
	})
	return row, err
}

// SetTemplatePaused pauses or unpauses a mail template. Paused, its sends queue and wait; unpausing sends them.
func (bm *BulkMail) SetTemplatePaused(template string, paused bool, reason string) (*core.Record, error) {
	t, err := findMailTemplate(bm.app, template)
	if err != nil {
		return nil, err
	}
	t.Set("paused", paused)
	if !paused {
		reason = ""
	}
	t.Set("paused_reason", reason)
	if err := bm.app.Save(t); err != nil {
		return nil, err
	}
	bm.poke()
	return t, nil
}

// parseHold reads a hold from JS or JSON: a Go duration string ("10m", "1h30m") or a number of seconds.
func parseHold(v any) (time.Duration, error) {
	switch x := v.(type) {
	case nil:
		return 0, nil
	case string:
		if strings.TrimSpace(x) == "" {
			return 0, nil
		}
		d, err := time.ParseDuration(strings.TrimSpace(x))
		if err != nil {
			return 0, fmt.Errorf("hold %q: use a duration such as \"10m\" or \"2h\"", x)
		}
		return d, nil
	case float64:
		return time.Duration(x * float64(time.Second)), nil
	case int:
		return time.Duration(x) * time.Second, nil
	case int64:
		return time.Duration(x) * time.Second, nil
	}
	return 0, fmt.Errorf("hold: use a duration such as \"10m\"")
}

// --- the sender's part ------------------------------------------------------------------------------------------

// templateSendsReady is the filter for sends of mail templates that may go now. Unless templates that aren't
// transactional may send (postal address set, bounce reporting verified), only transactional ones go.
func (bm *BulkMail) templateSendsReady() string {
	f := "(status = 'queued' || status = 'held') && due <= {:now} && template.paused = false"
	if bm.marketingGate() != nil {
		f += " && template.transactional = true"
	}
	return f
}

// nextTemplateSend is the oldest due send of a mail template that may go now, or nil.
func (bm *BulkMail) nextTemplateSend(now time.Time) (*core.Record, error) {
	rows, err := bm.app.FindRecordsByFilter(TemplateSendsId, bm.templateSendsReady(), "due,created", 1, 0,
		dbx.Params{"now": now.Format(types.DefaultDateLayout)})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

// nextTemplateDue is when the next held (or retrying) send of an unpaused mail template comes due, if any.
func (bm *BulkMail) nextTemplateDue(now time.Time) (time.Time, bool) {
	rows, err := bm.app.FindRecordsByFilter(TemplateSendsId,
		"(status = 'queued' || status = 'held') && due > {:now} && template.paused = false", "due", 1, 0,
		dbx.Params{"now": now.Format(types.DefaultDateLayout)})
	if err != nil || len(rows) == 0 {
		return time.Time{}, false
	}
	return rows[0].GetDateTime("due").Time(), true
}

// sendTemplateOne sends one send of a mail template, checking the address and record again first.
func (bm *BulkMail) sendTemplateOne(send *core.Record) {
	now := bm.cfg.Now().UTC()
	t, err := bm.app.FindRecordById(TemplatesId, send.GetString("template"))
	if err != nil {
		return // deleted meanwhile: its sends went with it
	}
	email := send.GetString("email")
	send.Set("attempts", send.GetInt("attempts")+1)

	save := func(status, reason string) {
		send.Set("status", status)
		send.Set("reason", reason)
		if err := bm.app.Save(send); err != nil {
			bm.app.Logger().Error("bulkmail: save template send", "error", err, "send", send.Id)
		}
	}
	fail := func(err error, permanent bool) {
		send.Set("error", err.Error())
		if permanent || send.GetInt("attempts") >= maxAttempts {
			save(SendFailed, "")
		} else {
			backoff := time.Duration(send.GetInt("attempts")*send.GetInt("attempts")) * time.Minute
			send.Set("due", now.Add(backoff))
			save(send.GetString("status"), "")
		}
		bm.templateBrake(t)
	}

	// a suppression or unsubscribe added after queueing still wins
	if why := bm.skipNow(email, t.GetBool("transactional"), campaignTopic(t)); why != "" {
		save(SendSkipped, why)
		return
	}

	r := Recipient{Email: email, RecordRef: send.GetString("record"), Data: map[string]any{"email": email}}
	if col, id, ok := strings.Cut(r.RecordRef, ":"); ok {
		rec, err := bm.app.FindRecordById(col, id)
		if err != nil {
			save(SendSkipped, "the record was deleted")
			return
		}
		r.Data = recordData(rec)
	}
	var extra map[string]any
	if b := []byte(send.GetString("vars")); len(b) > 0 && string(b) != "null" {
		if err := json.Unmarshal(b, &extra); err != nil {
			fail(fmt.Errorf("invalid vars: %w", err), true)
			return
		}
	}
	src, err := bm.templateSource(t, extra)
	if err != nil {
		fail(err, true)
		return
	}
	msg, err := bm.renderMessage(src, r)
	if err != nil {
		fail(err, true)
		return
	}
	event := &SendEvent{App: bm.app, Template: t, Send: send, Message: msg}
	err = bm.OnSend.Trigger(event, func(e *SendEvent) error {
		return bm.mailClient().Send(e.Message)
	})
	if err != nil {
		fail(err, isPermanent(err))
		return
	}
	send.Set("sent_at", now)
	send.Set("error", "")
	send.Set("message_id", msg.Headers["Message-ID"])
	save(SendSent, "")
	bm.templateBrake(t)
}

// brakeWindow is how far back a mail template's brakes look.
const brakeWindow = 7 * 24 * time.Hour

// templateCounts counts a mail template's sends by status over the brake window.
func (bm *BulkMail) templateCounts(templateId string) map[string]int {
	since := bm.cfg.Now().UTC().Add(-brakeWindow).Format(types.DefaultDateLayout)
	var rows []struct {
		Status string `db:"status"`
		N      int    `db:"n"`
	}
	_ = bm.app.DB().Select("status", "COUNT(*) AS n").From(TemplateSendsCollection).
		Where(dbx.HashExp{"template": templateId}).
		AndWhere(dbx.NewExp("updated >= {:since}", dbx.Params{"since": since})).GroupBy("status").All(&rows)
	out := map[string]int{}
	for _, r := range rows {
		out[r.Status] = r.N
	}
	return out
}

// templateBrake pauses a mail template that's mostly failing (the campaign rule, over the last week's sends).
func (bm *BulkMail) templateBrake(t *core.Record) {
	n := bm.templateCounts(t.Id)
	done := n[SendSent] + n[SendFailed]
	if done >= brakeMinSends && float64(n[SendFailed])/float64(done) > brakeFailureRate {
		_, _ = bm.SetTemplatePaused(t.Id, true,
			fmt.Sprintf("Paused automatically: %d of %d sends failed this week. Check the failures, then unpause.", n[SendFailed], done))
	}
}

// templateComplaintBrake pauses a mail template when complaints pass 0.3% of its sends this week (and at least 3).
func (bm *BulkMail) templateComplaintBrake(t *core.Record) {
	since := bm.cfg.Now().UTC().Add(-brakeWindow).Format(types.DefaultDateLayout)
	var n, m int
	_ = bm.app.DB().Select("COUNT(*)").From(SuppressionsCollection).
		Where(dbx.HashExp{"campaign": t.Id, "reason": ReasonComplained}).
		AndWhere(dbx.NewExp("created >= {:since}", dbx.Params{"since": since})).Row(&n)
	_ = bm.app.DB().Select("COUNT(*)").From(UnsubscribesCollection).
		Where(dbx.HashExp{"campaign": t.Id}).AndWhere(dbx.Like("source", complaintSource).Match(false, true)).
		AndWhere(dbx.NewExp("created >= {:since}", dbx.Params{"since": since})).Row(&m)
	n += m
	sent := bm.templateCounts(t.Id)[SendSent]
	if n >= 3 && sent > 0 && float64(n)/float64(sent) > 0.003 {
		_, _ = bm.SetTemplatePaused(t.Id, true, "Paused automatically: too many spam complaints.")
	}
}
