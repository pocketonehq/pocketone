package bulkmail

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func newTopic(t *testing.T, bm *BulkMail, name string) *core.Record {
	t.Helper()
	tp, err := bm.CreateTopic(name, "")
	if err != nil {
		t.Fatal(err)
	}
	return tp
}

// ledgerRow adds a row to a ledger (SendsCollection with field "campaign", TemplateSendsCollection with "template")
// as if the engine had handled it.
func ledgerRow(t *testing.T, app core.App, collection, field, id, email, status string) {
	t.Helper()
	col, err := app.FindCollectionByNameOrId(collection)
	if err != nil {
		t.Fatal(err)
	}
	r := core.NewRecord(col)
	r.Set(field, id)
	r.Set("email", email)
	r.Set("status", status)
	if err := app.Save(r); err != nil {
		t.Fatal(err)
	}
}

// received records that email was sent a campaign about each topic, so the preferences page shows them.
func received(t *testing.T, app core.App, email string, topics ...*core.Record) {
	t.Helper()
	for _, tp := range topics {
		ledgerRow(t, app, SendsCollection, "campaign", newCampaign(t, app, map[string]any{"topic": tp.Id}).Id, email, SendSent)
	}
}

func sendRow(t *testing.T, app core.App, campaignId, email string) *core.Record {
	t.Helper()
	r, err := app.FindFirstRecordByFilter(SendsCollection, "campaign = {:c} && email = {:e}",
		map[string]any{"c": campaignId, "e": email})
	if err != nil {
		t.Fatalf("no ledger row for %s: %v", email, err)
	}
	return r
}

// A campaign about a topic skips whoever unsubscribed from that topic, and only them; other topics and
// transactional mail still reach them.
func TestTopicUnsubscribeSkipsOnlyThatTopic(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	users := verifiedUsers(t, app)
	ann := NormalizeEmail(users[0].Email())
	speakers, sponsors := newTopic(t, bm, "New speakers"), newTopic(t, bm, "New sponsors")
	if sponsors.GetInt("sort") <= speakers.GetInt("sort") {
		t.Fatalf("a new topic goes last: %d, %d", speakers.GetInt("sort"), sponsors.GetInt("sort"))
	}
	if err := bm.UnsubscribeFromTopic(users[0].Email(), sponsors.Id, "", "test"); err != nil {
		t.Fatal(err)
	}
	// twice is fine
	if err := bm.UnsubscribeFromTopic(ann, sponsors.Id, "", "test"); err != nil {
		t.Fatal(err)
	}

	a := Audience{Collection: "users", Filter: "verified = true", EmailField: "email"}
	if n, sup, _, err := bm.CountAudience(a, 0, false, sponsors.Id); err != nil || n != len(users)-1 || sup != 1 {
		t.Fatalf("count for the topic: %d suppressed %d (%v)", n, sup, err)
	}

	c := newCampaign(t, app, map[string]any{"topic": sponsors.Id})
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if s := sendRow(t, app, c.Id, ann); s.GetString("status") != SendSkipped || s.GetString("reason") != reasonTopicUnsubscribed {
		t.Fatalf("ann: %s %q", s.GetString("status"), s.GetString("reason"))
	}

	// unsubscribing after queueing still wins at send time
	other := newCampaign(t, app, map[string]any{"topic": speakers.Id})
	if _, err := bm.Start(other.Id); err != nil {
		t.Fatal(err)
	}
	bob := NormalizeEmail(users[1].Email())
	if err := bm.UnsubscribeFromTopic(bob, speakers.Id, "", "test"); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	if s := sendRow(t, app, other.Id, ann); s.GetString("status") != SendSent {
		t.Fatalf("ann should get New speakers: %s %q", s.GetString("status"), s.GetString("reason"))
	}
	if s := sendRow(t, app, other.Id, bob); s.GetString("status") != SendSkipped || s.GetString("reason") != reasonTopicUnsubscribed {
		t.Fatalf("bob: %s %q", s.GetString("status"), s.GetString("reason"))
	}

	// a transactional campaign has no topic, even if one was set
	tx := newCampaign(t, app, map[string]any{"transactional": true, "topic": sponsors.Id})
	if tx.GetString("topic") != "" {
		t.Fatal("a transactional campaign kept its topic")
	}

	// a topic in use can't be deleted; unused, it goes with its unsubscribes
	if err := app.Delete(sponsors); err == nil {
		t.Fatal("deleted a topic campaigns use")
	}
	unused := newTopic(t, bm, "Unused")
	_ = bm.UnsubscribeFromTopic(ann, unused.Id, "", "test")
	if err := app.Delete(unused); err != nil {
		t.Fatal(err)
	}
	if out, _ := bm.UnsubscribedTopics(ann); len(out) != 1 || out[0] != sponsors.Id {
		t.Fatalf("unsubscribes after delete: %v", out)
	}
}

