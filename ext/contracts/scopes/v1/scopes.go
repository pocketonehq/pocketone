// Package scopesv1 is the scopes/v1 contract: what the app's accounts may do. A scope is one thing some code can do
// ("posts:publish"). The code that checks it declares it, and nothing else makes one: an extension with [Declare], the
// app with $scopes.declare in JS or [DeclareApp] in Go. A contract's operations have scopes too, which it needs no
// declaration for.
//
// Nobody but a superuser holds a scope until something gives it to them. The policy does, a list of rows ([Row]): an auth
// collection, an optional PocketBase filter on the caller's own record ("roles.name ?= 'billing_admin'"), and the grants
// the row gives ("billing:refunds", "billing:read@all"). So does any other [Source], such as the account's roles. An
// account holds the union of what they give. An API token or a connected app of the account's can be limited to some of it,
// and never gets more.
//
// The policy's rows come in layers, each on top of the one before: the defaults of the code (an extension's [AddDefault], and
// [Scope.For]), pocketone.yaml's `scopes:`, and the rows a superuser keeps in Settings > Extensions > Scopes. A superuser
// may switch off any row of the first two. The superusers row ([SuperuserRow]) is fixed: no layer can change or remove it.
//
// [Scopes] is what a provider implements; ext/scopes is the default one.
package scopesv1

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/contracts/types/grant/v1"
	"pocketone.dev/ext/extkit"
)

// Scopes is the app's scopes and who holds them. Its provider is the gate's [extkit.GrantSource].
//
// Each method that takes an app reads with it: inside a transaction, pass the transaction's.
type Scopes interface {
	extkit.GrantSource

	// Rows is every row of the policy, in layer order: the superusers row, the code's defaults, pocketone.yaml's, Settings'.
	// Rows a superuser switched off are listed with Enabled false.
	Rows(ctx context.Context) ([]Row, error)

	// List is every scope, by name: the declared ones and those of the contracts the app offers. Call it after
	// registration.
	List(app core.App) []Scope

	// Can reports whether the account may do what the scope names: false for nil, true for a superuser, else whether
	// something gives the account the scope. When the account is limited to some scopes ([extkit.LimitAuth]), it has to be
	// one of them too, for a superuser as well. "name=value" asks about one value, and the bare name about every one.
	Can(app core.App, auth *core.Record, scope string) (bool, error)
}

// Contract is scopes/v1.
var Contract = extkit.NewContract[Scopes]("scopes/v1", extkit.One)

func init() {
	extkit.SetGrantResolver(func(app core.App) (extkit.GrantSource, bool) {
		p, ok := Contract.Of(app)
		return p, ok
	})
}

// Field is how an API rule reads what the signed-in account holds: @request.auth.scopes ?= "posts:publish".
const Field = "scopes"

// Scope is one thing an account may do, and that a token can be limited to.
type Scope struct {
	// Name is what code checks: lower-case letters, digits, ":" and "_" ("posts", "posts:publish"). Holding a scope is
	// also holding the same name with ":read" after it.
	Name string `json:"name"`
	// Label and Description are for people: "Publish posts", and what that lets someone do.
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	// Group is the heading it's listed under ("Blog").
	Group string `json:"group,omitempty"`
	// For is the auth collections whose accounts all hold it by default, "*" for every one. Each is a row of the policy,
	// which a superuser can switch off.
	For []string `json:"for,omitempty"`

	// Paths are URL path prefixes where a token limited to the scope works. It also works on a records API request whose
	// API rule asks for the scope, so a scope that only rules check needs none.
	Paths []string `json:"paths,omitempty"`
	// Methods, when not empty, limits Paths to these HTTP methods (GET also covers HEAD). Empty: every method.
	Methods []string `json:"methods,omitempty"`
	// Match is an optional guard: a token limited to the scope also works on any request it returns true for. It runs
	// before the owner is loaded, so it may look only at the request, not at e.Auth.
	Match func(e *core.RequestEvent) bool `json:"-"`
	// Collections, when not empty, are the only auth collections whose accounts can hold it.
	Collections []string `json:"collections,omitempty"`
	// Values, when set, lets a token hold the scope for some values only ("instances=abc123"), e.g. record ids. The bare
	// name means every value. Paths and Match don't see values: whoever serves the scope's requests checks them.
	Values *Values `json:"values,omitempty"`

	// Extension is the extension that declared it, "" for the app's own. Set by [Declare].
	Extension string `json:"extension,omitempty"`
	// From is the file that declared one of the app's own, for messages.
	From string `json:"from,omitempty"`
	// Contract: operations of a contract the app offers need it. Set by the provider.
	Contract bool `json:"contract,omitempty"`
}

