package billing

import (
	"context"
	"encoding/json"
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	billingv1 "pocketone.dev/ext/contracts/billing/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
)

var _ extkit.JSBinder = (*Extension)(nil)

// BindJS implements [extkit.JSBinder]: $billing in the app's page code and pb_hooks. Each call acts as the auth record
// it's given (ctx.auth in page code), with the same rights as that user calling billing/v1 over HTTP; null acts as a
// signed-out visitor. entitlements and items are local reads; checkout and portal call the payment processor, so page
// code awaits their .async forms.
func (*Extension) BindJS(app core.App, rt js.Runtime) {
	call := func(op string, collection, id, email, in string) (string, error) {
		b := For(app)
		if b == nil {
			return "", fmt.Errorf("$billing.%s: billing isn't registered", op)
		}
		a := extkit.Auth{Via: "go"}
		if id != "" {
			a.Kind, a.ID, a.Collection, a.RecordID, a.Email = "record", id, collection, id, email
		}
		x, ctx := api{b}, context.Background()
		var out any
		var err error
		switch op {
		case "entitlements":
			out, err = x.Entitlements(ctx, a, billingv1.OwnerRef{})
		case "items":
			out, err = x.Items(ctx, a, billingv1.OwnerRef{})
		case "checkout":
			var ci billingv1.CheckoutInput
			if err := json.Unmarshal([]byte(in), &ci); err != nil {
				return "", fmt.Errorf("$billing.checkout: %w", err)
			}
			out, err = x.Checkout(ctx, a, ci)
		case "portal":
			var pi billingv1.PortalInput
			if err := json.Unmarshal([]byte(in), &pi); err != nil {
				return "", fmt.Errorf("$billing.portal: %w", err)
			}
			out, err = x.Portal(ctx, a, pi)
		}
		if err != nil {
			return "", fmt.Errorf("$billing.%s: %w", op, err)
		}
		raw, err := json.Marshal(out)
		return string(raw), err
	}
	if err := rt.Set(nativeGlobal, js.Blocking{Funcs: call}); err != nil {
		panic(fmt.Errorf("billing: bind JS: %w", err))
	}
	if _, err := rt.Eval(jsPrelude, "ext/billing"); err != nil {
		panic(fmt.Errorf("billing: bind JS: %w", err))
	}
}

const nativeGlobal = "__pocketone_billing"

// jsPrelude builds $billing over the Go function, which it takes off the global scope: values cross as JSON text.
const jsPrelude = `(() => {
  const n = globalThis.__pocketone_billing;
  delete globalThis.__pocketone_billing;
  const who = (op, rec) => {
    if (rec == null) return ["", "", ""];
    if (typeof rec.collection !== "function") throw new TypeError("$billing." + op + ": pass an auth record (ctx.auth) or null");
    return [rec.collection().id, rec.id, rec.getString("email")];
  };
  const sync = (op) => (rec, input) => JSON.parse(n(op, ...who(op, rec), JSON.stringify(input ?? {})));
  const async = (op) => async (rec, input) => JSON.parse(await n.async(op, ...who(op, rec), JSON.stringify(input ?? {})));
  const both = (op) => Object.assign(sync(op), { async: async(op) });
  globalThis.$billing = Object.freeze({
    entitlements: both("entitlements"),
    items: (rec) => sync("items")(rec).items,
    checkout: both("checkout"),
    portal: (rec, input) => sync("portal")(rec, input).url,
  });
  globalThis.$billing.items.async = async (rec) => (await async("items")(rec)).items;
  globalThis.$billing.portal.async = async (rec, input) => (await async("portal")(rec, input)).url;
})()`

// TypeScript implements jsvm's Typer: $billing's declarations, added to the app's types.d.ts.
func (*Extension) TypeScript() string { return typeScript }

const typeScript = `/**
 * What an owner's active items grant, summed (billing/v1 Entitlements).
 * @go billingv1.Entitlements
 */
type BillingEntitlements = {
  /** Each entitlement's total: { instances: 3 }. A name the owner has none of is missing. */
  totals: Record<string, number>
  /** Where each total comes from: one entry per item and entitlement. */
  sources: { name: string; amount: number; item: string }[]
}

/**
 * One subscription, one-time purchase or manual grant (billing/v1 Item).
 * @go billingv1.Item
 */
type BillingItem = {
  id: string
  /** "subscription", "order" or "manual" */
  kind: string
  /** The SKU's key. */
  sku: string
  quantity: number
  /** active, trialing, past_due, cancelling, ended, paid, refunded, ... */
  status: string
  /** The processor that sold it ("stripe"); empty for a manual grant. */
  processor: string
  renewsAt?: string
  endsAt?: string
  [key: string]: any
}

/**
 * Billing (ext/billing, the billing/v1 contract): what each user bought and what it grants. Every call acts as the auth
 * record it's given (pass ctx.auth), with that user's rights; null acts as a signed-out visitor. checkout and portal
 * call the payment processor: await their .async forms in page code.
 */
declare var $billing: {
  /**
   * What the user's active items grant, summed.
   * @example
   * const { totals } = $billing.entitlements(ctx.auth)
   * if ((totals.seats ?? 0) < 1) return ctx.res.redirect("/pricing")
   * @go billingv1.Billing.Entitlements
   */
  entitlements: ((auth: core.Record) => BillingEntitlements) & { async(auth: core.Record): Promise<BillingEntitlements> }
  /**
   * The user's items, newest first.
   * @go billingv1.Billing.Items
   */
  items: ((auth: core.Record) => BillingItem[]) & { async(auth: core.Record): Promise<BillingItem[]> }
  /**
   * Starts a checkout for a SKU. Signed out (null) works only when Billing's pay-first setting is on; then email
   * prefills the processor's form, and claim is set when a new account was promised.
   * @example
   * const { url } = await $billing.checkout.async(ctx.auth, { sku: "pro", quantity: 1 })
   * return ctx.res.redirect(url)
   * @go billingv1.Billing.Checkout
   */
  checkout: ((auth: core.Record | null, input: { sku: string; quantity?: number; email?: string; discount?: string; successUrl?: string; cancelUrl?: string }) => { url: string; processor: string; claim?: string }) &
    { async(auth: core.Record | null, input: { sku: string; quantity?: number; email?: string; discount?: string; successUrl?: string; cancelUrl?: string }): Promise<{ url: string; processor: string; claim?: string }> }
  /**
   * A link to the processor's customer portal (cards, invoices) for the user's newest item, or one item. Links are
   * short-lived: make one per request.
   * @example
   * return ctx.res.redirect(await $billing.portal.async(ctx.auth, { returnUrl: "https://example.com/account" }))
   * @go billingv1.Billing.Portal
   */
  portal: ((auth: core.Record, input?: { item?: string; returnUrl?: string }) => string) & { async(auth: core.Record, input?: { item?: string; returnUrl?: string }): Promise<string> }
}
`
