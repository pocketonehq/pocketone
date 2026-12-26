package bulkmail_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/bulkmail"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

const mailBase = "/_/bulkmail"

// schema makes the collections before the sender starts: the test app is already bootstrapped.
type schema struct{}

func (schema) Name() string { return "schema" }
func (schema) Register(app core.App, _ extkit.Config) error {
	app.Settings().Meta.SenderAddress = "news@app.test"
	return bulkmail.EnsureSchema(app)
}

type mailSite struct {
	*superdashtest.Site
	admin func(*http.Request)
}

func newMailSite(t *testing.T) *mailSite {
	t.Helper()
	s := superdashtest.New(t, nil, schema{}, kv.New(), settings.New(), bulkmail.New(bulkmail.Config{}))
	bm := bulkmail.For(s.App)
	set, err := bm.Settings()
	if err != nil {
		t.Fatal(err)
	}
	set.PostalAddress, set.SendWithoutReporting = "1 Main St, Town", true
	if err := bm.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	return &mailSite{s, s.SignedIn(devusers.SuperuserEmail)}
}

func (s *mailSite) post(path string, pairs ...string) *http.Response {
	s.T.Helper()
	v := url.Values{}
	for i := 0; i < len(pairs); i += 2 {
		v.Add(pairs[i], pairs[i+1])
	}
	return s.Do("POST", path, v, s.admin)
}

// edit sends the form of a tab, the one with the was print, with some of it changed.
func (s *mailSite) edit(path string, pairs ...string) *http.Response {
	s.T.Helper()
	page := s.Body(s.Do("GET", path, nil, s.admin))
	at := strings.Index(page, `<form method="post" data-unsaved`)
	if at < 0 {
		s.T.Fatalf("%s: no form in\n%s", path, page)
	}
	return s.Do("POST", path, superdashtest.ReadForm(s.T, page[at:]).With(pairs...), s.admin)
}

func (s *mailSite) campaign(fields map[string]any) *core.Record {
	s.T.Helper()
	data := map[string]any{"name": "News <1>", "status": "draft", "subject": "Hi {{record.email}}", "html": "<p style=\"color:red\">Hello</p><script>alert(1)</script>",
		"audience": map[string]any{"collection": "users", "filter": "verified = true", "email_field": "email"}, "vars": map[string]any{}, "transactional": true}
	for k, v := range fields {
		data[k] = v
	}
	return s.Add(bulkmail.CampaignsCollection, data)
}

func (s *mailSite) people() int {
	s.T.Helper()
	recs, err := s.App.FindRecordsByFilter("users", "verified = true", "", 0, 0)
	if err != nil {
		s.T.Fatal(err)
	}
	return len(recs)
}

func (s *mailSite) waitFor(id, status string) *core.Record {
	s.T.Helper()
	for range 200 {
		if c := s.Record(bulkmail.CampaignsCollection, id); c.GetString("status") == status {
			return c
		}
		time.Sleep(50 * time.Millisecond)
	}
	s.T.Fatalf("the campaign isn't %s", status)
	return nil
}

func TestDashboardIsForSuperusers(t *testing.T) {
	s := newMailSite(t)
	c := s.campaign(nil)
	user := s.SignedIn(devusers.UserEmail)
	for _, p := range []string{"/", "/campaigns/" + c.Id, "/campaigns/" + c.Id + "/message", "/templates", "/topics", "/suppressions", "/suppressions/all/export", "/settings"} {
		if res := s.Do("GET", mailBase+p, nil, user); res.StatusCode == http.StatusOK {
			t.Errorf("%s opens for a user", p)
		}
		if res := s.Do("GET", mailBase+p, nil, nil); res.StatusCode == http.StatusOK {
			t.Errorf("%s opens for anyone", p)
		}
	}
	if res := s.Do("POST", mailBase+"/campaigns/"+c.Id+"/send", url.Values{}, user); res.StatusCode < 400 && res.Header.Get("Location") == mailBase+"/campaigns/"+c.Id {
		t.Error("a user sent a campaign")
	}
	if got := s.Record(bulkmail.CampaignsCollection, c.Id).GetString("status"); got != "draft" {
		t.Errorf("the campaign is %s", got)
	}
}

