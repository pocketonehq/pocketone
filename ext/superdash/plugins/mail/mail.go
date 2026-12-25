// Package mail is Superdash's plugin for the app's sender and mail server. So far its pages only say what they will hold.
package mail

import pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"

// New returns the plugin.
func New() pluginv1.Plugin { return pluginv1.Stub{Folder: "mail", Pages: pages} }

var pages = []pluginv1.StubPage{
	{Heading: pluginv1.HeadingMail, Order: 20, Label: "Sender and server", Path: "",
		Now: "/_classic/#/settings/mail", About: "Who the app's mail comes from, and the server that sends it.",
		Has: []string{"Sender name and address", "SMTP server", "Send a test email"}},
}
