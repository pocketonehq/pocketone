// Package paymentsv1 is the payments/v1 contract: what a payment processor (Stripe, Paddle, Creem, ...) does for an
// app, behind one interface. A provider talks to its processor's API and translates. The one thing it keeps is which
// of its processor's prices sells which SKU (billing's `_billing_skus` key), in a table of its own, since those ids
// are its processor's; it knows no users. billing/v1 (ext/billing) keeps the rest: who bought what, entitlements,
// events.
//
// Keyed by processor name ("stripe", "paddle", "creem"): every installed processor provides it, so items bought
// through one keep working while new checkouts go to another. billing/v1's settings pick the one that takes checkouts.
package paymentsv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"
	"encoding/json"
	"time"

	"pocketone.dev/ext/extkit"
)

// Processor is one payment processor.
//
//contract:id payments/v1
//contract:cardinality keyed
//contract:key Name
type Processor interface {
	// Name is the processor's key ("stripe"), stored on every item it sold and used in its webhook URL.
	Name() string

	// Info describes the processor as configured: its title, whether it is the merchant of record, sandbox or live.
	Info(ctx context.Context) (Info, error)

	// PriceFor is the price new checkouts of a SKU use: the one marked Sells. ErrNotSold when there's none.
	PriceFor(ctx context.Context, in SKURef) (PriceRef, error)

	// SKUFor is the SKU a price sells, whether new checkouts use it or not, so renewals of an older price still map
	// back. ErrNotSold when the price sells none.
	SKUFor(ctx context.Context, in PriceRef) (SKURef, error)

	// SKUs lists every price the processor has mapped to a SKU, and where an admin edits them.
	SKUs(ctx context.Context) (SKUList, error)

	// SetSKU maps a price to a SKU, adding it or changing the one with that price. With Sells, new checkouts of the
	// SKU use this price and no other.
	SetSKU(ctx context.Context, in SKUPrice) (SKUPrice, error)

	// Checkout starts a hosted checkout for one price and a quantity. It returns a URL, or a Page (HTML) for
	// processors whose checkout must run on a page of the app's (Paddle); billing serves that page.
	Checkout(ctx context.Context, in CheckoutInput) (Checkout, error)

	// Portal returns a link to the processor's own customer portal (cards, invoices, receipts). Links are short-lived:
	// make one per request, never store it.
	Portal(ctx context.Context, in PortalInput) (Link, error)

	// Subscription re-reads a subscription's current state from the processor.
	Subscription(ctx context.Context, in Ref) (Subscription, error)

	// Order re-reads a one-time purchase's current state from the processor.
	Order(ctx context.Context, in Ref) (Order, error)

	// Cancel ends a subscription now, or at the end of the period it's paid for.
	Cancel(ctx context.Context, in CancelInput) (Subscription, error)

	// Resume undoes a cancel scheduled for the end of the period. An ended subscription can't be resumed.
	Resume(ctx context.Context, in Ref) (Subscription, error)

	// SetQuantity changes how many units a subscription bills for.
	SetQuantity(ctx context.Context, in QuantityInput) (Subscription, error)

	// ChangePlan moves a subscription to another price.
	ChangePlan(ctx context.Context, in PlanInput) (Subscription, error)

	// Refund asks the processor to refund a payment. Merchant-of-record processors may approve it later (Pending);
	// the item changes when the refund's event arrives.
	Refund(ctx context.Context, in RefundInput) (Refund, error)

	// ParseWebhook verifies a webhook call's signature and turns it into normalized events. An event billing doesn't
	// need comes back as none (acknowledged, not retried). A bad signature is ErrBadSignature.
	ParseWebhook(ctx context.Context, in extkit.RawIn) (Events, error)

	// Price looks up a price at the processor, so an admin can check the ids they typed.
	Price(ctx context.Context, in PriceRef) (Price, error)

	// DashboardURL links to a subscription, order or customer in the processor's own dashboard ("" when it has none).
	DashboardURL(ctx context.Context, in Ref) (Link, error)
}

// Kinds of things a processor sells or knows.
const (
	KindSubscription = "subscription"
	KindOrder        = "order"
	KindCustomer     = "customer"
)

// Subscription statuses, normalized.
const (
	Trialing   = "trialing"
	Active     = "active"
	PastDue    = "past_due"   // a payment failed; the processor is retrying
	Unpaid     = "unpaid"     // the processor gave up retrying; not active
	Paused     = "paused"     // paused at the processor; not active
	Cancelling = "cancelling" // active until EndsAt, then ends
	Ended      = "ended"
)