func TestDashboardCampaign(t *testing.T) {
	s := newMailSite(t)
	s.Page(mailBase+"/", s.admin, 200, []string{"No campaigns yet"}, nil)
	s.Refused(s.edit(mailBase+"/campaigns/new", "name", "June"), "Choose a topic")
	s.Refused(s.edit(mailBase+"/campaigns/new", "name", "June", "topic", "-new"), "Name the new topic.")
	id := s.Saved(s.edit(mailBase+"/campaigns/new", "name", "June", "topic", "-transactional"))
	at := mailBase + "/campaigns/" + id

	// a draft is written in steps, and the last one says what's left
	s.Page(at, s.admin, 200, []string{"Next: audience", ">Draft<"}, []string{"<span>Sent</span>", "Results"})
	s.Page(at+"/schedule", s.admin, 200, []string{"Before it can be sent", "Write a subject.", "Write the message."}, []string{"Review and send", "Choose who gets it."})
	page := s.Refused(s.edit(at, "name", "Kept <b>", "subject", "Typed", "topic", ""), "Choose a topic")
	if !strings.Contains(page, "Kept &lt;b&gt;") || !strings.Contains(page, `value="Typed"`) {
		t.Error("what was typed is gone")
	}
	s.Saved(s.edit(at, "name", "July", "subject", "Hi {{record.email}}", "html", "<p>Hello {{promo}}</p>", "topic", "-new", "new_topic", "Sponsors", "action", "next"))
	c := s.Record(bulkmail.CampaignsCollection, id)
	topic := s.Record(bulkmail.TopicsCollection, c.GetString("topic"))
	if topic.GetString("name") != "Sponsors" || c.GetString("name") != "July" || c.GetBool("transactional") {
		t.Errorf("saved %v about %v", c, topic)
	}
	s.Refused(s.post(at, "was", "old", "name", "Mine"), "Someone else changed this")

	// variables
	if res := s.Do("GET", at+"/variables", nil, s.admin); res.Header.Get("Location") != at+"#variables" {
		t.Errorf("variables are at %q", res.Header.Get("Location"))
	}
	vars := func(rows ...string) *http.Response {
		page := s.Body(s.Do("GET", at, nil, s.admin))
		v := superdashtest.ReadForm(t, page[strings.Index(page, `<form method="post" data-unsaved`):]).Values
		v.Del("var_name")
		v.Del("var_type")
		v.Del("var_value")
		for i := 0; i < len(rows); i += 3 {
			v.Add("var_name", rows[i])
			v.Add("var_type", rows[i+1])
			v.Add("var_value", rows[i+2])
		}
		return s.Do("POST", at, v, s.admin)
	}
	page = s.Refused(vars("n", "number", "ten", "record", "text", "x"), "needs a number")
	if !strings.Contains(page, `value="record"`) || !strings.Contains(page, "ten</textarea>") {
		t.Error("the variables typed are gone")
	}
	s.Saved(vars("promo", "text", "10%", "people", "sql", "SELECT 3 AS value", "", "text", ""))
	if got := s.Record(bulkmail.CampaignsCollection, id).GetString("vars"); !strings.Contains(got, `"promo":"10%"`) || !strings.Contains(got, `{"sql":"SELECT 3 AS value"}`) {
		t.Errorf("vars %s", got)
	}

	// audience
	n := s.people()
	if body := s.Body(s.edit(at+"/audience", "action", "count")); !strings.Contains(body, fmt.Sprintf("%d recipient", n)) {
		t.Errorf("no count of %d in\n%s", n, body)
	}
	s.Refused(s.edit(at+"/audience", "by", "sql", "sql", ""), "Write the query.")
	s.Saved(s.edit(at+"/audience", "by", "sql", "sql", "SELECT email FROM users WHERE verified = 1"))
	s.Saved(s.edit(at+"/audience", "by", "filter", "collection", "users", "filter", "verified = true"))

	// schedule
	s.Saved(s.edit(at+"/schedule", "scheduled_at", "2099-01-02T03:04", "repeat_days", "7"))
	c = s.Record(bulkmail.CampaignsCollection, id)
	if c.GetDateTime("scheduled_at").String() != "2099-01-02 03:04:00.000Z" || c.GetInt("repeat_days") != 7 {
		t.Errorf("scheduled %v every %d", c.GetDateTime("scheduled_at"), c.GetInt("repeat_days"))
	}

	// the buttons that save and go on: to a page, or to a panel over this one
	for action, to := range map[string]string{"preview": at + "/preview", "preview-panel": at + "?open=preview"} {
		if res := s.edit(at, "action", action); res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != to {
			t.Errorf("%s: %d to %q", action, res.StatusCode, res.Header.Get("Location"))
		}
	}
	s.Page(at+"/schedule", s.admin, 200, []string{"Ready to send to <strong>", "Review and send"}, []string{"Before it can be sent"})

	// a test
	res := s.post(at+"/preview", "to", "qa@app.test")
	s.Saved(res)
	if m := s.App.TestMailer.LastMessage(); m.To[0].Address != "qa@app.test" || !strings.Contains(m.HTML, "Hello 10%") {
		t.Errorf("test %+v", m)
	}

	// it asks first, then waits for its time
	s.Page(at+"/send", s.admin, 200, []string{fmt.Sprintf("<strong>%d ", n), "2099-01-02 03:04 UTC", "Every week"}, nil)
	s.Refused(s.post(at+"/send", "was", "old"), "Someone else changed this")
	s.Saved(s.Do("POST", at+"/send", s.Form(at+"/send", s.admin).With(), s.admin))
	if got := s.Record(bulkmail.CampaignsCollection, id).GetString("status"); got != "scheduled" {
		t.Errorf("the campaign is %s", got)
	}
	s.Refused(s.edit(at+"/schedule", "scheduled_at", ""), "That would send it now.")
	s.Saved(s.post(at, "action", "pause"))
	s.Page(at, s.admin, 200, []string{`href="` + at + `/send" data-panel="small">`, "Resume</a>"}, nil)
	s.Page(at+"/cancel", s.admin, 200, []string{fmt.Sprintf("It reaches <strong>%d ", n), "planned for 2099-01-02 03:04 UTC"}, nil)
	s.Saved(s.post(at + "/cancel"))
	s.Page(at, s.admin, 200, []string{"Duplicate it to send it again", "<fieldset disabled>"}, []string{at + "/send"})
	s.Refused(s.post(at, "name", "x"), "This wasn&#39;t saved")
	s.Refused(s.post(at+"/cancel"), "can&#39;t be canceled")

	dup := s.Saved(s.post(at, "action", "duplicate"))
	c = s.Record(bulkmail.CampaignsCollection, dup)
	if c.GetString("name") != "Copy of July" || c.GetString("status") != "draft" || !c.GetDateTime("scheduled_at").IsZero() {
		t.Errorf("copy %v", c)
	}
	s.Page(at+"/delete", s.admin, 200, []string{"1 run"}, nil)
	s.Saved(s.post(at + "/delete"))
	s.Page(at, s.admin, 404, nil, nil)
	if n := s.App.TestMailer.TotalSend(); n != 1 {
		t.Errorf("%d messages, want only the test", n)
	}
}

