package pages

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	llmstxtv1 "pocketone.dev/ext/contracts/llmstxt/v1"
	robotstxtv1 "pocketone.dev/ext/contracts/robotstxt/v1"
	sitemapxmlv1 "pocketone.dev/ext/contracts/sitemapxml/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
)

// What Pages tells crawlers and agents (SPEC section 10): its pages go into the app's sitemap (sitemapxml/v1) and a
// `## Pages` section of its llms.txt (llmstxt/v1), and +config.js's `private` prefixes become robots.txt private paths
// (robotstxtv1), which both leave out.

//go:embed exports.js
var exportsSource string

// LLMsTxtHeading is the heading of Pages' section in the app's /llms.txt.
const LLMsTxtHeading = "Pages"

// listing is what Pages knows about its pages for one pb_pages tree (cached by its fingerprint).
type listing struct {
	stamp   string
	pages   []listedPage
	dynamic []*Route // [param] routes whose code exports a sitemap function
	private []string // +config.js `private`
	noLLMs  bool     // +config.js `llmsTxt: false`
}

type listedPage struct {
	path    string
	title   string
	lastmod time.Time
	sitemap bool
	llms    bool
}

type crawlerState struct {
	mu   sync.Mutex
	list *listing
}

// registerCrawlers adds Pages' sitemap source, llms.txt section and private paths to app.
func (p *Pages) registerCrawlers() {
	sitemapxmlv1.Add(p.app, sitemapxmlv1.Source{Name: Name, Entries: p.sitemapEntries})
	llmstxtv1.Add(p.app, llmstxtv1.Section{Heading: LLMsTxtHeading, Source: Name, Render: p.llmsSection})
	robotstxtv1.AddFunc(p.app, func(core.App) []robotstxtv1.Rule {
		var out []robotstxtv1.Rule
		for _, prefix := range p.listing(context.Background()).private {
			out = append(out, robotstxtv1.Rule{Disallow: prefix, Private: true, Source: Name})
		}
		return out
	})
}

// listing returns what Pages knows about its pages, rebuilt when pb_pages changes.
func (p *Pages) listing(ctx context.Context) *listing {
	t := p.Table()
	p.mu.Lock()
	stamp := p.stamp
	p.mu.Unlock()
	p.crawlers.mu.Lock()
	defer p.crawlers.mu.Unlock()
	if l := p.crawlers.list; l != nil && l.stamp == stamp {
		return l
	}
	l := &listing{stamp: stamp}
	if t != nil {
		p.buildListing(ctx, t, l)
	}
	p.crawlers.list = l
	return l
}

func (p *Pages) buildListing(ctx context.Context, t *Table, l *listing) {
	if t.Config != "" {
		if v, has, err := p.moduleExport(ctx, t.Config, "private", nil); err != nil {
			p.logger().Error("pages: can't read +config's private paths", "file", t.Config, "error", err)
		} else if has {
			list, _ := v.([]any)
			for _, item := range list {
				if s, ok := item.(string); ok && robotstxtv1.CleanPrefix(s) != "" {
					l.private = append(l.private, robotstxtv1.CleanPrefix(s))
				}
			}
		}
		if v, has, err := p.moduleExport(ctx, t.Config, "llmsTxt", nil); err == nil && has && v == false {
			l.noLLMs = true
		}
	}
	for _, r := range t.Routes {
		if r.Kind != KindPage || pageContentType(r) != "" {
			continue
		}
		dynamic := false
		for _, s := range r.Segments {
			if s.Param != "" {
				dynamic = true
			}
		}
		pg := listedPage{path: r.Pattern, sitemap: true, llms: true}
		fm, text := p.pageSource(r.File)
		if v, ok := fm["sitemap"].(bool); ok && !v {
			pg.sitemap = false
		}
		if v, ok := fm["llms"].(bool); ok && !v {
			pg.llms = false
		}
		if t, ok := toTime(fm["updated"]); ok {
			pg.lastmod = t
		}
		if r.Handler != "" {
			v, has, err := p.moduleExport(ctx, r.Handler, "sitemap", nil)
			if err != nil {
				p.logger().Error("pages: can't load a page's code for the sitemap", "file", r.Handler, "error", err)
			}
			if has && v == false {
				pg.sitemap = false
			}
			if has && v == nil && dynamic {
				l.dynamic = append(l.dynamic, r) // a sitemap function: run when the sitemap is built
			}
			if v, has, _ := p.moduleExport(ctx, r.Handler, "llms", nil); has && v == false {
				pg.llms = false
			}
		}
		if dynamic {
			continue
		}
		pg.title = pageTitle(r.File, fm, text)
		l.pages = append(l.pages, pg)
	}
	sort.Slice(l.pages, func(i, j int) bool { return l.pages[i].path < l.pages[j].path })
}

