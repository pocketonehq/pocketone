// Package crons is Superdash's plugin for the app's scheduled jobs. So far its pages only say what they will hold.
package crons

import pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"

// New returns the plugin.
func New() pluginv1.Plugin { return pluginv1.Stub{Folder: "crons", Pages: pages} }

var pages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingSystem, Order: 30, Label: "Scheduled jobs", Path: "",
		Now: "/_classic/#/settings/crons", About: "Jobs the app runs on a schedule.",
		Has: []string{"Every job, with its schedule", "Run one now"}},
}