func TestDashboardSendsAndShowsProgress(t *testing.T) {
	s := newMailSite(t)
	c, n := s.campaign(nil), s.people()
	at := mailBase + "/campaigns/" + c.Id
	s.Page(mailBase+"/", s.admin, 200, []string{"News &lt;1&gt;", "Account notice", ">Draft<"}, []string{"News <1>", "0 skipped"})
	s.Page(at+"/send", s.admin, 200, []string{fmt.Sprintf("Send to %d ", n)}, nil)
	s.Saved(s.Do("POST", at+"/send", s.Form(at+"/send", s.admin).With(), s.admin))
	s.waitFor(c.Id, "done")
	if got := s.App.TestMailer.TotalSend(); got != n {
		t.Errorf("%d sent, want %d", got, n)
	}
	s.Page(at+"/runs", s.admin, 200, []string{fmt.Sprintf("<span>Sent</span><strong>%d</strong>", n), "<span>Failed</span><strong>0</strong>", "Send to new matches", devusers.UserEmail}, []string{`data-live="4"`, "<span>Waiting</span>"})
	s.Page(at+"/send", s.admin, 200, []string{"<strong>0 people</strong>", "had it in the last run"}, []string{`<button class="button primary">`, "Send to 0 people"})
	run, err := s.App.FindFirstRecordByData(bulkmail.RunsCollection, "campaign", c.Id)
	if err != nil {
		t.Fatal(err)
	}
	s.Page(at+"/runs/"+run.Id, s.admin, 200, []string{"Run 1", devusers.UserEmail}, nil)
	for _, page := range []string{at + "/runs", at + "/runs/" + run.Id} {
		s.Page(page+"?status=failed", s.admin, 200, []string{"Nothing matches."}, []string{devusers.UserEmail})
		s.Page(page+"?q="+devusers.UserEmail, s.admin, 200, []string{devusers.UserEmail}, []string{"Nothing matches."})
	}
	second := s.Add(bulkmail.RunsCollection, map[string]any{"campaign": c.Id, "n": 2, "status": "done"})
	s.Page(at+"/runs", s.admin, 200, []string{"Run 1", at + "/runs/" + run.Id, "Run 2", at + "/runs/" + second.Id}, nil)
	s.Page(mailBase+"/campaigns/"+s.campaign(nil).Id+"/runs/"+run.Id, s.admin, 404, nil, nil)

	// while it sends
	live := s.campaign(map[string]any{"status": "sending", "queued": 3, "sent": 1})
	s.Page(mailBase+"/", s.admin, 200, []string{`data-live="4"`, `value="1" max="4"`, "1<small> of 4</small>"}, []string{live.Id + "/delete"})
	s.Page(mailBase+"/campaigns/"+live.Id+"/runs", s.admin, 200, []string{`data-live="4"`, `value="1" max="4"`, "<span>Waiting</span><strong>3</strong>"}, nil)
	s.Page(mailBase+"/campaigns/"+live.Id, s.admin, 200, []string{"Pause it to change it"}, nil)
	s.Page(mailBase+"/campaigns/"+live.Id+"/cancel", s.admin, 200, []string{"<strong>3 people</strong> in the queue"}, nil)
	s.Refused(s.post(mailBase+"/campaigns/"+live.Id+"/delete"), "Pause or cancel it")
}

