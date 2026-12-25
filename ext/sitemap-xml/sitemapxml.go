// Package sitemapxml serves an app's /sitemap.xml when the app has no file of its own: every URL the sources list
// (Pages' pages, pb_public's HTML files, the app's settings, extensions and pb_hooks; sitemapxml/v1), private paths
// left out (robotstxt/v1). Past [MaxURLs] it becomes a sitemap index over /sitemap-1.xml, /sitemap-2.xml, ... It
// provides sitemapxml/v1 as the default.
//
//	app := pocketbase.New()
//	extkit.Setup(app, []extkit.Extension{kv.New(), sitemapxml.New(sitemapxml.Config{})}, nil, nil)
//
// The app's own sitemap.xml always wins: a pb_pages route, a pb_public file or a route from pb_hooks or Go answers
// first, and the generated file only fills a 404.
package sitemapxml

import (
	"context"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	robotstxtv1 "pocketone.dev/ext/contracts/robotstxt/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	sitemapxmlv1 "pocketone.dev/ext/contracts/sitemapxml/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
)

const (
	// Name is the extension's key: its pocketone.yaml switch and an instance's `extensions.<name>`.
	Name = "sitemap-xml"

	// MiddlewareID answers /sitemap.xml (and /sitemap-N.xml) when nothing else does ([extkit.Fallback]).
	MiddlewareID = "sitemapXml"

	settingsKey = "_sitemap-xml/settings" // in kv/v1
	storeKey    = "sitemap-xml"

	// cacheFor is how long the URL list is reused: sources may query the database or run page code.
	cacheFor = time.Minute
)

// MaxURLs is how many URLs one sitemap file holds (the sitemaps.org limit); past it /sitemap.xml becomes an index.
var MaxURLs = 50000

// Config configures the extension for every app.
type Config struct {
	// PublicDir is the app's static files folder, listed for HTML pages. Default: pb_public next to pb_data (where
	// `pocketbase serve` and Pocker instances keep it).
	PublicDir string
}

// Extension provides sitemapxml/v1 and serves /sitemap.xml.
type Extension struct{ Config Config }

var _ extkit.Extension = (*Extension)(nil)

// New returns the extension with cfg as every app's defaults.
func New(cfg Config) *Extension { return &Extension{Config: cfg} }

// Name implements [extkit.Extension].
func (x *Extension) Name() string { return Name }

// Contracts implements [extkit.Declarer].
func (x *Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("sitemapxml/v1", "dashboard.plugin/v1"),
		Defaults:   extkit.IDs("sitemapxml/v1"),
		Requires:   extkit.IDs("kv/v1"), // its settings are there
		WorksWith:  extkit.IDs("robotstxt/v1", "settings/v1"),
	}
}

// Register implements [extkit.Extension].
func (x *Extension) Register(app core.App, _ extkit.Config) error {
	b := builderFor(app)
	b.publicDir = x.Config.PublicDir
	if b.publicDir == "" {
		b.publicDir = filepath.Join(app.DataDir(), "..", "pb_public")
	}
	sitemapxmlv1.Contract.ProvideDefault(app, b)
	sitemapxmlv1.Add(app, sitemapxmlv1.Source{Name: "pb_public", Entries: b.publicEntries})
	sitemapxmlv1.Add(app, sitemapxmlv1.Source{Name: "settings", Entries: b.settingsEntries})
	sitemapxmlv1.Add(app, sitemapxmlv1.Source{Name: "pb_hooks", Entries: b.jsEntries})
	provideSuperdash(app)
	settingsv1.Add(app, settingsSection{b})
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		b.file.Bind(se, MiddlewareID)
		return se.Next()
	})
	return nil
}

// Settings are what the app's admins set in Settings → Extensions → sitemap.xml.
type Settings struct {
	// SkipPublic leaves pb_public's HTML files out (they're in by default).
	SkipPublic bool `json:"skipPublic"`
	// URLs is extra entries, one per line: paths on this app or absolute URLs.
	URLs string `json:"urls"`
}

// LoadSettings reads the app's sitemap.xml settings (kv/v1, `_sitemap-xml/settings`).
func LoadSettings(app core.App) (Settings, error) {
	var s Settings
	if _, err := kvv1.GetObject(app, settingsKey, &s); err != nil {
		return Settings{}, fmt.Errorf("sitemap-xml: settings: %w", err)
	}
	return s, nil
}

