// Package application is Superdash's plugin for the app's name and address, and its request limits. So far its pages only say what they will hold.
package application

import pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"

// New returns the plugin.
func New() pluginv1.Plugin { return pluginv1.Stub{Folder: "application", Pages: pages} }

var pages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSite, Order: 10, Label: "Application", Path: "",
		Now: "/_classic/#/settings", About: "The app's name, address and color.",
		Has: []string{"Name and URL", "Accent color", "Hide the controls that change collections"}},
	{Heading: pluginv1.HeadingSystem, Order: 10, Label: "Requests", Path: "requests",
		Now: "/_classic/#/settings", About: "Which requests the app accepts, and how many.",
		Has: []string{"Rate limits", "Batch requests", "Proxies whose client IP the app trusts", "IP addresses superusers may use"}},
}
