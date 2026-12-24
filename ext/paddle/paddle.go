package paddle

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"time"

	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	"pocketone.dev/ext/extkit"
)

// Paddle is payments/v1 for Paddle Billing. Paddle is the merchant of record. Its checkout runs on a page of the
// app's (Paddle.js opens it over the page), which billing serves; everything after checkout is Paddle's API.
type Paddle struct {
	paymentsv1.SKUTable        // which Paddle price sells which SKU, in _paddle_skus
	apiBase             string // replaces both of Paddle's addresses (tests)
	http                *http.Client
	settings            func() (Settings, error)
	now                 func() time.Time
}

var _ paymentsv1.Processor = (*Paddle)(nil)

func (p *Paddle) base(s Settings) string {
	switch {
	case p.apiBase != "":
		return p.apiBase
	case s.sandbox():
		return SandboxAPIBase
	}
	return LiveAPIBase
}

// Name implements paymentsv1.Processor.
func (*Paddle) Name() string { return Name }

// Info implements paymentsv1.Processor.
func (p *Paddle) Info(context.Context) (paymentsv1.Info, error) {
	set, err := p.settings()
	if err != nil {
		return paymentsv1.Info{}, err
	}
	return paymentsv1.Info{Name: Name, Title: "Paddle", SetupURL: "#/settings/extensions/" + Name, MerchantOfRecord: true, Sandbox: set.sandbox(),
		Configured: set.APIKey != "" && set.WebhookSecret != "" && set.ClientToken != ""}, nil
}

// Checkout implements paymentsv1.Processor: a transaction for the price, and a page that opens Paddle's checkout
// for it with Paddle.js.
func (p *Paddle) Checkout(ctx context.Context, in paymentsv1.CheckoutInput) (paymentsv1.Checkout, error) {
	set, err := p.settings()
	if err != nil {
		return paymentsv1.Checkout{}, err
	}
	if set.ClientToken == "" {
		return paymentsv1.Checkout{}, paymentsv1.ErrNotConfigured
	}
	custom := map[string]string{}
	for k, v := range in.Metadata {
		custom[k] = v
	}
	if in.Reference != "" {
		custom["reference"] = in.Reference
	}
	body := map[string]any{
		"items":       []map[string]any{{"price_id": in.Price, "quantity": max(in.Quantity, 1)}},
		"custom_data": custom,
	}
	if in.Customer != "" {
		body["customer_id"] = in.Customer
	}
	if in.Discount != "" {
		body["discount_id"] = in.Discount // a Paddle discount id (dsc_...)
	}
	var tx transaction
	if err := p.call(ctx, http.MethodPost, "/transactions", nil, body, &tx); err != nil {
		return paymentsv1.Checkout{}, err
	}
	return paymentsv1.Checkout{ID: tx.ID, Page: checkoutPage(set, tx.ID, in)}, nil
}

// checkoutPage opens Paddle's overlay checkout for a transaction.
func checkoutPage(set Settings, txn string, in paymentsv1.CheckoutInput) string {
	opts := map[string]any{"transactionId": txn, "settings": map[string]any{"successUrl": in.SuccessURL, "displayMode": "overlay"}}
	if in.Customer == "" && in.Email != "" {
		opts["customer"] = map[string]any{"email": in.Email}
	}
	optsJSON, _ := json.Marshal(opts)
	token, _ := json.Marshal(set.ClientToken)
	cancel, _ := json.Marshal(in.CancelURL)
	env := ""
	if set.sandbox() {
		env = `Paddle.Environment.set("sandbox");`
	}
	return `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">` +
		`<title>Checkout</title><script src="https://cdn.paddle.com/paddle/v2/paddle.js"></script></head>` +
		`<body style="font:16px system-ui;text-align:center;margin-top:20vh"><p>Opening checkout…</p>` +
		`<p><a id="back" href="` + html.EscapeString(in.CancelURL) + `">Go back</a></p><script>` + env +
		`var paid=false;Paddle.Initialize({token:` + string(token) + `,eventCallback:function(e){` +
		`if(e.name==="checkout.completed")paid=true;` +
		`if(e.name==="checkout.closed"&&!paid&&` + string(cancel) + `)location.href=` + string(cancel) + `;}});` +
		`Paddle.Checkout.open(` + string(optsJSON) + `);</script></body></html>`
}

