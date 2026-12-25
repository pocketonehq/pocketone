package mailrelay

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "mailrelay", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingMail, Order: 40, Label: "Mail relay", Path: "",
		Now: "/_classic/#/settings/extensions/mailrelay", About: "Mail the app's host sends for it when the app has no mail server.",
		Has: []string{"Whether the app uses it", "Its limits"}},
}