// A topic's message names the topic, links to that topic's unsubscribe and to the full list, and carries List-Id.
func TestTopicFooterAndHeaders(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	app.Settings().Meta.AppName = "PocketCon"
	tp := newTopic(t, bm, "New sponsors")
	c := newCampaign(t, app, map[string]any{"topic": tp.Id, "html": "<p>Hi. {{topic}} {{settings_url}}</p>"})
	msg, err := bm.Preview(c.Id, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`">Unsubscribe</a> &middot; <a href="https://app.test/api/_c/mail.suppression/v1/manage?t=`,
		`">Settings</a>`, "<p>Hi. New sponsors https://app.test/"} {
		if !strings.Contains(msg.HTML, want) {
			t.Errorf("html lacks %q: %s", want, msg.HTML)
		}
	}
	if strings.Contains(msg.HTML, "emails from") || !strings.Contains(msg.Text, "Settings: https://") {
		t.Errorf("footer: %s %s", msg.HTML, msg.Text)
	}
	if got := msg.Headers["List-Id"]; got != `"New sponsors" <new-sponsors.app.test>` {
		t.Errorf("List-Id %q", got)
	}

	// no topic (a preview still works; sending is refused): the same two links, no List-Id
	plain := newCampaign(t, app, map[string]any{"topic": ""})
	msg, _ = bm.Preview(plain.Id, "")
	if !strings.Contains(msg.HTML, ">Settings</a>") || msg.Headers["List-Id"] != "" {
		t.Errorf("topicless: %s %v", msg.HTML, msg.Headers)
	}
}

