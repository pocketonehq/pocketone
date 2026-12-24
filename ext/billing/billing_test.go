package billing_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"pocketone.dev/ext/access"
	"strings"
	"sync"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	apiurl "pocketone.dev/ext/api-url"
	"pocketone.dev/ext/billing"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	billingv1 "pocketone.dev/ext/contracts/billing/v1"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// fakeProc is a payment processor in memory. Its webhook body is JSON events; the signature header must be "ok".
type fakeProc struct {
	paymentsv1.SKUMap
	name string
	page bool // checkout needs a page (like Paddle)

	mu        sync.Mutex
	subs      map[string]paymentsv1.Subscription
	orders    map[string]paymentsv1.Order
	checkouts []paymentsv1.CheckoutInput
	refunds   []paymentsv1.RefundInput
}

func newFake(name string) *fakeProc {
	return &fakeProc{name: name, subs: map[string]paymentsv1.Subscription{}, orders: map[string]paymentsv1.Order{}}
}

func (f *fakeProc) Name() string { return f.name }
func (f *fakeProc) Info(context.Context) (paymentsv1.Info, error) {
	info := paymentsv1.Info{Name: f.name, Title: "Fake", Configured: true, MerchantOfRecord: true, Sandbox: true}
	if f.name == "new" { // the others have no settings page
		info.SetupURL = "#/settings/extensions/new"
	}
	return info, nil
}
func (f *fakeProc) Checkout(_ context.Context, in paymentsv1.CheckoutInput) (paymentsv1.Checkout, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checkouts = append(f.checkouts, in)
	if f.page {
		return paymentsv1.Checkout{ID: "co_1", Page: "<html>PAY " + in.Reference + "</html>"}, nil
	}
	return paymentsv1.Checkout{ID: "co_1", URL: "https://pay.example/" + in.Reference}, nil
}
func (f *fakeProc) Portal(_ context.Context, in paymentsv1.PortalInput) (paymentsv1.Link, error) {
	return paymentsv1.Link{URL: "https://portal.example/" + in.Customer}, nil
}
func (f *fakeProc) Subscription(_ context.Context, in paymentsv1.Ref) (paymentsv1.Subscription, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.subs[in.ID]
	if !ok {
		return s, errors.New("no such subscription")
	}
	return s, nil
}
func (f *fakeProc) Order(_ context.Context, in paymentsv1.Ref) (paymentsv1.Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.orders[in.ID]
	if !ok {
		return o, errors.New("no such order")
	}
	return o, nil
}
func (f *fakeProc) update(id string, fn func(*paymentsv1.Subscription)) (paymentsv1.Subscription, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.subs[id]
	if !ok {
		return s, errors.New("no such subscription")
	}
	fn(&s)
	f.subs[id] = s
	return s, nil
}
func (f *fakeProc) Cancel(_ context.Context, in paymentsv1.CancelInput) (paymentsv1.Subscription, error) {
	return f.update(in.ID, func(s *paymentsv1.Subscription) {
		end := time.Now().Add(24 * time.Hour)
		s.Status, s.EndsAt = paymentsv1.Cancelling, &end
		if !in.AtPeriodEnd {
			s.Status = paymentsv1.Ended
		}
	})
}
func (f *fakeProc) Resume(_ context.Context, in paymentsv1.Ref) (paymentsv1.Subscription, error) {
	return f.update(in.ID, func(s *paymentsv1.Subscription) { s.Status, s.EndsAt = paymentsv1.Active, nil })
}
func (f *fakeProc) SetQuantity(_ context.Context, in paymentsv1.QuantityInput) (paymentsv1.Subscription, error) {
	return f.update(in.ID, func(s *paymentsv1.Subscription) { s.Quantity = in.Quantity })
}
func (f *fakeProc) ChangePlan(_ context.Context, in paymentsv1.PlanInput) (paymentsv1.Subscription, error) {
	return f.update(in.ID, func(s *paymentsv1.Subscription) { s.Price = in.Price })
}
func (f *fakeProc) Refund(_ context.Context, in paymentsv1.RefundInput) (paymentsv1.Refund, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refunds = append(f.refunds, in)
	return paymentsv1.Refund{ID: "re_1", Status: paymentsv1.RefundPending}, nil
}
func (f *fakeProc) ParseWebhook(_ context.Context, in extkit.RawIn) (paymentsv1.Events, error) {
	if in.Header.Get("X-Sig") != "ok" {
		return paymentsv1.Events{}, paymentsv1.ErrBadSignature
	}
	var evs []paymentsv1.Event
	if err := json.NewDecoder(in.Body).Decode(&evs); err != nil {
		return paymentsv1.Events{}, err
	}
	return paymentsv1.Events{Events: evs}, nil
}
func (f *fakeProc) Price(_ context.Context, in paymentsv1.PriceRef) (paymentsv1.Price, error) {
	return paymentsv1.Price{ID: in.Price, Name: "Price " + in.Price, Recurring: strings.HasPrefix(in.Price, "sub_"), Active: true}, nil
}
func (f *fakeProc) DashboardURL(_ context.Context, in paymentsv1.Ref) (paymentsv1.Link, error) {
	return paymentsv1.Link{URL: "https://dash.example/" + in.ID}, nil
}