// pageSource is a page file's front matter (Markdown) and text, read for the listing.
func (p *Pages) pageSource(file string) (map[string]any, string) {
	root, err := p.open()
	if err != nil {
		return nil, ""
	}
	defer root.Close()
	b, err := root.ReadFile(file)
	if err != nil {
		return nil, ""
	}
	src := string(b)
	if strings.HasSuffix(file, ".md") {
		if fm, rest, err := splitFrontMatter(src); err == nil {
			return fm, rest
		}
	}
	return nil, src
}

var (
	titleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	h1Re    = regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`)
	tagRe   = regexp.MustCompile(`<[^>]+>`)
)

// pageTitle is a page's title for llms.txt: front matter `title`, else the first `# ` heading (Markdown) or the
// <title> or <h1> text (templates) when it's plain text, else "".
func pageTitle(file string, fm map[string]any, text string) string {
	if s, ok := fm["title"].(string); ok && strings.TrimSpace(s) != "" {
		return oneLine(s)
	}
	if strings.HasSuffix(file, ".md") {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "# ") {
				return oneLine(strings.TrimPrefix(line, "# "))
			}
		}
		return ""
	}
	for _, re := range []*regexp.Regexp{titleRe, h1Re} {
		m := re.FindStringSubmatch(text)
		if m == nil || strings.Contains(m[1], "<%") {
			continue // missing, or built by template code
		}
		if s := oneLine(html.UnescapeString(tagRe.ReplaceAllString(m[1], ""))); s != "" && !strings.ContainsAny(s, "{}") {
			return s
		}
	}
	return ""
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// sitemapEntries is Pages' sitemap source: its pages, then what [param] routes' sitemap functions list.
func (p *Pages) sitemapEntries(e *core.RequestEvent) ([]sitemapxmlv1.Entry, error) {
	l := p.listing(e.Request.Context())
	var out []sitemapxmlv1.Entry
	for _, pg := range l.pages {
		if pg.sitemap {
			out = append(out, sitemapxmlv1.Entry{Path: pg.path, LastMod: pg.lastmod})
		}
	}
	for _, r := range l.dynamic {
		v, _, err := p.moduleExport(e.Request.Context(), r.Handler, "sitemap", map[string]any{"origin": extkit.Origin(e)})
		if err != nil {
			p.logger().Error("pages: a sitemap function failed; its URLs are left out", "file", r.Handler, "error", err)
			continue
		}
		list, err := routeEntries(r, v)
		if err != nil {
			p.logger().Error("pages: a sitemap function returned something else; its URLs are left out", "file", r.Handler, "error", err)
			continue
		}
		out = append(out, list...)
	}
	return out, nil
}

