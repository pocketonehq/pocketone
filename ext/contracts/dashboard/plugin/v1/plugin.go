// Package pluginv1 is the dashboard.plugin/v1 contract: what an extension adds to the app's dashboard, as sections of
// its sidebar and pages of its own. The dashboard asks every plugin on each page it serves, and draws what they
// answer; a plugin renders only its page's content.
//
// Provided by any extension with something to show; consumed by the dashboard (Superdash).
package pluginv1

import (
	"html/template"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// Plugin adds pages to the dashboard, and the sidebar links that lead to them.
//
// In both methods e.Auth is the signed-in account, never nil. The plugin decides what that account may see: the
// dashboard lets every signed-in account ask for every page.
type Plugin interface {
	// Name is the plugin's folder in the dashboard's address: the pages of "collections" are under /_/collections/.
	// Lowercase letters, digits and dashes.
	Name() string

	// Menu is the plugin's part of the sidebar for this account; none when there's nothing for it.
	Menu(e *core.RequestEvent) ([]Section, error)

	// Page is the page at path, which is what follows the plugin's folder: "posts" for /_/collections/posts, "" for
	// the folder itself. nil: there's no such page, or not for this account.
	Page(e *core.RequestEvent, path string) (*Page, error)
}

// Section is a heading in the sidebar with links under it. Sections with the same heading, from any plugin, are drawn as
// one; [Headings] says where the usual ones go.
type Section struct {
	Heading string
	// Order is where these links go under a heading that plugins share: lower first, and in the order of the plugins
	// when equal. PocketOne's own plugins use steps of 10, so there's room between them.
	Order int
	Links []Link
}

// Link leads to one of the plugin's own pages.
type Link struct {
	Label string
	Path  string // as Page gets it
}

// Page is a page's content.
type Page struct {
	Title string // the page's heading, and its name in the browser tab
	// Body goes under the title. Plain HTML gets the dashboard's look; its Content-Security-Policy refuses inline
	// scripts and styles. Render it with html/template, which escapes the values.
	Body template.HTML
}

// Contract is dashboard.plugin/v1.
var Contract = extkit.NewContract[Plugin]("dashboard.plugin/v1", extkit.Many)
