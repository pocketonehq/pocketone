// Package access provides access/v1: the app's policy, which says who holds which grants. Contracts speak only scopes
// and owners; this extension turns auth collections (and a filter on the caller's own record, for roles) into grants.
//
// Three layers, each on top of the one before: extension defaults (accessv1.AddDefault), pocketone.yaml's
// `access: rows:`, and the rows a superuser keeps in Settings → Access → Permissions. A superuser may
// switch off any default or yaml row there. Superusers hold everything, fixed.
package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	accessv1 "pocketone.dev/ext/contracts/access/v1"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's key: its pocketone.yaml section and an instance's `extensions.<name>`.
const Name = "access"

const settingsKey = "_access/settings" // in kv/v1

// CacheFor is how long a principal's grants are reused when nothing tells the cache they changed (a row whose
// filter reads another collection, a default whose collection is a setting). Changes to the caller's own record and
// to Settings → Access → Permissions apply on the next call.
var CacheFor = 10 * time.Second

// Config is the `access:` section of pocketone.yaml.
type Config struct {
	Enabled *bool       `yaml:"enabled" json:"enabled" doc:"On unless false. Off, only superusers hold anything."`
	Rows    []RowConfig `yaml:"rows" json:"rows" doc:"Rows of the policy, after the extensions' defaults: who (an auth collection, or * for all of them), where (a filter on the caller's own record, optional) and grant (scopes, each optionally ending in @all to reach every owner's data). A superuser may switch any of them off in Settings → Access → Permissions."`
}

// RowConfig is one row in pocketone.yaml or Settings.
type RowConfig struct {
	ID          string   `yaml:"id" json:"id,omitempty" doc:"Optional; names the row so Settings can switch it off. Default yaml.<n>."`
	Who         string   `yaml:"who" json:"who" doc:"An auth collection's name, or * for every auth collection."`
	Where       string   `yaml:"where" json:"where,omitempty" doc:"A PocketBase filter on the caller's own record, like an API rule: roles ?= 'billing_admin'."`
	Grant       []string `yaml:"grant" json:"grant" doc:"Scopes, each optionally ending in @all: billing, billing:read@all, billing:refunds."`
	Description string   `yaml:"description" json:"description,omitempty" doc:"Why the row is there, shown in Settings."`
}

// Section is `access:` in pocketone.yaml.
var Section = extkit.NewSectionFunc(Name, func() Config { return Config{} }, "The app's policy: which auth collections (and which of their records, by a filter) hold which scopes. Superusers always hold everything. Settings → Access → Permissions adds rows and switches these off.")

// Extension provides access/v1.
type Extension struct{}

var _ extkit.Extension = (*Extension)(nil)

// New returns the extension.
func New() *Extension { return &Extension{} }

// Name implements [extkit.Extension].
func (x *Extension) Name() string { return Name }

// Contracts implements [extkit.Declarer].
func (x *Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("access/v1", "superdash.pages/v1"),
		Defaults:   extkit.IDs("access/v1"),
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
		return fmt.Errorf("access: %w", err)
	}
	if layered.Rows != nil {
		c.Rows = layered.Rows
	}
	yaml, err := rowsOf(c.Rows, accessv1.SourceYAML, "yaml")
	if err != nil {
		return fmt.Errorf("access: pocketone.yaml: %w", err)
	}
	p := &Policy{app: app, yaml: yaml, cache: map[extkit.Principal]cached{}}
	accessv1.Contract.ProvideDefault(app, p)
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
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		for _, r := range yaml {
			if err := p.checkRow(r); err != nil {
				return fmt.Errorf("access: pocketone.yaml: %w", err)
			}
		}
		return se.Next()
	})
	return nil
}

// Policy is access/v1 on one app.
type Policy struct {
	app  core.App
	yaml []accessv1.Row

	registered atomic.Bool

	mu    sync.Mutex
	cache map[extkit.Principal]cached
}

type cached struct {
	grants extkit.Grants
	at     time.Time
}

var _ accessv1.Policy = (*Policy)(nil)

// Stored is what Settings → Access → Permissions keeps: its own rows, and the default and yaml rows switched off.
type Stored struct {
	Rows []RowConfig `json:"rows,omitempty"`
	Off  []string    `json:"off,omitempty"`
}

func (p *Policy) stored() (Stored, error) {
	var s Stored
	_, err := kvv1.GetObject(p.app, settingsKey, &s)
	return s, err
}

// Rows implements [accessv1.Policy].
func (p *Policy) Rows(context.Context) ([]accessv1.Row, error) {
	s, err := p.stored()
	if err != nil {
		return nil, err
	}
	own, err := rowsOf(s.Rows, accessv1.SourceSettings, "settings")
	if err != nil {
		return nil, err
	}
	off := map[string]bool{}
	for _, id := range s.Off {
		off[id] = true
	}
	out := []accessv1.Row{accessv1.SuperuserRow}
	for _, r := range append(accessv1.Defaults(p.app), p.yaml...) {
		r.Enabled = !off[r.ID]
		out = append(out, r)
	}
	return append(out, own...), nil
}

