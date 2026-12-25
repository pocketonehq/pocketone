---
owners: ["@benallfree"]
version: 0.2.0
title: "Billing"
group: saas
summary: "Sell subscriptions and one-time purchases through any payment processor: SKUs, checkout, webhooks, entitlements and a Billing page in the dashboard."
---

# Billing

Billing lets an app sell. You list SKUs (each thing you sell, in each configuration), each with a price at your payment processor and what it grants (`instances: 1`,
`seats: 5`). Signed-in users, or visitors when pay-first is on, check out. Billing keeps every subscription and order
in step with the processor, and your code asks one question: what does this owner have?

Processors are separate extensions that provide [payments/v1](../contracts/payments/v1/README.md), such as Stripe,
Paddle or Creem. Several can be installed at once; one takes new checkouts, and the others keep renewing what was
bought through them.

## Install

```go
extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), billing.New(billing.Config{}), stripe.New(stripe.Config{})}, nil, nil)
```

The module is `pocketone.dev/ext/billing`. It adds four collections: `_billing_skus`, `_billing_items` (one per
subscription, order or manual grant), `_billing_events` (every webhook) and `_billing_checkouts`.

## Configure

Open **Billing → Settings** in the dashboard. It links to each processor's own tab, where its keys are.

| Setting | What it does |
|---|---|
| Checkout processor | Which installed processor takes new checkouts. Leave it empty when only one is installed. |
| Owner collection | The auth collection whose records buy (`users`). |
| Signed-out checkout (pay first) | Visitors can buy before they have an account. The purchase goes to the owner with the checkout email, matched without regard to case, or to the account your app makes for a new buyer in `OnOwnerNeeded`; the checkout returns a claim token for your app's welcome email. |
| Success URL, Cancel URL | Where the processor sends buyers back. Both default to the Application URL. |
| Proration | How quantity and plan changes are charged when the caller doesn't say: now, at the next period, or not at all. |
| Reconcile daily | Re-reads every item that hasn't ended from its processor at 04:17 UTC and fixes anything that drifted. |

Copy each processor's webhook URL from its settings page into the processor's dashboard. Webhook and checkout-page URLs
start with the app's [API URL](../api-url/README.md), else the Application URL.

SKUs live in `_billing_skus`. Add them under **Billing → SKUs**: `key` is the SKU, and `grants` lists what one unit
grants (`{"instances": 1}`). Each processor keeps its own prices for them, in its own collection (`_stripe_skus`:
`sku` → `price_id`), linked from that page (**Stripe prices**); a SKU can have several prices at a processor, and the one marked `sells`
takes new checkouts. Billing → SKUs checks each price at its processor: that it exists and matches the SKU's kind.

## Use

In page code and `pb_hooks`, `$billing` acts as the auth record you pass it (`ctx.auth` in Pages), with that user's
rights:

```ts
const { totals } = $billing.entitlements(ctx.auth)                     // totals.instances === 2
const { url } = await $billing.checkout.async(ctx.auth, { sku: "pro" })
return ctx.res.redirect(url)
```

`items` and `portal` work the same way; `checkout` and `portal` call the processor, so page code awaits their `.async`
forms. The guides on pocketone.dev ([Billing](docs/index.md)) cover checkout, pay first, entitlements and processors.

The [billing/v1](../contracts/billing/v1/README.md) contract is the API. From the browser:

```js
// signed in: start a checkout and send the browser to its URL
const { url } = await pb.send("/api/_c/billing/v1/checkout", { method: "POST", body: { sku: "pro", quantity: 2 } });
location.href = url;

// what the signed-in user has
const { totals } = await pb.send(`/api/_c/billing/v1/entitlements?collection=users&owner=${pb.authStore.record.id}`);
// totals.instances === 2
```

Owners manage their own subscriptions with `portal`, `cancel`, `resume`, `quantity` and `plan`. Superusers can also
`refund`, `grant`, `revoke`, `sync` and `reconcile`. In Go, `billing.For(app).Entitlements(collection, owner)` gives
the same totals, and `billingv1.OnItemChanged(app)` fires after any item changes, with the entitlements before and
after, so you can provision or tear down what was paid for.

A webhook never trusts its payload. Billing reads the subscription or order back from the processor and writes what
it finds. Webhooks can arrive twice or out of order and the result is the same.

In the dashboard, **Billing** has these tabs, for superusers:

| Tab | What it does |
|---|---|
| Overview | How many items are active, trialing, past due, cancelling or paid; which processors are installed and set up; the latest changes and webhook errors. |
| Customers | Search by email, account, subscription or customer id. A customer's page lists their entitlements and items, with cancel, resume, change quantity, sync and refund, and grants for comps and support. Each action says what it will do before it does it. |
| SKUs | Add, edit and delete SKUs, and check their prices at each processor. |
| Events | Every webhook, all or errors only, and what Billing did with it. |
| Settings | The processors, Reconcile with a dry run, and the settings above. |

## Integrations

| Extension | How they fit |
|---|---|
| [Settings](../settings/README.md) | Billing's settings, on Billing → Settings, and a line with the webhook URL on each processor's page. Without it, Billing → Settings shows only the processors and Reconcile. |
| [KV](../kv/README.md) | Required: the settings are stored there. |
| [Contracts](../contracts/README.md) | billing/v1 is what apps call; payments/v1 is what processors provide. |
| [Superdash](../superdash/README.md) | Its tabs: Billing → Overview, Customers, SKUs, Events, Settings. |

## Example

```go
// Command example runs one PocketOne app with billing: a Billing page in the dashboard, two SKUs, and a demo
// payment processor (demo.go) whose checkout page has a Pay button, so the whole flow runs with no account anywhere.
//
//	go run ./example serve
//
// Then, as user@example.com (an app user), POST /api/_c/billing/v1/checkout {"sku": "pro", "quantity": 2},
// open the URL it returns, press Pay, and see the item and its entitlements on Billing → Customers.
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
```

## License

MIT
