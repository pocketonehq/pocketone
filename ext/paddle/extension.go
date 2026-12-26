// Package paddle is payments/v1 for Paddle Billing: billing (ext/billing) sells through Paddle, which is the merchant
// of record (it collects and files sales tax and VAT and handles disputes). Plain net/http, no Paddle SDK.
//
//	extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), paddle.New(paddle.Config{})}, nil, nil)
//
// Its settings (API key, client-side token, webhook secret) are on Settings > Billing > Paddle.
package paddle

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's name and the processor's key ("paddle" on every item it sold).
const Name = "paddle"

// Config is set by whoever builds the binary.
type Config struct {
	// APIBase replaces Paddle's API address, live and sandbox (tests).
	APIBase string
	// HTTPClient makes the API calls (default: http.DefaultClient; every call has a 30 s limit).
	HTTPClient *http.Client
	// Now is the clock (tests).
	Now func() time.Time
}

// Extension is Paddle as a PocketOne extension.
type Extension struct{ cfg Config }

var (
	_ extkit.Extension = (*Extension)(nil)
	_ extkit.Migrator  = (*Extension)(nil)
)

// skuSpec is Paddle's SKU collection: which Paddle price sells which SKU (billing's _billing_skus key).
var skuSpec = paymentsv1.SKUTableSpec{Processor: Name, Collection: "_paddle_skus", ID: "pbc_paddle_skus",
	PriceField: "price_id", PriceHelp: "The Paddle price id (pri_...)."}

// Migrations implements extkit.Migrator: 0001 creates _paddle_skus (copying Paddle's ids from billing's old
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
	p := &Paddle{apiBase: strings.TrimRight(e.cfg.APIBase, "/"), http: e.cfg.HTTPClient, now: e.cfg.Now}
	if p.http == nil {
		p.http = http.DefaultClient
	}
	if p.now == nil {
		p.now = time.Now
	}
	p.settings = func() (Settings, error) { return load(app) }
	p.SKUTable = paymentsv1.SKUTable{App: app, Spec: skuSpec}
	paymentsv1.Contract.Provide(app, p)
	provideSuperdash(app)
	settingsv1.Add(app, section{app: app, p: p})
	return nil
}

// settingsName is where the settings live in the app's key-value store.
const settingsName = "_paddle/settings"

// Settings are Paddle's settings, edited on Settings > Billing > Paddle.
type Settings struct {
	// APIKey is a server-side API key: pdl_live_apikey_... or, for a sandbox account, pdl_sdbx_apikey_....
	APIKey string `json:"apiKey"`
	// ClientToken lets the checkout page load Paddle.js (live_... or test_...). It is public: it ships in the page.
	ClientToken string `json:"clientToken"`
	// WebhookSecret signs the webhook's calls (pdl_ntfset_...), from the notification destination in Paddle.
	WebhookSecret string `json:"webhookSecret"`
}

func (s Settings) sandbox() bool { return strings.HasPrefix(s.APIKey, "pdl_sdbx_") }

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
	p   *Paddle
}

func (section) Info() settingsv1.Info {
	return settingsv1.Info{
		Extension:   Name,
		Title:       "Paddle",
		Description: "Paddle Billing, as merchant of record. Add the webhook URL below as a notification destination in Paddle (Developer tools → Notifications) and paste its secret key here. The destination needs these events: " + strings.Join(Events, ", ") + ".",
		Testable:    true,
		Fields: []settingsv1.Field{
			{Key: "apiKey", Label: "API key", Type: settingsv1.FieldSecret,
				OnRemove: "Without it, checkouts stop and Billing can't change or refund existing Paddle purchases.", Placeholder: "pdl_live_apikey_... or pdl_sdbx_apikey_...",
				Help: "Developer tools → Authentication. A sandbox key (pdl_sdbx_) uses Paddle's sandbox."},
			{Key: "clientToken", Label: "Client-side token", Type: settingsv1.FieldText, Placeholder: "live_... or test_...",
				Help: "Developer tools → Authentication. The checkout page loads Paddle.js with it; it isn't secret."},
			{Key: "webhookSecret", Label: "Webhook secret key", Type: settingsv1.FieldSecret,
				OnRemove: "Without it, renewals and cancellations from Paddle no longer reach Billing.", Placeholder: "pdl_ntfset_...",
				Help: "The secret key of the notification destination."},
		},
	}
}

// view is what the dashboard sees: secrets blank, with flags saying they're set.
func view(s Settings) (json.RawMessage, error) {
	return json.Marshal(map[string]any{
		"apiKey": "", "apiKeySet": s.APIKey != "",
		"clientToken":   s.ClientToken,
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
	in.APIKey, in.ClientToken, in.WebhookSecret = strings.TrimSpace(in.APIKey), strings.TrimSpace(in.ClientToken), strings.TrimSpace(in.WebhookSecret)
	in.APIKey = settingsv1.Secret(values, "apiKey", in.APIKey, cur.APIKey)
	in.WebhookSecret = settingsv1.Secret(values, "webhookSecret", in.WebhookSecret, cur.WebhookSecret)
	bad := func(msg string) (Settings, error) {
		return Settings{}, &extkit.Error{Code: "bad_request", Message: msg, Status: 400}
	}
	if in.APIKey != "" && !strings.HasPrefix(in.APIKey, "pdl_live_apikey_") && !strings.HasPrefix(in.APIKey, "pdl_sdbx_apikey_") {
		return bad("the API key starts with pdl_live_apikey_ or pdl_sdbx_apikey_")
	}
	if in.ClientToken != "" && !strings.HasPrefix(in.ClientToken, "live_") && !strings.HasPrefix(in.ClientToken, "test_") {
		return bad("the client-side token starts with live_ or test_")
	}
	if in.APIKey != "" && in.ClientToken != "" && in.sandbox() != strings.HasPrefix(in.ClientToken, "test_") {
		return bad("the API key and the client-side token come from different accounts (sandbox and live)")
	}
	if in.WebhookSecret != "" && !strings.HasPrefix(in.WebhookSecret, "pdl_ntfset_") {
		return bad("the webhook secret key starts with pdl_ntfset_")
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
	return x.p.callWith(ctx, next, http.MethodGet, "/prices", url.Values{"per_page": {"1"}}, nil, nil)
}
