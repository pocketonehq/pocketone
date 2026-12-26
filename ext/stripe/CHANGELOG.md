# Stripe changelog

Changes to `ext/stripe`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- **Settings > Billing > Stripe** in [Superdash](../superdash/README.md): the keys and the webhook as numbered steps, with its address and events to copy, and **Test the key**. It replaces what the extension showed in PocketBase's dashboard.

## 0.0.3 (2026-12-24)

### Added

- A saved key can be removed, not just replaced.

### Changed

- Stripe's settings have their own page, **Settings → Extensions → Stripe**, with the webhook URL to copy. They were on Billing → Settings, which links there.

## 0.0.2 (2026-12-20)

### Added

- A checkout with a first charge date sets the subscription's billing cycle anchor without proration: Stripe's page
  shows nothing due today and no "Try ...", and the full price is charged on that day.
- The price id (`price_...`) for each of Billing's SKUs lives in `_stripe_skus` (`sku`, `price_id`, `sells`),
  linked from Billing → SKUs. A SKU can have several; the one marked `sells` takes new checkouts. The first start
  creates it and copies the ids from Billing's old `_billing_products.prices`.

## 0.0.1 (2026-12-03)

- New: Stripe is a payments/v1 processor for Billing: Checkout Sessions with Managed Payments on by default, the
  Customer Portal, subscription changes, refunds and signed webhooks.

