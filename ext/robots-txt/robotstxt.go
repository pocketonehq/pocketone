// Package robotstxt serves an app's /robots.txt when the app has no file of its own: the admin UI closed, everything
// else open, the rules extensions and pb_hooks add (robotstxt/v1), and a Sitemap: line. It also sends X-Robots-Tag:
// noindex under the app's private paths, and on every response when the app isn't to be indexed at all (dev mode, or
// switched off in Settings). It provides robotstxt/v1 as the default.
//
//	app := pocketbase.New()
//	extkit.Setup(app, []extkit.Extension{robotstxt.New()}, nil, nil)
//
// The app's own robots.txt always wins: a pb_pages route, a pb_public file or a route from pb_hooks or Go answers
// first, and the generated file only fills a 404.
package robotstxt

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	robotstxtv1 "pocketone.dev/ext/contracts/robotstxt/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	sitemapxmlv1 "pocketone.dev/ext/contracts/sitemapxml/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
)

const (
	// Name is the extension's key: its pocketone.yaml switch and an instance's `extensions.<name>`.
	Name = "robots-txt"

	// MiddlewareID answers /robots.txt when nothing else does ([extkit.Fallback]).
	MiddlewareID = "robotsTxt"

	// NoIndexMiddlewareID sets X-Robots-Tag: noindex, before Pages and every route run.
	NoIndexMiddlewareID = "robotsTxtNoIndex"

	// NoIndexPriority runs the header middleware just before ext/pages' (apis.DefaultBodyLimitMiddlewarePriority + 10).
	NoIndexPriority = apis.DefaultBodyLimitMiddlewarePriority + 9

	// AdminPath is PocketBase's admin UI, closed to every crawler.
	AdminPath = "/_/"

	settingsKey = "_robots-txt/settings" // kv/v1, private to Go
	storeKey    = "robots-txt"
)

// AITrainingCrawlers are the user agents of crawlers that collect pages to train AI models, blocked when the app's
// settings say so. Fetchers that load a page because a person asked their assistant to (ChatGPT-User, Claude-User,
// Perplexity-User) aren't here: llms.txt and /mcp are for them.
var AITrainingCrawlers = []string{
	"GPTBot", "ClaudeBot", "Google-Extended", "Applebot-Extended", "CCBot", "Bytespider", "meta-externalagent",
}

// Extension provides robotstxt/v1 and serves /robots.txt.
type Extension struct{}

var _ extkit.Extension = (*Extension)(nil)

// New returns the extension.
func New() *Extension { return &Extension{} }

// Name implements [extkit.Extension].
func (x *Extension) Name() string { return Name }

// Contracts implements [extkit.Declarer].
func (x *Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{
		Implements: extkit.IDs("robotstxt/v1"),
		Defaults:   extkit.IDs("robotstxt/v1"),
		// sitemapxml/v1 is read per request (the Sitemap line), so it isn't declared: sitemap-xml works with robotstxt/v1,
		// and declaring both ways would be an ordering cycle
		WorksWith: extkit.IDs("settings/v1", "kv/v1"),
	}
}

// Register implements [extkit.Extension].
func (x *Extension) Register(app core.App, cfg extkit.Config) error {
	base, err := baseSignal(cfg)
	if err != nil {
		return fmt.Errorf("robots-txt: %w", err)
	}
	b := builderFor(app)
	b.mu.Lock()
	b.base = base
	b.mu.Unlock()
	robotstxtv1.Contract.ProvideDefault(app, b)
	robotstxtv1.Add(app, robotstxtv1.Rule{Disallow: AdminPath, Source: Name})
	robotstxtv1.AddFunc(app, b.settingsRules)
	settingsv1.Add(app, settingsSection{b})
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		b.file.Bind(se, MiddlewareID)
		se.Router.Bind(&hook.Handler[*core.RequestEvent]{Id: NoIndexMiddlewareID, Priority: NoIndexPriority, Func: b.noIndex})
		return se.Next()
	})
	return nil
}

