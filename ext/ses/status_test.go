package ses

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func stepState(t *testing.T, s *SES, id string) string {
	t.Helper()
	setup, err := s.Setup()
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range setup.Steps {
		if st.ID == id {
			return st.State
		}
	}
	t.Fatalf("no step %q", id)
	return ""
}

func TestBounceReportingStatus(t *testing.T) {
	s, got := setup(t)
	sg := newSigner(t, s)
	ta := s.app.(*tests.TestApp)

	// not sending through SES: no carrying, no test
	if st, _ := s.Status(t.Context()); st.Carries || !st.Verified.IsZero() || !strings.Contains(st.Summary, "doesn't send through SES") {
		t.Fatalf("status: %+v", st)
	}
	if err := s.SendTest(); err == nil {
		t.Fatal("test sent without SES")
	}
	ta.Settings().SMTP.Enabled = true
	ta.Settings().SMTP.Host = "email-smtp.us-east-1.amazonaws.com"
	if st, _ := s.Status(t.Context()); !st.Carries || !strings.Contains(st.Summary, "no SNS subscription") {
		t.Fatalf("status: %+v", st)
	}

	// the subscription is confirmed and recorded
	var confirmed string
	s.http = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		confirmed = r.URL.String()
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok")), Header: http.Header{}}, nil
	})}
	sub := &SNSMessage{Type: "SubscriptionConfirmation", MessageId: "2", TopicArn: "arn:aws:sns:us-east-1:1:ses",
		Message: "confirm", Token: "tok", Timestamp: "2026-11-11T00:00:00Z", SignatureVersion: "2",
		SubscribeURL:   "https://sns.us-east-1.amazonaws.com/?Action=ConfirmSubscription&Token=tok",
		SigningCertURL: "https://sns.us-east-1.amazonaws.com/SimpleNotificationService-abc.pem"}
	sg.sign(sub)
	if _, err := s.HandleSNS(sub); err != nil || confirmed == "" {
		t.Fatalf("subscribe: %v %q", err, confirmed)
	}
	if stepState(t, s, "subscribe") != "done" {
		t.Fatal("subscription not recorded")
	}

	// manual steps tick; others don't
	if err := s.Tick("identity", true); err != nil || stepState(t, s, "identity") != "done" {
		t.Fatalf("tick: %v", err)
	}
	if err := s.Tick("identity", false); err != nil || stepState(t, s, "identity") != "todo" {
		t.Fatalf("untick: %v", err)
	}
	if err := s.Tick("smtp", true); err == nil {
		t.Fatal("ticked an automatic step")
	}

	// the test goes to the simulator with a token; its bounce verifies and isn't raised
	if err := s.SendTest(); err != nil {
		t.Fatal(err)
	}
	if ta.TestMailer.TotalSend() != 1 {
		t.Fatalf("%d messages sent", ta.TestMailer.TotalSend())
	}
	msg := ta.TestMailer.LastMessage()
	token := msg.Headers[probeHeader]
	if msg.To[0].Address != simulatorBounce || token == "" {
		t.Fatalf("test message: %+v", msg)
	}
	if stepState(t, s, "test") != "waiting" {
		t.Fatal("test not waiting")
	}
	bounce := `{"notificationType":"Bounce","bounce":{"bounceType":"Permanent","bouncedRecipients":[{"emailAddress":"` +
		simulatorBounce + `"}]},"mail":{"headers":[{"name":"` + probeHeader + `","value":"` + token + `"}]}}`
	if n, err := s.HandleSNS(sg.notification(bounce)); err != nil || n != 0 || len(*got) != 0 {
		t.Fatalf("test bounce raised: %d %v %d", n, err, len(*got))
	}
	st, _ := s.Status(t.Context())
	if st.Verified.IsZero() || !strings.Contains(st.Summary, "verified") || stepState(t, s, "test") != "done" {
		t.Fatalf("not verified: %+v", st)
	}

	// another SMTP host needs a new proof
	ta.Settings().SMTP.Host = "email-smtp.eu-west-1.amazonaws.com"
	if st, _ := s.Status(t.Context()); !st.Verified.IsZero() {
		t.Fatal("verification carried to another host")
	}

	// a real report verifies too, and is raised
	if n, err := s.HandleSNS(sg.notification(`{"notificationType":"Bounce","bounce":{"bounceType":"Permanent","bouncedRecipients":[{"emailAddress":"gone@x.test"}]},"mail":{}}`)); err != nil || n != 1 {
		t.Fatalf("real bounce: %d %v", n, err)
	}
	if st, _ := s.Status(t.Context()); st.Verified.IsZero() || st.LastReport.IsZero() {
		t.Fatalf("real report didn't verify: %+v", st)
	}

	// a test with no bounce back fails after the wait
	if err := s.updateState(func(st *state) { st.VerifiedAt = time.Time{}; st.TestSentAt = time.Now().Add(-testWait - time.Minute) }); err != nil {
		t.Fatal(err)
	}
	if stepState(t, s, "test") != "failed" {
		t.Fatal("old test not failed")
	}

	// unsubscribing clears the subscription and the proof
	if err := s.updateState(func(st *state) { st.VerifiedAt = time.Now() }); err != nil {
		t.Fatal(err)
	}
	unsub := *sub
	unsub.Type = "UnsubscribeConfirmation"
	sg.sign(&unsub)
	if _, err := s.HandleSNS(&unsub); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.Status(t.Context()); !st.Verified.IsZero() || stepState(t, s, "subscribe") != "todo" {
		t.Fatalf("unsubscribe kept: %+v", st)
	}
}

// The notice on Settings → Mail → Sender and server shows only while the app sends through SES, and says where reporting stands.
func TestMailNotice(t *testing.T) {
	s, _ := setup(t)
	notice := func() string {
		t.Helper()
		ns, err := section{s}.Notices(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(ns) == 0 {
			return ""
		}
		return ns[0].Text
	}
	if got := notice(); got != "" {
		t.Fatalf("SMTP off: %q", got)
	}
	smtp := &s.app.Settings().SMTP
	smtp.Enabled, smtp.Host = true, "smtp.example.com"
	if got := notice(); got != "" {
		t.Fatalf("another mail server: %q", got)
	}
	smtp.Host = "email-smtp.us-east-1.amazonaws.com"
	if got := notice(); !strings.Contains(got, "isn't set up") {
		t.Fatalf("SES, not verified: %q", got)
	}
	if err := s.updateState(func(st *state) { st.VerifiedAt, st.VerifiedHost = time.Now(), s.smtpHost() }); err != nil {
		t.Fatal(err)
	}
	if got := notice(); !strings.Contains(got, "works") {
		t.Fatalf("SES, verified: %q", got)
	}
}
