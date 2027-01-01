package bulkmail

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	bulkmailv1 "pocketone.dev/ext/contracts/bulkmail/v1"
	feedbackv1 "pocketone.dev/ext/contracts/mail/feedback/v1"
	suppressionv1 "pocketone.dev/ext/contracts/mail/suppression/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Bulk mail's API is the bulkmail/v1 and mail.suppression/v1 contracts, and its settings are a settings/v1 section
// (its own screens' unpublished routes are in screens.go). Bounces and complaints reach it as mail.feedback/v1 events,
// from whichever extension receives the mail provider's reports (ext/ses for Amazon SES).
const (
	unsubscribePath = "/api/_c/mail.suppression/v1/unsubscribe"
	managePath      = "/api/_c/mail.suppression/v1/manage"
)

// provide registers bulk mail's contract providers and its settings section on app.
func (bm *BulkMail) provide(app core.App) {
	bulkmailv1.Contract.Provide(app, campaigns{bm})
	// defaults: another extension can keep the suppression list or receive the reports instead
	suppressionv1.Contract.ProvideDefault(app, suppressions{bm})
	provideSuperdash(app)
	settingsv1.Add(app, settingsSection{bm})
	apiurlv1.AddUse(app, apiurlv1.Use{Extension: Name, Text: "Unsubscribe and email settings links start with"})
	// feedback from any mail provider suppresses the address
	feedbackv1.OnEvent(app).BindFunc(func(e *feedbackv1.Event) error {
		if err := bm.handleFeedback(e); err != nil {
			return err
		}
		return e.Next()
	})
}

func bad(err error) error {
	var ce *extkit.Error
	if errors.As(err, &ce) {
		return err
	}
	return &extkit.Error{Code: "bad_request", Message: err.Error(), Status: http.StatusBadRequest}
}

// --- bulkmail/v1 -----------------------------------------------------------------------------------------------

type campaigns struct{ bm *BulkMail }

func campaignOut(rec *core.Record, err error) (bulkmailv1.Campaign, error) {
	if err != nil {
		return bulkmailv1.Campaign{}, bad(err)
	}
	raw, err := json.Marshal(rec)
	return bulkmailv1.Campaign{Campaign: raw}, err
}

func (c campaigns) Count(_ context.Context, _ extkit.Auth, in bulkmailv1.CountInput) (bulkmailv1.CountResult, error) {
	a, err := ParseAudience([]byte(in.Audience))
	if err != nil {
		return bulkmailv1.CountResult{}, bad(err)
	}
	n, sup, sample, err := c.bm.CountAudience(a, 5, in.Transactional, in.Topic)
	if err != nil {
		return bulkmailv1.CountResult{}, bad(err)
	}
	if sample == nil {
		sample = []string{}
	}
	return bulkmailv1.CountResult{Count: n, Suppressed: sup, Sample: sample}, nil
}

func (c campaigns) Start(_ context.Context, _ extkit.Auth, in bulkmailv1.StartInput) (bulkmailv1.Campaign, error) {
	return campaignOut(c.bm.StartLimit(in.Campaign, max(in.Limit, 0)))
}

func (c campaigns) Pause(_ context.Context, _ extkit.Auth, in bulkmailv1.Ref) (bulkmailv1.Campaign, error) {
	return campaignOut(c.bm.Pause(in.Campaign))
}

func (c campaigns) Resume(_ context.Context, _ extkit.Auth, in bulkmailv1.Ref) (bulkmailv1.Campaign, error) {
	return campaignOut(c.bm.Resume(in.Campaign))
}

func (c campaigns) Cancel(_ context.Context, _ extkit.Auth, in bulkmailv1.Ref) (bulkmailv1.Campaign, error) {
	return campaignOut(c.bm.Cancel(in.Campaign))
}

func (c campaigns) Preview(_ context.Context, _ extkit.Auth, in bulkmailv1.PreviewInput) (bulkmailv1.Preview, error) {
	msg, err := c.bm.Preview(in.Campaign, in.Email)
	if err != nil {
		return bulkmailv1.Preview{}, bad(err)
	}
	p := bulkmailv1.Preview{From: msg.From.String(), Subject: msg.Subject, HTML: msg.HTML, Text: msg.Text, Headers: msg.Headers}
	if len(msg.To) > 0 {
		p.To = msg.To[0].Address
	}
	return p, nil
}

