package stripe

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "stripe", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingBilling, Order: 20, Label: "Stripe", Path: "",
		Now: "/_classic/#/settings/extensions/stripe", About: "Take payments with Stripe.",
		Has: []string{"Keys and webhook", "Test the connection"}},
}