// Settings are what the app's admins set in Settings → Extensions → robots.txt, as stored ([Form] is the page's).
type Settings struct {
	// NoIndex keeps search engines out of the whole app (staging, previews): X-Robots-Tag: noindex on every response
	// and an empty sitemap. robots.txt still lets crawlers in, so they see the header.
	NoIndex bool `json:"noIndex"`
	// BlockAITraining adds a group closing the whole app to AI training crawlers ([AITrainingCrawlers]).
	BlockAITraining bool `json:"blockAITraining"`
	// Private is path prefixes, one per line: Disallow lines, left out of the sitemap and llms.txt, and served with
	// X-Robots-Tag: noindex.
	Private string `json:"private"`
	// Disallow is extra Disallow prefixes for every crawler, one per line.
	Disallow string `json:"disallow"`

	// The Content-Signal line, each overriding pocketone.yaml's `content_signal` and the host's layers when set. Nil
	// keeps what those say; the form saves only what differs from them.

	// SignalUserAgents is the User-agent lines the Content-Signal line is for, one per line.
	SignalUserAgents *string `json:"signalUserAgents,omitempty"`
	Search           *bool   `json:"search,omitempty"`
	AIInput          *bool   `json:"aiInput,omitempty"`
	AITrain          *bool   `json:"aiTrain,omitempty"`
}

// over applies the admin's Content-Signal settings onto base.
func (s Settings) over(base ContentSignal) ContentSignal {
	c := ContentSignalConfig{Search: s.Search, AIInput: s.AIInput, AITrain: s.AITrain}
	if s.SignalUserAgents != nil {
		c.UserAgents = lines(*s.SignalUserAgents)
	}
	return base.apply(c)
}

// LoadSettings reads the app's robots.txt settings (kv/v1, private name `_robots-txt/settings`).
func LoadSettings(app core.App) (Settings, error) {
	var s Settings
	if _, err := kvv1.Get(app, settingsKey, &s); err != nil {
		return Settings{}, fmt.Errorf("robots-txt: settings: %w", err)
	}
	return s, nil
}

// SaveSettings stores the app's robots.txt settings.
func SaveSettings(app core.App, s Settings) error {
	if err := kvv1.Set(app, settingsKey, s); err != nil {
		return err
	}
	builderFor(app).forget()
	return nil
}

// builder is the app's robotstxt/v1 provider. Settings are cached in memory (only SaveSettings writes them), since
// the private-path check reads them on every request. Rules from pb_hooks live here, one set per JS VM.
type builder struct {
	app  core.App
	file *extkit.Fallback

	mu       sync.Mutex
	base     ContentSignal // defaults, pocketone.yaml and the host's layers; the admin's settings go on top
	settings *Settings
	js       []robotstxtv1.Rule
}

func builderFor(app core.App) *builder {
	return app.Store().GetOrSet(storeKey, func() any {
		b := &builder{app: app, base: DefaultContentSignal}
		b.file = &extkit.Fallback{Path: robotstxtv1.Path, ContentType: "text/plain; charset=utf-8",
			CacheControl: "public, max-age=300", // settings and contributions change
			Build: func(e *core.RequestEvent) (string, bool, error) {
				if p, ok := robotstxtv1.Contract.Of(app); !ok || p != robotstxtv1.Builder(b) {
					return "", false, nil // another provider serves it its own way
				}
				text, err := b.Build(e)
				return text, err == nil, err
			}}
		return b
	}).(*builder)
}

func (b *builder) current() Settings {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.settings == nil {
		s, err := LoadSettings(b.app)
		if err != nil {
			b.app.Logger().Error("robots-txt: can't read settings; using the defaults", "error", err)
			return Settings{}
		}
		b.settings = &s
	}
	return *b.settings
}

func (b *builder) forget() {
	b.mu.Lock()
	b.settings = nil
	b.mu.Unlock()
}

// settingsRules are the rules the settings add, and the pb_hooks ones (robotstxtv1.AddFunc).
func (b *builder) settingsRules(core.App) []robotstxtv1.Rule {
	s := b.current()
	var out []robotstxtv1.Rule
	for _, p := range lines(s.Private) {
		out = append(out, robotstxtv1.Rule{Disallow: p, Private: true, Source: "settings"})
	}
	for _, p := range lines(s.Disallow) {
		out = append(out, robotstxtv1.Rule{Disallow: p, Source: "settings"})
	}
	b.mu.Lock()
	out = append(out, b.js...)
	b.mu.Unlock()
	return out
}

// Indexable implements [robotstxtv1.Builder]: false in dev mode or when the settings say so.
func (b *builder) Indexable() bool { return !b.app.IsDev() && !b.current().NoIndex }

