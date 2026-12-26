// Command example runs one PocketOne app with billing: a Billing page in the dashboard, two SKUs, and a demo
// payment processor (demo.go) whose checkout page has a Pay button, so the whole flow runs with no account anywhere.
//
//	go run ./example serve
//
// Then, as user@example.com (an app user), POST /api/_c/billing/v1/checkout {"sku": "pro", "quantity": 2},
// open the URL it returns, press Pay, and see the item and its entitlements on Billing > Customers.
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
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), demoProcessor{}}, nil, nil); err != nil {
		log.Fatal(err)
	}
	seedSKUs(app)
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