// Grants implements [extkit.GrantSource]: the union of every enabled row the caller matches. Superusers never ask
// (extkit gives them everything).
func (p *Policy) Grants(ctx context.Context, a extkit.Auth) (extkit.Grants, error) {
	who := a.Principal()
	if who.IsZero() || who.Collection == "" {
		return nil, nil
	}
	p.mu.Lock()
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
		if !r.Enabled || r.Source == accessv1.SourceFixed || (r.Who != accessv1.EveryCollection && r.Who != who.Collection) {
			continue
		}
		if r.Where != "" && !p.matches(who, r) {
			continue
		}
		g, err := extkit.ParseGrants(r.Grant)
		if err != nil {
			p.app.Logger().Warn("access: a row's grants don't parse; skipping it", "row", r.ID, "error", err)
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
func (p *Policy) matches(who extkit.Principal, r accessv1.Row) bool {
	_, err := p.app.FindFirstRecordByFilter(who.Collection, "id = {:accessID} && ("+r.Where+")", dbx.Params{"accessID": who.ID})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		p.app.Logger().Warn("access: a row's filter fails; it matches nobody", "row", r.ID, "error", err)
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
func (p *Policy) checkRow(r accessv1.Row) error {
	if err := r.Check(); err != nil {
		return err
	}
	if r.Who == accessv1.EveryCollection {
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

// Save stores Settings → Access → Permissions after checking its rows.
func (p *Policy) Save(s Stored) error {
	rows, err := rowsOf(s.Rows, accessv1.SourceSettings, "settings")
	if err != nil {
		return err
	}
	for _, r := range rows {
		if err := p.checkRow(r); err != nil {
			return err
		}
	}
	if err := kvv1.SetObject(p.app, settingsKey, s); err != nil {
		return err
	}
	p.forgetAll()
	return nil
}

func rowsOf(in []RowConfig, source, prefix string) ([]accessv1.Row, error) {
	out := make([]accessv1.Row, 0, len(in))
	for i, c := range in {
		id := c.ID
		if id == "" {
			id = fmt.Sprintf("%s.%d", prefix, i+1)
		}
		r := accessv1.Row{ID: id, Who: strings.TrimSpace(c.Who), Where: strings.TrimSpace(c.Where), Grant: c.Grant,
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

// ParseRow reads one Settings line (see [MarshalRow]).
func ParseRow(line string) (RowConfig, error) {
	head, grants, ok := strings.Cut(line, "=>")
	if !ok {
		return RowConfig{}, fmt.Errorf("%q: write who [where filter] => grant, grant", line)
	}
	who, where, _ := strings.Cut(strings.TrimSpace(head), " where ")
	var gs []string
	for _, g := range strings.Split(grants, ",") {
		if g = strings.TrimSpace(g); g != "" {
			gs = append(gs, g)
		}
	}
	return RowConfig{Who: strings.TrimSpace(who), Where: strings.TrimSpace(where), Grant: gs}, nil
}

// settingsSection is Settings → Access → Permissions.
type settingsSection struct{ p *Policy }

func (s settingsSection) Info() settingsv1.Info {
	fields := []settingsv1.Field{}
	var rows []accessv1.Row
	if s.p.registered.Load() { // settingsv1.Add asks from Register, before contracts can be looked up
		rows, _ = s.p.Rows(context.Background())
	}
	for _, r := range rows {
		if r.Source != accessv1.SourceDefault && r.Source != accessv1.SourceYAML {
			continue
		}
		from := "pocketone.yaml"
		if r.Source == accessv1.SourceDefault {
			from = "the " + r.Extension + " extension"
		}
		help := "From " + from + "."
		if r.Description != "" {
			help = r.Description + " " + help
		}
		fields = append(fields, settingsv1.Field{Key: "row:" + r.ID, Type: settingsv1.FieldBool, Help: help,
			Label: MarshalRow(RowConfig{Who: r.Who, Where: r.Where, Grant: r.Grant})})
	}
	fields = append(fields, settingsv1.Field{Key: "rows", Label: "More rows", Type: settingsv1.FieldTextarea,
		Placeholder: "users where roles ?= 'billing_admin' => billing:refunds, billing:read@all",
		Help:        "One row per line: an auth collection (or * for all of them), optionally where and a filter on the caller's own record, then => and the scopes it grants. A scope ending in @all reaches every owner's data, not only the caller's own."})
	return settingsv1.Info{Extension: Name, Title: "Access", Fields: fields,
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
		if r.Source == accessv1.SourceDefault || r.Source == accessv1.SourceYAML {
			out["row:"+r.ID] = r.Enabled
		}
	}
	lines := make([]string, len(st.Rows))
	for i, r := range st.Rows {
		lines[i] = MarshalRow(r)
	}
	out["rows"] = strings.Join(lines, "\n")
	return json.Marshal(out)
}

func (s settingsSection) Save(ctx context.Context, values json.RawMessage) (json.RawMessage, error) {
	var in map[string]any
	if err := json.Unmarshal(values, &in); err != nil {
		return nil, badRequest(`expected {"row:<id>": true, ..., "rows": "users => billing"}`)
	}
	var next Stored
	rows, err := s.p.Rows(ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.Source != accessv1.SourceDefault && r.Source != accessv1.SourceYAML {
			continue
		}
		if on, ok := in["row:"+r.ID].(bool); ok && !on {
			next.Off = append(next.Off, r.ID)
		} else if !ok && !r.Enabled {
			next.Off = append(next.Off, r.ID) // not in the form: keep it as it was
		}
	}
	text, _ := in["rows"].(string)
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		r, err := ParseRow(line)
		if err != nil {
			return nil, badRequest(err.Error())
		}
		next.Rows = append(next.Rows, r)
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