// SaveSettings stores the app's sitemap.xml settings.
func SaveSettings(app core.App, s Settings) error {
	if err := kvv1.SetObject(app, settingsKey, s); err != nil {
		return err
	}
	builderFor(app).forget()
	return nil
}

type cached struct {
	at      time.Time
	entries []sitemapxmlv1.Entry
}

// builder is the app's sitemapxml/v1 provider.
type builder struct {
	app       core.App
	file      *extkit.Fallback
	publicDir string

	mu    sync.Mutex
	cache map[string]cached // by origin
	js    []jsSource
}

type jsSource struct {
	fixed []sitemapxmlv1.Entry
	fn    js.Func
}

func builderFor(app core.App) *builder {
	return app.Store().GetOrSet(storeKey, func() any {
		b := &builder{app: app, cache: map[string]cached{}}
		b.file = &extkit.Fallback{Match: isSitemapPath, ContentType: "application/xml; charset=utf-8",
			CacheControl: "public, max-age=300",
			Build: func(e *core.RequestEvent) (string, bool, error) {
				if p, ok := sitemapxmlv1.Contract.Of(app); !ok || p != sitemapxmlv1.Builder(b) {
					return "", false, nil // another provider serves it its own way
				}
				return b.render(e)
			}}
		return b
	}).(*builder)
}

var partRe = regexp.MustCompile(`^/sitemap-([1-9][0-9]*)\.xml$`)

func isSitemapPath(p string) bool { return p == sitemapxmlv1.Path || partRe.MatchString(p) }

func (b *builder) forget() {
	b.mu.Lock()
	b.cache = map[string]cached{}
	b.mu.Unlock()
}

// Entries implements [sitemapxmlv1.Builder]: every source's URLs, absolute, deduplicated, private paths and
// everything left out when the app isn't to be indexed.
func (b *builder) Entries(e *core.RequestEvent) ([]sitemapxmlv1.Entry, error) {
	origin := extkit.Origin(e)
	b.mu.Lock()
	if c, ok := b.cache[origin]; ok && time.Since(c.at) < cacheFor {
		b.mu.Unlock()
		return c.entries, nil
	}
	b.mu.Unlock()

	var out []sitemapxmlv1.Entry
	if robotstxtv1.Indexable(b.app) {
		private := robotstxtv1.PrivatePrefixes(b.app)
		seen := map[string]bool{}
		for _, src := range sitemapxmlv1.Sources(b.app) {
			if src.Entries == nil {
				continue
			}
			list, err := src.Entries(e)
			if err != nil {
				b.app.Logger().Error("sitemap-xml: a source failed; it's left out", "source", src.Name, "error", err)
				continue
			}
			for _, en := range list {
				loc, urlPath, ok := absolute(origin, en)
				if !ok || seen[loc] || (urlPath != "" && robotstxtv1.Under(urlPath, private)) {
					continue
				}
				seen[loc] = true
				out = append(out, sitemapxmlv1.Entry{Loc: loc, LastMod: en.LastMod})
			}
		}
	}
	b.mu.Lock()
	b.cache[origin] = cached{at: time.Now(), entries: out}
	b.mu.Unlock()
	return out, nil
}

// Listed implements [sitemapxmlv1.Builder].
func (b *builder) Listed(e *core.RequestEvent) bool {
	if b.file.AppServesOwn() {
		return true
	}
	list, err := b.Entries(e)
	return err == nil && len(list) > 0
}