// Build implements [robotstxtv1.Builder].
func (b *builder) Build(e *core.RequestEvent) (string, error) {
	type group struct {
		agents []string
		signal string // the Content-Signal line's value
		lines  []string
		seen   map[string]bool
	}
	var order []string
	groups := map[string]*group{}
	add := func(agent, line string) {
		g, ok := groups[agent]
		if !ok {
			g = &group{agents: []string{agent}, seen: map[string]bool{}}
			groups[agent] = g
			order = append(order, agent)
		}
		if line != "" && !g.seen[line] {
			g.seen[line] = true
			g.lines = append(g.lines, line)
		}
	}
	add("*", "")
	var sitemaps []string
	seenSitemap := map[string]bool{}
	addSitemap := func(u string) {
		if u = strings.TrimSpace(u); u == "" || strings.ContainsAny(u, " \t\r\n") {
			return
		}
		if strings.HasPrefix(u, "/") {
			u = extkit.Origin(e) + u
		}
		if !seenSitemap[u] {
			seenSitemap[u] = true
			sitemaps = append(sitemaps, u)
		}
	}
	for _, r := range robotstxtv1.Rules(b.app) {
		agent := strings.Join(strings.Fields(r.UserAgent), " ")
		if agent == "" || r.Private {
			agent = "*"
		}
		if p := robotstxtv1.CleanPrefix(r.Disallow); p != "" {
			add(agent, "Disallow: "+p)
		}
		if p := robotstxtv1.CleanPrefix(r.Allow); p != "" {
			add(agent, "Allow: "+p)
		}
		addSitemap(r.Sitemap)
	}
	sig := b.signal()
	var others []string
	for _, a := range sig.UserAgents {
		if a == "*" {
			groups["*"].signal = sig.value()
		} else {
			others = append(others, a)
		}
	}
	if len(others) > 0 { // their own group: the line, and what every crawler is told, which they'd otherwise skip
		star := groups["*"]
		groups["\x00signal"] = &group{agents: others, signal: sig.value(), lines: append([]string(nil), star.lines...)}
		order = append(order, "\x00signal")
	}
	if b.current().BlockAITraining {
		g := &group{agents: AITrainingCrawlers, lines: []string{"Disallow: /"}}
		groups["\x00ai"] = g
		order = append(order, "\x00ai")
	}
	if sm, ok := sitemapxmlv1.Contract.Of(b.app); ok && sm.Listed(e) {
		addSitemap(sitemapxmlv1.Path)
	}

	var out strings.Builder
	for i, key := range order {
		g := groups[key]
		if i > 0 {
			out.WriteString("\n")
		}
		for _, a := range g.agents {
			out.WriteString("User-agent: " + a + "\n")
		}
		if g.signal != "" {
			out.WriteString("Content-Signal: " + g.signal + "\n")
		}
		if len(g.lines) == 0 {
			out.WriteString("Disallow:\n") // an empty Disallow allows everything (RFC 9309)
		}
		for _, l := range g.lines {
			out.WriteString(l + "\n")
		}
	}
	if len(sitemaps) > 0 {
		out.WriteString("\n")
		for _, u := range sitemaps {
			out.WriteString("Sitemap: " + u + "\n")
		}
	}
	return out.String(), nil
}

// baseSignal is the Content-Signal line before the admin's settings: defaults, pocketone.yaml, the host's layers.
func (b *builder) baseSignal() ContentSignal {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.base
}

// signal is the Content-Signal line: the base, the admin's settings on top, then search=no while the app is kept out of
// search and ai-train=no while AI training crawlers are blocked, so the line never says more than the rest of the file.
func (b *builder) signal() ContentSignal {
	s := b.current()
	sig := s.over(b.baseSignal())
	if !b.Indexable() {
		sig.Search = false
	}
	if s.BlockAITraining {
		sig.AITrain = false
	}
	return sig
}

// noIndex sets X-Robots-Tag: noindex on every response when the app isn't to be indexed, and under private prefixes.
// It's on the responses, so it applies whichever robots.txt the app serves.
func (b *builder) noIndex(e *core.RequestEvent) error {
	if p, ok := robotstxtv1.Contract.Of(b.app); ok && p == robotstxtv1.Builder(b) && e.Request.URL.Path != robotstxtv1.Path {
		if !b.Indexable() || robotstxtv1.IsPrivate(b.app, e.Request.URL.Path) {
			e.Response.Header().Set("X-Robots-Tag", "noindex, nofollow")
		}
	}
	return e.Next()
}

// lines are the non-empty, trimmed lines of s.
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

// BindJS implements [extkit.JSBinder]: $robotsTxt in the app's pb_hooks. A new VM (start, hooks reload) starts with
// no rules; its pb_hooks files add them again.
func (x *Extension) BindJS(app core.App, rt js.Runtime) { BindJS(app, rt) }

