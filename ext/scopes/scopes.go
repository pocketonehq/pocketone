// Package scopes provides scopes/v1: the app's policy, which says who holds which grants. Contracts speak only scopes
// and owners; this extension turns auth collections (and a filter on the caller's own record, for roles) into grants.
//
// Three layers, each on top of the one before: extension defaults (scopesv1.AddDefault), pocketone.yaml's
// `scopes: rows:`, and the rows a superuser keeps in Settings → Extensions → Scopes. A superuser may
// switch off any default or yaml row there. Superusers hold everything, fixed.
package scopes

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	scopesv1 "pocketone.dev/ext/contracts/scopes/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/contracts/types/grant/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's key: its pocketone.yaml section and an instance's `extensions.<name>`.
const Name = "scopes"

// in kv/v1; the second is where they were while this extension was called Access
const settingsKey, oldSettingsKey = "_scopes/settings", "_access/settings"

// CacheFor is how long a principal's grants are reused when nothing tells the cache they changed (a row whose
// filter reads another collection, a default whose collection is a setting). Changes to the caller's own record and
// to Settings → Extensions → Scopes apply on the next call.
var CacheFor = 10 * time.Second

// Config is the `scopes:` section of pocketone.yaml.
type Config struct {
	Enabled *bool       `yaml:"enabled" json:"enabled" doc:"On unless false. Off, only superusers hold anything."`
	Rows    []RowConfig `yaml:"rows" json:"rows" doc:"Rows of the policy, after the extensions' defaults: who (an auth collection, or * for all of them), where (a filter on the caller's own record, optional) and grant (scopes, each optionally ending in @all to reach every owner's data). A superuser may switch any of them off in Settings → Extensions → Scopes."`
}

// RowConfig is one row in pocketone.yaml or Settings.
type RowConfig struct {
	ID          string   `yaml:"id" json:"id,omitempty" doc:"Optional; names the row so Settings can switch it off. Default yaml.<n>."`
	Who         string   `yaml:"who" json:"who" doc:"An auth collection's name, or * for every auth collection."`
	Where       string   `yaml:"where" json:"where,omitempty" doc:"A PocketBase filter on the caller's own record, like an API rule: roles.name ?= 'billing_admin'."`
	Grant       []string `yaml:"grant" json:"grant" doc:"Scopes, each optionally ending in @all: billing, billing:read@all, billing:refunds."`
	Description string   `yaml:"description" json:"description,omitempty" doc:"Why the row is there, shown in Settings."`
}

// Section is `scopes:` in pocketone.yaml.
var Section = extkit.NewSectionFunc(Name, func() Config { return Config{} }, "Who holds which scopes: auth collections, and which of their records, by a filter. Superusers always hold everything. Settings → Extensions → Scopes adds rows and switches these off.")

//go:embed ui
var uiFiles embed.FS

// Extension provides scopes/v1.
type Extension struct{}

var _ extkit.Extension = (*Extension)(nil)

// New returns the extension.
func New() *Extension { return &Extension{} }

// Name implements [extkit.Extension].
func (x *Extension) Name() string { return Name }

// Contracts implements [extkit.Declarer].
func (x *Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("scopes/v1", "superdash.pages/v1"),
		Defaults:   extkit.IDs("scopes/v1"),
		Requires:   extkit.IDs("kv/v1"), // its settings are there
		WorksWith:  extkit.IDs("settings/v1"),
	}
}

