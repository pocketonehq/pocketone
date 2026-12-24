// Package billingv1 is the billing/v1 contract: selling subscriptions and one-time purchases from an app, whatever
// processor takes the money. The provider (ext/billing) keeps who bought what (items), turns processors' webhooks into
// item changes, sums what each owner's items grant (entitlements), and raises [OnItemChanged] so the app reacts.
// Processors are payments/v1 providers (ext/stripe, ext/paddle, ext/creem).
//
// SKUs and items are records in the provider's collections (edited with PocketBase's records API, or the Billing
// page in the dashboard); this contract runs the actions around them.
//
// A wire contract at /api/_c/billing/v1. Checkout and pay are public; the webhook is public and checked by its
// processor's signature. The rest need a billing scope: an owner's own items with "billing", anyone's with
// "billing@all"; refunds "billing:refunds", the admin operations "billing:admin". The app's policy (access/v1) says
// who holds them.
package billingv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"
	"encoding/json"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"pocketone.dev/ext/extkit"
)

// Billing sells an app's SKUs and keeps track of who bought what. A SKU is one thing sold in one configuration
// ("hosting.slot.recurring.month"): a key in `_billing_skus`, with what one unit grants. Each processor maps it to its
// own price (payments/v1 SetSKU).
//
//contract:id billing/v1
//contract:js hooks
//contract:title Billing
//contract:allows See purchases and manage subscriptions: cancel, resume, open the payment processor's customer portal, and change the plan or quantity, which can change what the customer pays
//contract:allows:read See subscriptions and purchases, and what they include
//contract:title:refunds Refunds
//contract:allows:refunds Refund purchases
//contract:title:admin Billing administration
//contract:allows:admin Give and end items by hand, and update purchases from the payment processor
//contract:allows:admin:read List the payment processors and check their prices
type Billing interface {
	// Checkout starts a purchase of a SKU. Signed in, it's for the caller; signed out, it's pay-first when the
	// app allows it: the purchase goes to the owner with the checkout email (or the one OnOwnerNeeded makes), and Claim
	// lets the browser claim it.
	//
	//op: POST checkout public proof=none
	Checkout(ctx context.Context, a extkit.Auth, in CheckoutInput) (CheckoutResult, error)

	// Pay serves the checkout page for processors whose checkout must run on a page of the app's.
	//
	//op: GET pay public proof=none
	Pay(ctx context.Context, a extkit.Auth, in PayInput) (extkit.RawOut, error)

	// Portal links an owner to their processor's customer portal (cards, invoices), for one item or their latest.
	//
	//op: POST portal owned=item
	Portal(ctx context.Context, a extkit.Auth, in PortalInput) (Link, error)

	// Items lists an owner's items: the caller's own, or anyone's with a grant reaching every owner (billing@all).
	//
	//op: GET items owner=owner
	Items(ctx context.Context, a extkit.Auth, in OwnerRef) (ItemList, error)

	// Entitlements sums what an owner's active items grant (instances = 5), with the items each unit comes from.
	//
	//op: GET entitlements owner=owner
	Entitlements(ctx context.Context, a extkit.Auth, in OwnerRef) (Entitlements, error)

	// Cancel cancels a subscription now or at the end of its paid period.
	//
	//op: POST cancel owned=item
	Cancel(ctx context.Context, a extkit.Auth, in CancelInput) (Item, error)

	// Resume undoes a cancel scheduled for the end of the period.
	//
	//op: POST resume owned=item
	Resume(ctx context.Context, a extkit.Auth, in ItemRef) (Item, error)

	// Quantity changes how many units a subscription bills for.
	//
	//op: POST quantity owned=item
	Quantity(ctx context.Context, a extkit.Auth, in QuantityInput) (Item, error)

	// Plan moves a subscription to another SKU.
	//
	//op: POST plan owned=item
	Plan(ctx context.Context, a extkit.Auth, in PlanInput) (Item, error)

	// Webhook takes a processor's webhook call (?provider=stripe). Point each processor's webhook here.
	//
	//op: POST webhook public proof=signature
	Webhook(ctx context.Context, a extkit.Auth, in extkit.RawIn) (Ack, error)

	// Refund asks the item's processor to refund it (in full, or Amount). The item changes when the refund arrives.
	//
	//op: POST refund perm=refunds
	Refund(ctx context.Context, a extkit.Auth, in RefundInput) (RefundResult, error)

	// Grant gives an owner a manual item: units of a SKU with no processor (comps, migrations, support).
	//
	//op: POST grant perm=admin
	Grant(ctx context.Context, a extkit.Auth, in GrantInput) (Item, error)

	// Revoke ends a manual item.
	//
	//op: POST revoke perm=admin
	Revoke(ctx context.Context, a extkit.Auth, in ItemRef) (Item, error)

	// Sync re-reads one item from its processor and writes what it finds.
	//
	//op: POST sync perm=admin
	Sync(ctx context.Context, a extkit.Auth, in ItemRef) (Item, error)

	// Reconcile re-reads every item that hasn't ended from its processor; DryRun reports what would change.
	//
	//op: POST reconcile perm=admin
	Reconcile(ctx context.Context, a extkit.Auth, in ReconcileInput) (ReconcileResult, error)

	// Check looks up the prices that sell a SKU at each installed processor, so an admin can check the ids.
	//
	//op: POST check perm=admin read
	Check(ctx context.Context, a extkit.Auth, in SKURef) (CheckResult, error)

	// Processors lists the installed payment processors: which takes checkouts, whether each is set up, and the
	// webhook URL to give it.
	//
	//op: GET processors perm=admin
	Processors(ctx context.Context, a extkit.Auth) (ProcessorList, error)

	// OwnerOf reports who owns an item (field "item"), for the access check of its owned ops.
	OwnerOf(ctx context.Context, field, id string) (extkit.Principal, error)
}

