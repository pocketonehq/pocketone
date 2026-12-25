package apitokens

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "api-tokens", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingAccess, Order: 30, Label: "API tokens", Path: "",
		Now: "/_classic/#/settings/extensions/api-tokens", About: "Tokens that let scripts and other apps in.",
		Has: []string{"Create a token, with what it may do", "When each was last used", "Revoke a token"}},
}