func TestDashboardShowsMessagesApart(t *testing.T) {
	s := newMailSite(t)
	at := mailBase + "/campaigns/" + s.campaign(nil).Id
	s.Page(at+"/preview", s.admin, 200, []string{`target="_blank" rel="noopener" href="` + at + `/message"`, `sandbox="allow-popups allow-popups-to-escape-sandbox" src="` + at + `/message"`}, []string{"<script>alert(1)", "color:red"})
	tpl := s.Add(bulkmail.TemplatesCollection, map[string]any{"name": "welcome", "subject": "Hi", "html": "<p>Hi {{email}}</p><script>alert(1)</script>", "transactional": true, "vars": map[string]any{}})
	for path, res := range map[string]*http.Response{
		"campaign":              s.Do("GET", at+"/message", nil, s.admin),
		"template, in the page": s.Do("GET", mailBase+"/templates/"+tpl.Id+"/message?who=ann%40app.test&collection=users", nil, s.admin),
		"template":              s.post(mailBase+"/templates/"+tpl.Id+"/message", "who", "ann@app.test", "collection", "users"),
		"footer":                s.post(mailBase+"/settings/footer", "footer", `<script>alert(1)</script>{{unsubscribe_url}}`, "postalAddress", "2 <b>"),
	} {
		csp, body := res.Header.Values("Content-Security-Policy"), s.Body(res)
		if len(csp) != 1 || !strings.HasPrefix(csp[0], "sandbox ") || strings.Contains(csp[0], "allow-scripts") || strings.Contains(csp[0], "allow-same-origin") || strings.Contains(csp[0], "script-src") || !strings.Contains(csp[0], "frame-ancestors 'self'") {
			t.Errorf("%s: policy %q", path, csp)
		}
		if res.StatusCode != 200 || !strings.Contains(body, "alert(1)") || strings.Contains(body, "<nav") {
			t.Errorf("%s: %d\n%s", path, res.StatusCode, body)
		}
	}
}