// Portal implements paymentsv1.Processor: a customer portal session.
func (p *Paddle) Portal(ctx context.Context, in paymentsv1.PortalInput) (paymentsv1.Link, error) {
	body := map[string]any{}
	if len(in.Subscriptions) > 0 {
		body["subscription_ids"] = in.Subscriptions
	}
	var out struct {
		URLs struct {
			General struct {
				Overview string `json:"overview"`
			} `json:"general"`
		} `json:"urls"`
	}
	if err := p.call(ctx, http.MethodPost, "/customers/"+url.PathEscape(in.Customer)+"/portal-sessions", nil, body, &out); err != nil {
		return paymentsv1.Link{}, notFound(err)
	}
	return paymentsv1.Link{URL: out.URLs.General.Overview}, nil
}

func (p *Paddle) subscription(ctx context.Context, id string) (subscription, json.RawMessage, error) {
	var raw json.RawMessage
	if err := p.call(ctx, http.MethodGet, "/subscriptions/"+url.PathEscape(id), nil, nil, &raw); err != nil {
		return subscription{}, nil, notFound(err)
	}
	var s subscription
	err := json.Unmarshal(raw, &s)
	return s, raw, err
}

// email is a customer's email (subscriptions don't include their customer).
func (p *Paddle) email(ctx context.Context, customer string) (string, error) {
	if customer == "" {
		return "", nil
	}
	var c struct {
		Email string `json:"email"`
	}
	if err := p.call(ctx, http.MethodGet, "/customers/"+url.PathEscape(customer), nil, nil, &c); err != nil {
		return "", notFound(err)
	}
	return c.Email, nil
}

// Subscription implements paymentsv1.Processor.
func (p *Paddle) Subscription(ctx context.Context, in paymentsv1.Ref) (paymentsv1.Subscription, error) {
	s, raw, err := p.subscription(ctx, in.ID)
	if err != nil {
		return paymentsv1.Subscription{}, err
	}
	out := toSubscription(s, raw)
	if out.Email, err = p.email(ctx, s.CustomerID); err != nil {
		return paymentsv1.Subscription{}, err
	}
	return out, nil
}

func toSubscription(s subscription, raw json.RawMessage) paymentsv1.Subscription {
	meta := stringMap(s.CustomData)
	out := paymentsv1.Subscription{ID: s.ID, Customer: s.CustomerID, Metadata: meta, Reference: meta["reference"], Raw: raw}
	if s.CreatedAt != nil {
		out.CreatedAt = *s.CreatedAt
	}
	if len(s.Items) > 0 {
		out.Price, out.Quantity = s.Items[0].Price.ID, s.Items[0].Quantity
	}
	cancelling := s.ScheduledChange != nil && s.ScheduledChange.Action == "cancel"
	switch s.Status {
	case "active", "trialing":
		out.Status = paymentsv1.Active
		if s.Status == "trialing" {
			out.Status = paymentsv1.Trialing
		}
		if cancelling {
			out.Status, out.EndsAt = paymentsv1.Cancelling, s.ScheduledChange.EffectiveAt
		} else {
			out.RenewsAt = s.NextBilledAt
		}
	case "past_due":
		out.Status, out.RenewsAt = paymentsv1.PastDue, s.NextBilledAt
	case "paused":
		out.Status = paymentsv1.Paused
	case "canceled":
		out.Status, out.EndsAt = paymentsv1.Ended, s.CanceledAt
	default:
		out.Status = paymentsv1.Unpaid
	}
	return out
}

// Order implements paymentsv1.Processor. An order is a one-time transaction (txn_...); refunds and chargebacks are
// adjustments on it.
func (p *Paddle) Order(ctx context.Context, in paymentsv1.Ref) (paymentsv1.Order, error) {
	var raw json.RawMessage
	if err := p.call(ctx, http.MethodGet, "/transactions/"+url.PathEscape(in.ID), url.Values{"include": {"customer"}}, nil, &raw); err != nil {
		return paymentsv1.Order{}, notFound(err)
	}
	var tx transaction
	if err := json.Unmarshal(raw, &tx); err != nil {
		return paymentsv1.Order{}, err
	}
	if tx.SubscriptionID != "" {
		return paymentsv1.Order{}, &extkit.Error{Code: "not_found", Status: 404,
			Message: "transaction " + in.ID + " belongs to subscription " + tx.SubscriptionID + ", not a one-time purchase"}
	}
	meta := stringMap(tx.CustomData)
	total := amount(tx.Details.Totals.GrandTotal)
	out := paymentsv1.Order{ID: tx.ID, Customer: tx.CustomerID, Metadata: meta, Reference: meta["reference"], Raw: raw,
		Amount: paymentsv1.Money{Amount: total, Currency: strings.ToLower(tx.CurrencyCode)}, Status: paymentsv1.Paid}
	if tx.Customer != nil {
		out.Email = tx.Customer.Email
	}
	if tx.CreatedAt != nil {
		out.CreatedAt = *tx.CreatedAt
	}
	if len(tx.Items) > 0 {
		out.Price, out.Quantity = tx.Items[0].Price.ID, tx.Items[0].Quantity
	}
	var adj []adjustment
	if err := p.call(ctx, http.MethodGet, "/adjustments", url.Values{"transaction_id": {tx.ID}, "per_page": {"50"}}, nil, &adj); err != nil {
		return paymentsv1.Order{}, err
	}
	var refunded int64
	disputed := false
	for _, a := range adj {
		if a.Status != "approved" {
			continue
		}
		switch a.Action {
		case "refund":
			refunded += amount(a.Totals.Total)
		case "chargeback":
			disputed = true
		case "chargeback_reverse":
			disputed = false
		}
	}
	switch {
	case disputed:
		out.Status = paymentsv1.Disputed
	case refunded > 0 && refunded >= total:
		out.Status = paymentsv1.Refunded
	case refunded > 0:
		out.Status = paymentsv1.PartiallyRefunded
	}
	return out, nil
}

