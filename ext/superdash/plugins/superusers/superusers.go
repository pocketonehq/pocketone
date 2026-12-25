// Package superusers is Superdash's plugin for the accounts that can do everything. So far its pages only say what they will hold.
package superusers

import pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"

// New returns the plugin.
func New() pluginv1.Plugin { return pluginv1.Stub{Folder: "superusers", Pages: pages} }

var pages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingAccess, Order: 10, Label: "Superusers", Path: "",
		Now: "/_classic/#/collections?collection=_superusers", About: "The accounts that can do everything in this app.",
		Has: []string{"Add and remove superusers", "Change a password", "Sign an account out everywhere"}},
}