type fakeExt struct{ procs []*fakeProc }

func (fakeExt) Name() string { return "fake-payments" }
func (fakeExt) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("payments/v1")}
}
func (e fakeExt) Register(app core.App, _ extkit.Config) error {
	for _, p := range e.procs {
		paymentsv1.Contract.Provide(app, p)
	}
	return nil
}

type env struct {
	app  core.App
	b    *billing.Billing
	api  billingv1.Billing
	proc *fakeProc
	user *core.Record
	auth extkit.Auth // the user's
}

func setup(t *testing.T, procs ...*fakeProc) *env {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if len(procs) == 0 {
		procs = []*fakeProc{newFake("fake")}
	}
	if _, err := extkit.Setup(app, []extkit.Extension{access.New(), fakeExt{procs}, billing.New(billing.Config{})}, nil, nil); err != nil {
		t.Fatal(err)
	}
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	u := core.NewRecord(users)
	u.SetEmail("buyer@example.com")
	u.SetPassword("password123")
	if err := app.Save(u); err != nil {
		t.Fatal(err)
	}
	skus, _ := app.FindCollectionByNameOrId(billing.SKUsCollection)
	for _, p := range []struct {
		key, kind, price string
		grants           string
	}{
		{"pro", "subscription", "sub_pro", `{"instances": 1}`},
		{"team", "subscription", "sub_team", `{"instances": 5, "seats": 1}`},
		{"lifetime", "order", "one_life", `{"instances": 2}`},
	} {
		r := core.NewRecord(skus)
		r.Set("key", p.key)
		r.Set("name", p.key)
		r.Set("kind", p.kind)
		for _, pr := range procs {
			if _, err := pr.SetSKU(t.Context(), paymentsv1.SKUPrice{SKU: p.key, Price: p.price, Sells: true}); err != nil {
				t.Fatal(err)
			}
		}
		r.Set("grants", json.RawMessage(p.grants))
		r.Set("active", true)
		if err := app.Save(r); err != nil {
			t.Fatal(err)
		}
	}
	return &env{app: app, b: billing.For(app), api: billingv1.Contract.Must(app), proc: procs[0], user: u,
		auth: extkit.Auth{Kind: "record", ID: u.Id, Collection: "users", RecordID: u.Id, Email: u.Email(), Via: "go"}}
}

func (e *env) webhook(t *testing.T, proc string, evs ...paymentsv1.Event) (billingv1.Ack, error) {
	t.Helper()
	raw, _ := json.Marshal(evs)
	h := http.Header{}
	h.Set("X-Sig", "ok")
	return e.api.Webhook(context.Background(), extkit.Auth{}, extkit.RawIn{
		Query: map[string][]string{"provider": {proc}}, Body: strings.NewReader(string(raw)), Header: h})
}

