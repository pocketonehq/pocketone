// Package superdash is a PocketOne extension: a dashboard at /_/ that superusers and the app's own users sign in to.
// Its pages are Pages files (pages/v1), joined from its own, the extensions' and the app's. The session is an HttpOnly
// cookie.
//
// PocketBase mounts its own dashboard as the wildcard /_/{path...}. Superdash answers for those addresses in a
// middleware, before the route, so PocketBase's code is unchanged. PocketBase's
// dashboard opens at /_/ itself until a superuser chooses this one (switch.go).
package superdash

import (
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"

	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	scopesv1 "pocketone.dev/ext/contracts/scopes/v1"
	templatesv1 "pocketone.dev/ext/contracts/templates/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's name.
const Name = "superdash"

// TemplateSet is the name of the sign-in page's template set (templates/v1).
const TemplateSet = "superdash"

// The paths it serves.
const (
	HomePath   = "/_/"
	LoginPath  = "/_/login"
	LogoutPath = "/_/logout"
)

const sessionCookie = "pb_superdash"

//go:embed superdash.d.ts
var jsTypes string

// TypeScript implements the JS engine's Typer (extkit/js): the types of +superdash.ts and of what pages share.
func (*Extension) TypeScript() string { return jsTypes }

//go:embed templates/superdash
var templateFiles embed.FS

// Config is the extension's settings (pocketone.yaml's `superdash:` section).
type Config struct {
	// AppPages is whether the app's own files in pb_pages/_superdash are used. Default: true. Turn it off to open the
	// dashboard when one of them breaks it.
	AppPages *bool `json:"app_pages"`
}

// Settings is pocketone.yaml's `superdash` section.
type Settings struct {
	Enabled  *bool `yaml:"enabled" doc:"On unless false. Off, PocketBase's own dashboard is the only one."`
	AppPages *bool `yaml:"app_pages" doc:"Whether the app's own files in pb_pages/_superdash are used. On unless false."`
}

// Section is the `superdash` section of pocketone.yaml.
var Section = extkit.NewSection(Name, Settings{}, "Superdash, the other dashboard at /_/: on or off, and whether the app's own pages in it are used.")

// Layer is the section as the extension's settings.
func (s Settings) Layer() map[string]any {
	m := map[string]any{}
	if s.Enabled != nil {
		m["enabled"] = *s.Enabled
	}
	if s.AppPages != nil {
		m["app_pages"] = *s.AppPages
	}
	return m
}

// Extension is the dashboard.
type Extension struct{ cfg Config }

var _ extkit.Extension = (*Extension)(nil)

// New returns the extension.
func New(cfg Config) *Extension { return &Extension{cfg: cfg} }

// Name implements [extkit.Extension].
func (*Extension) Name() string { return Name }

// Contracts implements [extkit.Declarer].
func (*Extension) Contracts() extkit.Contracts {
	// without Pages, PocketBase's own dashboard stays at /_/; the sign-in page is a template
	// set a project can eject
	return extkit.Contracts{Requires: extkit.IDs("kv/v1"), WorksWith: extkit.IDs("pages/v1", "superdash.pages/v1", "templates/v1", "roles/v1")}
}

// Register implements [extkit.Extension].
func (x *Extension) Register(app core.App, layers extkit.Config) error {
	cfg := x.cfg
	if err := layers.Decode(&cfg); err != nil {
		return err
	}
	files, err := fs.Sub(templateFiles, "templates/superdash")
	if err != nil {
		return err
	}
	builtin, err := templatesv1.Parse(files, nil)
	if err != nil {
		return err
	}
	templatesv1.Add(app, TemplateSet, files)

	d := &dash{app: app, cfg: cfg, builtin: builtin}
	app.OnRecordAfterDeleteSuccess().BindFunc(func(e *core.RecordEvent) error {
		if !e.Record.Collection().IsAuth() {
			return e.Next()
		}
		if err := kvv1.Delete(e.App, prefsName(e.Record)); err != nil {
			e.App.Logger().Error("superdash: deleting an account's preferences", "error", err)
		}
		return e.Next()
	})
	// a new collection with the same name gets the same id
	app.OnCollectionAfterDeleteSuccess().BindFunc(func(e *core.CollectionEvent) error {
		if err := SetSignIn(e.App, e.Collection, false); err != nil {
			e.App.Logger().Error("superdash: a deleted collection may still sign in", "collection", e.Collection.Name, "error", err)
		}
		return e.Next()
	})
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		d.api.router = se.Router
		if d.site, err = d.newSite(); err != nil {
			return err
		}
		if d.site == nil {
			app.Logger().Warn("superdash: it needs the Pages extension, which is off; PocketBase's dashboard stays at " + HomePath)
			return se.Next()
		}
		se.Router.Bind(loadSession())
		se.Router.Bind(&hook.Handler[*core.RequestEvent]{
			Id: "superdashPages", Priority: apis.DefaultBodyLimitMiddlewarePriority - 1, Func: d.serve, // it sets its own body limit
		})
		d.routes(se.Router)
		d.partsRoutes(se.Router)
		d.stockRoutes(se)
		stock, err := stockExtension()
		if err != nil {
			return err
		}
		se.UIExtensions = append(se.UIExtensions, stock)
		return se.Next()
	})
	return nil
}

