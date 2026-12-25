package paddle_test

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
	"pocketone.dev/ext/paddle"
	"pocketone.dev/ext/settings"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return paddle.New(paddle.Config{}) },
		conformance.Options{Deps: []extkit.Extension{kv.New()}})
}

// TestWithBilling sets Paddle up beside Billing, as every app that uses it does.
func TestWithBilling(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	exts := []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), paddle.New(paddle.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		t.Fatal(err)
	}
	p, ok := paymentsv1.Contract.Get(app, paddle.Name)
	if !ok {
		t.Fatal("paddle isn't a payments/v1 processor")
	}
	// Billing links to its settings page
	if info, err := p.Info(t.Context()); err != nil || info.SetupURL != "#/settings/extensions/paddle" {
		t.Fatalf("Info = %+v, %v", info, err)
	}
	// its SKU prices live in its own collection
	if _, err := p.SetSKU(t.Context(), paymentsv1.SKUPrice{SKU: "pro", Price: "id_pro", Sells: true}); err != nil {
		t.Fatal(err)
	}
	if got, err := p.PriceFor(t.Context(), paymentsv1.SKURef{SKU: "pro"}); err != nil || got.Price != "id_pro" {
		t.Fatalf("PriceFor = %v, %v", got, err)
	}
	if list, _ := p.SKUs(t.Context()); list.Collection != "_paddle_skus" {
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
	exts := []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), paddle.New(paddle.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		t.Fatal(err)
	}
	s := settingsv1.Contract.Must(app)
	for _, c := range []struct{ values, key, webhook string }{
		{`{"apiKey": "pdl_sdbx_apikey_x", "webhookSecret": "pdl_ntfset_x"}`, "true", "true"},
		{`{"apiKey": "", "webhookSecret": ""}`, "true", "true"},
		{`{"apiKey": null, "webhookSecret": ""}`, "false", "true"},
		{`{"apiKey": "", "webhookSecret": null}`, "false", "false"},
	} {
		got, err := s.Save(t.Context(), extkit.Auth{Kind: "superuser"}, settingsv1.Change{Extension: paddle.Name, Values: json.RawMessage(c.values)})
		if err != nil {
			t.Fatal(err)
		}
		if v := string(got.Values); !strings.Contains(v, `"apiKeySet":`+c.key) || !strings.Contains(v, `"webhookSecretSet":`+c.webhook) {
			t.Fatalf("after %s: %s", c.values, v)
		}
	}
}
