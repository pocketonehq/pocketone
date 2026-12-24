// Package bulkmail adds bulk mail campaigns to a PocketBase app: audiences from the app's own collections, a paced
// and restart-safe sender, a per-campaign ledger, signed one-click unsubscribe, bounce and complaint handling, and
// dashboard screens. It's a native Go extension; JS hooks can drive it through [BindJS].
//
//	app := pocketbase.New()
//	bulkmail.MustRegister(app, bulkmail.Config{})
package bulkmail

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"io/fs"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/mailer"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
)

// NoBulkMail as [Config.Daily] means the app may not send bulk mail (the screens say so instead of offering Send).
const NoBulkMail = -1

const (
	defaultRate  = 5.0
	defaultDaily = 5000
	storeKey     = "bulkmail"
	// settingsName is where the settings live in the app's key-value store (kv/v1), private to Go: they hold secrets.
	settingsName = "_bulkmail/settings"
	// legacyParam is the _params row the settings had before kv/v1; the first load moves it to settingsName.
	// Remove once every app has started on a release with kv/v1.
	legacyParam = "bulkmail"
)

// Config is set by whoever builds the binary (or, on a multisite host with Pocker, per instance).
type Config struct {
	// Rate caps messages per second for this app (default 5). A campaign's own rate_per_sec can only lower it.
	Rate float64

	// Daily caps messages per UTC day for this app across all campaigns (default 5000). [NoBulkMail] forbids sending.
	Daily int

	// PublicURL is the base for unsubscribe links when the app's API URL (api-url/v1) isn't set (default: the
	// Application URL).
	PublicURL string

	// Footer replaces [DefaultFooter] for this app (pocketone.yaml: bulkmail.footer). The Footer setting
	// (Mail → Settings) overrides it.
	Footer string

	// Mailer, when set, supplies the mail client instead of app.NewMailClient(), for example a platform relay.
	Mailer func(app core.App) mailer.Mailer

	// Now is the clock (tests).
	Now func() time.Time
}

// Settings are stored per app (in its key-value store, kv/v1, so they ride along in backups) and edited in Settings →
// Bulk mail.
type Settings struct {
	// The default sender is the app's (Settings > Mail); a campaign's from_name / from_address override it.
	PostalAddress string `json:"postalAddress"`
	// Footer, when set, is the footer template campaigns use instead of Config.Footer or [DefaultFooter].
	Footer string `json:"footer"`
	// UnverifyOnBounce also marks the accounts with an address (records of auth collections other than superusers)
	// unverified when a provider reports a permanent bounce for it: the address no longer works. Default: on.
	UnverifyOnBounce bool `json:"unverifyOnBounce"`
	// ComplaintUnsubscribesAll makes a spam complaint unsubscribe the address from all bulk mail (a complained
	// suppression). Off, it unsubscribes them only from the topic of the campaign they complained about, when that's
	// known. Default: on.
	ComplaintUnsubscribesAll bool `json:"complaintUnsubscribesAll"`
	// SendWithoutReporting lets campaigns send while no mail provider reports bounces and complaints (see
	// [BulkMail.Reporting]). Off, they wait until one does: mailing on to addresses that bounce or complain gets the
	// sender's mail blocked.
	SendWithoutReporting bool `json:"sendWithoutReporting"`
	// Secret signs unsubscribe links. Generated on first use; never returned by the API.
	Secret string `json:"secret"`
}

// Name is the extension's name: its key under an instance's `extensions:`.
const Name = "bulkmail"

// BulkMail is the bulk mail service of one app. Get it with [For].
type BulkMail struct {
	app core.App
	cfg Config

	// OnSend fires before every campaign and mail template message (not test sends). Change e.Message, or return an error to fail
	// that recipient without sending.
	OnSend *hook.Hook[*SendEvent]
	// OnUnsubscribe fires when someone unsubscribes through a signed link or one-click header.
	OnUnsubscribe *hook.Hook[*SuppressEvent]
	// OnFeedback fires for each bounce or complaint reported by a provider.
	OnFeedback *hook.Hook[*SuppressEvent]

	mu       sync.Mutex
	settings *Settings
	vars     map[string]map[string]any // campaign id -> resolved vars
	wake     chan struct{}
	stop     chan struct{}
	stopped  chan struct{}
}

// SendEvent is passed to [BulkMail.OnSend]: for a campaign message Campaign is set and Send is its
// _bulkmail_sends row; for a mail template's, Template is set and Send is its _bulkmail_template_sends row.
type SendEvent struct {
	hook.Event
	App      core.App
	Campaign *core.Record
	Run      *core.Record // the campaign's run that's sending (nil for a mail template)
	Template *core.Record
	Send     *core.Record
	Message  *mailer.Message
}

