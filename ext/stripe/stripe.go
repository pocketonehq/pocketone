package stripe

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	"pocketone.dev/ext/extkit"
)

// Stripe is payments/v1 for Stripe: Checkout Sessions (with Managed Payments when on), the Customer Portal,
// subscriptions and one-time payments. It keeps no state; billing/v1 does.
type Stripe struct {
	paymentsv1.SKUTable // which Stripe price sells which SKU, in _stripe_skus
	base                string
	http                *http.Client
	settings            func() (Settings, error)
	now                 func() time.Time
}

var _ paymentsv1.Processor = (*Stripe)(nil)

// Name implements paymentsv1.Processor.
func (*Stripe) Name() string { return Name }

// Info implements paymentsv1.Processor.
func (s *Stripe) Info(context.Context) (paymentsv1.Info, error) {
	set, err := s.settings()
	if err != nil {
		return paymentsv1.Info{}, err
	}
	title := "Stripe"
	if set.ManagedPayments {
		title = "Stripe (Managed Payments)"
	}
	return paymentsv1.Info{Name: Name, Title: title, SetupURL: "#/settings/extensions/" + Name, MerchantOfRecord: set.ManagedPayments, Sandbox: set.sandbox(),
		Configured: set.SecretKey != "" && set.WebhookSecret != ""}, nil
}

// Checkout implements paymentsv1.Processor: a hosted Checkout Session for one price.
func (s *Stripe) Checkout(ctx context.Context, in paymentsv1.CheckoutInput) (paymentsv1.Checkout, error) {
	set, err := s.settings()
	if err != nil {
		return paymentsv1.Checkout{}, err
	}
	p := params{
		"line_items[0][price]":    in.Price,
		"line_items[0][quantity]": itoa(max(in.Quantity, 1)),
		"success_url":             in.SuccessURL,
		"client_reference_id":     in.Reference,
	}
	if in.CancelURL != "" {
		p["cancel_url"] = in.CancelURL
	}
	meta := map[string]string{}
	for k, v := range in.Metadata {
		meta[k] = v
	}
	if in.Reference != "" {
		meta["reference"] = in.Reference
	}
	p.meta("metadata", meta)
	if in.Recurring {
		p["mode"] = "subscription"
		p.meta("subscription_data[metadata]", meta)
		switch {
		case !in.FirstChargeAt.IsZero():
			// a billing cycle anchor without proration: nothing due today, the full price on that day, no "Try ..." on
			// the checkout page (Checkout can't combine an anchor with a trial)
			p["subscription_data[billing_cycle_anchor]"] = strconv.FormatInt(in.FirstChargeAt.Unix(), 10)
			p["subscription_data[proration_behavior]"] = "none"
		case in.TrialDays > 0:
			p["subscription_data[trial_period_days]"] = itoa(in.TrialDays)
		}
	} else {
		p["mode"] = "payment"
		p["customer_creation"] = "always" // so the buyer has a customer, for the portal and their next purchase
		p.meta("payment_intent_data[metadata]", meta)
	}
	if in.Customer != "" {
		p["customer"] = in.Customer
		delete(p, "customer_creation")
	} else if in.Email != "" {
		p["customer_email"] = in.Email
	}
	switch {
	case strings.HasPrefix(in.Discount, "promo_"):
		p["discounts[0][promotion_code]"] = in.Discount
	case in.Discount != "":
		p["discounts[0][coupon]"] = in.Discount
	}
	if set.ManagedPayments {
		p["managed_payments[enabled]"] = "true"
	}
	var cs checkoutSession
	if err := s.call(ctx, http.MethodPost, "/checkout/sessions", p, &cs); err != nil {
		return paymentsv1.Checkout{}, err
	}
	return paymentsv1.Checkout{ID: cs.ID, URL: cs.URL}, nil
}

// Portal implements paymentsv1.Processor: a Customer Portal session.
func (s *Stripe) Portal(ctx context.Context, in paymentsv1.PortalInput) (paymentsv1.Link, error) {
	p := params{"customer": in.Customer}
	if in.ReturnURL != "" {
		p["return_url"] = in.ReturnURL
	}
	var out struct {
		URL string `json:"url"`
	}
	if err := s.call(ctx, http.MethodPost, "/billing_portal/sessions", p, &out); err != nil {
		return paymentsv1.Link{}, err
	}
	return paymentsv1.Link{URL: out.URL}, nil
}

