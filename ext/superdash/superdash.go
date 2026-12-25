// Package superdash is a PocketOne extension: a dashboard at /_/ that superusers and the app's own users sign in to.
// Its pages are ordinary server-rendered pages (one URL each), and the session is an HttpOnly cookie.
//
// PocketBase mounts its own dashboard as the wildcard /_/{path...}. Superdash registers the exact paths it serves
// (/_/, /_/login, /_/logout), which win over the wildcard, so PocketBase's code is unchanged. Until Superdash has every
// screen, PocketBase's dashboard stays reachable at /_classic/.
package superdash

import (
	"cmp"
	"embed"
	"fmt"
	"html/template"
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

// TemplateSet is the name of its pages' template set (templates/v1).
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

//go:embed templates/superdash
var templateFiles embed.FS

// Config is the extension's settings (pocketone.yaml's `superdash:` section).
type Config struct {
	// Collections are the auth collections whose accounts may sign in. Empty: every auth collection with password
	// sign-in on. Superusers can always sign in. The password is tried in superusers first, then in this order.
	Collections []string `json:"collections"`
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
	// its pages are a template set a project can eject, and plugins add the rest
	return extkit.Contracts{WorksWith: extkit.IDs("templates/v1", "dashboard.plugin/v1")}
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
		if d.plugins, err = plugins(app); err != nil {
			return err
		}
		for _, p := range d.plugins {
			se.Router.GET(HomePath+p.Name()+"/{path...}", d.pluginPage(p)).Bind(loadSession())
		}
		se.Router.GET(HomePath+"{$}", d.home).Bind(loadSession())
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

// loadSession signs the request in from the session cookie. It runs before PocketBase reads the Authorization header,
// so PocketBase's own checks that follow (the superuser IP allowlist, rate limits per audience) see the account. The
// API never reads this cookie, and these pages take nothing else: an API token in the Authorization header may be
// limited to a few scopes, which pages know nothing about.
func loadSession() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id:       "superdashSession",
		Priority: apis.DefaultLoadAuthTokenMiddlewarePriority - 1,
		Func: func(e *core.RequestEvent) error {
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
		return e.ForbiddenError("This form was sent from another site.", err)
	}
	return e.Next()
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

// PageData is what every page gets.
type PageData struct {
	AppName string
	Accent  string // the dashboard's accent color (Settings), "" for the default
	Nonce   string // for the page's inline script and style

	// ClassicPath is PocketBase's own dashboard, "" when the build has none.
	ClassicPath string

	// The sign-in page.
	Identity string
	Error    string

	// The signed-in account.
	Account     string // its email, else its username, else its id
	AccountType string
	Superuser   bool
	Menu        []menuGroup

	// A plugin's page. Error is set instead of Body when there's none to show.
	Title string
	Body  template.HTML
	// Parents are the pages above this one.
	Parents []menuLink
}

func (d *dash) render(e *core.RequestEvent, page string, status int, data PageData) error {
	meta := d.app.Settings().Meta
	data.AppName, data.Accent = meta.AppName, meta.AccentColor
	data.Nonce = security.RandomString(24)
	if ui.DistDirFS != nil {
		data.ClassicPath = ClassicPath
	}
	h := e.Response.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'none'; img-src 'self' data:; style-src 'nonce-"+data.Nonce+"'; script-src 'nonce-"+
		data.Nonce+"'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	if t, ok := templatesv1.Contract.Of(d.app); ok {
		return t.Render(e, TemplateSet, page, status, data)
	}
	return templatesv1.Write(e, d.builtin, page, status, data)
}

func (d *dash) signedIn(e *core.RequestEvent) bool {
	return e.Auth != nil && d.allows(e.Auth.Collection())
}

// page is what every page of a signed-in account gets. plugin and path say which page it is, for the menu.
func (d *dash) page(e *core.RequestEvent, plugin, path string) PageData {
	return PageData{Account: accountName(e.Auth), AccountType: e.Auth.Collection().Name, Superuser: e.Auth.IsSuperuser(),
		Menu: d.menu(e, plugin, path)}
}

func (d *dash) home(e *core.RequestEvent) error {
	if !d.signedIn(e) {
		return d.signIn(e, http.StatusOK, "", "")
	}
	return d.render(e, "home", http.StatusOK, d.page(e, "", ""))
}

func (d *dash) signIn(e *core.RequestEvent, status int, identity, msg string) error {
	return d.render(e, "signin", status, PageData{Identity: identity, Error: msg})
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

func accountName(rec *core.Record) string {
	for _, f := range []string{core.FieldNameEmail, "username"} {
		if v := rec.GetString(f); v != "" {
			return v
		}
	}
	return rec.Id
}
