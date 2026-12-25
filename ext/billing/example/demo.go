package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/url"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/billing"
	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	"pocketone.dev/ext/extkit"
)

// demoProcessor is a payment processor that takes no money: its checkout is a page with a Pay button that posts
// straight to billing's webhook. For trying billing locally; never in a real app.
type demoProcessor struct{}

func (demoProcessor) Name() string { return "demo-payments" }
func (demoProcessor) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("payments/v1")}
}
func (demoProcessor) Register(app core.App, _ extkit.Config) error {
	paymentsv1.Contract.Provide(app, &demo{subs: map[string]paymentsv1.Subscription{}, orders: map[string]paymentsv1.Order{}})
	return nil
}

type demo struct {
	paymentsv1.SKUMap // which demo price sells which SKU
	mu                sync.Mutex
	n                 int
	subs              map[string]paymentsv1.Subscription
	orders            map[string]paymentsv1.Order
	carts             map[string]paymentsv1.CheckoutInput
}

func (d *demo) Name() string { return "demo" }
func (d *demo) Info(context.Context) (paymentsv1.Info, error) {
	return paymentsv1.Info{Name: "demo", Title: "Demo (no money)", Sandbox: true, Configured: true}, nil
}

func (d *demo) Checkout(_ context.Context, in paymentsv1.CheckoutInput) (paymentsv1.Checkout, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.carts == nil {
		d.carts = map[string]paymentsv1.CheckoutInput{}
	}
	d.n++
	id := fmt.Sprintf("cart_%d", d.n)
	d.carts[id] = in
	page := `<!doctype html><meta charset="utf-8"><title>Demo checkout</title>` +
		`<body style="font:16px system-ui;max-width:28rem;margin:15vh auto">` +
		`<h1>Demo checkout</h1><p>` + html.EscapeString(in.Price) + ` × ` + fmt.Sprint(max(in.Quantity, 1)) + `. No money moves.</p>` +
		`<form method="post" action="/api/_c/billing/v1/webhook?provider=demo">` +
		`<input type="hidden" name="cart" value="` + id + `">` +
		`<label>Email <input name="email" value="` + html.EscapeString(in.Email) + `"></label> ` +
		`<button>Pay</button></form>` +
		`<p><a href="` + html.EscapeString(in.CancelURL) + `">Cancel</a></p>`
	return paymentsv1.Checkout{ID: id, Page: page}, nil
}

