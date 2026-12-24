// Package settingsv1 is the settings/v1 contract: the settings an app's admins change for its extensions (litestream's S3
// bucket, bulkmail's sending limits), one API for all of them. Each extension registers its section with [Add]; the
// contract's provider (ext/settings) lists them, reads, saves and tests them.
//
// A wire contract at /api/_c/settings/v1. Settings an operator sets for a whole host stay in pocketone.yaml; these are
// the ones the app's own superusers change.
package settingsv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"
	"encoding/json"
	"sort"
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// Settings reads and changes the app's extension settings.
//
//contract:id settings/v1
//contract:host
//contract:js hooks
//contract:title Extension settings
//contract:allows Read, test and change the extensions' settings
//contract:allows:read Read the extensions' settings; saved secrets stay hidden
type Settings interface {
	// List names the extensions whose settings this app's admins can change.
	//
	//op: GET /
	List(ctx context.Context, a extkit.Auth) (List, error)

	// Get returns one extension's settings. Secrets come back empty, with a flag saying they're set.
	//
	//op: GET get
	Get(ctx context.Context, a extkit.Auth, in Ref) (Values, error)

	// Save replaces one extension's settings and applies them. A secret left empty keeps its saved value; null
	// removes it. Settings a host sets are read-only here.
	//
	//op: POST save
	Save(ctx context.Context, a extkit.Auth, in Change) (Values, error)

	// Test checks one extension's settings without saving them (a test write to a bucket, a test message).
	//
	//op: POST test
	Test(ctx context.Context, a extkit.Auth, in Change) (TestResult, error)
}

// Info describes one extension's settings.
type Info struct {
	Extension   string `json:"extension"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Testable    bool   `json:"testable"`
	ReadOnly    bool   `json:"readOnly"` // shown, not changed here (a host sets them)

	// Group is where the dashboard shows the section: another extension's page that renders its group ("billing"
	// shows payment processors' sections on the Billing page), or "" for a page of its own, listed under Extensions in
	// the Settings sidebar. Never a PocketBase page: use a [Notice] there.
	Group string `json:"group,omitempty"`

	// Fields describe the section's values as a form, so the dashboard renders it with no JS of the extension's own.
	// Each field's Key is a top-level key of Values. A section without fields has
	// no page unless its extension draws one (window.pocketone.settingsPages; docs/extensions.md, "A page you draw yourself").
	Fields []Field `json:"fields,omitempty"`

	// TestIf is the Key of a FieldBool: the form offers Test while that one is on. Empty: always.
	TestIf string `json:"testIf,omitempty"`

	// Notices are what the section says on PocketBase's own pages now. The provider fills them from [Noticer].
	Notices []Notice `json:"notices,omitempty"`
}

// Pages a [Notice] can be on. [PageOf] is an extension's own settings.
const (
	PageApplication = "application" // Settings → Application
	PageMail        = "mail"        // Settings → Mail settings
)

// PageOf is the page of another extension's settings, for a [Notice] about something they depend on.
func PageOf(extension string) string { return "extensions/" + extension }

// Notice is one line on a settings page of PocketBase or another extension. The dashboard shows it under the page's form, with the section's
// Title and, when the section has a page of its own, a link to it.
type Notice struct {
	Page string `json:"page"` // PageApplication, PageMail or PageOf(extension)
	Text string `json:"text"` // plain text, a sentence or two
}

// Field types.
const (
	FieldText     = "text"
	FieldTextarea = "textarea" // several lines of text (Markdown, say); dashboards without it show a one-line input
	FieldSecret   = "secret"   // Get returns it empty, with "<key>Set": true when one is saved; [Secret] reads what a save sends
	FieldBool     = "bool"
	FieldNumber   = "number"
	FieldSelect   = "select"
	FieldURL      = "url"
	FieldReadOnly = "readonly" // shown, never saved (a webhook URL to copy)
)

// Field is one value in a section's form.
type Field struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Type        string   `json:"type"` // FieldText ...
	Help        string   `json:"help,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Options     []Option `json:"options,omitempty"` // FieldSelect
	Required    bool     `json:"required,omitempty"`
	ShowIf      string   `json:"showIf,omitempty"` // the Key of a FieldBool: shown while that one is on (a saved secret always is); hidden values are kept

	// OnRemove says what stops working without a FieldSecret. The form shows it after the admin clicks Remove, before
	// they save.
	OnRemove string `json:"onRemove,omitempty"`
}

