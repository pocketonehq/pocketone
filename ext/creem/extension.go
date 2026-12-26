// Package creem is payments/v1 for Creem: billing (ext/billing) sells through Creem's hosted checkout, with Creem as
// merchant of record. Plain net/http, no Creem SDK.
//
//	extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), creem.New(creem.Config{})}, nil, nil)
//
// Its settings (API key, webhook secret) are on Settings > Billing > Creem.
package creem

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's name and the processor's key ("creem" on every item it sold).
const Name = "creem"

// Config is set by whoever builds the binary.
type Config struct {
	// APIBase replaces Creem's API address, which is otherwise picked from the key (tests).
	APIBase string
	// HTTPClient makes the API calls (default: http.DefaultClient; every call has a 30 s limit).
	HTTPClient *http.Client
}

// Extension is Creem as a PocketOne extension.
type Extension struct{ cfg Config }

var (
	_ extkit.Extension = (*Extension)(nil)
	_ extkit.Migrator  = (*Extension)(nil)
)

// skuSpec is Creem's SKU collection: which Creem product sells which SKU (billing's _billing_skus key).
var skuSpec = paymentsv1.SKUTableSpec{Processor: Name, Collection: "_creem_skus", ID: "pbc_creem_skus",
	PriceField: "product_id", PriceHelp: "The Creem product id (prod_...): what a Creem checkout sells."}

// Migrations implements extkit.Migrator: 0001 creates _creem_skus (copying Creem's ids from billing's old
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
	c := &Creem{base: strings.TrimRight(e.cfg.APIBase, "/"), http: e.cfg.HTTPClient}
	if c.http == nil {
		c.http = http.DefaultClient
	}
	c.settings = func() (Settings, error) { return load(app) }
	c.SKUTable = paymentsv1.SKUTable{App: app, Spec: skuSpec}
	paymentsv1.Contract.Provide(app, c)
	provideSuperdash(app)
	settingsv1.Add(app, section{app: app, c: c})
	return nil
}

// settingsName is where the settings live in the app's key-value store.
const settingsName = "_creem/settings"

// Settings are Creem's settings, edited on Settings > Billing > Creem.
type Settings struct {
	// APIKey is the API key (creem_..., or creem_test_... for test mode).
	APIKey string `json:"apiKey"`
	// WebhookSecret signs the webhook's calls, from the webhook in Creem's dashboard.
	WebhookSecret string `json:"webhookSecret"`
}

// testKey says a key is a test-mode key, which uses Creem's test API.
func testKey(key string) bool { return strings.HasPrefix(key, "creem_test_") }

func load(app core.App) (Settings, error) {
	var s Settings
	if _, err := kvv1.GetObject(app, settingsName, &s); err != nil {
		return Settings{}, err
	}
	return s, nil
}

// --- settings/v1 section ---------------------------------------------------------------------------------------

type section struct {
	app core.App
	c   *Creem
}

func (section) Info() settingsv1.Info {
	return settingsv1.Info{
		Extension:   Name,
		Title:       "Creem",
		Description: "Creem's hosted checkout, with Creem as merchant of record. In Creem, add the webhook URL below as a webhook (Developers → Webhooks) and paste its secret here. The webhook needs these events: " + strings.Join(Events, ", ") + ".",
		Testable:    true,
		Fields: []settingsv1.Field{
			{Key: "apiKey", Label: "API key", Type: settingsv1.FieldSecret,
				OnRemove: "Without it, checkouts stop and Billing can't change or refund existing Creem purchases.", Placeholder: "creem_... or creem_test_...",
				Help: "From Developers in Creem's dashboard. A test-mode key (creem_test_, shown with Test Mode on) uses Creem's test API."},
			{Key: "webhookSecret", Label: "Webhook secret", Type: settingsv1.FieldSecret,
				OnRemove: "Without it, renewals and cancellations from Creem no longer reach Billing.",
				Help:     "From the webhook in Creem's dashboard (Developers → Webhooks). Test mode has its own webhooks and secret."},
		},
	}
}

// view is what the dashboard sees: secrets blank, with flags saying they're set.
func view(s Settings) (json.RawMessage, error) {
	return json.Marshal(map[string]any{
		"apiKey": "", "apiKeySet": s.APIKey != "",
		"webhookSecret": "", "webhookSecretSet": s.WebhookSecret != "",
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
	in.APIKey, in.WebhookSecret = strings.TrimSpace(in.APIKey), strings.TrimSpace(in.WebhookSecret)
	in.APIKey = settingsv1.Secret(values, "apiKey", in.APIKey, cur.APIKey)
	in.WebhookSecret = settingsv1.Secret(values, "webhookSecret", in.WebhookSecret, cur.WebhookSecret)
	if in.APIKey != "" && !strings.HasPrefix(in.APIKey, "creem_") {
		return Settings{}, &extkit.Error{Code: "bad_request", Message: "the API key starts with creem_", Status: 400}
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
	if next.APIKey == "" {
		return paymentsv1.ErrNotConfigured
	}
	return x.c.callWith(ctx, next.APIKey, http.MethodGet, "/v1/products/search",
		url.Values{"page_number": {"1"}, "page_size": {"1"}}, nil, nil)
}
