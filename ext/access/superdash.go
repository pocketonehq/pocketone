package access

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "access", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingAccess, Order: 20, Label: "Who can do what", Path: "",
		Now: "/_classic/#/settings/extensions/access", About: "Which accounts may use which features.",
		Has: []string{"The rules, by collection and by record"}},
}
