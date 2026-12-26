// Package llmstxt serves an app's /llms.txt (llmstxt.org) when the app has no file of its own: the app's name, a
// preamble its admins write in Settings, and the sections extensions and pb_hooks add (llmstxt/v1). It provides
// llmstxt/v1 as the default.
//
//	app := pocketbase.New()
//	extkit.Setup(app, []extkit.Extension{kv.New(), llmstxt.New()}, nil, nil)
//
// The app's own llms.txt always wins: a pb_pages route, a pb_public file or a route from pb_hooks or Go answers
// first, and the generated file only fills a 404.
package llmstxt

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	llmstxtv1 "pocketone.dev/ext/contracts/llmstxt/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
)

const (
	// Name is the extension's key: its pocketone.yaml switch and an instance's `extensions.<name>`.
	Name = "llms-txt"

	// MiddlewareID is the router middleware that answers /llms.txt when nothing else does ([extkit.Fallback]).
	MiddlewareID = "llmsTxt"

	settingsKey = "_llms-txt/settings" // in kv/v1
	storeKey    = "llms-txt"
)

// Extension provides llmstxt/v1 and serves /llms.txt.
type Extension struct{}

var _ extkit.Extension = (*Extension)(nil)

// New returns the extension.
func New() *Extension { return &Extension{} }

// Name implements [extkit.Extension].
func (x *Extension) Name() string { return Name }

// Contracts implements [extkit.Declarer].
func (x *Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("llmstxt/v1", "superdash.pages/v1"),
		Defaults:   extkit.IDs("llmstxt/v1"),
		Requires:   extkit.IDs("kv/v1"), // its settings are there
		WorksWith:  extkit.IDs("settings/v1"),
	}
}

// Register implements [extkit.Extension].
func (x *Extension) Register(app core.App, _ extkit.Config) error {
	b := builderFor(app)
	llmstxtv1.Contract.ProvideDefault(app, b)
	provideSuperdash(app)
	settingsv1.Add(app, settingsSection{app})
	file := &extkit.Fallback{Path: llmstxtv1.Path, ContentType: "text/plain; charset=utf-8",
		CacheControl: "public, max-age=300", // settings and dynamic sections change
		Build: func(e *core.RequestEvent) (string, bool, error) {
			if p, ok := llmstxtv1.Contract.Of(app); !ok || p != llmstxtv1.Builder(b) {
				return "", false, nil // another provider serves it its own way
			}
			text, err := b.Build(e)
			return text, err == nil, err
		}}
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		file.Bind(se, MiddlewareID)
		bindScreens(se)
		return se.Next()
	})
	return nil
}

// Settings are what the app's admins set in Settings → Search engines → llms.txt.
type Settings struct {
	// Preamble is Markdown placed after the `# <app name>` heading, before the sections. Starting it with its own
	// `# ` heading replaces the app name.
	Preamble string `json:"preamble"`
}

// LoadSettings reads the app's llms.txt settings (kv/v1, `_llms-txt/settings`).
func LoadSettings(app core.App) (Settings, error) {
	var s Settings
	if _, err := kvv1.GetObject(app, settingsKey, &s); err != nil {
		return Settings{}, fmt.Errorf("llms-txt: settings: %w", err)
	}
	return s, nil
}

// SaveSettings stores the app's llms.txt settings.
func SaveSettings(app core.App, s Settings) error { return kvv1.SetObject(app, settingsKey, s) }

// builder is the app's llmstxt/v1 provider. Sections from pb_hooks live here, one set per JS VM: a hooks reload starts
// a fresh VM that runs every file again, so its sections replace the old VM's.
type builder struct {
	app core.App

	mu sync.Mutex
	js []llmstxtv1.Section
}

func builderFor(app core.App) *builder {
	return app.Store().GetOrSet(storeKey, func() any { return &builder{app: app} }).(*builder)
}

