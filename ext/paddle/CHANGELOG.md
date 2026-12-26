# Paddle changelog

Changes to `ext/paddle`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- **Settings > Billing > Paddle** in [Superdash](../superdash/README.md): the keys and the webhook as numbered steps, with its address and events to copy, and **Test the key**. It replaces what the extension showed in PocketBase's dashboard.

## 0.0.3 (2026-12-24)

### Added

- A saved key can be removed, not just replaced.

### Changed

- Paddle's settings have their own page, **Settings → Extensions → Paddle**, with the webhook URL to copy. They were on Billing → Settings, which links there.

## 0.0.2 (2026-12-20)

### Added

- The price id (`pri_...`) for each of Billing's SKUs lives in `_paddle_skus` (`sku`, `price_id`, `sells`),
  linked from Billing → SKUs. A SKU can have several; the one marked `sells` takes new checkouts. The first start
  creates it and copies the ids from Billing's old `_billing_products.prices`.

## 0.0.1 (2026-12-03)

- New: Paddle is a payments/v1 processor for Billing: Paddle.js checkout on a page Billing serves, the customer
  portal, subscription changes, refunds and signed webhooks, with Paddle as merchant of record.

