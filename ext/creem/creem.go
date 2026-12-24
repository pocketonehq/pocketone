package creem

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	"pocketone.dev/ext/extkit"
)

// Creem is payments/v1 for Creem: hosted checkouts, the customer portal, subscriptions and one-time payments, with
// Creem as merchant of record. It keeps no state; billing/v1 does.
type Creem struct {
	paymentsv1.SKUTable        // which Creem price sells which SKU, in _creem_skus
	base                string // replaces the API address picked from the key (tests)
	http                *http.Client
	settings            func() (Settings, error)
}

var _ paymentsv1.Processor = (*Creem)(nil)

// baseFor is the API address for a key: test mode for creem_test_ keys.
func (c *Creem) baseFor(key string) string {
	if c.base != "" {
		return c.base
	}
	if testKey(key) {
		return TestAPIBase
	}
	return LiveAPIBase
}

// Name implements paymentsv1.Processor.
func (*Creem) Name() string { return Name }

// Info implements paymentsv1.Processor. Creem is always the merchant of record.
func (c *Creem) Info(context.Context) (paymentsv1.Info, error) {
	set, err := c.settings()
	if err != nil {
		return paymentsv1.Info{}, err
	}
	return paymentsv1.Info{Name: Name, Title: "Creem", SetupURL: "#/settings/extensions/" + Name, MerchantOfRecord: true, Sandbox: testKey(set.APIKey),
		Configured: set.APIKey != "" && set.WebhookSecret != ""}, nil
}

// Checkout implements paymentsv1.Processor: a hosted checkout for one product. A Creem product is the price billing
// stores. Creem has no cancel URL; the buyer leaves its page with the browser's back button.
func (c *Creem) Checkout(ctx context.Context, in paymentsv1.CheckoutInput) (paymentsv1.Checkout, error) {
	meta := map[string]string{}
	for k, v := range in.Metadata {
		meta[k] = v
	}
	if in.Reference != "" {
		meta["reference"] = in.Reference // Creem copies the checkout's metadata onto the subscription
	}
	body := map[string]any{
		"product_id": in.Price,
		"units":      max(in.Quantity, 1),
		"metadata":   meta,
	}
	if in.Reference != "" {
		body["request_id"] = in.Reference
	}
	if in.SuccessURL != "" {
		body["success_url"] = in.SuccessURL
	}
	switch {
	case in.Customer != "":
		body["customer"] = map[string]string{"id": in.Customer} // id or email, not both
	case in.Email != "":
		body["customer"] = map[string]string{"email": in.Email}
	}
	trial := in.TrialDays
	if !in.FirstChargeAt.IsZero() && trial == 0 {
		// Creem can't anchor a subscription to a day, so a set first charge is a trial until then, rounded up
		trial = max(int(math.Ceil(time.Until(in.FirstChargeAt).Hours()/24)), 1)
	}
	if trial > 0 {
		body["trial_period_days"] = trial
	}
	if in.Discount != "" {
		body["discount_code"] = in.Discount
	}
	var co checkout
	if err := c.call(ctx, http.MethodPost, "/v1/checkouts", nil, body, &co); err != nil {
		return paymentsv1.Checkout{}, notFound(err)
	}
	return paymentsv1.Checkout{ID: co.ID, URL: co.CheckoutURL}, nil
}

// Portal implements paymentsv1.Processor: a customer portal link. Creem's portal covers all of the customer's
// purchases, so Subscriptions and ReturnURL aren't used.
func (c *Creem) Portal(ctx context.Context, in paymentsv1.PortalInput) (paymentsv1.Link, error) {
	var out struct {
		Link string `json:"customer_portal_link"`
	}
	if err := c.call(ctx, http.MethodPost, "/v1/customers/billing", nil, map[string]string{"customer_id": in.Customer}, &out); err != nil {
		return paymentsv1.Link{}, notFound(err)
	}
	return paymentsv1.Link{URL: out.Link}, nil
}

