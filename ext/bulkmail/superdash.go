package bulkmail

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "bulkmail", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingMail, Order: 10, Label: "Campaigns", Path: "",
		Now: "/_classic/#/bulkmail", About: "Write to many people at once.",
		Has: []string{"Write, preview and test a campaign", "Choose its audience", "Start, pause and cancel it", "Each run, and what happened to every message"}},
	{Heading: pluginv1.HeadingMail, Order: 10, Label: "Templates", Path: "templates",
		Now: "/_classic/#/bulkmail/templates", About: "Mail the app sends one at a time, such as a receipt.",
		Has: []string{"Write, preview and test a template", "Pause its sends", "What was sent, and to whom"}},
	{Heading: pluginv1.HeadingMail, Order: 10, Label: "Topics", Path: "topics",
		Now: "/_classic/#/bulkmail/topics", About: "What people can unsubscribe from.",
		Has: []string{"Add, order and describe topics", "Who unsubscribed from each"}},
	{Heading: pluginv1.HeadingMail, Order: 10, Label: "Suppressions", Path: "suppressions",
		Now: "/_classic/#/bulkmail/suppressions", About: "Addresses the app doesn't send bulk mail to, and why.",
		Has: []string{"Search the list", "Add and remove addresses"}},
	{Heading: pluginv1.HeadingMail, Order: 10, Label: "Bulk mail settings", Path: "settings",
		Now: "/_classic/#/bulkmail/settings", About: "How bulk mail is sent.",
		Has: []string{"Sending speed", "The footer, with its postal address and unsubscribe link"}},
}