// The unsubscribe link of a campaign with a topic removes that topic only (page and one-click); a link without one
// unsubscribes from everything. The preferences page saves the topics kept, or everything off.
func TestTopicUnsubscribeAndManagePages(t *testing.T) {
	app, bm := newApp(t, Config{})
	app.Settings().Meta.AppName = "PocketCon"
	speakers, sponsors := newTopic(t, bm, "New speakers"), newTopic(t, bm, "New sponsors")
	c := newCampaign(t, app, map[string]any{"topic": sponsors.Id})
	const ann = "ann@example.test"
	// ann got both topics' mail, so the preferences page shows both
	ledgerRow(t, app, SendsCollection, "campaign", c.Id, ann, SendSent)
	received(t, app, ann, speakers)
	token := bm.UnsubscribeToken(ann, c.Id)
	manage := bm.UnsubscribeToken(ann, "")
	form := func(v url.Values) *strings.Reader { return strings.NewReader(v.Encode()) }
	formHeaders := map[string]string{"Content-Type": "application/x-www-form-urlencoded"}

	factory := func(testing.TB) *tests.TestApp { return app }
	scenarios := []tests.ApiScenario{
		{
			Name: "GET asks about the topic", Method: http.MethodGet,
			URL: "/api/_c/mail.suppression/v1/unsubscribe?t=" + token, ExpectedStatus: 200,
			ExpectedContent: []string{"from &ldquo;New sponsors&rdquo;?", `method="post"`, "Email settings"},
			TestAppFactory:  factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				if out, _ := bm.UnsubscribedTopics(ann); len(out) != 0 {
					t.Fatal("GET unsubscribed")
				}
			},
		},
		{
			Name: "one-click unsubscribes from the topic only", Method: http.MethodPost,
			URL:  "/api/_c/mail.suppression/v1/unsubscribe?t=" + token,
			Body: strings.NewReader("List-Unsubscribe=One-Click"), Headers: formHeaders,
			ExpectedStatus: 200, ExpectedContent: []string{"Done.", "still get other PocketCon emails"},
			TestAppFactory: factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				if out, _ := bm.UnsubscribedTopics(ann); len(out) != 1 || out[0] != sponsors.Id {
					t.Fatalf("topics: %v", out)
				}
				if s, _ := bm.IsSuppressed(ann); s {
					t.Fatal("suppressed from everything")
				}
			},
		},
		{
			Name: "preferences show the topics received, ticked unless unsubscribed", Method: http.MethodGet,
			URL: "/api/_c/mail.suppression/v1/manage?t=" + manage, ExpectedStatus: 200,
			ExpectedContent: []string{"Email settings for ann@example.test",
				`value="` + speakers.Id + `" checked`, `value="` + sponsors.Id + `">`, "Unsubscribe from everything"},
			TestAppFactory: factory,
		},
		{
			Name: "save keeps the ticked topics", Method: http.MethodPost,
			URL:  "/api/_c/mail.suppression/v1/manage",
			Body: form(url.Values{"t": {manage}, "action": {"save"}, "topic": {sponsors.Id}}), Headers: formHeaders,
			ExpectedStatus: 200, ExpectedContent: []string{"Saved."},
			TestAppFactory: factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				if out, _ := bm.UnsubscribedTopics(ann); len(out) != 1 || out[0] != speakers.Id {
					t.Fatalf("topics: %v", out)
				}
			},
		},
		{
			Name: "unsubscribe from everything", Method: http.MethodPost,
			URL:  "/api/_c/mail.suppression/v1/manage",
			Body: form(url.Values{"t": {manage}, "action": {"all"}}), Headers: formHeaders,
			ExpectedStatus: 200, ExpectedContent: []string{"unsubscribed from everything"},
			TestAppFactory: factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				if s, _ := bm.IsSuppressed(ann); !s {
					t.Fatal("not suppressed")
				}
			},
		},
		{
			Name: "ticking a topic again lifts the unsubscribe from everything", Method: http.MethodPost,
			URL:  "/api/_c/mail.suppression/v1/manage",
			Body: form(url.Values{"t": {manage}, "action": {"save"}, "topic": {speakers.Id, sponsors.Id}}), Headers: formHeaders,
			ExpectedStatus: 200, ExpectedContent: []string{"Saved.", `value="` + sponsors.Id + `" checked`},
			TestAppFactory: factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				if s, _ := bm.IsSuppressed(ann); s {
					t.Fatal("still suppressed")
				}
				if out, _ := bm.UnsubscribedTopics(ann); len(out) != 0 {
					t.Fatalf("topics: %v", out)
				}
			},
		},
		{
			Name: "a link without a topic unsubscribes from everything", Method: http.MethodPost,
			URL:  "/api/_c/mail.suppression/v1/unsubscribe?t=" + bm.UnsubscribeToken("bob@example.test", ""),
			Body: strings.NewReader("List-Unsubscribe=One-Click"), Headers: formHeaders,
			ExpectedStatus: 200, ExpectedContent: []string{"won't receive"},
			TestAppFactory: factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				if s, _ := bm.IsSuppressed("bob@example.test"); !s {
					t.Fatal("not suppressed")
				}
			},
		},
		{
			Name: "bad token on the preferences page", Method: http.MethodGet, URL: "/api/_c/mail.suppression/v1/manage?t=nope",
			ExpectedStatus: 400, ExpectedContent: []string{"isn't valid"}, TestAppFactory: factory,
		},
	}
	for _, s := range scenarios {
		s.DisableTestAppCleanup = true
		s.Test(t)
	}
	bm.StopSender()
}

