package ses

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	feedbackv1 "pocketone.dev/ext/contracts/mail/feedback/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
)

// signer signs SNS messages with a throwaway certificate the SES under test trusts.
type signer struct {
	key     *rsa.PrivateKey
	fetched []string
}

func newSigner(t *testing.T, s *SES) *signer {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "sns.amazonaws.com"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	sg := &signer{key: key}
	s.fetchPEM = func(u string) ([]byte, error) { sg.fetched = append(sg.fetched, u); return certPEM, nil }
	return sg
}

func (sg *signer) notification(note string) *SNSMessage {
	m := &SNSMessage{Type: "Notification", MessageId: "1", TopicArn: "arn:aws:sns:us-east-1:1:ses", Message: note,
		Timestamp: "2026-11-11T00:00:00Z", SignatureVersion: "2",
		SigningCertURL: "https://sns.us-east-1.amazonaws.com/SimpleNotificationService-abc.pem"}
	sg.sign(m)
	return m
}

func (sg *signer) sign(m *SNSMessage) {
	h := sha256.Sum256([]byte(m.stringToSign()))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, sg.key, crypto.SHA256, h[:])
	m.Signature = base64.StdEncoding.EncodeToString(sig)
}

func setup(t *testing.T) (*SES, *[]*feedbackv1.Event) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), New(Config{})}, nil, nil); err != nil {
		t.Fatal(err)
	}
	var got []*feedbackv1.Event
	feedbackv1.OnEvent(app).BindFunc(func(e *feedbackv1.Event) error {
		got = append(got, e)
		return e.Next()
	})
	return newSES(app, Config{}), &got
}

func TestSNSRaisesFeedbackEvents(t *testing.T) {
	s, got := setup(t)
	sg := newSigner(t, s)

	note := `{"notificationType":"Bounce","bounce":{"bounceType":"Permanent","bounceSubType":"General",` +
		`"timestamp":"2026-12-05T07:33:24.000Z","bouncedRecipients":[{"emailAddress":"Gone@x.test"}]},` +
		`"mail":{"headers":[{"name":"x-bulkmail-campaign","value":"c1"},{"name":"Message-ID","value":"<m1@app.test>"}],` +
		`"commonHeaders":{"messageId":"<m1@app.test>"}}}`
	m := sg.notification(note)

	tampered := *m
	tampered.Message = strings.Replace(note, "Gone@", "victim@", 1)
	if _, err := s.HandleSNS(&tampered); err == nil {
		t.Fatal("tampered message accepted")
	}
	evil := *m
	evil.SigningCertURL = "https://evil.test/cert.pem"
	if _, err := s.HandleSNS(&evil); err == nil {
		t.Fatal("untrusted cert URL accepted")
	}
	if n, err := s.HandleSNS(m); err != nil || n != 1 {
		t.Fatalf("valid message: %d %v", n, err)
	}
	if len(*got) != 1 {
		t.Fatalf("%d events, want 1", len(*got))
	}
	ev := (*got)[0]
	if ev.Kind != feedbackv1.Bounce || !ev.Permanent || ev.Email != "Gone@x.test" || ev.Source != Name ||
		ev.Header("X-Bulkmail-Campaign") != "c1" || ev.MessageID != "<m1@app.test>" || ev.Time.IsZero() {
		t.Fatalf("event: %+v", ev)
	}
	for _, u := range sg.fetched {
		if strings.Contains(u, "evil") {
			t.Fatal("fetched an untrusted cert URL")
		}
	}

	// soft bounces are raised too, not permanent; complaints carry no headers when SES sends none
	*got = nil
	if _, err := s.HandleSNS(sg.notification(`{"notificationType":"Bounce","bounce":{"bounceType":"Transient","bouncedRecipients":[{"emailAddress":"full@x.test"}]},"mail":{}}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.HandleSNS(sg.notification(`{"eventType":"Complaint","complaint":{"complainedRecipients":[{"emailAddress":"a@x.test"},{"emailAddress":"b@x.test"}]},"mail":{}}`)); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 3 || (*got)[0].Permanent || (*got)[1].Kind != feedbackv1.Complaint || (*got)[2].Email != "b@x.test" || (*got)[1].Headers != nil {
		t.Fatalf("events: %+v", *got)
	}

	// topic allow-list
	if err := kvv1.SetObject(s.app, settingsName, Settings{TopicARNs: "arn:aws:sns:us-east-1:1:other"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.HandleSNS(m); err == nil {
		t.Fatal("topic outside the allow-list accepted")
	}
}

func TestSettingsSection(t *testing.T) {
	s, _ := setup(t)
	s.app.Settings().Meta.AppURL = "https://site.test"
	x := section{s}
	raw, err := x.Get(t.Context())
	if err != nil || !strings.Contains(string(raw), `"endpoint":"https://site.test/api/_c/mail.feedback.ses/v1/sns"`) {
		t.Fatalf("get: %s %v", raw, err)
	}
	raw, err = x.Save(t.Context(), json.RawMessage(`{"topicArns":"arn:aws:sns:us-west-1:9:a  arn:aws:sns:us-west-1:9:b"}`))
	if err != nil || !strings.Contains(string(raw), `"endpoint":"https://site.test/api/_c/mail.feedback.ses/v1/sns"`) ||
		!strings.Contains(string(raw), `"topicArns":"arn:aws:sns:us-west-1:9:a, arn:aws:sns:us-west-1:9:b"`) {
		t.Fatalf("save: %s %v", raw, err)
	}
	if _, err := x.Save(t.Context(), json.RawMessage(`{"topicArns":"not-an-arn"}`)); err == nil {
		t.Fatal("bad ARN saved")
	}
}