// ParseWebhook takes the Pay button's form: it "charges" the cart and reports the purchase.
func (d *demo) ParseWebhook(_ context.Context, in extkit.RawIn) (paymentsv1.Events, error) {
	raw, _ := io.ReadAll(io.LimitReader(in.Body, 1<<14))
	form, err := url.ParseQuery(string(raw))
	if err != nil {
		return paymentsv1.Events{}, paymentsv1.ErrBadSignature
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	cart, ok := d.carts[form.Get("cart")]
	if !ok {
		return paymentsv1.Events{}, paymentsv1.ErrBadSignature
	}
	delete(d.carts, form.Get("cart"))
	d.n++
	now := time.Now()
	email := form.Get("email")
	if cart.Recurring {
		id := fmt.Sprintf("sub_%d", d.n)
		renews := now.AddDate(0, 1, 0)
		d.subs[id] = paymentsv1.Subscription{ID: id, Customer: "cus_" + email, Email: email, Price: cart.Price,
			Quantity: max(cart.Quantity, 1), Status: paymentsv1.Active, RenewsAt: &renews, CreatedAt: now,
			Reference: cart.Reference, Metadata: cart.Metadata}
		return paymentsv1.Events{Events: []paymentsv1.Event{{ID: "ev_" + id, Kind: paymentsv1.CheckoutCompleted,
			About: paymentsv1.Ref{Kind: paymentsv1.KindSubscription, ID: id}, Email: email, Reference: cart.Reference, At: now, Type: "demo.paid"}}}, nil
	}
	id := fmt.Sprintf("ord_%d", d.n)
	d.orders[id] = paymentsv1.Order{ID: id, Customer: "cus_" + email, Email: email, Price: cart.Price, Quantity: max(cart.Quantity, 1),
		Status: paymentsv1.Paid, CreatedAt: now, Reference: cart.Reference, Metadata: cart.Metadata}
	return paymentsv1.Events{Events: []paymentsv1.Event{{ID: "ev_" + id, Kind: paymentsv1.CheckoutCompleted,
		About: paymentsv1.Ref{Kind: paymentsv1.KindOrder, ID: id}, Email: email, Reference: cart.Reference, At: now, Type: "demo.paid"}}}, nil
}

func (d *demo) Portal(_ context.Context, in paymentsv1.PortalInput) (paymentsv1.Link, error) {
	return paymentsv1.Link{URL: "/_/billing/customers"}, nil
}
func (d *demo) Subscription(_ context.Context, in paymentsv1.Ref) (paymentsv1.Subscription, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	s, ok := d.subs[in.ID]
	if !ok {
		return s, fmt.Errorf("demo: no subscription %s (the demo forgets them on restart)", in.ID)
	}
	return s, nil
}
func (d *demo) Order(_ context.Context, in paymentsv1.Ref) (paymentsv1.Order, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	o, ok := d.orders[in.ID]
	if !ok {
		return o, fmt.Errorf("demo: no order %s (the demo forgets them on restart)", in.ID)
	}
	return o, nil
}
func (d *demo) change(id string, fn func(*paymentsv1.Subscription)) (paymentsv1.Subscription, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	s, ok := d.subs[id]
	if !ok {
		return s, fmt.Errorf("demo: no subscription %s (the demo forgets them on restart)", id)
	}
	fn(&s)
	d.subs[id] = s
	return s, nil
}
func (d *demo) Cancel(_ context.Context, in paymentsv1.CancelInput) (paymentsv1.Subscription, error) {
	return d.change(in.ID, func(s *paymentsv1.Subscription) {
		end := time.Now()
		if in.AtPeriodEnd && s.RenewsAt != nil {
			end = *s.RenewsAt
			s.Status = paymentsv1.Cancelling
		} else {
			s.Status = paymentsv1.Ended
		}
		s.EndsAt, s.RenewsAt = &end, nil
	})
}
func (d *demo) Resume(_ context.Context, in paymentsv1.Ref) (paymentsv1.Subscription, error) {
	return d.change(in.ID, func(s *paymentsv1.Subscription) {
		if s.Status == paymentsv1.Cancelling {
			s.Status, s.RenewsAt, s.EndsAt = paymentsv1.Active, s.EndsAt, nil
		}
	})
}
func (d *demo) SetQuantity(_ context.Context, in paymentsv1.QuantityInput) (paymentsv1.Subscription, error) {
	return d.change(in.ID, func(s *paymentsv1.Subscription) { s.Quantity = in.Quantity })
}
func (d *demo) ChangePlan(_ context.Context, in paymentsv1.PlanInput) (paymentsv1.Subscription, error) {
	return d.change(in.ID, func(s *paymentsv1.Subscription) { s.Price = in.Price })
}
func (d *demo) Refund(_ context.Context, in paymentsv1.RefundInput) (paymentsv1.Refund, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if o, ok := d.orders[in.Ref.ID]; ok {
		o.Status = paymentsv1.Refunded
		d.orders[in.Ref.ID] = o
	}
	return paymentsv1.Refund{ID: "re_" + in.Ref.ID, Status: paymentsv1.RefundDone}, nil
}
func (d *demo) Price(_ context.Context, in paymentsv1.PriceRef) (paymentsv1.Price, error) {
	recurring := in.Price != "demo_lifetime"
	return paymentsv1.Price{ID: in.Price, Name: "Demo " + in.Price, Recurring: recurring, Active: true,
		Amount: paymentsv1.Money{Amount: 999, Currency: "usd"}}, nil
}
func (d *demo) DashboardURL(context.Context, paymentsv1.Ref) (paymentsv1.Link, error) {
	return paymentsv1.Link{}, nil
}

// seedSKUs adds two SKUs sold through the demo processor, once, when the app serves (after extension
// migrations have made the SKUs collection).
func seedSKUs(app core.App) {
	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		col, err := e.App.FindCollectionByNameOrId(billing.SKUsCollection)
		if err != nil {
			return err
		}
		if n, _ := e.App.CountRecords(col); n > 0 {
			return e.Next()
		}
		for _, p := range []struct{ key, name, kind, price, grants string }{
			{"pro", "Pro (monthly)", "subscription", "demo_pro", `{"instances": 1}`},
			{"lifetime", "Lifetime", "order", "demo_lifetime", `{"instances": 3}`},
		} {
			r := core.NewRecord(col)
			r.Set("key", p.key)
			r.Set("name", p.name)
			r.Set("kind", p.kind)
			r.Set("grants", json.RawMessage(p.grants))
			r.Set("active", true)
			if err := e.App.Save(r); err != nil {
				return err
			}
			proc, _ := paymentsv1.Contract.Get(e.App, "demo")
			if _, err := proc.SetSKU(context.Background(), paymentsv1.SKUPrice{SKU: p.key, Price: p.price, Sells: true}); err != nil {
				return err
			}
		}
		return e.Next()
	})
}
