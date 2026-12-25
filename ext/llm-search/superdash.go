package llmsearch

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "llm-search", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingAI, Order: 20, Label: "Search", Path: "",
		Now: "/_classic/#/settings/extensions/search", About: "Collections of documents the app can search by meaning.",
		Has: []string{"Buckets, and the sources that fill them", "Try a search, or a chat about the results", "The embedding model"}},
}