// ours reports whether urlPath is one of the dashboard's pages or files. The rest under /_/ are the sign-in and sign-out
// forms, and the files of PocketBase's own dashboard.
func ours(urlPath string) bool {
	path, ok := strings.CutPrefix(urlPath, HomePath)
	first, _, _ := strings.Cut(path, "/")
	return ok && !slices.Contains(reserved, first)
}

// serve answers for the dashboard's pages, once it's known who is asking. The files at the top (the look of the sign-in
// page) are for everyone, a folder's for whoever is signed in, and its pages for the accounts it allows
// (pages/+middleware.ts).
func (d *dash) serve(e *core.RequestEvent) error {
	path := e.Request.URL.Path
	if !ours(path) {
		return e.Next()
	}
	if path == HomePath && d.opensStock(e) {
		e.Response.Header().Set("Cache-Control", "no-store") // the same address can be Superdash next time
		return e.Next()
	}
	if d.site.Static(path) && !strings.Contains(strings.TrimPrefix(path, HomePath), "/") {
		return d.site.Serve(e)
	}
	if !d.signedIn(e) {
		status := http.StatusUnauthorized
		if path == HomePath {
			status = http.StatusOK
		}
		return d.signIn(e, status)
	}
	if err := http.NewCrossOriginProtection().Check(e.Request); err != nil {
		return errCrossOrigin(e, err)
	}
	if path == partsPath { // its routes check who it is
		return e.Next()
	}
	// A superuser's upload can be as large as the collection's file fields allow, which PocketBase checks when the page
	// passes it on.
	if !e.Auth.IsSuperuser() {
		e.Request.Body = http.MaxBytesReader(e.Response, e.Request.Body, apis.DefaultMaxBodySize)
	}
	return d.open(e, "")
}

// open answers e with one of the dashboard's pages or files. classic is only for the page of that name (pages/classic.ts).
func (d *dash) open(e *core.RequestEvent, classic string) error {
	if !d.site.Static(e.Request.URL.Path) {
		nonce := pageHeaders(e)
		allowPanels(e)
		page := map[string]any{
			"nonce": nonce, "folders": d.folders(), "stock": hasStock(), "scheme": colorScheme(e), "allowMap": func() { allowMap(e) },
			"version": version(), "classic": classic, "account": d.shownAs(e.Auth), "signsIn": d.allows, "setSignIn": func(c *core.Collection, on bool) error { return SetSignIn(e.App, c, on) },
			"can":     func(scopes []string) (bool, error) { return scopesv1.Can(e.App, e.Auth, scopes...) },
			"declare": func(named string) string { return d.declare(e, named) },
			"lucide":  strings.TrimSpace(lucideVersion), "findIcons": func(search string, limit int) map[string]any {
				found, total := findIcons(search, limit)
				names := make([]any, len(found))
				for i, icon := range found {
					names[i] = icon.Name
				}
				return map[string]any{"names": names, "total": total}
			},
		}
		e.Set("superdash", page) // for pages/_private/superdash.ts
	}
	return d.site.Serve(e)
}