// The preferences page shows only the topics an address got mail about (campaign or mail template, actually sent),
// plus those it unsubscribed from; it never names the others, and saving never changes them.
func TestPreferencesShowOnlyTopicsReceived(t *testing.T) {
	app, bm := newApp(t, Config{})
	app.Settings().Meta.AppName = "PocketCon"
	byCampaign, byTemplate := newTopic(t, bm, "Speakers"), newTopic(t, bm, "Welcome series")
	other, notSent, unsubOnly := newTopic(t, bm, "Hacker LTD"), newTopic(t, bm, "Failed topic"), newTopic(t, bm, "Old news")
	const ann, bob = "ann@example.test", "bob@example.test"

	ledgerRow(t, app, SendsCollection, "campaign", newCampaign(t, app, map[string]any{"topic": byCampaign.Id}).Id, ann, SendSent)
	tpl := newMailTemplate(t, app, map[string]any{"transactional": false, "topic": byTemplate.Id})
	ledgerRow(t, app, TemplateSendsCollection, "template", tpl.Id, ann, SendSent)
	// mail that never went out doesn't count, nor someone else's
	failed := newCampaign(t, app, map[string]any{"topic": notSent.Id})
	ledgerRow(t, app, SendsCollection, "campaign", failed.Id, ann, SendFailed)
	ledgerRow(t, app, SendsCollection, "campaign", failed.Id, "carol@example.test", SendSent)
	ledgerRow(t, app, SendsCollection, "campaign", newCampaign(t, app, map[string]any{"topic": other.Id}).Id, bob, SendSent)
	// a transactional send has no topic
	ledgerRow(t, app, SendsCollection, "campaign", newCampaign(t, app, map[string]any{"transactional": true}).Id, ann, SendSent)
	if err := bm.UnsubscribeFromTopic(ann, unsubOnly.Id, "", "test"); err != nil {
		t.Fatal(err)
	}

	names := func(recs []*core.Record) string {
		var out []string
		for _, r := range recs {
			out = append(out, r.GetString("name"))
		}
		return strings.Join(out, ", ")
	}
	got, err := bm.TopicsFor("ANN@example.test")
	if err != nil || names(got) != "Speakers, Welcome series, Old news" {
		t.Fatalf("ann's topics: %q %v", names(got), err)
	}
	if got, _ := bm.TopicsFor("nobody@example.test"); len(got) != 0 {
		t.Fatalf("nobody's topics: %q", names(got))
	}

	manage := bm.UnsubscribeToken(ann, "")
	form := func(v url.Values) *strings.Reader { return strings.NewReader(v.Encode()) }
	formHeaders := map[string]string{"Content-Type": "application/x-www-form-urlencoded"}
	factory := func(testing.TB) *tests.TestApp { return app }
	unsubscribed := func(t testing.TB, email string) []string {
		out, err := bm.UnsubscribedTopics(email)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	scenarios := []tests.ApiScenario{
		{
			Name: "ann sees only the topics mailed to ann", Method: http.MethodGet,
			URL: "/api/_c/mail.suppression/v1/manage?t=" + manage, ExpectedStatus: 200,
			ExpectedContent: []string{`value="` + byCampaign.Id + `" checked`, `value="` + byTemplate.Id + `" checked`,
				`value="` + unsubOnly.Id + `">`, "<b>Old news</b>", `class="link">Unsubscribe from everything`},
			NotExpectedContent: []string{"Hacker LTD", other.Id, "Failed topic", notSent.Id},
			TestAppFactory:     factory,
		},
		{
			Name: "a forged topic in the form changes nothing it names", Method: http.MethodPost,
			URL:  "/api/_c/mail.suppression/v1/manage",
			Body: form(url.Values{"t": {manage}, "action": {"save"}, "topic": {byCampaign.Id, other.Id}}), Headers: formHeaders,
			ExpectedStatus: 200, ExpectedContent: []string{"Saved."}, NotExpectedContent: []string{"Hacker LTD"},
			TestAppFactory: factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				out := unsubscribed(t, ann)
				if len(out) != 2 || !slices.Contains(out, byTemplate.Id) || !slices.Contains(out, unsubOnly.Id) {
					t.Fatalf("ann's unsubscribes: %v", out)
				}
				if s, _ := bm.IsSuppressed(ann); s {
					t.Fatal("suppressed from everything")
				}
			},
		},
		{
			Name: "only unseen topics ticked counts as none kept", Method: http.MethodPost,
			URL:  "/api/_c/mail.suppression/v1/manage",
			Body: form(url.Values{"t": {manage}, "action": {"save"}, "topic": {other.Id}}), Headers: formHeaders,
			ExpectedStatus: 200, ExpectedContent: []string{"unsubscribed from everything"},
			TestAppFactory: factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				if out := unsubscribed(t, ann); len(out) != 3 || slices.Contains(out, other.Id) || slices.Contains(out, notSent.Id) {
					t.Fatalf("ann's unsubscribes: %v", out)
				}
				if s, _ := bm.IsSuppressed(ann); !s {
					t.Fatal("not suppressed")
				}
			},
		},
		{
			Name: "an address with no topic mail gets just the everything button", Method: http.MethodGet,
			URL:            "/api/_c/mail.suppression/v1/manage?t=" + bm.UnsubscribeToken("dan@example.test", ""),
			ExpectedStatus: 200,
			ExpectedContent: []string{"stop all PocketCon emails to this address",
				`<button type="submit" name="action" value="all">Unsubscribe from everything</button>`},
			NotExpectedContent: []string{`type="checkbox"`, "Speakers", "Hacker LTD", `value="save"`},
			TestAppFactory:     factory,
		},
		{
			Name: "and it works", Method: http.MethodPost,
			URL:     "/api/_c/mail.suppression/v1/manage",
			Body:    form(url.Values{"t": {bm.UnsubscribeToken("dan@example.test", "")}, "action": {"all"}, "topic": {other.Id}}),
			Headers: formHeaders, ExpectedStatus: 200, ExpectedContent: []string{"unsubscribed from everything"},
			NotExpectedContent: []string{"Hacker LTD"},
			TestAppFactory:     factory,
			AfterTestFunc: func(t testing.TB, _ *tests.TestApp, _ *http.Response) {
				if s, _ := bm.IsSuppressed("dan@example.test"); !s {
					t.Fatal("not suppressed")
				}
				if out := unsubscribed(t, "dan@example.test"); len(out) != 0 {
					t.Fatalf("dan's unsubscribes: %v", out)
				}
			},
		},
	}
	for _, s := range scenarios {
		s.DisableTestAppCleanup = true
		s.Test(t)
	}
	bm.StopSender()
}