// Order statuses, normalized.
const (
	Paid              = "paid"
	PartiallyRefunded = "partially_refunded"
	Refunded          = "refunded"
	Disputed          = "disputed"
)

// Event kinds, normalized. Every event names what it's about; billing re-reads that and writes what it finds, so the
// order events arrive in, and repeats, don't matter.
const (
	CheckoutCompleted   = "checkout.completed"
	SubscriptionChanged = "subscription.changed"
	PaymentSucceeded    = "payment.succeeded"
	PaymentFailed       = "payment.failed"
	OrderRefunded       = "order.refunded"
	DisputeOpened       = "dispute.opened"
	DisputeClosed       = "dispute.closed"
)

// Proration says how a quantity or plan change is billed.
const (
	ProrateNow        = "now"         // charge or credit the difference now
	ProrateNextPeriod = "next_period" // the difference on the next invoice
	ProrateNone       = "none"        // no proration: the new amount from the next period
)

// Refund states.
const (
	RefundPending = "pending" // the processor has to approve it
	RefundDone    = "done"
)

// Info describes a configured processor.
type Info struct {
	Name             string `json:"name"`
	Title            string `json:"title"`            // "Stripe"
	MerchantOfRecord bool   `json:"merchantOfRecord"` // the processor sells, collects tax and handles disputes
	Sandbox          bool   `json:"sandbox"`          // test mode, test keys
	Configured       bool   `json:"configured"`       // has the keys it needs

	// SetupURL is the dashboard page where its keys are set ("#/settings/extensions/stripe"). Billing links to it, and
	// shows the webhook URL there. Empty when it has none.
	SetupURL string `json:"setupUrl,omitempty"`
}

// CheckoutInput starts a checkout.
type CheckoutInput struct {
	Price      string            `json:"price"`               // the processor's price (Stripe price, Paddle pri_, Creem product, LS variant)
	Quantity   int               `json:"quantity"`            // 0 means 1
	Reference  string            `json:"reference"`           // billing's checkout id; comes back on its events
	Email      string            `json:"email,omitempty"`     // prefill
	Customer   string            `json:"customer,omitempty"`  // the processor's customer id, when known
	Metadata   map[string]string `json:"metadata,omitempty"`  // copied onto the purchase where the processor allows
	SuccessURL string            `json:"successUrl"`          //
	CancelURL  string            `json:"cancelUrl,omitempty"` //
	TrialDays  int               `json:"trialDays,omitempty"` // a free trial, shown as one ("Try ..." on Stripe)
	// FirstChargeAt, when set, charges nothing at checkout and the full price on that day, without calling it a trial
	// (Stripe: the billing cycle anchor, no proration). Processors that can't anchor treat it as a trial until then.
	FirstChargeAt time.Time `json:"firstChargeAt,omitzero"`
	Discount      string    `json:"discount,omitempty"` // a discount or promotion code
	Recurring     bool      `json:"recurring"`          // what billing thinks the price is; providers may check
}

// Checkout is where the buyer goes: URL, or Page to serve when the processor's checkout needs a page of the app's.
type Checkout struct {
	ID   string `json:"id"` // the processor's checkout/session/transaction id
	URL  string `json:"url,omitempty"`
	Page string `json:"page,omitempty"` // HTML
}

// PortalInput asks for a customer portal link.
type PortalInput struct {
	Customer      string   `json:"customer"`                // the processor's customer id
	Subscriptions []string `json:"subscriptions,omitempty"` // focus these, where the processor allows
	ReturnURL     string   `json:"returnUrl,omitempty"`
}

// Link is a URL.
type Link struct {
	URL string `json:"url"`
}

// Ref names a subscription, order or customer at the processor.
type Ref struct {
	Kind string `json:"kind"` // KindSubscription, KindOrder, KindCustomer
	ID   string `json:"id"`
}

// Subscription is a subscription's state at the processor.
type Subscription struct {
	ID        string            `json:"id"`
	Customer  string            `json:"customer"`
	Email     string            `json:"email,omitempty"`
	Price     string            `json:"price"`
	Quantity  int               `json:"quantity"`
	Status    string            `json:"status"` // Trialing ... Ended
	RenewsAt  *time.Time        `json:"renewsAt,omitempty"`
	EndsAt    *time.Time        `json:"endsAt,omitempty"` // when Cancelling or Ended
	CreatedAt time.Time         `json:"createdAt"`
	Reference string            `json:"reference,omitempty"` // the checkout's Reference, when the processor kept it
	Metadata  map[string]string `json:"metadata,omitempty"`
	Raw       json.RawMessage   `json:"raw,omitempty"` // the processor's own object, kept for support
}