// Subscription implements paymentsv1.Processor.
func (c *Creem) Subscription(ctx context.Context, in paymentsv1.Ref) (paymentsv1.Subscription, error) {
	sub, raw, err := c.subscription(ctx, in.ID)
	if err != nil {
		return paymentsv1.Subscription{}, err
	}
	out := toSubscription(sub, raw)
	if out.Email == "" && out.Customer != "" {
		// Creem docs: the customer may come as an id only; then read it for the email.
		var cu customer
		if err := c.call(ctx, http.MethodGet, "/v1/customers", url.Values{"customer_id": {out.Customer}}, nil, &cu); err != nil {
			return paymentsv1.Subscription{}, notFound(err)
		}
		out.Email = cu.Email
	}
	return out, nil
}

func (c *Creem) subscription(ctx context.Context, id string) (subscription, json.RawMessage, error) {
	var raw json.RawMessage
	if err := c.call(ctx, http.MethodGet, "/v1/subscriptions", url.Values{"subscription_id": {id}}, nil, &raw); err != nil {
		return subscription{}, nil, notFound(err)
	}
	var sub subscription
	if err := json.Unmarshal(raw, &sub); err != nil {
		return subscription{}, nil, err
	}
	return sub, raw, nil
}

func toSubscription(sub subscription, raw json.RawMessage) paymentsv1.Subscription {
	out := paymentsv1.Subscription{ID: sub.ID, Customer: sub.Customer.ID, Email: sub.Customer.email(),
		Price: sub.Product.ID, Quantity: 1, Metadata: sub.Metadata, Raw: raw, Reference: sub.Metadata["reference"]}
	if t := iso(sub.CreatedAt); t != nil {
		out.CreatedAt = *t
	}
	if len(sub.Items) > 0 {
		it := sub.Items[0]
		if it.ProductID != "" {
			out.Price = it.ProductID
		}
		out.Quantity = units(it.Units)
	}
	periodEnd := iso(sub.CurrentPeriodEndDate)
	switch sub.Status {
	case "active":
		out.Status, out.RenewsAt = paymentsv1.Active, periodEnd
	case "trialing":
		out.Status, out.RenewsAt = paymentsv1.Trialing, periodEnd
	case "scheduled_cancel": // active until the period ends
		out.Status, out.EndsAt = paymentsv1.Cancelling, periodEnd
	case "past_due", "expired": // expired: the period ended unpaid and Creem still retries
		out.Status, out.RenewsAt = paymentsv1.PastDue, periodEnd
	case "paused":
		out.Status = paymentsv1.Paused
	case "canceled":
		out.Status, out.EndsAt = paymentsv1.Ended, iso(sub.CanceledAt)
	default: // unpaid: Creem gave up collecting; no access
		out.Status = paymentsv1.Unpaid
	}
	return out
}

// Order implements paymentsv1.Processor. An order's id is the Checkout that made it (ch_...): Creem reads an order
// back only through its checkout, and refund and dispute events name the checkout. The status comes from the
// order's transaction.
func (c *Creem) Order(ctx context.Context, in paymentsv1.Ref) (paymentsv1.Order, error) {
	co, raw, err := c.checkout(ctx, in.ID)
	if err != nil {
		return paymentsv1.Order{}, err
	}
	if co.Subscription.ID != "" || (co.Order != nil && co.Order.Type == "recurring") {
		return paymentsv1.Order{}, &extkit.Error{Code: "not_found", Status: 404,
			Message: "checkout " + in.ID + " started a subscription; its payments belong to the subscription"}
	}
	o := co.Order
	if o == nil || o.Status != "paid" {
		return paymentsv1.Order{}, &extkit.Error{Code: "not_found", Status: 404,
			Message: "checkout " + in.ID + " has no paid order"}
	}
	out := paymentsv1.Order{ID: co.ID, Customer: co.Customer.ID, Email: co.Customer.email(), Price: co.Product.ID,
		Quantity: units(co.Units), Status: paymentsv1.Paid, Reference: co.reference(), Metadata: co.Metadata, Raw: raw,
		Amount: paymentsv1.Money{Amount: cents(o.Amount), Currency: o.Currency}}
	if o.AmountPaid > 0 {
		// amount_paid is in fx_currency when the buyer paid in another currency
		out.Amount = paymentsv1.Money{Amount: cents(o.AmountPaid), Currency: o.Currency}
		if o.FxCurrency != "" {
			out.Amount.Currency = o.FxCurrency
		}
	}
	if out.Customer == "" {
		out.Customer = o.Customer
	}
	if out.Price == "" {
		out.Price = o.Product
	}
	if t := iso(o.CreatedAt); t != nil {
		out.CreatedAt = *t
	}
	if o.Transaction != "" {
		var tx transaction
		if err := c.call(ctx, http.MethodGet, "/v1/transactions", url.Values{"transaction_id": {o.Transaction}}, nil, &tx); err != nil {
			return paymentsv1.Order{}, notFound(err)
		}
		switch tx.Status {
		case "refunded":
			out.Status = paymentsv1.Refunded
		case "partialRefund":
			out.Status = paymentsv1.PartiallyRefunded
		case "chargedBack":
			out.Status = paymentsv1.Disputed
		}
	}
	return out, nil
}