// a signed-in checkout ties the purchase to the buyer; the webhook (re-reading the subscription) writes the item and
// entitlements; events arriving again or out of order change nothing.
func TestCheckoutAndWebhook(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	var changes []*billingv1.ItemEvent
	billingv1.OnItemChanged(e.app).BindFunc(func(ev *billingv1.ItemEvent) error {
		changes = append(changes, ev)
		return ev.Next()
	})

	res, err := e.api.Checkout(ctx, e.auth, billingv1.CheckoutInput{SKU: "pro", Quantity: 3})
	if err != nil || !strings.HasPrefix(res.URL, "https://pay.example/") || res.Claim != "" || res.Processor != "fake" {
		t.Fatalf("checkout: %+v %v", res, err)
	}
	ref := strings.TrimPrefix(res.URL, "https://pay.example/")
	in := e.proc.checkouts[0]
	if in.Price != "sub_pro" || in.Quantity != 3 || in.Email != "buyer@example.com" || !in.Recurring || in.Metadata["owner"] != e.user.Id {
		t.Fatalf("processor got %+v", in)
	}

	renews := time.Now().Add(30 * 24 * time.Hour).UTC().Truncate(time.Second)
	e.proc.subs["s1"] = paymentsv1.Subscription{ID: "s1", Customer: "cus_1", Price: "sub_pro", Quantity: 3,
		Status: paymentsv1.Active, RenewsAt: &renews, Reference: ref}
	ack, err := e.webhook(t, "fake", paymentsv1.Event{ID: "ev1", Kind: paymentsv1.CheckoutCompleted, About: paymentsv1.Ref{Kind: "subscription", ID: "s1"}})
	if err != nil || ack.Applied != 1 {
		t.Fatalf("webhook: %+v %v", ack, err)
	}
	ent, err := e.api.Entitlements(ctx, e.auth, billingv1.OwnerRef{})
	if err != nil || ent.Totals["instances"] != 3 {
		t.Fatalf("entitlements: %+v %v", ent, err)
	}
	if len(changes) != 1 || changes[0].Before != nil || changes[0].EntitlementsAfter["instances"] != 3 || changes[0].EventKind != paymentsv1.CheckoutCompleted {
		t.Fatalf("hook: %+v", changes)
	}

	// the same event again, and an older one after a newer state: the item follows the processor, not the event
	e.proc.subs["s1"] = paymentsv1.Subscription{ID: "s1", Customer: "cus_1", Price: "sub_pro", Quantity: 2, Status: paymentsv1.Active}
	for range 2 {
		if _, err := e.webhook(t, "fake", paymentsv1.Event{ID: "ev1", Kind: paymentsv1.SubscriptionChanged, About: paymentsv1.Ref{Kind: "subscription", ID: "s1"}}); err != nil {
			t.Fatal(err)
		}
	}
	items, _ := e.api.Items(ctx, e.auth, billingv1.OwnerRef{})
	if len(items.Items) != 1 || items.Items[0].Quantity != 2 || items.Items[0].Customer != "cus_1" || !items.Items[0].Active {
		t.Fatalf("items: %+v", items)
	}
	co, _ := e.app.FindRecordById(billing.CheckoutsCollection, ref)
	if co.GetString("status") != "completed" || co.GetString("item") != items.Items[0].ID {
		t.Fatalf("checkout record: %v", co)
	}
	if n, _ := e.app.CountRecords(billing.EventsCollection); n != 3 {
		t.Fatalf("logged %d events", n)
	}
}

// the app's own Go code may start a checkout with a trial, its own metadata and an off-sale SKU (moving a customer
// from another processor); the same input over the wire carries none of it
func TestCheckoutServerOptions(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	pro, _ := e.app.FindFirstRecordByData(billing.SKUsCollection, "key", "pro")
	pro.Set("active", false)
	if err := e.app.Save(pro); err != nil {
		t.Fatal(err)
	}
	if _, err := e.api.Checkout(ctx, e.auth, billingv1.CheckoutInput{SKU: "pro"}); !errors.Is(err, billingv1.ErrUnknownSKU) {
		t.Fatalf("off-sale SKU sold: %v", err)
	}

	var wire billingv1.CheckoutInput
	if err := json.Unmarshal([]byte(`{"sku":"pro","server":{"trialDays":365,"allowOffSalePurchase":true},"Server":{"TrialDays":365,"AllowOffSalePurchase":true}}`), &wire); err != nil {
		t.Fatal(err)
	}
	if wire.Server.TrialDays != 0 || wire.Server.AllowOffSalePurchase {
		t.Fatalf("the wire set server options: %+v", wire.Server)
	}

	_, err := e.api.Checkout(ctx, e.auth, billingv1.CheckoutInput{SKU: "pro", Quantity: 2, Server: billingv1.CheckoutServer{
		TrialDays: 20, FirstChargeAt: time.Unix(1798106400, 0), AllowOffSalePurchase: true, Metadata: map[string]string{"ls_subscription_id": "123", "checkout": "spoofed"}}})
	if err != nil {
		t.Fatal(err)
	}
	in := e.proc.checkouts[0]
	if in.TrialDays != 20 || in.FirstChargeAt.Unix() != 1798106400 || in.Quantity != 2 || in.Metadata["ls_subscription_id"] != "123" || in.Metadata["checkout"] != in.Reference {
		t.Fatalf("processor got %+v", in)
	}
}

