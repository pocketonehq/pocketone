// Package schema is Superdash's plugin for the app's collections: their fields and rules, and moving them between apps. So far its pages only say what they will hold.
package schema

import pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"

// New returns the plugin.
func New() pluginv1.Plugin { return pluginv1.Stub{Folder: "schema", Pages: pages} }

var pages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingDatabase, Order: 10, Label: "Fields and rules", Path: "",
		Now: "/_classic/#/collections", About: "Create collections, and change their fields, indexes and API rules.",
		Has: []string{"Create, rename, duplicate and delete a collection", "Fields and their options", "API rules, indexes and view queries", "Sign-in options and email templates of auth collections"}},
	{Heading: pluginv1.HeadingDatabase, Order: 10, Label: "Diagram", Path: "diagram",
		Now: "/_classic/#/collections", About: "How the app's collections relate to each other.",
		Has: []string{"Each collection with its fields", "A line for every relation", "System collections, shown or hidden"}},
	{Heading: pluginv1.HeadingDatabase, Order: 10, Label: "Export", Path: "export",
		Now: "/_classic/#/settings/export-collections", About: "Save the app's collections as JSON, without their records.",
		Has: []string{"Choose the collections", "Copy the JSON or download it"}},
	{Heading: pluginv1.HeadingDatabase, Order: 10, Label: "Import", Path: "import",
		Now: "/_classic/#/settings/import-collections", About: "Bring collections in from another app's export.",
		Has: []string{"Paste the JSON or load a file", "Merge with the app's collections or replace them", "Review every change before it's made"}},
}
