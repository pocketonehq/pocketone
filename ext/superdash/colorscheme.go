package superdash

import (
	"net/http"
	"net/url"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// ColorSchemePath takes the header's choice of light, dark or auto. It's kept in a cookie, so the server writes it into
// the page and nothing is drawn in the other colors first.
const ColorSchemePath = "/_/color-scheme"

const colorSchemeCookie = "pb_superdash_scheme"

// colorScheme is the browser's choice: "light", "dark", or "" to follow the computer.
func colorScheme(e *core.RequestEvent) string {
	if c, err := e.Request.Cookie(colorSchemeCookie); err == nil && (c.Value == "light" || c.Value == "dark") {
		return c.Value
	}
	return ""
}

// setColorScheme goes back to the page the form was on.
func (d *dash) setColorScheme(e *core.RequestEvent) error {
	switch to := e.Request.PostFormValue("scheme"); to {
	case "light", "dark":
		setCookie(e, colorSchemeCookie, to, 365*24*3600)
	default:
		setCookie(e, colorSchemeCookie, "", -1)
	}
	back := HomePath
	if u, err := url.Parse(e.Request.Referer()); err == nil { // a page here sends its whole address (pageHeaders)
		back = pageAddress(u.RequestURI())
	}
	return e.Redirect(http.StatusSeeOther, back)
}