// Build implements [llmstxtv1.Builder].
func (b *builder) Build(e *core.RequestEvent) (string, error) {
	s, err := LoadSettings(b.app)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	preamble := strings.TrimSpace(s.Preamble)
	if !strings.HasPrefix(preamble, "# ") {
		name := strings.Join(strings.Fields(b.app.Settings().Meta.AppName), " ")
		if name == "" {
			name = "PocketBase app"
		}
		out.WriteString("# " + name + "\n\n")
	}
	if preamble != "" {
		out.WriteString(preamble + "\n\n")
	}

	b.mu.Lock()
	sections := append(llmstxtv1.Sections(b.app), b.js...)
	b.mu.Unlock()
	var order []string
	merged := map[string][]string{}
	for _, sec := range sections {
		heading := strings.Join(strings.Fields(sec.Heading), " ")
		if heading == "" {
			continue
		}
		content := sec.Content
		if sec.Render != nil {
			c, err := sec.Render(e)
			if err != nil {
				b.app.Logger().Error("llms-txt: a section failed; it's left out", "heading", heading, "source", sec.Source, "error", err)
				continue
			}
			content = c
		}
		if content = strings.TrimSpace(content); content == "" {
			continue
		}
		if _, ok := merged[heading]; !ok {
			order = append(order, heading)
		}
		merged[heading] = append(merged[heading], content)
	}
	for _, h := range order {
		out.WriteString("## " + h + "\n\n" + strings.Join(merged[h], "\n\n") + "\n\n")
	}
	return strings.TrimRight(out.String(), "\n") + "\n", nil
}

//go:embed jsbind.d.ts
var jsTypes string

// TypeScript declares the extension's JS API for types.d.ts (extkit/js Typer).
func (x *Extension) TypeScript() string { return jsTypes }

// BindJS implements [extkit.JSBinder]: $llmsTxt in the app's pb_hooks. A new VM (start, hooks reload) starts with no
// sections; its pb_hooks files add them again.
func (x *Extension) BindJS(app core.App, rt js.Runtime) { BindJS(app, rt) }

// BindJS binds $llmsTxt on rt for app.
func BindJS(app core.App, rt js.Runtime) {
	b := builderFor(app)
	b.mu.Lock()
	b.js = nil
	b.mu.Unlock()
	_ = rt.Set("$llmsTxt", map[string]any{
		"add": js.NativeFunc(func(c js.Call) (any, error) {
			heading := strings.TrimSpace(c.Arg(0).String())
			if c.Arg(0).Nullish() || heading == "" {
				return nil, errors.New("$llmsTxt.add: the first argument is the section's heading")
			}
			sec := llmstxtv1.Section{Heading: heading, Source: "pb_hooks"}
			content := c.Arg(1)
			if fn := content.Func(); fn != nil {
				sec.Render = func(e *core.RequestEvent) (string, error) {
					v, err := js.CallContext(e.Request.Context(), fn, map[string]any{"origin": extkit.Origin(e), "path": e.Request.URL.Path})
					if err != nil {
						return "", errors.New(js.Message(err))
					}
					if v == nil {
						return "", nil
					}
					s, ok := v.(string)
					if !ok {
						return "", fmt.Errorf("the function returned %T, not a string", v)
					}
					return s, nil
				}
			} else if content.Nullish() {
				return nil, errors.New("$llmsTxt.add: the second argument is the content: a string, or a function returning one")
			} else {
				sec.Content = content.String()
			}
			b.mu.Lock()
			b.js = append(b.js, sec)
			b.mu.Unlock()
			return nil, nil
		}),
	})
}

// settingsSection is the preamble form in Settings → Search engines → llms.txt.
type settingsSection struct{ app core.App }

func (s settingsSection) Info() settingsv1.Info {
	return settingsv1.Info{Extension: Name, Title: "llms.txt", ViewPath: llmstxtv1.Path,
		Description: "What /llms.txt tells AI agents about this app, unless pb_public or pb_pages has an llms.txt of its own. Extensions add their own sections, and anyone can read it.",
		Fields: []settingsv1.Field{{Key: "preamble", Label: "Preamble", Type: settingsv1.FieldTextarea,
			Help:        "Markdown after the app name, before the sections. Start it with your own # heading to replace the name.",
			Placeholder: "> What this app is, in a sentence."}}}
}

func (s settingsSection) Get(context.Context) (json.RawMessage, error) {
	cur, err := LoadSettings(s.app)
	if err != nil {
		return nil, err
	}
	return json.Marshal(cur)
}

func (s settingsSection) Save(_ context.Context, values json.RawMessage) (json.RawMessage, error) {
	var next Settings
	if err := json.Unmarshal(values, &next); err != nil {
		return nil, &extkit.Error{Code: "bad_request", Message: `expected {"preamble": "..."}`, Status: 400}
	}
	if err := SaveSettings(s.app, next); err != nil {
		return nil, err
	}
	return json.Marshal(next)
}
