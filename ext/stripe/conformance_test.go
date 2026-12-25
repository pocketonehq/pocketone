package stripe_test

import (
	"encoding/json"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"pocketone.dev/ext/billing"
	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/stripe"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return stripe.New(stripe.Config{}) },
		conformance.Options{Deps: []extkit.Extension{kv.New()}})
}

// TestWithBilling sets Stripe up beside Billing, as every app that uses it does.
func TestWithBilling(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	exts := []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), stripe.New(stripe.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		t.Fatal(err)
	}
	p, ok := paymentsv1.Contract.Get(app, stripe.Name)
	if !ok {
		t.Fatal("stripe isn't a payments/v1 processor")
	}
	// Billing links to its settings page
	if info, err := p.Info(t.Context()); err != nil || info.SetupURL != "#/settings/extensions/stripe" {
		t.Fatalf("Info = %+v, %v", info, err)
	}
	// its SKU prices live in its own collection
	if _, err := p.SetSKU(t.Context(), paymentsv1.SKUPrice{SKU: "pro", Price: "id_pro", Sells: true}); err != nil {
		t.Fatal(err)
	}
	if got, err := p.PriceFor(t.Context(), paymentsv1.SKURef{SKU: "pro"}); err != nil || got.Price != "id_pro" {
		t.Fatalf("PriceFor = %v, %v", got, err)
	}
	if list, _ := p.SKUs(t.Context()); list.Collection != "_stripe_skus" {
		t.Fatalf("collection %q", list.Collection)
	}
}

// A saved key stays when the form sends it empty, and goes when it sends null (Remove).
func TestRemoveKey(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	exts := []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), stripe.New(stripe.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		t.Fatal(err)
	}
	s := settingsv1.Contract.Must(app)
	for _, c := range []struct{ values, key, webhook string }{
		{`{"secretKey": "sk_test_x", "webhookSecret": "whsec_x"}`, "true", "true"},
		{`{"secretKey": "", "webhookSecret": ""}`, "true", "true"},
		{`{"secretKey": null, "webhookSecret": ""}`, "false", "true"},
		{`{"secretKey": "", "webhookSecret": null}`, "false", "false"},
	} {
		got, err := s.Save(t.Context(), extkit.Auth{Kind: "superuser"}, settingsv1.Change{Extension: stripe.Name, Values: json.RawMessage(c.values)})
		if err != nil {
			t.Fatal(err)
		}
		if v := string(got.Values); !strings.Contains(v, `"secretKeySet":`+c.key) || !strings.Contains(v, `"webhookSecretSet":`+c.webhook) {
			t.Fatalf("after %s: %s", c.values, v)
		}
	}
}
