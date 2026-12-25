// Command example runs one PocketOne app that sells through Paddle: billing (ext/billing) with Paddle as its only
// processor.
//
//	go run ./example serve
//
// Then, in the dashboard (admin@example.com / password): Settings → Extensions → Paddle, paste a sandbox API key
// (pdl_sdbx_apikey_...) and client-side token (test_...) from Paddle's sandbox, and add a SKU on Billing →
// SKUs and its price id in _paddle_skus. Paddle sends webhooks only to a public HTTPS address, so put the app
// behind a tunnel (ngrok, cloudflared) and add <tunnel>/api/_c/billing/v1/webhook?provider=paddle as a notification
// destination. As user@example.com, POST /api/_c/billing/v1/checkout {"sku": "<key>"}, open the URL it returns
// and pay with card 4242 4242 4242 4242.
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
	"pocketone.dev/ext/paddle"
	"pocketone.dev/ext/settings"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	exts := []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), paddle.New(paddle.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
