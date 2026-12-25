// Package apipreview is Superdash's plugin for how to call each collection's API, with examples. So far its pages only say what they will hold.
package apipreview

import pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"

// New returns the plugin.
func New() pluginv1.Plugin { return pluginv1.Stub{Folder: "api-preview", Pages: pages} }

var pages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingDatabase, Order: 20, Label: "API preview", Path: "",
		Now: "/_classic/#/collections", About: "How to call each collection's API from your app.",
		Has: []string{"Pick a collection", "List, view, create, update, delete and realtime calls, with code", "Sign-in calls for auth collections"}},
}