// SuppressEvent is passed to [BulkMail.OnUnsubscribe] and [BulkMail.OnFeedback].
type SuppressEvent struct {
	hook.Event
	App        core.App
	Email      string
	Reason     string // unsubscribed, bounced, complained
	Source     string // link, one-click, js, or the mail provider that reported it (ses, ...)
	CampaignId string
	// Topic is the topic id for an unsubscribe (or a complaint) that covers one topic; empty for everything.
	Topic string
	// Suppression is the suppression record written (nil for an unsubscribe from one topic).
	Suppression *core.Record
}

//go:embed ui
var uiFiles embed.FS

// MustRegister is [Register] that panics on error.
func MustRegister(app core.App, cfg Config) *BulkMail {
	bm, err := Register(app, cfg)
	if err != nil {
		panic(err)
	}
	return bm
}

// Register adds bulk mail to app: its collections (on bootstrap), routes and dashboard screens (on serve), and the
// background sender (on serve, stopped on terminate). Call it before app.Start(), or from a host's setup hook (pocker's SetupApp).
func Register(app core.App, cfg Config) (*BulkMail, error) {
	if cfg.Rate <= 0 {
		cfg.Rate = defaultRate
	}
	if cfg.Daily == 0 {
		cfg.Daily = defaultDaily
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Footer != "" {
		if err := validateFooter(cfg.Footer); err != nil {
			return nil, fmt.Errorf("bulkmail: %w", err)
		}
	}

	bm := &BulkMail{
		app:           app,
		cfg:           cfg,
		OnSend:        &hook.Hook[*SendEvent]{},
		OnUnsubscribe: &hook.Hook[*SuppressEvent]{},
		OnFeedback:    &hook.Hook[*SuppressEvent]{},
		vars:          map[string]map[string]any{},
		wake:          make(chan struct{}, 1),
	}
	app.Store().Set(storeKey, bm)

	app.OnBootstrap().BindFunc(func(e *core.BootstrapEvent) error {
		if err := e.Next(); err != nil {
			return err
		}
		return EnsureSchema(e.App)
	})

	bm.bindTopicHooks(app)
	bm.provide(app) // bulkmail/v1, mail.suppression/v1, mail.feedback/v1, its settings/v1 section

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		ui, err := fs.Sub(uiFiles, "ui")
		if err != nil {
			return err
		}
		se.UIExtensions = append(se.UIExtensions, core.UIExtension{Name: "bulkmail", FS: ui})
		bm.bindScreens(se)
		if err := bm.moveAPIURL(); err != nil {
			se.App.Logger().Error("bulkmail: moving its API URL to the app's setting", "error", err)
		}
		bm.StartSender()
		return se.Next()
	})

	// a campaign or mail template changed, or a send was queued (after its transaction commits): let an idle
	// sender look again now
	app.OnRecordAfterUpdateSuccess(CampaignsCollection, TemplatesCollection).BindFunc(func(e *core.RecordEvent) error {
		bm.poke()
		return e.Next()
	})
	// a campaign that's sending can't go: its sender is working through its ledger
	app.OnRecordDelete(CampaignsCollection).BindFunc(func(e *core.RecordEvent) error {
		var n int
		if err := e.App.DB().Select("COUNT(*)").From(RunsCollection).
			Where(dbx.HashExp{"campaign": e.Record.Id, "status": StatusSending}).Row(&n); err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("the campaign %q is sending; pause or cancel it first", e.Record.GetString("name"))
		}
		return e.Next()
	})
	// a new scheduled_at moves the run that's waiting for its time
	app.OnRecordAfterUpdateSuccess(CampaignsCollection).BindFunc(func(e *core.RecordEvent) error {
		if err := bm.moveScheduledRun(e.Record); err != nil {
			bm.app.Logger().Error("bulkmail: move the scheduled run", "campaign", e.Record.Id, "error", err)
		}
		return e.Next()
	})
	app.OnRecordAfterCreateSuccess(TemplateSendsCollection).BindFunc(func(e *core.RecordEvent) error {
		bm.poke()
		return e.Next()
	})

	// suppressions added or edited anywhere (dashboard record form, records API, JS) store the normalized address,
	// the same one IsSuppressed looks up; a manual entry without a reason is "manual"
	app.OnRecordValidate(SuppressionsCollection).BindFunc(func(e *core.RecordEvent) error {
		email := NormalizeEmail(e.Record.GetString("email"))
		if email == "" {
			return validation.Errors{"email": validation.NewError("validation_invalid_email", "Must be a valid email address.")}
		}
		e.Record.Set("email", email)
		if e.Record.GetString("reason") == "" {
			e.Record.Set("reason", ReasonManual)
		}
		return e.Next()
	})

	app.OnTerminate().BindFunc(func(e *core.TerminateEvent) error {
		bm.StopSender()
		return e.Next()
	})

	return bm, nil
}