func TestDashboardTemplates(t *testing.T) {
	s := newMailSite(t)
	base := mailBase + "/templates"
	s.Page(base, s.admin, 200, []string{"No mail templates yet"}, nil)
	id := s.Saved(s.edit(base+"/new", "name", "new-template", "topic", "-transactional"))
	s.Refused(s.edit(base+"/new", "name", "new-template", "topic", "-transactional"), "role=\"alert\"")
	s.Saved(s.edit(base+"/new", "name", "new-template-2", "topic", "-transactional"))
	at := base + "/" + id
	s.Page(base, s.admin, 200, []string{"new-template", "new-template-2", ">Active<"}, nil)
	s.Refused(s.edit(at, "vars", "[1]"), "must be an object")
	s.Refused(s.edit(at, "vars", "{"), "aren&#39;t valid JSON")
	s.Refused(s.edit(at, "name", "new-template-2"), "role=\"alert\"")
	s.Saved(s.edit(at, "name", "welcome", "subject", "Hi {{name}}", "html", "<p>Hi {{name}}</p>", "vars", `{"name": "you"}`))
	user, err := s.App.FindAuthRecordByEmail("users", devusers.UserEmail)
	if err != nil {
		t.Fatal(err)
	}
	if body := s.Body(s.post(at+"/preview", "who", user.Id, "collection", "users", "to", "")); !strings.Contains(body, devusers.UserEmail) || !strings.Contains(body, "Hi you") {
		t.Errorf("no preview for the user in\n%s", body)
	}
	s.Refused(s.post(at+"/preview", "who", "nobody", "collection", "users", "to", ""), "no record nobody")
	s.Saved(s.post(at+"/preview", "who", "", "collection", "users", "to", "qa@app.test", "action", "test"))
	if m := s.App.TestMailer.LastMessage(); m.To[0].Address != "qa@app.test" || m.Subject != "[TEST] Hi you" {
		t.Errorf("test %+v", m)
	}

	s.Saved(s.post(at, "action", "pause"))
	if _, err := bulkmail.For(s.App).Send("welcome", bulkmail.SendInput{To: "ann@app.test", Key: "k1", Hold: time.Hour}); err != nil {
		t.Fatal(err)
	}
	send, err := s.App.FindFirstRecordByData(bulkmail.TemplateSendsCollection, "template", id)
	if err != nil {
		t.Fatal(err)
	}
	s.Page(at+"/sends", s.admin, 200, []string{"ann@app.test", "k1", ">On hold<", at + "/sends/" + send.Id, "Unpause"}, nil)
	s.Page(at+"/sends?status=failed", s.admin, 200, []string{"Nothing matches."}, []string{"ann@app.test"})
	s.Page(at+"/delete", s.admin, 200, []string{"1 send</strong> still waiting"}, nil)
	s.Page(at+"/sends/"+send.Id, s.admin, 200, []string{"ann@app.test"}, nil)
	s.Saved(s.post(at + "/sends/" + send.Id))
	if got := s.Record(bulkmail.TemplateSendsCollection, send.Id).GetString("status"); got != "canceled" {
		t.Errorf("the send is %s", got)
	}
	s.Refused(s.post(at+"/sends/"+send.Id), "role=\"alert\"")
	s.Saved(s.post(at, "action", "unpause"))
	s.Saved(s.post(at + "/delete"))
	s.Page(at, s.admin, 404, nil, nil)
}

