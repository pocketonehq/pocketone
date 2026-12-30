# Billing changelog

Changes to `ext/billing`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

## 0.2.2 (2026-12-29)

### Fixed

- Two webhooks for one purchase handled at the same time could store the older state over the newer one. The purchase is now read again when its item changed meanwhile. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).
- When a cancelled purchase's paid period had run out, the change `OnItemChanged` reported left out what the owner lost. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).
- Changes to two of an owner's purchases at the same time could be reported twice in `OnItemChanged`'s totals. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).
- **Compare with the processors** only noticed a different status or quantity. It now also corrects the plan, price, renewal and end dates, customer and email. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).
- `OnGuestPurchase` never ran for a purchase whose `OnItemChanged` handler failed. It now runs even then. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).
- A refund with a negative amount was made in full. It's now refused. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).
- A quantity or plan change with an unknown `proration` charged the difference at once. It's now refused. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).

## 0.2.1 (2026-12-27)

### Added

- **Billing > Overview, Customers, SKUs and Events** and **Settings > Billing > Checkout** in [Superdash](../superdash/README.md).
- Overview lists the steps to set up billing, then what needs attention. A SKU and its prices are added in one form, **Grant a SKU** takes an email, and Events has a search and an **Errors** view.
- A [role](../roles/README.md) can let people manage anyone's subscriptions, refund payments, or give and take away purchases.

### Changed

- **Billing** in PocketBase's dashboard has the same steps, forms and search. A customer's page is at `#/billing/customers/…` instead of `#/billing/owners/…`.

## 0.2.0 (2026-12-24)

### Upgrading

- The cron job `billing_reconcile` is now `__p1_ext_billing_reconcile__`. If a script of yours runs it by name, use the new name.
- The API URL is now one setting for the whole app, **Settings → Extensions → API URL** ([API URL](../api-url/README.md)). An address saved here before is ignored: if the Application URL is a separate site, enter this app's own address there after upgrading. A script that saves `apiUrl` in Billing's settings should save it in `api-url`'s instead. A Go build that lists its extensions itself adds `apiurl.New()`; without it Billing uses the Application URL.

### Added

- `GET /api/_c/billing/v1/processors` has each processor's `setupUrl`, the dashboard page with its keys. In Go, a processor of your own sets `paymentsv1.Info.SetupURL`; without one, its webhook URL stays on Billing → Settings.

### Changed

- **Billing → Settings** lists the installed processors with their status and a link to each one's own page under **Settings → Extensions**, where its keys and webhook URL now are.

## 0.1.0 (2026-12-20)

### Upgrading

1. The first start renames `_billing_products` to `_billing_skus` (and `product` on items and checkouts to `sku`),
   checks that each processor copied its ids from `prices` into its own collection (`_stripe_skus`, ...), and drops
   `prices`. If `prices` names a processor that isn't installed, the start stops and lists those ids: install that
   processor, or clear them from `_billing_products.prices`, and start again.
2. Checkout and plan calls send `sku`: `{"sku": "pro"}`, `$billing.checkout(auth, { sku: "pro" })`. Items carry `sku`.
3. Go: `CheckoutInput.SKU`, `PlanInput.SKU`, `GrantInput.SKU`, `Item.SKU`, `billingv1.SKURef`,
   `billingv1.ErrUnknownSKU` (code `unknown_sku`). Code that read `_billing_products` reads `_billing_skus`; code that
   read `prices` asks the processor (`PriceFor`, `SKUFor`).

### Changed

- Who may call billing/v1 is the app's policy (Settings → Access), not the contract. A default row lets the owners
  collection manage their own items (checkout, portal, cancel, plan, entitlements); acting on someone else's needs
  `billing@all`. Refunds need `billing:refunds`; grant, revoke, sync, reconcile, check and processors need
  `billing:admin`. Superusers hold all of it. Give a role refunds with a row such as
  `users where role = 'billing_admin' => billing:refunds` ([Access](../scopes/README.md)).


- Products are **SKUs** (Billing → SKUs). Each processor keeps its own prices for them, where a SKU can have several:
  the one marked `sells` takes new checkouts, older ones keep mapping their renewals. Billing → SKUs checks every
  price when it opens and links to each processor's prices.

### Added

- `billingv1.OnUnmatched`: a purchase Billing can't place on its own (a price no SKU sells, or no checkout and no owner
  metadata, such as a subscription a processor's migration tool created) goes to the app, which may name its owner, SKU
  and a note; Billing then stores it and keeps it current like any other item.
- `CheckoutServer.FirstChargeAt`: a checkout from the app's Go code can charge nothing today and the full price on a
  given day without calling it a trial, such as moving a customer whose old plan renews then.
- New: a checkout started from Go can set `Server`: a free trial (`TrialDays`), metadata for the processor's
  purchase, and `AllowOffSalePurchase` for a product that's off sale, to move a customer from another processor
  without charging them twice. The wire and `$billing` never carry it.

### Fixed

- `portal`, `items`, `entitlements`, `cancel`, `resume`, `quantity` and `plan` are `signed-in`, not `anyone`: a token now needs the `billing` scope for them (`billing:read` for `items` and `entitlements`). Before, over MCP, a superuser token scoped to anything else could read or change any owner's billing.

## 0.0.1 (2026-12-03)

- New: Billing sells subscriptions and one-time purchases through any payments/v1 processor, with products,
  checkout (signed in or pay-first), webhooks that re-read the processor, entitlements, manual grants, a daily
  reconcile, and a Billing page in the dashboard.
- New: `$billing` in page code and pb_hooks (entitlements, items, checkout, portal), acting as the auth record it's
  given, and a Billing section on pocketone.dev with guides for checkout, pay first, entitlements and processors.