// The footer is the built-in one, else pocketone.yaml's (Config.Footer), else the Footer setting; each must carry the
// unsubscribe link.
func TestFooterLayers(t *testing.T) {
	app, bm := newApp(t, Config{Footer: `<a href="{{unsubscribe_url}}">Stop</a> | <a href="{{settings_url}}">Prefs</a> {{postal_address}}`})
	tp := newTopic(t, bm, "News")
	c := newCampaign(t, app, map[string]any{"topic": tp.Id})

	msg, err := bm.Preview(c.Id, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg.HTML, `">Stop</a> | <a href="https://app.test/api/_c/mail.suppression/v1/manage?t=`) ||
		!strings.Contains(msg.Text, "Stop: https://app.test/api/_c/mail.suppression/v1/unsubscribe?t=") {
		t.Fatalf("yaml footer: %s\n%s", msg.HTML, msg.Text)
	}

	s, _ := bm.Settings()
	s.Footer = `{{app_name}}: <a href="{{unsubscribe_url}}">Leave {{topic}}</a><br>{{postal_address}}`
	s.PostalAddress = "1 Main St\nTown"
	if err := bm.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	app.Settings().Meta.AppName = "Acme & Co"
	msg, _ = bm.Preview(c.Id, "")
	if !strings.Contains(msg.HTML, `Acme &amp; Co: <a href=`) || !strings.Contains(msg.HTML, `>Leave News</a><br>1 Main St<br>Town</div>`) {
		t.Fatalf("setting footer: %s", msg.HTML)
	}
	if !strings.Contains(msg.Text, "Leave News: https://") || !strings.Contains(msg.Text, "1 Main St\nTown") {
		t.Fatalf("setting footer text: %s", msg.Text)
	}

	// the settings section refuses a footer without the unsubscribe link, and reports the default
	raw, err := settingsSection{bm}.Save(context.Background(), []byte(`{"footer":"<a href=\"{{settings_url}}\">Prefs</a>"}`))
	if err == nil {
		t.Fatalf("saved a footer without an unsubscribe link: %s", raw)
	}
	raw, err = settingsSection{bm}.Save(context.Background(), []byte(`{"footer":"  "}`))
	if err != nil || !strings.Contains(string(raw), `"footer":""`) || !strings.Contains(string(raw), `\u003eStop\u003c/a\u003e | `) {
		t.Fatalf("reset: %s %v", raw, err)
	}
	if _, err := Register(app, Config{Footer: "no link"}); err == nil {
		t.Fatal("a yaml footer without an unsubscribe link was accepted")
	}

	// the built-in one
	_, bm2 := newApp(t, Config{})
	if bm2.defaultFooter() != DefaultFooter {
		t.Fatal("no built-in default")
	}
}

