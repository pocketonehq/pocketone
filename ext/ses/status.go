package ses

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/mailer"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	feedbackv1 "pocketone.dev/ext/contracts/mail/feedback/v1"
)

// What the extension has seen, so the dashboard can say whether bounce reporting works and Bulk Mail can refuse bulk
// mail it would get no bounces for. The proof is a bounce that came back: the test sends to the SES mailbox simulator,
// whose bounce travels the whole way (SMTP, SES, SNS, this endpoint) like a real one.

// stateName is where the state lives in the app's key-value store.
const stateName = "_ses/state"

// simulatorBounce always bounces, and doesn't count against the sender's reputation.
const simulatorBounce = "bounce@simulator.amazonses.com"

// probeHeader carries the test's token, so its bounce is recognized when SES returns the original headers.
const probeHeader = "X-Pocketone-Ses-Test"

// testWait is how long the test waits for its bounce before it says none came back.
const testWait = 5 * time.Minute

// sesSMTPHost is SES's SMTP endpoint in any region.
var sesSMTPHost = regexp.MustCompile(`(?i)^email-smtp(-fips)?\.[a-z0-9-]+\.amazonaws\.com$`)

// state is what the extension recorded.
type state struct {
	SubscribedAt time.Time `json:"subscribedAt"` // SNS subscription confirmed
	TopicARN     string    `json:"topicArn"`
	LastReport   time.Time `json:"lastReport"` // last bounce or complaint notification
	// VerifiedAt is the last proof that reports arrive: the test's bounce, or a real report. VerifiedHost is the SMTP
	// host the app sent through then; sending through another host needs a new proof.
	VerifiedAt   time.Time `json:"verifiedAt"`
	VerifiedHost string    `json:"verifiedHost"`
	TestToken    string    `json:"testToken"`
	TestSentAt   time.Time `json:"testSentAt"`
	// Ticks are the steps a superuser marked done (the app can't see them).
	Ticks map[string]time.Time `json:"ticks"`
}

func (s *SES) loadState() (state, error) {
	var st state
	_, err := kvv1.GetObject(s.app, stateName, &st)
	return st, err
}

// updateState changes the state under the extension's lock.
func (s *SES) updateState(change func(*state)) error {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	st, err := s.loadState()
	if err != nil {
		return err
	}
	change(&st)
	return kvv1.SetObject(s.app, stateName, st)
}

// smtpHost is the app's SMTP host when SMTP is on, else "".
func (s *SES) smtpHost() string {
	smtp := s.app.Settings().SMTP
	if !smtp.Enabled {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(smtp.Host))
}

// carries reports whether the app's mail goes through SES.
func (s *SES) carries() bool {
	return sesSMTPHost.MatchString(s.smtpHost())
}

// verified is the last proof for the way the app sends now (zero when there's none).
func (s *SES) verified(st state) time.Time {
	if st.VerifiedAt.IsZero() || st.VerifiedHost != s.smtpHost() {
		return time.Time{}
	}
	return st.VerifiedAt
}

// Status implements mail.feedback/v1.
func (s *SES) Status(context.Context) (feedbackv1.Status, error) {
	st, err := s.loadState()
	if err != nil {
		return feedbackv1.Status{}, err
	}
	out := feedbackv1.Status{Carries: s.carries(), Verified: s.verified(st), LastReport: st.LastReport,
		SetupURL: "#/settings/extensions/" + Name}
	parts := []string{"Amazon SES"}
	switch {
	case !out.Carries:
		parts = append(parts, "this app doesn't send through SES")
	case st.SubscribedAt.IsZero():
		parts = append(parts, "no SNS subscription yet")
	case out.Verified.IsZero():
		parts = append(parts, "subscribed, no bounce has come back yet")
	default:
		parts = append(parts, "verified "+day(out.Verified))
	}
	out.Summary = strings.Join(parts, " · ")
	return out, nil
}

// SendTest sends a message to the SES bounce simulator through the app's mail settings.
func (s *SES) SendTest() error {
	if !s.carries() {
		return errors.New("This app doesn't send through SES yet: set the SMTP server to SES's (step 2).")
	}
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	token := hex.EncodeToString(b)
	meta := s.app.Settings().Meta
	msg := &mailer.Message{
		From:    mail.Address{Name: meta.SenderName, Address: meta.SenderAddress},
		To:      []mail.Address{{Address: simulatorBounce}},
		Subject: "Bounce reporting test",
		Text:    "A test of " + meta.AppName + "'s bounce reporting. The SES mailbox simulator bounces it.",
		Headers: map[string]string{probeHeader: token},
	}
	if err := s.app.NewMailClient().Send(msg); err != nil {
		return fmt.Errorf("sending the test: %w", err)
	}
	return s.updateState(func(st *state) {
		st.TestToken = token
		st.TestSentAt = time.Now().UTC()
	})
}

// isTest reports whether a bounced recipient is the test's: the simulator's address, with the test's token when SES
// returned the headers.
func isTest(st state, email, token string) bool {
	if !strings.EqualFold(email, simulatorBounce) {
		return false
	}
	return token == "" || token == st.TestToken
}

