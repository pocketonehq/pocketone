package robotstxt

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "robots-txt", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSite, Order: 30, Label: "robots.txt", Path: "",
		Now: "/_classic/#/settings/extensions/robots-txt", About: "What crawlers may visit.",
		Has: []string{"Whether the site may be indexed", "Your own rules", "The file as it's served"}},
}