// Values describes what a scope's values are.
type Values struct {
	// Description says what a value is ("an instance id"); token screens show it.
	Description string `json:"description"`
	// Check, if set, vets a value when a token is created for owner (e.g. that owner owns that record); an error refuses
	// the token.
	Check func(owner *core.Record, value string) error `json:"-"`
}

// Infrastructure reports whether the scope only reaches PocketOne's own routes (contract APIs under /api/_c/): a client
// that needs one asks for it; consent pages and MCP don't offer it otherwise.
func (s Scope) Infrastructure() bool {
	if s.Match != nil || len(s.Paths) == 0 {
		return false
	}
	return !slices.ContainsFunc(s.Paths, func(p string) bool { return !strings.HasPrefix(p, "/api/_c/") })
}

// OnPaths reports whether the scope has requests of its own, besides what API rules ask for.
func (s Scope) OnPaths() bool { return len(s.Paths) > 0 || s.Match != nil }

// Assignable reports whether a superuser can give the scope to accounts, such as in a role: something declares it, and it
// isn't for superusers alone. A contract's scope that no extension declares can still be granted by a row of the policy.
func (s Scope) Assignable() bool {
	return !(s.Contract && s.Extension == "") &&
		(len(s.Collections) == 0 || slices.ContainsFunc(s.Collections, func(c string) bool { return c != core.CollectionNameSuperusers }))
}

// NameMax is how long a scope's name can be.
const NameMax = 64

// CheckName reports what's wrong with a scope's name, if anything.
func CheckName(name string) error {
	g, err := extkit.ParseGrant(name)
	if err != nil || g.Scope == "*" || strings.HasPrefix(name, ":") || strings.HasPrefix(name, "_") || strings.TrimSpace(name) != name {
		return fmt.Errorf(`%q isn't a scope's name: use lower-case letters, digits, ":" and "_", such as "posts:publish"`, name)
	}
	if len(name) > NameMax {
		return fmt.Errorf("the scope name %q is longer than %d characters", name, NameMax)
	}
	if name == "offline_access" {
		return fmt.Errorf("%q can't be a scope's name: OAuth uses it for something else", name)
	}
	return nil
}

// Within reports whether auth's limit, if it has one ([extkit.AuthLimit]), leaves it the scope: "name=value" for one value,
// the bare name for every one.
func Within(auth *core.Record, scope string) bool {
	limit, limited := extkit.AuthLimit(auth)
	if !limited {
		return true
	}
	name, value := granttypesv1.SplitScope(strings.TrimSuffix(scope, extkit.AllSuffix)) // a limit says nothing about whose
	return slices.ContainsFunc(limit, func(l string) bool {
		n, v := granttypesv1.SplitScope(l)
		return extkit.Covers(n, name) && (v == "" || v == value)
	})
}

// Can is [Scopes.Can] for any of several scopes. Without a provider of scopes/v1, only a superuser holds any.
func Can(app core.App, auth *core.Record, anyOf ...string) (bool, error) {
	if auth == nil {
		return false, nil
	}
	if auth.IsSuperuser() {
		_, limited := extkit.AuthLimit(auth)
		return !limited || slices.ContainsFunc(anyOf, func(s string) bool { return Within(auth, s) }), nil
	}
	p, ok := Contract.Of(app)
	if !ok {
		return false, nil
	}
	for _, scope := range anyOf {
		if can, err := p.Can(app, auth, scope); can || err != nil {
			return can, err
		}
	}
	return false, nil
}

// List is [Scopes.List], none without a provider.
func List(app core.App) []Scope {
	if p, ok := Contract.Of(app); ok {
		return p.List(app)
	}
	return nil
}

// Find is the scope called name.
func Find(app core.App, name string) (Scope, bool) {
	all := List(app)
	if i := slices.IndexFunc(all, func(s Scope) bool { return s.Name == name }); i >= 0 {
		return all[i], true
	}
	return Scope{}, false
}

// CanLimit reports whether a token of account's can be limited to s: the account holds it, or it's a contract's, whose
// operations check that themselves. A superuser's can't be limited to one that only API rules check, since those don't
// count for superusers.
func CanLimit(app core.App, account *core.Record, s Scope) (bool, error) {
	switch {
	case strings.HasSuffix(s.Name, extkit.AllSuffix) || len(s.Collections) > 0 && !slices.Contains(s.Collections, account.Collection().Name):
		return false, nil
	case s.Contract:
		return true, nil
	case account.IsSuperuser():
		return s.OnPaths(), nil
	}
	return Can(app, account, s.Name)
}

// Who values.
const (
	EveryCollection = "*" // every auth collection
)

