package creem

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "creem", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingBilling, Order: 20, Label: "Creem", Path: "",
		Now: "/_classic/#/settings/extensions/creem", About: "Take payments with Creem.",
		Has: []string{"Keys and webhook", "Test the connection"}},
}
