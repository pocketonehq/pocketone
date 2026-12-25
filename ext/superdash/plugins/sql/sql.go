// Package sql is Superdash's plugin for an SQL console. So far its pages only say what they will hold.
package sql

import pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"

// New returns the plugin.
func New() pluginv1.Plugin { return pluginv1.Stub{Folder: "sql", Pages: pages} }

var pages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingDatabase, Order: 30, Label: "SQL console", Path: "",
		Now: "/_classic/#/settings/sql", About: "Run SQL against the app's database.",
		Has: []string{"Run a query and see its rows", "Queries you ran recently", "Export the result as CSV"}},
}