// Register implements [extkit.Extension].
func (x *Extension) Register(app core.App, cfg extkit.Config) error {
	var c Config
	if y, found := Section.Get(); found {
		c = y
	}
	var layered Config
	if err := cfg.Decode(&layered); err != nil {
		return fmt.Errorf("scopes: %w", err)
	}
	if layered.Rows != nil {
		c.Rows = layered.Rows
	}
	yaml, err := rowsOf(c.Rows, scopesv1.SourceYAML, "yaml")
	if err != nil {
		return fmt.Errorf("scopes: pocketone.yaml: %w", err)
	}
	p := &Policy{app: app, yaml: yaml, cache: map[extkit.Principal]cached{}}
	scopesv1.Contract.ProvideDefault(app, p)
	provideSuperdash(app)
	settingsv1.Add(app, settingsSection{p}) // asks for Info at once
	p.registered.Store(true)
	forget := func(e *core.RecordEvent) error {
		if e.Record.Collection().IsAuth() {
			p.forget(extkit.Principal{Collection: e.Record.Collection().Name, ID: e.Record.Id})
		}
		return e.Next()
	}
	app.OnRecordAfterUpdateSuccess().BindFunc(forget)
	app.OnRecordAfterDeleteSuccess().BindFunc(forget)
	ui, err := fs.Sub(uiFiles, "ui")
	if err != nil {
		return err
	}
	p.answerRules()
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		if err := p.sealContracts(); err != nil {
			return fmt.Errorf("scopes: %w", err)
		}
		se.UIExtensions = append(se.UIExtensions, core.UIExtension{Name: Name, FS: ui})
		// what a row can give, for the screen in PocketBase's dashboard
		extkit.ExtRoutes(se, Name).GET("/list", func(e *core.RequestEvent) error {
			list := slices.DeleteFunc(p.List(e.App), func(s scopesv1.Scope) bool {
				return strings.HasSuffix(s.Name, extkit.AllSuffix) || (!s.Contract && !s.Assignable())
			})
			return e.JSON(http.StatusOK, list)
		})
		for _, r := range yaml {
			if err := p.checkRow(r); err != nil {
				return fmt.Errorf("scopes: pocketone.yaml: %w", err)
			}
		}
		for _, r := range scopesv1.Defaults(app) {
			if r.Source == scopesv1.SourceApp {
				if err := p.checkRow(r); err != nil {
					return fmt.Errorf("scopes: %w", err)
				}
			}
		}
		if collections, err := app.FindAllCollections(core.CollectionTypeAuth); err != nil {
			return err
		} else if i := slices.IndexFunc(collections, ownField); i >= 0 {
			app.Logger().Warn("scopes: a collection has a field called scopes, so @request.auth.scopes reads that field for its accounts, not the scopes they hold", "collection", collections[i].Name)
		}
		return se.Next()
	})
	return nil
}

// Policy is scopes/v1 on one app.
type Policy struct {
	app  core.App
	yaml []scopesv1.Row

	registered atomic.Bool
	saving     sync.Mutex // one change of what's stored at a time

	sealOnce sync.Once
	sealErr  error

	mu      sync.Mutex
	cache   map[extkit.Principal]cached
	version int // of the declarations, when the cache was filled
}

type cached struct {
	grants extkit.Grants
	at     time.Time
}

var _ scopesv1.Scopes = (*Policy)(nil)

// Stored is what Settings → Extensions → Scopes keeps: its own rows, and the default and yaml rows switched off.
type Stored struct {
	Rows []RowConfig `json:"rows,omitempty"`
	Off  []string    `json:"off,omitempty"`
}

func (p *Policy) stored() (Stored, error) {
	var s Stored
	found, err := kvv1.GetObject(p.app, settingsKey, &s)
	if err != nil || found {
		return s, err
	}
	_, err = kvv1.GetObject(p.app, oldSettingsKey, &s) // until the next Save
	return s, err
}

// Rows implements [scopesv1.Scopes].
func (p *Policy) Rows(context.Context) ([]scopesv1.Row, error) {
	s, err := p.stored()
	if err != nil {
		return nil, err
	}
	own, err := rowsOf(s.Rows, scopesv1.SourceSettings, "settings")
	if err != nil {
		return nil, err
	}
	off := map[string]bool{}
	for _, id := range s.Off {
		off[id] = true
	}
	out := []scopesv1.Row{scopesv1.SuperuserRow}
	for _, r := range append(scopesv1.Defaults(p.app), p.yaml...) {
		r.Enabled = !off[r.ID]
		out = append(out, r)
	}
	return append(out, own...), nil
}