func TestBadSignatureAndUnknownProcessor(t *testing.T) {
	e := setup(t)
	_, err := e.api.Webhook(context.Background(), extkit.Auth{}, extkit.RawIn{
		Query: map[string][]string{"provider": {"fake"}}, Body: strings.NewReader("[]"), Header: http.Header{}})
	if !errors.Is(err, paymentsv1.ErrBadSignature) {
		t.Fatalf("bad signature: %v", err)
	}
	if _, err := e.webhook(t, "nope"); err == nil {
		t.Fatal("unknown processor accepted")
	}
}

// an event for a price no SKU sells (an old plan) is acknowledged and logged, not retried
func TestUnknownPriceIgnored(t *testing.T) {
	e := setup(t)
	e.proc.subs["old"] = paymentsv1.Subscription{ID: "old", Price: "founders", Status: paymentsv1.Active,
		Metadata: map[string]string{"owner": e.user.Id, "owner_collection": "users"}}
	ack, err := e.webhook(t, "fake", paymentsv1.Event{ID: "x", Kind: paymentsv1.SubscriptionChanged, About: paymentsv1.Ref{Kind: "subscription", ID: "old"}})
	if err != nil || ack.Applied != 0 {
		t.Fatalf("%+v %v", ack, err)
	}
	ev, _ := e.app.FindFirstRecordByData(billing.EventsCollection, "event_id", "x")
	if ev == nil || !strings.Contains(ev.GetString("result"), "no SKU") {
		t.Fatalf("log: %v", ev)
	}
}

// a purchase made outside Billing (a migration tool's subscription: no checkout, no owner, a price no SKU sells) is
// placed by the app's OnUnmatched handler, and its later events update that item
func TestUnmatchedPlacedByApp(t *testing.T) {
	e := setup(t)
	e.proc.subs["mig"] = paymentsv1.Subscription{ID: "mig", Customer: "cus_m", Email: "buyer@example.com", Price: "price_migrated",
		Quantity: 1, Status: paymentsv1.Active, Metadata: map[string]string{"from": "ls"}}
	ev := paymentsv1.Event{ID: "m1", Kind: paymentsv1.SubscriptionChanged, About: paymentsv1.Ref{Kind: "subscription", ID: "mig"}}

	// no handler: skipped as before
	if ack, err := e.webhook(t, "fake", ev); err != nil || ack.Applied != 0 {
		t.Fatalf("no handler: %+v %v", ack, err)
	}

	var asked []billingv1.UnmatchedEvent
	billingv1.OnUnmatched(e.app).BindFunc(func(u *billingv1.UnmatchedEvent) error {
		asked = append(asked, *u) // as Billing raised it
		if u.Metadata["from"] == "ls" && u.Email == "buyer@example.com" {
			u.SKU, u.OwnerCollection, u.Owner, u.Note = "pro", "users", e.user.Id, "moved from ls 42"
		}
		return u.Next()
	})
	ev.ID = "m2"
	if ack, err := e.webhook(t, "fake", ev); err != nil || ack.Applied != 1 {
		t.Fatalf("handler: %+v %v", ack, err)
	}
	if len(asked) != 1 || asked[0].SKU != "" || asked[0].Price != "price_migrated" || asked[0].Processor != "fake" {
		t.Fatalf("event: %+v", asked)
	}
	items, _ := e.api.Items(context.Background(), e.auth, billingv1.OwnerRef{})
	if len(items.Items) != 1 || items.Items[0].SKU != "pro" || items.Items[0].Owner != e.user.Id || items.Items[0].Note != "moved from ls 42" {
		t.Fatalf("item: %+v", items.Items)
	}

	// a later event finds the item: no second ask, the SKU stays
	e.proc.subs["mig"] = paymentsv1.Subscription{ID: "mig", Customer: "cus_m", Price: "price_migrated", Quantity: 2,
		Status: paymentsv1.Active}
	ev.ID = "m3"
	if _, err := e.webhook(t, "fake", ev); err != nil {
		t.Fatal(err)
	}
	items, _ = e.api.Items(context.Background(), e.auth, billingv1.OwnerRef{})
	if len(asked) != 1 || items.Items[0].SKU != "pro" || items.Items[0].Quantity != 2 {
		t.Fatalf("update: %d asks, %+v", len(asked), items.Items)
	}
}