// Subscription implements paymentsv1.Processor.
func (s *Stripe) Subscription(ctx context.Context, in paymentsv1.Ref) (paymentsv1.Subscription, error) {
	sub, raw, err := s.subscription(ctx, in.ID)
	if err != nil {
		return paymentsv1.Subscription{}, err
	}
	return toSubscription(sub, raw), nil
}

func (s *Stripe) subscription(ctx context.Context, id string) (subscription, json.RawMessage, error) {
	var raw json.RawMessage
	if err := s.call(ctx, http.MethodGet, "/subscriptions/"+pathEscape(id), params{"expand[0]": "customer"}, &raw); err != nil {
		return subscription{}, nil, notFound(err)
	}
	var sub subscription
	if err := json.Unmarshal(raw, &sub); err != nil {
		return subscription{}, nil, err
	}
	return sub, raw, nil
}

func toSubscription(sub subscription, raw json.RawMessage) paymentsv1.Subscription {
	out := paymentsv1.Subscription{ID: sub.ID, Customer: sub.Customer.ID, Metadata: sub.Metadata, Raw: raw,
		Reference: sub.Metadata["reference"]}
	if c := sub.Customer.Raw; c != nil {
		var cu customer
		if json.Unmarshal(c, &cu) == nil {
			out.Email = cu.Email
		}
	}
	if t := unix(sub.Created); t != nil {
		out.CreatedAt = *t
	}
	var periodEnd int64
	if len(sub.Items.Data) > 0 {
		it := sub.Items.Data[0]
		out.Price, out.Quantity, periodEnd = it.Price.ID, it.Quantity, it.CurrentPeriodEnd
	}
	cancelling := sub.CancelAtPeriodEnd || sub.CancelAt > 0
	switch sub.Status {
	case "trialing", "active":
		out.Status = paymentsv1.Active
		if sub.Status == "trialing" {
			out.Status = paymentsv1.Trialing
		}
		if cancelling {
			out.Status = paymentsv1.Cancelling
			end := sub.CancelAt
			if end == 0 {
				end = periodEnd
			}
			out.EndsAt = unix(end)
		} else {
			out.RenewsAt = unix(periodEnd)
		}
	case "past_due":
		out.Status, out.RenewsAt = paymentsv1.PastDue, unix(periodEnd)
	case "paused":
		out.Status = paymentsv1.Paused
	case "canceled", "incomplete_expired":
		out.Status, out.EndsAt = paymentsv1.Ended, unix(sub.EndedAt)
	default: // unpaid; incomplete (the first payment hasn't gone through): no access
		out.Status = paymentsv1.Unpaid
	}
	return out
}

// Order implements paymentsv1.Processor. An order's id is its PaymentIntent (refunds and disputes name it); its
// price and quantity come from the Checkout Session that made it.
func (s *Stripe) Order(ctx context.Context, in paymentsv1.Ref) (paymentsv1.Order, error) {
	cs, raw, err := s.sessionForPayment(ctx, in.ID)
	if err != nil {
		return paymentsv1.Order{}, err
	}
	if cs == nil {
		return paymentsv1.Order{}, &extkit.Error{Code: "not_found", Status: 404,
			Message: "no Checkout Session made payment " + in.ID + " (an invoice payment belongs to its subscription)"}
	}
	out := paymentsv1.Order{ID: in.ID, Customer: cs.Customer.ID, Email: cs.email(), Reference: cs.ClientReferenceID,
		Metadata: cs.Metadata, Raw: raw, Amount: paymentsv1.Money{Amount: cs.AmountTotal, Currency: cs.Currency},
		Status: paymentsv1.Paid}
	if out.Reference == "" {
		out.Reference = cs.Metadata["reference"]
	}
	if t := unix(cs.Created); t != nil {
		out.CreatedAt = *t
	}
	if cs.LineItems != nil && len(cs.LineItems.Data) > 0 {
		out.Price, out.Quantity = cs.LineItems.Data[0].Price.ID, cs.LineItems.Data[0].Quantity
	}
	var pi struct {
		LatestCharge *charge `json:"latest_charge"`
	}
	if err := s.call(ctx, http.MethodGet, "/payment_intents/"+pathEscape(in.ID), params{"expand[0]": "latest_charge"}, &pi); err != nil {
		return paymentsv1.Order{}, notFound(err)
	}
	if ch := pi.LatestCharge; ch != nil {
		switch {
		case ch.Disputed:
			out.Status = paymentsv1.Disputed
		case ch.Refunded || (ch.Amount > 0 && ch.AmountRefunded >= ch.Amount):
			out.Status = paymentsv1.Refunded
		case ch.AmountRefunded > 0:
			out.Status = paymentsv1.PartiallyRefunded
		}
	}
	return out, nil
}

