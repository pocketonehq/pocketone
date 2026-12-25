// Command example runs one PocketOne app that sells through Stripe: billing (ext/billing) with Stripe as its only
// processor.
//
//	go run ./example serve
//
// Then, in the dashboard (admin@example.com / password): Settings → Extensions → Stripe, paste a test secret key (sk_test_...),
// and add a SKU on Billing → SKUs and its price id in _stripe_skus. For webhooks on your machine, run
// `stripe listen --forward-to 'localhost:8090/api/_c/billing/v1/webhook?provider=stripe' --events <the README's list>`
// and paste the signing secret it prints. As user@example.com, POST /api/_c/billing/v1/checkout {"sku": "<key>"},
// open the URL it returns and pay with card 4242 4242 4242 4242.
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password, app user user@example.com / password.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/billing"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/stripe"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	exts := []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), stripe.New(stripe.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
