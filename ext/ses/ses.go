// Package ses receives Amazon SES's bounce and complaint notifications (through an SNS HTTPS subscription) and raises
// them as mail.feedback/v1 events, so whatever acts on feedback (Bulk Mail's suppression list, a CRM, pb_hooks)
// never needs to know about SES.
//
//	extkit.Setup(app, []extkit.Extension{settings.New(), bulkmail.New(bulkmail.Config{}), ses.New(ses.Config{})}, nil, nil)
//
// Its endpoint is mail.feedback.ses/v1 (POST /api/_c/mail.feedback.ses/v1/sns); its settings (the SNS topics it
// accepts, the API URL) are on Settings → Extensions → Amazon SES.
package ses

import (
	"context"
	"embed"
	"io/fs"
	"net/http"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	sesv1 "pocketone.dev/ext/contracts/mail/feedback/ses/v1"
	feedbackv1 "pocketone.dev/ext/contracts/mail/feedback/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's name and the Source of the events it raises.
const Name = "ses"

// Config is set by whoever builds the binary.
type Config struct {
	// HTTPClient fetches SNS signing certificates and confirms SNS subscriptions (default: 10 s timeout).
	HTTPClient *http.Client
}

// Extension is Amazon SES feedback as a PocketOne extension.
type Extension struct{ cfg Config }

var _ extkit.Extension = (*Extension)(nil)

// New returns the extension.
func New(cfg Config) *Extension { return &Extension{cfg: cfg} }

// Name implements extkit.Extension.
func (*Extension) Name() string { return Name }

// Contracts implements extkit.Declarer.
func (*Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("mail.feedback/v1", "mail.feedback.ses/v1"),
		WorksWith:  extkit.IDs("settings/v1", "kv/v1", "api-url/v1"),
	}
}

//go:embed ui
var uiFiles embed.FS

// UI is the dashboard's SES setup checklist on Settings → Extensions → Amazon SES (main.js).
func UI() fs.FS {
	sub, _ := fs.Sub(uiFiles, "ui")
	return sub
}

// Register implements extkit.Extension.
func (e *Extension) Register(app core.App, _ extkit.Config) error {
	s := newSES(app, e.cfg)
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.UIExtensions = append(se.UIExtensions, core.UIExtension{Name: Name, FS: UI()})
		s.bindScreens(se)
		if err := s.moveAPIURL(); err != nil {
			se.App.Logger().Error("ses: moving its API URL to the app's setting", "error", err)
		}
		return se.Next()
	})
	feedbackv1.Contract.Provide(app, source{s})
	sesv1.Contract.Provide(app, receiver{s})
	// its settings section links to the app's API URL, which is known to be there only once every extension registered
	app.OnBootstrap().BindFunc(func(e *core.BootstrapEvent) error {
		if err := e.Next(); err != nil {
			return err
		}
		settingsv1.Add(e.App, section{s})
		return nil
	})
	return nil
}

// SES is the extension's state on one app.
type SES struct {
	app      core.App
	http     *http.Client
	certs    sync.Map // SNS signing cert URL -> *x509.Certificate
	fetchPEM func(url string) ([]byte, error)
	stateMu  sync.Mutex // guards the recorded state (status.go)
}

func newSES(app core.App, cfg Config) *SES {
	s := &SES{app: app, http: cfg.HTTPClient}
	if s.http == nil {
		s.http = &http.Client{Timeout: 10 * time.Second}
	}
	s.fetchPEM = s.httpGetPEM
	return s
}

// --- mail.feedback/v1 ------------------------------------------------------------------------------------------

type source struct{ s *SES }

func (source) Name(context.Context) (string, error) { return Name, nil }

func (x source) Status(ctx context.Context, _ extkit.Auth) (feedbackv1.Status, error) {
	return x.s.Status(ctx)
}

// --- mail.feedback.ses/v1 --------------------------------------------------------------------------------------

type receiver struct{ s *SES }

func (r receiver) SNS(_ context.Context, _ extkit.Auth, in extkit.RawIn) (sesv1.Ack, error) {
	m, err := decodeSNS(in)
	if err != nil {
		return sesv1.Ack{}, &extkit.Error{Code: "bad_request", Message: "invalid SNS message", Status: 400}
	}
	n, err := r.s.HandleSNS(m)
	if err != nil {
		r.s.app.Logger().Warn("ses: SNS delivery rejected", "error", err)
		return sesv1.Ack{}, &extkit.Error{Code: "rejected", Message: "rejected", Status: 400}
	}
	return sesv1.Ack{Accepted: n}, nil
}
