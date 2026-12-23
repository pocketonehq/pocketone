package bulkmail

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	feedbackv1 "pocketone.dev/ext/contracts/mail/feedback/v1"
	"pocketone.dev/ext/extkit"
)

type fakeSource struct{ st *feedbackv1.Status }

func (f fakeSource) Name(context.Context) (string, error) { return "fake", nil }
func (f fakeSource) Status(context.Context, extkit.Auth) (feedbackv1.Status, error) {
	return *f.st, nil
}

func TestBounceReportingGate(t *testing.T) {
	st := &feedbackv1.Status{Summary: "Fake · not verified", SetupURL: "#/settings/extensions/fake"}
	app, bm := newApp(t, Config{}, func(app *tests.TestApp) { feedbackv1.Contract.Provide(app, fakeSource{st}) })
	s, _ := bm.Settings()
	s.SendWithoutReporting = false
	if err := bm.SaveSettings(s); err != nil {
		t.Fatal(err)
	}

	// a source that doesn't carry the app's mail
	c := newCampaign(t, app, nil)
	if _, err := bm.Start(c.Id); !errors.Is(err, errNoReporting) {
		t.Fatalf("started with no bounce reporting: %v", err)
	}
	if r := bm.Reporting(t.Context()); r.OK {
		t.Fatalf("reporting: %+v", r)
	}
	if _, bm2 := newApp(t, Config{}); !strings.Contains(bm2.Reporting(t.Context()).Summary, "No mail provider") {
		t.Fatal("no source, no summary")
	}
	// a test send and a transactional campaign don't wait for it
	if err := bm.Test(c.Id, "me@example.test"); err != nil {
		t.Fatalf("test send: %v", err)
	}
	tc := newCampaign(t, app, map[string]any{"transactional": true})
	if _, err := bm.Start(tc.Id); err != nil {
		t.Fatalf("transactional: %v", err)
	}
	drain(t, bm)

	// a source that carries the mail but hasn't verified, then has
	st.Carries = true
	if _, err := bm.Start(c.Id); !errors.Is(err, errNoReporting) {
		t.Fatalf("started unverified: %v", err)
	}
	st.Verified = time.Now()
	if r := bm.Reporting(t.Context()); !r.OK || r.SetupURL != "#/settings/extensions/fake" || r.Summary != "Fake · not verified" {
		t.Fatalf("reporting: %+v", r)
	}
	if _, err := bm.Start(c.Id); err != nil {
		t.Fatalf("verified: %v", err)
	}

	// reporting stops mid-send: the campaign pauses, and resumes once it's back or overridden
	st.Verified = time.Time{}
	drain(t, bm)
	c, _ = bm.campaign(c.Id)
	if c.GetString("status") != StatusPaused || !strings.Contains(c.GetString("status_reason"), "bounce reporting") {
		t.Fatalf("status %s, reason %q", c.GetString("status"), c.GetString("status_reason"))
	}
	if _, err := bm.Resume(c.Id); !errors.Is(err, errNoReporting) {
		t.Fatalf("resumed unverified: %v", err)
	}
	s.SendWithoutReporting = true
	if err := bm.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if _, err := bm.Resume(c.Id); err != nil {
		t.Fatalf("override: %v", err)
	}

	// dev mode with SMTP off (the mail trap) is exempt
	s.SendWithoutReporting = false
	_ = bm.SaveSettings(s)
	st.Carries = false
	if r := bm.Reporting(t.Context()); r.Exempt != (app.IsDev() && !app.Settings().SMTP.Enabled) {
		t.Fatalf("exempt: %+v", r)
	}
}