// pay first: a signed-out checkout returns a claim; the purchase finds the owner by email, or waits for one until the
// app's OnOwnerNeeded makes it
func TestPayFirst(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	if _, err := e.api.Checkout(ctx, extkit.Auth{}, billingv1.CheckoutInput{SKU: "pro"}); !errors.Is(err, billingv1.ErrSignIn) {
		t.Fatalf("signed out with pay first off: %v", err)
	}
	s, _ := e.b.Settings()
	s.PayFirst = true
	if err := e.b.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	var guests []*billingv1.GuestEvent
	billingv1.OnGuestPurchase(e.app).BindFunc(func(g *billingv1.GuestEvent) error {
		guests = append(guests, g)
		return g.Next()
	})

	// an email with an account goes to that account
	res, err := e.api.Checkout(ctx, extkit.Auth{}, billingv1.CheckoutInput{SKU: "lifetime"})
	if err != nil || res.Claim == "" {
		t.Fatalf("guest checkout: %+v %v", res, err)
	}
	e.proc.orders["o1"] = paymentsv1.Order{ID: "o1", Customer: "cus_g", Email: "Buyer@Example.com", Price: "one_life", Quantity: 1,
		Status: paymentsv1.Paid, Reference: strings.TrimPrefix(res.URL, "https://pay.example/")}
	if _, err := e.webhook(t, "fake", paymentsv1.Event{ID: "o", Kind: paymentsv1.CheckoutCompleted, About: paymentsv1.Ref{Kind: "order", ID: "o1"}}); err != nil {
		t.Fatal(err)
	}
	if n, _ := e.b.Entitlement(e.user.Collection().Id, e.user.Id, "instances"); n != 2 {
		t.Fatalf("existing account got %d", n)
	}
	if len(guests) != 1 || guests[0].Created || guests[0].Item.Owner != e.user.Id || guests[0].Checkout == "" {
		t.Fatalf("guest event: %+v", guests)
	}

	// a new email with no OnOwnerNeeded handler: nothing is created and the purchase waits
	res, _ = e.api.Checkout(ctx, extkit.Auth{}, billingv1.CheckoutInput{SKU: "pro"})
	e.proc.subs["s9"] = paymentsv1.Subscription{ID: "s9", Customer: "cus_n", Email: "new@example.com", Price: "sub_pro", Quantity: 1,
		Status: paymentsv1.Active, Reference: strings.TrimPrefix(res.URL, "https://pay.example/")}
	newEvent := paymentsv1.Event{ID: "n", Kind: paymentsv1.CheckoutCompleted, About: paymentsv1.Ref{Kind: "subscription", ID: "s9"}}
	if _, err := e.webhook(t, "fake", newEvent); err != nil {
		t.Fatal(err)
	}
	if _, err := e.app.FindAuthRecordByEmail("users", "new@example.com"); err == nil || len(guests) != 1 {
		t.Fatalf("owner created without a handler: %v %+v", err, guests)
	}

	// the app's handler makes the account, in the purchase's transaction
	var asked *billingv1.OwnerEvent
	billingv1.OnOwnerNeeded(e.app).BindFunc(func(o *billingv1.OwnerEvent) error {
		asked = o
		u := core.NewRecord(o.Collection)
		u.SetEmail(o.Email)
		u.SetRandomPassword()
		u.Set("name", "made by the app")
		if err := o.App.Save(u); err != nil {
			return err
		}
		o.Owner = u.Id
		return o.Next()
	})
	if _, err := e.webhook(t, "fake", newEvent); err != nil {
		t.Fatal(err)
	}
	nu, err := e.app.FindAuthRecordByEmail("users", "new@example.com")
	if err != nil || nu.GetString("name") != "made by the app" || asked.Checkout == "" || asked.Email != "new@example.com" {
		t.Fatalf("handler's owner: %v %+v", err, asked)
	}
	if len(guests) != 2 || !guests[1].Created || guests[1].Item.Owner != nu.Id {
		t.Fatalf("guest event after the handler: %+v", guests)
	}
}

