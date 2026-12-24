package billing

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	billingv1 "pocketone.dev/ext/contracts/billing/v1"
	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	"pocketone.dev/ext/extkit"
)

var (
	errNoRows = sql.ErrNoRows
	errNoItem = &extkit.Error{Code: "not_found", Message: "no such item", Status: 404}
	errNoProc = &extkit.Error{Code: "no_processor", Message: "no payment processor takes checkouts on this app", Status: 503}
)

func badRequest(msg string) error {
	return &extkit.Error{Code: "bad_request", Message: msg, Status: http.StatusBadRequest}
}

// asError keeps an *extkit.Error and turns anything else into a 400 with its message (a processor's answer).
func asError(err error) error {
	var ce *extkit.Error
	if err == nil || errors.As(err, &ce) {
		return err
	}
	return &extkit.Error{Code: "billing_error", Message: err.Error(), Status: http.StatusBadGateway}
}

// api is billing/v1 on one app.
type api struct{ b *Billing }

var _ billingv1.Billing = api{}

// caller is the auth record a call acts as ("" when anonymous or a superuser acting as no one).
func (x api) caller(a extkit.Auth) (coll, id string) {
	if a.RecordID == "" || a.Collection == "" || a.Collection == core.CollectionNameSuperusers {
		return "", ""
	}
	col, err := x.b.app.FindCachedCollectionByNameOrId(a.Collection)
	if err != nil {
		return "", ""
	}
	return col.Id, a.RecordID
}

// owner is the owner a call is about: the one it names, or the caller. The access check already decided the caller
// may act on a named owner (its own, or any with billing@all).
func (x api) owner(a extkit.Auth, in billingv1.OwnerRef) (coll, id string, err error) {
	if in.Owner != "" && in.Owner != a.RecordID {
		name := in.Collection
		if name == "" {
			s, err := x.b.Settings()
			if err != nil {
				return "", "", err
			}
			name = s.OwnerCollection
		}
		col, err := x.b.app.FindCachedCollectionByNameOrId(name)
		if err != nil {
			return "", "", badRequest("no collection named " + name)
		}
		return col.Id, in.Owner, nil
	}
	coll, id = x.caller(a)
	if id == "" {
		return "", "", badRequest("name an owner")
	}
	return coll, id, nil
}

// item finds an item. The access check already decided the caller may act on it (OwnerOf).
func (x api) item(_ extkit.Auth, id string) (*core.Record, error) {
	rec, err := x.b.app.FindRecordById(ItemsCollection, id)
	if err != nil {
		return nil, errNoItem
	}
	return rec, nil
}

// OwnerOf implements billingv1.Billing: an item's owner, for the access check of its owned operations.
func (x api) OwnerOf(_ context.Context, _ string, id string) (extkit.Principal, error) {
	rec, err := x.b.app.FindRecordById(ItemsCollection, id)
	if err != nil {
		return extkit.Principal{}, errNoItem
	}
	col, err := x.b.app.FindCachedCollectionByNameOrId(rec.GetString("owner_collection"))
	if err != nil {
		return extkit.Principal{}, nil // its owner's collection is gone: nobody's, so only billing@all reaches it
	}
	return extkit.Principal{Collection: col.Name, ID: rec.GetString("owner")}, nil
}

// subscription finds a subscription item the caller may act on, and its processor.
func (x api) subscription(a extkit.Auth, id string) (*core.Record, paymentsv1.Processor, error) {
	rec, err := x.item(a, id)
	if err != nil {
		return nil, nil, err
	}
	if rec.GetString("kind") != billingv1.KindSubscription {
		return nil, nil, badRequest("that item isn't a subscription")
	}
	p, ok := paymentsv1.Contract.Get(x.b.app, rec.GetString("processor"))
	if !ok {
		return nil, nil, badRequest("its processor, " + rec.GetString("processor") + ", isn't installed")
	}
	return rec, p, nil
}

