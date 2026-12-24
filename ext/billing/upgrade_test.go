package billing_test

import (
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"pocketone.dev/ext/billing"
	paymentsv1 "pocketone.dev/ext/contracts/payments/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
)

// tableProc is a fake processor that keeps its SKU prices in a collection, as Stripe, Paddle and Creem do.
type tableProc struct {
	*fakeProc
	paymentsv1.SKUTable
}

var tableSpec = paymentsv1.SKUTableSpec{Processor: "fake", Collection: "_fake_skus", ID: "pbc_fake_skus",
	PriceField: "price_id", PriceHelp: "The fake price id."}

type tableExt struct{}

func (tableExt) Name() string { return "fake-table" }
func (tableExt) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("payments/v1")}
}
func (tableExt) Register(app core.App, _ extkit.Config) error {
	paymentsv1.Contract.Provide(app, &tableProc{fakeProc: newFake("fake"), SKUTable: paymentsv1.SKUTable{App: app, Spec: tableSpec}})
	return nil
}
func (tableExt) Migrations() []extkit.Migration {
	return []extkit.Migration{{Name: "0001_skus",
		Up:   func(tx core.App) error { return paymentsv1.CreateSKUTable(tx, tableSpec) },
		Down: func(tx core.App) error { return paymentsv1.DropSKUTable(tx, tableSpec) }}}
}

// oldInstall is an app billing's 0001 ran on, with products naming their processors' prices in `prices`.
func oldInstall(t *testing.T, prices map[string]map[string]string) core.App {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if _, err := extkit.MigrateUp(app, billing.Name, billing.New(billing.Config{}).Migrations()[:1]); err != nil {
		t.Fatal(err)
	}
	col, err := app.FindCollectionByNameOrId("_billing_products")
	if err != nil {
		t.Fatal(err)
	}
	for key, p := range prices {
		r := core.NewRecord(col)
		r.Set("key", key)
		r.Set("kind", "subscription")
		r.Set("prices", p)
		if err := app.Save(r); err != nil {
			t.Fatal(err)
		}
	}
	return app
}

func TestUpgradeMovesPrices(t *testing.T) {
	app := oldInstall(t, map[string]map[string]string{
		"pro":  {"fake": "price_pro"},
		"team": {"fake": "price_team"},
		"free": {},
	})
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), tableExt{}, billing.New(billing.Config{})}, nil, nil); err != nil {
		t.Fatal(err)
	}
	col, err := app.FindCollectionByNameOrId(billing.SKUsCollection)
	if err != nil {
		t.Fatal(err)
	}
	if col.Id != billing.SKUsID || col.Fields.GetByName("prices") != nil || !col.System {
		t.Fatalf("skus collection: id %s, prices field %v, system %v", col.Id, col.Fields.GetByName("prices"), col.System)
	}
	if n, _ := app.CountRecords(col); n != 3 {
		t.Fatalf("%d SKUs, want 3", n)
	}
	for _, name := range []string{billing.ItemsCollection, billing.CheckoutsCollection} {
		c, _ := app.FindCollectionByNameOrId(name)
		if c.Fields.GetByName("sku") == nil || c.Fields.GetByName("product") != nil {
			t.Fatalf("%s still has product", name)
		}
	}
	p, _ := paymentsv1.Contract.Get(app, "fake")
	got, err := p.PriceFor(t.Context(), paymentsv1.SKURef{SKU: "team"})
	if err != nil || got.Price != "price_team" {
		t.Fatalf("PriceFor(team) = %v, %v", got, err)
	}
	sku, err := p.SKUFor(t.Context(), paymentsv1.PriceRef{Price: "price_pro"})
	if err != nil || sku.SKU != "pro" {
		t.Fatalf("SKUFor(price_pro) = %v, %v", sku, err)
	}

	// down puts prices back
	if _, err := extkit.MigrateDown(app, billing.Name, billing.New(billing.Config{}).Migrations(), 1); err != nil {
		t.Fatal(err)
	}
	r, err := app.FindFirstRecordByData("_billing_products", "key", "pro")
	if err != nil || !strings.Contains(r.GetString("prices"), "price_pro") {
		t.Fatalf("down: %v %v", r, err)
	}
}

// an id for a processor that isn't installed stops the upgrade, naming it, rather than being lost
func TestUpgradeStopsOnUnknownProcessor(t *testing.T) {
	app := oldInstall(t, map[string]map[string]string{"pro": {"fake": "price_pro", "gone": "g_pro"}})
	_, err := extkit.Setup(app, []extkit.Extension{kv.New(), tableExt{}, billing.New(billing.Config{})}, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "gone: pro → g_pro") {
		t.Fatalf("err = %v", err)
	}
	if _, err := app.FindCollectionByNameOrId("_billing_products"); err != nil {
		t.Fatal("the products collection changed though the upgrade stopped")
	}
}

// SetSKU with Sells moves new checkouts to the new price; the old one still maps its renewals
func TestSKUTableSells(t *testing.T) {
	app := oldInstall(t, nil)
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), tableExt{}, billing.New(billing.Config{})}, nil, nil); err != nil {
		t.Fatal(err)
	}
	p, _ := paymentsv1.Contract.Get(app, "fake")
	ctx := t.Context()
	for _, price := range []string{"price_old", "price_new"} {
		if _, err := p.SetSKU(ctx, paymentsv1.SKUPrice{SKU: "pro", Price: price, Sells: true}); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := p.PriceFor(ctx, paymentsv1.SKURef{SKU: "pro"}); got.Price != "price_new" {
		t.Fatalf("PriceFor = %s", got.Price)
	}
	if got, _ := p.SKUFor(ctx, paymentsv1.PriceRef{Price: "price_old"}); got.SKU != "pro" {
		t.Fatalf("SKUFor(old) = %s", got.SKU)
	}
	list, _ := p.SKUs(ctx)
	if len(list.Items) != 2 || list.Collection != "_fake_skus" {
		t.Fatalf("SKUs = %+v", list)
	}
	if _, err := p.PriceFor(ctx, paymentsv1.SKURef{SKU: "none"}); err != paymentsv1.ErrNotSold {
		t.Fatalf("PriceFor(none) = %v", err)
	}
}
