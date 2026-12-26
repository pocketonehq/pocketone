---
title: Payment processors
description: "Choose between Stripe, Paddle and Creem, run several at once, and move new sales from one to another."
---

# Payment processors

Billing works the same with every processor: the same SKUs, checkout call, entitlements and dashboard. What
differs is who sells to the buyer and what each processor can do.

| | [Stripe](../../stripe/docs/index.md) | [Paddle](../../paddle/docs/index.md) | [Creem](../../creem/docs/index.md) |
|---|---|---|---|
| Merchant of record | You, or Stripe with Managed Payments | Paddle | Creem |
| Sales tax and VAT | Yours to file, or Stripe's with Managed Payments | Paddle's | Creem's |
| Checkout | Stripe Checkout page | Paddle.js overlay on a page Billing serves | Creem's checkout page |
| Refunds | Full or partial, at once | Full or partial, approved by Paddle | Full only |
| Disputes | Opened and closed | Opened and closed | Opened |
| Local webhooks | `stripe listen` | A tunnel | A tunnel |

Each is its own extension and Go module: `pocketone.dev/ext/stripe`, `pocketone.dev/ext/paddle`,
`pocketone.dev/ext/creem`. Install only the ones you use ([Add Billing to your app](install.md)).

## Several at once

Install more than one and **New checkouts go to**, on **Settings > Billing > Checkout**, picks the one that takes them. Every
installed processor keeps receiving webhooks and serving the items sold through it: renewals, cancels, refunds and the
customer portal all go to the processor that made the sale.

## Moving to another processor

1. Install the new processor alongside the old one and set its keys and webhook.
2. Add its price to each SKU: open the SKU on **Billing > SKUs** and press **Add a price**. The list checks each price.
3. On **Settings > Billing > Checkout**, switch **New checkouts go to** to the new one.

New buyers pay through the new processor. Existing subscriptions keep renewing through the old one until they end;
keep it installed until then. Your code doesn't change: entitlements add up across processors.

## Other processors

A processor is any extension that provides the [payments/v1](/docs/contracts/payments/v1) contract: checkout, read a
subscription or order, cancel, change, refund, portal, and parse a signed webhook. See
[Writing an extension](/docs/writing-an-extension) to add one.
