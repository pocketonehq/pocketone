package billing_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/access"
	"pocketone.dev/ext/billing"
	billingv1 "pocketone.dev/ext/contracts/billing/v1"
	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

// listed is a fake whose prices are in a collection, like the real processors'. down makes every call to it fail, and
// off is one without its keys.
type listed struct {
	*fakeProc
	table     paymentsv1.SKUTable
	down, off bool
}

func (p *listed) PriceFor(ctx context.Context, in paymentsv1.SKURef) (paymentsv1.PriceRef, error) {
	return p.table.PriceFor(ctx, in)
}
func (p *listed) SKUFor(ctx context.Context, in paymentsv1.PriceRef) (paymentsv1.SKURef, error) {
	return p.table.SKUFor(ctx, in)
}
func (p *listed) SKUs(ctx context.Context) (paymentsv1.SKUList, error) { return p.table.SKUs(ctx) }
func (p *listed) SetSKU(ctx context.Context, in paymentsv1.SKUPrice) (paymentsv1.SKUPrice, error) {
	return p.table.SetSKU(ctx, in)
}

func (p *listed) Info(ctx context.Context) (paymentsv1.Info, error) {
	info, err := p.fakeProc.Info(ctx)
	info.Configured = !p.off
	return info, err
}

func (p *listed) Cancel(ctx context.Context, in paymentsv1.CancelInput) (paymentsv1.Subscription, error) {
	if p.down {
		return paymentsv1.Subscription{}, errors.New("fake: <down>")
	}
	return p.fakeProc.Cancel(ctx, in)
}

func (p *listed) Name() string              { return p.name }
func (*listed) Contracts() extkit.Contracts { return fakeExt{}.Contracts() }
func (p *listed) Register(app core.App, _ extkit.Config) error {
	p.table = paymentsv1.SKUTable{App: app, Spec: paymentsv1.SKUTableSpec{Processor: p.name, Collection: "_" + p.name + "_skus", ID: "pbc_" + p.name + "_skus",
		PriceField: "price_id", PriceHelp: "The price id (sub_...)."}}
	paymentsv1.Contract.Provide(app, p)
	return nil
}

