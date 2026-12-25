// Package billing is billing/v1 for a PocketOne app: products, items (who bought what), entitlements, pay-first
// checkout, processors' webhooks and a daily reconcile, with a Billing page in the dashboard. Payment processors are
// payments/v1 providers (ext/stripe, ext/paddle, ext/creem); billing works with whichever are installed.
//
//	extkit.Setup(app, []extkit.Extension{kv.New(), billing.New(billing.Config{}), stripe.New()}, nil, nil)
package billing

import (
	accessv1 "pocketone.dev/ext/contracts/access/v1"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	billingv1 "pocketone.dev/ext/contracts/billing/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's name.
const Name = "billing"

// Config is set by whoever builds the binary.
type Config struct {
	// Now is the clock (tests).
	Now func() time.Time
}

// Extension is billing as a PocketOne extension.
type Extension struct{ cfg Config }

var (
	_ extkit.Extension = (*Extension)(nil)
	_ extkit.Migrator  = (*Extension)(nil)
)

// New returns the extension.
func New(cfg Config) *Extension { return &Extension{cfg: cfg} }

// Name implements extkit.Extension.
func (*Extension) Name() string { return Name }

// Contracts implements extkit.Declarer. Billing runs with no processor (manual grants only) until one is installed.
func (*Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("billing/v1", "dashboard.plugin/v1"),
		Defaults:   extkit.IDs("billing/v1"),
		Requires:   extkit.IDs("kv/v1"), // its settings are there
		WorksWith:  extkit.IDs("payments/v1", "settings/v1", "api-url/v1"),
	}
}

// Register implements extkit.Extension.
func (e *Extension) Register(app core.App, _ extkit.Config) error {
	cfg := e.cfg
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	b := &Billing{app: app, cfg: cfg}
	app.Store().Set(storeKey, b)
	billingv1.Contract.ProvideDefault(app, api{b})
	provideSuperdash(app)
	apiurlv1.AddUse(app, apiurlv1.Use{Extension: Name, Text: "Webhook and checkout-page URLs start with"})
	// owners manage their own billing; a superuser may switch it off in Settings → Extensions → Access
	accessv1.AddDefault(app, Name, accessv1.Default{Name: "owners", Grant: []string{"billing"},
		WhoOf: func() string {
			if s, err := b.Settings(); err == nil && s.OwnerCollection != "" {
				return s.OwnerCollection
			}
			return "users"
		},
		Description: "The accounts that buy (billing's owner collection) manage their own subscriptions and see their own items."})
	// its settings section lists the installed processors, which can be looked up only once the contracts are sealed. An
	// app that registers extensions one by one seals in a bootstrap hook, so this one is outermost (it runs its part
	// after every other hook's).
	app.OnBootstrap().Bind(&hook.Handler[*core.BootstrapEvent]{
		Id:       "__billingSettingsSection__",
		Priority: -1000,
		Func: func(e *core.BootstrapEvent) error {
			if err := e.Next(); err != nil {
				return err
			}
			settingsv1.Add(e.App, settingsSection{b})
			return nil
		},
	})

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		extkit.Cron(se.App, Name, "reconcile", "17 4 * * *", func() {
			s, err := b.Settings()
			if err != nil || !s.Reconcile {
				return
			}
			res, err := b.Reconcile(false)
			if err != nil {
				se.App.Logger().Error("billing: reconcile", "error", err)
				return
			}
			se.App.Logger().Info("billing: reconcile", "checked", res.Checked, "changed", len(res.Changed), "errors", len(res.Errors))
		})
		return se.Next()
	})
	return nil
}

const storeKey = "billing"

// For returns the billing service registered on app, or nil.
func For(app core.App) *Billing {
	b, _ := app.Store().Get(storeKey).(*Billing)
	return b
}
