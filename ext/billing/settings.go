package billing

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// settingsName is where the settings live in the app's key-value store (kv/v1).
const settingsName = "_billing/settings"

// Settings are billing's own settings, edited on the Billing page.
type Settings struct {
	// CheckoutProcessor takes new checkouts (a payments/v1 key). Empty: the only installed processor.
	CheckoutProcessor string `json:"checkoutProcessor"`
	// OwnerCollection is the auth collection that buys (default users).
	OwnerCollection string `json:"ownerCollection"`
	// PayFirst lets signed-out visitors check out; the purchase is tied to an owner by its checkout email.
	PayFirst bool `json:"payFirst"`
	// SuccessURL and CancelURL are where the processor sends buyers back (default: the Application URL).
	SuccessURL string `json:"successUrl"`
	CancelURL  string `json:"cancelUrl"`
	// Proration is how quantity and plan changes are billed when the caller doesn't say: now, next_period or none.
	Proration string `json:"proration"`
	// Reconcile re-reads every item that hasn't ended from its processor once a day.
	Reconcile bool `json:"reconcile"`
}

func (s *Settings) defaults() {
	if s.OwnerCollection == "" {
		s.OwnerCollection = "users"
	}
	if s.Proration == "" {
		s.Proration = paymentsv1.ProrateNow
	}
}

// Settings returns the stored settings with defaults.
func (b *Billing) Settings() (Settings, error) {
	s := Settings{Reconcile: true}
	if _, err := kvv1.Get(b.app, settingsName, &s); err != nil {
		return Settings{}, err
	}
	s.defaults()
	return s, nil
}

// SaveSettings stores s after checking it.
func (b *Billing) SaveSettings(s Settings) error {
	for name, u := range map[string]string{"Success URL": s.SuccessURL, "Cancel URL": s.CancelURL} {
		if u == "" {
			continue
		}
		p, err := url.Parse(u)
		if err != nil || (p.Scheme != "https" && p.Scheme != "http") || p.Host == "" {
			return &extkit.Error{Code: "bad_request", Message: name + " must be an http(s) address", Status: 400}
		}
	}
	switch s.Proration {
	case "", paymentsv1.ProrateNow, paymentsv1.ProrateNextPeriod, paymentsv1.ProrateNone:
	default:
		return &extkit.Error{Code: "bad_request", Message: "proration must be now, next_period or none", Status: 400}
	}
	if s.CheckoutProcessor != "" {
		if _, ok := paymentsv1.Contract.Get(b.app, s.CheckoutProcessor); !ok {
			return &extkit.Error{Code: "bad_request", Message: "no payment processor named " + s.CheckoutProcessor + " is installed", Status: 400}
		}
	}
	if _, err := b.app.FindCollectionByNameOrId(s.OwnerCollection); s.OwnerCollection != "" && err != nil {
		return &extkit.Error{Code: "bad_request", Message: "no collection named " + s.OwnerCollection, Status: 400}
	}
	s.defaults()
	return kvv1.Set(b.app, settingsName, s)
}

// moveAPIURL hands the address these settings used to hold to the app's API URL setting.
func (b *Billing) moveAPIURL() error {
	var old struct {
		APIURL string `json:"apiUrl"`
	}
	if _, err := kvv1.Get(b.app, settingsName, &old); err != nil {
		return err
	}
	if moved, err := apiurlv1.Move(b.app, Name, old.APIURL); err != nil || !moved {
		return err
	}
	s, err := b.Settings()
	if err != nil {
		return err
	}
	return kvv1.Set(b.app, settingsName, s)
}

// checkoutProcessor is the processor that takes new checkouts.
func (b *Billing) checkoutProcessor(s Settings) (paymentsv1.Processor, bool) {
	if s.CheckoutProcessor != "" {
		return paymentsv1.Contract.Get(b.app, s.CheckoutProcessor)
	}
	all := paymentsv1.Contract.All(b.app)
	if len(all) == 1 {
		return all[0], true
	}
	return nil, false
}

// --- settings/v1 section ---------------------------------------------------------------------------------------

type settingsSection struct{ b *Billing }

func (s settingsSection) Info() settingsv1.Info {
	opts := []settingsv1.Option{{Value: "", Label: "The only installed processor"}}
	for _, p := range paymentsv1.Contract.All(s.b.app) {
		opts = append(opts, settingsv1.Option{Value: p.Name(), Label: p.Name()})
	}
	return settingsv1.Info{
		Extension:   Name,
		Title:       "Billing",
		Description: "Who buys, which processor takes checkouts, and where buyers land.",
		Fields: []settingsv1.Field{
			{Key: "checkoutProcessor", Label: "Checkout processor", Type: settingsv1.FieldSelect, Options: opts,
				Help: "New checkouts go here. Items bought through other installed processors keep renewing there."},
			{Key: "ownerCollection", Label: "Owner collection", Type: settingsv1.FieldText, Placeholder: "users",
				Help: "The auth collection whose records buy."},
			{Key: "payFirst", Label: "Signed-out checkout (pay first)", Type: settingsv1.FieldBool,
				Help: "Visitors can buy before they have an account; the purchase goes to the owner with the checkout email, or to the account your app makes for a new buyer (OnOwnerNeeded)."},
			{Key: "successUrl", Label: "Success URL", Type: settingsv1.FieldURL, Placeholder: "The Application URL"},
			{Key: "cancelUrl", Label: "Cancel URL", Type: settingsv1.FieldURL, Placeholder: "The Application URL"},
			{Key: "proration", Label: "Proration", Type: settingsv1.FieldSelect, Options: []settingsv1.Option{
				{Value: paymentsv1.ProrateNow, Label: "Charge or credit the difference now"},
				{Value: paymentsv1.ProrateNextPeriod, Label: "On the next invoice"},
				{Value: paymentsv1.ProrateNone, Label: "No proration"},
			}, Help: "For quantity and plan changes, when the caller doesn't say."},
			{Key: "reconcile", Label: "Reconcile daily", Type: settingsv1.FieldBool,
				Help: "Re-read every item that hasn't ended from its processor once a day (04:17 UTC)."},
		},
	}
}

// Notices implements settingsv1.Noticer: each payment processor's settings show the webhook URL to give it.
func (s settingsSection) Notices(ctx context.Context) ([]settingsv1.Notice, error) {
	l, err := api{s.b}.Processors(ctx, extkit.Internal)
	if err != nil {
		return nil, err
	}
	var out []settingsv1.Notice
	for _, p := range l.Processors {
		if page, ok := strings.CutPrefix(p.SetupURL, "#/settings/"); ok {
			out = append(out, settingsv1.Notice{Page: page, Text: "Webhook URL:", Copy: p.WebhookURL})
		}
	}
	return out, nil
}

func (s settingsSection) Get(context.Context) (json.RawMessage, error) {
	cur, err := s.b.Settings()
	if err != nil {
		return nil, err
	}
	return json.Marshal(cur)
}

func (s settingsSection) Save(ctx context.Context, values json.RawMessage) (json.RawMessage, error) {
	var next Settings
	if err := json.Unmarshal(values, &next); err != nil {
		return nil, &extkit.Error{Code: "bad_request", Message: "invalid settings", Status: 400}
	}
	if err := s.b.SaveSettings(next); err != nil {
		return nil, err
	}
	return s.Get(ctx)
}