// sessionForPayment is the payment-mode Checkout Session that made a PaymentIntent, with its line items; nil when
// none did (a subscription's invoice payment).
func (s *Stripe) sessionForPayment(ctx context.Context, pi string) (*checkoutSession, json.RawMessage, error) {
	var l struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := s.call(ctx, http.MethodGet, "/checkout/sessions",
		params{"payment_intent": pi, "limit": "1", "expand[0]": "data.line_items"}, &l); err != nil {
		return nil, nil, notFound(err)
	}
	if len(l.Data) == 0 {
		return nil, nil, nil
	}
	var cs checkoutSession
	if err := json.Unmarshal(l.Data[0], &cs); err != nil {
		return nil, nil, err
	}
	if cs.Mode != "payment" {
		return nil, nil, nil
	}
	return &cs, l.Data[0], nil
}

// Cancel implements paymentsv1.Processor.
func (s *Stripe) Cancel(ctx context.Context, in paymentsv1.CancelInput) (paymentsv1.Subscription, error) {
	if in.AtPeriodEnd {
		if err := s.call(ctx, http.MethodPost, "/subscriptions/"+pathEscape(in.ID), params{"cancel_at_period_end": "true"}, nil); err != nil {
			return paymentsv1.Subscription{}, notFound(err)
		}
	} else if err := s.call(ctx, http.MethodDelete, "/subscriptions/"+pathEscape(in.ID), nil, nil); err != nil {
		return paymentsv1.Subscription{}, notFound(err)
	}
	return s.Subscription(ctx, paymentsv1.Ref{Kind: paymentsv1.KindSubscription, ID: in.ID})
}

// Resume implements paymentsv1.Processor: clears a scheduled cancel.
func (s *Stripe) Resume(ctx context.Context, in paymentsv1.Ref) (paymentsv1.Subscription, error) {
	sub, _, err := s.subscription(ctx, in.ID)
	if err != nil {
		return paymentsv1.Subscription{}, err
	}
	p := params{"cancel_at_period_end": "false"}
	if sub.CancelAt > 0 && !sub.CancelAtPeriodEnd {
		p = params{"cancel_at": ""} // an empty value unsets it
	}
	if err := s.call(ctx, http.MethodPost, "/subscriptions/"+pathEscape(in.ID), p, nil); err != nil {
		return paymentsv1.Subscription{}, notFound(err)
	}
	return s.Subscription(ctx, in)
}

// prorationBehavior is Stripe's word for a payments/v1 proration.
func prorationBehavior(p string) string {
	switch p {
	case paymentsv1.ProrateNextPeriod:
		return "create_prorations"
	case paymentsv1.ProrateNone:
		return "none"
	default:
		return "always_invoice"
	}
}

// changeItem updates the subscription's one item.
func (s *Stripe) changeItem(ctx context.Context, id, proration string, set func(p params)) (paymentsv1.Subscription, error) {
	sub, _, err := s.subscription(ctx, id)
	if err != nil {
		return paymentsv1.Subscription{}, err
	}
	if len(sub.Items.Data) != 1 {
		return paymentsv1.Subscription{}, fmt.Errorf("stripe: subscription %s has %d items; billing sells one price per subscription", id, len(sub.Items.Data))
	}
	p := params{"items[0][id]": sub.Items.Data[0].ID, "proration_behavior": prorationBehavior(proration)}
	set(p)
	if err := s.call(ctx, http.MethodPost, "/subscriptions/"+pathEscape(id), p, nil); err != nil {
		return paymentsv1.Subscription{}, notFound(err)
	}
	return s.Subscription(ctx, paymentsv1.Ref{Kind: paymentsv1.KindSubscription, ID: id})
}

// SetQuantity implements paymentsv1.Processor.
func (s *Stripe) SetQuantity(ctx context.Context, in paymentsv1.QuantityInput) (paymentsv1.Subscription, error) {
	return s.changeItem(ctx, in.ID, in.Proration, func(p params) { p["items[0][quantity]"] = itoa(in.Quantity) })
}

// ChangePlan implements paymentsv1.Processor.
func (s *Stripe) ChangePlan(ctx context.Context, in paymentsv1.PlanInput) (paymentsv1.Subscription, error) {
	return s.changeItem(ctx, in.ID, in.Proration, func(p params) { p["items[0][price]"] = in.Price })
}