// For returns the bulk mail service registered on app, or nil.
func For(app core.App) *BulkMail {
	bm, _ := app.Store().Get(storeKey).(*BulkMail)
	return bm
}

// App returns the app this service belongs to.
func (bm *BulkMail) App() core.App { return bm.app }

// Limits reports this app's caps and how many messages it sent today (UTC).
func (bm *BulkMail) Limits() (rate float64, daily int, sentToday int, err error) {
	n, err := bm.sentToday()
	return bm.cfg.Rate, bm.cfg.Daily, n, err
}

// Settings returns a copy of the stored settings, generating the signing secret on first use.
func (bm *BulkMail) Settings() (Settings, error) {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	if bm.settings != nil {
		return *bm.settings, nil
	}

	s := &Settings{UnverifyOnBounce: true, ComplaintUnsubscribesAll: true} // the defaults, until saved otherwise
	if err := kvv1.MoveParamOnce(bm.app, legacyParam, settingsName); err != nil {
		return Settings{}, fmt.Errorf("bulkmail: settings: %w", err)
	}
	if _, err := kvv1.Get(bm.app, settingsName, s); err != nil {
		return Settings{}, fmt.Errorf("bulkmail: settings: %w", err)
	}
	if s.Secret == "" {
		s.Secret = randomHex(32)
		if err := bm.saveLocked(s); err != nil {
			return Settings{}, err
		}
	}
	bm.settings = s
	return *s, nil
}

// SaveSettings stores s. An empty Secret keeps the stored one (the API never returns it).
func (bm *BulkMail) SaveSettings(s Settings) error {
	cur, err := bm.Settings()
	if err != nil {
		return err
	}
	if s.Secret == "" {
		s.Secret = cur.Secret
	}

	bm.mu.Lock()
	defer bm.mu.Unlock()
	if err := bm.saveLocked(&s); err != nil {
		return err
	}
	bm.settings = &s
	return nil
}

func (bm *BulkMail) saveLocked(s *Settings) error {
	return kvv1.Set(bm.app, settingsName, s)
}

// publicURL is the base of unsubscribe and email settings links: the app's API URL, else
// Config.PublicURL, else the Application URL.
func (bm *BulkMail) publicURL() string {
	u, err := apiurlv1.Get(bm.app)
	if err != nil {
		bm.app.Logger().Error("bulkmail: reading the app's API URL", "error", err)
	}
	if u == "" {
		u = bm.cfg.PublicURL
	}
	if u == "" {
		u = bm.app.Settings().Meta.AppURL
	}
	return strings.TrimRight(u, "/")
}

// moveAPIURL hands the address these settings used to hold to the app's API URL setting.
func (bm *BulkMail) moveAPIURL() error {
	s, err := bm.Settings() // first: it moves settings saved before kv/v1
	if err != nil {
		return err
	}
	var old struct {
		APIURL string `json:"apiUrl"`
	}
	if _, err := kvv1.Get(bm.app, settingsName, &old); err != nil {
		return err
	}
	if moved, err := apiurlv1.Move(bm.app, Name, old.APIURL); err != nil || !moved {
		return err
	}
	return bm.SaveSettings(s)
}

// defaultFooter is the footer when the Footer setting is empty: Config.Footer (pocketone.yaml), else [DefaultFooter].
func (bm *BulkMail) defaultFooter() string {
	if bm.cfg.Footer != "" {
		return bm.cfg.Footer
	}
	return DefaultFooter
}

// footer is the footer template campaigns use: the Footer setting, else [BulkMail.defaultFooter].
func (bm *BulkMail) footer(s Settings) string {
	if strings.TrimSpace(s.Footer) != "" {
		return s.Footer
	}
	return bm.defaultFooter()
}

func (bm *BulkMail) mailClient() mailer.Mailer {
	if bm.cfg.Mailer != nil {
		return bm.cfg.Mailer(bm.app)
	}
	return bm.app.NewMailClient()
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

var errNotAllowed = errors.New("bulk mail isn't allowed for this app")
