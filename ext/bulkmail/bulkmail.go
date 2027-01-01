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
	"pocketone.dev/ext/extkit"
)

// NoBulkMail as [Config.Daily] means the app may not send bulk mail (the screens say so instead of offering Send).
const NoBulkMail = -1

const (
	defaultRate  = 5.0
	defaultDaily = 5000
	storeKey     = "bulkmail"
	// settingsName is where the settings live in the app's key-value store (kv/v1).
	settingsName = "_bulkmail/settings"
)

// Config is set by whoever builds the binary (or, on a multisite host with Pocker, per instance).
type Config struct {
	// Rate caps messages per second for this app (default 5). A campaign's own rate_per_sec can only lower it.
	Rate float64

	// Daily caps messages per UTC day for this app across all campaigns and mail templates, whatever sends them.
	// 0 is the default: no cap while the app sends through its own SMTP server (Settings → Mail settings), else 5000.
	// [NoBulkMail] forbids sending.
	Daily int

	// Footer replaces [DefaultFooter] for this app (pocketone.yaml: bulkmail.footer). The Footer setting
	// (Mail → Settings) overrides it.
	Footer string

	// Mailer, when set, supplies the mail client instead of app.NewMailClient(), for example a platform relay.
	Mailer func(app core.App) mailer.Mailer

	// Now is the clock (tests).
	Now func() time.Time
}

// Settings are stored per app (in its key-value store, kv/v1, so they ride along in backups) and edited on Mail →
// Settings.
type Settings struct {
	// The default sender is the app's (Settings → Mail settings); a campaign's from_name / from_address override it.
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

	settingsMu sync.Mutex // held from reading the settings to saving them, so the signing secret is made once; never waited for just to read them
	mu         sync.Mutex
	vars       map[string]map[string]any // campaign id -> resolved vars
	wake       chan struct{}
	stop       chan struct{}
	stopped    chan struct{}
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
		if _, err := bm.Settings(); err != nil { // makes the signing secret now, not in a transaction that first needs it
			return err
		}
		if !extkit.OneCommand(app) { // queued mail waits for the next `serve`
			bm.StartSender()
		}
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

// dailyLimit is the most messages the app may send per UTC day: 0 is no cap, [NoBulkMail] none at all. It reads the
// mail settings each time, so turning SMTP on or off counts from the next message.
func (bm *BulkMail) dailyLimit() int {
	if bm.cfg.Daily != 0 {
		return bm.cfg.Daily
	}
	if bm.cfg.Mailer == nil && bm.app.Settings().SMTP.Enabled {
		return 0
	}
	return defaultDaily
}

// overDaily reports whether the app has sent its daily limit, and the limit.
func (bm *BulkMail) overDaily() (over bool, limit int, err error) {
	if limit = bm.dailyLimit(); limit == 0 {
		return false, 0, nil
	}
	sent, err := bm.sentToday()
	return sent >= limit, limit, err
}

// Limits reports this app's caps and how many messages it sent today (UTC). A daily of 0 is no cap, [NoBulkMail] that
// it may not send.
func (bm *BulkMail) Limits() (rate float64, daily int, sentToday int, err error) {
	n, err := bm.sentToday()
	return bm.cfg.Rate, bm.dailyLimit(), n, err
}

// Settings returns a copy of the stored settings, generating the signing secret on first use.
func (bm *BulkMail) Settings() (Settings, error) {
	// without the lock: whoever holds it may wait for the transaction this call is made in
	if s, err := bm.storedSettings(); err != nil || s.Secret != "" {
		return s, err
	}
	bm.settingsMu.Lock()
	defer bm.settingsMu.Unlock()
	return bm.loadLocked()
}

func (bm *BulkMail) storedSettings() (Settings, error) {
	s := Settings{UnverifyOnBounce: true, ComplaintUnsubscribesAll: true} // the defaults, until saved otherwise
	if _, err := kvv1.GetObject(bm.app, settingsName, &s); err != nil {
		return Settings{}, fmt.Errorf("bulkmail: settings: %w", err)
	}
	return s, nil
}

func (bm *BulkMail) loadLocked() (Settings, error) {
	s, err := bm.storedSettings()
	if err != nil {
		return s, err
	}
	if s.Secret == "" {
		s.Secret = randomHex(32)
		if err := kvv1.SetObject(bm.app, settingsName, s); err != nil {
			return Settings{}, err
		}
	}
	return s, nil
}

// SaveSettings stores s. An empty Secret keeps the stored one (the API never returns it).
func (bm *BulkMail) SaveSettings(s Settings) error {
	bm.settingsMu.Lock()
	defer bm.settingsMu.Unlock()
	cur, err := bm.loadLocked()
	if err != nil {
		return err
	}
	if s.Secret == "" {
		s.Secret = cur.Secret
	}
	return kvv1.SetObject(bm.app, settingsName, s)
}

// apiBase is the base of unsubscribe and email settings links: the app's API URL, else the Application URL.
func (bm *BulkMail) apiBase() string {
	base, err := apiurlv1.Base(bm.app)
	if err != nil {
		bm.app.Logger().Error("bulkmail: reading the app's API URL", "error", err)
		return strings.TrimRight(bm.app.Settings().Meta.AppURL, "/")
	}
	return base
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