// BindJS binds $robotsTxt on rt for app.
func BindJS(app core.App, rt js.Runtime) {
	b := builderFor(app)
	b.mu.Lock()
	b.js = nil
	b.mu.Unlock()
	push := func(r robotstxtv1.Rule) {
		r.Source = "pb_hooks"
		b.mu.Lock()
		b.js = append(b.js, r)
		b.mu.Unlock()
	}
	_ = rt.Set("$robotsTxt", map[string]any{
		"add": js.NativeFunc(func(c js.Call) (any, error) {
			m, ok := c.Arg(0).Export().(map[string]any)
			if !ok {
				return nil, errors.New("$robotsTxt.add: pass an object: { disallow, allow, userAgent, sitemap }")
			}
			var r robotstxtv1.Rule
			for k, v := range m {
				s, ok := v.(string)
				if !ok {
					return nil, fmt.Errorf("$robotsTxt.add: %s must be a string", k)
				}
				switch k {
				case "disallow":
					r.Disallow = s
				case "allow":
					r.Allow = s
				case "userAgent":
					r.UserAgent = s
				case "sitemap":
					r.Sitemap = s
				default:
					return nil, fmt.Errorf("$robotsTxt.add: unknown key %q (disallow, allow, userAgent, sitemap)", k)
				}
			}
			if r.Disallow == "" && r.Allow == "" && r.Sitemap == "" {
				return nil, errors.New("$robotsTxt.add: set disallow, allow or sitemap")
			}
			push(r)
			return nil, nil
		}),
		"private": js.NativeFunc(func(c js.Call) (any, error) {
			p := robotstxtv1.CleanPrefix(c.Arg(0).String())
			if c.Arg(0).Nullish() || p == "" {
				return nil, errors.New("$robotsTxt.private: pass a path prefix, such as '/account'")
			}
			push(robotstxtv1.Rule{Disallow: p, Private: true})
			return nil, nil
		}),
	})
}

// Form is what Settings → Extensions → robots.txt shows and saves. Each choice is one drop-down, so two
// settings can't disagree; [Settings] is how they're kept.
type Form struct {
	SearchEngines    string `json:"searchEngines"` // SearchList, SearchAsk or SearchHide
	AIAnswers        string `json:"aiAnswers"`     // AIAllow or AIAsk
	AITraining       string `json:"aiTraining"`    // AIAllow, AIAsk or AIBlock
	SignalUserAgents string `json:"signalUserAgents"`
	Private          string `json:"private"`
	Disallow         string `json:"disallow"`
}

// The choices in a [Form].
const (
	SearchList = "list" // search=yes
	SearchAsk  = "ask"  // search=no
	SearchHide = "hide" // [Settings.NoIndex]

	AIAllow = "allow" // ai-input=yes, ai-train=yes
	AIAsk   = "ask"   // ai-input=no, ai-train=no
	AIBlock = "block" // [Settings.BlockAITraining]
)

// settingsSection is the form in Settings → Extensions.
type settingsSection struct{ b *builder }

func (s settingsSection) Info() settingsv1.Info {
	desc := "What this app tells search engines, AI crawlers and other bots. Extensions and your pb_hooks add their own lines."
	if s.b.file.AppServesOwn() {
		desc = "Your app serves its own /robots.txt (pb_public, pb_pages or a route), so it replaces the generated file. Only Private paths and keeping the app out of search still apply, through the X-Robots-Tag header."
	}
	if s.b.app.IsDev() {
		desc += " This app runs in dev mode, so it's kept out of search whatever Search engines says."
	}
	return settingsv1.Info{Extension: Name, Title: "robots.txt", Description: desc, ViewPath: robotstxtv1.Path,
		Fields: []settingsv1.Field{
			{Key: "searchEngines", Label: "Search engines", Type: settingsv1.FieldSelect,
				Options: []settingsv1.Option{
					{Value: SearchList, Label: "List this app"},
					{Value: SearchAsk, Label: "Ask not to be indexed"},
					{Value: SearchHide, Label: "Keep it out completely"},
				},
				Help: "Keeping it out marks every page noindex and empties the sitemap: use it for a staging or preview app. Dev mode always does."},
			{Key: "aiAnswers", Label: "AI answers", Type: settingsv1.FieldSelect,
				Options: []settingsv1.Option{
					{Value: AIAllow, Label: "Allowed"},
					{Value: AIAsk, Label: "Ask them not to"},
				},
				Help: "AI assistants and AI search using your pages to answer someone's question."},
			{Key: "aiTraining", Label: "AI training", Type: settingsv1.FieldSelect,
				Options: []settingsv1.Option{
					{Value: AIAllow, Label: "Allowed"},
					{Value: AIAsk, Label: "Ask them not to"},
					{Value: AIBlock, Label: "Block training crawlers"},
				},
				Help: "Blocking tells crawlers that collect pages to train AI models (GPTBot, ClaudeBot, Google-Extended, ...) to stay out of the whole app. Assistants fetching a page because someone asked are still let in."},
			{Key: "signalUserAgents", Label: "Crawlers these choices are for", Type: settingsv1.FieldTextarea,
				Help: "One crawler name per line; * is every crawler. Keeping the app out of search and blocking training crawlers don't depend on this list.", Placeholder: "*"},
			{Key: "private", Label: "Private paths", Type: settingsv1.FieldTextarea,
				Help: "One per line, such as /account; everything under it counts. Kept out of search, the sitemap and llms.txt. Anyone can read robots.txt: this doesn't protect anything.", Placeholder: "/account"},
			{Key: "disallow", Label: "Paths crawlers shouldn't open", Type: settingsv1.FieldTextarea,
				Help: "One per line; everything under it counts. A search engine may still list a page here if another site links to it.", Placeholder: "/search"},
		}}
}

