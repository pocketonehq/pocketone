// Package pagesv1 is the pages/v1 contract: more sites made of Pages files (templates, their .ts code, layouts,
// middleware), beside the app's own pb_pages. A site's files can come from several places, such as folders built into
// extensions and one of the app's, and work as one folder.
//
// Provided by ext/pages; consumed by the dashboard (Superdash).
package pagesv1

import (
	"io/fs"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// Pages makes sites.
type Pages interface {
	// Site returns a site made of o's files. Call it once per site, when the app starts serving. It adds no routes: the
	// caller decides which requests get to it, and calls [Site.Serve] for those.
	Site(o Options) (Site, error)
}

// Options say what a site is made of.
type Options struct {
	// Name tells the app's sites apart: lowercase letters, digits and dashes.
	Name string

	// Base is the address the site is under, such as "/_". Its index page is at Base + "/".
	Base string

	// Sources are the site's files. They work as one folder: a page gets the layouts, middleware and _private files of
	// every folder above it, wherever each comes from. When two have the same file, the later source's is used; a
	// template also replaces an earlier one of the same name in another format (index.tsx for index.ets).
	Sources []Source

	// Folder is a folder of pb_pages whose files join the site after the Sources, read as they change. It starts with _,
	// so the app's own site doesn't serve it. It needn't exist. Empty: none.
	Folder string

	// Own are files that only the first source may have, such as "+middleware.ts"; another source's is ignored.
	Own []string

	// Extra are the site's own kinds of framework file, by name without extension, such as "+superdash": .ts or .js, in any
	// folder. Pages never serves or runs them; [Site.Find] lists them.
	Extra []string
}

// Source is some of a site's files.
type Source struct {
	At    string // the site's folder they're in, such as "bulkmail"; empty for the top
	Files fs.FS
}

// Site is one site.
type Site interface {
	// Serve answers e's request, whatever its method. An address the site doesn't have gets its +404 page. The signed-in
	// account is e.Auth, which page code reads as ctx.auth.
	Serve(e *core.RequestEvent) error

	// Static reports whether urlPath is a static file of the site, which is served without running any page code.
	Static(urlPath string) bool

	// Find lists the site's framework files of one of [Options].Extra's kinds, as paths from the top of the site.
	Find(kind string) []string
}

// Contract is pages/v1.
var Contract = extkit.NewContract[Pages]("pages/v1", extkit.One)
