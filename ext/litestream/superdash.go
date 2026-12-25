package litestream

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "litestream", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSystem, Order: 50, Label: "Point-in-time restore", Path: "",
		Now: "/_classic/#/settings/extensions/litestream", About: "Put the database back to how it was at a moment you choose.",
		Has: []string{"How far back the history goes", "Restore to a moment", "Where the history is kept"}},
}