// routeEntries turns what a [param] route's sitemap function returned into entries: an array of { params, lastmod }
// objects (or plain paths).
func routeEntries(r *Route, v any) ([]sitemapxmlv1.Entry, error) {
	if v == nil {
		return nil, nil
	}
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("sitemap() must return an array, got %T", v)
	}
	var out []sitemapxmlv1.Entry
	for _, item := range list {
		switch x := item.(type) {
		case string:
			out = append(out, sitemapxmlv1.Entry{Path: x})
		case map[string]any:
			params, _ := x["params"].(map[string]any)
			var b strings.Builder
			for _, s := range r.Segments {
				b.WriteString("/")
				if s.Param == "" {
					b.WriteString(s.Literal)
					continue
				}
				val := fmt.Sprint(params[s.Param])
				if params[s.Param] == nil || val == "" {
					return nil, fmt.Errorf("an entry has no params.%s", s.Param)
				}
				b.WriteString(url.PathEscape(val))
			}
			en := sitemapxmlv1.Entry{Path: b.String()}
			if en.Path == "" {
				en.Path = "/"
			}
			en.LastMod = lastmod(x["lastmod"])
			out = append(out, en)
		default:
			return nil, fmt.Errorf("an entry must be { params, lastmod } or a path, got %T", item)
		}
	}
	return out, nil
}

// lastmod reads a sitemap entry's lastmod: a Date, an RFC 3339 or YYYY-MM-DD string, or a record's date field
// (record.get("updated")); anything else is no date.
func lastmod(v any) time.Time {
	if t, ok := toTime(v); ok {
		return t
	}
	if s, ok := v.(fmt.Stringer); ok {
		v = s.String()
	}
	if s, ok := v.(string); ok {
		for _, layout := range []string{"2006-01-02 15:04:05.000Z", "2006-01-02 15:04:05Z", "2006-01-02"} {
			if t, err := time.Parse(layout, s); err == nil {
				return t
			}
		}
	}
	return time.Time{}
}

// llmsSection is Pages' `## Pages` section of llms.txt: its pages with their titles, private paths left out.
func (p *Pages) llmsSection(e *core.RequestEvent) (string, error) {
	l := p.listing(e.Request.Context())
	if l.noLLMs {
		return "", nil
	}
	private := robotstxtv1.PrivatePrefixes(p.app)
	origin := extkit.Origin(e)
	var b strings.Builder
	for _, pg := range l.pages {
		if !pg.llms || robotstxtv1.Under(pg.path, private) {
			continue
		}
		title := pg.title
		if title == "" {
			title = pg.path
		}
		title = strings.NewReplacer("[", "(", "]", ")").Replace(title)
		b.WriteString("- [" + title + "](" + origin + pg.path + ")\n")
	}
	return b.String(), nil
}

// moduleExport loads the pb_pages module file in the app's JS VM, outside any request, and returns its export key
// (exports.js). With a non-nil arg a function export is called and its result returned; with nil it isn't, and value
// is nil (a function) or the export itself.
func (p *Pages) moduleExport(ctx context.Context, file, key string, arg map[string]any) (any, bool, error) {
	var r *request
	err := js.Run(p.app, func(rt js.Runtime) error {
		r = &request{p: p, rt: rt}
		cache, st, err := r.vmCache()
		if err != nil {
			return err
		}
		r.cache, r.st = cache, st
		if cache.Get("exportOf").Nullish() {
			fn, err := rt.Eval(exportsSource, "ext/pages/exports.js")
			if err != nil {
				return err
			}
			return cache.Set("exportOf", fn)
		}
		return nil
	})
	if errors.Is(err, js.ErrNoEngine) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = js.Run(p.app, func(js.Runtime) error { r.release(); return nil }) }()
	var callArg any
	if arg != nil {
		callArg = arg
	}
	get := js.NativeFunc(func(js.Call) (any, error) { return r.cache, nil })
	out, err := js.CallContext(ctx, r.st.call, get, "exportOf", file, key, callArg)
	if err != nil {
		return nil, false, errors.New(js.Message(err))
	}
	m, _ := out.(map[string]any)
	has, _ := m["has"].(bool)
	return m["value"], has, nil
}
