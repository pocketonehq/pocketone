// Package storage is Superdash's plugin for where the app keeps uploaded files. So far its pages only say what they will hold.
package storage

import pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"

// New returns the plugin.
func New() pluginv1.Plugin { return pluginv1.Stub{Folder: "storage", Pages: pages} }

var pages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSystem, Order: 70, Label: "File storage", Path: "",
		Now: "/_classic/#/settings/storage", About: "Where uploaded files are kept.",
		Has: []string{"The app's disk, or S3", "Test the connection"}},
}
