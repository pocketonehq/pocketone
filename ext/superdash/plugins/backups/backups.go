// Package backups is Superdash's plugin for the app's backups. So far its pages only say what they will hold.
package backups

import pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"

// New returns the plugin.
func New() pluginv1.Plugin { return pluginv1.Stub{Folder: "backups", Pages: pages} }

var pages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSystem, Order: 40, Label: "Backups", Path: "",
		Now: "/_classic/#/settings/backups", About: "Copies of the app's data.",
		Has: []string{"Make, download, upload and delete a backup", "Restore one", "A schedule, and where backups are kept"}},
}
