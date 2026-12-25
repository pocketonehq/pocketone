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

// listed is a fake whose prices are in a collection, like the real processors'. down makes every call to it fail.
type listed struct {
	*fakeProc
	down bool
}

func (p *listed) SKUs(ctx context.Context) (paymentsv1.SKUList, error) {
	l, err := p.fakeProc.SKUs(ctx)
	l.Collection = billing.EventsCollection // any that exists
	return l, err
}

func (p *listed) Cancel(ctx context.Context, in paymentsv1.CancelInput) (paymentsv1.Subscription, error) {
	if p.down {
		return paymentsv1.Subscription{}, errors.New("fake: <down>")
	}
	return p.fakeProc.Cancel(ctx, in)
}

func (p *listed) Name() string              { return "fake" }
func (*listed) Contracts() extkit.Contracts { return fakeExt{}.Contracts() }
func (p *listed) Register(app core.App, _ extkit.Config) error {
	paymentsv1.Contract.Provide(app, p)
	return nil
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
	// Billing adds its settings section when the app starts, which the test app already did
	if err := s.App.OnBootstrap().Trigger(&core.BootstrapEvent{App: s.App}, func(*core.BootstrapEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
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
	d.Page("/_/billing/", d.super, 200, []string{`<strong>Fake</strong></dt><dd><span class="badge ok">Ready</span> <span class="badge info">takes checkouts</span> <span class="badge warn">test mode</span></dd>`, `<a href="/_/billing/customers?status=active">Active</a></span><strong>1</strong>`,
		`<a href="/_/billing/customers?status=past_due">Past due</a></span><strong>0</strong>`, `href="` + d.at + `">buyer@example.com</a>`, "no such subscription"}, []string{"None lately", "not set up"})
	user := d.SignedIn(devusers.UserEmail)
	for _, p := range []string{"", "customers", "skus", "skus/new", "events", "settings", "settings/reconcile"} {
		d.Page("/_/billing/"+p, user, 404, nil, []string{"buyer@example.com"})
	}
	d.Page(d.at, user, 404, nil, []string{"buyer@example.com"})
}

// an app with nothing sold, no processor and no settings extension
func TestSuperdashEmpty(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil, kv.New(), access.New(), billing.New(billing.Config{}))
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page("/_/billing/", super, 200, []string{"No payment processor is installed", "No items.", "None lately."}, nil)
	s.Page("/_/billing/customers?q=x", super, 200, []string{"No items match."}, nil)
	s.Page("/_/billing/skus", super, 200, []string{"No SKUs yet."}, []string{"prices.js"})
	s.Page("/_/billing/events", super, 200, []string{"No webhook events yet."}, nil)
	s.Page("/_/billing/settings", super, 200, []string{"None installed.", "Settings need the Settings extension"}, []string{"<fieldset"})
}

func TestSuperdashCustomers(t *testing.T) {
	t.Parallel()
	d := newDash(t)
	link := `href="` + d.at + `">buyer@example.com</a>`
	for query, found := range map[string]bool{"": true, "?q=BUYER": true, "?q=s1": true, "?q=cus_1": true, "?q=" + d.buyer.Id: true,
		"?status=active": true, "?status=ended": false, "?q=cus_1&status=active": true, "?q=%27%7C%7C1%3D1": false, "?q=nobody": false} {
		has, not := []string{link}, []string(nil)
		if !found {
			has, not = []string{"No items match."}, has
		}
		d.Page("/_/billing/customers"+query, d.super, 200, has, not)
	}
	// someone with nothing yet is found too, to give them something
	d.Page("/_/billing/customers?q="+devusers.UserEmail, d.super, 200, []string{"<h2>Accounts</h2>", ">" + devusers.UserEmail + "</a>", "No items match."}, nil)

	d.Page(d.at, d.super, 200, []string{"<span>instances</span><strong>3</strong>", "Cancel at period end", "Cancel now", "Change quantity", "Sync", "Refund", "2030-01-02 03:04:05",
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
	d.Page(d.at, d.super, 200, []string{"This account was deleted", "Cancel now"}, []string{"Grant a SKU", "Open record"})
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
	d.Page(d.at, d.super, 200, []string{"a &lt;friend&gt;", ">Revoke<", "<span>instances</span><strong>7</strong>"}, nil)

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
	d.Page("/_/billing/skus", d.super, 200, []string{"Pro &lt;1&gt;", "instances 1", `href="` + at + `/prices"`, "/billing/prices.", `href="/_/collections/_billing_events">Fake prices`}, nil)
	d.Page(at, d.super, 200, []string{"Add a Fake price", "?q=sku%20%3D%20&#39;pro&#39;"}, nil)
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
	id := d.Saved(d.post(add, d.Form(add, d.super).With("key", "team", "kind", "order", "grants", "seats 5\r\nstorage gb 100")))
	r := d.Record(billing.SKUsCollection, id)
	if r.GetString("grants") != `{"seats":5,"storage gb":100}` || !r.GetBool("active") || r.GetString("kind") != "order" {
		t.Fatalf("added: %v", r)
	}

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
	d.Page("/_/billing/events", d.super, 200, []string{"2 events", ok.Id, failed.Id, "subscription:&lt;gone&gt;", "/_/billing/items/" + ok.GetString("item")}, nil)
	d.Page("/_/billing/events?errors=on", d.super, 200, []string{failed.Id, "1 event"}, []string{ok.Id})
	d.Page("/_/billing/events?processor=other", d.super, 200, []string{"No events match."}, nil)
	d.Page("/_/billing/events?processor=fake", d.super, 200, []string{ok.Id}, nil)
	d.Page("/_/billing/events/"+ok.Id, d.super, 200, []string{"ev_s1", "subscription active ×3", "Open the customer"}, []string{"with an error"})
	d.Page("/_/billing/events/"+failed.Id, d.super, 200, []string{"no such subscription", "so Fake sends it again"}, []string{"Open the customer"})
	d.Page("/_/billing/events/nope", d.super, 404, nil, nil)
}

func TestSuperdashSettings(t *testing.T) {
	t.Parallel()
	d := newDash(t)
	const at, again = "/_/billing/settings", "/_/billing/settings/reconcile"
	d.Page(at, d.super, 200, []string{`<span class="badge ok">Ready</span> <span class="badge warn">test mode</span> <span class="badge info">takes checkouts</span> <span class="badge">merchant of record</span>`, "webhook?provider=fake", "Checkout processor"}, nil)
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
