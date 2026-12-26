// Package stripe is payments/v1 for Stripe: billing (ext/billing) sells through Stripe Checkout, with Stripe Managed
// Payments (Stripe as merchant of record) on by default. Plain net/http, no Stripe SDK.
//
//	extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), stripe.New(stripe.Config{})}, nil, nil)
//
// Its settings (secret key, webhook signing secret, Managed Payments) are on Settings > Billing > Stripe.
package stripe

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's name and the processor's key ("stripe" on every item it sold).
const Name = "stripe"

// Config is set by whoever builds the binary.
type Config struct {
	// APIBase replaces Stripe's API address (tests, stripe-mock).
	APIBase string
	// HTTPClient makes the API calls (default: http.DefaultClient; every call has a 30 s limit).
	HTTPClient *http.Client
	// Now is the clock (tests).
	Now func() time.Time
}

// Extension is Stripe as a PocketOne extension.
type Extension struct{ cfg Config }

var (
	_ extkit.Extension = (*Extension)(nil)
	_ extkit.Migrator  = (*Extension)(nil)
)

// skuSpec is Stripe's SKU collection: which Stripe price sells which SKU (billing's _billing_skus key).
var skuSpec = paymentsv1.SKUTableSpec{Processor: Name, Collection: "_stripe_skus", ID: "pbc_stripe_skus",
	PriceField: "price_id", PriceHelp: "The Stripe price id (price_...)."}

// Migrations implements extkit.Migrator: 0001 creates _stripe_skus (copying Stripe's ids from billing's old
// _billing_products.prices, on an app that has it).
func (*Extension) Migrations() []extkit.Migration {
	return []extkit.Migration{{Name: "0001_skus",
		Up:   func(tx core.App) error { return paymentsv1.CreateSKUTable(tx, skuSpec) },
		Down: func(tx core.App) error { return paymentsv1.DropSKUTable(tx, skuSpec) }}}
}

// New returns the extension.
func New(cfg Config) *Extension { return &Extension{cfg: cfg} }

// Name implements extkit.Extension.
func (*Extension) Name() string { return Name }

// Contracts implements extkit.Declarer.
func (*Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("payments/v1", "superdash.pages/v1"),
		Requires:   extkit.IDs("kv/v1"), // its settings are there
		WorksWith:  extkit.IDs("settings/v1"),
	}
}

// Register implements extkit.Extension.
func (e *Extension) Register(app core.App, _ extkit.Config) error {
	s := &Stripe{base: strings.TrimRight(e.cfg.APIBase, "/"), http: e.cfg.HTTPClient, now: e.cfg.Now}
	if s.base == "" {
		s.base = DefaultAPIBase
	}
	if s.http == nil {
		s.http = http.DefaultClient
	}
	if s.now == nil {
		s.now = time.Now
	}
	s.settings = func() (Settings, error) { return load(app) }
	s.SKUTable = paymentsv1.SKUTable{App: app, Spec: skuSpec}
	paymentsv1.Contract.Provide(app, s)
	provideSuperdash(app)
	settingsv1.Add(app, section{app: app, s: s})
	return nil
}

// settingsName is where the settings live in the app's key-value store.
const settingsName = "_stripe/settings"

// Settings are Stripe's settings, edited on Settings > Billing > Stripe.
type Settings struct {
	// SecretKey is the API key (sk_live_..., sk_test_..., or a restricted rk_ key).
	SecretKey string `json:"secretKey"`
	// WebhookSecret signs the webhook's calls (whsec_...), from the endpoint in Stripe's dashboard.
	WebhookSecret string `json:"webhookSecret"`
	// ManagedPayments makes Stripe the merchant of record for new checkouts: it collects and files sales tax and VAT
	// and handles disputes. Checkouts that started without it renew as they are.
	ManagedPayments bool `json:"managedPayments"`
}

func (s Settings) sandbox() bool {
	return strings.HasPrefix(s.SecretKey, "sk_test_") || strings.HasPrefix(s.SecretKey, "rk_test_")
}

func load(app core.App) (Settings, error) {
	s := Settings{ManagedPayments: true}
	if _, err := kvv1.GetObject(app, settingsName, &s); err != nil {
		return Settings{}, err
	}
	return s, nil
}