// writeSub stores a subscription a processor just returned from an action.
func (x api) writeSub(ctx context.Context, p paymentsv1.Processor, s paymentsv1.Subscription, err error) (billingv1.Item, error) {
	if err != nil {
		return billingv1.Item{}, asError(err)
	}
	w, err := x.b.write(ctx, p, fromSubscription(s), "action", "")
	if err != nil {
		return billingv1.Item{}, err
	}
	if w.Item == nil {
		return billingv1.Item{}, badRequest(w.Result)
	}
	return x.b.ItemOf(w.Item), nil
}

func (x api) Checkout(ctx context.Context, a extkit.Auth, in billingv1.CheckoutInput) (billingv1.CheckoutResult, error) {
	b := x.b
	s, err := b.Settings()
	if err != nil {
		return billingv1.CheckoutResult{}, err
	}
	coll, owner := x.caller(a)
	if owner == "" && !s.PayFirst {
		return billingv1.CheckoutResult{}, billingv1.ErrSignIn
	}
	p, ok := b.checkoutProcessor(s)
	if !ok {
		return billingv1.CheckoutResult{}, errNoProc
	}
	sku, ok := b.SKUByKey(in.SKU)
	if !ok || (!sku.Active && !in.Server.AllowOffSalePurchase) {
		return billingv1.CheckoutResult{}, billingv1.ErrUnknownSKU
	}
	price, err := p.PriceFor(ctx, paymentsv1.SKURef{SKU: sku.Key})
	if errors.Is(err, paymentsv1.ErrNotSold) {
		return billingv1.CheckoutResult{}, billingv1.ErrUnknownSKU
	}
	if err != nil {
		return billingv1.CheckoutResult{}, err
	}

	col, err := b.app.FindCachedCollectionByNameOrId(CheckoutsCollection)
	if err != nil {
		return billingv1.CheckoutResult{}, err
	}
	co := core.NewRecord(col)
	co.Set("sku", sku.Key)
	co.Set("quantity", max(in.Quantity, 1))
	co.Set("processor", p.Name())
	co.Set("status", "open")
	email := strings.TrimSpace(in.Email)
	customer := ""
	claim := ""
	if owner != "" {
		co.Set("owner_collection", coll)
		co.Set("owner", owner)
		email = a.Email
		customer = x.latestCustomer(coll, owner, p.Name())
	} else {
		if s.OwnerCollection != "" {
			if oc, err := b.app.FindCachedCollectionByNameOrId(s.OwnerCollection); err == nil {
				co.Set("owner_collection", oc.Id)
			}
		}
		claim = security.RandomString(40)
		co.Set("claim_hash", security.SHA256(claim))
	}
	co.Set("email", email)
	if err := b.app.Save(co); err != nil {
		return billingv1.CheckoutResult{}, err
	}

	base := strings.TrimRight(b.app.Settings().Meta.AppURL, "/")
	success, cancel := firstOf(in.SuccessURL, s.SuccessURL, base), firstOf(in.CancelURL, s.CancelURL, base)
	apiBase, err := apiurlv1.Base(b.app)
	if err != nil {
		return billingv1.CheckoutResult{}, err
	}
	meta := map[string]string{}
	for k, v := range in.Server.Metadata {
		meta[k] = v
	}
	meta["checkout"] = co.Id
	if owner != "" {
		meta["owner"], meta["owner_collection"] = owner, coll
	}
	out, err := p.Checkout(ctx, paymentsv1.CheckoutInput{
		Price: price.Price, Quantity: max(in.Quantity, 1), Reference: co.Id, Email: email, Customer: customer,
		Metadata: meta, SuccessURL: success, CancelURL: cancel, Discount: in.Discount, Recurring: sku.Recurring,
		TrialDays: in.Server.TrialDays, FirstChargeAt: in.Server.FirstChargeAt,
	})
	if err != nil {
		return billingv1.CheckoutResult{}, asError(err)
	}
	co.Set("external_id", out.ID)
	link := out.URL
	if out.Page != "" {
		co.Set("page", out.Page)
		link = apiBase + extkit.ContractPrefix + "billing/v1/pay?checkout=" + url.QueryEscape(co.Id)
	}
	if err := b.app.Save(co); err != nil {
		return billingv1.CheckoutResult{}, err
	}
	return billingv1.CheckoutResult{URL: link, Processor: p.Name(), Claim: claim}, nil
}