// declare declares the scopes that the app's pages describe in their +superdash.ts: scopesv1.DeclareApp, on every page,
// since the files can change. It says what's wrong with them, if anything. What a page calls its item in the sidebar can
// depend on who is looking, so after the first time only a superuser's count.
func (d *dash) declare(e *core.RequestEvent, named string) string {
	if d.declared.Swap(true) && !e.Auth.IsSuperuser() {
		return ""
	}
	var scopes []scopesv1.Scope
	err := json.Unmarshal([]byte(named), &scopes)
	if err == nil {
		err = scopesv1.DeclareApp(e.App, Name, scopes...)
	}
	if err != nil {
		e.App.Logger().Error("superdash: the pages' scopes weren't declared", "error", err)
		return "Superdash can't declare the scopes of this app's pages: " + err.Error() + "."
	}
	return ""
}

// loadSession signs the request in from the session cookie. It runs before PocketBase reads the Authorization header,
// so PocketBase's own checks that follow (the superuser IP allowlist, rate limits per audience) see the account. The
// API never reads this cookie, and these pages take nothing else: an API token in the Authorization header may be
// limited to a few scopes, which pages know nothing about.
func loadSession() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id:       "superdashSession",
		Priority: apis.DefaultLoadAuthTokenMiddlewarePriority - 1,
		Func: func(e *core.RequestEvent) error {
			path, token := e.Request.URL.Path, e.Request.Header.Get("Authorization")
			if !ours(path) && path != LoginPath && (path != SwitchPath || token != "") { // PocketBase's dashboard sends its token there
				return e.Next()
			}
			e.Request.Header.Del("Authorization")
			e.Auth = nil
			if c, err := e.Request.Cookie(sessionCookie); err == nil && c.Value != "" {
				if rec, err := e.App.FindAuthRecordByToken(c.Value, core.TokenTypeAuth); err == nil {
					e.Auth = rec
				}
			}
			return e.Next()
		},
	}
}

// sameOrigin refuses a form posted from another site.
func sameOrigin(e *core.RequestEvent) error {
	if err := http.NewCrossOriginProtection().Check(e.Request); err != nil {
		return errCrossOrigin(e, err)
	}
	return e.Next()
}

func errCrossOrigin(e *core.RequestEvent, err error) error {
	return e.ForbiddenError("This form was sent from another site.", err)
}

func setSession(e *core.RequestEvent, token string, maxAge int) {
	setCookie(e, sessionCookie, token, maxAge)
}

func setCookie(e *core.RequestEvent, name, value string, maxAge int) {
	// Lax, not Strict: the browser comes back from an OAuth2 provider with these
	e.SetCookie(&http.Cookie{
		Name: name, Value: value, Path: HomePath, MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: overTLS(e),
	})
}

// overTLS is whether the browser uses https. Behind a proxy that ends TLS the request itself is plain HTTP.
func overTLS(e *core.RequestEvent) bool {
	return e.IsTLS() || e.Request.Header.Get("X-Forwarded-Proto") == "https"
}