// Item kinds.
const (
	KindSubscription = "subscription"
	KindOrder        = "order"
	KindManual       = "manual"
)

// CheckoutInput starts a purchase.
type CheckoutInput struct {
	SKU        string `json:"sku"`                  // a SKU key (`_billing_skus`)
	Quantity   int    `json:"quantity,omitempty"`   // 0 means 1
	Email      string `json:"email,omitempty"`      // signed out: prefill
	Discount   string `json:"discount,omitempty"`   // a discount or promotion code
	SuccessURL string `json:"successUrl,omitempty"` // default: billing's setting
	CancelURL  string `json:"cancelUrl,omitempty"`  // default: billing's setting

	// Server is what only the app's own Go code may set (it's trusted to decide trials and off-sale SKUs); a
	// checkout over the wire or from $billing never carries it.
	Server CheckoutServer `json:"-"`
}

// CheckoutServer is a checkout's server-only options, such as moving a customer from another processor without
// charging them twice.
type CheckoutServer struct {
	TrialDays            int               // a free trial: the first charge comes this many days after checkout; 0: charged at checkout
	FirstChargeAt        time.Time         // nothing charged at checkout, the full price on this day, not shown as a trial (moving a customer: their old plan's renewal); zero: unset
	Metadata             map[string]string // copied onto the purchase at the processor (Stripe: the subscription's metadata); billing's own keys win
	AllowOffSalePurchase bool              // the SKU may be bought while off sale (active false), such as a retired plan a customer keeps
}

// CheckoutResult is where to send the buyer.
type CheckoutResult struct {
	URL       string `json:"url"`
	Processor string `json:"processor"`
	Claim     string `json:"claim,omitempty"` // signed out: keep it in the browser to claim the purchase
}

// PayInput names a checkout whose page to serve.
type PayInput struct {
	Checkout string `json:"checkout"`
}

// PortalInput picks the item whose customer portal to open ("" = the owner's latest).
type PortalInput struct {
	Item      string `json:"item,omitempty"`
	ReturnURL string `json:"returnUrl,omitempty"`
}

// Link is a URL.
type Link struct {
	URL string `json:"url"`
}

// OwnerRef names an owner (an auth record); empty means the caller.
type OwnerRef struct {
	Collection string `json:"collection,omitempty"`
	Owner      string `json:"owner,omitempty"`
}

// ItemRef names an item (its record id).
type ItemRef struct {
	Item string `json:"item"`
}

// Item is one subscription, order or manual grant.
type Item struct {
	ID              string     `json:"id"`
	OwnerCollection string     `json:"ownerCollection"`
	Owner           string     `json:"owner"`
	Processor       string     `json:"processor"` // payments/v1 key; "" for manual
	Kind            string     `json:"kind"`      // KindSubscription, KindOrder, KindManual
	ExternalID      string     `json:"externalId"`
	Customer        string     `json:"customer,omitempty"` // the processor's customer id
	SKU             string     `json:"sku"`
	Quantity        int        `json:"quantity"`
	Status          string     `json:"status"` // payments/v1's statuses; manual: active or ended
	Active          bool       `json:"active"` // counts toward entitlements now
	RenewsAt        *time.Time `json:"renewsAt,omitempty"`
	EndsAt          *time.Time `json:"endsAt,omitempty"`
	Note            string     `json:"note,omitempty"`
	Created         time.Time  `json:"created"`
	Updated         time.Time  `json:"updated"`
}