// Cancel implements paymentsv1.Processor.
func (p *Paddle) Cancel(ctx context.Context, in paymentsv1.CancelInput) (paymentsv1.Subscription, error) {
	when := "immediately"
	if in.AtPeriodEnd {
		when = "next_billing_period"
	}
	if err := p.call(ctx, http.MethodPost, "/subscriptions/"+url.PathEscape(in.ID)+"/cancel", nil,
		map[string]any{"effective_from": when}, nil); err != nil {
		return paymentsv1.Subscription{}, notFound(err)
	}
	return p.Subscription(ctx, paymentsv1.Ref{Kind: paymentsv1.KindSubscription, ID: in.ID})
}

// Resume implements paymentsv1.Processor: removes a scheduled cancel.
func (p *Paddle) Resume(ctx context.Context, in paymentsv1.Ref) (paymentsv1.Subscription, error) {
	s, _, err := p.subscription(ctx, in.ID)
	if err != nil {
		return paymentsv1.Subscription{}, err
	}
	if s.ScheduledChange != nil && s.ScheduledChange.Action == "cancel" {
		if err := p.call(ctx, http.MethodPatch, "/subscriptions/"+url.PathEscape(in.ID), nil,
			map[string]any{"scheduled_change": nil}, nil); err != nil {
			return paymentsv1.Subscription{}, notFound(err)
		}
	}
	return p.Subscription(ctx, in)
}

// prorationMode is Paddle's word for a payments/v1 proration.
func prorationMode(p string) string {
	switch p {
	case paymentsv1.ProrateNextPeriod:
		return "prorated_next_billing_period"
	case paymentsv1.ProrateNone:
		return "full_next_billing_period"
	default:
		return "prorated_immediately"
	}
}

// changeItem replaces the subscription's one item (Paddle's items list is a full replacement).
func (p *Paddle) changeItem(ctx context.Context, id, proration string, set func(it *item)) (paymentsv1.Subscription, error) {
	s, _, err := p.subscription(ctx, id)
	if err != nil {
		return paymentsv1.Subscription{}, err
	}
	if len(s.Items) != 1 {
		return paymentsv1.Subscription{}, fmt.Errorf("paddle: subscription %s has %d items; billing sells one price per subscription", id, len(s.Items))
	}
	it := s.Items[0]
	set(&it)
	body := map[string]any{
		"items":                  []map[string]any{{"price_id": it.Price.ID, "quantity": it.Quantity}},
		"proration_billing_mode": prorationMode(proration),
	}
	if err := p.call(ctx, http.MethodPatch, "/subscriptions/"+url.PathEscape(id), nil, body, nil); err != nil {
		return paymentsv1.Subscription{}, notFound(err)
	}
	return p.Subscription(ctx, paymentsv1.Ref{Kind: paymentsv1.KindSubscription, ID: id})
}

// SetQuantity implements paymentsv1.Processor.
func (p *Paddle) SetQuantity(ctx context.Context, in paymentsv1.QuantityInput) (paymentsv1.Subscription, error) {
	return p.changeItem(ctx, in.ID, in.Proration, func(it *item) { it.Quantity = in.Quantity })
}

// ChangePlan implements paymentsv1.Processor.
func (p *Paddle) ChangePlan(ctx context.Context, in paymentsv1.PlanInput) (paymentsv1.Subscription, error) {
	return p.changeItem(ctx, in.ID, in.Proration, func(it *item) { it.Price.ID = in.Price })
}

