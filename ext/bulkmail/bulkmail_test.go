package bulkmail

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/textproto"
	"strings"
	"sync"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/mailer"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	feedbackv1 "pocketone.dev/ext/contracts/mail/feedback/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
)

const superuserToken = "eyJhbGciOiJIUzI1NiJ9.eyJpZCI6InN5d2JoZWNuaDQ2cmhtMCIsInR5cGUiOiJhdXRoIiwiY29sbGVjdGlvbklkIjoicGJjXzMxNDI2MzU4MjMiLCJleHAiOjI1MjQ2MDQ0NjEsInJlZnJlc2hhYmxlIjp0cnVlfQ.UXgO3j-0BumcugrFjbd7j0M4MQvbrLggLlcu_YNGjoY"

func newApp(t *testing.T, cfg Config, before ...func(*tests.TestApp)) (*tests.TestApp, *BulkMail) {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	app.Settings().Meta.AppURL = "https://app.test"
	app.Settings().Meta.SenderAddress = "news@app.test"
	for _, f := range before {
		f(app)
	}
	extkit.MustRegister(app, kv.New())
	bm, err := Register(app, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := EnsureSchema(app); err != nil { // the test app is already bootstrapped
		t.Fatal(err)
	}
	if bm != nil { // bulk mail that isn't transactional refuses to send without a postal address
		s, err := bm.Settings()
		if err != nil {
			t.Fatal(err)
		}
		s.PostalAddress = "1 Main St, Town"
		s.SendWithoutReporting = true // TestBounceReportingGate checks the gate
		if err := bm.SaveSettings(s); err != nil {
			t.Fatal(err)
		}
	}
	return app, bm
}

func newCampaign(t *testing.T, app core.App, fields map[string]any) *core.Record {
	t.Helper()
	col, err := app.FindCollectionByNameOrId(CampaignsCollection)
	if err != nil {
		t.Fatal(err)
	}
	c := core.NewRecord(col)
	c.Set("name", "Test")
	c.Set("status", StatusDraft)
	c.Set("subject", "Hi {{record.name}}")
	c.Set("html", "<p>Hello {{record.name}}{{if record.verified}}, verified{{end}}. {{greeting}}</p>")
	c.Set("audience", map[string]any{"collection": "users", "filter": "verified = true"})
	c.Set("vars", map[string]any{"greeting": "Cheers"})
	// every campaign that isn't transactional needs a topic to send
	if _, ok := fields["topic"]; !ok {
		c.Set("topic", testTopic(t, app).Id)
	}
	for k, v := range fields {
		c.Set(k, v)
	}
	if err := app.Save(c); err != nil {
		t.Fatal(err)
	}
	return c
}

// testTopic returns the "News" topic, creating it the first time.
func testTopic(t *testing.T, app core.App) *core.Record {
	t.Helper()
	if tp, err := app.FindFirstRecordByData(TopicsId, "name", "News"); err == nil {
		return tp
	}
	col, err := app.FindCollectionByNameOrId(TopicsId)
	if err != nil {
		t.Fatal(err)
	}
	tp := core.NewRecord(col)
	tp.Set("name", "News")
	if err := app.Save(tp); err != nil {
		t.Fatal(err)
	}
	return tp
}

// newTestRun gives c a run (its next number) with this status, as the engine would.
func newTestRun(t *testing.T, app core.App, c *core.Record, status string) *core.Record {
	t.Helper()
	col, err := app.FindCollectionByNameOrId(RunsId)
	if err != nil {
		t.Fatal(err)
	}
	runs, _ := runsIn(app, c.Id)
	run := core.NewRecord(col)
	run.Set("campaign", c.Id)
	run.Set("n", len(runs)+1)
	run.Set("status", status)
	if status != StatusScheduled {
		run.Set("started_at", time.Now().UTC())
	}
	if err := app.Save(run); err != nil {
		t.Fatal(err)
	}
	if err := syncCampaign(app, c.Id); err != nil {
		t.Fatal(err)
	}
	return run
}

// drain runs the sender until it has nothing left to do right now.
func drain(t *testing.T, bm *BulkMail) {
	t.Helper()
	for i := 0; i < 1000; i++ {
		wait, err := bm.Step()
		if err != nil {
			t.Fatal(err)
		}
		if wait >= idleTick {
			return
		}
	}
	t.Fatal("sender didn't settle")
}

func verifiedUsers(t *testing.T, app core.App) []*core.Record {
	recs, err := app.FindRecordsByFilter("users", "verified = true", "id", 0, 0)
	if err != nil || len(recs) < 2 {
		t.Fatalf("test data needs at least 2 verified users: %v (%d)", err, len(recs))
	}
	return recs
}

func TestSchemaIsIdempotentAndAcceptsLegacyCreation(t *testing.T) {
	app, _ := newApp(t, Config{})

	if err := EnsureSchema(app); err != nil {
		t.Fatalf("second run: %v", err)
	}

	// what the legacy mothership's JS migration does: create the collections from their JSON (the mail template
	// collections come from the extension's migration, so they go first and are made again after)
	if err := dropMailTemplates(app); err != nil {
		t.Fatal(err)
	}
	if _, err := app.DB().Delete(extkit.MigrationsTable, dbx.HashExp{"extension": Name}).Execute(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{UnsubscribesId, SendsId, RunsId, SuppressionsId, CampaignsId, TopicsId} {
		col, _ := app.FindCollectionByNameOrId(c)
		col.System = false // system collections can't be deleted
		if err := app.SaveNoValidate(col); err != nil {
			t.Fatal(err)
		}
		if err := app.Delete(col); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ := json.Marshal(Collections())
	var defs []map[string]any
	_ = json.Unmarshal(raw, &defs)
	for _, d := range defs {
		b, _ := json.Marshal(d)
		col := &core.Collection{}
		if err := json.Unmarshal(b, col); err != nil {
			t.Fatal(err)
		}
		if err := app.Save(col); err != nil {
			t.Fatalf("create %s from JSON: %v", d["name"], err)
		}
	}
	if err := EnsureSchema(app); err != nil {
		t.Fatalf("after legacy-style creation: %v", err)
	}

	// a collection with the right name but another id is refused, not silently duplicated
	col, _ := app.FindCollectionByNameOrId(SuppressionsId)
	col.System = false
	_ = app.SaveNoValidate(col)
	_ = app.Delete(col)
	other := core.NewBaseCollection(SuppressionsCollection, "pbc_other_id")
	if err := app.Save(other); err != nil {
		t.Fatal(err)
	}
	if err := EnsureSchema(app); err == nil || !strings.Contains(err.Error(), "pbc_other_id") {
		t.Fatalf("expected an id mismatch error, got %v", err)
	}
}

func TestLegacyJSMigrationCompiles(t *testing.T) {
	src, err := LegacyJSMigration()
	if err != nil {
		t.Fatal(err)
	}
	vm := jsVM(t, func(js.Runtime) {})
	if _, err := vm.RunString("(function () {\n" + src + "\n})"); err != nil {
		t.Fatalf("invalid JS: %v", err)
	}
	for _, id := range []string{CampaignsId, RunsId, SendsId, SuppressionsId, "bms_campaign", "bms_run", "idx_bulkmail_sends_run"} {
		if !strings.Contains(src, id) {
			t.Errorf("migration lacks %s", id)
		}
	}
}

func TestTemplates(t *testing.T) {
	data := map[string]any{
		"record": map[string]any{"name": "<Ann>", "has_sftp": true, "plan": ""},
		"promo":  "X",
	}
	cases := []struct{ src, want string }{
		{"Hi {{record.name}}", "Hi &lt;Ann&gt;"},
		{"{{if record.has_sftp}}A{{else}}B{{end}}", "A"},
		{"{{if record.plan}}A{{else}}B{{end}}", "B"},
		{"{{if !record.plan}}free{{end}}", "free"},
		{"{{if record.has_sftp}}{{if promo}}{{promo}}{{end}}{{end}}", "X"},
		{"{{ missing.path }}|", "|"},
	}
	for _, c := range cases {
		got, err := renderTemplate(c.src, data, true)
		if err != nil || got != c.want {
			t.Errorf("%q: got %q, %v; want %q", c.src, got, err, c.want)
		}
	}
	if got, _ := renderTemplate("{{record.name}}", data, false); got != "<Ann>" {
		t.Errorf("unescaped: %q", got)
	}
	for _, bad := range []string{"{{if x}}", "{{end}}", "{{else}}", "{{a b}}", "{{if x}}{{else}}{{else}}{{end}}"} {
		if _, err := parseTemplate(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
	if got := ConvertLegacyTemplate("Hi {$name}, {$count} left"); got != "Hi {{name}}, {{count}} left" {
		t.Errorf("legacy: %q", got)
	}
}

func TestCampaignSendsOncePerAddressAndHonorsSuppressions(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	users := verifiedUsers(t, app)

	suppressed := users[0].Email()
	if _, err := bm.Suppress(suppressed, ReasonUnsubscribed, "test", ""); err != nil {
		t.Fatal(err)
	}

	c := newCampaign(t, app, nil)
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)

	c, _ = bm.campaign(c.Id)
	if c.GetString("status") != StatusDone {
		t.Fatalf("status %s (%s)", c.GetString("status"), c.GetString("status_reason"))
	}
	want := len(users) - 1
	if c.GetInt("sent") != want || c.GetInt("skipped") != 1 || c.GetInt("queued") != 0 {
		t.Fatalf("counters sent=%d skipped=%d queued=%d, want sent=%d skipped=1",
			c.GetInt("sent"), c.GetInt("skipped"), c.GetInt("queued"), want)
	}
	if n := app.TestMailer.TotalSend(); n != want {
		t.Fatalf("mailer got %d messages, want %d", n, want)
	}

	msg := app.TestMailer.LastMessage()
	if msg.Headers["List-Unsubscribe-Post"] != "List-Unsubscribe=One-Click" ||
		!strings.HasPrefix(msg.Headers["List-Unsubscribe"], "<https://app.test/api/_c/mail.suppression/v1/unsubscribe?t=") {
		t.Fatalf("headers: %v", msg.Headers)
	}
	if !strings.Contains(msg.HTML, ", verified") || !strings.Contains(msg.HTML, "Cheers") ||
		!strings.Contains(msg.HTML, "Unsubscribe</a>") {
		t.Fatalf("html: %s", msg.HTML)
	}
	for _, m := range app.TestMailer.Messages() {
		if m.To[0].Address == suppressed {
			t.Fatal("mailed a suppressed address")
		}
	}

	// starting again only mails new matches: none
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if n := app.TestMailer.TotalSend(); n != want {
		t.Fatalf("re-run mailed again: %d", n)
	}
}

// A transactional campaign (an account notice) has no unsubscribe footer or List-Unsubscribe headers, and still
// mails an address that unsubscribed; bounced, complained and manually suppressed addresses are still skipped. The
// next run of a repeating one stays transactional.
func TestTransactionalCampaign(t *testing.T) {
	for _, c := range []struct {
		reason        string
		transactional bool
		want          bool
	}{
		{ReasonUnsubscribed, false, true}, {ReasonUnsubscribed, true, false},
		{ReasonBounced, true, true}, {ReasonComplained, true, true}, {ReasonManual, true, true}, {"", true, true},
	} {
		if got := suppresses(true, c.reason, c.transactional); got != c.want {
			t.Errorf("suppresses(%q, transactional %v) = %v", c.reason, c.transactional, got)
		}
	}

	app, bm := newApp(t, Config{Rate: 1000})
	users := verifiedUsers(t, app)
	unsubscribed, bounced := NormalizeEmail(users[0].Email()), NormalizeEmail(users[1].Email())
	if _, err := bm.Suppress(unsubscribed, ReasonUnsubscribed, "test", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := bm.Suppress(bounced, ReasonBounced, "test", ""); err != nil {
		t.Fatal(err)
	}

	a := Audience{Collection: "users", Filter: "verified = true", EmailField: "email"}
	if n, sup, _, err := bm.CountAudience(a, 0, true, ""); err != nil || n != len(users)-1 || sup != 1 {
		t.Fatalf("transactional count %d suppressed %d (%v), want %d and 1", n, sup, err, len(users)-1)
	}
	if n, sup, _, err := bm.CountAudience(a, 0, false, ""); err != nil || n != len(users)-2 || sup != 2 {
		t.Fatalf("marketing count %d suppressed %d (%v)", n, sup, err)
	}
	if !bm.suppressedNow(unsubscribed, false) || bm.suppressedNow(unsubscribed, true) || !bm.suppressedNow(bounced, true) {
		t.Fatal("suppressedNow doesn't follow the campaign kind")
	}

	c := newCampaign(t, app, map[string]any{"transactional": true, "repeat_days": 7})
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	c, _ = bm.campaign(c.Id)
	if want := len(users) - 1; c.GetInt("sent") != want || c.GetInt("skipped") != 1 {
		t.Fatalf("sent=%d skipped=%d, want sent=%d skipped=1", c.GetInt("sent"), c.GetInt("skipped"), want)
	}
	got := false
	for _, m := range app.TestMailer.Messages() {
		if _, ok := m.Headers["List-Unsubscribe"]; ok || m.Headers["List-Unsubscribe-Post"] != "" {
			t.Fatalf("transactional message has List-Unsubscribe headers: %v", m.Headers)
		}
		if strings.Contains(m.HTML, "Unsubscribe") || strings.Contains(m.Text, "Unsubscribe") {
			t.Fatalf("transactional message has an unsubscribe footer: %s", m.HTML)
		}
		if m.Headers["Message-ID"] == "" || m.Headers["X-Bulkmail-Campaign"] != c.Id {
			t.Fatalf("headers: %v", m.Headers)
		}
		if m.To[0].Address == bounced {
			t.Fatal("mailed a bounced address")
		}
		if m.To[0].Address == unsubscribed {
			got = true
		}
	}
	if !got {
		t.Fatal("the unsubscribed address didn't get the transactional message")
	}
	if runs, err := bm.runsOf(c.Id); err != nil || len(runs) != 2 || runs[1].GetString("status") != StatusScheduled {
		t.Fatalf("next run not scheduled: %d runs, %v", len(runs), err)
	}
}

func TestStartLimitQueuesInSteps(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	users := verifiedUsers(t, app)
	c := newCampaign(t, app, nil)
	if _, err := bm.StartLimit(c.Id, 1); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if n := app.TestMailer.TotalSend(); n != 1 {
		t.Fatalf("limit 1: sent %d", n)
	}
	if _, err := bm.StartLimit(c.Id, 0); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if n := app.TestMailer.TotalSend(); n != len(users) {
		t.Fatalf("rest: sent %d, want %d", n, len(users))
	}
}

type failingMailer struct{ err error }

func (f failingMailer) Send(*mailer.Message) error { return f.err }

func TestFailuresRetryThenFailAndBrake(t *testing.T) {
	var mailErr error
	app, bm := newApp(t, Config{Rate: 1000, Mailer: func(core.App) mailer.Mailer { return failingMailer{mailErr} }})

	// permanent (5xx): fails at once
	mailErr = &textproto.Error{Code: 550, Msg: "no such user"}
	c := newCampaign(t, app, nil)
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	c, _ = bm.campaign(c.Id)
	if c.GetInt("failed") == 0 || c.GetInt("sent") != 0 || c.GetString("status") != StatusDone {
		t.Fatalf("permanent: failed=%d status=%s", c.GetInt("failed"), c.GetString("status"))
	}

	// temporary: stays queued with a retry time
	mailErr = errors.New("connection reset")
	c2 := newCampaign(t, app, nil)
	if _, err := bm.Start(c2.Id); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	sends, _ := app.FindRecordsByFilter(SendsId, "campaign = {:c}", "", 0, 0, map[string]any{"c": c2.Id})
	for _, s := range sends {
		if s.GetString("status") != SendQueued || s.GetInt("attempts") != 1 || s.GetDateTime("retry_at").IsZero() {
			t.Fatalf("temporary: %s attempts=%d retry=%v", s.GetString("status"), s.GetInt("attempts"), s.Get("retry_at"))
		}
	}
	c2, _ = bm.campaign(c2.Id)
	if c2.GetString("status") != StatusSending {
		t.Fatalf("temporary: campaign %s", c2.GetString("status"))
	}

	// brake: >5% failures after 100 sends pauses the campaign
	c3 := newCampaign(t, app, nil)
	run3 := newTestRun(t, app, c3, StatusSending)
	sendsCol, _ := app.FindCollectionByNameOrId(SendsId)
	s := core.NewRecord(sendsCol)
	s.Set("campaign", c3.Id)
	s.Set("run", run3.Id)
	s.Set("email", "x@y.test")
	s.Set("status", SendFailed)
	_ = app.Save(s)
	// counters come from the ledger, so fake 100+ ledger rows
	for i := 0; i < 104; i++ {
		r := core.NewRecord(sendsCol)
		r.Set("campaign", c3.Id)
		r.Set("run", run3.Id)
		r.Set("email", "f"+string(rune('a'+i%26))+strings.Repeat("x", i/26)+"@y.test")
		r.Set("status", SendFailed)
		if err := app.Save(r); err != nil {
			t.Fatal(err)
		}
	}
	bm.saveSend(run3, s)
	c3, _ = bm.campaign(c3.Id)
	if c3.GetString("status") != StatusPaused || !strings.Contains(c3.GetString("status_reason"), "automatically") {
		t.Fatalf("brake: %s %q", c3.GetString("status"), c3.GetString("status_reason"))
	}
}

func TestDailyLimitAndNoBulkMail(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000, Daily: 1})
	c := newCampaign(t, app, nil)
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if n := app.TestMailer.TotalSend(); n != 1 {
		t.Fatalf("daily 1: sent %d", n)
	}
	c, _ = bm.campaign(c.Id)
	if c.GetString("status") != StatusSending || !strings.HasPrefix(c.GetString("status_reason"), "Daily limit") {
		t.Fatalf("daily: %s %q", c.GetString("status"), c.GetString("status_reason"))
	}

	// a limit that was set holds with the app's own SMTP server too
	app.Settings().SMTP.Enabled = true
	drain(t, bm)
	if _, daily, _, _ := bm.Limits(); daily != 1 || app.TestMailer.TotalSend() != 1 {
		t.Fatalf("daily 1 with SMTP: limit %d, sent %d", daily, app.TestMailer.TotalSend())
	}

	app2, bm2 := newApp(t, Config{Daily: NoBulkMail})
	app2.Settings().SMTP.Enabled = true
	c2 := newCampaign(t, app2, nil)
	if _, err := bm2.Start(c2.Id); !errors.Is(err, errNotAllowed) {
		t.Fatalf("NoBulkMail: %v", err)
	}
}

func TestDefaultDailyLimitIsOffWithOwnSMTP(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	c := newCampaign(t, app, nil)
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	// the app already sent the default limit today
	_, err := app.DB().NewQuery(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < 5000)
		INSERT INTO ` + TemplateSendsCollection + ` (id, status, sent_at) SELECT 'old' || i, 'sent', {:now} FROM n`).
		Bind(dbx.Params{"now": time.Now().UTC().Format(types.DefaultDateLayout)}).Execute()
	if err != nil {
		t.Fatal(err)
	}

	drain(t, bm)
	c, _ = bm.campaign(c.Id)
	if _, daily, _, _ := bm.Limits(); daily != defaultDaily || app.TestMailer.TotalSend() != 0 || !strings.HasPrefix(c.GetString("status_reason"), "Daily limit of 5000") {
		t.Fatalf("SMTP off: limit %d, sent %d, %q", daily, app.TestMailer.TotalSend(), c.GetString("status_reason"))
	}

	// turning SMTP on lets the same campaign go on
	app.Settings().SMTP.Enabled = true
	drain(t, bm)
	c, _ = bm.campaign(c.Id)
	if _, daily, _, _ := bm.Limits(); daily != 0 || app.TestMailer.TotalSend() == 0 || c.GetString("status") != StatusDone || c.GetString("status_reason") != "" {
		t.Fatalf("SMTP on: limit %d, sent %d, %s %q", daily, app.TestMailer.TotalSend(), c.GetString("status"), c.GetString("status_reason"))
	}

	// a mailer the host supplies isn't the app's own SMTP server
	app2, bm2 := newApp(t, Config{Mailer: func(a core.App) mailer.Mailer { return a.NewMailClient() }})
	app2.Settings().SMTP.Enabled = true
	if _, daily, _, _ := bm2.Limits(); daily != defaultDaily {
		t.Fatalf("host mailer: limit %d", daily)
	}
}

func TestScheduledCampaignStartsWhenDue(t *testing.T) {
	now := time.Now().UTC()
	clock := now
	app, bm := newApp(t, Config{Rate: 1000, Now: func() time.Time { return clock }})
	c := newCampaign(t, app, map[string]any{"scheduled_at": now.Add(time.Hour)})
	if c2, err := bm.Start(c.Id); err != nil || c2.GetString("status") != StatusScheduled {
		t.Fatalf("schedule: %v", err)
	}
	drain(t, bm)
	if app.TestMailer.TotalSend() != 0 {
		t.Fatal("sent before scheduled_at")
	}
	clock = now.Add(2 * time.Hour)
	drain(t, bm)
	if app.TestMailer.TotalSend() == 0 {
		t.Fatal("didn't send after scheduled_at")
	}
}

func TestSQLAudienceIsReadOnly(t *testing.T) {
	app, bm := newApp(t, Config{})
	users := verifiedUsers(t, app)

	n, _, _, err := bm.CountAudience(Audience{SQL: "SELECT email, id FROM users WHERE verified = 1"}, 5, false, "")
	if err != nil || n != len(users) {
		t.Fatalf("count %d, %v", n, err)
	}
	for _, q := range []string{
		"DELETE FROM users",
		"SELECT 1; DELETE FROM users",
		"WITH x AS (SELECT 1) DELETE FROM users",
		"SELECT email FROM users WHERE id IN (SELECT id FROM users) RETURNING id",
	} {
		if _, err := bm.QueryReadOnly(q); err == nil {
			t.Errorf("%q should be refused", q)
		}
	}
	var count int
	_ = app.DB().Select("COUNT(*)").From("users").Row(&count)
	if count == 0 {
		t.Fatal("users were deleted")
	}
	// the connection is writable again afterwards
	if _, err := bm.Suppress("after@sql.test", ReasonManual, "test", ""); err != nil {
		t.Fatalf("write after read-only query: %v", err)
	}
}

func TestUnsubscribeLinks(t *testing.T) {
	app, bm := newApp(t, Config{})
	var hooked []string
	bm.OnUnsubscribe.BindFunc(func(e *SuppressEvent) error {
		hooked = append(hooked, e.Email+"/"+e.Source)
		return e.Next()
	})
	token := bm.UnsubscribeToken("Ann@Example.test", "camp1")
	if email, camp, err := bm.ParseUnsubscribeToken(token); err != nil || email != "ann@example.test" || camp != "camp1" {
		t.Fatalf("parse: %s %s %v", email, camp, err)
	}
	if _, _, err := bm.ParseUnsubscribeToken(token[:len(token)-2] + "xx"); err == nil {
		t.Fatal("tampered token accepted")
	}

	factory := func(testing.TB) *tests.TestApp { return app }
	scenarios := []tests.ApiScenario{
		{
			Name: "GET shows a confirmation and doesn't unsubscribe", Method: http.MethodGet,
			URL: "/api/_c/mail.suppression/v1/unsubscribe?t=" + token, ExpectedStatus: 200,
			ExpectedContent: []string{"Stop sending", "ann@example.test", `method="post"`},
			TestAppFactory:  factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				if s, _ := bm.IsSuppressed("ann@example.test"); s {
					t.Fatal("GET unsubscribed")
				}
			},
		},
		{
			Name: "one-click POST unsubscribes", Method: http.MethodPost,
			URL:            "/api/_c/mail.suppression/v1/unsubscribe?t=" + token,
			Body:           strings.NewReader("List-Unsubscribe=One-Click"),
			Headers:        map[string]string{"Content-Type": "application/x-www-form-urlencoded"},
			ExpectedStatus: 200, ExpectedContent: []string{"won't receive"},
			TestAppFactory: factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				if s, _ := bm.IsSuppressed("ann@example.test"); !s {
					t.Fatal("not suppressed")
				}
				if len(hooked) != 1 || hooked[0] != "ann@example.test/one-click" {
					t.Fatalf("hook: %v", hooked)
				}
			},
		},
		{
			Name: "bad token", Method: http.MethodPost, URL: "/api/_c/mail.suppression/v1/unsubscribe?t=nope",
			ExpectedStatus: 400, ExpectedContent: []string{"isn't valid"}, TestAppFactory: factory,
		},
		{
			Name: "contract operations need a superuser", Method: http.MethodPost, URL: "/api/_c/bulkmail/v1/count",
			Body:           strings.NewReader(`{"audience":{"collection":"users"}}`),
			ExpectedStatus: 401, ExpectedContent: []string{`"code":"unauthorized"`}, TestAppFactory: factory,
		},
	}
	for _, s := range scenarios {
		s.DisableTestAppCleanup = true
		s.Test(t)
	}
	bm.StopSender()

	// settings/v1 section: never returns secrets
	raw, err := settingsSection{bm}.Get(context.Background())
	for _, want := range []string{`"secret":""`, `"daily":5000`, `"allowed":true`} {
		if err != nil || !strings.Contains(string(raw), want) {
			t.Fatalf("settings section: %s %v (want %s)", raw, err, want)
		}
	}
}

func TestAudienceCountRoute(t *testing.T) {
	app, bm := newApp(t, Config{})
	users := verifiedUsers(t, app)
	factory := func(testing.TB) *tests.TestApp { return app }
	for _, sc := range []tests.ApiScenario{
		{
			Name: "audience count", Method: http.MethodPost, URL: "/api/_c/bulkmail/v1/count",
			Body:           strings.NewReader(`{"audience":{"collection":"users","filter":"verified = true"}}`),
			Headers:        map[string]string{"Authorization": superuserToken},
			ExpectedStatus: 200, ExpectedContent: []string{`"count":` + itoa(len(users))}, TestAppFactory: factory,
		},
	} {
		sc.DisableTestAppCleanup = true
		sc.Test(t)
	}
	bm.StopSender()
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// Feedback events from any mail provider suppress permanent bounces and complaints, credited to their campaign by
// the X-Bulkmail-Campaign header or the Message-ID; soft bounces suppress nobody.
func TestFeedbackEvents(t *testing.T) {
	app, bm := newApp(t, Config{})
	c := newCampaign(t, app, nil)
	sendsCol, _ := app.FindCollectionByNameOrId(SendsId)
	sent := core.NewRecord(sendsCol)
	sent.Set("campaign", c.Id)
	sent.Set("email", "byid@x.test")
	sent.Set("status", SendSent)
	sent.Set("message_id", "<bm.abc@app.test>")
	if err := app.Save(sent); err != nil {
		t.Fatal(err)
	}
	raise := func(ev *feedbackv1.Event) {
		t.Helper()
		ev.Source = "test"
		if err := feedbackv1.Raise(app, ev); err != nil {
			t.Fatal(err)
		}
	}
	hard := &feedbackv1.Event{Kind: feedbackv1.Bounce, Permanent: true, Email: "Gone@x.test"}
	hard.SetHeader("x-bulkmail-campaign", c.Id)
	raise(hard)
	raise(&feedbackv1.Event{Kind: feedbackv1.Bounce, Email: "full@x.test"})
	raise(&feedbackv1.Event{Kind: feedbackv1.Complaint, Email: "other@x.test", MessageID: "<bm.abc@app.test>"})

	for email, want := range map[string]string{"gone@x.test": ReasonBounced, "other@x.test": ReasonComplained} {
		rec, err := app.FindFirstRecordByData(SuppressionsId, "email", email)
		if err != nil || rec.GetString("reason") != want || rec.GetString("source") != "test" || rec.GetString("campaign") != c.Id {
			t.Fatalf("%s: %v %v", email, rec, err)
		}
	}
	if s, _ := bm.IsSuppressed("full@x.test"); s {
		t.Fatal("soft bounce suppressed")
	}
}

func TestJSBinds(t *testing.T) {
	app, _ := newApp(t, Config{})
	vm := jsVM(t, func(rt js.Runtime) { BindJS(app, rt) })
	v, err := vm.RunString(`
		$bulkmail.suppress("JS@x.test");
		const a = $bulkmail.isSuppressed("js@x.test");
		$bulkmail.unsuppress("js@x.test");
		const b = $bulkmail.isSuppressed("js@x.test");
		const c = $bulkmail.count({collection: "users", filter: "verified = true"}).count;
		const u = $bulkmail.unsubscribeURL("js@x.test", "c1");
		[a, b, c > 0, u.startsWith("https://app.test/api/_c/mail.suppression/v1/unsubscribe?t=")].join(",")
	`)
	if err != nil {
		t.Fatal(err)
	}
	if v.String() != "true,false,true,true" {
		t.Fatalf("got %s", v.String())
	}
	if _, err := vm.RunString(`$bulkmail.start("missing")`); err == nil {
		t.Fatal("expected an error for a missing campaign")
	}
}

func TestPreviewAndTestSend(t *testing.T) {
	app, bm := newApp(t, Config{})
	users := verifiedUsers(t, app)
	c := newCampaign(t, app, map[string]any{"test_to": "qa@app.test"})

	msg, err := bm.Preview(c.Id, users[1].Email())
	if err != nil || msg.To[0].Address != users[1].Email() {
		t.Fatalf("preview: %v", err)
	}
	if err := bm.Test(c.Id, ""); err != nil {
		t.Fatal(err)
	}
	last := app.TestMailer.LastMessage()
	if last.To[0].Address != "qa@app.test" || !strings.HasPrefix(last.Subject, "[TEST] ") {
		t.Fatalf("test send: %v %s", last.To, last.Subject)
	}
	var n int
	_ = app.DB().Select("COUNT(*)").From(SendsCollection).Row(&n)
	if n != 0 {
		t.Fatal("test send wrote ledger rows")
	}
}

func TestSuppressionRecordsAreNormalized(t *testing.T) {
	app, bm := newApp(t, Config{})
	col, err := app.FindCollectionByNameOrId(SuppressionsCollection)
	if err != nil {
		t.Fatal(err)
	}

	// a record saved like the dashboard's record form does it
	rec := core.NewRecord(col)
	rec.Set("email", "  Mixed@Example.COM ")
	if err := app.Save(rec); err != nil {
		t.Fatal(err)
	}
	if got := rec.GetString("email"); got != "mixed@example.com" {
		t.Fatalf("email = %q", got)
	}
	if got := rec.GetString("reason"); got != ReasonManual {
		t.Fatalf("reason = %q", got)
	}
	if ok, _ := bm.IsSuppressed("mixed@example.com"); !ok {
		t.Fatal("not suppressed")
	}

	bad := core.NewRecord(col)
	bad.Set("email", "not an address")
	if err := app.Save(bad); err == nil {
		t.Fatal("saved an invalid address")
	}
}

func TestViewAudience(t *testing.T) {
	app, bm := newApp(t, Config{})
	view := core.NewViewCollection("mail_audience")
	view.ViewQuery = "SELECT id, email, lower(email) AS email_lc, name FROM users WHERE verified = TRUE"
	if err := app.Save(view); err != nil {
		t.Fatal(err)
	}
	want := len(verifiedUsers(t, app))

	for _, field := range []string{"email", "email_lc"} {
		n, _, _, err := bm.CountAudience(Audience{Collection: "mail_audience", EmailField: field}, 5, false, "")
		if err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		if n != want {
			t.Fatalf("%s: count = %d, want %d", field, n, want)
		}
	}
	if _, _, _, err := bm.CountAudience(Audience{Collection: "mail_audience", EmailField: "id"}, 5, false, ""); err == nil {
		t.Fatal("id accepted as the email field")
	}

	// a view audience sends like a collection one, with the view's columns in templates
	c := newCampaign(t, app, map[string]any{
		"audience": map[string]any{"collection": "mail_audience", "email_field": "email_lc"},
	})
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if n := app.TestMailer.TotalSend(); n != want {
		t.Fatalf("sent %d, want %d", n, want)
	}

	// expression columns are json fields: templates show the value, not its JSON
	if got := toString(types.JSONRaw(`"a@b.test"`)); got != "a@b.test" {
		t.Fatalf("json string renders as %q", got)
	}
	if got := toString(types.JSONRaw(`3`)); got != "3" {
		t.Fatalf("json number renders as %q", got)
	}
}

func TestExtension(t *testing.T) {
	p := New(Config{Rate: 3})
	if p.Name() != Name {
		t.Fatal(p.Name())
	}

	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	// process settings, then the app's own: daily 0 means no bulk mail
	if err := p.Register(app, extkit.Config{{"rate": 9, "daily": 100}, {"daily": 0}}); err != nil {
		t.Fatal(err)
	}
	bm := For(app)
	if bm == nil {
		t.Fatal("not registered")
	}
	if rate, daily, _, _ := bm.Limits(); rate != 9 || daily != NoBulkMail {
		t.Fatalf("rate %v daily %d", rate, daily)
	}
	vm := jsVM(t, func(rt js.Runtime) { p.BindJS(app, rt) })
	if v, err := vm.RunString("typeof $bulkmail.start"); err != nil || v.String() != "function" {
		t.Fatalf("$bulkmail: %v %v", v, err)
	}

	// a single app with no settings keeps the defaults given to New
	plain, _ := tests.NewTestApp()
	defer plain.Cleanup()
	extkit.MustRegister(plain, kv.New(), p)
	if rate, daily, _, _ := For(plain).Limits(); rate != 3 || daily != 0 && daily != 5000 {
		t.Fatalf("defaults: rate %v daily %d", rate, daily)
	}
}

// jsVM is an ext/jsvm VM set up by bind.
func jsVM(t testing.TB, bind func(js.Runtime)) *jsvm.VM {
	t.Helper()
	vm, err := jsvm.New(jsvm.VMConfig{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vm.Close)
	if err := vm.Run(func(rt js.Runtime) error { bind(rt); return nil }); err != nil {
		t.Fatal(err)
	}
	return vm
}

// sentAndSkipped drains a started campaign and checks which addresses were mailed and which skipped as no longer in
// the audience.
func sentAndSkipped(t *testing.T, app *tests.TestApp, bm *BulkMail, campaignId string, sent int, skipped ...string) {
	t.Helper()
	drain(t, bm)
	c, _ := bm.campaign(campaignId)
	if c.GetString("status") != StatusDone || c.GetInt("sent") != sent || c.GetInt("skipped") != len(skipped) || c.GetInt("failed") != 0 {
		t.Fatalf("status=%s sent=%d skipped=%d failed=%d, want done sent=%d skipped=%d failed=0",
			c.GetString("status"), c.GetInt("sent"), c.GetInt("skipped"), c.GetInt("failed"), sent, len(skipped))
	}
	for _, email := range skipped {
		send, err := app.FindFirstRecordByFilter(SendsCollection, "campaign = {:c} && email = {:e}", map[string]any{"c": campaignId, "e": email})
		if err != nil {
			t.Fatal(err)
		}
		if send.GetString("status") != SendSkipped || send.GetString("reason") != "no longer in the audience" {
			t.Errorf("%s: status=%s reason=%q, want skipped as no longer in the audience", email, send.GetString("status"), send.GetString("reason"))
		}
		for _, m := range app.TestMailer.Messages() {
			if m.To[0].Address == email {
				t.Errorf("mailed %s", email)
			}
		}
	}
}

func TestRecipientCheckedAgainAtSendTime(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	users := verifiedUsers(t, app)
	c := newCampaign(t, app, nil) // users, filter "verified = true"
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	// after queueing: one account is deleted, one stops matching the filter
	deleted, unmatched := users[0].Email(), users[1].Email()
	if err := app.Delete(users[0]); err != nil {
		t.Fatal(err)
	}
	users[1].SetVerified(false)
	if err := app.Save(users[1]); err != nil {
		t.Fatal(err)
	}
	sentAndSkipped(t, app, bm, c.Id, len(users)-2, deleted, unmatched)
}

func TestViewRecipientCheckedAgainAtSendTime(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	view := core.NewViewCollection("mail_audience")
	view.ViewQuery = "SELECT id, lower(email) AS email_lc, name FROM users WHERE verified = TRUE"
	if err := app.Save(view); err != nil {
		t.Fatal(err)
	}
	users := verifiedUsers(t, app)
	c := newCampaign(t, app, map[string]any{
		"audience": map[string]any{"collection": "mail_audience", "email_field": "email_lc"},
	})
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	// the view drops an account once it's unverified; it is found by address, since a view's ids aren't stable
	left := users[0].Email()
	users[0].SetVerified(false)
	if err := app.Save(users[0]); err != nil {
		t.Fatal(err)
	}
	sentAndSkipped(t, app, bm, c.Id, len(users)-1, left)
}

func TestBounceAndComplaintSettings(t *testing.T) {
	verified := func(t *testing.T, app core.App, email string) bool {
		t.Helper()
		u, err := app.FindAuthRecordByEmail("users", email)
		if err != nil {
			t.Fatal(err)
		}
		return u.Verified()
	}
	for _, unverify := range []bool{true, false} {
		app, bm := newApp(t, Config{})
		s, _ := bm.Settings()
		if !s.UnverifyOnBounce || !s.ComplaintUnsubscribesAll {
			t.Fatalf("defaults: %+v", s)
		}
		s.UnverifyOnBounce = unverify
		if err := bm.SaveSettings(s); err != nil {
			t.Fatal(err)
		}
		users := verifiedUsers(t, app)
		bounced, complained := users[0].Email(), users[1].Email()
		for _, f := range [][2]string{{bounced, ReasonBounced}, {complained, ReasonComplained}, {"stranger@example.com", ReasonBounced}} {
			if err := bm.Feedback(f[0], f[1], "ses", ""); err != nil {
				t.Fatal(err)
			}
		}
		if verified(t, app, bounced) == unverify {
			t.Errorf("unverifyOnBounce=%v: bounced verified=%v", unverify, !unverify)
		}
		if !verified(t, app, complained) {
			t.Error("a complaint unverified the account")
		}
		for _, e := range []string{bounced, complained, "stranger@example.com"} {
			if ok, err := bm.IsSuppressed(e); err != nil || !ok {
				t.Errorf("%s: suppressed=%v err=%v", e, ok, err)
			}
		}
	}

	// complaints that unsubscribe from the topic only
	app, bm := newApp(t, Config{})
	s, _ := bm.Settings()
	s.ComplaintUnsubscribesAll = false
	if err := bm.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	tp, err := bm.CreateTopic("News", "")
	if err != nil {
		t.Fatal(err)
	}
	c := newCampaign(t, app, map[string]any{"topic": tp.Id})
	if err := bm.Feedback("ann@example.com", ReasonComplained, "ses", c.Id); err != nil {
		t.Fatal(err)
	}
	if ok, _ := bm.IsSuppressed("ann@example.com"); ok {
		t.Fatal("a topic complaint unsubscribed from everything")
	}
	row, err := app.FindFirstRecordByData(UnsubscribesId, "email", "ann@example.com")
	if err != nil || row.GetString("topic") != tp.Id || row.GetString("source") != "complaint:ses" || row.GetString("campaign") != c.Id {
		t.Fatalf("topic unsubscribe: %v %v", row, err)
	}
	// no campaign known: everything
	if err := bm.Feedback("bob@example.com", ReasonComplained, "ses", ""); err != nil {
		t.Fatal(err)
	}
	if ok, _ := bm.IsSuppressed("bob@example.com"); !ok {
		t.Fatal("a complaint about an unknown campaign wasn't suppressed")
	}
}

func TestAPIURL(t *testing.T) {
	_, bm := newApp(t, Config{}) // Application URL https://app.test
	if u := bm.UnsubscribeURL("a@b.test", "c1"); !strings.HasPrefix(u, "https://app.test/api/_c/") {
		t.Fatalf("default: %s", u)
	}
	_, bm = newApp(t, Config{}, func(app *tests.TestApp) {
		apiurlv1.Contract.Provide(app, sharedURL("https://api.test"))
	})
	if u := bm.UnsubscribeURL("a@b.test", "c1"); !strings.HasPrefix(u, "https://api.test/api/_c/") {
		t.Fatalf("with the app's API URL: %s", u)
	}
	// List-Id names the list: it keeps the Application URL's host
	if id := bm.listID(newTopic(t, bm, "News")); id != `"News" <news.app.test>` {
		t.Fatalf("List-Id with an API URL: %s", id)
	}
}

// sharedURL is the app's API URL setting (api-url/v1).
type sharedURL string

func (u sharedURL) Get() (string, error) { return string(u), nil }

// A report with neither the campaign header nor a known Message-ID (SES without original headers) is credited to the
// campaign that last mailed the address in the past week, so the complaint brake still pauses it.
func TestFeedbackCreditsLastCampaign(t *testing.T) {
	app, bm := newApp(t, Config{})
	c := newCampaign(t, app, nil)
	run := newTestRun(t, app, c, StatusSending)
	run.Set("sent", 100)
	if err := bm.updateRun(run, nil, func(_ core.App, f *core.Record) error { f.Set("sent", 100); return nil }); err != nil {
		t.Fatal(err)
	}
	old := newCampaign(t, app, nil)
	sendsCol, _ := app.FindCollectionByNameOrId(SendsId)
	ledger := func(campaign, email string, at time.Time) {
		r := core.NewRecord(sendsCol)
		r.Set("campaign", campaign)
		r.Set("email", email)
		r.Set("status", SendSent)
		r.Set("sent_at", at)
		if err := app.Save(r); err != nil {
			t.Fatal(err)
		}
	}
	emails := []string{"a@y.test", "b@y.test", "c@y.test"}
	for _, e := range emails {
		ledger(old.Id, e, time.Now().Add(-48*time.Hour))
		ledger(c.Id, e, time.Now().Add(-time.Minute))
	}
	ledger(old.Id, "stale@y.test", time.Now().Add(-30*24*time.Hour))
	raise := func(ev *feedbackv1.Event) {
		t.Helper()
		if err := feedbackv1.Raise(app, ev); err != nil {
			t.Fatal(err)
		}
	}
	campaignOf := func(email string) string {
		rec, err := app.FindFirstRecordByData(SuppressionsId, "email", email)
		if err != nil {
			t.Fatalf("%s not suppressed", email)
		}
		return rec.GetString("campaign")
	}

	for _, e := range emails {
		raise(&feedbackv1.Event{Kind: feedbackv1.Complaint, Email: strings.ToUpper(e), Source: "ses"})
		if got := campaignOf(e); got != c.Id {
			t.Fatalf("%s credited to %q, want %s", e, got, c.Id)
		}
	}
	c, _ = bm.campaign(c.Id)
	if c.GetString("status") != StatusPaused {
		t.Fatalf("complaint brake: status %s", c.GetString("status"))
	}

	raise(&feedbackv1.Event{Kind: feedbackv1.Bounce, Permanent: true, Email: "stale@y.test", Source: "ses"})
	if got := campaignOf("stale@y.test"); got != "" {
		t.Fatalf("mail older than a week credited to %q", got)
	}
	// the header wins over the ledger
	named := &feedbackv1.Event{Kind: feedbackv1.Bounce, Permanent: true, Email: "a@y.test", Source: "ses"}
	named.SetHeader("X-Bulkmail-Campaign", old.Id)
	raise(named)
	if got := campaignOf("a@y.test"); got != old.Id {
		t.Fatalf("header overridden: %q", got)
	}
}

// A test send with no address and no test_to goes to the caller's own email, from the dashboard (superuser JWT) on
// both the campaign and the mail template routes; an address given, or the campaign's test_to, still wins.
func TestTestSendDefaultsToCaller(t *testing.T) {
	app, bm := newApp(t, Config{})
	defer bm.StopSender()
	users := verifiedUsers(t, app)
	su, err := app.FindRecordById(core.CollectionNameSuperusers, "sywbhecnh46rhm0")
	if err != nil {
		t.Fatal(err)
	}
	c := newCampaign(t, app, nil)
	newMailTemplate(t, app, nil)
	factory := func(testing.TB) *tests.TestApp { return app }
	lastTo := func(want string) func(testing.TB, *tests.TestApp, *http.Response) {
		return func(t testing.TB, app *tests.TestApp, _ *http.Response) {
			if m := app.TestMailer.LastMessage(); len(m.To) != 1 || m.To[0].Address != want || !strings.HasPrefix(m.Subject, "[TEST] ") {
				t.Fatalf("sent to %v (%s), want %s", m.To, m.Subject, want)
			}
		}
	}
	for _, sc := range []tests.ApiScenario{
		{
			Name: "campaign test, no address", Method: http.MethodPost, URL: "/api/_c/bulkmail/v1/test",
			Body:           strings.NewReader(`{"campaign":"` + c.Id + `"}`),
			ExpectedStatus: 200, ExpectedContent: []string{`"sent":true`}, AfterTestFunc: lastTo(su.Email()),
		},
		{
			Name: "campaign test, address given", Method: http.MethodPost, URL: "/api/_c/bulkmail/v1/test",
			Body:           strings.NewReader(`{"campaign":"` + c.Id + `","to":"other@app.test"}`),
			ExpectedStatus: 200, ExpectedContent: []string{`"sent":true`}, AfterTestFunc: lastTo("other@app.test"),
		},
		{
			Name: "template test, no address", Method: http.MethodPost, URL: "/api/_ext/bulkmail/templates/test",
			Body:           strings.NewReader(`{"template":"welcome","about":{"collection":"users","id":"` + users[0].Id + `"}}`),
			ExpectedStatus: 200, ExpectedContent: []string{`"sent":true`}, AfterTestFunc: lastTo(su.Email()),
		},
	} {
		sc.Headers = map[string]string{"Authorization": superuserToken}
		sc.TestAppFactory = factory
		sc.DisableTestAppCleanup = true
		sc.Test(t)
	}

	// test_to beats the caller
	c.Set("test_to", "qa@app.test")
	if err := app.Save(c); err != nil {
		t.Fatal(err)
	}
	if err := bm.testCampaign(c.Id, "", su.Email()); err != nil {
		t.Fatal(err)
	}
	lastTo("qa@app.test")(t, app, nil)
}

// Settings live only in the key-value store: a change made there by other code counts at once, and the signing secret
// is made once however many ask first.
func TestSettingsComeFromTheStore(t *testing.T) {
	app, bm := newApp(t, Config{})
	s, err := bm.Settings()
	if err != nil {
		t.Fatal(err)
	}
	s.PostalAddress = "2 Side St"
	if err := kvv1.SetObject(app, settingsName, s); err != nil {
		t.Fatal(err)
	}
	if got, err := bm.Settings(); err != nil || got.PostalAddress != "2 Side St" {
		t.Fatalf("after a change in the store: %+v %v", got, err)
	}
	if err := kvv1.Delete(app, settingsName); err != nil {
		t.Fatal(err)
	}
	secrets := make([]string, 8)
	var wg sync.WaitGroup
	for i := range secrets {
		wg.Go(func() {
			s, _ := bm.Settings()
			secrets[i] = s.Secret
		})
	}
	wg.Wait()
	for _, x := range secrets {
		if x == "" || x != secrets[0] {
			t.Fatalf("different secrets: %q", secrets)
		}
	}
}