// owners act on their own items only; actions write what the processor returns
func TestOwnerActions(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	e.proc.subs["s1"] = paymentsv1.Subscription{ID: "s1", Customer: "cus_1", Price: "sub_pro", Quantity: 1, Status: paymentsv1.Active,
		Metadata: map[string]string{"owner": e.user.Id, "owner_collection": "users"}}
	if _, err := e.webhook(t, "fake", paymentsv1.Event{Kind: paymentsv1.SubscriptionChanged, About: paymentsv1.Ref{Kind: "subscription", ID: "s1"}}); err != nil {
		t.Fatal(err)
	}
	items, _ := e.api.Items(ctx, e.auth, billingv1.OwnerRef{})
	id := items.Items[0].ID

	it, err := e.api.Quantity(ctx, e.auth, billingv1.QuantityInput{Item: id, Quantity: 4})
	if err != nil || it.Quantity != 4 {
		t.Fatalf("quantity: %+v %v", it, err)
	}
	it, err = e.api.Plan(ctx, e.auth, billingv1.PlanInput{Item: id, SKU: "team"})
	if err != nil || it.SKU != "team" {
		t.Fatalf("plan: %+v %v", it, err)
	}
	if ent, _ := e.api.Entitlements(ctx, e.auth, billingv1.OwnerRef{}); ent.Totals["instances"] != 20 || ent.Totals["seats"] != 4 {
		t.Fatalf("team ×4: %+v", ent.Totals)
	}
	it, err = e.api.Cancel(ctx, e.auth, billingv1.CancelInput{Item: id, AtPeriodEnd: true})
	if err != nil || it.Status != paymentsv1.Cancelling || !it.Active {
		t.Fatalf("cancel at period end: %+v %v", it, err)
	}
	it, err = e.api.Resume(ctx, e.auth, billingv1.ItemRef{Item: id})
	if err != nil || it.Status != paymentsv1.Active {
		t.Fatalf("resume: %+v %v", it, err)
	}
	if l, err := e.api.Portal(ctx, e.auth, billingv1.PortalInput{}); err != nil || l.URL != "https://portal.example/cus_1" {
		t.Fatalf("portal: %+v %v", l, err)
	}

	// someone else
	users, _ := e.app.FindCollectionByNameOrId("users")
	other := core.NewRecord(users)
	other.SetEmail("other@example.com")
	other.SetPassword("password123")
	_ = e.app.Save(other)
	oa := extkit.Auth{Kind: "record", Collection: "users", RecordID: other.Id}
	if _, err := e.api.Cancel(ctx, oa, billingv1.CancelInput{Item: id}); !errors.Is(err, billingv1.ErrNotOwner) {
		t.Fatalf("other's cancel: %v", err)
	}
	if _, err := e.api.Items(ctx, oa, billingv1.OwnerRef{Owner: e.user.Id}); !errors.Is(err, billingv1.ErrNotOwner) {
		t.Fatalf("other's items: %v", err)
	}
	// a superuser acts on anyone's
	if got, err := e.api.Items(ctx, extkit.Internal, billingv1.OwnerRef{Owner: e.user.Id}); err != nil || len(got.Items) != 1 {
		t.Fatalf("superuser items: %+v %v", got, err)
	}
	if r, err := e.api.Refund(ctx, extkit.Internal, billingv1.RefundInput{Item: id}); err != nil || r.Status != "pending" {
		t.Fatalf("refund: %+v %v", r, err)
	}
	// owners hold billing on their own data, not billing:refunds or billing:admin
	if _, err := e.api.Refund(ctx, e.auth, billingv1.RefundInput{Item: id}); !forbidden(err) {
		t.Fatalf("owner's refund: %v", err)
	}
	if _, err := e.api.Grant(ctx, e.auth, billingv1.GrantInput{Owner: e.user.Id, SKU: "team", Quantity: 1}); !forbidden(err) {
		t.Fatalf("owner's grant to themselves: %v", err)
	}
	// a superuser token scoped to something else reaches nobody's billing (the hole the access model closed)
	kvTok := extkit.Auth{Kind: "token", Collection: core.CollectionNameSuperusers, RecordID: "su", Scopes: []string{"kv"}}
	if _, err := e.api.Items(ctx, kvTok, billingv1.OwnerRef{Owner: e.user.Id}); !forbidden(err) {
		t.Fatalf("kv token's items: %v", err)
	}
	if _, err := e.api.Cancel(ctx, kvTok, billingv1.CancelInput{Item: id}); !forbidden(err) {
		t.Fatalf("kv token's cancel: %v", err)
	}
	// with billing's read half it reads anyone's (a superuser's grant reaches every owner), and still can't write
	readTok := kvTok
	readTok.Scopes = []string{"billing:read"}
	if got, err := e.api.Items(ctx, readTok, billingv1.OwnerRef{Owner: e.user.Id}); err != nil || len(got.Items) != 1 {
		t.Fatalf("billing:read token's items: %+v %v", got, err)
	}
	if _, err := e.api.Cancel(ctx, readTok, billingv1.CancelInput{Item: id}); !forbidden(err) {
		t.Fatalf("billing:read token's cancel: %v", err)
	}
}

