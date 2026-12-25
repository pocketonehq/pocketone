// Package superdash is a PocketOne extension: a dashboard at /_/ that superusers and the app's own users sign in to.
// Its pages are Pages files (pages/v1), joined from its own, the extensions' and the app's. The session is an HttpOnly
// cookie.
//
// PocketBase mounts its own dashboard as the wildcard /_/{path...}. Superdash answers for those addresses in a
// middleware, before the route, so PocketBase's code is unchanged. Until Superdash has every screen, PocketBase's
// dashboard stays reachable at /_classic/.
package superdash

import (
	"cmp"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	"ganigeorgiev.com/pocketbase/pocketbase/ui"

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
	// ClassicPath must be one folder deep: PocketBase's dashboard finds the API at ../ from its own address.
	ClassicPath = "/_classic/"
)

const sessionCookie = "pb_superdash"

// classicCSP is the policy PocketBase sends with its own dashboard (apis.defaultCSP, which isn't exported).
const classicCSP = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' http://127.0.0.1:* https://tile.openstreetmap.org data: blob:; connect-src 'self' http://127.0.0.1:* https://nominatim.openstreetmap.org; script-src 'self' http://127.0.0.1:*; frame-ancestors 'none'"

//go:embed superdash.d.ts
var jsTypes string

// TypeScript implements the JS engine's Typer (extkit/js): the types of a plugin's +plugin.ts.
func (*Extension) TypeScript() string { return jsTypes }

//go:embed templates/superdash
var templateFiles embed.FS

