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

Open your app's dashboard at `https://<your app>/_/`. **Billing > Overview** lists the steps: connect a processor, choose
which one takes checkouts if you installed several, and add something to sell.

**Settings > Billing > Checkout** lists the installed processors, each with a link to its own page. That page has its
keys, a **Test the key** button, and the webhook address and events to set at the processor. Follow your processor's
page: [Stripe](../../stripe/docs/index.md), [Paddle](../../paddle/docs/index.md) or [Creem](../../creem/docs/index.md).

Checkout also has Billing's own settings:

| Setting | What it does |
|---|---|
| New checkouts go to | The processor that takes new checkouts. It shows when more than one is installed; an only processor takes them by itself. |
| Let visitors buy before they have an account | Visitors can buy before they have an account. See [Pay first](checkout.md#pay-first). |
| After paying, After going back | Where the processor sends buyers back. Both default to the Application URL. |
| When a quantity or plan changes | How quantity and plan changes are charged when the caller doesn't say: now, at the next period, or not at all. |
| Compare with the processors every day | Reads every item that hasn't ended from its processor once a day and corrects those that are different there. |
| Who buys (under **More options**) | The auth collection whose records buy (`users`). |

Webhook and checkout-page URLs start with your Application URL. If that's a separate site, set this app's address on
**Settings > App > API URL** first.

Then add what you sell: [SKUs and prices](skus.md).