func forbidden(err error) bool {
	var xe *extkit.Error
	return errors.As(err, &xe) && xe.Code == "forbidden"
}

// manual grants count until revoked or their end
func TestGrantRevoke(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	it, err := e.api.Grant(ctx, extkit.Internal, billingv1.GrantInput{Owner: e.user.Id, SKU: "team", Quantity: 2, Note: "comp"})
	if err != nil || !it.Active || it.Kind != "manual" {
		t.Fatalf("grant: %+v %v", it, err)
	}
	if ent, _ := e.api.Entitlements(ctx, e.auth, billingv1.OwnerRef{}); ent.Totals["instances"] != 10 {
		t.Fatalf("granted: %+v", ent)
	}
	past := time.Now().Add(-time.Hour)
	if it2, _ := e.api.Grant(ctx, extkit.Internal, billingv1.GrantInput{Owner: e.user.Id, SKU: "pro", EndsAt: &past}); it2.Active {
		t.Fatalf("an ended grant is active: %+v", it2)
	}
	if it, err = e.api.Revoke(ctx, extkit.Internal, billingv1.ItemRef{Item: it.ID}); err != nil || it.Active {
		t.Fatalf("revoke: %+v %v", it, err)
	}
	if ent, _ := e.api.Entitlements(ctx, e.auth, billingv1.OwnerRef{}); ent.Totals["instances"] != 0 {
		t.Fatalf("after revoke: %+v", ent)
	}
}

// a processor whose checkout needs a page gets it served from billing's pay operation
func TestCheckoutPage(t *testing.T) {
	p := newFake("paddleish")
	p.page = true
	e := setup(t, p)
	res, err := e.api.Checkout(context.Background(), e.auth, billingv1.CheckoutInput{SKU: "pro"})
	if err != nil || !strings.Contains(res.URL, "/api/_c/billing/v1/pay?checkout=") {
		t.Fatalf("checkout: %+v %v", res, err)
	}
	id := res.URL[strings.Index(res.URL, "checkout=")+len("checkout="):]
	out, err := e.api.Pay(context.Background(), extkit.Auth{}, billingv1.PayInput{Checkout: id})
	body, _ := io.ReadAll(out.Body)
	if err != nil || !strings.Contains(string(body), "PAY "+id) {
		t.Fatalf("pay page: %q %v", body, err)
	}
}

