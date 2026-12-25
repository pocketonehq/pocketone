package llmstxt

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "llms-txt", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSite, Order: 50, Label: "llms.txt", Path: "",
		Now: "/_classic/#/settings/extensions/llms-txt", About: "What AI agents read about the site.",
		Has: []string{"Your own text", "The file as it's served"}},
}
