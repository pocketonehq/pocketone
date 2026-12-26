package superdash

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/ui"

	kvv1 "pocketone.dev/ext/contracts/kv/v1"
)

// SwitchPath takes a superuser's choice between Superdash and PocketBase's own dashboard, which decides what opens at
// HomePath. PocketBase's does until they choose Superdash. Superdash's other pages open either way.
//
// Superdash's session is a cookie. PocketBase's dashboard keeps its token in the browser's storage, so a request for
// HomePath doesn't say who is signed in there. Its page asks here instead, with the token (stock/main.js).
const SwitchPath = "/_/switch"

const (
	stockDashboard = "stock"
	stockQuery     = "classic" // HomePath?classic is PocketBase's dashboard this once, whatever the choice
)

// prefs is what Superdash remembers about a superuser, in kv/v1.
type prefs struct {
	Dashboard string `json:"dashboard,omitempty"` // Name, or "" for PocketBase's own
}

func prefsName(superuser *core.Record) string { return "_superdash/prefs/" + superuser.Id }

// prefersSuperdash reports whether a superuser chose Superdash.
func (d *dash) prefersSuperdash(superuser *core.Record) bool {
	var p prefs
	if _, err := kvv1.GetObject(d.app, prefsName(superuser), &p); err != nil {
		d.app.Logger().Error("superdash: reading a superuser's choice of dashboard", "error", err)
	}
	return p.Dashboard == Name
}

func (d *dash) prefer(superuser *core.Record, dashboard string) error {
	var p prefs
	if _, err := kvv1.GetObject(d.app, prefsName(superuser), &p); err != nil {
		return err
	}
	if p.Dashboard == dashboard {
		return nil
	}
	p.Dashboard = dashboard
	return kvv1.SetObject(d.app, prefsName(superuser), p)
}

//go:embed stock
var stockFiles embed.FS

// stockExtension adds the way to Superdash to PocketBase's own dashboard.
func stockExtension() (core.UIExtension, error) {
	files, err := fs.Sub(stockFiles, "stock")
	return core.UIExtension{Name: Name, FS: files}, err
}

// hasStock is whether the build has PocketBase's own dashboard.
func hasStock() bool { return ui.DistDirFS != nil }

// opensStock reports whether HomePath is PocketBase's own dashboard for whoever is asking. It's for superusers only, so
// anyone else who is signed in gets Superdash.
func (d *dash) opensStock(e *core.RequestEvent) bool {
	if !hasStock() {
		return false
	}
	if e.Request.URL.Query().Has(stockQuery) || !d.signedIn(e) {
		return true
	}
	return e.Auth.IsSuperuser() && !d.prefersSuperdash(e.Auth)
}

// switchDashboard saves a choice. Superdash's button sends a form. PocketBase's dashboard sends its token in the
// Authorization header, with a choice or to ask for the saved one, and is told whether to open Superdash; the token is
// then Superdash's session too.
func (d *dash) switchDashboard(e *core.RequestEvent) error {
	to := e.Request.PostFormValue("to")
	token := e.Request.Header.Get("Authorization")
	if token == "" {
		if to == stockDashboard && e.Auth != nil && e.Auth.IsSuperuser() {
			if err := d.prefer(e.Auth, ""); err != nil {
				return e.InternalServerError("", err)
			}
		}
		return e.Redirect(http.StatusSeeOther, HomePath)
	}
	if len(token) > 7 && strings.EqualFold(token[:7], "Bearer ") {
		token = token[7:]
	}
	// not e.Auth: that can also be from an API token limited to a few scopes
	rec, err := d.app.FindAuthRecordByToken(token, core.TokenTypeAuth)
	if err != nil || !rec.IsSuperuser() {
		return e.UnauthorizedError("", err)
	}
	if to == Name {
		if err := d.prefer(rec, Name); err != nil {
			return e.InternalServerError("", err)
		}
	}
	opens := d.prefersSuperdash(rec)
	if opens {
		setSession(e, token, int(rec.Collection().AuthToken.Duration))
	}
	e.Response.Header().Set("Cache-Control", "no-store")
	return e.JSON(http.StatusOK, map[string]bool{"superdash": opens})
}
