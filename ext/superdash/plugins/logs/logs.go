// Package logs is Superdash's plugin for the app's logs. So far its pages only say what they will hold.
package logs

import pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"

// New returns the plugin.
func New() pluginv1.Plugin { return pluginv1.Stub{Folder: "logs", Pages: pages} }

var pages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSystem, Order: 20, Label: "Logs", Path: "",
		Now: "/_classic/#/logs", About: "What the app logged: requests, errors and your own messages.",
		Has: []string{"Search and filter", "A chart of the last days", "One entry in full", "How long logs are kept"}},
}