// sealContracts adds the scopes of the contracts the app offers, once. It looks contracts up, so it can't run in Register.
func (p *Policy) sealContracts() error {
	p.sealOnce.Do(func() { p.sealErr = scopesv1.Seal(p.app, extkit.ProvidedScopes(p.app)) })
	return p.sealErr
}

// List implements [scopesv1.Scopes]. A command, such as `token create`, asks without the app ever serving.
func (p *Policy) List(app core.App) []scopesv1.Scope {
	if err := p.sealContracts(); err != nil { // serving refuses to start on it
		p.app.Logger().Warn("scopes: " + err.Error())
	}
	list, _ := scopesv1.Declared(app)
	return list
}

// Grants implements [extkit.GrantSource]: the union of every enabled row the caller matches and what the other sources, such
// as the account's roles, give it. Superusers never ask (extkit gives them everything).
func (p *Policy) Grants(ctx context.Context, a extkit.Auth) (extkit.Grants, error) {
	who := a.Principal()
	if who.IsZero() || who.Collection == "" {
		return nil, nil
	}
	rows, err := p.rowGrants(ctx, who)
	if err != nil {
		return nil, err
	}
	account, err := p.app.FindRecordById(who.Collection, who.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return rows, nil
	}
	if err != nil {
		return nil, err
	}
	given, err := p.given(p.app, account, false)
	return append(slices.Clone(rows), given...), err
}

// given is what the sources beside the policy give the account. A contract's scope that no extension declared doesn't count:
// it could be one that lets its holder become a superuser. One that nothing declares counts for the app's own checks
// (undeclared), since a dashboard page may be yet to declare it, and never for a contract's.
func (p *Policy) given(app core.App, account *core.Record, undeclared bool) (extkit.Grants, error) {
	var gs extkit.Grants
	declared := p.List(app)
	for _, source := range scopesv1.Sources(app) {
		names, err := source(app, account)
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			i := slices.IndexFunc(declared, func(s scopesv1.Scope) bool { return s.Name == name })
			if i < 0 && !undeclared || i >= 0 && !declared[i].Assignable() {
				continue
			}
			g, err := extkit.ParseGrant(name)
			if err != nil || g.Scope == "*" {
				continue
			}
			gs = append(gs, g)
		}
	}
	return gs, nil
}

// held is everything an account that isn't a superuser has, whatever it's limited to.
func (p *Policy) held(app core.App, account *core.Record) (extkit.Grants, error) {
	rows, err := p.rowGrants(app.Context(), extkit.Principal{Collection: account.Collection().Name, ID: account.Id})
	if err != nil {
		return nil, err
	}
	given, err := p.given(app, account, true)
	return append(slices.Clone(rows), given...), err
}

// Can implements [scopesv1.Scopes].
func (p *Policy) Can(app core.App, auth *core.Record, scope string) (bool, error) {
	if auth == nil || !scopesv1.Within(auth, scope) {
		return false, nil
	}
	if auth.IsSuperuser() {
		return true, nil
	}
	gs, err := p.held(app, auth)
	if err != nil {
		return false, err
	}
	name, _ := granttypesv1.SplitScope(scope)
	name, everyones := strings.CutSuffix(name, extkit.AllSuffix)
	ok, all := gs.Allows(name, false)
	return ok && (all || !everyones), nil
}

