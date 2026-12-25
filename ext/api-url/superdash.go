package apiurl

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "api-url", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSite, Order: 20, Label: "API URL", Path: "",
		Now: "/_classic/#/settings/extensions/api-url", About: "The API's address, when the website is somewhere else.",
		Has: []string{"The address"}},
}