// Refund implements paymentsv1.Processor: a refund adjustment on an order's transaction, or on a subscription's
// latest completed one. Paddle approves refunds itself, so most come back pending.
func (p *Paddle) Refund(ctx context.Context, in paymentsv1.RefundInput) (paymentsv1.Refund, error) {
	txn := in.Ref.ID
	if in.Ref.Kind == paymentsv1.KindSubscription {
		var l []transaction
		q := url.Values{"subscription_id": {in.Ref.ID}, "status": {"completed"}, "order_by": {"billed_at[DESC]"}, "per_page": {"1"}}
		if err := p.call(ctx, http.MethodGet, "/transactions", q, nil, &l); err != nil {
			return paymentsv1.Refund{}, err
		}
		if len(l) == 0 {
			return paymentsv1.Refund{}, &extkit.Error{Code: "not_found", Message: "subscription " + in.Ref.ID + " has no completed payment", Status: 404}
		}
		txn = l[0].ID
	}
	reason := in.Reason
	if reason == "" {
		reason = "Refund"
	}
	body := map[string]any{"action": "refund", "transaction_id": txn, "reason": reason, "type": "full"}
	if in.Amount != nil {
		var tx transaction
		if err := p.call(ctx, http.MethodGet, "/transactions/"+url.PathEscape(txn), nil, nil, &tx); err != nil {
			return paymentsv1.Refund{}, notFound(err)
		}
		if len(tx.Details.LineItems) == 0 {
			return paymentsv1.Refund{}, fmt.Errorf("paddle: transaction %s has no line items", txn)
		}
		body["type"] = "partial"
		body["items"] = []map[string]any{{"item_id": tx.Details.LineItems[0].ID, "type": "partial", "amount": fmt.Sprint(in.Amount.Amount)}}
	}
	var a adjustment
	if err := p.call(ctx, http.MethodPost, "/adjustments", nil, body, &a); err != nil {
		return paymentsv1.Refund{}, notFound(err)
	}
	st := paymentsv1.RefundPending
	if a.Status == "approved" {
		st = paymentsv1.RefundDone
	}
	return paymentsv1.Refund{ID: a.ID, Status: st}, nil
}

// Price implements paymentsv1.Processor.
func (p *Paddle) Price(ctx context.Context, in paymentsv1.PriceRef) (paymentsv1.Price, error) {
	var pr struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		Description  string `json:"description"`
		Status       string `json:"status"`
		BillingCycle *struct {
			Interval string `json:"interval"`
		} `json:"billing_cycle"`
		UnitPrice struct {
			Amount       string `json:"amount"`
			CurrencyCode string `json:"currency_code"`
		} `json:"unit_price"`
		Product *struct {
			Name string `json:"name"`
		} `json:"product"`
	}
	if err := p.call(ctx, http.MethodGet, "/prices/"+url.PathEscape(in.Price), url.Values{"include": {"product"}}, nil, &pr); err != nil {
		return paymentsv1.Price{}, notFound(err)
	}
	name := pr.Name
	if name == "" {
		name = pr.Description
	}
	if pr.Product != nil && pr.Product.Name != "" {
		name = strings.TrimSpace(pr.Product.Name + " " + name)
	}
	out := paymentsv1.Price{ID: pr.ID, Name: name, Active: pr.Status == "active", Recurring: pr.BillingCycle != nil,
		Amount: paymentsv1.Money{Amount: amount(pr.UnitPrice.Amount), Currency: strings.ToLower(pr.UnitPrice.CurrencyCode)}}
	if pr.BillingCycle != nil {
		out.Interval = pr.BillingCycle.Interval
	}
	return out, nil
}

// DashboardURL implements paymentsv1.Processor.
func (p *Paddle) DashboardURL(_ context.Context, in paymentsv1.Ref) (paymentsv1.Link, error) {
	set, err := p.settings()
	if err != nil {
		return paymentsv1.Link{}, err
	}
	base := "https://vendors.paddle.com/"
	if set.sandbox() {
		base = "https://sandbox-vendors.paddle.com/"
	}
	switch in.Kind {
	case paymentsv1.KindSubscription:
		return paymentsv1.Link{URL: base + "subscriptions-v2/" + url.PathEscape(in.ID)}, nil
	case paymentsv1.KindOrder:
		return paymentsv1.Link{URL: base + "transactions-v2/" + url.PathEscape(in.ID)}, nil
	case paymentsv1.KindCustomer:
		return paymentsv1.Link{URL: base + "customers-v2/" + url.PathEscape(in.ID)}, nil
	}
	return paymentsv1.Link{}, nil
}
