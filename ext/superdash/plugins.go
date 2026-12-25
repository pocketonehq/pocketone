package superdash

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
	"pocketone.dev/ext/superdash/plugins/apipreview"
	"pocketone.dev/ext/superdash/plugins/application"
	"pocketone.dev/ext/superdash/plugins/backups"
	"pocketone.dev/ext/superdash/plugins/collections"
	"pocketone.dev/ext/superdash/plugins/crons"
	"pocketone.dev/ext/superdash/plugins/logs"
	"pocketone.dev/ext/superdash/plugins/mail"
	"pocketone.dev/ext/superdash/plugins/schema"
	"pocketone.dev/ext/superdash/plugins/sql"
	"pocketone.dev/ext/superdash/plugins/storage"
	"pocketone.dev/ext/superdash/plugins/superusers"
)

var pluginName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// reserved are the names under /_/ that Superdash or the files of PocketBase's dashboard use.
var reserved = []string{"login", "logout", "assets", "extensions", "fonts", "images", "libs"}

// builtin are Superdash's own plugins: the features of PocketBase itself. An extension's pages come with the extension.
func builtin() []pluginv1.Plugin {
	return []pluginv1.Plugin{
		collections.New(),
		schema.New(),
		apipreview.New(),
		sql.New(),
		mail.New(),
		application.New(),
		superusers.New(),
		logs.New(),
		crons.New(),
		backups.New(),
		storage.New(),
	}
}

// plugins are Superdash's own and those of the app's extensions, or an error when two can't live side by side.
func plugins(app core.App) ([]pluginv1.Plugin, error) {
	all := append(builtin(), pluginv1.Contract.All(app)...)
	seen := map[string]bool{}
	for _, p := range all {
		n := p.Name()
		switch {
		case !pluginName.MatchString(n):
			return nil, fmt.Errorf("superdash: plugin name %q: use lowercase letters, digits and dashes", n)
		case slices.Contains(reserved, n):
			return nil, fmt.Errorf("superdash: plugin name %q is taken by the dashboard itself", n)
		case seen[n]:
			return nil, fmt.Errorf("superdash: two plugins are named %q", n)
		}
		seen[n] = true
	}
	return all, nil
}

// pluginPath is the address of a plugin's page.
func pluginPath(plugin, path string) string {
	return HomePath + plugin + "/" + (&url.URL{Path: path}).EscapedPath()
}

type menuSection struct {
	Heading string
	Links   []menuLink
}

type menuLink struct {
	Label, Path string
	Current     bool
}

// placedLinks are one plugin's links under a heading, with their place there.
type placedLinks struct {
	order int
	links []menuLink
}

// menu is the sidebar: every plugin's sections, those with the same heading as one. The usual headings come first, in
// their own order. A plugin that fails is left out, so the rest of the dashboard works.
func (d *dash) menu(e *core.RequestEvent, plugin, path string) []menuSection {
	byHeading := map[string][]placedLinks{}
	headings := slices.Clone(pluginv1.Headings)
	for _, p := range d.plugins {
		sections, err := p.Menu(e)
		if err != nil {
			d.app.Logger().Error("superdash: a plugin's menu failed", "plugin", p.Name(), "error", err)
			continue
		}
		for _, s := range sections {
			if !slices.Contains(headings, s.Heading) {
				headings = append(headings, s.Heading)
			}
			links := placedLinks{order: s.Order}
			for _, l := range s.Links {
				links.links = append(links.links, menuLink{Label: l.Label, Path: pluginPath(p.Name(), l.Path),
					Current: p.Name() == plugin && l.Path == path})
			}
			byHeading[s.Heading] = append(byHeading[s.Heading], links)
		}
	}
	var out []menuSection
	for _, h := range headings {
		slices.SortStableFunc(byHeading[h], func(a, b placedLinks) int { return a.order - b.order })
		m := menuSection{Heading: h}
		for _, l := range byHeading[h] {
			m.Links = append(m.Links, l.links...)
		}
		if len(m.Links) > 0 {
			out = append(out, m)
		}
	}
	return out
}

func (d *dash) pluginPage(p pluginv1.Plugin) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if !d.signedIn(e) {
			return d.signIn(e, http.StatusUnauthorized, "", "")
		}
		path := strings.Trim(e.Request.PathValue(apis.StaticWildcardParam), "/")
		data := d.page(e, p.Name(), path)
		page, err := p.Page(e, path)
		switch {
		case err != nil:
			d.app.Logger().Error("superdash: a plugin's page failed", "plugin", p.Name(), "path", path, "error", err)
			data.Title, data.Error = "Something went wrong", "This page couldn't be shown. The app's log says why."
			return d.render(e, "page", http.StatusInternalServerError, data)
		case page == nil:
			data.Title, data.Error = "Not found", "There's no such page, or your account can't open it."
			return d.render(e, "page", http.StatusNotFound, data)
		}
		data.Title, data.Body = page.Title, page.Body
		return d.render(e, "page", http.StatusOK, data)
	}
}