// ItemList is an owner's items, newest first.
type ItemList struct {
	Items []Item `json:"items"`
}

// Entitlements is what an owner's active items grant.
type Entitlements struct {
	Totals  map[string]int    `json:"totals"`  // instances: 5
	Sources []EntitlementPart `json:"sources"` // where each total comes from
}

// EntitlementPart is one item's share of one entitlement.
type EntitlementPart struct {
	Name   string `json:"name"`
	Amount int    `json:"amount"`
	Item   string `json:"item"`
}

// CancelInput cancels a subscription.
type CancelInput struct {
	Item        string `json:"item"`
	AtPeriodEnd bool   `json:"atPeriodEnd"`
}

// QuantityInput changes a subscription's quantity.
type QuantityInput struct {
	Item      string `json:"item"`
	Quantity  int    `json:"quantity"`
	Proration string `json:"proration,omitempty"` // payments/v1's; default: billing's setting
}

// PlanInput moves a subscription to another SKU.
type PlanInput struct {
	Item      string `json:"item"`
	SKU       string `json:"sku"`
	Proration string `json:"proration,omitempty"`
}

// Ack is a webhook receipt.
type Ack struct {
	Applied int `json:"applied"` // items written
}

// RefundInput refunds an item.
type RefundInput struct {
	Item     string `json:"item"`
	Amount   int64  `json:"amount,omitempty"` // minor units; 0 = in full
	Currency string `json:"currency,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// RefundResult is the refund's state at the processor.
type RefundResult struct {
	ID     string `json:"id"`
	Status string `json:"status"` // pending (the processor approves it later) or done
}

// GrantInput gives an owner a manual item.
type GrantInput struct {
	OwnerCollection string     `json:"ownerCollection,omitempty"`
	Owner           string     `json:"owner"`
	SKU             string     `json:"sku"`
	Quantity        int        `json:"quantity"`
	EndsAt          *time.Time `json:"endsAt,omitempty"`
	Note            string     `json:"note,omitempty"`
}

// ReconcileInput runs a reconcile.
type ReconcileInput struct {
	DryRun bool `json:"dryRun"`
}

// ReconcileResult is what a reconcile found.
type ReconcileResult struct {
	Checked int            `json:"checked"`
	Changed []ItemChange   `json:"changed"`
	Errors  []ReconcileErr `json:"errors,omitempty"`
}

// ItemChange is one item a reconcile changed (or would).
type ItemChange struct {
	Item   string `json:"item"`
	Before string `json:"before"` // status quantity
	After  string `json:"after"`
}

// ReconcileErr is an item a reconcile couldn't read.
type ReconcileErr struct {
	Item  string `json:"item"`
	Error string `json:"error"`
}

// SKURef names a SKU key.
type SKURef struct {
	SKU string `json:"sku"`
}

// CheckResult is every price that sells a SKU, at each installed processor.
type CheckResult struct {
	Prices []PriceCheck `json:"prices"`
}

// PriceCheck is one processor's answer.
type PriceCheck struct {
	Processor string `json:"processor"`
	Price     string `json:"price"`
	Sells     bool   `json:"sells"` // new checkouts through this processor use it
	OK        bool   `json:"ok"`
	Name      string `json:"name,omitempty"`
	Recurring bool   `json:"recurring"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency,omitempty"`
	Message   string `json:"message,omitempty"`
}

// ProcessorList is the installed payment processors.
type ProcessorList struct {
	Checkout   string          `json:"checkout"` // the one that takes new checkouts
	Processors []ProcessorInfo `json:"processors"`
}

// ProcessorInfo is one installed processor.
type ProcessorInfo struct {
	Name             string `json:"name"`
	Title            string `json:"title"`
	MerchantOfRecord bool   `json:"merchantOfRecord"`
	Sandbox          bool   `json:"sandbox"`
	Configured       bool   `json:"configured"`
	WebhookURL       string `json:"webhookUrl"`
	SetupURL         string `json:"setupUrl,omitempty"`      // the dashboard page where its keys are set
	SKUCollection    string `json:"skuCollection,omitempty"` // where its prices for each SKU are edited ("_stripe_skus")
}

// ErrNotOwner: the caller acted on another owner's item or items without a grant reaching every owner (billing@all).
// The access check returns it.
var ErrNotOwner = extkit.ErrNotOwner

// ErrSignIn: signed-out checkout is off on this app.
var ErrSignIn = &extkit.Error{Code: "sign_in", Message: "sign in to buy", Status: 401}