func TestPostalAddressRequired(t *testing.T) {
	app, bm := newApp(t, Config{})
	s, _ := bm.Settings()
	s.PostalAddress = "  "
	if err := bm.SaveSettings(s); err != nil {
		t.Fatal(err)
	}

	c := newCampaign(t, app, nil)
	if _, err := bm.Start(c.Id); !errors.Is(err, errNoPostal) {
		t.Fatalf("started without a postal address: %v", err)
	}
	if err := bm.Test(c.Id, "me@example.test"); !errors.Is(err, errNoPostal) {
		t.Fatalf("test-sent without a postal address: %v", err)
	}
	// a transactional campaign has no footer, so it needs none
	tc := newCampaign(t, app, map[string]any{"transactional": true})
	if _, err := bm.Start(tc.Id); err != nil {
		t.Fatalf("transactional: %v", err)
	}
	drain(t, bm)

	// cleared mid-send: the campaign pauses and resumes only once it's back
	s.PostalAddress = "1 Main St"
	if err := bm.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatal(err)
	}
	s.PostalAddress = ""
	if err := bm.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	drain(t, bm)
	c, _ = bm.campaign(c.Id)
	if c.GetString("status") != StatusPaused || c.GetInt("sent") != 0 || !strings.Contains(c.GetString("status_reason"), "postal address") {
		t.Fatalf("status %s, sent %d, reason %q", c.GetString("status"), c.GetInt("sent"), c.GetString("status_reason"))
	}
	if _, err := bm.Resume(c.Id); !errors.Is(err, errNoPostal) {
		t.Fatalf("resumed without a postal address: %v", err)
	}

	// and every footer has to show it
	if err := validateFooter(`<a href="{{unsubscribe_url}}">Unsubscribe</a>`); err == nil {
		t.Fatal("a footer without {{postal_address}} was accepted")
	}
}

func TestPreviewFooter(t *testing.T) {
	_, bm := newApp(t, Config{})
	newTopic(t, bm, "Deep dives")

	// empty renders the default, with the sample reader's links and the topic
	h, txt, err := bm.PreviewFooter("", "1 Main St\nTown")
	if !strings.Contains(h, `<div style="color:#999;font-size:11px;line-height:1.5"><a href=`) || !strings.Contains(h, `style="color:#999">Settings</a>`) {
		t.Fatalf("default footer isn't small and grey: %s", h)
	}
	if err != nil || !strings.Contains(h, `">Unsubscribe</a> &middot; <a href="https://app.test/api/_c/mail.suppression/v1/manage?t=`) ||
		!strings.Contains(h, "1 Main St<br>Town") || !strings.Contains(txt, "Settings: https://app.test/") {
		t.Fatalf("default: %v\n%s\n%s", err, h, txt)
	}
	h, _, err = bm.PreviewFooter(`<a href="{{unsubscribe_url}}">Leave {{topic}}</a> {{postal_address}}`, "1 Main St")
	if err != nil || !strings.Contains(h, ">Leave Deep dives</a> 1 Main St") {
		t.Fatalf("custom: %v %s", err, h)
	}
	// a footer that can't be saved still renders, with the reason
	h, _, err = bm.PreviewFooter(`<a href="{{settings_url}}">Prefs</a>`, "1 Main St")
	if err == nil || !strings.Contains(h, ">Prefs</a>") {
		t.Fatalf("no unsubscribe link: %v %s", err, h)
	}
	if _, _, err = bm.PreviewFooter("", ""); err == nil || !strings.Contains(err.Error(), "Postal address") {
		t.Fatalf("no postal address: %v", err)
	}
	if _, _, err = bm.PreviewFooter("{{if}}", "1 Main St"); err == nil {
		t.Fatal("a broken template rendered")
	}
}