func (c campaigns) Send(_ context.Context, _ extkit.Auth, in bulkmailv1.SendInput) (bulkmailv1.SendResult, error) {
	hold, err := parseHold(in.Hold)
	if err != nil {
		return bulkmailv1.SendResult{}, bad(err)
	}
	var to any
	if len(in.To) > 0 {
		if err := json.Unmarshal(in.To, &to); err != nil {
			return bulkmailv1.SendResult{}, bad(errors.New("to: " + err.Error()))
		}
	}
	res, err := c.bm.Send(in.Template, SendInput{To: to, Key: in.Key, Vars: in.Vars, Hold: hold})
	if err != nil {
		return bulkmailv1.SendResult{}, bad(err)
	}
	return bulkmailv1.SendResult{Queued: res.Queued, Skipped: res.Skipped}, nil
}

func (c campaigns) Test(_ context.Context, a extkit.Auth, in bulkmailv1.TestInput) (bulkmailv1.Sent, error) {
	if err := c.bm.testCampaign(in.Campaign, in.To, a.Email); err != nil {
		return bulkmailv1.Sent{}, bad(err)
	}
	return bulkmailv1.Sent{Sent: true}, nil
}

// --- mail.suppression/v1 ---------------------------------------------------------------------------------------

type suppressions struct{ bm *BulkMail }

func (s suppressions) status(email, topic string) (suppressionv1.Status, error) {
	st := suppressionv1.Status{Email: NormalizeEmail(email)}
	if st.Email == "" {
		return st, bad(errors.New("invalid email"))
	}
	topics, err := s.bm.UnsubscribedTopics(st.Email)
	if err != nil {
		return st, err
	}
	if len(topics) > 0 {
		st.Topics = topics
	}
	rec, err := s.bm.app.FindFirstRecordByData(SuppressionsId, "email", st.Email)
	if err == nil {
		since := rec.GetDateTime("created").Time()
		st.Suppressed, st.Reason, st.Since = true, rec.GetString("reason"), &since
		return st, nil
	}
	if topic != "" && slices.Contains(topics, topic) {
		st.Suppressed, st.Reason = true, ReasonUnsubscribed
	}
	return st, nil
}

func (s suppressions) Check(_ context.Context, _ extkit.Auth, in suppressionv1.Address) (suppressionv1.Status, error) {
	return s.status(in.Email, in.Topic)
}

func (s suppressions) Suppress(_ context.Context, _ extkit.Auth, in suppressionv1.SuppressInput) (suppressionv1.Status, error) {
	reason := in.Reason
	if reason == "" {
		reason = ReasonManual
	}
	source := in.Source
	if source == "" {
		source = "api"
	}
	if in.Topic != "" {
		if reason != ReasonUnsubscribed {
			return suppressionv1.Status{}, bad(errors.New("only an unsubscribe can be for one topic"))
		}
		if err := s.bm.addTopicUnsubscribe(s.bm.app, NormalizeEmail(in.Email), in.Topic, source, in.Campaign); err != nil {
			return suppressionv1.Status{}, bad(err)
		}
		return s.status(in.Email, in.Topic)
	}
	if _, err := s.bm.Suppress(in.Email, reason, source, in.Campaign); err != nil {
		return suppressionv1.Status{}, bad(err)
	}
	return s.status(in.Email, "")
}

func (s suppressions) Unsuppress(_ context.Context, _ extkit.Auth, in suppressionv1.Address) (suppressionv1.Status, error) {
	if in.Topic != "" {
		if err := s.bm.ResubscribeToTopic(in.Email, in.Topic); err != nil {
			return suppressionv1.Status{}, err
		}
		return s.status(in.Email, in.Topic)
	}
	if err := s.bm.Unsuppress(in.Email); err != nil {
		return suppressionv1.Status{}, err
	}
	return s.status(in.Email, "")
}

func htmlOut(status int, title, body string) extkit.RawOut {
	return extkit.RawOut{Body: io.NopCloser(strings.NewReader(page(title, body))), ContentType: "text/html; charset=utf-8", Status: status}
}

func invalidLink() extkit.RawOut {
	return htmlOut(http.StatusBadRequest, "Invalid link", "<p>This link isn't valid.</p>")
}

// manageLink is the "Email settings" link under a page, for the address the token was signed for.
func (s suppressions) manageLink(email string) string {
	return `<p><a href="` + html.EscapeString(s.bm.SettingsURL(email)) + `">Email settings</a></p>`
}