// Get shows what applies now: the admin's value, else pocketone.yaml's, else the default.
func (s settingsSection) Get(context.Context) (json.RawMessage, error) {
	cur := s.b.current()
	sig := cur.over(s.b.baseSignal())
	f := Form{SearchEngines: SearchList, AIAnswers: AIAllow, AITraining: AIAllow,
		SignalUserAgents: strings.Join(sig.UserAgents, "\n"), Private: cur.Private, Disallow: cur.Disallow}
	switch {
	case cur.NoIndex:
		f.SearchEngines = SearchHide
	case !sig.Search:
		f.SearchEngines = SearchAsk
	}
	if !sig.AIInput {
		f.AIAnswers = AIAsk
	}
	switch {
	case cur.BlockAITraining:
		f.AITraining = AIBlock
	case !sig.AITrain:
		f.AITraining = AIAsk
	}
	return json.Marshal(f)
}

func (s settingsSection) Save(_ context.Context, values json.RawMessage) (json.RawMessage, error) {
	bad := func(format string, args ...any) (json.RawMessage, error) {
		return nil, &extkit.Error{Code: "bad_request", Message: fmt.Sprintf(format, args...), Status: 400}
	}
	var f Form
	if err := json.Unmarshal(values, &f); err != nil {
		return bad(`expected {"searchEngines": "list", "aiAnswers": "allow", "aiTraining": "ask", "signalUserAgents": "*", "private": "", "disallow": ""}`)
	}
	for _, c := range []struct {
		key, value string
		choices    []string
	}{
		{"searchEngines", f.SearchEngines, []string{SearchList, SearchAsk, SearchHide}},
		{"aiAnswers", f.AIAnswers, []string{AIAllow, AIAsk}},
		{"aiTraining", f.AITraining, []string{AIAllow, AIAsk, AIBlock}},
	} {
		if !slices.Contains(c.choices, c.value) {
			return bad("%s: %q isn't one of %s", c.key, c.value, strings.Join(c.choices, ", "))
		}
	}
	for _, p := range append(lines(f.Private), lines(f.Disallow)...) {
		if robotstxtv1.CleanPrefix(p) == "" {
			return bad("%q isn't a path prefix", p)
		}
	}
	// keep only what differs from pocketone.yaml and the host, so a later change there still reaches this app
	base := s.b.baseSignal()
	differs := func(v, base bool) *bool {
		if v == base {
			return nil
		}
		return &v
	}
	next := Settings{Private: f.Private, Disallow: f.Disallow,
		NoIndex: f.SearchEngines == SearchHide, BlockAITraining: f.AITraining == AIBlock,
		AIInput: differs(f.AIAnswers == AIAllow, base.AIInput)}
	if !next.NoIndex { // the file says search=no while it's on
		next.Search = differs(f.SearchEngines == SearchList, base.Search)
	}
	if !next.BlockAITraining { // and ai-train=no
		next.AITrain = differs(f.AITraining == AIAllow, base.AITrain)
	}
	if agents := cleanAgents(lines(f.SignalUserAgents)); len(agents) > 0 && !slices.Equal(agents, base.UserAgents) {
		joined := strings.Join(agents, "\n")
		next.SignalUserAgents = &joined
	}
	if err := SaveSettings(s.b.app, next); err != nil {
		return nil, err
	}
	return s.Get(context.Background())
}