// The footer preview is Bulk Mail's own unpublished route, for superusers, and not a bulkmail/v1 operation.
func TestPreviewFooterRoute(t *testing.T) {
	app, bm := newApp(t, Config{})
	factory := func(testing.TB) *tests.TestApp { return app }
	auth := map[string]string{"Authorization": superuserToken}
	for _, sc := range []tests.ApiScenario{
		{Name: "default footer", Method: http.MethodPost, URL: "/api/_ext/bulkmail/preview-footer", Headers: auth,
			Body: strings.NewReader(`{"footer":"","postalAddress":"1 Main St"}`), ExpectedStatus: 200,
			ExpectedContent: []string{`"html":`, `1 Main St`}, TestAppFactory: factory},
		{Name: "a footer that can't be used", Method: http.MethodPost, URL: "/api/_ext/bulkmail/preview-footer", Headers: auth,
			Body: strings.NewReader(`{"footer":"no links","postalAddress":"1 Main St"}`), ExpectedStatus: 200,
			ExpectedContent: []string{`"error":`}, TestAppFactory: factory},
		{Name: "bounce reporting status", Method: http.MethodGet, URL: "/api/_ext/bulkmail/reporting", Headers: auth,
			ExpectedStatus: 200, ExpectedContent: []string{`"ok":false`, `"summary":"No mail provider extension`}, TestAppFactory: factory},
		{Name: "reporting as guest", Method: http.MethodGet, URL: "/api/_ext/bulkmail/reporting",
			ExpectedStatus: 401, ExpectedContent: []string{`"data":{}`}, TestAppFactory: factory},
		{Name: "guest", Method: http.MethodPost, URL: "/api/_ext/bulkmail/preview-footer",
			Body: strings.NewReader(`{}`), ExpectedStatus: 401, ExpectedContent: []string{`"data":{}`}, TestAppFactory: factory},
		{Name: "not in the contract", Method: http.MethodPost, URL: "/api/_c/bulkmail/v1/preview-footer", Headers: auth,
			Body: strings.NewReader(`{}`), ExpectedStatus: 404, ExpectedContent: []string{`"data":{}`}, TestAppFactory: factory},
	} {
		sc.DisableTestAppCleanup = true
		sc.Test(t)
	}
	// status isn't a setting: settings/v1 doesn't carry it
	got, err := settingsSection{bm}.Get(t.Context())
	if err != nil || strings.Contains(string(got), `"reporting"`) {
		t.Fatalf("settings: %s %v", got, err)
	}
	bm.StopSender()
}

// A campaign or mail template that isn't transactional needs a topic to send, so its unsubscribe link never
// unsubscribes from everything. A transactional one needs none.
func TestTopicRequiredToSend(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})

	c := newCampaign(t, app, map[string]any{"topic": ""})
	if _, err := bm.Start(c.Id); !errors.Is(err, errNoTopic) {
		t.Fatalf("started without a topic: %v", err)
	}
	if err := bm.Test(c.Id, "me@example.test"); !errors.Is(err, errNoTopic) {
		t.Fatalf("test-sent without a topic: %v", err)
	}
	if app.TestMailer.TotalSend() != 0 {
		t.Fatalf("sent %d messages", app.TestMailer.TotalSend())
	}

	tc := newCampaign(t, app, map[string]any{"topic": "", "transactional": true})
	if _, err := bm.Start(tc.Id); err != nil {
		t.Fatalf("transactional without a topic: %v", err)
	}
	drain(t, bm)

	newMailTemplate(t, app, map[string]any{"name": "news", "transactional": false})
	if _, err := bm.Send("news", SendInput{To: "a@example.test"}); !errors.Is(err, errNoTopic) {
		t.Fatalf("template sent without a topic: %v", err)
	}
	if err := bm.TestTemplate("news", "me@example.test", nil); !errors.Is(err, errNoTopic) {
		t.Fatalf("template test-sent without a topic: %v", err)
	}
}