// ErrUnknownSKU: no SKU with that key, or not sold through the checkout processor.
var ErrUnknownSKU = &extkit.Error{Code: "unknown_sku", Message: "no such SKU for sale", Status: 404}

// ItemEvent is raised after an item is written: a webhook, an action, a grant, a reconcile.
type ItemEvent struct {
	hook.Event
	App                core.App
	Before             *Item          // nil for a new item
	After              Item           //
	EntitlementsBefore map[string]int // the owner's totals before and after
	EntitlementsAfter  map[string]int //
	Source             string         // webhook, action, grant, reconcile
	EventKind          string         // payments/v1 event kind, for a webhook
}

// OwnerEvent is raised inside the purchase's transaction when a signed-out purchase's email matches no owner. The app
// decides what a new buyer's account is: a handler that makes one creates it with App (the transaction, so it commits
// with the purchase) and sets Owner to its id. With no Owner the purchase waits for an owner with that email. An error
// fails the webhook, so the processor sends it again.
type OwnerEvent struct {
	hook.Event
	App        core.App         // the purchase's transaction
	Collection *core.Collection // the owner collection (Settings' ownerCollection)
	Email      string           // the checkout email
	Checkout   string           // the checkout's id
	Owner      string           // set by the handler: the new owner's id
}

// UnmatchedEvent is raised inside the purchase's transaction when a processor reports a purchase Billing has no item
// for and can't place on its own: its price is sold by no SKU, or nothing ties it to an owner (no checkout, no owner
// metadata). A purchase made outside Billing, such as a subscription a processor's migration tool created, comes this
// way. A handler that recognizes it sets Owner (with OwnerCollection) and, for an unknown price, SKU; the purchase is
// then stored as an item like any other, and later events for it update that item. Left unset, the purchase is
// skipped as before. An error fails the webhook, so the processor sends it again.
type UnmatchedEvent struct {
	hook.Event
	App             core.App          // the purchase's transaction
	Processor       string            // payments/v1 processor name
	Kind            string            // KindSubscription or KindOrder
	ID              string            // the processor's id for the purchase
	Customer        string            // the processor's customer id
	Email           string            // the customer's email, when the processor reports one
	Price           string            // the processor's price id
	Quantity        int               //
	Metadata        map[string]string // the processor's metadata on the purchase
	Raw             json.RawMessage   // the processor's object as read
	SKU             string            // the SKU the price sells, when one does; a handler may set it
	OwnerCollection string            // set by the handler with Owner: the owner's collection, by name or id
	Owner           string            // set by the handler: the owner's id
	Note            string            // set by the handler: stored as the new item's note (where it came from)
}

// GuestEvent is raised when a signed-out purchase found or created its owner, so the app can send its claim email.
type GuestEvent struct {
	hook.Event
	App      core.App
	Item     Item
	Checkout string // the checkout's id (its record in the provider's checkouts), whose claim the browser holds
	Email    string // the checkout email
	Created  bool   // the owner was created for this purchase (by an OnOwnerNeeded handler)
}

const (
	itemHookKey      = "billing/v1.items"
	guestHookKey     = "billing/v1.guests"
	ownerHookKey     = "billing/v1.owners"
	unmatchedHookKey = "billing/v1.unmatched"
)

// OnUnmatched is the hook a purchase Billing can't place goes through: the app's chance to name its owner and SKU
// (UnmatchedEvent).
func OnUnmatched(app core.App) *hook.Hook[*UnmatchedEvent] {
	return app.Store().GetOrSet(unmatchedHookKey, func() any { return &hook.Hook[*UnmatchedEvent]{} }).(*hook.Hook[*UnmatchedEvent])
}

// OnItemChanged is the hook every item change goes through, after it's saved.
func OnItemChanged(app core.App) *hook.Hook[*ItemEvent] {
	return app.Store().GetOrSet(itemHookKey, func() any { return &hook.Hook[*ItemEvent]{} }).(*hook.Hook[*ItemEvent])
}

// OnOwnerNeeded is the hook a signed-out purchase goes through when no owner has its email: the app's chance to make
// one (OwnerEvent).
func OnOwnerNeeded(app core.App) *hook.Hook[*OwnerEvent] {
	return app.Store().GetOrSet(ownerHookKey, func() any { return &hook.Hook[*OwnerEvent]{} }).(*hook.Hook[*OwnerEvent])
}

// OnGuestPurchase is the hook a signed-out purchase goes through once its owner is known.
func OnGuestPurchase(app core.App) *hook.Hook[*GuestEvent] {
	return app.Store().GetOrSet(guestHookKey, func() any { return &hook.Hook[*GuestEvent]{} }).(*hook.Hook[*GuestEvent])
}
