package superdash

import (
	"embed"
	"io/fs"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/ui"
)

// SwitchPath takes the choice between Superdash and PocketBase's own dashboard. A cookie keeps it, and decides which of
// them opens at HomePath in this browser. Superdash's other pages open either way.
const SwitchPath = "/_/switch"

const (
	dashboardCookie = "pb_superdash_dashboard"
	stockDashboard  = "stock"
)

//go:embed stock
var stockFiles embed.FS

// stockExtension adds the way back to PocketBase's own dashboard.
func stockExtension() (core.UIExtension, error) {
	files, err := fs.Sub(stockFiles, "stock")
	return core.UIExtension{Name: Name, FS: files}, err
}

// hasStock is whether the build has PocketBase's own dashboard.
func hasStock() bool { return ui.DistDirFS != nil }

// wantsStock reports whether the request is for PocketBase's own dashboard.
func wantsStock(e *core.RequestEvent) bool {
	if e.Request.URL.Path != HomePath || !hasStock() {
		return false
	}
	c, err := e.Request.Cookie(dashboardCookie)
	return err == nil && c.Value == stockDashboard
}

func (d *dash) switchDashboard(e *core.RequestEvent) error {
	if e.Request.PostFormValue("to") != stockDashboard {
		setCookie(e, dashboardCookie, "", -1)
		return e.Redirect(http.StatusSeeOther, HomePath)
	}
	if !hasStock() {
		return e.Redirect(http.StatusSeeOther, HomePath+"#") // the # drops an address that superdash.js would send here again
	}
	setCookie(e, dashboardCookie, stockDashboard, 365*24*3600)
	return e.Redirect(http.StatusSeeOther, HomePath)
}