// start adds what the extensions add when the app starts, which the test app already did, and the processors' prices.
func start(t *testing.T, s *superdashtest.Site, procs ...*listed) {
	t.Helper()
	if err := s.App.OnBootstrap().Trigger(&core.BootstrapEvent{App: s.App}, func(*core.BootstrapEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for _, p := range procs {
		if err := paymentsv1.CreateSKUTable(s.App, p.table.Spec); err != nil {
			t.Fatal(err)
		}
	}
}

type dash struct {
	*superdashtest.Site
	t     *testing.T
	proc  *listed
	super func(*http.Request)
	buyer *core.Record
	at    string // the buyer's page
}

// newDash is an app with Billing's pages, two SKUs, and a buyer with a subscription at the fake processor.
func newDash(t *testing.T) *dash {
	t.Helper()
	p := &listed{fakeProc: newFake("fake")}
	s := superdashtest.New(t, nil, kv.New(), access.New(), settings.New(), p, billing.New(billing.Config{}))
	start(t, s, p)
	s.Add(billing.SKUsCollection, map[string]any{"key": "pro", "name": "Pro <1>", "kind": "subscription", "grants": map[string]int{"instances": 1}, "active": true})
	s.Add(billing.SKUsCollection, map[string]any{"key": "lifetime", "kind": "order", "grants": map[string]int{"instances": 2}})
	for _, pr := range []paymentsv1.SKUPrice{{SKU: "pro", Price: "sub_pro", Sells: true}, {SKU: "lifetime", Price: "sub_wrong", Sells: true}} {
		if _, err := p.SetSKU(t.Context(), pr); err != nil {
			t.Fatal(err)
		}
	}
	buyer := s.Add("users", map[string]any{"email": "buyer@example.com", "password": "1234567890", "tokenKey": strings.Repeat("k", 40)})
	d := &dash{Site: s, t: t, proc: p, super: s.SignedIn(devusers.SuperuserEmail), buyer: buyer,
		at: "/_/billing/customers/" + buyer.Collection().Id + "/" + buyer.Id}
	renews := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	p.subs["s1"] = paymentsv1.Subscription{ID: "s1", Customer: "cus_1", Email: "buyer@example.com", Price: "sub_pro", Quantity: 3,
		Status: paymentsv1.Active, RenewsAt: &renews, Metadata: map[string]string{"owner": buyer.Id, "owner_collection": "users"}}
	if n, err := d.event("s1"); err != nil || n != 1 {
		t.Fatalf("webhook: %d %v", n, err)
	}
	return d
}

// event is the processor telling the app that a subscription changed.
func (d *dash) event(sub string) (int, error) {
	return billing.For(d.App).Apply(context.Background(), d.proc, []paymentsv1.Event{{ID: "ev_" + sub, Type: "fake.changed",
		Kind: paymentsv1.SubscriptionChanged, About: paymentsv1.Ref{Kind: paymentsv1.KindSubscription, ID: sub}}})
}

func (d *dash) items() []billingv1.Item {
	d.t.Helper()
	items, err := billing.For(d.App).Items(d.buyer.Collection().Id, d.buyer.Id)
	if err != nil {
		d.t.Fatal(err)
	}
	return items
}

func (d *dash) instances() int {
	d.t.Helper()
	n, err := billing.For(d.App).Entitlement(d.buyer.Collection().Id, d.buyer.Id, "instances")
	if err != nil {
		d.t.Fatal(err)
	}
	return n
}

func (d *dash) post(path string, v url.Values) *http.Response { return d.Do("POST", path, v, d.super) }

func TestSuperdashOverview(t *testing.T) {
	t.Parallel()
	d := newDash(t)
	if _, err := d.event("gone"); err == nil {
		t.Fatal("an unknown subscription was read")
	}
	d.Page("/_/billing/", d.super, 200, []string{`<a href="/_/billing/customers?status=active">Active</a></span><strong>1</strong>`,
		"Needs attention", `<a href="/_/billing/events?errors=on">Webhook errors this week</a>`, "no such subscription", `href="` + d.at + `">buyer@example.com</a>`},
		[]string{"Past due", "Trialing", "billing-steps", "check out yet"})

	// what's wrong is only there when something is
	d.proc.subs["s1"] = paymentsv1.Subscription{ID: "s1", Price: "sub_pro", Quantity: 1, Status: paymentsv1.PastDue}
	if _, err := d.event("s1"); err != nil {
		t.Fatal(err)
	}
	d.Page("/_/billing/", d.super, 200, []string{`<a href="/_/billing/customers?status=past_due">Past due</a>`}, nil)

	// with sales, a processor that lost its keys is one line and not the whole page
	d.proc.off = true
	d.Page("/_/billing/", d.super, 200, []string{"New customers can&#39;t check out yet", `<a href="/_/billing/settings">connect a payment processor</a>`, "Latest changes"}, []string{"billing-steps"})
	d.proc.off = false
	user := d.SignedIn(devusers.UserEmail)
	for _, p := range []string{"", "customers", "customers/grant", "skus", "skus/new", "events", "settings", "settings/reconcile"} {
		d.Page("/_/billing/"+p, user, 404, nil, []string{"buyer@example.com"})
	}
	d.Page(d.at, user, 404, nil, []string{"buyer@example.com"})
}

// an app with nothing sold, no processor and no settings extension
func TestSuperdashEmpty(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil, kv.New(), access.New(), billing.New(billing.Config{}))
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page("/_/billing/", super, 200, []string{"Connect a payment processor", "Add a processor extension", "Add something to sell"}, []string{"Choose which one", "Latest changes", "Needs attention"})
	s.Page("/_/billing/customers", super, 200, []string{"Nobody has bought anything yet."}, []string{`role="search"`, "Grant a SKU"})
	s.Page("/_/billing/customers?q=x", super, 200, []string{"No customers match."}, nil)
	s.Page("/_/billing/customers/grant", super, 404, nil, nil)
	s.Page("/_/billing/skus", super, 200, []string{"Nothing to sell yet."}, []string{"prices.js"})
	s.Page("/_/billing/skus/new", super, 200, []string{"Connect one"}, nil)
	s.Page("/_/billing/events", super, 200, []string{"Nothing here yet."}, []string{`role="search"`, "Errors ("})
	s.Page("/_/billing/settings", super, 200, []string{"No payment processor is installed.", "Settings need the Settings extension"}, []string{"<fieldset"})
	s.Add(billing.SKUsCollection, map[string]any{"key": "pro", "kind": "subscription"})
	s.Page("/_/billing/skus", super, 200, []string{">pro</a>", "Not on sale"}, []string{"New price"})
}

// The steps before the first sale, one after the other.
func TestSuperdashSetup(t *testing.T) {
	t.Parallel()
	a, b := &listed{fakeProc: newFake("fake"), off: true}, &listed{fakeProc: newFake("new"), off: true}
	s := superdashtest.New(t, nil, kv.New(), access.New(), settings.New(), named{a, "one"}, named{b, "two"}, billing.New(billing.Config{}))
	start(t, s, a, b)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at, conf = "/_/billing/", "/_/billing/settings"
	current := func(title string, finished int) {
		t.Helper()
		page := s.Page(at, super, 200, nil, nil)
		_, now, _ := strings.Cut(page, `aria-current="step"`)
		if now, _, _ = strings.Cut(now, "</li>"); !strings.Contains(now, title) || strings.Count(page, `class="finished"`) != finished {
			t.Fatalf("want %q after %d steps in\n%s", title, finished, page)
		}
	}
	current("Connect a payment processor", 0)
	s.Page(conf, super, 200, []string{`href="/_/new/" aria-label="Connect Fake"`, "webhook?provider=fake", "Not connected", "None: nobody can check out"}, []string{"Takes checkouts"})
	b.off = false
	current("Choose which one takes checkouts", 1)
	s.Page(conf, super, 200, []string{`<span class="badge ok">Connected</span> <span class="badge warn">Test mode</span>`, "Fake (not connected)"}, []string{"aria-label=\"Connect"})
	s.Saved(s.Do("POST", conf, s.Form(conf, super).With("checkoutProcessor", "new"), super))
	current("Add something to sell", 2)
	s.Add(billing.SKUsCollection, map[string]any{"key": "pro", "kind": "subscription", "active": true})
	current("Give your SKU a price", 2)
	if _, err := b.SetSKU(t.Context(), paymentsv1.SKUPrice{SKU: "pro", Price: "sub_1", Sells: true}); err != nil {
		t.Fatal(err)
	}
	s.Page(at, super, 200, []string{"Nobody has bought anything yet.", "Everything is set up."}, []string{"billing-steps"})
}

// named is a second fake extension beside the first.
type named struct {
	*listed
	name string
}

func (n named) Name() string { return n.name }

func TestSuperdashCustomers(t *testing.T) {
	t.Parallel()
	d := newDash(t)
	link := `href="` + d.at + `">buyer@example.com</a>`
	for query, found := range map[string]bool{"": true, "?q=BUYER": true, "?q=s1": true, "?q=cus_1": true, "?q=" + d.buyer.Id: true,
		"?status=active": true, "?status=ended": false, "?q=cus_1&status=active": true, "?q=pro": true, "?q=%27%7C%7C1%3D1": false, "?q=nobody": false} {
		has, not := []string{link}, []string(nil)
		if !found {
			has, not = []string{"No customers match."}, has
		}
		d.Page("/_/billing/customers"+query, d.super, 200, has, not)
	}
	// someone with nothing yet is found too, to give them something
	d.Page("/_/billing/customers?q="+devusers.UserEmail, d.super, 200, []string{"<h2>Accounts that have bought nothing</h2>", ">" + devusers.UserEmail + "</a>"}, []string{"No customers match."})
	d.Page("/_/billing/customers?q=buyer", d.super, 200, []string{link}, []string{"bought nothing"})

	d.Page(d.at, d.super, 200, []string{"<span>instances</span> <strong>3</strong>", "Cancel at period end", "Cancel now", "Change quantity", "Sync", "Refund", `>2030-01-02</td>`, `data-panel="small"`,
		`href="/_/collections/` + d.buyer.Collection().Id + "/records/" + d.buyer.Id + `"`}, []string{">Resume<", ">Revoke<"})
	d.Page("/_/billing/customers/users/nobody", d.super, 404, nil, nil)
	d.Page("/_/billing/customers/nothing/nobody", d.super, 404, nil, nil)
	if to := d.Do("GET", "/_/billing/items/"+d.items()[0].ID, nil, d.super).Header.Get("Location"); to != d.at {
		t.Errorf("an item's address goes to %q", to)
	}

	// a deleted account's items are still there
	if err := d.App.Delete(d.buyer); err != nil {
		t.Fatal(err)
	}
	d.Page(d.at, d.super, 200, []string{"This account was deleted", "Cancel now"}, []string{"Grant a SKU", "Open the account"})

	// a grant has no email, so the list has the account's
	user, err := d.App.FindAuthRecordByEmail("users", devusers.UserEmail)
	if err != nil {
		t.Fatal(err)
	}
	theirs := "/_/billing/customers/" + user.Collection().Id + "/" + user.Id
	d.Page(theirs, d.super, 200, []string{"They have bought nothing yet.", "Grant a SKU"}, []string{"<table"})
	const grant = "/_/billing/customers/grant"
	d.Refused(d.post(grant, d.Form(grant, d.super).With("account", "nobody", "sku", "pro")), "No account has this email or id.")
	page := d.Body(d.post(grant, d.Form(grant, d.super).With("account", devusers.UserEmail, "sku", "pro")))
	if !strings.Contains(page, "They get instances 1 until you revoke it.") {
		t.Fatalf("it didn't ask first:\n%s", page)
	}
	if to := d.post(grant, superdashtest.ReadForm(t, page).With("step", "grant")).Header.Get("Location"); to != theirs {
		t.Fatalf("granted, and went to %q", to)
	}
	d.Page("/_/billing/customers", d.super, 200, []string{`href="` + theirs + `">` + devusers.UserEmail + "</a>", "Granted by hand"}, nil)
	d.Page("/_/billing/customers?q="+devusers.UserEmail, d.super, 200, []string{"Granted by hand"}, []string{"bought nothing"})
}

func TestSuperdashActions(t *testing.T) {
	t.Parallel()
	d := newDash(t)
	id := d.items()[0].ID
	action := func(name string) string { return d.at + "/" + name + "?item=" + id }
	is := func(status string, quantity, instances int) {
		t.Helper()
		if it := d.items()[0]; it.Status != status || it.Quantity != quantity || d.instances() != instances {
			t.Fatalf("%s ×%d with %d instances, want %s ×%d with %d", it.Status, it.Quantity, d.instances(), status, quantity, instances)
		}
	}

	d.Page(action("nope"), d.super, 404, nil, nil)
	d.Page(action("constructor"), d.super, 404, nil, nil)
	d.Page(d.at+"/cancel?item=nope", d.super, 404, nil, nil)
	d.Page(action("resume"), d.super, 409, []string{"This item changed"}, nil)

	// opening a page only asks
	d.Page(action("cancel"), d.super, 200, []string{"buyer@example.com loses instances 3 right away", "Fake ends the subscription now"}, nil)
	d.Page(action("cancel-later"), d.super, 200, []string{"until the paid period ends on 2030-01-02 03:04:05 UTC"}, nil)
	d.Page(action("quantity"), d.super, 200, []string{"The difference is charged or credited now.", `value="3"`}, nil)
	is("active", 3, 3)

	d.proc.down = true
	d.Refused(d.post(action("cancel"), nil), "fake: &lt;down&gt;")
	d.proc.down = false
	is("active", 3, 3)

	page := d.Refused(d.post(action("quantity"), url.Values{"quantity": {"1.5"}}), "whole number")
	if !strings.Contains(page, `value="1.5"`) {
		t.Error("the quantity typed was lost")
	}
	d.Refused(d.post(action("quantity"), url.Values{"quantity": {"0"}}), "at least 1")
	d.Refused(d.post(action("quantity"), url.Values{"quantity": {"3"}}), "the quantity it has now")
	d.Saved(d.post(action("quantity"), url.Values{"quantity": {"4"}}))
	is("active", 4, 4)

	d.Saved(d.post(action("cancel-later"), nil))
	is("cancelling", 4, 4)
	d.Page(d.at, d.super, 200, []string{">Resume<", ">Cancel now<"}, []string{"Cancel at period end"})
	d.Saved(d.post(action("resume"), nil))
	is("active", 4, 4)

	d.proc.subs["s1"] = paymentsv1.Subscription{ID: "s1", Price: "sub_pro", Quantity: 2, Status: paymentsv1.PastDue}
	res := d.post(action("sync"), nil)
	d.Saved(res)
	is("past_due", 2, 2)
	d.Page(d.at, superdashtest.After(d.super, res), 200, []string{"Synced: past due, quantity 2.", `<span class="badge bad">past due</span>`}, nil)

	d.Page(action("refund"), d.super, 200, []string{"refund the latest payment in full", "doesn&#39;t cancel"}, nil)
	if len(d.proc.refunds) != 0 {
		t.Fatal("opening the page refunded")
	}
	res = d.post(action("refund"), nil)
	d.Saved(res)
	if len(d.proc.refunds) != 1 || d.proc.refunds[0].Ref.ID != "s1" || d.proc.refunds[0].Amount != nil {
		t.Fatalf("refunds: %+v", d.proc.refunds)
	}
	d.Page(d.at, superdashtest.After(d.super, res), 200, []string{"Refund pending"}, nil)

	d.Saved(d.post(action("cancel"), nil))
	is("ended", 2, 0)
	if res := d.post(action("cancel"), nil); res.StatusCode != 409 {
		t.Errorf("cancelled twice: %d", res.StatusCode)
	}
}

func TestSuperdashGrant(t *testing.T) {
	t.Parallel()
	d := newDash(t)
	at := d.at + "/grant"
	d.Refused(d.post(at, d.Form(at, d.super).With("note", "a <friend>")), "Choose a SKU.")
	page := d.Refused(d.post(at, d.Form(at, d.super).With("sku", "pro", "quantity", "0", "note", "a <friend>")), "1 or more")
	if !strings.Contains(page, `value="a &lt;friend&gt;"`) || !strings.Contains(page, `value="pro" selected`) {
		t.Error("what was typed was lost")
	}

	// the first answer says what it will do, and nothing is granted yet
	page = d.Body(d.post(at, d.Form(at, d.super).With("sku", "lifetime", "quantity", "2", "note", "a <friend>")))
	if !strings.Contains(page, "They get instances 4 until you revoke it.") || len(d.items()) != 1 {
		t.Fatalf("%d items after\n%s", len(d.items()), page)
	}
	sure := superdashtest.ReadForm(t, page)
	if page = d.Body(d.post(at, sure.With("step", "change"))); !strings.Contains(page, `value="lifetime" selected`) || len(d.items()) != 1 {
		t.Fatalf("change: %s", page)
	}
	d.Saved(d.post(at, sure.With("step", "grant")))
	if d.instances() != 7 {
		t.Fatalf("instances: %d", d.instances())
	}
	d.Page(d.at, d.super, 200, []string{"a &lt;friend&gt;", ">Revoke<", "<span>instances</span> <strong>7</strong>"}, nil)

	for _, it := range d.items() {
		if it.Kind == billingv1.KindManual {
			revoke := fmt.Sprintf("%s/revoke?item=%s", d.at, it.ID)
			d.Page(revoke, d.super, 200, []string{"loses instances 4 right away"}, nil)
			d.Saved(d.post(revoke, nil))
		}
	}
	if d.instances() != 3 {
		t.Fatalf("instances after revoking: %d", d.instances())
	}
}

func TestSuperdashSKUs(t *testing.T) {
	t.Parallel()
	d := newDash(t)
	pro, err := d.App.FindFirstRecordByData(billing.SKUsCollection, "key", "pro")
	if err != nil {
		t.Fatal(err)
	}
	at := "/_/billing/skus/" + pro.Id
	d.Page("/_/billing/skus", d.super, 200, []string{"Pro &lt;1&gt;", "instances 1", `href="` + at + `/prices"`, "/billing/prices.", `href="/_/collections/_fake_skus"`, "All Fake prices"}, nil)
	d.Page(at, d.super, 200, []string{"Add a price", `href="` + at + `/price"`, "?q=sku%20%3D%20&#39;pro&#39;", `href="` + at + `/delete"`}, nil)
	d.Page(at+"/prices", d.super, 200, []string{"sub_pro", `<span class="badge ok">Price sub_pro</span>`}, []string{"badge bad"})
	other, err := d.App.FindFirstRecordByData(billing.SKUsCollection, "key", "lifetime")
	if err != nil {
		t.Fatal(err)
	}
	d.Page("/_/billing/skus/"+other.Id+"/prices", d.super, 200, []string{`<span class="badge bad">Wrong</span> the SKU is one-time but this price is recurring`}, nil)
	d.Page("/_/billing/skus/nope", d.super, 404, nil, nil)

	const add = "/_/billing/skus/new"
	page := d.Refused(d.post(add, d.Form(add, d.super).With("key", "team", "grants", "seats 5\r\nlots of <b>")), "isn&#39;t a name and a whole number")
	if !strings.Contains(page, "lots of &lt;b&gt;") {
		t.Error("the grants typed were lost")
	}
	d.Refused(d.post(add, d.Form(add, d.super).With("key", "pro")), `id="key-error"`)
	// a price that's another SKU's adds nothing
	page = d.Refused(d.post(add, d.Form(add, d.super).With("key", "team", "price.fake", "sub_pro")), "This is a price of pro already.")
	if _, err := d.App.FindFirstRecordByData(billing.SKUsCollection, "key", "team"); err == nil || !strings.Contains(page, `value="sub_pro"`) {
		t.Error("the SKU was added, or the price typed was lost")
	}
	d.Saved(d.post(add, d.Form(add, d.super).With("key", "team", "kind", "order", "grants", "seats 5\r\nstorage gb 100", "price.fake", "team_1")))
	r, err := d.App.FindFirstRecordByData(billing.SKUsCollection, "key", "team")
	if err != nil {
		t.Fatal(err)
	}
	if r.GetString("grants") != `{"seats":5,"storage gb":100}` || !r.GetBool("active") || r.GetString("kind") != "order" {
		t.Fatalf("added: %v", r)
	}

	sells := func(sku, want string) {
		t.Helper()
		if got, err := d.proc.PriceFor(t.Context(), paymentsv1.SKURef{SKU: sku}); err != nil || got.Price != want {
			t.Fatalf("%s sells at %q, want %q (%v)", sku, got.Price, want, err)
		}
	}
	sells("team", "team_1")

	// a new price takes the place of the old one, which still knows its SKU, and an old one can come back
	price := at + "/price"
	d.Refused(d.post(price, d.Form(price, d.super).With("price", " ")), `id="price-error"`)
	d.Refused(d.post(price, d.Form(price, d.super).With("price", "team_1")), "This is a price of team already.")
	d.Saved(d.post(price, d.Form(price, d.super).With("price", "sub_new")))
	sells("pro", "sub_new")
	if got, err := d.proc.SKUFor(t.Context(), paymentsv1.PriceRef{Price: "sub_pro"}); err != nil || got.SKU != "pro" {
		t.Fatalf("the old price is of %q (%v)", got.SKU, err)
	}
	d.Page(at+"/prices", d.super, 200, []string{"sub_new", "Fake, renewals only"}, nil)
	d.Saved(d.post(price, d.Form(price, d.super).With("price", "sub_pro")))
	sells("pro", "sub_pro")

	form := d.Form(at, d.super)
	v := form.With("name", "Pro", "grants", "instances 2")
	v.Del("active")
	d.Saved(d.post(at, v))
	if r = d.Record(billing.SKUsCollection, pro.Id); r.GetString("name") != "Pro" || r.GetBool("active") || d.instances() != 6 {
		t.Fatalf("saved: %v, %d instances", r, d.instances())
	}
	d.Refused(d.post(at, form.With("name", "Mine")), "Someone else changed this")

	d.Page(at+"/delete", d.super, 200, []string{"1 item that hasn&#39;t ended has", "instances 2 for each unit", "still charged"}, nil)
	d.Saved(d.post(at+"/delete", nil))
	if _, err := d.App.FindRecordById(billing.SKUsCollection, pro.Id); err == nil {
		t.Error("the SKU is still there")
	}
}

func TestSuperdashEvents(t *testing.T) {
	t.Parallel()
	d := newDash(t)
	_, _ = d.event("<gone>")
	ok, err := d.App.FindFirstRecordByData(billing.EventsCollection, "event_id", "ev_s1")
	if err != nil {
		t.Fatal(err)
	}
	failed, err := d.App.FindFirstRecordByData(billing.EventsCollection, "event_id", "ev_<gone>")
	if err != nil {
		t.Fatal(err)
	}
	d.Page("/_/billing/events", d.super, 200, []string{"Errors (1)", ok.Id, failed.Id, "subscription:&lt;gone&gt;"}, nil)
	d.Page("/_/billing/events?q=s1", d.super, 200, []string{ok.Id}, []string{failed.Id})
	d.Page("/_/billing/events?q=gone&errors=on", d.super, 200, []string{failed.Id, `type="hidden" name="errors" value="on"`}, []string{ok.Id})
	d.Page("/_/billing/events?errors=on", d.super, 200, []string{failed.Id}, []string{ok.Id})
	d.Page("/_/billing/events?processor=other", d.super, 200, []string{"No events match."}, nil)
	d.Page("/_/billing/events?processor=fake", d.super, 200, []string{ok.Id}, nil)
	d.Page("/_/billing/events/"+ok.Id, d.super, 200, []string{"ev_s1", "subscription active ×3", "Open the customer", "/_/billing/items/" + ok.GetString("item")}, []string{"with an error"})
	d.Page("/_/billing/events/"+failed.Id, d.super, 200, []string{"no such subscription", "so Fake sends it again"}, []string{"Open the customer"})
	d.Page("/_/billing/events/nope", d.super, 404, nil, nil)
}

func TestSuperdashSettings(t *testing.T) {
	t.Parallel()
	d := newDash(t)
	const at, again = "/_/billing/settings", "/_/billing/settings/reconcile"
	d.Page(at, d.super, 200, []string{`<span class="badge ok">Connected</span> <span class="badge warn">Test mode</span> <span class="badge info">Takes checkouts</span>`, "Handled by Fake", "webhook?provider=fake", `href="` + again + `"`}, []string{"New checkouts go to"})
	d.Saved(d.post(at, d.Form(at, d.super).With("proration", "none", "payFirst", "on")))
	if s, err := billing.For(d.App).Settings(); err != nil || s.Proration != "none" || !s.PayFirst || !s.Reconcile {
		t.Fatalf("saved: %+v %v", s, err)
	}
	page := d.Refused(d.post(at, d.Form(at, d.super).With("ownerCollection", "nope")), "no collection named nope")
	if !strings.Contains(page, `value="nope"`) || !strings.Contains(page, "<strong>Fake</strong>") {
		t.Error("the page lost what was typed, or the processors")
	}

	sub := d.proc.subs["s1"]
	sub.Status = paymentsv1.Ended
	d.proc.subs["s1"] = sub
	dry := d.Body(d.post(again, url.Values{"action": {"dry"}}))
	if !strings.Contains(dry, "Would change 1 of 1 checked.") || !strings.Contains(dry, "active ×3 → ended ×3") || d.instances() != 3 {
		t.Fatalf("dry run: %d instances\n%s", d.instances(), dry)
	}
	done := d.Body(d.post(again, url.Values{"action": {"reconcile"}}))
	if !strings.Contains(done, "Changed 1 of 1 checked.") || d.instances() != 0 {
		t.Fatalf("reconcile: %d instances\n%s", d.instances(), done)
	}
}

// The home page counts subscriptions, and says when a processor's webhooks fail, until one works again.
func TestSuperdashHome(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil, kv.New(), access.New(), billing.New(billing.Config{}))
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page("/_/", super, 200, nil, []string{"Subscriptions", "webhooks"})

	owner, err := s.App.FindAuthRecordByEmail("users", devusers.UserEmail)
	if err != nil {
		t.Fatal(err)
	}
	for id, status := range map[string]string{"s1": "active", "s2": "active", "s3": "past_due", "s4": "ended"} {
		s.Add(billing.ItemsCollection, map[string]any{"owner_collection": owner.Collection().Id, "owner": owner.Id, "processor": "fake", "kind": "subscription", "external_id": id, "sku": "pro", "quantity": 1, "status": status})
	}
	s.Add(billing.EventsCollection, map[string]any{"processor": "fake", "event_id": "e1", "error": "no answer"})
	const failing = "/_/billing/events?errors=on&amp;processor=fake"
	s.Page("/_/", super, 200, []string{"Subscriptions", "<strong>2</strong>", "Past due", "<strong>1</strong>", failing}, []string{"Trialing"})

	time.Sleep(5 * time.Millisecond) // the newest event is the one that counts
	s.Add(billing.EventsCollection, map[string]any{"processor": "fake", "event_id": "e1", "result": "updated"})
	s.Page("/_/", super, 200, []string{"Subscriptions"}, []string{failing})
	s.Page("/_/", s.SignedIn(devusers.UserEmail), 200, nil, []string{"Subscriptions"})
}
