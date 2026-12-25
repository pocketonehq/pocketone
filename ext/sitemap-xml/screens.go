package sitemapxml

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	sitemapxmlv1 "pocketone.dev/ext/contracts/sitemapxml/v1"
	"pocketone.dev/ext/extkit"
)

// maxShown is how much of the file the dashboard page shows, in bytes.
const maxShown = 20 << 10

// servedFile is /sitemap.xml's answer, for the extension's own dashboard page.
type servedFile struct {
	Status int    `json:"status"`
	Text   string `json:"text"` // empty unless Status is 200
	Cut    bool   `json:"cut"`  // Text is only the start
}

// bindScreens adds the extension's unpublished API, at /api/_ext/sitemap-xml/. GET file asks the app itself, the way a visitor
// does, so an app's own file is what it shows.
func bindScreens(se *core.ServeEvent) {
	mux := sync.OnceValues(se.Router.BuildMux) // on first use: every route is there by then
	extkit.ExtRoutes(se, Name).GET("/file", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		h, err := mux()
		if err != nil {
			return nil, err
		}
		req := httptest.NewRequestWithContext(e.Request.Context(), http.MethodGet, sitemapxmlv1.Path, nil)
		req.Host, req.RemoteAddr = e.Request.Host, e.Request.RemoteAddr
		req.Header.Set("X-Forwarded-Proto", e.Request.Header.Get("X-Forwarded-Proto")) // for the links in it
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		out := servedFile{Status: rec.Code}
		if rec.Code != http.StatusOK {
			return out, nil
		}
		text := rec.Body.Bytes()
		if len(text) > maxShown {
			text, out.Cut = text[:maxShown], true
			if i := bytes.LastIndexByte(text, '\n'); i > 0 {
				text = text[:i]
			}
		}
		out.Text = string(text)
		return out, nil
	}))
}