// Sources of a row.
const (
	SourceFixed    = "fixed"    // the superusers row
	SourceDefault  = "default"  // an extension's default (Extension names it)
	SourceApp      = "app"      // the app's own code, by a scope's For
	SourceYAML     = "yaml"     // pocketone.yaml's `scopes:`
	SourceSettings = "settings" // Settings > Extensions > Scopes
)

// Row is one line of the policy.
type Row struct {
	// ID names the row, stably: "<extension>.<name>" for defaults, "for.<scope>.<collection>" for a scope's
	// [Scope.For], "yaml.<n>" and "settings.<n>" for the others. A superuser switches any but those last off by its ID.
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

type defaultRow struct {
	ext string
	d   Default
}

// AddDefault registers extension's default row on app. A superuser may switch it off in Settings > Extensions > Scopes.
func AddDefault(app core.App, extension string, d Default) {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.version++
	for i, x := range r.defaults {
		if x.ext == extension && x.d.Name == d.Name {
			r.defaults[i].d = d
			return
		}
	}
	r.defaults = append(r.defaults, defaultRow{ext: extension, d: d})
}

// Defaults are the rows that the app's code brings: extensions' defaults, and one for each collection a scope is declared
// for (enabled; the provider applies what a superuser switched off).
func Defaults(app core.App) []Row {
	scopes, _ := Declared(app)
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Row, 0, len(r.defaults))
	for _, x := range r.defaults {
		who := x.d.Who
		if x.d.WhoOf != nil {
			who = x.d.WhoOf()
		}
		out = append(out, Row{ID: x.ext + "." + x.d.Name, Who: who, Where: x.d.Where, Grant: x.d.Grant,
			Description: x.d.Description, Source: SourceDefault, Extension: x.ext, Enabled: true})
	}
	for _, s := range scopes {
		for _, who := range s.For {
			row := Row{ID: "for." + s.Name + "." + who, Who: who, Grant: []string{s.Name}, Description: s.Label + ".",
				Source: SourceApp, Enabled: true}
			if s.Extension != "" {
				row.Source, row.Extension = SourceDefault, s.Extension
			}
			out = append(out, row)
		}
	}
	return out
}

// Source gives accounts scopes, beside the policy: it answers with what it gives this one, as grants ("posts",
// "billing@all"). It's never asked about a superuser. A contract's scope counts only if an extension declared it
// ([Scope.Assignable]).
type Source func(app core.App, account *core.Record) ([]string, error)

type registry struct {
	mu        sync.Mutex
	version   int // goes up with each change
	defaults  []defaultRow
	scopes    []Scope // extensions'
	app       []appScopes
	contracts []Scope // of the contracts the app offers, once the provider calls Seal
	sources   []Source
	err       error // the first bad declaration of an extension
}

type appScopes struct {
	by   string
	list []Scope
}

func registryOf(app core.App) *registry {
	return app.Store().GetOrSet("scopes/v1.registry", func() any { return &registry{} }).(*registry)
}

// AddSource has source give accounts scopes. Call it in Register.
func AddSource(app core.App, source Source) {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sources = append(r.sources, source)
}

// Sources is what [AddSource] was given, for a provider.
func Sources(app core.App) []Source {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.sources)
}

func place(s Scope) string {
	switch {
	case s.Extension != "":
		return "the " + s.Extension + " extension"
	case s.From != "":
		return s.From
	}
	return "the app"
}

func twice(a, b Scope) error {
	if from := place(a); from != place(b) {
		return fmt.Errorf("the scope %q is declared twice: in %s and in %s", a.Name, from, place(b))
	}
	return fmt.Errorf("the scope %q is declared twice in %s", a.Name, place(a))
}

func check(s Scope) error {
	if err := CheckName(s.Name); err != nil {
		return err
	}
	if s.Label == "" {
		return fmt.Errorf("the scope %q has no label: say what it lets someone do", s.Name)
	}
	if slices.Contains(s.For, core.CollectionNameSuperusers) {
		return fmt.Errorf("the scope %q: superusers hold every scope already", s.Name)
	}
	return nil
}

func named(list []Scope, name string) int {
	return slices.IndexFunc(list, func(s Scope) bool { return s.Name == name })
}

