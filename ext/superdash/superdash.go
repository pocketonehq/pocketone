// Package superdash is a PocketOne extension: a dashboard at /_/ that superusers and the app's own users sign in to.
// Its pages are ordinary server-rendered pages (one URL each), and the session is an HttpOnly cookie.
//
// PocketBase mounts its own dashboard as the wildcard /_/{path...}. Superdash registers the exact paths it serves
// (/_/, /_/login, /_/logout), which win over the wildcard, so PocketBase's code is unchanged. Until Superdash has every
// screen, PocketBase's dashboard stays reachable at /_classic/.
package superdash

import (
	"embed"
	"errors"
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
	// sign-in on. Superusers can always sign in.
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
	return extkit.Contracts{WorksWith: extkit.IDs("templates/v1")} // its pages are a set a project can eject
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
// API never reads this cookie.
func loadSession() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id:       "superdashSession",
		Priority: apis.DefaultLoadAuthTokenMiddlewarePriority - 1,
		Func: func(e *core.RequestEvent) error {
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

// accountType is a kind of account that can sign in: a choice on the sign-in form.
type accountType struct {
	Collection string
	Label      string
	Selected   bool
}

// accountTypes lists who may sign in: superusers, then the allowed auth collections with password sign-in on.
func (d *dash) accountTypes(selected string) ([]accountType, error) {
	cols, err := d.app.FindAllCollections(core.CollectionTypeAuth)
	if err != nil {
		return nil, err
	}
	out := []accountType{{Collection: core.CollectionNameSuperusers, Label: "Superuser"}}
	for _, c := range cols {
		if c.Name != core.CollectionNameSuperusers && c.PasswordAuth.Enabled && d.allows(c) {
			out = append(out, accountType{Collection: c.Name, Label: c.Name})
		}
	}
	slices.SortStableFunc(out[1:], func(a, b accountType) int { return strings.Compare(a.Label, b.Label) })
	for i := range out {
		out[i].Selected = out[i].Collection == selected
	}
	return out, nil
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
	AccountTypes []accountType
	Identity     string
	Error        string

	// The signed-in account.
	Account     string // its email, else its username, else its id
	AccountType string
	Superuser   bool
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

func (d *dash) home(e *core.RequestEvent) error {
	if e.Auth == nil || !d.allows(e.Auth.Collection()) {
		return d.signIn(e, http.StatusOK, core.CollectionNameSuperusers, "", "")
	}
	data := PageData{Account: accountName(e.Auth), AccountType: e.Auth.Collection().Name, Superuser: e.Auth.IsSuperuser()}
	return d.render(e, "home", http.StatusOK, data)
}

func (d *dash) signIn(e *core.RequestEvent, status int, collection, identity, msg string) error {
	types, err := d.accountTypes(collection)
	if err != nil {
		return e.InternalServerError("", err)
	}
	return d.render(e, "signin", status, PageData{AccountTypes: types, Identity: identity, Error: msg})
}

// login checks the password with PocketBase's own auth endpoint, so the collection's auth rule, MFA, rate limits,
// superuser IP allowlist and auth hooks apply as they do over REST.
func (d *dash) login(e *core.RequestEvent) error {
	collection, identity := e.Request.PostFormValue("collection"), strings.TrimSpace(e.Request.PostFormValue("identity"))
	types, err := d.accountTypes(collection)
	if err != nil {
		return e.InternalServerError("", err)
	}
	if !slices.ContainsFunc(types, func(t accountType) bool { return t.Selected }) {
		return d.signIn(e, http.StatusForbidden, core.CollectionNameSuperusers, identity, "This account type can't sign in here.")
	}
	res, err := d.api.authWithPassword(e, collection, identity, e.Request.PostFormValue("password"))
	if err != nil {
		return e.InternalServerError("", err)
	}
	if res.status != http.StatusOK {
		status, msg := res.problem()
		return d.signIn(e, status, collection, identity, msg)
	}
	rec, err := d.app.FindAuthRecordByToken(res.Token, core.TokenTypeAuth)
	if err != nil {
		return e.InternalServerError("", errors.Join(errors.New("superdash: the auth endpoint's token isn't valid"), err))
	}
	setSession(e, res.Token, int(rec.Collection().AuthToken.Duration))
	return e.Redirect(http.StatusSeeOther, HomePath)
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
