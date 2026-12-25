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

// menuGroup is a part of the sidebar: items under a label that isn't a link.
type menuGroup struct {
	Label string
	Items []menuItem
}

// menuItem is an item in the sidebar. It opens its first tab.
type menuItem struct {
	Label string
	Tabs  []menuLink
	// Current is the item's aria-current: "page" when its first tab is this page, "true" when this page is one of its others.
	Current string
}

// Path is where the item leads.
func (m menuItem) Path() string { return m.Tabs[0].Path }

type menuLink struct {
	Label, Path string
	Current     string // the link's aria-current: "page" when it's this page, "true" when this page is under it
}

// placedTabs are one plugin's tabs of an item, with their place there.
type placedTabs struct {
	order int
	tabs  []menuLink
}

// menu is the sidebar: an item for each heading, with every plugin's tabs for it, in the groups of [pluginv1.Groups]. A
// group with no items is left out. A plugin that fails is left out, so the rest of the dashboard works.
func (d *dash) menu(e *core.RequestEvent, plugin, path string) []menuGroup {
	byHeading := map[string][]placedTabs{}
	var usual, own []string
	for _, g := range pluginv1.Groups {
		usual = append(usual, g.Headings...)
	}
	here := -1 // the length of the current tab's path: the longest one this page is under
	var current *menuLink
	for _, p := range d.plugins {
		sections, err := p.Menu(e)
		if err != nil {
			d.app.Logger().Error("superdash: a plugin's menu failed", "plugin", p.Name(), "error", err)
			continue
		}
		for _, s := range sections {
			if !slices.Contains(usual, s.Heading) && !slices.Contains(own, s.Heading) {
				own = append(own, s.Heading)
			}
			tabs := make([]menuLink, len(s.Links))
			for i, l := range s.Links {
				tabs[i] = menuLink{Label: l.Label, Path: pluginPath(p.Name(), l.Path)}
				if p.Name() == plugin && len(l.Path) > here && within(path, l.Path) {
					here, current = len(l.Path), &tabs[i]
				}
			}
			byHeading[s.Heading] = append(byHeading[s.Heading], placedTabs{s.Order, tabs})
		}
	}
	if current != nil {
		current.Current = "true"
		if here == len(path) {
			current.Current = "page"
		}
	}
	var out []menuGroup
	for _, g := range pluginv1.Groups {
		headings := g.Headings
		if g.Label == pluginv1.GroupFeatures {
			headings = slices.Concat(headings, own)
		}
		if items := menuItems(headings, byHeading); len(items) > 0 {
			out = append(out, menuGroup{g.Label, items})
		}
	}
	return out
}

// menuItems are the items for headings, without those that have no tabs.
func menuItems(headings []string, byHeading map[string][]placedTabs) []menuItem {
	var out []menuItem
	for _, h := range headings {
		slices.SortStableFunc(byHeading[h], func(a, b placedTabs) int { return a.order - b.order })
		m := menuItem{Label: h}
		for _, t := range byHeading[h] {
			m.Tabs = append(m.Tabs, t.tabs...)
		}
		for i, t := range m.Tabs {
			if t.Current != "" {
				m.Current = "true"
				if i == 0 {
					m.Current = t.Current
				}
			}
		}
		if len(m.Tabs) > 0 {
			out = append(out, m)
		}
	}
	return out
}

// Item is the sidebar item this page is under, when it has more than one tab; else nil, and the page has its own heading.
func (p PageData) Item() *menuItem {
	for _, g := range p.Menu {
		for i, m := range g.Items {
			if m.Current != "" && len(m.Tabs) > 1 {
				return &g.Items[i]
			}
		}
	}
	return nil
}

// OnTab says whether this page is a tab itself, so the tab names it.
func (p PageData) OnTab() bool {
	if m := p.Item(); m != nil {
		for _, t := range m.Tabs {
			if t.Current == "page" {
				return true
			}
		}
	}
	return false
}

// within says whether path is the page at parent or one under it.
func within(path, parent string) bool {
	return parent == "" || path == parent || strings.HasPrefix(path, parent+"/")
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
		for _, l := range page.Parents {
			data.Parents = append(data.Parents, menuLink{Label: l.Label, Path: pluginPath(p.Name(), l.Path)})
		}
		return d.render(e, "page", http.StatusOK, data)
	}
}