func (c *Creem) checkout(ctx context.Context, id string) (checkout, json.RawMessage, error) {
	var raw json.RawMessage
	if err := c.call(ctx, http.MethodGet, "/v1/checkouts", url.Values{"checkout_id": {id}}, nil, &raw); err != nil {
		return checkout{}, nil, notFound(err)
	}
	var co checkout
	if err := json.Unmarshal(raw, &co); err != nil {
		return checkout{}, nil, err
	}
	return co, raw, nil
}

// Cancel implements paymentsv1.Processor.
func (c *Creem) Cancel(ctx context.Context, in paymentsv1.CancelInput) (paymentsv1.Subscription, error) {
	body := map[string]string{"mode": "immediate"}
	if in.AtPeriodEnd {
		body = map[string]string{"mode": "scheduled", "onExecute": "cancel"}
	}
	if err := c.call(ctx, http.MethodPost, "/v1/subscriptions/"+pathEscape(in.ID)+"/cancel", nil, body, nil); err != nil {
		return paymentsv1.Subscription{}, notFound(err)
	}
	return c.Subscription(ctx, paymentsv1.Ref{Kind: paymentsv1.KindSubscription, ID: in.ID})
}

// Resume implements paymentsv1.Processor: clears a scheduled cancel. Creem's resume also unpauses a paused
// subscription, so only one scheduled to cancel is resumed here.
func (c *Creem) Resume(ctx context.Context, in paymentsv1.Ref) (paymentsv1.Subscription, error) {
	sub, _, err := c.subscription(ctx, in.ID)
	if err != nil {
		return paymentsv1.Subscription{}, err
	}
	if sub.Status != "scheduled_cancel" {
		return paymentsv1.Subscription{}, &extkit.Error{Code: "bad_request", Status: 400,
			Message: "subscription " + in.ID + " isn't scheduled to cancel (it's " + sub.Status + ")"}
	}
	if err := c.call(ctx, http.MethodPost, "/v1/subscriptions/"+pathEscape(in.ID)+"/resume", nil, map[string]any{}, nil); err != nil {
		return paymentsv1.Subscription{}, notFound(err)
	}
	return c.Subscription(ctx, in)
}

// updateBehavior is Creem's word for a payments/v1 proration.
func updateBehavior(p string) string {
	switch p {
	case paymentsv1.ProrateNextPeriod:
		return "proration-charge"
	case paymentsv1.ProrateNone:
		return "proration-none"
	default:
		return "proration-charge-immediately"
	}
}

// SetQuantity implements paymentsv1.Processor: updates the units of the subscription's one item.
func (c *Creem) SetQuantity(ctx context.Context, in paymentsv1.QuantityInput) (paymentsv1.Subscription, error) {
	sub, _, err := c.subscription(ctx, in.ID)
	if err != nil {
		return paymentsv1.Subscription{}, err
	}
	if len(sub.Items) != 1 {
		return paymentsv1.Subscription{}, fmt.Errorf("creem: subscription %s has %d items; billing sells one product per subscription", in.ID, len(sub.Items))
	}
	body := map[string]any{
		"items":           []map[string]any{{"id": sub.Items[0].ID, "units": in.Quantity}},
		"update_behavior": updateBehavior(in.Proration),
	}
	if err := c.call(ctx, http.MethodPost, "/v1/subscriptions/"+pathEscape(in.ID), nil, body, nil); err != nil {
		return paymentsv1.Subscription{}, notFound(err)
	}
	return c.Subscription(ctx, paymentsv1.Ref{Kind: paymentsv1.KindSubscription, ID: in.ID})
}