// with two processors installed, checkouts go to the chosen one and items from the other keep counting
func TestTwoProcessors(t *testing.T) {
	a, b := newFake("old"), newFake("new")
	e := setup(t, a, b)
	ctx := context.Background()
	if _, err := e.api.Checkout(ctx, e.auth, billingv1.CheckoutInput{SKU: "pro"}); err == nil {
		t.Fatal("two processors and none chosen should refuse")
	}
	s, _ := e.b.Settings()
	s.CheckoutProcessor = "new"
	if err := e.b.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if res, err := e.api.Checkout(ctx, e.auth, billingv1.CheckoutInput{SKU: "pro"}); err != nil || res.Processor != "new" || len(b.checkouts) != 1 {
		t.Fatalf("checkout: %+v %v", res, err)
	}
	a.subs["s"] = paymentsv1.Subscription{ID: "s", Price: "sub_pro", Quantity: 1, Status: paymentsv1.Active,
		Metadata: map[string]string{"owner": e.user.Id, "owner_collection": "users"}}
	if _, err := e.webhook(t, "old", paymentsv1.Event{Kind: paymentsv1.PaymentSucceeded, About: paymentsv1.Ref{Kind: "subscription", ID: "s"}}); err != nil {
		t.Fatal(err)
	}
	if n, _ := e.b.Entitlement(e.user.Collection().Id, e.user.Id, "instances"); n != 1 {
		t.Fatalf("old processor's item: %d", n)
	}
	list, err := e.api.Processors(ctx, extkit.Internal)
	if err != nil || list.Checkout != "new" || len(list.Processors) != 2 || !strings.Contains(list.Processors[0].WebhookURL, "webhook?provider=") {
		t.Fatalf("processors: %+v %v", list, err)
	}
	// the webhook URL shows on the settings page of the one that has one
	if err := e.app.OnBootstrap().Trigger(&core.BootstrapEvent{App: e.app}, func(*core.BootstrapEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	section, _ := settingsv1.SectionOf(e.app, billing.Name)
	n, err := section.(settingsv1.Noticer).Notices(ctx)
	if err != nil || len(n) != 1 || n[0].Page != settingsv1.PageOf("new") || !strings.HasSuffix(n[0].Copy, "webhook?provider=new") {
		t.Fatalf("notices: %+v %v", n, err)
	}
}

// reconcile re-reads items and fixes drift; a dry run only reports
func TestReconcile(t *testing.T) {
	e := setup(t)
	e.proc.subs["s1"] = paymentsv1.Subscription{ID: "s1", Price: "sub_pro", Quantity: 1, Status: paymentsv1.Active,
		Metadata: map[string]string{"owner": e.user.Id, "owner_collection": "users"}}
	if _, err := e.webhook(t, "fake", paymentsv1.Event{Kind: paymentsv1.SubscriptionChanged, About: paymentsv1.Ref{Kind: "subscription", ID: "s1"}}); err != nil {
		t.Fatal(err)
	}
	e.proc.subs["s1"] = paymentsv1.Subscription{ID: "s1", Price: "sub_pro", Quantity: 1, Status: paymentsv1.Ended}
	res, err := e.b.Reconcile(true)
	if err != nil || res.Checked != 1 || len(res.Changed) != 1 {
		t.Fatalf("dry run: %+v %v", res, err)
	}
	if n, _ := e.b.Entitlement(e.user.Collection().Id, e.user.Id, "instances"); n != 1 {
		t.Fatal("dry run changed the item")
	}
	if _, err := e.b.Reconcile(false); err != nil {
		t.Fatal(err)
	}
	if n, _ := e.b.Entitlement(e.user.Collection().Id, e.user.Id, "instances"); n != 0 {
		t.Fatalf("after reconcile: %d", n)
	}
}

// Webhook URLs start with the app's API URL. An address Billing used to keep itself moves there when the app serves.
func TestAPIURL(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	app.Settings().Meta.AppURL = "https://site.test"
	if _, err := extkit.Setup(app, []extkit.Extension{access.New(), apiurl.New(), fakeExt{[]*fakeProc{newFake("fake")}}, billing.New(billing.Config{})}, nil, nil); err != nil {
		t.Fatal(err)
	}
	webhook := func(base string) {
		t.Helper()
		l, err := billingv1.Contract.Must(app).Processors(t.Context(), extkit.Auth{Kind: "superuser"})
		if err != nil || len(l.Processors) != 1 || !strings.HasPrefix(l.Processors[0].WebhookURL, base+"/api/") {
			t.Fatalf("want %s: %+v %v", base, l, err)
		}
	}
	webhook("https://site.test")
	if err := kvv1.Set(app, "_billing/settings", map[string]any{"apiUrl": "https://api.test", "payFirst": true}); err != nil {
		t.Fatal(err)
	}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.OnServe().Trigger(&core.ServeEvent{App: app, Router: r}, func(*core.ServeEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var stored map[string]any
	if _, err := kvv1.Get(app, "_billing/settings", &stored); err != nil || stored["apiUrl"] != nil || stored["payFirst"] != true {
		t.Fatalf("billing's settings: %v %v", stored, err)
	}
	if u, err := apiurlv1.Get(app); err != nil || u != "https://api.test" {
		t.Fatalf("the app's: %q %v", u, err)
	}
	webhook("https://api.test")
}