func TestDashboardTopicsAndSuppressions(t *testing.T) {
	s := newMailSite(t)
	topics, sup := mailBase+"/topics", mailBase+"/suppressions"
	s.Page(topics, s.admin, 200, []string{"No topics yet"}, nil)
	s.Refused(s.post(topics+"/new", "name", "", "description", "Kept"), `value="Kept"`)
	s.Saved(s.post(topics+"/new", "name", "News", "description", ""))
	s.Saved(s.post(topics+"/new", "name", "Offers", "description", "Deals"))
	news, _ := s.App.FindFirstRecordByData(bulkmail.TopicsCollection, "name", "News")
	offers, _ := s.App.FindFirstRecordByData(bulkmail.TopicsCollection, "name", "Offers")
	s.Saved(s.post(topics, "up", offers.Id))
	if a, b := s.Record(bulkmail.TopicsCollection, offers.Id).GetInt("sort"), s.Record(bulkmail.TopicsCollection, news.Id).GetInt("sort"); a >= b {
		t.Errorf("Offers is at %d, News at %d", a, b)
	}
	s.Saved(s.Do("POST", topics+"/"+news.Id, s.Form(topics+"/"+news.Id, s.admin).With("name", "Newsletter"), s.admin))
	c := s.campaign(map[string]any{"transactional": false, "topic": news.Id})
	s.Refused(s.post(topics+"/"+news.Id+"/delete"), "is the topic of 1 campaign")

	s.Page(sup, s.admin, 200, []string{"Nobody here yet"}, nil)
	page := s.Refused(s.post(sup+"/all/add", "email", "nope", "reason", "bounced"), "valid email")
	if !strings.Contains(page, `value="nope"`) || !strings.Contains(page, `value="bounced" selected`) {
		t.Error("what was typed is gone")
	}
	s.Saved(s.post(sup+"/all/add", "email", "Ann@App.test", "reason", "manual"))
	s.Refused(s.post(sup+"/all/add", "email", "ann@app.test", "reason", "manual"), "role=\"alert\"")
	s.Saved(s.post(sup+"/topics/add", "email", "bob@app.test", "topic", news.Id))
	if _, err := bulkmail.For(s.App).Suppress("cy@app.test", "bounced", "ses", c.Id); err != nil {
		t.Fatal(err)
	}
	s.Page(sup, s.admin, 200, []string{"All campaigns (2)", "One topic (1)", "ann@app.test", "Added by hand", "Reported by the mail provider", "News &lt;1&gt;"}, []string{"bob@app.test"})
	s.Page(sup+"?reason=bounced", s.admin, 200, []string{"cy@app.test"}, []string{"ann@app.test"})
	s.Page(sup+"?q=ann@app.test", s.admin, 200, []string{"ann@app.test gets no campaigns: added by hand."}, nil)
	s.Page(sup+"?q=bob@app.test", s.admin, 200, []string{"bob@app.test gets no mail about Newsletter, and gets the rest."}, nil)
	s.Page(sup+"?q=dee@app.test", s.admin, 200, []string{"dee@app.test isn&#39;t suppressed", "Nothing matches."}, nil)
	s.Page(sup+"?tab=topics&topic="+news.Id, s.admin, 200, []string{"bob@app.test", "Newsletter"}, nil)
	s.Page(sup+"?tab=topics&topic="+offers.Id, s.admin, 200, []string{"Nothing matches."}, []string{"bob@app.test"})
	s.Page(sup+"/other/add", s.admin, 404, nil, nil)

	res := s.Do("GET", sup+"/all/export?reason=bounced", nil, s.admin)
	if csv := s.Body(res); !strings.HasPrefix(csv, `"email","reason","source","campaign","campaign_id","created"`+"\n"+`"cy@app.test","bounced","ses","News <1>","`+c.Id+`"`) ||
		strings.Contains(csv, "ann@") || !strings.Contains(res.Header.Get("Content-Disposition"), "suppressions.csv") {
		t.Errorf("export %v\n%s", res.Header, csv)
	}

	ann, _ := s.App.FindFirstRecordByData(bulkmail.SuppressionsCollection, "email", "ann@app.test")
	row := sup + "/all/" + ann.Id
	s.Saved(s.Do("POST", row, s.Form(row, s.admin).With("reason", "complained"), s.admin))
	s.Page(row+"/remove", s.admin, 200, []string{"because they reported mail as spam"}, nil)
	s.Saved(s.post(row + "/remove"))
	if yes, _ := bulkmail.For(s.App).IsSuppressed("ann@app.test"); yes {
		t.Error("ann is still suppressed")
	}
	bob, _ := s.App.FindFirstRecordByData(bulkmail.UnsubscribesCollection, "email", "bob@app.test")
	s.Page(sup+"/topics/"+bob.Id+"/remove", s.admin, 200, []string{"<strong>Newsletter</strong> again?"}, nil)
	s.Saved(s.post(sup + "/topics/" + bob.Id + "/remove"))
	s.Saved(s.post(topics + "/" + offers.Id + "/delete"))
}

