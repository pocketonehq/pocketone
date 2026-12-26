package bulkmail

import (
	"context"
	"errors"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	feedbackv1 "pocketone.dev/ext/contracts/mail/feedback/v1"
	"pocketone.dev/ext/extkit"
)

// Bounce reporting: campaigns that aren't transactional send only once some mail.feedback/v1 source carries the app's
// mail and has proved that its bounces and complaints come back. Without them Bulk Mail keeps mailing addresses that
// bounce or complain, which is how a sender gets blocked.

// Reporting is whether bounces and complaints reach the app, as the dashboard shows it.
type Reporting struct {
	// OK: a source carries the app's mail and has verified that its reports arrive.
	OK bool `json:"ok"`
	// Exempt: the gate doesn't apply (dev mode with SMTP off: mail goes to the local mail trap).
	Exempt bool `json:"exempt"`
	// Summary is one line per source, or why there's none.
	Summary  string    `json:"summary"`
	Verified time.Time `json:"verified"`
	// SetupURL is the dashboard page where the carrying (else the first) source is set up.
	SetupURL string `json:"setupUrl"`
}

// Reporting asks every mail.feedback/v1 source for its status.
func (bm *BulkMail) Reporting(ctx context.Context) Reporting {
	var r Reporting
	r.Exempt = bm.app.IsDev() && !bm.app.Settings().SMTP.Enabled
	var lines []string
	carrying := false
	for _, src := range feedbackv1.Contract.All(bm.app) {
		st, err := src.Status(ctx, extkit.Internal)
		if err != nil {
			lines = append(lines, err.Error())
			continue
		}
		lines = append(lines, st.Summary)
		if r.SetupURL == "" || (st.Carries && !carrying) {
			r.SetupURL, carrying = st.SetupURL, st.Carries
		}
		if st.Carries && !st.Verified.IsZero() {
			r.OK = true
			if st.Verified.After(r.Verified) {
				r.Verified = st.Verified
			}
		}
	}
	if len(lines) == 0 {
		lines = append(lines, "No mail provider extension reports bounces and complaints for this app")
	}
	r.Summary = strings.Join(lines, "; ")
	return r
}

// errNoReporting: campaigns wait for bounce reporting unless the superuser said to send without it.
var errNoReporting = errors.New("bounce reporting isn't verified yet: follow the setup link on Settings → Mail → Bulk mail and send a test bounce, " +
	"or tick \"Send without bounce reporting\" there")

// checkReporting refuses a campaign that isn't transactional while no source has verified bounce reporting.
func (bm *BulkMail) checkReporting(c *core.Record) error {
	if c.GetBool("transactional") {
		return nil
	}
	return bm.reportingGate()
}

// reportingGate is the bounce reporting check alone.
func (bm *BulkMail) reportingGate() error {
	s, err := bm.Settings()
	if err != nil {
		return err
	}
	if s.SendWithoutReporting {
		return nil
	}
	if r := bm.Reporting(context.Background()); !r.OK && !r.Exempt {
		return errNoReporting
	}
	return nil
}