// Unsubscribing from everything, by the button or by saving with every topic off, is one suppression, so a topic
// added later doesn't reach them. A bounced address keeps its reason (which also stops transactional mail).
func TestUnsubscribeFromEverythingCoversNewTopics(t *testing.T) {
	app, bm := newApp(t, Config{Rate: 1000})
	news := newTopic(t, bm, "News")
	const ann, bob = "ann@example.test", "bob@example.test"
	received(t, app, ann, news)
	received(t, app, bob, news)

	if err := bm.SetPreferences(ann, nil, false, "manage"); err != nil {
		t.Fatal(err)
	}
	if reason, _ := bm.suppressionReason(ann); reason != ReasonUnsubscribed {
		t.Fatalf("saving with every topic off: reason %q", reason)
	}
	later := newTopic(t, bm, "Added later")
	c := newCampaign(t, app, map[string]any{"topic": later.Id})
	skip, err := bm.skipCheck(false, later.Id)
	if err != nil {
		t.Fatal(err)
	}
	if why := skip(ann); why != "suppressed" {
		t.Fatalf("a new topic's campaign %s would reach ann: %q", c.Id, why)
	}

	// keeping a topic again lifts the unsubscribe from everything
	if err := bm.SetPreferences(ann, []string{news.Id}, false, "manage"); err != nil {
		t.Fatal(err)
	}
	if reason, _ := bm.suppressionReason(ann); reason != "" {
		t.Fatalf("kept a topic, still suppressed: %q", reason)
	}

	// a bounced address stays bounced, by the button or by saving
	if _, err := bm.Suppress(bob, ReasonBounced, "ses", ""); err != nil {
		t.Fatal(err)
	}
	if err := bm.unsubscribeFromAll(bob, "manage"); err != nil {
		t.Fatal(err)
	}
	if err := bm.SetPreferences(bob, nil, false, "manage"); err != nil {
		t.Fatal(err)
	}
	if reason, _ := bm.suppressionReason(bob); reason != ReasonBounced {
		t.Fatalf("bounced address became %q", reason)
	}
}

// "Unsubscribe from everything" keeps the topic choices underneath it: unticking it later brings them back.
func TestEverythingKeepsTopicChoices(t *testing.T) {
	app, bm := newApp(t, Config{})
	news, tips := newTopic(t, bm, "News"), newTopic(t, bm, "Tips")
	const ann = "ann@example.test"
	received(t, app, ann, news, tips)

	// keeps Tips only, and ticks everything
	if err := bm.SetPreferences(ann, []string{tips.Id}, true, "manage"); err != nil {
		t.Fatal(err)
	}
	if reason, _ := bm.suppressionReason(ann); reason != ReasonUnsubscribed {
		t.Fatalf("everything: reason %q", reason)
	}
	if out, _ := bm.UnsubscribedTopics(ann); len(out) != 1 || out[0] != news.Id {
		t.Fatalf("topic choices under everything: %v", out)
	}

	// unticks everything, topics as they were
	if err := bm.SetPreferences(ann, []string{tips.Id}, false, "manage"); err != nil {
		t.Fatal(err)
	}
	if reason, _ := bm.suppressionReason(ann); reason != "" {
		t.Fatalf("everything off, still %q", reason)
	}
	if out, _ := bm.UnsubscribedTopics(ann); len(out) != 1 || out[0] != news.Id {
		t.Fatalf("topic choices after everything off: %v", out)
	}
}

// With no topics, the page is only the everything box: saving it unticked changes nothing.
func TestSaveWithNoTopicsKeepsMail(t *testing.T) {
	_, bm := newApp(t, Config{})
	if err := bm.SetPreferences("ann@example.test", nil, false, "manage"); err != nil {
		t.Fatal(err)
	}
	if reason, _ := bm.suppressionReason("ann@example.test"); reason != "" {
		t.Fatalf("saved with no topics: %q", reason)
	}
}

// "Subscribe again" lifts an unsubscribe from everything and keeps the topic choices; it never lifts a bounce.
func TestResubscribeToAllKeepsTopics(t *testing.T) {
	app, bm := newApp(t, Config{})
	news, tips := newTopic(t, bm, "News"), newTopic(t, bm, "Tips")
	const ann, bob = "ann@example.test", "bob@example.test"
	received(t, app, ann, news, tips)
	if err := bm.SetPreferences(ann, []string{tips.Id}, true, "manage"); err != nil {
		t.Fatal(err)
	}
	if err := bm.resubscribeToAll(ann); err != nil {
		t.Fatal(err)
	}
	if reason, _ := bm.suppressionReason(ann); reason != "" {
		t.Fatalf("after subscribe again: %q", reason)
	}
	if out, _ := bm.UnsubscribedTopics(ann); len(out) != 1 || out[0] != news.Id {
		t.Fatalf("topic choices after subscribe again: %v", out)
	}
	if _, err := bm.Suppress(bob, ReasonBounced, "ses", ""); err != nil {
		t.Fatal(err)
	}
	if err := bm.resubscribeToAll(bob); err != nil {
		t.Fatal(err)
	}
	if reason, _ := bm.suppressionReason(bob); reason != ReasonBounced {
		t.Fatalf("subscribe again lifted a bounce: %q", reason)
	}
}
