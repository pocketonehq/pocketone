package vacuum

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "vacuum", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSystem, Order: 60, Label: "Database size", Path: "",
		Now: "/_classic/#/settings/extensions/vacuum", About: "Give freed space in the databases back to the disk.",
		Has: []string{"When it last ran, and what it freed", "Its schedule"}},
}