// Refund implements paymentsv1.Processor: an order's payment, or a subscription's latest paid invoice.
func (s *Stripe) Refund(ctx context.Context, in paymentsv1.RefundInput) (paymentsv1.Refund, error) {
	pi := in.Ref.ID
	if in.Ref.Kind == paymentsv1.KindSubscription {
		var err error
		if pi, err = s.latestPayment(ctx, in.Ref.ID); err != nil {
			return paymentsv1.Refund{}, err
		}
	}
	p := params{"payment_intent": pi}
	if in.Amount != nil {
		p["amount"] = fmt.Sprint(in.Amount.Amount)
	}
	switch in.Reason {
	case "duplicate", "fraudulent", "requested_by_customer":
		p["reason"] = in.Reason
	case "":
	default:
		p["metadata[reason]"] = in.Reason
	}
	var r struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := s.call(ctx, http.MethodPost, "/refunds", p, &r); err != nil {
		return paymentsv1.Refund{}, notFound(err)
	}
	st := paymentsv1.RefundPending
	if r.Status == "succeeded" {
		st = paymentsv1.RefundDone
	}
	return paymentsv1.Refund{ID: r.ID, Status: st}, nil
}

// latestPayment is the PaymentIntent that paid a subscription's latest invoice.
func (s *Stripe) latestPayment(ctx context.Context, subID string) (string, error) {
	sub, _, err := s.subscription(ctx, subID)
	if err != nil {
		return "", err
	}
	if sub.LatestInvoice.ID == "" {
		return "", &extkit.Error{Code: "not_found", Message: "subscription " + subID + " has no invoice", Status: 404}
	}
	var l struct {
		Data []struct {
			Status  string `json:"status"`
			Payment struct {
				PaymentIntent idOrObject `json:"payment_intent"`
			} `json:"payment"`
		} `json:"data"`
	}
	if err := s.call(ctx, http.MethodGet, "/invoice_payments", params{"invoice": sub.LatestInvoice.ID, "status": "paid"}, &l); err != nil {
		return "", notFound(err)
	}
	for _, ip := range l.Data {
		if ip.Payment.PaymentIntent.ID != "" {
			return ip.Payment.PaymentIntent.ID, nil
		}
	}
	return "", &extkit.Error{Code: "not_found", Message: "the latest invoice of " + subID + " has no card payment to refund", Status: 404}
}

// Price implements paymentsv1.Processor.
func (s *Stripe) Price(ctx context.Context, in paymentsv1.PriceRef) (paymentsv1.Price, error) {
	var pr price
	if err := s.call(ctx, http.MethodGet, "/prices/"+pathEscape(in.Price), params{"expand[0]": "product"}, &pr); err != nil {
		return paymentsv1.Price{}, notFound(err)
	}
	out := paymentsv1.Price{ID: pr.ID, Name: pr.Nickname, Recurring: pr.Type == "recurring", Active: pr.Active,
		Amount: paymentsv1.Money{Amount: pr.UnitAmount, Currency: pr.Currency}}
	if pr.Recurring != nil {
		out.Interval = pr.Recurring.Interval
	}
	if pr.Product.Raw != nil {
		var prod struct{ Name string }
		if json.Unmarshal(pr.Product.Raw, &prod) == nil && prod.Name != "" {
			out.Name = strings.TrimSpace(prod.Name + " " + pr.Nickname)
		}
	}
	return out, nil
}

// DashboardURL implements paymentsv1.Processor.
func (s *Stripe) DashboardURL(_ context.Context, in paymentsv1.Ref) (paymentsv1.Link, error) {
	set, err := s.settings()
	if err != nil {
		return paymentsv1.Link{}, err
	}
	base := "https://dashboard.stripe.com/"
	if set.sandbox() {
		base += "test/"
	}
	switch in.Kind {
	case paymentsv1.KindSubscription:
		return paymentsv1.Link{URL: base + "subscriptions/" + pathEscape(in.ID)}, nil
	case paymentsv1.KindOrder:
		return paymentsv1.Link{URL: base + "payments/" + pathEscape(in.ID)}, nil
	case paymentsv1.KindCustomer:
		return paymentsv1.Link{URL: base + "customers/" + pathEscape(in.ID)}, nil
	}
	return paymentsv1.Link{}, nil
}

func pathEscape(id string) string {
	return strings.NewReplacer("/", "%2F", "?", "%3F", "#", "%23").Replace(id)
}
