---
title: Billing
description: "Sell subscriptions and one-time purchases from your PocketOne app through Stripe, Paddle or Creem: SKUs, checkout, webhooks, entitlements and a Billing page in the dashboard."
path: /docs/billing
section: Billing
---

# Billing

**Billing lets your app sell.** You list SKUs, each with a price at your payment processor and what it grants
(`instances: 1`, `seats: 5`). A user checks out, pays on the processor's page, and comes back. Billing keeps every
subscription and order in step with the processor, and your code asks one question: what does this user have?

```ts
// pb_pages/upgrade.ts: start a checkout and send the browser there
module.exports = {
  async post(ctx) {
    if (!ctx.auth) return ctx.res.redirect('/login')
    const { url } = await $billing.checkout.async(ctx.auth, { sku: 'pro' })
    return ctx.res.redirect(url)
  },
}
```

```go
// what the user has, from Go
ent, err := billing.For(app).Entitlements("users", userId)
// ent.Totals["seats"] == 5
```

## What you get

- **SKUs** in your app's database (each thing you sell, in each configuration), each mapped to a price at one or more
  processors.
- **Checkout** for signed-in users, or for visitors before they have an account (pay first).
- **Webhooks** that are checked against the processor: Billing reads each subscription or order back from the processor
  and writes what it finds, so a webhook that arrives twice or out of order changes nothing.
- **Entitlements**: the sum of what each user's active purchases grant, for gating features.
- **A Billing page in the dashboard**: SKUs, customers, every item with its actions (cancel, resume, change
  quantity, refund, sync), manual grants, and webhook errors.
- **Customer self-service** through the processor's portal (cards, invoices) and Billing's own cancel, resume, quantity
  and plan calls.

## Payment processors

Billing doesn't take payments itself. A processor extension does, and you install the ones you use:

| Processor | Merchant of record | Checkout |
|---|---|---|
| [Stripe](../../stripe/docs/index.md) | You, or Stripe with Managed Payments | Stripe Checkout |
| [Paddle](../../paddle/docs/index.md) | Paddle | Paddle.js overlay on a page Billing serves |
| [Creem](../../creem/docs/index.md) | Creem | Creem's hosted checkout |

A merchant of record sells to the buyer in its own name: it collects and files sales tax and VAT and handles disputes.
Several processors can be installed at once; one takes new checkouts and the others keep renewing what was sold
through them. See [Payment processors](processors.md).

## Not in the stock binary

Billing and its processors are community extensions. The `pocketone` binary you install doesn't include them, so an
app that sells is a small custom build: a Go `main.go` that adds them to the standard set.
[Add Billing to your app](install.md) walks through it.

## Next

1. [Add Billing to your app](install.md)
2. [SKUs and prices](skus.md)
3. [Selling: checkout](checkout.md)
4. [Gating features with entitlements](entitlements.md)