// Order is a one-time purchase's state at the processor.
type Order struct {
	ID        string            `json:"id"`
	Customer  string            `json:"customer"`
	Email     string            `json:"email,omitempty"`
	Price     string            `json:"price"`
	Quantity  int               `json:"quantity"`
	Status    string            `json:"status"` // Paid ... Disputed
	Amount    Money             `json:"amount"`
	CreatedAt time.Time         `json:"createdAt"`
	Reference string            `json:"reference,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Raw       json.RawMessage   `json:"raw,omitempty"`
}

// Money is an amount in minor units (cents) and an ISO 4217 currency, as the processor reports it.
type Money struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// CancelInput cancels a subscription.
type CancelInput struct {
	ID          string `json:"id"`
	AtPeriodEnd bool   `json:"atPeriodEnd"`
}

// QuantityInput changes a subscription's quantity.
type QuantityInput struct {
	ID        string `json:"id"`
	Quantity  int    `json:"quantity"`
	Proration string `json:"proration"` // ProrateNow, ProrateNextPeriod, ProrateNone
}

// PlanInput moves a subscription to another price.
type PlanInput struct {
	ID        string `json:"id"`
	Price     string `json:"price"`
	Proration string `json:"proration"`
}

// RefundInput refunds an order, or a subscription's latest payment.
type RefundInput struct {
	Ref    Ref    `json:"ref"`
	Amount *Money `json:"amount,omitempty"` // nil: in full (some processors only refund in full)
	Reason string `json:"reason,omitempty"`
}

// Refund is a refund's state.
type Refund struct {
	ID     string `json:"id"`
	Status string `json:"status"` // RefundPending or RefundDone
}

// Events are what one webhook call reported.
type Events struct {
	Events []Event `json:"events"`
}

// Event is one normalized webhook event.
type Event struct {
	ID        string    `json:"id"`   // the processor's event id, for the log (not unique: a manual resend may get a new one)
	Kind      string    `json:"kind"` // CheckoutCompleted ...
	About     Ref       `json:"about"`
	Customer  string    `json:"customer,omitempty"`
	Email     string    `json:"email,omitempty"`
	Reference string    `json:"reference,omitempty"`
	At        time.Time `json:"at"`
	Type      string    `json:"type"` // the processor's own event type, for the log
}

// PriceRef names a price at the processor.
type PriceRef struct {
	Price string `json:"price"`
}

// Price is a price at the processor.
type Price struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Recurring bool   `json:"recurring"`
	Interval  string `json:"interval,omitempty"` // month, year
	Amount    Money  `json:"amount"`
	Active    bool   `json:"active"`
}

// SKURef names a SKU: a key in billing's `_billing_skus` ("hosting.slot.recurring.month").
type SKURef struct {
	SKU string `json:"sku"`
}

// SKUPrice is one price at the processor that sells a SKU.
type SKUPrice struct {
	SKU   string `json:"sku"`
	Price string `json:"price"` // the processor's id a checkout takes (Stripe price_, Paddle pri_, Creem prod_)
	Sells bool   `json:"sells"` // new checkouts of the SKU use this price (at most one per SKU)
}

// SKUList is every price a processor maps to a SKU.
type SKUList struct {
	Items      []SKUPrice `json:"items"`
	Collection string     `json:"collection,omitempty"` // the collection an admin edits them in ("" when none)
}

// ErrNotSold: the processor has no price for that SKU, or the price sells no SKU.
var ErrNotSold = &extkit.Error{Code: "not_sold", Message: "this payment processor doesn't sell that", Status: 404}

// ErrBadSignature: a webhook call's signature is missing or wrong.
var ErrBadSignature = &extkit.Error{Code: "bad_signature", Message: "missing or wrong webhook signature", Status: 401}

// ErrUnsupported: the processor can't do this (Creem refunds only in full; LS has no proration choice).
var ErrUnsupported = &extkit.Error{Code: "unsupported", Message: "this payment processor can't do that", Status: 501}

// ErrNotConfigured: the processor's keys aren't set.
var ErrNotConfigured = &extkit.Error{Code: "not_configured", Message: "this payment processor isn't set up", Status: 503}