func firstOf(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

// latestCustomer is the owner's customer id at a processor, from their newest item there.
func (x api) latestCustomer(coll, owner, processor string) string {
	recs, err := x.b.app.FindRecordsByFilter(ItemsCollection,
		"owner_collection = {:c} && owner = {:o} && processor = {:p} && customer != ''", "-created", 1, 0,
		dbx.Params{"c": coll, "o": owner, "p": processor})
	if err != nil || len(recs) == 0 {
		return ""
	}
	return recs[0].GetString("customer")
}

func (x api) Pay(_ context.Context, _ extkit.Auth, in billingv1.PayInput) (extkit.RawOut, error) {
	co, err := x.b.app.FindRecordById(CheckoutsCollection, in.Checkout)
	if err != nil || co.GetString("page") == "" || co.GetString("status") != "open" {
		return extkit.RawOut{Body: io.NopCloser(strings.NewReader("<!doctype html><p>This checkout has ended.</p>")),
			ContentType: "text/html; charset=utf-8", Status: http.StatusNotFound}, nil
	}
	return extkit.RawOut{Body: io.NopCloser(strings.NewReader(co.GetString("page"))), ContentType: "text/html; charset=utf-8"}, nil
}

func (x api) Portal(ctx context.Context, a extkit.Auth, in billingv1.PortalInput) (billingv1.Link, error) {
	var rec *core.Record
	if in.Item != "" {
		r, err := x.item(a, in.Item)
		if err != nil {
			return billingv1.Link{}, err
		}
		rec = r
	} else {
		coll, owner := x.caller(a)
		if owner == "" {
			return billingv1.Link{}, extkit.ErrUnauthorized
		}
		recs, err := x.b.app.FindRecordsByFilter(ItemsCollection, "owner_collection = {:c} && owner = {:o} && customer != ''",
			"-created", 1, 0, dbx.Params{"c": coll, "o": owner})
		if err != nil || len(recs) == 0 {
			return billingv1.Link{}, errNoItem
		}
		rec = recs[0]
	}
	if rec.GetString("customer") == "" {
		return billingv1.Link{}, badRequest("that item has no customer at a processor")
	}
	p, ok := paymentsv1.Contract.Get(x.b.app, rec.GetString("processor"))
	if !ok {
		return billingv1.Link{}, badRequest("its processor isn't installed")
	}
	var subs []string
	if rec.GetString("kind") == billingv1.KindSubscription {
		subs = []string{rec.GetString("external_id")}
	}
	l, err := p.Portal(ctx, paymentsv1.PortalInput{Customer: rec.GetString("customer"), Subscriptions: subs, ReturnURL: in.ReturnURL})
	return billingv1.Link{URL: l.URL}, asError(err)
}

func (x api) Items(_ context.Context, a extkit.Auth, in billingv1.OwnerRef) (billingv1.ItemList, error) {
	coll, owner, err := x.owner(a, in)
	if err != nil {
		return billingv1.ItemList{}, err
	}
	items, err := x.b.Items(coll, owner)
	return billingv1.ItemList{Items: items}, err
}

func (x api) Entitlements(_ context.Context, a extkit.Auth, in billingv1.OwnerRef) (billingv1.Entitlements, error) {
	coll, owner, err := x.owner(a, in)
	if err != nil {
		return billingv1.Entitlements{}, err
	}
	return x.b.Entitlements(coll, owner)
}

func (x api) Cancel(ctx context.Context, a extkit.Auth, in billingv1.CancelInput) (billingv1.Item, error) {
	rec, p, err := x.subscription(a, in.Item)
	if err != nil {
		return billingv1.Item{}, err
	}
	s, err := p.Cancel(ctx, paymentsv1.CancelInput{ID: rec.GetString("external_id"), AtPeriodEnd: in.AtPeriodEnd})
	return x.writeSub(ctx, p, s, err)
}

func (x api) Resume(ctx context.Context, a extkit.Auth, in billingv1.ItemRef) (billingv1.Item, error) {
	rec, p, err := x.subscription(a, in.Item)
	if err != nil {
		return billingv1.Item{}, err
	}
	s, err := p.Resume(ctx, paymentsv1.Ref{Kind: paymentsv1.KindSubscription, ID: rec.GetString("external_id")})
	return x.writeSub(ctx, p, s, err)
}

func (x api) proration(given string) (string, error) {
	if given != "" {
		return given, nil
	}
	s, err := x.b.Settings()
	return s.Proration, err
}

func (x api) Quantity(ctx context.Context, a extkit.Auth, in billingv1.QuantityInput) (billingv1.Item, error) {
	if in.Quantity < 1 {
		return billingv1.Item{}, badRequest("quantity must be at least 1")
	}
	rec, p, err := x.subscription(a, in.Item)
	if err != nil {
		return billingv1.Item{}, err
	}
	pr, err := x.proration(in.Proration)
	if err != nil {
		return billingv1.Item{}, err
	}
	s, err := p.SetQuantity(ctx, paymentsv1.QuantityInput{ID: rec.GetString("external_id"), Quantity: in.Quantity, Proration: pr})
	return x.writeSub(ctx, p, s, err)
}

func (x api) Plan(ctx context.Context, a extkit.Auth, in billingv1.PlanInput) (billingv1.Item, error) {
	rec, p, err := x.subscription(a, in.Item)
	if err != nil {
		return billingv1.Item{}, err
	}
	sku, ok := x.b.SKUByKey(in.SKU)
	if !ok || !sku.Active || !sku.Recurring {
		return billingv1.Item{}, billingv1.ErrUnknownSKU
	}
	price, err := p.PriceFor(ctx, paymentsv1.SKURef{SKU: sku.Key})
	if errors.Is(err, paymentsv1.ErrNotSold) {
		return billingv1.Item{}, billingv1.ErrUnknownSKU
	}
	if err != nil {
		return billingv1.Item{}, err
	}
	pr, err := x.proration(in.Proration)
	if err != nil {
		return billingv1.Item{}, err
	}
	s, err := p.ChangePlan(ctx, paymentsv1.PlanInput{ID: rec.GetString("external_id"), Price: price.Price, Proration: pr})
	return x.writeSub(ctx, p, s, err)
}

func (x api) Webhook(ctx context.Context, _ extkit.Auth, in extkit.RawIn) (billingv1.Ack, error) {
	name := in.Query.Get("provider")
	p, ok := paymentsv1.Contract.Get(x.b.app, name)
	if !ok {
		return billingv1.Ack{}, &extkit.Error{Code: "not_found", Message: "no payment processor named " + name, Status: 404}
	}
	evs, err := p.ParseWebhook(ctx, in)
	if err != nil {
		return billingv1.Ack{}, asError(err)
	}
	n, err := x.b.Apply(ctx, p, evs.Events)
	if err != nil {
		// the processor retries: every write re-reads, so a retry is safe
		x.b.app.Logger().Error("billing: webhook", "processor", name, "error", err)
		return billingv1.Ack{}, &extkit.Error{Code: "retry", Message: "couldn't apply every event", Status: 500}
	}
	return billingv1.Ack{Applied: n}, nil
}

func (x api) Refund(ctx context.Context, a extkit.Auth, in billingv1.RefundInput) (billingv1.RefundResult, error) {
	rec, err := x.item(a, in.Item)
	if err != nil {
		return billingv1.RefundResult{}, err
	}
	p, ok := paymentsv1.Contract.Get(x.b.app, rec.GetString("processor"))
	if !ok || rec.GetString("kind") == billingv1.KindManual {
		return billingv1.RefundResult{}, badRequest("that item has no processor to refund through")
	}
	ri := paymentsv1.RefundInput{Ref: paymentsv1.Ref{Kind: rec.GetString("kind"), ID: rec.GetString("external_id")}, Reason: in.Reason}
	if in.Amount > 0 {
		ri.Amount = &paymentsv1.Money{Amount: in.Amount, Currency: in.Currency}
	}
	r, err := p.Refund(ctx, ri)
	return billingv1.RefundResult{ID: r.ID, Status: r.Status}, asError(err)
}

func (x api) Grant(_ context.Context, _ extkit.Auth, in billingv1.GrantInput) (billingv1.Item, error) {
	rec, err := x.b.Grant(in)
	if err != nil {
		return billingv1.Item{}, err
	}
	return x.b.ItemOf(rec), nil
}

func (x api) Revoke(_ context.Context, _ extkit.Auth, in billingv1.ItemRef) (billingv1.Item, error) {
	rec, err := x.b.Revoke(in.Item)
	if err != nil {
		return billingv1.Item{}, err
	}
	return x.b.ItemOf(rec), nil
}

func (x api) Sync(ctx context.Context, _ extkit.Auth, in billingv1.ItemRef) (billingv1.Item, error) {
	rec, err := x.b.Sync(ctx, in.Item, "sync")
	if err != nil {
		return billingv1.Item{}, asError(err)
	}
	if rec == nil {
		return billingv1.Item{}, badRequest("no SKU sells its price any more")
	}
	return x.b.ItemOf(rec), nil
}

func (x api) Reconcile(_ context.Context, _ extkit.Auth, in billingv1.ReconcileInput) (billingv1.ReconcileResult, error) {
	return x.b.Reconcile(in.DryRun)
}

func (x api) Check(ctx context.Context, _ extkit.Auth, in billingv1.SKURef) (billingv1.CheckResult, error) {
	sku, ok := x.b.SKUByKey(in.SKU)
	if !ok {
		return billingv1.CheckResult{}, billingv1.ErrUnknownSKU
	}
	out := billingv1.CheckResult{Prices: []billingv1.PriceCheck{}}
	for _, p := range paymentsv1.Contract.All(x.b.app) {
		list, err := p.SKUs(ctx)
		if err != nil {
			out.Prices = append(out.Prices, billingv1.PriceCheck{Processor: p.Name(), Message: err.Error()})
			continue
		}
		for _, sp := range list.Items {
			if sp.SKU != sku.Key {
				continue
			}
			c := billingv1.PriceCheck{Processor: p.Name(), Price: sp.Price, Sells: sp.Sells}
			pr, err := p.Price(ctx, paymentsv1.PriceRef{Price: sp.Price})
			if err != nil {
				c.Message = err.Error()
			} else {
				c.OK, c.Name, c.Recurring, c.Amount, c.Currency = pr.Active, pr.Name, pr.Recurring, pr.Amount.Amount, pr.Amount.Currency
				if pr.Recurring != sku.Recurring {
					c.OK, c.Message = false, "the SKU is "+kindWord(sku.Recurring)+" but this price is "+kindWord(pr.Recurring)
				} else if !pr.Active {
					c.Message = "the price isn't active at the processor"
				}
			}
			out.Prices = append(out.Prices, c)
		}
	}
	return out, nil
}

func kindWord(recurring bool) string {
	if recurring {
		return "recurring"
	}
	return "one-time"
}

func (x api) Processors(ctx context.Context, _ extkit.Auth) (billingv1.ProcessorList, error) {
	s, err := x.b.Settings()
	if err != nil {
		return billingv1.ProcessorList{}, err
	}
	out := billingv1.ProcessorList{Processors: []billingv1.ProcessorInfo{}}
	if p, ok := x.b.checkoutProcessor(s); ok {
		out.Checkout = p.Name()
	}
	base, err := apiurlv1.Base(x.b.app)
	if err != nil {
		return out, err
	}
	for _, p := range paymentsv1.Contract.All(x.b.app) {
		info, err := p.Info(ctx)
		if err != nil {
			return out, asError(err)
		}
		skus, err := p.SKUs(ctx)
		if err != nil {
			return out, err
		}
		out.Processors = append(out.Processors, billingv1.ProcessorInfo{
			Name: p.Name(), Title: info.Title, MerchantOfRecord: info.MerchantOfRecord, Sandbox: info.Sandbox,
			Configured: info.Configured, SetupURL: info.SetupURL, SKUCollection: skus.Collection,
			WebhookURL: base + extkit.ContractPrefix + "billing/v1/webhook?provider=" + url.QueryEscape(p.Name()),
		})
	}
	return out, nil
}
