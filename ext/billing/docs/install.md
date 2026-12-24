---
title: Add Billing to your app
description: "Build a pocketone binary with Billing and a payment processor: one main.go, then the dashboard's Billing settings."
---

# Add Billing to your app

Billing and the processors aren't in the stock `pocketone` binary. You add them in a small Go program that builds
your own: every standard extension, plus Billing and the processors you sell through. Your `pb_hooks`, `pb_pages`
and `pb_migrations` work exactly as before.

## 1. Make the program

In your app's folder, next to `pb_data`:

```sh
go mod init example.com/myapp
go get pocketone.dev/ext/standard pocketone.dev/ext/billing pocketone.dev/ext/stripe
```

```go
// main.go
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/billing"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/standard"
	"pocketone.dev/ext/stripe"
)

func main() {
	set := standard.New()
	set.Add(
		billing.New(billing.Config{}),
		stripe.New(stripe.Config{}),
	)
	app := set.NewApp(pocketbase.Config{}, jsvm.Config{HooksDir: "pb_hooks"})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

Swap `stripe` for `paddle` (`pocketone.dev/ext/paddle`) or `creem` (`pocketone.dev/ext/creem`), or add more than
one. Billing needs the Settings and KV extensions, which the standard set already has. To read `pocketone.yaml`
the way the stock binary does, build the app with `standard.AppFromConfig` as
[Standard extensions](/docs/extensions/standard) shows.

## 2. Run it

```sh
go run . serve
```

The first start adds Billing's collections: `_billing_skus`, `_billing_items` (one per subscription, order or
manual grant), `_billing_events` (every webhook) and `_billing_checkouts`. `$billing` is now in your pages and
`pb_hooks`.

Build it for a server the usual Go way (`GOOS=linux GOARCH=amd64 go build -o myapp .`) and run `./myapp serve` where you
ran `pocketone serve`.

## 3. Set it up in the dashboard

Open your app's dashboard at `https://<your app>/_/`, click **Billing** in the main menu (beside **Collections**,
**Logs** and **Settings**), then **Settings** in the Billing sidebar.

| Setting | What it does |
|---|---|
| Checkout processor | Which installed processor takes new checkouts. Leave it empty when only one is installed. |
| Owner collection | The auth collection whose records buy (`users`). |
| Signed-out checkout (pay first) | Visitors can buy before they have an account. See [Pay first](checkout.md#pay-first). |
| Success URL, Cancel URL | Where the processor sends buyers back. Both default to the Application URL. |
| Proration | How quantity and plan changes are charged when the caller doesn't say: now, at the next period, or not at all. |
| Reconcile daily | Re-reads every item that hasn't ended from its processor once a day and fixes anything that drifted. |

Webhook and checkout-page URLs start with your **Application URL**. If that's a separate site, set this app's address on
**Settings → Extensions → API URL** first.

The page lists the installed processors, each with a link to its own settings under **Settings → Extensions**: its keys,
a **Test** button, and the webhook URL to paste into the processor's dashboard. Follow your processor's page: [Stripe](../../stripe/docs/index.md),
[Paddle](../../paddle/docs/index.md) or [Creem](../../creem/docs/index.md).

Then add what you sell: [SKUs and prices](skus.md).
