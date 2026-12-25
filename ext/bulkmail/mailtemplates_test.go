package bulkmail

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
)

func newMailTemplate(t *testing.T, app core.App, fields map[string]any) *core.Record {
	t.Helper()
	col, err := app.FindCollectionByNameOrId(TemplatesCollection)
	if err != nil {
		t.Fatal(err)
	}
	r := core.NewRecord(col)
	r.Set("name", "welcome")
	r.Set("transactional", true)
	r.Set("subject", "Welcome {{record.name}}")
	r.Set("html", "<p>Hi {{record.name}} ({{email}}). {{greeting}}</p>")
	r.Set("vars", map[string]any{"greeting": "Cheers"})
	for k, v := range fields {
		r.Set(k, v)
	}
	if err := app.Save(r); err != nil {
		t.Fatal(err)
	}
	return r
}

// templateSends returns a mail template's sends, oldest first.
func templateSends(t *testing.T, app core.App, templateId string) []*core.Record {
	t.Helper()
	rows, err := app.FindRecordsByFilter(TemplateSendsId, "template = {:t}", "created", 0, 0, dbx.Params{"t": templateId})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func sentTo(app *tests.TestApp) []string {
	var out []string
	for _, m := range app.TestMailer.Messages() {
		out = append(out, m.To[0].Address)
	}
	return out
}

// Send takes a record, an address, a filter with bound params, or an array of these; each address gets one message.
func TestSendRecipients(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	tpl := newMailTemplate(t, app, nil)
	users := verifiedUsers(t, app)

	// a record: {{record.*}} renders from it
	res, err := bm.Send("welcome", SendInput{To: users[0]})
	if err != nil || res.Queued != 1 || res.Skipped != 0 {
		t.Fatalf("record: %+v %v", res, err)
	}
	drain(t, bm)
	msg := app.TestMailer.LastMessage()
	if msg.To[0].Address != users[0].Email() || msg.Subject != "Welcome "+users[0].GetString("name") ||
		!strings.Contains(msg.HTML, "Cheers") || msg.Headers[templateHeader] != tpl.Id {
		t.Fatalf("message: %v %s %s %v", msg.To, msg.Subject, msg.HTML, msg.Headers)
	}
	if msg.Headers["List-Unsubscribe"] != "" {
		t.Fatal("a transactional template got List-Unsubscribe")
	}

	// an address, with vars over the defaults
	app.TestMailer.Reset()
	if res, err := bm.Send(tpl.Id, SendInput{To: "Someone@Example.test", Vars: map[string]any{"greeting": "Hey"}}); err != nil || res.Queued != 1 {
		t.Fatalf("address: %+v %v", res, err)
	}
	drain(t, bm)
	if msg := app.TestMailer.LastMessage(); msg.To[0].Address != "someone@example.test" || !strings.Contains(msg.HTML, "Hey") {
		t.Fatalf("address message: %v %s", msg.To, msg.HTML)
	}

	// a filter: params are bound, never pasted into it
	app.TestMailer.Reset()
	res, err = bm.Send("welcome", SendInput{To: map[string]any{
		"collection": "users", "filter": "email = {:e}", "params": map[string]any{"e": users[1].Email()},
	}})
	if err != nil || res.Queued != 1 {
		t.Fatalf("filter: %+v %v", res, err)
	}
	res, err = bm.Send("welcome", SendInput{To: SendFilter{Collection: "users", Filter: "email = {:e}",
		Params: map[string]any{"e": "x' || id != '"}}})
	if err != nil || res.Queued != 0 {
		t.Fatalf("injected param matched: %+v %v", res, err)
	}

	// an array mixing them; an address named twice gets one message
	res, err = bm.Send("welcome", SendInput{To: []any{users[0], users[0].Email(), "other@example.test",
		map[string]any{"collection": "users", "id": users[1].Id}}})
	if err != nil || res.Queued != 3 {
		t.Fatalf("array: %+v %v", res, err)
	}
	drain(t, bm)
	if got := sentTo(app); len(got) != 4 {
		t.Fatalf("sent to %v", got)
	}

	for _, bad := range []any{nil, 42, "not an address", map[string]any{"filter": "x"}} {
		if _, err := bm.Send("welcome", SendInput{To: bad}); err == nil {
			t.Errorf("sent to %v", bad)
		}
	}
	if _, err := bm.Send("missing", SendInput{To: "a@example.test"}); err == nil {
		t.Fatal("sent a missing template")
	}
}

// A key sends once per (template, key, address): a repeat counts as skipped, a new address still gets it.
func TestSendKeyOncePerAddress(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	tpl := newMailTemplate(t, app, nil)
	other := newMailTemplate(t, app, map[string]any{"name": "other"})

	if res, _ := bm.Send("welcome", SendInput{To: "a@example.test", Key: "k1"}); res.Queued != 1 {
		t.Fatalf("first: %+v", res)
	}
	if res, _ := bm.Send("welcome", SendInput{To: "a@example.test", Key: "k1"}); res.Queued != 0 || res.Skipped != 1 {
		t.Fatalf("repeat: %+v", res)
	}
	if res, _ := bm.Send("welcome", SendInput{To: []string{"a@example.test", "b@example.test"}, Key: "k1"}); res.Queued != 1 || res.Skipped != 1 {
		t.Fatalf("new address: %+v", res)
	}
	// another key, another template, or no key: sends again
	if res, _ := bm.Send("welcome", SendInput{To: "a@example.test", Key: "k2"}); res.Queued != 1 {
		t.Fatalf("other key: %+v", res)
	}
	if res, _ := bm.Send(other.Id, SendInput{To: "a@example.test", Key: "k1"}); res.Queued != 1 {
		t.Fatalf("other template: %+v", res)
	}
	for range 2 {
		if res, _ := bm.Send("welcome", SendInput{To: "a@example.test"}); res.Queued != 1 {
			t.Fatalf("no key: %+v", res)
		}
	}
	if n := len(templateSends(t, app, tpl.Id)); n != 5 {
		t.Fatalf("%d sends", n)
	}
	drain(t, bm)
	if n := app.TestMailer.TotalSend(); n != 6 {
		t.Fatalf("%d messages", n)
	}
}

// A hold delays the sends, and a held (or queued) send can be canceled.
func TestSendHoldAndCancel(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	app, bm := newApp(t, Config{Rate: 1000, Now: func() time.Time { return now }})
	tpl := newMailTemplate(t, app, nil)

	if _, err := bm.Send("welcome", SendInput{To: []string{"a@example.test", "b@example.test"}, Hold: 2 * time.Minute}); err != nil {
		t.Fatal(err)
	}
	rows := templateSends(t, app, tpl.Id)
	if rows[0].GetString("status") != SendHeld || !rows[0].GetDateTime("due").Time().Equal(now.Add(2*time.Minute)) {
		t.Fatalf("held: %v", rows[0].FieldsData())
	}
	wait, err := bm.Step()
	if err != nil || wait != 2*time.Minute {
		t.Fatalf("idle wait %v %v: should wake when the hold ends", wait, err)
	}
	drain(t, bm)
	if app.TestMailer.TotalSend() != 0 {
		t.Fatal("sent during the hold")
	}
	if _, err := bm.CancelTemplateSend(rows[0].Id); err != nil {
		t.Fatal(err)
	}
	now = now.Add(3 * time.Minute)
	drain(t, bm)
	if got := sentTo(app); len(got) != 1 || got[0] != "b@example.test" {
		t.Fatalf("sent to %v", got)
	}
	rows = templateSends(t, app, tpl.Id)
	if rows[0].GetString("status") != SendCanceled || rows[1].GetString("status") != SendSent {
		t.Fatalf("statuses: %s %s", rows[0].GetString("status"), rows[1].GetString("status"))
	}
	if _, err := bm.CancelTemplateSend(rows[1].Id); err == nil {
		t.Fatal("canceled a sent send")
	}
	if _, err := parseHold("soon"); err == nil {
		t.Fatal("bad hold accepted")
	}
	if _, err := bm.Send("welcome", SendInput{To: "a@example.test", Hold: -time.Second}); err == nil {
		t.Fatal("negative hold accepted")
	}
}

// Send only writes rows: inside a transaction that rolls back, nothing is sent.
func TestSendInsideTransaction(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	tpl := newMailTemplate(t, app, nil)

	errRollback := errors.New("rollback")
	err := app.RunInTransaction(func(tx core.App) error {
		if _, err := bm.Send("welcome", SendInput{To: "a@example.test", App: tx}); err != nil {
			return err
		}
		return errRollback
	})
	if !errors.Is(err, errRollback) {
		t.Fatal(err)
	}
	drain(t, bm)
	if app.TestMailer.TotalSend() != 0 || len(templateSends(t, app, tpl.Id)) != 0 {
		t.Fatal("a rolled-back send went out")
	}

	err = app.RunInTransaction(func(tx core.App) error {
		_, err := bm.Send("welcome", SendInput{To: "a@example.test", Key: "k", App: tx})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if app.TestMailer.TotalSend() != 1 {
		t.Fatal("a committed send didn't go out")
	}

	// from JS: part of the transaction it's called in
	vm := jsVM(t, func(rt js.Runtime) {
		BindJS(app, rt)
		_ = rt.Set("$app", app)
	})
	v, err := vm.RunString(`
		let inside
		try {
			$app.runInTransaction((txApp) => {
				inside = $bulkmail.send("welcome", { to: "js@example.test" })
				throw new Error("rollback")
			})
		} catch (_) {}
		inside.queued
	`)
	if err != nil || v.String() != "1" {
		t.Fatalf("js: %v %v", v, err)
	}
	if n := len(templateSends(t, app, tpl.Id)); n != 1 {
		t.Fatalf("js rollback kept %d sends", n-1)
	}

	// the suppression calls are part of it too
	if _, err := bm.Suppress("was@example.test", ReasonManual, "test", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`
		try {
			$app.runInTransaction(() => {
				$bulkmail.suppress("a@example.test")
				$bulkmail.unsubscribe("b@example.test")
				$bulkmail.unsuppress("was@example.test")
				const is = ["a", "b", "was"].map((n) => $bulkmail.isSuppressed(n + "@example.test")).join()
				throw new Error(is === "true,true,false" ? "rollback" : "in the transaction: " + is)
			})
		} catch (err) { if (!String(err).includes("rollback")) throw err }
	`); err != nil {
		t.Fatal(err)
	}
	for email, want := range map[string]bool{"a@example.test": false, "b@example.test": false, "was@example.test": true} {
		if got, err := bm.IsSuppressed(email); err != nil || got != want {
			t.Errorf("after the rollback, %s suppressed: %v %v", email, got, err)
		}
	}
}

// Suppressed addresses and whoever unsubscribed from the template's topic are skipped with a reason, when queued
// and again at send time. Footer, List-Unsubscribe (carrying the template's topic) and List-Id are the campaigns'.
func TestSendChecksAndFooter(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	tp := newTopic(t, bm, "Event news")
	other := newTopic(t, bm, "Sponsors")
	tpl := newMailTemplate(t, app, map[string]any{"transactional": false, "topic": tp.Id})

	if _, err := bm.Suppress("sup@example.test", ReasonBounced, "test", ""); err != nil {
		t.Fatal(err)
	}
	if err := bm.UnsubscribeFromTopic("out@example.test", tp.Id, "", "test"); err != nil {
		t.Fatal(err)
	}
	if err := bm.UnsubscribeFromTopic("in@example.test", other.Id, "", "test"); err != nil {
		t.Fatal(err)
	}
	res, err := bm.Send("welcome", SendInput{To: []string{"sup@example.test", "out@example.test", "in@example.test", "late@example.test"}})
	if err != nil || res.Queued != 2 || res.Skipped != 2 {
		t.Fatalf("send: %+v %v", res, err)
	}
	// unsubscribed after queueing: skipped at send time
	if err := bm.UnsubscribeFromTopic("late@example.test", tp.Id, "", "test"); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	reasons := map[string]string{}
	for _, r := range templateSends(t, app, tpl.Id) {
		reasons[r.GetString("email")] = r.GetString("status") + ":" + r.GetString("reason")
	}
	want := map[string]string{
		"sup@example.test": "skipped:suppressed", "out@example.test": "skipped:" + reasonTopicUnsubscribed,
		"in@example.test": "sent:", "late@example.test": "skipped:" + reasonTopicUnsubscribed,
	}
	for e, w := range want {
		if reasons[e] != w {
			t.Errorf("%s: %q, want %q", e, reasons[e], w)
		}
	}

	msg := app.TestMailer.LastMessage()
	unsub := strings.Trim(msg.Headers["List-Unsubscribe"], "<>")
	if unsub == "" || !strings.Contains(msg.Headers["List-Id"], "event-news.app.test") ||
		!strings.Contains(msg.HTML, "1 Main St, Town") || !strings.Contains(msg.HTML, "Unsubscribe") {
		t.Fatalf("footer/headers: %v\n%s", msg.Headers, msg.HTML)
	}
	// the link unsubscribes from the template's topic only
	tok := unsub[strings.Index(unsub, "t=")+2:]
	tok = strings.ReplaceAll(strings.ReplaceAll(tok, "%3D", "="), "%2B", "+")
	email, id, err := bm.ParseUnsubscribeToken(tok)
	if err != nil || email != "in@example.test" || id != tpl.Id {
		t.Fatalf("token: %s %s %v", email, id, err)
	}
	if topic := bm.topicOf(id); topic == nil || topic.Id != tp.Id {
		t.Fatal("the link doesn't carry the template's topic")
	}
}

// A template that isn't transactional needs the postal address to send, and waits while bounce reporting is
// unverified; a transactional one needs neither. Pause holds the sends until unpaused.
func TestSendGates(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	tp := newTopic(t, bm, "News")
	news := newMailTemplate(t, app, map[string]any{"name": "news", "transactional": false, "topic": tp.Id})
	newMailTemplate(t, app, nil) // welcome, transactional

	s, _ := bm.Settings()
	s.PostalAddress = ""
	if err := bm.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if _, err := bm.Send("news", SendInput{To: "a@example.test"}); !errors.Is(err, errNoPostal) {
		t.Fatalf("no postal address: %v", err)
	}
	if _, err := bm.Send("welcome", SendInput{To: "a@example.test"}); err != nil {
		t.Fatalf("transactional without postal: %v", err)
	}
	drain(t, bm)
	if app.TestMailer.TotalSend() != 1 {
		t.Fatal("transactional didn't send")
	}

	// bounce reporting unverified: queued, waits
	s.PostalAddress = "1 Main St"
	s.SendWithoutReporting = false
	if err := bm.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if _, err := bm.Send("news", SendInput{To: "b@example.test"}); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if app.TestMailer.TotalSend() != 1 {
		t.Fatal("sent without bounce reporting")
	}
	s.SendWithoutReporting = true
	if err := bm.SaveSettings(s); err != nil {
		t.Fatal(err)
	}

	// paused: queued, waits; unpaused: sends
	if _, err := bm.SetTemplatePaused("news", true, ""); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if app.TestMailer.TotalSend() != 1 {
		t.Fatal("a paused template sent")
	}
	if _, err := bm.SetTemplatePaused(news.Id, false, ""); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if app.TestMailer.TotalSend() != 2 {
		t.Fatal("unpausing didn't send")
	}

	// no bulk mail allowed
	_, none := newApp(t, Config{Daily: NoBulkMail})
	if _, err := none.Send("welcome", SendInput{To: "a@example.test"}); !errors.Is(err, errNotAllowed) {
		t.Fatalf("NoBulkMail: %v", err)
	}
}

// Template sends go ahead of a running campaign's rows.
func TestTemplateSendsGoFirst(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	newMailTemplate(t, app, nil)
	tp := newTopic(t, bm, "News")
	c := newCampaign(t, app, map[string]any{"topic": tp.Id})
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	if _, err := bm.Step(); err != nil { // one campaign message
		t.Fatal(err)
	}
	if _, err := bm.Send("welcome", SendInput{To: "first@example.test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := bm.Step(); err != nil {
		t.Fatal(err)
	}
	if got := sentTo(app); len(got) != 2 || got[1] != "first@example.test" {
		t.Fatalf("sent to %v", got)
	}
	drain(t, bm)
	if c, _ = bm.campaign(c.Id); c.GetString("status") != StatusDone {
		t.Fatalf("campaign %s", c.GetString("status"))
	}
	// both count toward the daily limit
	if _, _, sent, _ := bm.Limits(); sent != app.TestMailer.TotalSend() {
		t.Fatalf("sent today %d, mailer %d", sent, app.TestMailer.TotalSend())
	}
}

// Preview and Send test render for a record, an address or a stand-in, and write no sends.
func TestTemplatePreviewAndTest(t *testing.T) {
	app, bm := newApp(t, Config{})
	tpl := newMailTemplate(t, app, nil)
	users := verifiedUsers(t, app)

	msg, err := bm.PreviewTemplate("welcome", map[string]any{"collection": "users", "id": users[0].Id}, nil)
	if err != nil || msg.Subject != "Welcome "+users[0].GetString("name") {
		t.Fatalf("preview: %v %v", msg, err)
	}
	if msg, err := bm.PreviewTemplate("welcome", "", map[string]any{"greeting": "Yo"}); err != nil ||
		msg.To[0].Address != "someone@example.com" || !strings.Contains(msg.HTML, "Yo") {
		t.Fatalf("stand-in: %v %v", msg, err)
	}
	if err := bm.TestTemplate("welcome", "me@example.test", users[0]); err != nil {
		t.Fatal(err)
	}
	if m := app.TestMailer.LastMessage(); m.To[0].Address != "me@example.test" || !strings.HasPrefix(m.Subject, "[TEST] ") {
		t.Fatalf("test: %v %s", m.To, m.Subject)
	}
	if len(templateSends(t, app, tpl.Id)) != 0 {
		t.Fatal("a test wrote sends")
	}
}

// $bulkmail.send and the bulkmail/v1 send op.
func TestSendFromJSAndHTTP(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	tpl := newMailTemplate(t, app, nil)
	users := verifiedUsers(t, app)

	vm := jsVM(t, func(rt js.Runtime) {
		BindJS(app, rt)
		_ = rt.Set("$app", app)
	})
	v, err := vm.RunString(`
		const user = $app.findRecordById("users", "` + users[0].Id + `")
		const a = $bulkmail.send("welcome", { to: user, key: user.id, vars: { greeting: "JS" }, hold: "1m" })
		const b = $bulkmail.send("welcome", { to: [user, { collection: "users", filter: "id = {:id}", params: { id: user.id } }], key: user.id });
		[a.queued, a.skipped, b.queued, b.skipped].join(",")
	`)
	if err != nil || v.String() != "1,0,0,1" {
		t.Fatalf("js: %v %v", v, err)
	}
	if rows := templateSends(t, app, tpl.Id); len(rows) != 1 || rows[0].GetString("status") != SendHeld ||
		!strings.Contains(rows[0].GetString("vars"), "JS") {
		t.Fatalf("js rows: %v", rows)
	}

	factory := func(testing.TB) *tests.TestApp { return app }
	for _, sc := range []tests.ApiScenario{
		{
			Name: "send as superuser", Method: http.MethodPost, URL: "/api/_c/bulkmail/v1/send",
			Body:           strings.NewReader(`{"template":"welcome","to":["x@example.test",{"collection":"users","id":"` + users[1].Id + `"}],"key":"h"}`),
			Headers:        map[string]string{"Authorization": superuserToken},
			ExpectedStatus: 200, ExpectedContent: []string{`"queued":2`, `"skipped":0`}, TestAppFactory: factory,
		},
		{
			Name: "send without auth", Method: http.MethodPost, URL: "/api/_c/bulkmail/v1/send",
			Body:           strings.NewReader(`{"template":"welcome","to":"y@example.test"}`),
			ExpectedStatus: 401, ExpectedContent: []string{`"unauthorized"`}, TestAppFactory: factory,
		},
	} {
		sc.DisableTestAppCleanup = true
		sc.Test(t)
	}
	bm.StopSender()
}

// The migration turns a triggered campaign (status template) into a mail template with the same id and drops the
// trigger fields from campaigns.
func TestMigrationConvertsTriggeredCampaigns(t *testing.T) {
	app, bm := newApp(t, Config{})
	tp := newTopic(t, bm, "Speakers")

	// back to how 5b9ac1cd8 left an app: no mail template collections, campaigns with the trigger fields
	if err := dropMailTemplates(app); err != nil {
		t.Fatal(err)
	}
	if _, err := app.DB().Delete(extkit.MigrationsTable, dbx.HashExp{"extension": Name}).Execute(); err != nil {
		t.Fatal(err)
	}
	col, _ := app.FindCollectionByNameOrId(CampaignsId)
	st := col.Fields.GetByName("status").(*core.SelectField)
	st.Values = append(st.Values, "template")
	col.Fields.Add(&core.TextField{Id: "bmc_template_of", Name: "template_of", Max: 100},
		&core.TextField{Id: "bmc_trigger_key", Name: "trigger_key", Max: 300})
	col.AddIndex("idx_bulkmail_campaigns_trigger", true, "template_of, trigger_key", "trigger_key != ''")
	if err := app.Save(col); err != nil {
		t.Fatal(err)
	}
	old := newCampaign(t, app, map[string]any{"name": "speaker-added", "status": "template", "topic": tp.Id,
		"subject": "{{name}} speaks"})
	run := newCampaign(t, app, map[string]any{"name": "speaker-added · t1", "status": StatusDone,
		"template_of": old.Id, "trigger_key": "t1", "finished_at": types.NowDateTime()})

	if err := EnsureSchema(app); err != nil {
		t.Fatal(err)
	}
	tpl, err := app.FindRecordById(TemplatesId, old.Id)
	if err != nil {
		t.Fatalf("not converted: %v", err)
	}
	if tpl.GetString("name") != "speaker-added" || tpl.GetString("topic") != tp.Id || tpl.GetString("subject") != "{{name}} speaks" ||
		!strings.Contains(tpl.GetString("vars"), "Cheers") {
		t.Fatalf("template: %v", tpl.FieldsData())
	}
	if _, err := app.FindRecordById(CampaignsId, old.Id); err == nil {
		t.Fatal("the template campaign is still there")
	}
	if _, err := app.FindRecordById(CampaignsId, run.Id); err != nil {
		t.Fatal("a run was lost")
	}
	col, _ = app.FindCollectionByNameOrId(CampaignsId)
	if col.Fields.GetByName("template_of") != nil || col.Fields.GetByName("trigger_key") != nil ||
		col.GetIndex("idx_bulkmail_campaigns_trigger") != "" ||
		strings.Contains(strings.Join(col.Fields.GetByName("status").(*core.SelectField).Values, ","), "template") {
		t.Fatalf("campaigns still have trigger fields: %v", col.Fields.FieldNames())
	}
	if err := EnsureSchema(app); err != nil { // and again: nothing to do
		t.Fatal(err)
	}
}