// Config is the extension's settings (pocketone.yaml's `superdash:` section).
type Config struct {
	// Collections are the auth collections whose accounts may sign in. Empty: every auth collection with password
	// sign-in on. Superusers can always sign in. The password is tried in superusers first, then in this order.
	Collections []string `json:"collections"`

	// AppPages is whether the app's own files in pb_pages/_superdash are used. Default: true. Turn it off to open the
	// dashboard when one of them breaks it.
	AppPages *bool `json:"app_pages"`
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
	return extkit.Contracts{WorksWith: extkit.IDs("pages/v1", "dashboard.plugin/v1", "templates/v1")}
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
		se.Router.GET(LoginPath, func(e *core.RequestEvent) error { return e.Redirect(http.StatusSeeOther, HomePath) })
		se.Router.POST(LoginPath, d.login).BindFunc(sameOrigin)
		se.Router.POST(LogoutPath, d.logout).BindFunc(sameOrigin)
		if ui.DistDirFS != nil {
			se.Router.GET(ClassicPath+"{path...}", apis.Static(ui.DistDirFS, false)).BindFunc(classicHeaders).Bind(apis.Gzip())
		}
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
// page) are for everyone, a plugin's for whoever is signed in, and its pages for the accounts it allows
// (pages/+middleware.ts).
func (d *dash) serve(e *core.RequestEvent) error {
	path := e.Request.URL.Path
	if !ours(path) {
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
		return d.signIn(e, status, "", "")
	}
	if err := http.NewCrossOriginProtection().Check(e.Request); err != nil {
		return errCrossOrigin(e, err)
	}
	// A superuser's upload can be as large as the collection's file fields allow, which PocketBase checks when the page
	// passes it on.
	if !e.Auth.IsSuperuser() {
		e.Request.Body = http.MaxBytesReader(e.Response, e.Request.Body, apis.DefaultMaxBodySize)
	}
	if !d.site.Static(path) {
		page := map[string]any{"nonce": pageHeaders(e), "plugins": d.plugins(), "classic": classicPath()}
		e.Set("superdash", page) // for pages/_private/superdash.ts
	}
	return d.site.Serve(e)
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
			if !ours(e.Request.URL.Path) {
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
	e.SetCookie(&http.Cookie{
		Name: sessionCookie, Value: token, Path: HomePath, MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteLaxMode,
		// behind a proxy that ends TLS the request itself is plain HTTP
		Secure: e.IsTLS() || e.Request.Header.Get("X-Forwarded-Proto") == "https",
	})
}

// collections lists where an account signing in may be, in the order they are tried: superusers, then the allowed auth
// collections with password sign-in on (in the setting's order, else by name).
func (d *dash) collections() ([]string, error) {
	cols, err := d.app.FindAllCollections(core.CollectionTypeAuth)
	if err != nil {
		return nil, err
	}
	var users []string
	for _, c := range cols {
		if c.Name != core.CollectionNameSuperusers && c.PasswordAuth.Enabled && d.allows(c) {
			users = append(users, c.Name)
		}
	}
	slices.SortFunc(users, func(a, b string) int {
		return cmp.Or(cmp.Compare(slices.Index(d.cfg.Collections, a), slices.Index(d.cfg.Collections, b)), strings.Compare(a, b))
	})
	return append([]string{core.CollectionNameSuperusers}, users...), nil
}

func (d *dash) allows(c *core.Collection) bool {
	return c.Name == core.CollectionNameSuperusers || len(d.cfg.Collections) == 0 || slices.Contains(d.cfg.Collections, c.Name)
}

// PageData is what the sign-in page gets.
type PageData struct {
	AppName  string
	Accent   string // the dashboard's accent color (Settings), "" for the default
	Nonce    string // for the page's inline style
	Identity string
	Error    string
}

// pageHeaders are every page's: never cached, and limited to the dashboard's own files. The result is the nonce for the
// inline style that sets the accent color.
func pageHeaders(e *core.RequestEvent) (nonce string) {
	nonce = security.RandomString(24)
	h := e.Response.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'none'; img-src 'self' data:; style-src 'self' 'nonce-"+nonce+"'; script-src 'self'; "+
		"connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	return nonce
}

// classicPath is where PocketBase's own dashboard is, "" when the build has none.
func classicPath() string {
	if ui.DistDirFS == nil {
		return ""
	}
	return ClassicPath
}

func (d *dash) signedIn(e *core.RequestEvent) bool {
	return e.Auth != nil && d.allows(e.Auth.Collection())
}

func (d *dash) signIn(e *core.RequestEvent, status int, identity, msg string) error {
	meta := d.app.Settings().Meta
	data := PageData{AppName: meta.AppName, Accent: meta.AccentColor, Nonce: pageHeaders(e), Identity: identity, Error: msg}
	if t, ok := templatesv1.Contract.Of(d.app); ok {
		return t.Render(e, TemplateSet, "signin", status, data)
	}
	return templatesv1.Write(e, d.builtin, "signin", status, data)
}

// login finds the account by trying the password in each collection until one takes it, so nobody has to know which
// collection they are in. Each try is PocketBase's own auth endpoint, so the collection's auth rule, MFA, rate limits,
// superuser IP allowlist and auth hooks apply as they do over REST.
func (d *dash) login(e *core.RequestEvent) error {
	identity, password := strings.TrimSpace(e.Request.PostFormValue("identity")), e.Request.PostFormValue("password")
	names, err := d.collections()
	if err != nil {
		return e.InternalServerError("", err)
	}
	var failed authResult // the answer to show: a wrong password only when no collection said more
	for _, name := range names {
		res, err := d.api.authWithPassword(e, name, identity, password)
		if err != nil {
			return e.InternalServerError("", err)
		}
		if res.status == http.StatusOK {
			rec, err := d.app.FindAuthRecordByToken(res.Token, core.TokenTypeAuth)
			if err != nil {
				return e.InternalServerError("", fmt.Errorf("superdash: the auth endpoint's token isn't valid: %w", err))
			}
			setSession(e, res.Token, int(rec.Collection().AuthToken.Duration))
			return e.Redirect(http.StatusSeeOther, HomePath)
		}
		if failed.status == 0 || failed.status == http.StatusBadRequest {
			failed = res
		}
		if res.MFAId != "" { // the password was right: this is the account
			failed = res
			break
		}
	}
	status, msg := failed.problem()
	return d.signIn(e, status, identity, msg)
}

func (d *dash) logout(e *core.RequestEvent) error {
	setSession(e, "", -1)
	return e.Redirect(http.StatusSeeOther, HomePath)
}

// classicHeaders go with PocketBase's own dashboard at ClassicPath, which keeps its own sign-in. Its file names don't
// all change with their content, so browsers check them again after five minutes, and the page itself on every load.
func classicHeaders(e *core.RequestEvent) error {
	cache := "public, max-age=300"
	if e.Request.PathValue(apis.StaticWildcardParam) == "" {
		cache = "no-cache"
	}
	e.Response.Header().Set("Cache-Control", cache)
	e.Response.Header().Set("Content-Security-Policy", classicCSP)
	return e.Next()
}