// Secret is a FieldSecret's value after a save: typed (what values has for key, as the extension read it), the saved one
// when that's empty, or none when values has null for key, which is what the form's Remove sends.
func Secret(values json.RawMessage, key, typed, saved string) string {
	if typed != "" {
		return typed
	}
	var sent map[string]any
	if json.Unmarshal(values, &sent) == nil {
		if v, ok := sent[key]; ok && v == nil {
			return ""
		}
	}
	return saved
}

// Option is one choice of a select field.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// List is the extensions with settings.
type List struct {
	Sections []Info `json:"sections"`
}

// Ref names an extension.
type Ref struct {
	Extension string `json:"extension"`
}

// Values are one extension's settings, in its own shape.
type Values struct {
	Extension string          `json:"extension"`
	Values    json.RawMessage `json:"values"`
}

// Change is settings to save or test.
type Change struct {
	Extension string          `json:"extension"`
	Values    json.RawMessage `json:"values"`
}

// TestResult says how a test went.
type TestResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// ErrUnknown: no extension with that name has settings on this app.
var ErrUnknown = &extkit.Error{Code: "unknown_extension", Message: "no settings for that extension on this app", Status: 404}

// ErrReadOnly: the extension's settings are shown here but set elsewhere (by the host).
var ErrReadOnly = &extkit.Error{Code: "read_only", Message: "these settings are set by the host", Status: 400}

// ErrNotTestable: the extension's settings have no test.
var ErrNotTestable = &extkit.Error{Code: "not_testable", Message: "these settings have no test", Status: 400}

// Section is one extension's settings, as its extension keeps them. A section the admins can change is also a
// [Saver]; one they can only see (set by the host) isn't.
type Section interface {
	Info() Info
	Get(ctx context.Context) (json.RawMessage, error)
}

// Saver is a Section whose settings the admins change. Return an *extkit.Error for a value they should fix.
type Saver interface {
	Save(ctx context.Context, values json.RawMessage) (json.RawMessage, error)
}

// Tester is a Section that can check settings without saving them.
type Tester interface {
	Test(ctx context.Context, values json.RawMessage) error
}

// Noticer is a Section with something to say on another settings page: its extension changes what that page does, or
// needs setting up because of what's set there. Return only what holds now; nothing when neither does. The notice
// links to the section's own page (Fields and no Group, or one it draws itself). A section the admins can't change needs no page, and so no Fields.
type Noticer interface {
	Notices(ctx context.Context) ([]Notice, error)
}

const storeKey = "settings/v1.sections"

type registry struct {
	mu       sync.Mutex
	sections map[string]Section
}

func registryOf(app core.App) *registry {
	return app.Store().GetOrSet(storeKey, func() any { return &registry{sections: map[string]Section{}} }).(*registry)
}

// Add registers an extension's settings on app (call it in Register). The provider of settings/v1 serves them.
func Add(app core.App, s Section) {
	r := registryOf(app)
	r.mu.Lock()
	r.sections[s.Info().Extension] = s
	r.mu.Unlock()
}

// Sections returns app's registered sections, sorted by extension name (for providers).
func Sections(app core.App) []Section {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Section, 0, len(r.sections))
	for _, s := range r.sections {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Info().Extension < out[j].Info().Extension })
	return out
}

// SectionOf returns one extension's section on app.
func SectionOf(app core.App, extension string) (Section, bool) {
	r := registryOf(app)
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sections[extension]
	return s, ok
}
