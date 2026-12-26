package ses_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	apiurl "pocketone.dev/ext/api-url"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/ses"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSuperdash(t *testing.T) {
	const at, topic = "/_/ses/", "arn:aws:sns:us-east-1:123456789012:ses-feedback"
	s := superdashtest.New(t, nil, kv.New(), settings.New(), apiurl.New(), ses.New(ses.Config{}))
	s.App.Settings().Meta.AppURL = "https://site.test"
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page(at, super, 200, []string{
		`title="Copy" data-copy="https://site.test/api/_c/mail.feedback.ses/v1/sns">`,
		"The SNS endpoint starts with https://site.test.", `<a href="/_/api-url/">API URL settings</a>`, "0 of 5 steps done",
		"Bulk mail waits until", "SMTP is off.", "Send test bounce", `aria-label="To do:"`}, []string{"data-waiting", `aria-label="Done:"`})
	s.Page(at, s.SignedIn(devusers.UserEmail), 404, nil, []string{"SNS"})

	// the settings, whose form is after the steps'
	form := func(page string) *superdashtest.Form {
		t.Helper()
		_, after, _ := strings.Cut(page, "</section>")
		return superdashtest.ReadForm(t, after)
	}
	set := func(arns string) url.Values {
		t.Helper()
		return form(s.Page(at, super, 200, nil, nil)).With("topicArns", arns)
	}
	page := s.Refused(s.Do("POST", at, set("<b>nope"), super), "an SNS topic ARN")
	if f := form(page); f.Values.Get("topicArns") != "<b>nope" || strings.Contains(page, "<b>nope") {
		t.Errorf("what was typed: %v", f.Values)
	}
	s.Saved(s.Do("POST", at, set(topic), super))
	var saved ses.Settings
	if _, err := kvv1.GetObject(s.App, "_ses/settings", &saved); err != nil || saved.TopicARNs != topic {
		t.Fatalf("saved %+v, %v", saved, err)
	}
	s.Page(at, super, 200, []string{topic}, nil)

	// the steps done in the AWS console
	press := func(step, done string) url.Values { return url.Values{"step": {step}, "done": {done}} }
	s.Saved(s.Do("POST", at, press("identity", "true"), super))
	s.Page(at, super, 200, []string{`aria-label="Done:"`, "1 of 5 steps done", "Ticked ", ">Mark as not done<"}, nil)
	s.Saved(s.Do("POST", at, press("identity", "false"), super))
	s.Page(at, super, 200, nil, []string{`aria-label="Done:"`, "1 of 5 steps done", "Ticked ", ">Mark as not done<"})
	s.Refused(s.Do("POST", at, press("smtp", "true"), super), "a step you tick")

	// the test bounce
	s.Refused(s.Do("POST", at, press("test", ""), super), "send through SES yet")
	s.App.Settings().SMTP.Enabled = true
	s.App.Settings().SMTP.Host = "email-smtp.us-east-1.amazonaws.com"
	s.Saved(s.Do("POST", at, press("test", ""), super))
	if n := s.App.TestMailer.TotalSend(); n != 1 || s.App.TestMailer.LastMessage().To[0].Address != "bounce@simulator.amazonses.com" {
		t.Fatalf("%d messages sent", n)
	}
	s.Page(at, super, 200, []string{"data-waiting", ">Waiting<", "/_/ses/setup."}, nil)

	// no bounce for longer than it waits; then one
	state := func(name string, at time.Time) {
		t.Helper()
		st := map[string]any{}
		if _, err := kvv1.GetObject(s.App, "_ses/state", &st); err != nil {
			t.Fatal(err)
		}
		st[name], st["verifiedHost"] = at, "email-smtp.us-east-1.amazonaws.com"
		if err := kvv1.SetObject(s.App, "_ses/state", st); err != nil {
			t.Fatal(err)
		}
	}
	state("testSentAt", time.Now().Add(-time.Hour))
	s.Page(at, super, 200, []string{">Failed<", "No bounce came back", "Send another test bounce"}, []string{"data-waiting"})
	state("verifiedAt", time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC).AddDate(10, 0, 0))
	s.Page(at, super, 200, []string{"Bounces and complaints reach this app. Verified 2036-12-25 10:00:00 UTC."}, []string{">Failed<", "Bulk mail waits"})
}