// answerRules answers @request.auth.scopes in API rules and filters with what the account holds, as Can does.
func (p *Policy) answerRules() {
	p.app.OnRequestAuthField().BindFunc(func(e *core.RequestAuthFieldEvent) error {
		if e.Field != scopesv1.Field || ownField(e.Auth.Collection()) {
			return e.Next()
		}
		gs, err := p.held(e.App, e.Auth)
		if err != nil {
			return err
		}
		e.Values = []string{}
		limit, _ := extkit.AuthLimit(e.Auth)
		add := func(name string, all bool) {
			if !scopesv1.Within(e.Auth, name) {
				for _, l := range limit { // some values of it
					if n, v := granttypesv1.SplitScope(l); n == name && v != "" {
						e.Values = append(e.Values, l)
					}
				}
				return
			}
			e.Values = append(e.Values, name)
			if all {
				e.Values = append(e.Values, name+extkit.AllSuffix)
			}
		}
		for _, g := range gs {
			if g.Scope == "*" {
				for _, s := range p.List(e.App) {
					if !strings.HasSuffix(s.Name, extkit.AllSuffix) {
						add(s.Name, g.All)
					}
				}
				continue
			}
			add(g.Scope, g.All)
			if !strings.HasSuffix(g.Scope, extkit.ReadSuffix) {
				add(g.Scope+extkit.ReadSuffix, g.All)
			}
		}
		return nil
	})
}

// ownField: the collection has a field "scopes" of the app's, which then is what @request.auth.scopes reads.
func ownField(c *core.Collection) bool { return c.Fields.GetByName(scopesv1.Field) != nil }

func (p *Policy) rowGrants(ctx context.Context, who extkit.Principal) (extkit.Grants, error) {
	_, version := scopesv1.Declared(p.app)
	p.mu.Lock()
	if version != p.version { // what's declared brings rows too
		p.version, p.cache = version, map[extkit.Principal]cached{}
	}
	if c, ok := p.cache[who]; ok && time.Since(c.at) < CacheFor {
		p.mu.Unlock()
		return c.grants, nil
	}
	p.mu.Unlock()
	rows, err := p.Rows(ctx)
	if err != nil {
		return nil, err
	}
	var gs extkit.Grants
	for _, r := range rows {
		if !r.Enabled || r.Source == scopesv1.SourceFixed || (r.Who != scopesv1.EveryCollection && r.Who != who.Collection) {
			continue
		}
		if r.Where != "" && !p.matches(who, r) {
			continue
		}
		g, err := extkit.ParseGrants(r.Grant)
		if err != nil {
			p.app.Logger().Warn("scopes: a row's grants don't parse; skipping it", "row", r.ID, "error", err)
			continue
		}
		gs = append(gs, g...)
	}
	p.mu.Lock()
	p.cache[who] = cached{grants: gs, at: time.Now()}
	p.mu.Unlock()
	return gs, nil
}

// matches reports whether who's record passes r's filter. A filter that fails to run matches nobody.
func (p *Policy) matches(who extkit.Principal, r scopesv1.Row) bool {
	_, err := p.app.FindFirstRecordByFilter(who.Collection, "id = {:scopesID} && ("+r.Where+")", dbx.Params{"scopesID": who.ID})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		p.app.Logger().Warn("scopes: a row's filter fails; it matches nobody", "row", r.ID, "error", err)
	}
	return err == nil
}

func (p *Policy) forget(who extkit.Principal) {
	p.mu.Lock()
	delete(p.cache, who)
	p.mu.Unlock()
}

func (p *Policy) forgetAll() {
	p.mu.Lock()
	p.cache = map[extkit.Principal]cached{}
	p.mu.Unlock()
}

// checkRow refuses a row that names no auth collection or whose filter doesn't run on it.
func (p *Policy) checkRow(r scopesv1.Row) error {
	if err := r.Check(); err != nil {
		return err
	}
	if r.Who == scopesv1.EveryCollection {
		if r.Where != "" {
			return fmt.Errorf("row %s: a filter needs one collection, not *", r.ID)
		}
		return nil
	}
	col, err := p.app.FindCachedCollectionByNameOrId(r.Who)
	if err != nil || !col.IsAuth() {
		return fmt.Errorf("row %s: %q isn't an auth collection", r.ID, r.Who)
	}
	if r.Where != "" {
		_, err := p.app.FindFirstRecordByFilter(col.Name, "id = '' && ("+r.Where+")")
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("row %s: where %q: %v", r.ID, r.Where, err)
		}
	}
	return nil
}

