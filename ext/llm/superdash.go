package llm

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// provideSuperdash adds this extension's pages to Superdash. So far they only say what they will hold.
func provideSuperdash(app core.App) {
	pluginv1.Contract.Provide(app, pluginv1.Stub{Folder: "llm", Pages: superdashPages})
}

var superdashPages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingAI, Order: 10, Label: "Usage", Path: "",
		Now: "/_classic/#/settings/extensions/llm", About: "What the app's model calls used and cost.",
		Has: []string{"Dollars, calls and tokens over time", "By model, kind, person or day", "The latest calls"}},
	{Heading: pluginv1.HeadingAI, Order: 10, Label: "Providers", Path: "providers",
		Now: "/_classic/#/settings/extensions/llm", About: "Where the app's models come from.",
		Has: []string{"Add, edit and test a provider"}},
	{Heading: pluginv1.HeadingAI, Order: 10, Label: "Models", Path: "models",
		Now: "/_classic/#/settings/extensions/llm", About: "The models the providers offer.",
		Has: []string{"Search models, with prices", "Which ones the app may use"}},
	{Heading: pluginv1.HeadingAI, Order: 10, Label: "Limits", Path: "limits",
		Now: "/_classic/#/settings/extensions/llm", About: "How much the app, its users and its guests may use.",
		Has: []string{"Limits by cost, tokens or calls, a day or a month"}},
}
