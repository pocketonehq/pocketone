// Command example runs one PocketOne app that sells through Creem: billing (ext/billing) with Creem as its only
// processor.
//
//	go run ./example serve
//
// Then, in the dashboard (admin@example.com / password): Settings → Extensions → Creem, paste a test-mode API key
// (creem_test_...), and add a SKU on Billing → SKUs and its Creem product id in _creem_skus. Creem sends webhooks only
// to a public HTTPS address, so put the app behind a tunnel (ngrok, cloudflared), add
// <tunnel>/api/_c/billing/v1/webhook?provider=creem as a test-mode webhook and paste its secret. As user@example.com,
// POST /api/_c/billing/v1/checkout {"sku": "<key>"}, open the URL it returns and pay with one of Creem's test
// cards.
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password, app user user@example.com / password.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/billing"
	"pocketone.dev/ext/creem"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	exts := []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), creem.New(creem.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
