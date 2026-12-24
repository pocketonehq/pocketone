---
title: Stripe
description: "Sell through Stripe with Billing: Stripe Checkout, the Customer Portal, subscription changes, refunds and signed webhooks, with Managed Payments as merchant of record."
path: /docs/billing/stripe
section: Processors
---

# Stripe

The Stripe extension connects [Billing](../../billing/docs/index.md) to Stripe. Buyers pay on Stripe Checkout,
Stripe's webhooks keep Billing's items current, and users manage cards and invoices in Stripe's Customer Portal.

With **Managed Payments** on (the default), Stripe sells as merchant of record: it collects and files sales tax and VAT
and handles disputes. Turn it off to sell under your own Stripe account.

## Install

Add it to your build next to Billing ([Add Billing to your app](../../billing/docs/install.md)):

```go
set.Add(billing.New(billing.Config{}), stripe.New(stripe.Config{}))
```

The module is `pocketone.dev/ext/stripe`.

## Keys

Open your app's dashboard at `https://<your app>/_/`, click **Settings** in the main menu, then **Stripe** under
**Extensions** in the sidebar.

| Setting | Where to find it |
|---|---|
| Secret key | Stripe's **Developers → API keys**. A test key (`sk_test_`) uses Stripe's sandbox. A restricted key (`rk_`) works when it can write Checkout Sessions, subscriptions and refunds and read prices, customers, invoices and payments. |
| Webhook signing secret | The `whsec_` secret of the webhook endpoint below. |
| Managed Payments | Stripe is merchant of record for new checkouts. Subscriptions that started without it renew as they are. |

Press **Test** to check the key, then **Save changes**.

## Webhooks

In Stripe, add a webhook endpoint (**Developers → Webhooks**) at the URL shown in Stripe's settings section:
`<your app>/api/_c/billing/v1/webhook?provider=stripe`. Send these events:

- `checkout.session.completed`, `checkout.session.async_payment_succeeded`
- `customer.subscription.created`, `customer.subscription.updated`, `customer.subscription.deleted`,
  `customer.subscription.paused`, `customer.subscription.resumed`
- `invoice.paid`, `invoice.payment_failed`
- `charge.refunded`, `charge.dispute.created`, `charge.dispute.closed`

Paste the endpoint's signing secret into the settings.

## Try it on your machine

The [Stripe CLI](https://docs.stripe.com/stripe-cli) forwards a sandbox's webhooks to your local app:

```sh
stripe login
stripe listen --forward-to 'localhost:8090/api/_c/billing/v1/webhook?provider=stripe' \
  --events checkout.session.completed,checkout.session.async_payment_succeeded,customer.subscription.created,customer.subscription.updated,customer.subscription.deleted,customer.subscription.paused,customer.subscription.resumed,invoice.paid,invoice.payment_failed,charge.refunded,charge.dispute.created,charge.dispute.closed
```

It prints a `whsec_` signing secret to paste into the settings (`stripe listen --print-secret` shows it again). Use a
test key, start a checkout, and pay with card `4242 4242 4242 4242`, any future date and any CVC.

## Prices

In Stripe, make a product with a price: recurring for a subscription SKU, one-time for an order. On **Billing →
SKUs**, open **Stripe prices** (the `_stripe_skus` collection) and add a row: the SKU and the price id (`price_...`),
with `sells` on. Billing → SKUs checks it. To change a SKU's price, add the new price id with `sells` on: existing
subscriptions keep renewing at the old one.

## What Billing's calls do at Stripe

| Billing | Stripe |
|---|---|
| `checkout` | A Checkout Session for the SKU's price and quantity. A returning buyer's Stripe customer is reused. |
| `portal` | A Customer Portal session. Set up the portal once under **Settings → Billing → Customer portal** in Stripe. |
| `cancel`, `resume` | Cancels at the period end or now; clears a scheduled cancel. |
| `quantity`, `plan` | Updates the subscription's item, prorated as asked. |
| `refund` | Refunds a one-time purchase, or a subscription's latest paid invoice, in full or in part. |

A one-time purchase is its PaymentIntent (`pi_...`). A subscription in Stripe's `incomplete` or `unpaid` state grants
nothing until it's paid.

The extension's reference is on [its extension page](../README.md).