func (s suppressions) appName() string {
	if n := strings.TrimSpace(s.bm.app.Settings().Meta.AppName); n != "" {
		return n
	}
	return "our"
}

// unsubscribedPage is what an unsubscribe shows once done: from the topic, or (no topic) from everything.
func (s suppressions) unsubscribedPage(email string, topic *core.Record) extkit.RawOut {
	if topic != nil {
		return htmlOut(http.StatusOK, "Unsubscribed",
			"<p>Done. <b>"+html.EscapeString(email)+"</b> won't get &ldquo;"+html.EscapeString(topic.GetString("name"))+
				"&rdquo; emails anymore. You'll still get other "+html.EscapeString(s.appName())+" emails.</p>"+s.manageLink(email))
	}
	return htmlOut(http.StatusOK, "Unsubscribed", "<p>"+html.EscapeString(email)+" won't receive these emails anymore.</p>")
}

func (s suppressions) UnsubscribePage(_ context.Context, _ extkit.Auth, in suppressionv1.Link) (extkit.RawOut, error) {
	email, campaignId, err := s.bm.ParseUnsubscribeToken(in.T)
	if err != nil {
		return invalidLink(), nil
	}
	topic := s.bm.topicOf(campaignId)
	if sup, _ := s.bm.IsSuppressed(email); sup {
		return s.unsubscribedPage(email, nil), nil
	}
	if topic != nil {
		if out, _ := s.bm.IsUnsubscribedFrom(email, topic.Id); out {
			return s.unsubscribedPage(email, topic), nil
		}
	}
	question := `<p>Stop sending these emails to <b>` + html.EscapeString(email) + `</b>?</p>`
	if topic != nil {
		question = `<p>Unsubscribe <b>` + html.EscapeString(email) + `</b> from &ldquo;` +
			html.EscapeString(topic.GetString("name")) + `&rdquo;?</p>`
	}
	// a GET never unsubscribes: link scanners open every URL in a message
	return htmlOut(http.StatusOK, "Unsubscribe", question+
		`<form method="post"><input type="hidden" name="t" value="`+html.EscapeString(in.T)+`">`+
		`<button type="submit">Unsubscribe</button></form>`+s.manageLink(email)), nil
}

// readForm reads a urlencoded POST body (a page's form, or a one-click POST).
func readForm(in extkit.RawIn) url.Values {
	if in.Body == nil || !strings.HasPrefix(in.ContentType, "application/x-www-form-urlencoded") {
		return url.Values{}
	}
	raw, _ := io.ReadAll(io.LimitReader(in.Body, 1<<14))
	form, err := url.ParseQuery(string(raw))
	if err != nil {
		return url.Values{}
	}
	return form
}

// Unsubscribe serves both the confirm form and RFC 8058 one-click POSTs from mail providers. A link from a campaign
// with a topic unsubscribes from that topic only; any other link (no campaign, a transactional or topicless one)
// from everything.
func (s suppressions) Unsubscribe(_ context.Context, _ extkit.Auth, in extkit.RawIn) (extkit.RawOut, error) {
	form := readForm(in)
	token := in.Query.Get("t")
	if t := form.Get("t"); t != "" {
		token = t
	}
	email, campaignId, err := s.bm.ParseUnsubscribeToken(token)
	if err != nil {
		return invalidLink(), nil
	}
	source := "link"
	if form.Get("List-Unsubscribe") == "One-Click" {
		source = "one-click"
	}
	if topic := s.bm.topicOf(campaignId); topic != nil {
		if err := s.bm.UnsubscribeFromTopic(email, topic.Id, campaignId, source); err != nil {
			return extkit.RawOut{}, err
		}
		return s.unsubscribedPage(email, topic), nil
	}
	if err := s.bm.Unsubscribe(email, campaignId, source); err != nil {
		return extkit.RawOut{}, err
	}
	return s.unsubscribedPage(email, nil), nil
}

// ManagePage lists the topics the address has had mail about (and any it unsubscribed from), ticked unless it
// unsubscribed. Other topics aren't named: they belong to other audiences.
func (s suppressions) ManagePage(_ context.Context, _ extkit.Auth, in suppressionv1.Link) (extkit.RawOut, error) {
	email, _, err := s.bm.ParseUnsubscribeToken(in.T)
	if err != nil {
		return invalidLink(), nil
	}
	return s.managePage(email, in.T, "")
}

