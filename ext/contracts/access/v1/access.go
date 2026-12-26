// Package accessv1 is the access/v1 contract: the app's policy, which says who holds which grants. Contracts speak
// only scopes and owners (ext/extkit's access.go); this is the one place auth collections and roles turn into grants.
//
// The policy is an ordered list of rows: an auth collection, an optional PocketBase filter on the caller's own record
// ("roles ?= 'billing_admin'"), and the grants the row gives ("billing:refunds", "billing:read@all"). A caller holds
// the union of the grants of every enabled row it matches; matching none, nothing. Three layers, each on top of the one
// before: extension defaults (registered here, in Go), pocketone.yaml's app `access:`, and the rows a superuser keeps
// in Settings → Access → Permissions. A superuser may switch off any default or yaml row. The superusers row
// ([SuperuserRow]) is fixed: no layer can change or remove it.
package accessv1

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// Policy is the app's policy. Its provider is the gate's [extkit.GrantSource].
type Policy interface {
	extkit.GrantSource

	// Rows is every row, in layer order: the superusers row, extension defaults, pocketone.yaml's, Settings'. Rows a
	// superuser switched off are listed with Enabled false.
	Rows(ctx context.Context) ([]Row, error)
}

// Contract is access/v1.
var Contract = extkit.NewContract[Policy]("access/v1", extkit.One)

func init() {
	extkit.SetGrantResolver(func(app core.App) (extkit.GrantSource, bool) {
		p, ok := Contract.Of(app)
		return p, ok
	})
}

// Who values.
const (
	EveryCollection = "*" // every auth collection
)

// Sources of a row.
const (
	SourceFixed    = "fixed"    // the superusers row
	SourceDefault  = "default"  // an extension's default (Extension names it)
	SourceYAML     = "yaml"     // pocketone.yaml's app `access:`
	SourceSettings = "settings" // Settings → Access → Permissions
)

// Row is one line of the policy.
type Row struct {
	// ID names the row, stably: "<extension>.<name>" for defaults, "yaml.<n>" and "settings.<n>" for the others. A
	// superuser switches a default or yaml row off by its ID.
	ID string `json:"id"`
	// Who is an auth collection's name, or "*" for every auth collection.
	Who string `json:"who"`
	// Where, when set, is a PocketBase filter run against the caller's own record (the syntax of API rules):
	// "role = 'admin'", "roles.name ?= 'billing_admin'", "verified = true".
	Where string `json:"where,omitempty"`
	// Grant is what the row gives: scopes, each optionally reaching every owner ("billing", "billing:read@all").
	Grant []string `json:"grant"`
	// Description says why the row is there, for Settings.
	Description string `json:"description,omitempty"`
	// Source and Extension say where it came from.
	Source    string `json:"source"`
	Extension string `json:"extension,omitempty"`
	// Enabled is false for a default or yaml row a superuser switched off.
	Enabled bool `json:"enabled"`
}

// SuperuserRow is fixed: superusers hold every scope, reaching every owner. Nothing can change it.
var SuperuserRow = Row{ID: "superusers", Who: core.CollectionNameSuperusers, Grant: []string{"*" + extkit.AllSuffix},
	Description: "Superusers can do everything. Fixed.", Source: SourceFixed, Enabled: true}

// Check reports what's wrong with r, if anything (the provider also checks Where against the collection).
func (r Row) Check() error {
	if strings.TrimSpace(r.Who) == "" {
		return fmt.Errorf("row %s: who is empty: name an auth collection, or * for all of them", r.ID)
	}
	if r.Who == core.CollectionNameSuperusers {
		return fmt.Errorf("row %s: superusers already hold everything; that row is fixed", r.ID)
	}
	if len(r.Grant) == 0 {
		return fmt.Errorf("row %s: it grants nothing", r.ID)
	}
	if _, err := extkit.ParseGrants(r.Grant); err != nil {
		return fmt.Errorf("row %s: %w", r.ID, err)
	}
	return nil
}

// Default is a row an extension ships. Register it with [AddDefault] in Register.
type Default struct {
	Name        string        // unique within the extension; the row's ID is "<extension>.<name>"
	Who         string        // an auth collection's name, or "*"
	WhoOf       func() string // read at each call instead of Who, for a collection that's a setting (billing's owners)
	Where       string
	Grant       []string
	Description string
}

const storeKey = "access/v1.defaults"

type registry struct {
	mu   sync.Mutex
	list []defaultRow
}

type defaultRow struct {
	ext string
	d   Default
}

func registryOf(app core.App) *registry {
	return app.Store().GetOrSet(storeKey, func() any { return &registry{} }).(*registry)
}

// AddDefault registers extension's default row on app. A superuser may switch it off in
// Settings → Access → Permissions.
func AddDefault(app core.App, extension string, d Default) {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, x := range r.list {
		if x.ext == extension && x.d.Name == d.Name {
			r.list[i].d = d
			return
		}
	}
	r.list = append(r.list, defaultRow{ext: extension, d: d})
}

// Defaults are app's extension defaults as rows (enabled; the provider applies what a superuser switched off).
func Defaults(app core.App) []Row {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Row, 0, len(r.list))
	for _, x := range r.list {
		who := x.d.Who
		if x.d.WhoOf != nil {
			who = x.d.WhoOf()
		}
		out = append(out, Row{ID: x.ext + "." + x.d.Name, Who: who, Where: x.d.Where, Grant: x.d.Grant,
			Description: x.d.Description, Source: SourceDefault, Extension: x.ext, Enabled: true})
	}
	return out
}
