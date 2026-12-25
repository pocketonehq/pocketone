package sitemapxml

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "sitemap-xml", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSite, Order: 40, Label: "sitemap.xml", Path: "",
		Now: "/_classic/#/settings/extensions/sitemap-xml", About: "The pages search engines should know about.",
		Has: []string{"Pages to add and leave out", "The file as it's served"}},
}
