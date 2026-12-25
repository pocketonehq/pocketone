package mailrelay_test

import (
	"net/mail"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/mailer"
	fallbackv1 "pocketone.dev/ext/contracts/mail/fallback/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/mailrelay"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

func relaySite(t *testing.T, layers extkit.Config) *superdashtest.Site {
	s := superdashtest.New(t, layers, settings.New(), mailrelay.New(mailrelay.Config{
		Domain: "mail.test", Upstream: nopUpstream{}, LocalPart: func(string) string { return "blog" }, Daily: 50, PerMinute: 7}))
	s.App.Settings().SMTP.Enabled = false
	return s
}

func TestSuperdash(t *testing.T) {
	const at = "/_/mailrelay/"
	s := relaySite(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page(at, super, 200, []string{"SMTP is off", "<strong>blog@mail.test</strong>", "0 of 50", "up to 7"}, []string{"own SMTP server"})
	s.Page(at, s.SignedIn(devusers.UserEmail), 404, nil, []string{"blog@mail.test"})

	// the test app's NewMailClient keeps mail to itself, so this goes in where the relay takes it
	relay := fallbackv1.Contract.Must(s.App)
	if err := relay.Send(t.Context(), message); err != nil {
		t.Fatal(err)
	}
	s.Page(at, super, 200, []string{"1 of 50"}, nil)

	s.App.Settings().SMTP.Enabled = true
	s.Page(at, super, 200, []string{"through its own SMTP server", "blog@mail.test"}, []string{"SMTP is off"})
}

func TestSuperdashSendingOff(t *testing.T) {
	s := relaySite(t, extkit.Config{{"send": false}})
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page("/_/mailrelay/", super, 200, []string{"The host doesn't send mail for this app.", "Its mail isn't sent."}, []string{"of 50"})
	s.App.Settings().SMTP.Enabled = true
	s.Page("/_/mailrelay/", super, 200, []string{"the app's own SMTP server"}, []string{"Its mail isn't sent."})
}

var message = &mailer.Message{From: mail.Address{Address: "a@site.test"}, To: []mail.Address{{Address: "b@site.test"}}, Subject: "Hi", Text: "Hi"}