// Declare says which scopes an extension's code checks, so they can be given to accounts and tokens can be limited to them.
// Call it in Register. Their names start with the extension's own ("bulkmail", "bulkmail:send"). One named like a scope of
// the extension's contracts ("billing:refunds") is that scope: declaring it lets a superuser give it to accounts, whose
// calls of the operations that need it then pass. Where those are about someone's own things, "@all" after the name
// ("billing@all") is the same for everyone's. Leave out a scope that would let its holder become a superuser.
//
// A bad declaration, or a second one of a name, stops the app when it starts.
func Declare(app core.App, extension string, scopes ...Scope) {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range scopes {
		s.Extension, s.Contract = extension, false
		if s.Group == "" {
			s.Group = strings.ToUpper(extension[:1]) + strings.ReplaceAll(extension[1:], "-", " ")
		}
		if err := r.add(s); err != nil && r.err == nil {
			r.err = err
		}
	}
	r.version++
}

func (r *registry) add(s Scope) error {
	if err := check(s); err != nil {
		return fmt.Errorf("extension %s: %w", s.Extension, err)
	}
	// a contract's scope has "_" where the extension's name may have "-"
	if first, _, _ := strings.Cut(strings.TrimSuffix(s.Name, extkit.AllSuffix), ":"); strings.ReplaceAll(first, "_", "-") != s.Extension {
		return fmt.Errorf("extension %s declares the scope %q: its name must be %q or start with %q", s.Extension, s.Name, s.Extension, s.Extension+":")
	}
	if i := named(r.scopes, s.Name); i >= 0 {
		return twice(r.scopes[i], s)
	}
	for _, a := range r.app {
		if i := named(a.list, s.Name); i >= 0 {
			return twice(s, a.list[i])
		}
	}
	r.scopes = append(r.scopes, s)
	return nil
}

// DeclareApp says which scopes the app's own code checks, in place of what the same caller (by) said before: call it with
// all of them, each time the app starts. $scopes.declare does it for JS, and an app written in Go does it before it starts.
// A name that is already declared, or that a contract the app offers uses, is an error, and then nothing changes. The
// app's names can't end in "@all".
func DeclareApp(app core.App, by string, scopes ...Scope) error {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	list := make([]Scope, 0, len(scopes))
	for _, s := range scopes {
		s.Extension, s.Contract = "", false
		if err := check(s); err != nil {
			return err
		}
		if strings.HasSuffix(s.Name, extkit.AllSuffix) {
			return fmt.Errorf("the scope %q: only an extension's can end in %s", s.Name, extkit.AllSuffix)
		}
		if i := named(list, s.Name); i >= 0 {
			return twice(list[i], s)
		}
		if i := named(r.scopes, s.Name); i >= 0 {
			return twice(r.scopes[i], s)
		}
		if named(r.contracts, s.Name) >= 0 {
			return taken(s)
		}
		for _, a := range r.app {
			if i := named(a.list, s.Name); i >= 0 && a.by != by {
				return twice(a.list[i], s)
			}
		}
		list = append(list, s)
	}
	i := slices.IndexFunc(r.app, func(a appScopes) bool { return a.by == by })
	if i < 0 {
		i, r.app = len(r.app), append(r.app, appScopes{by: by})
	}
	if !reflect.DeepEqual(r.app[i].list, list) { // a page's are said again each time one opens
		r.app[i].list = list
		r.version++
	}
	return nil
}

func taken(s Scope) error {
	return fmt.Errorf("the scope %q in %s has the name of one of PocketOne's own: give it another", s.Name, place(s))
}

// Seal takes the scopes of the contracts the app offers, which are known after registration, for a provider. The error is the
// first declaration that can't be kept.
func Seal(app core.App, offered []extkit.WireScope) error {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	r.contracts = nil
	for _, w := range offered {
		if i := named(r.contracts, w.Name); i >= 0 {
			r.contracts[i].Paths = append(r.contracts[i].Paths, w.Paths...)
			continue
		}
		for _, a := range r.app {
			if i := named(a.list, w.Name); i >= 0 {
				return taken(a.list[i])
			}
		}
		label := w.Title
		if label == "" {
			label = w.Name
		}
		r.contracts = append(r.contracts, Scope{Name: w.Name, Label: label, Description: w.Description, Paths: slices.Clone(w.Paths), Contract: true})
	}
	r.version++
	return nil
}

// Declared is every scope that's known, by name, for a provider: the extensions', the app's own and the contracts'. The
// version is another number after each change.
func Declared(app core.App) (list []Scope, version int) {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	list = slices.Clone(r.scopes)
	for _, c := range r.contracts {
		if i := named(list, c.Name); i >= 0 { // the words are the extension's, and the paths both's
			list[i].Contract, list[i].Paths = true, append(slices.Clone(list[i].Paths), c.Paths...)
			continue
		}
		list = append(list, c)
	}
	for _, a := range r.app {
		list = append(list, a.list...)
	}
	slices.SortFunc(list, func(a, b Scope) int { return strings.Compare(a.Name, b.Name) })
	return list, r.version
}