func (s suppressions) managePage(email, token, notice string) (extkit.RawOut, error) {
	topics, err := s.bm.TopicsFor(email)
	if err != nil {
		return extkit.RawOut{}, err
	}
	out, err := s.bm.UnsubscribedTopics(email)
	if err != nil {
		return extkit.RawOut{}, err
	}
	reason, err := s.bm.suppressionReason(email)
	if err != nil {
		return extkit.RawOut{}, err
	}
	var b strings.Builder
	if notice != "" {
		b.WriteString(`<p class="notice">` + notice + `</p>`)
	}
	everything := reason == ReasonUnsubscribed
	switch {
	case everything:
		b.WriteString(`<p>You're unsubscribed from everything.</p>`)
	case reason != "":
		b.WriteString(`<p>Email to this address is stopped (` + html.EscapeString(reason) + `). Contact us to get it again.</p>`)
	case len(topics) == 0:
		b.WriteString(`<p>You can stop all ` + html.EscapeString(s.appName()) + ` emails to this address, except notices about your account.</p>`)
	}
	b.WriteString(`<form method="post"><input type="hidden" name="t" value="` + html.EscapeString(token) + `">`)
	// each topic shows its own choice even while unsubscribed from everything (greyed out), so subscribing again
	// brings them back as they were
	disabled := ""
	if everything {
		disabled = " disabled"
	}
	for _, t := range topics {
		checked := ""
		if !slices.Contains(out, t.Id) {
			checked = " checked"
		}
		b.WriteString(`<label class="topic"><input type="checkbox" name="topic" value="` + html.EscapeString(t.Id) + `"` + checked + disabled + `> <span><b>` +
			html.EscapeString(t.GetString("name")) + `</b>`)
		if d := strings.TrimSpace(t.GetString("description")); d != "" {
			b.WriteString(`<br><small>` + html.EscapeString(d) + `</small>`)
		}
		b.WriteString(`</span></label>`)
	}
	b.WriteString(`<p class="actions">`)
	if everything {
		b.WriteString(`<button type="submit" name="action" value="resubscribe" class="link">Subscribe again</button>`)
	} else {
		if len(topics) > 0 {
			b.WriteString(`<button type="submit" name="action" value="save">Save</button>`)
			b.WriteString(`<button type="submit" name="action" value="all" class="link">Unsubscribe from everything</button>`)
		} else {
			b.WriteString(`<button type="submit" name="action" value="all">Unsubscribe from everything</button>`)
		}
	}
	b.WriteString(`</p></form>`)
	return htmlOut(http.StatusOK, "Email settings for "+email, b.String()), nil
}

// Manage saves the preferences form.
func (s suppressions) Manage(_ context.Context, _ extkit.Auth, in extkit.RawIn) (extkit.RawOut, error) {
	form := readForm(in)
	token := in.Query.Get("t")
	if t := form.Get("t"); t != "" {
		token = t
	}
	email, _, err := s.bm.ParseUnsubscribeToken(token)
	if err != nil {
		return invalidLink(), nil
	}
	keep := form["topic"]
	switch form.Get("action") {
	case "all":
		// the topics are saved as ticked, so subscribing again brings them back
		if err := s.bm.SetPreferences(email, keep, true, "manage"); err != nil {
			return extkit.RawOut{}, err
		}
		return s.managePage(email, token, "Done.")
	case "resubscribe":
		if err := s.bm.resubscribeToAll(email); err != nil {
			return extkit.RawOut{}, err
		}
		return s.managePage(email, token, "Done: you're subscribed again to the topics ticked below.")
	}
	if err := s.bm.SetPreferences(email, keep, false, "manage"); err != nil {
		return extkit.RawOut{}, err
	}
	return s.managePage(email, token, "Saved.")
}

// --- settings/v1 -----------------------------------------------------------------------------------------------

type settingsSection struct{ bm *BulkMail }

type settingsResponse struct {
	Settings
	Rate      float64 `json:"rate"`
	Daily     int     `json:"daily"` // 0: no daily limit
	SentToday int     `json:"sentToday"`
	Allowed   bool    `json:"allowed"`
	// DefaultFooter is the footer used when Footer is empty: pocketone.yaml's, else the built-in one.
	DefaultFooter string `json:"defaultFooter"`
}