// PageData is what the template set's pages get. Which fields are set depends on the page.
type PageData struct {
	AppName string
	Accent  string // the dashboard's accent color (Settings), "" for the default
	// OnAccent is the color of text on the accent color: white, or black where white is hard to read.
	OnAccent string
	Mark     string // the app name's first letter, shown as its logo
	Nonce    string // for the page's inline style
	Scheme   string // "light" or "dark" when the browser has chosen one, else ""

	Error  string            // what went wrong
	Errors map[string]string // the same by input
	Notice string            // what happened

	// signing in ("signin", "otp", "code", "forgot")
	Identity  string     // what was typed, or the account's
	Password  bool       // a password can be tried
	OTP       bool       // a one-time password can be sent
	Providers []Provider // OAuth2
	Second    bool       // the first of two steps is done
	Again     string     // where to start over
	Classic   bool       // the build has PocketBase's own dashboard to go to

	// the pages of the links in emails, and first setup ("message", "reset-password", "change-email", "setup")
	Token  string // the link's
	Email  string // the account's, or its new one
	Resend bool   // a new verification email can be asked for
	SignIn bool   // these accounts use the dashboard
	Forgot bool   // a new password reset email can be asked for here
}

// Provider is a button to sign in with OAuth2.
type Provider struct {
	Label string
	Logo  template.URL
	Path  string
}

// pageHeaders are every page's: never cached, and limited to the dashboard's own files. The result is the nonce for the
// inline style that sets the accent color.
func pageHeaders(e *core.RequestEvent) (nonce string) {
	nonce = security.RandomString(24)
	h := e.Response.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Content-Security-Policy", "default-src 'none'; img-src 'self' data:; style-src 'self' 'nonce-"+nonce+"'; script-src 'self'; "+
		"connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	return nonce
}

// allowPanels lets a page open another one in a panel over it (pages/panel.js), and be opened in one. No other site can.
func allowPanels(e *core.RequestEvent) {
	h := e.Response.Header()
	h.Set("Content-Security-Policy", strings.Replace(h.Get("Content-Security-Policy"), "frame-ancestors 'none'", "frame-src 'self'; frame-ancestors 'self'", 1))
}

// allowMap lets this one page load OpenStreetMap's map pictures and search its addresses (pages/collections/map.js). The
// pages of a record's form call it when the form has a geoPoint field.
func allowMap(e *core.RequestEvent) {
	h := e.Response.Header()
	h.Set("Content-Security-Policy", strings.NewReplacer(
		"img-src 'self'", "img-src 'self' https://tile.openstreetmap.org",
		"connect-src 'self'", "connect-src 'self' https://nominatim.openstreetmap.org/search",
	).Replace(h.Get("Content-Security-Policy")))
}

func (d *dash) signedIn(e *core.RequestEvent) bool {
	return e.Auth != nil && d.allows(e.Auth.Collection())
}

// render writes a page of the template set.
func (d *dash) render(e *core.RequestEvent, page string, status int, data PageData) error {
	meta := d.app.Settings().Meta
	data.AppName, data.Accent, data.Nonce, data.Scheme = meta.AppName, meta.AccentColor, pageHeaders(e), colorScheme(e)
	data.OnAccent = onColor(meta.AccentColor)
	for _, r := range strings.TrimSpace(meta.AppName) {
		data.Mark = string(r)
		break
	}
	if t, ok := templatesv1.Contract.Of(d.app); ok {
		return t.Render(e, TemplateSet, page, status, data)
	}
	return templatesv1.Write(e, d.builtin, page, status, data)
}

func (d *dash) logout(e *core.RequestEvent) error {
	setSession(e, "", -1)
	return e.Redirect(http.StatusSeeOther, LoginPath)
}

// onColor is the color of text on a background of color (#rgb or #rrggbb; "" is the default accent): white, or black
// where white has less than WCAG's 4.5 contrast. The dashboard's pages work it out the same way (pages/_private/superdash.ts).
func onColor(color string) string {
	hex := strings.TrimPrefix(strings.TrimSpace(color), "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	n, err := strconv.ParseUint(hex, 16, 32)
	if err != nil || len(hex) != 6 {
		return "#fff"
	}
	light := 0.0
	for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
		v := float64(n>>(16-8*i)&0xff) / 255
		if v <= 0.04045 {
			v /= 12.92
		} else {
			v = math.Pow((v+0.055)/1.055, 2.4)
		}
		light += weight * v
	}
	if 1.05/(light+0.05) >= 4.5 {
		return "#fff"
	}
	return "#000"
}