// ChangePlan implements paymentsv1.Processor: Creem's upgrade moves the subscription to another product.
func (c *Creem) ChangePlan(ctx context.Context, in paymentsv1.PlanInput) (paymentsv1.Subscription, error) {
	body := map[string]string{"product_id": in.Price, "update_behavior": updateBehavior(in.Proration)}
	if err := c.call(ctx, http.MethodPost, "/v1/subscriptions/"+pathEscape(in.ID)+"/upgrade", nil, body, nil); err != nil {
		return paymentsv1.Subscription{}, notFound(err)
	}
	return c.Subscription(ctx, paymentsv1.Ref{Kind: paymentsv1.KindSubscription, ID: in.ID})
}

// Refund implements paymentsv1.Processor: refunds an order's payment, or a subscription's last paid transaction, in
// full. Creem refunds only in full, so an amount is ErrUnsupported, and it takes no reason.
func (c *Creem) Refund(ctx context.Context, in paymentsv1.RefundInput) (paymentsv1.Refund, error) {
	if in.Amount != nil {
		return paymentsv1.Refund{}, paymentsv1.ErrUnsupported
	}
	var tx string
	switch in.Ref.Kind {
	case paymentsv1.KindSubscription:
		sub, _, err := c.subscription(ctx, in.Ref.ID)
		if err != nil {
			return paymentsv1.Refund{}, err
		}
		tx = sub.LastTransactionID
		if tx == "" && sub.LastTransaction != nil {
			tx = sub.LastTransaction.ID
		}
	default:
		co, _, err := c.checkout(ctx, in.Ref.ID)
		if err != nil {
			return paymentsv1.Refund{}, err
		}
		if co.Order != nil {
			tx = co.Order.Transaction
		}
	}
	if tx == "" {
		return paymentsv1.Refund{}, &extkit.Error{Code: "not_found", Status: 404,
			Message: in.Ref.Kind + " " + in.Ref.ID + " has no paid transaction to refund"}
	}
	var r struct {
		Status string `json:"status"` // pending, requiresAction, succeeded, failed, canceled
	}
	if err := c.call(ctx, http.MethodPost, "/v1/refunds", nil, map[string]string{"transaction_id": tx}, &r); err != nil {
		return paymentsv1.Refund{}, notFound(err)
	}
	// Creem's answer carries only a status, so the refund is named by the transaction it refunds.
	switch r.Status {
	case "succeeded":
		return paymentsv1.Refund{ID: tx, Status: paymentsv1.RefundDone}, nil
	case "failed", "canceled":
		return paymentsv1.Refund{}, &extkit.Error{Code: "refund_failed", Status: 502, Message: "creem: the refund of " + tx + " " + r.Status}
	}
	return paymentsv1.Refund{ID: tx, Status: paymentsv1.RefundPending}, nil
}

// Price implements paymentsv1.Processor: reads a product, Creem's unit of price.
func (c *Creem) Price(ctx context.Context, in paymentsv1.PriceRef) (paymentsv1.Price, error) {
	var p product
	if err := c.call(ctx, http.MethodGet, "/v1/products/"+pathEscape(in.Price), nil, nil, &p); err != nil {
		return paymentsv1.Price{}, notFound(err)
	}
	out := paymentsv1.Price{ID: p.ID, Name: p.Name, Recurring: p.BillingType == "recurring", Active: p.Status == "active",
		Amount: paymentsv1.Money{Amount: cents(p.Price), Currency: p.Currency}}
	if out.Recurring {
		out.Interval = p.RecurringInterval
		if out.Interval == "" {
			out.Interval = map[string]string{"every-day": "day", "every-month": "month", "every-year": "year"}[p.BillingPeriod]
		}
	}
	return out, nil
}

// DashboardURL implements paymentsv1.Processor. Creem's docs give no link form for one object in its dashboard, so
// there's none.
func (c *Creem) DashboardURL(context.Context, paymentsv1.Ref) (paymentsv1.Link, error) {
	return paymentsv1.Link{}, nil
}

func pathEscape(id string) string {
	return strings.NewReplacer("/", "%2F", "?", "%3F", "#", "%23").Replace(id)
}