func (s settingsSection) Info() settingsv1.Info {
	return settingsv1.Info{Extension: Name, Title: "Bulk mail",
		Description: "The campaign footer, and what a bounce or complaint does.",
		Fields: []settingsv1.Field{
			{Key: "postalAddress", Label: "Postal address", Type: settingsv1.FieldTextarea,
				Help: "Shown in every campaign footer. Anti-spam laws require one, so campaigns that aren't transactional wait for it."},
			{Key: "footer", Label: "Footer", Type: settingsv1.FieldTextarea,
				Help: "Ends every campaign that isn't transactional. HTML with {{unsubscribe_url}} and {{postal_address}} (both required), {{settings_url}}, {{topic}} and {{app_name}}. Empty it and save to go back to the default, which comes from pocketone.yaml (bulkmail.footer) or is built in."},
			{Key: "sendWithoutReporting", Label: "Send without bounce reporting", Type: settingsv1.FieldBool,
				Help: "Campaigns wait until bounces and spam complaints are known to reach this app. Tick this to send anyway, for a mail server that doesn't report them: addresses that bounce or complain keep getting mail, which can get your mail blocked."},
			{Key: "unverifyOnBounce", Label: "Unverify accounts on a bounce", Type: settingsv1.FieldBool,
				Help: "The address no longer works, so its accounts are marked unverified: mail that checks verified stops until the owner confirms an address again."},
			{Key: "complaintUnsubscribesAll", Label: "Unsubscribe from everything on a spam complaint", Type: settingsv1.FieldBool,
				Help: "Off: a complaint unsubscribes the address only from the topic of the campaign they complained about (from everything when that isn't known, or the campaign was transactional)."},
		}}
}

func (s settingsSection) Get(context.Context) (json.RawMessage, error) {
	bm := s.bm
	cur, err := bm.Settings()
	if err != nil {
		return nil, err
	}
	rate, daily, sent, err := bm.Limits()
	if err != nil {
		return nil, err
	}
	res := settingsResponse{
		Settings:      cur,
		Rate:          rate,
		Daily:         daily,
		SentToday:     sent,
		Allowed:       daily != NoBulkMail,
		DefaultFooter: bm.defaultFooter(),
	}
	res.Secret = ""
	return json.Marshal(res)
}

func (s settingsSection) Save(ctx context.Context, values json.RawMessage) (json.RawMessage, error) {
	cur, err := s.bm.Settings()
	if err != nil {
		return nil, err
	}
	cur.Secret = "" // empty = keep
	if err := json.Unmarshal(values, &cur); err != nil {
		return nil, &extkit.Error{Code: "bad_request", Message: "invalid settings", Status: 400}
	}
	cur.Footer = strings.ReplaceAll(cur.Footer, "\r\n", "\n")
	// the default is saved as none, so it follows pocketone.yaml
	if f := strings.TrimSpace(cur.Footer); f == "" || f == strings.TrimSpace(s.bm.defaultFooter()) {
		cur.Footer = ""
	} else if err := validateFooter(cur.Footer); err != nil {
		return nil, &extkit.Error{Code: "bad_request", Message: err.Error(), Status: 400}
	}
	if err := s.bm.SaveSettings(cur); err != nil {
		return nil, err
	}
	return s.Get(ctx)
}

func page(title, body string) string {
	return `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">` +
		`<title>` + html.EscapeString(title) + `</title><style>body{font:16px/1.5 system-ui,sans-serif;max-width:32rem;margin:15vh auto;padding:0 1rem;color:#222}` +
		`button{font:inherit;padding:.5rem 1.25rem;border:0;border-radius:6px;background:#222;color:#fff;cursor:pointer}` +
		`button.secondary{background:#eee;color:#222}label.topic{display:flex;gap:.6rem;align-items:flex-start;margin:.6rem 0}` +
		`label.topic input{margin-top:.35rem}label.topic:has(input:disabled){opacity:.45}.actions{display:flex;align-items:center;gap:1rem}button.link{background:none;padding:0;color:#999;font-size:.85rem;text-decoration:underline}button.link:hover{color:#555}small{color:#666}.notice{padding:.5rem .75rem;background:#eef7ee;border-radius:6px}</style></head><body>` +
		`<h1>` + html.EscapeString(title) + `</h1>` + body + `</body></html>`
}