func TestDashboardSettings(t *testing.T) {
	s := newMailSite(t)
	at, bm := mailBase+"/settings", bulkmail.For(s.App)
	s.Page(at, s.admin, 200, []string{"1 Main St, Town", "a second", "unsubscribe_url"}, nil)
	page := s.Refused(s.Do("POST", at, s.Form(at, s.admin).With("footer", "<p>No links</p>"), s.admin), "unsubscribe_url")
	if !strings.Contains(page, "&lt;p&gt;No links&lt;/p&gt;") {
		t.Error("the footer typed is gone")
	}
	s.Saved(s.Do("POST", at, s.Form(at, s.admin).With("postalAddress", "2 High St", "unverifyOnBounce", "on"), s.admin))
	set, err := bm.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if set.PostalAddress != "2 High St" || !set.UnverifyOnBounce || set.Footer != "" || set.Secret == "" {
		t.Errorf("saved %+v", set)
	}
	if strings.Contains(s.Body(s.Do("GET", at, nil, s.admin)), set.Secret) {
		t.Error("the page shows the signing secret")
	}
}

// The home page has the campaigns that are sending, waiting or just sent.
func TestSuperdashHome(t *testing.T) {
	t.Parallel()
	s := newMailSite(t)
	add := func(name string, more map[string]any) {
		data := map[string]any{"name": name, "subject": "Hi", "html": "<p>Hi</p>", "transactional": true}
		for k, v := range more {
			data[k] = v
		}
		s.Add(bulkmail.CampaignsCollection, data)
	}
	add("A draft", map[string]any{"status": "draft"})
	add("Long ago", map[string]any{"status": "done", "finished_at": "2020-01-01 00:00:00.000Z"})
	s.Page("/_/", s.admin, 200, nil, []string{"Campaigns</a></h2>", "A draft", "Long ago"})
	add("Halfway <1>", map[string]any{"status": "paused", "sent": 1, "queued": 3})
	add("Just sent", map[string]any{"status": "done", "sent": 1200, "finished_at": time.Now().UTC()})
	s.Page("/_/", s.admin, 200, []string{"Campaigns</a></h2>", "Halfway &lt;1&gt;", "25%", "Just sent", "1,200 <"}, []string{"A draft", "Long ago"})
}
