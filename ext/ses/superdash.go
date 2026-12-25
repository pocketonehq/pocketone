package ses

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "ses", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingMail, Order: 30, Label: "Amazon SES", Path: "",
		Now: "/_classic/#/settings/extensions/ses", About: "Hear about bounces and complaints from Amazon SES.",
		Has: []string{"The settings", "A checklist of the setup steps", "Send a test bounce"}},
}
