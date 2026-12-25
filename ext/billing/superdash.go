package billing

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "billing", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingBilling, Order: 10, Label: "Overview", Path: "",
		Now: "/_classic/#/billing", About: "How the app's sales are going.",
		Has: []string{"Totals", "The payment processors in use"}},
	{Heading: pluginv1.HeadingBilling, Order: 10, Label: "Customers", Path: "customers",
		Now: "/_classic/#/billing/customers", About: "Who bought what.",
		Has: []string{"Search customers", "One customer's subscriptions and purchases", "Grant, cancel and refund"}},
	{Heading: pluginv1.HeadingBilling, Order: 10, Label: "SKUs", Path: "skus",
		Now: "/_classic/#/billing/skus", About: "What the app sells.",
		Has: []string{"Each SKU, with what it includes"}},
	{Heading: pluginv1.HeadingBilling, Order: 10, Label: "Events", Path: "events",
		Now: "/_classic/#/billing/events", About: "What the payment processors told the app.",
		Has: []string{"Every event, newest first"}},
	{Heading: pluginv1.HeadingBilling, Order: 10, Label: "Billing settings", Path: "settings",
		Now: "/_classic/#/billing/settings", About: "How billing works in this app.",
		Has: []string{"The settings"}},
}