// Save stores Settings → Extensions → Scopes after checking its new rows. A row that's stored already isn't checked again:
// one whose collection is gone since matches nobody, and mustn't keep a superuser from switching another off.
func (p *Policy) Save(s Stored) error {
	rows, err := rowsOf(s.Rows, scopesv1.SourceSettings, "settings")
	if err != nil {
		return err
	}
	old, err := p.stored()
	if err != nil {
		return err
	}
	for i, r := range rows {
		if slices.ContainsFunc(old.Rows, func(o RowConfig) bool { return MarshalRow(o) == MarshalRow(s.Rows[i]) }) {
			continue
		}
		if err := p.checkRow(r); err != nil {
			return err
		}
	}
	if err := kvv1.SetObject(p.app, settingsKey, s); err != nil {
		return err
	}
	if err := kvv1.Delete(p.app, oldSettingsKey); err != nil {
		return err
	}
	p.forgetAll()
	return nil
}

func rowsOf(in []RowConfig, source, prefix string) ([]scopesv1.Row, error) {
	out := make([]scopesv1.Row, 0, len(in))
	for i, c := range in {
		id := c.ID
		if id == "" {
			id = fmt.Sprintf("%s.%d", prefix, i+1)
		}
		r := scopesv1.Row{ID: id, Who: strings.TrimSpace(c.Who), Where: strings.TrimSpace(c.Where), Grant: c.Grant,
			Description: c.Description, Source: source, Enabled: true}
		if err := r.Check(); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// MarshalRow writes r as one Settings line: `who [where filter] => grant, grant`.
func MarshalRow(r RowConfig) string {
	s := r.Who
	if r.Where != "" {
		s += " where " + r.Where
	}
	return s + " => " + strings.Join(r.Grant, ", ")
}

// ParseRow reads one Settings line (see [MarshalRow]). The last => ends the filter, which may have others in its text.
func ParseRow(line string) (RowConfig, error) {
	i := strings.LastIndex(line, "=>")
	if i < 0 {
		return RowConfig{}, fmt.Errorf("%q: write who [where filter] => grant, grant", line)
	}
	head, grants := line[:i], line[i+len("=>"):]
	who, where, _ := strings.Cut(strings.TrimSpace(head), " where ")
	var gs []string
	for _, g := range strings.Split(grants, ",") {
		if g = strings.TrimSpace(g); g != "" {
			gs = append(gs, g)
		}
	}
	return RowConfig{Who: strings.TrimSpace(who), Where: strings.TrimSpace(where), Grant: gs}, nil
}

// settingsSection is Settings → Extensions → Scopes.
type settingsSection struct{ p *Policy }

func (s settingsSection) Info() settingsv1.Info {
	fields := []settingsv1.Field{}
	var rows []scopesv1.Row
	if s.p.registered.Load() { // settingsv1.Add asks from Register, before contracts can be looked up
		rows, _ = s.p.Rows(context.Background())
	}
	for _, r := range rows {
		var from string
		switch r.Source {
		case scopesv1.SourceDefault:
			from = "the " + r.Extension + " extension"
		case scopesv1.SourceApp:
			from = "the app's code"
		case scopesv1.SourceYAML:
			from = "pocketone.yaml"
		default:
			continue
		}
		help := "From " + from + "."
		if r.Description != "" {
			help = r.Description + " " + help
		}
		fields = append(fields, settingsv1.Field{Key: "row:" + r.ID, Type: settingsv1.FieldBool, Help: help,
			Label: MarshalRow(RowConfig{Who: r.Who, Where: r.Where, Grant: r.Grant})})
	}
	fields = append(fields, settingsv1.Field{Key: "rows", Label: "More rows", Type: settingsv1.FieldTextarea,
		Placeholder: "users where roles.name ?= 'billing_admin' => billing:refunds, billing:read@all",
		Help:        "One row per line: an auth collection (or * for all of them), optionally where and a filter on the caller's own record, then => and the scopes it grants. A scope ending in @all reaches every owner's data, not only the caller's own."})
	return settingsv1.Info{Extension: Name, Title: "Scopes", Fields: fields,
		Description: "Who can use what. Superusers can always do everything; that can't be changed. Each row gives the accounts it matches some scopes; an account holds every row it matches. Switch a row off to take its scopes away."}
}

func (s settingsSection) Get(ctx context.Context) (json.RawMessage, error) {
	st, err := s.p.stored()
	if err != nil {
		return nil, err
	}
	rows, err := s.p.Rows(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	for _, r := range rows {
		if switchable(r) {
			out["row:"+r.ID] = r.Enabled
		}
	}
	out["rows"] = marshalRows(st.Rows)
	return json.Marshal(out)
}

// switchable: Settings can switch the row off, but not change it.
func switchable(r scopesv1.Row) bool {
	return r.Source == scopesv1.SourceDefault || r.Source == scopesv1.SourceApp || r.Source == scopesv1.SourceYAML
}

func marshalRows(rows []RowConfig) string {
	lines := make([]string, len(rows))
	for i, r := range rows {
		lines[i] = MarshalRow(r)
	}
	return strings.Join(lines, "\n")
}

// parseRows reads the rows' text. A line that's in old already is that row, with the id and description the text leaves out.
func parseRows(text string, old []RowConfig) ([]RowConfig, error) {
	old = slices.Clone(old)
	var out []RowConfig
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		r, err := ParseRow(line)
		if err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(old, func(o RowConfig) bool { return MarshalRow(o) == MarshalRow(r) }); i >= 0 {
			r = old[i]
			old = slices.Delete(old, i, i+1)
		}
		out = append(out, r)
	}
	return out, nil
}

// errChanged: the rows aren't the ones the change was made to.
var errChanged = &extkit.Error{Code: "changed", Message: "Someone else changed the scopes. Nothing was saved: load them again.", Status: 409}

// Save changes only what values has: a switch ("row:<id>": bool), the rows as text ("rows"), or both. With "rowsWas",
// the text the rows were edited from, it refuses when they changed since.
func (s settingsSection) Save(ctx context.Context, values json.RawMessage) (json.RawMessage, error) {
	var in map[string]any
	if err := json.Unmarshal(values, &in); err != nil {
		return nil, badRequest(`expected {"row:<id>": true, ..., "rows": "users => billing"}`)
	}
	s.p.saving.Lock()
	defer s.p.saving.Unlock()
	st, err := s.p.stored()
	if err != nil {
		return nil, err
	}
	rows, err := s.p.Rows(ctx)
	if err != nil {
		return nil, err
	}
	next := Stored{Rows: st.Rows}
	switches := map[string]bool{}
	for _, r := range rows {
		if !switchable(r) {
			continue
		}
		key, on := "row:"+r.ID, r.Enabled
		switches[key] = true
		if v, ok := in[key]; ok {
			if on, ok = v.(bool); !ok {
				return nil, badRequest(key + " is true or false")
			}
		}
		if !on {
			next.Off = append(next.Off, r.ID)
		}
	}
	for key := range in {
		if strings.HasPrefix(key, "row:") && !switches[key] {
			return nil, badRequest("there's no row " + strings.TrimPrefix(key, "row:"))
		}
	}
	// a row that isn't there now, such as one of an extension that's turned off, is still off when it's back
	for _, id := range st.Off {
		if !switches["row:"+id] {
			next.Off = append(next.Off, id)
		}
	}
	if v, ok := in["rows"]; ok {
		text, ok := v.(string)
		if !ok {
			return nil, badRequest("rows is text, one row per line")
		}
		if was, ok := in["rowsWas"]; ok && was != marshalRows(st.Rows) {
			return nil, errChanged
		}
		if next.Rows, err = parseRows(text, st.Rows); err != nil {
			return nil, badRequest(err.Error())
		}
	}
	if err := s.p.Save(next); err != nil {
		var e *extkit.Error
		if errors.As(err, &e) {
			return nil, err
		}
		return nil, badRequest(err.Error())
	}
	return s.Get(ctx)
}

func badRequest(msg string) error {
	return &extkit.Error{Code: "bad_request", Message: msg, Status: 400}
}