// Tick marks a manual step done or not done.
func (s *SES) Tick(step string, done bool) error {
	if !slices.Contains(manualSteps, step) {
		return fmt.Errorf("%q isn't a step you tick", step)
	}
	return s.updateState(func(st *state) {
		if st.Ticks == nil {
			st.Ticks = map[string]time.Time{}
		}
		if done {
			st.Ticks[step] = time.Now().UTC()
		} else {
			delete(st.Ticks, step)
		}
	})
}

var manualSteps = []string{"identity", "notifications"}

// Setup is the checklist as it stands.
func (s *SES) Setup() (checklist, error) {
	st, err := s.loadState()
	if err != nil {
		return checklist{}, err
	}
	base, err := apiurlv1.Base(s.app)
	if err != nil {
		return checklist{}, err
	}
	endpoint := base + endpointPath
	host := s.smtpHost()
	ticked := func(id string) (string, string) {
		if at, ok := st.Ticks[id]; ok {
			return "done", "Ticked " + day(at)
		}
		return "todo", ""
	}

	identityState, identityDetail := ticked("identity")
	notifState, notifDetail := ticked("notifications")

	smtpState, smtpDetail := "todo", "SMTP is off."
	switch {
	case s.carries():
		smtpState, smtpDetail = "done", "Sending through "+host+"."
	case host != "":
		smtpDetail = "Sending through " + host + ", which isn't SES."
	}

	subState, subDetail := "todo", "No subscription confirmed yet."
	if !st.SubscribedAt.IsZero() {
		subState, subDetail = "done", "Confirmed "+day(st.SubscribedAt)
		if st.TopicARN != "" {
			subDetail += " (" + st.TopicARN + ")"
		}
		subDetail += "."
	}

	testState, testDetail := "todo", "Not tested yet."
	verified := s.verified(st)
	switch {
	case !verified.IsZero() && !verified.Before(st.TestSentAt):
		testState, testDetail = "done", "Bounce reporting works: verified "+day(verified)+"."
		if !st.TestSentAt.IsZero() && verified.Sub(st.TestSentAt) < testWait {
			testDetail = fmt.Sprintf("Bounce reporting works: the test's bounce came back after %s (%s).",
				verified.Sub(st.TestSentAt).Round(time.Second), day(verified))
		}
	case !st.TestSentAt.IsZero() && time.Since(st.TestSentAt) < testWait:
		testState, testDetail = "waiting", "Test sent "+st.TestSentAt.Format("15:04:05")+" UTC. Waiting for SES to report its bounce…"
	case !st.TestSentAt.IsZero():
		testState, testDetail = "failed", "No bounce came back for the test sent "+day(st.TestSentAt)+
			". Check that the subscription is confirmed, the topic is the identity's bounce notification topic, "+
			"the endpoint above is reachable from the internet, and the topic is one of the allowed ones above (if you limited them)."
	case !verified.IsZero():
		testState, testDetail = "done", "Bounce reporting works: a report arrived "+day(verified)+"."
	}

	steps := []checklistStep{
		{ID: "identity", Title: "Verify your domain in SES and request production access", Manual: true,
			State: identityState, Detail: identityDetail, Body: []string{
				"In the AWS console, open Amazon SES → Identities and verify the domain you send from (its DKIM records).",
				"Out of the SES sandbox, SES only sends to verified addresses: request production access under Account dashboard.",
			}},
		{ID: "smtp", Title: "Send this app's mail through SES", State: smtpState, Detail: smtpDetail, Body: []string{
			"In SES → SMTP settings, create SMTP credentials.",
			"In Settings → Mail settings, turn on SMTP: server email-smtp.<region>.amazonaws.com, port 587, and the SMTP user name and password.",
		}},
		{ID: "notifications", Title: "Send bounces and complaints to an SNS topic", Manual: true,
			State: notifState, Detail: notifDetail, Body: []string{
				"In Amazon SNS, create a Standard topic (for example ses-feedback).",
				"In SES → Identities → your domain → Notifications, set the Bounce and Complaint feedback notifications to that topic, and turn on Include original email headers.",
			}},
		{ID: "subscribe", Title: "Subscribe this app to the topic", State: subState, Detail: subDetail, Body: []string{
			"In the topic, create a subscription: protocol HTTPS, endpoint " + endpoint,
			"The app confirms it by itself. The endpoint has to be reachable from the internet; set the app's API URL (Settings → Extensions → API URL) if the Application URL doesn't reach this app.",
		}},
		{ID: "test", Title: "Send a test bounce", State: testState, Detail: testDetail, Action: "Send test bounce", Body: []string{
			"Sends a message to SES's bounce simulator (" + simulatorBounce + ") through the app's mail server. Its bounce comes back through SNS like a real one, which proves the whole path. It doesn't count against your sending reputation.",
		}},
	}
	out := checklist{Steps: steps, Endpoint: endpoint}
	if !verified.IsZero() {
		out.Verified = verified.Format(time.RFC3339)
	}
	return out, nil
}

func day(t time.Time) string {
	return t.UTC().Format("Jan 2, 2006 15:04 UTC")
}
