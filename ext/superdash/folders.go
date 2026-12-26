package superdash

import (
	"embed"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pagesv1 "pocketone.dev/ext/contracts/pages/v1"
	superdashv1 "pocketone.dev/ext/contracts/superdash/pages/v1"
)

// pageFiles are the dashboard's own pages: the layout around every page, and a folder for each of PocketBase's
// own features. An extension's pages come with the extension.
//
//go:embed all:pages
var pageFiles embed.FS

// AppFolder is the folder of pb_pages with the app's own pages, and its replacements for any other file.
const AppFolder = "_superdash"

// iconFolder is where the site has the icons (icons.go).
const iconFolder = "_private/icons"

// optionsFile is the framework file that gives a folder its place in the sidebar.
const optionsFile = "+superdash"

var folderName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// reserved are the names under /_/ that Superdash or the files of PocketBase's dashboard use.
var reserved = []string{"login", "logout", "color-scheme", "switch", "assets", "extensions", "extensions.js", "fonts", "images", "libs"}

// sources are Superdash's own files and those of the app's extensions, or an error when two can't live side by side.
func sources(app core.App) ([]pagesv1.Source, error) {
	own, err := fs.Sub(pageFiles, "pages")
	if err != nil {
		return nil, err
	}
	out := []pagesv1.Source{{Files: own}, {At: iconFolder, Files: iconFiles{}}}
	seen := map[string]bool{}
	for _, p := range superdashv1.Contract.All(app) {
		n := p.Name
		_, err := fs.Stat(own, n)
		switch {
		case !folderName.MatchString(n):
			return nil, fmt.Errorf("superdash: folder name %q: use lowercase letters, digits and dashes", n)
		case slices.Contains(reserved, n) || err == nil:
			return nil, fmt.Errorf("superdash: folder name %q is taken by the dashboard itself", n)
		case seen[n]:
			return nil, fmt.Errorf("superdash: two extensions have pages named %q", n)
		}
		seen[n] = true
		out = append(out, pagesv1.Source{At: n, Files: p.Files})
	}
	return out, nil
}

// newSite joins the folders into the dashboard's site. nil: the app has no Pages to serve it.
func (d *dash) newSite() (pagesv1.Site, error) {
	from, err := sources(d.app)
	if err != nil {
		return nil, err
	}
	p, ok := pagesv1.Contract.Of(d.app)
	if !ok {
		return nil, nil
	}
	o := pagesv1.Options{
		Name: Name, Base: strings.TrimSuffix(HomePath, "/"), Sources: from, Folder: AppFolder,
		Own:   []string{"+middleware.ts"}, // it checks who may see what
		Extra: []string{optionsFile},
	}
	if d.cfg.AppPages != nil && !*d.cfg.AppPages {
		o.Folder = ""
	}
	return p.Site(o)
}

// folders are the +superdash files at the top of each folder.
func (d *dash) folders() []string {
	return slices.DeleteFunc(slices.Clone(d.site.Find(optionsFile)), func(f string) bool { return strings.Count(f, "/") != 1 })
}