// --- settings/v1 section ---------------------------------------------------------------------------------------

type section struct {
	app core.App
	s   *Stripe
}

func (section) Info() settingsv1.Info {
	return settingsv1.Info{
		Extension:   Name,
		Title:       "Stripe",
		Description: "Stripe Checkout. Add the webhook URL below as an endpoint in Stripe (Developers → Webhooks) and paste its signing secret here. The endpoint needs these events: " + strings.Join(Events, ", ") + ".",
		Testable:    true,
		Fields: []settingsv1.Field{
			{Key: "secretKey", Label: "Secret key", Type: settingsv1.FieldSecret,
				OnRemove: "Without it, checkouts stop and Billing can't change or refund existing Stripe purchases.", Placeholder: "sk_live_... or sk_test_...",
				Help: "A test key (sk_test_) uses Stripe's sandbox. A restricted key works when it can write Checkout Sessions, subscriptions and refunds and read prices, customers and payments."},
			{Key: "webhookSecret", Label: "Webhook signing secret", Type: settingsv1.FieldSecret,
				OnRemove: "Without it, renewals and cancellations from Stripe no longer reach Billing.", Placeholder: "whsec_..."},
			{Key: "managedPayments", Label: "Managed Payments", Type: settingsv1.FieldBool,
				Help: "Stripe sells as merchant of record: it collects and files sales tax and VAT and handles disputes, for an extra fee. Applies to new checkouts."},
		},
	}
}

// view is what the dashboard sees: secrets blank, with flags saying they're set.
func view(s Settings) (json.RawMessage, error) {
	return json.Marshal(map[string]any{
		"secretKey": "", "secretKeySet": s.SecretKey != "",
		"webhookSecret": "", "webhookSecretSet": s.WebhookSecret != "",
		"managedPayments": s.ManagedPayments,
	})
}

func (x section) Get(context.Context) (json.RawMessage, error) {
	s, err := load(x.app)
	if err != nil {
		return nil, err
	}
	return view(s)
}

// merge applies a form's values to the saved settings: an empty secret keeps the saved one, null removes it.
func (x section) merge(values json.RawMessage) (Settings, error) {
	cur, err := load(x.app)
	if err != nil {
		return Settings{}, err
	}
	var in Settings
	if err := json.Unmarshal(values, &in); err != nil {
		return Settings{}, &extkit.Error{Code: "bad_request", Message: "invalid settings", Status: 400}
	}
	in.SecretKey, in.WebhookSecret = strings.TrimSpace(in.SecretKey), strings.TrimSpace(in.WebhookSecret)
	in.SecretKey = settingsv1.Secret(values, "secretKey", in.SecretKey, cur.SecretKey)
	in.WebhookSecret = settingsv1.Secret(values, "webhookSecret", in.WebhookSecret, cur.WebhookSecret)
	if in.SecretKey != "" && !strings.HasPrefix(in.SecretKey, "sk_") && !strings.HasPrefix(in.SecretKey, "rk_") {
		return Settings{}, &extkit.Error{Code: "bad_request", Message: "the secret key starts with sk_ or rk_ (not the publishable pk_ key)", Status: 400}
	}
	if in.WebhookSecret != "" && !strings.HasPrefix(in.WebhookSecret, "whsec_") {
		return Settings{}, &extkit.Error{Code: "bad_request", Message: "the webhook signing secret starts with whsec_", Status: 400}
	}
	return in, nil
}

func (x section) Save(_ context.Context, values json.RawMessage) (json.RawMessage, error) {
	next, err := x.merge(values)
	if err != nil {
		return nil, err
	}
	if err := kvv1.SetObject(x.app, settingsName, next); err != nil {
		return nil, err
	}
	return view(next)
}

// Test makes one read call with the key.
func (x section) Test(ctx context.Context, values json.RawMessage) error {
	next, err := x.merge(values)
	if err != nil {
		return err
	}
	if next.SecretKey == "" {
		return paymentsv1.ErrNotConfigured
	}
	return x.s.callWith(ctx, next.SecretKey, http.MethodGet, "/prices", params{"limit": "1"}, nil)
}