// absolute is the entry's absolute URL and, for a URL on this app, its path.
func absolute(origin string, en sitemapxmlv1.Entry) (loc, urlPath string, ok bool) {
	if l := strings.TrimSpace(en.Loc); l != "" {
		if !strings.HasPrefix(l, "http://") && !strings.HasPrefix(l, "https://") {
			return "", "", false
		}
		if strings.HasPrefix(l, origin+"/") || l == origin {
			urlPath = strings.TrimPrefix(l, origin)
		}
		return l, urlPath, true
	}
	p := strings.TrimSpace(en.Path)
	if p == "" || strings.ContainsAny(p, " \t\r\n") {
		return "", "", false
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return origin + p, p, true
}

// render writes /sitemap.xml or /sitemap-N.xml. No entries: no file (ok false, the 404 stays).
func (b *builder) render(e *core.RequestEvent) (string, bool, error) {
	list, err := b.Entries(e)
	if err != nil || len(list) == 0 {
		return "", false, err
	}
	parts := (len(list) + MaxURLs - 1) / MaxURLs
	p := e.Request.URL.Path
	if p == sitemapxmlv1.Path {
		if parts > 1 {
			return index(extkit.Origin(e), parts), true, nil
		}
		return urlset(list), true, nil
	}
	n, _ := strconv.Atoi(partRe.FindStringSubmatch(p)[1])
	if parts < 2 || n > parts {
		return "", false, nil
	}
	end := min(n*MaxURLs, len(list))
	return urlset(list[(n-1)*MaxURLs : end]), true, nil
}

func urlset(list []sitemapxmlv1.Entry) string {
	var out strings.Builder
	out.WriteString(xml.Header + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, en := range list {
		out.WriteString("  <url><loc>" + esc(en.Loc) + "</loc>")
		if !en.LastMod.IsZero() {
			out.WriteString("<lastmod>" + en.LastMod.UTC().Format(time.RFC3339) + "</lastmod>")
		}
		out.WriteString("</url>\n")
	}
	out.WriteString("</urlset>\n")
	return out.String()
}

func index(origin string, parts int) string {
	var out strings.Builder
	out.WriteString(xml.Header + `<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for i := 1; i <= parts; i++ {
		out.WriteString("  <sitemap><loc>" + esc(fmt.Sprintf("%s/sitemap-%d.xml", origin, i)) + "</loc></sitemap>\n")
	}
	out.WriteString("</sitemapindex>\n")
	return out.String()
}

func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// publicEntries lists pb_public's HTML files: index.html as its folder ("/", "/docs/"), others as themselves.
// Dotfiles and folders, _-names and 404.html are skipped.
func (b *builder) publicEntries(*core.RequestEvent) ([]sitemapxmlv1.Entry, error) {
	s, err := LoadSettings(b.app)
	if err != nil || s.SkipPublic {
		return nil, err
	}
	var out []sitemapxmlv1.Entry
	err = filepath.WalkDir(b.publicDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return filepath.SkipAll
			}
			return err
		}
		name := d.Name()
		if p != b.publicDir && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(path.Ext(name))
		if d.IsDir() || (ext != ".html" && ext != ".htm") || strings.EqualFold(name, "404.html") {
			return nil
		}
		rel, err := filepath.Rel(b.publicDir, p)
		if err != nil {
			return err
		}
		u := "/" + filepath.ToSlash(rel)
		if strings.EqualFold(name, "index.html") {
			u = strings.TrimSuffix(u, name)
		}
		if len(out) >= MaxURLs {
			return filepath.SkipAll
		}
		out = append(out, sitemapxmlv1.Entry{Path: u})
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	return out, err
}

func (b *builder) settingsEntries(*core.RequestEvent) ([]sitemapxmlv1.Entry, error) {
	s, err := LoadSettings(b.app)
	if err != nil {
		return nil, err
	}
	var out []sitemapxmlv1.Entry
	for _, l := range lines(s.URLs) {
		out = append(out, entryOf(l))
	}
	return out, nil
}

func entryOf(s string) sitemapxmlv1.Entry {
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return sitemapxmlv1.Entry{Loc: s}
	}
	return sitemapxmlv1.Entry{Path: s}
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

//go:embed jsbind.d.ts
var jsTypes string

// TypeScript declares the extension's JS API for types.d.ts (extkit/js Typer).
func (x *Extension) TypeScript() string { return jsTypes }

// BindJS implements [extkit.JSBinder]: $sitemapXml in the app's pb_hooks. A new VM (start, hooks reload) starts with
// no sources; its pb_hooks files add them again.
func (x *Extension) BindJS(app core.App, rt js.Runtime) { BindJS(app, rt) }

// BindJS binds $sitemapXml on rt for app.
func BindJS(app core.App, rt js.Runtime) {
	b := builderFor(app)
	b.mu.Lock()
	b.js = nil
	b.cache = map[string]cached{}
	b.mu.Unlock()
	_ = rt.Set("$sitemapXml", map[string]any{
		"add": js.NativeFunc(func(c js.Call) (any, error) {
			arg := c.Arg(0)
			var src jsSource
			if fn := arg.Func(); fn != nil {
				src.fn = fn
			} else {
				list, err := entriesOf(arg.Export())
				if err != nil {
					return nil, fmt.Errorf("$sitemapXml.add: %w", err)
				}
				src.fixed = list
			}
			b.mu.Lock()
			b.js = append(b.js, src)
			b.cache = map[string]cached{}
			b.mu.Unlock()
			return nil, nil
		}),
	})
}

// jsEntries runs the pb_hooks sources.
func (b *builder) jsEntries(e *core.RequestEvent) ([]sitemapxmlv1.Entry, error) {
	b.mu.Lock()
	srcs := append([]jsSource(nil), b.js...)
	b.mu.Unlock()
	var out []sitemapxmlv1.Entry
	for _, s := range srcs {
		if s.fn == nil {
			out = append(out, s.fixed...)
			continue
		}
		v, err := js.CallContext(e.Request.Context(), s.fn, map[string]any{"origin": extkit.Origin(e)})
		if err != nil {
			b.app.Logger().Error("sitemap-xml: a $sitemapXml.add function failed; it's left out", "error", js.Message(err))
			continue
		}
		list, err := entriesOf(v)
		if err != nil {
			b.app.Logger().Error("sitemap-xml: a $sitemapXml.add function returned something else; it's left out", "error", err)
			continue
		}
		out = append(out, list...)
	}
	return out, nil
}

// entriesOf reads a path, a { path, lastmod } object, or an array of either.
func entriesOf(v any) ([]sitemapxmlv1.Entry, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case string:
		return []sitemapxmlv1.Entry{entryOf(strings.TrimSpace(x))}, nil
	case []any:
		var out []sitemapxmlv1.Entry
		for _, item := range x {
			list, err := entriesOf(item)
			if err != nil {
				return nil, err
			}
			out = append(out, list...)
		}
		return out, nil
	case map[string]any:
		p, _ := x["path"].(string)
		if p == "" {
			return nil, errors.New("an entry object needs a path")
		}
		en := entryOf(strings.TrimSpace(p))
		if lm, ok := x["lastmod"]; ok && lm != nil {
			t, err := toTime(lm)
			if err != nil {
				return nil, err
			}
			en.LastMod = t
		}
		return []sitemapxmlv1.Entry{en}, nil
	}
	return nil, fmt.Errorf("expected a path, { path, lastmod } or an array of them, got %T", v)
}

func toTime(v any) (time.Time, error) {
	switch t := v.(type) {
	case time.Time:
		return t, nil
	case string:
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05.000Z", "2006-01-02 15:04:05Z", "2006-01-02"} {
			if parsed, err := time.Parse(layout, t); err == nil {
				return parsed, nil
			}
		}
		return time.Time{}, fmt.Errorf("lastmod %q isn't a date", t)
	case fmt.Stringer:
		return toTime(t.String())
	}
	return time.Time{}, fmt.Errorf("lastmod must be a date or a string, got %T", v)
}

// settingsSection is the form in Settings → Extensions.
type settingsSection struct{ b *builder }

func (s settingsSection) Info() settingsv1.Info {
	desc := "The pages /sitemap.xml lists for search engines: your Pages pages and pb_public HTML files, plus what extensions and pb_hooks add. Private paths (robots.txt) are left out. There's no file until it has a page to list."
	if s.b.file.AppServesOwn() {
		desc = "Your app serves its own /sitemap.xml (pb_public, pb_pages or a route), so it replaces the generated one and these settings don't apply."
	}
	return settingsv1.Info{Extension: Name, Title: "sitemap.xml", Description: desc, ViewPath: sitemapxmlv1.Path,
		Fields: []settingsv1.Field{
			{Key: "skipPublic", Label: "Leave out pb_public's HTML files", Type: settingsv1.FieldBool,
				Help: "By default every .html file in pb_public is listed (index.html as its folder)."},
			{Key: "urls", Label: "Extra URLs", Type: settingsv1.FieldTextarea,
				Help: "One per line: a path on this app (/pricing) or a full URL.", Placeholder: "/pricing"},
		}}
}

func (s settingsSection) Get(context.Context) (json.RawMessage, error) {
	cur, err := LoadSettings(s.b.app)
	if err != nil {
		return nil, err
	}
	return json.Marshal(cur)
}

func (s settingsSection) Save(_ context.Context, values json.RawMessage) (json.RawMessage, error) {
	var next Settings
	if err := json.Unmarshal(values, &next); err != nil {
		return nil, &extkit.Error{Code: "bad_request", Message: `expected {"skipPublic": false, "urls": ""}`, Status: 400}
	}
	if err := SaveSettings(s.b.app, next); err != nil {
		return nil, err
	}
	return json.Marshal(next)
}
