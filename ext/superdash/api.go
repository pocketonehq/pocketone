package superdash

import (
	"bytes"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"

	pagesv1 "pocketone.dev/ext/contracts/pages/v1"
)

// dash is the extension on one app.
type dash struct {
	app     core.App
	cfg     Config
	builtin *template.Template // the built-in sign-in page, for an app without templates/v1
	api     api
	site    pagesv1.Site // its pages, made when the app starts serving
}

// api calls the app's own REST API in-process, through a handler built from its router.
type api struct {
	router *router.Router[*core.RequestEvent]
	once   sync.Once
	mux    http.Handler
	err    error
}

// handler is built on first use, after every OnServe hook has added its routes.
func (a *api) handler() (http.Handler, error) {
	a.once.Do(func() { a.mux, a.err = a.router.BuildMux() })
	return a.mux, a.err
}

// authResult is an auth endpoint's answer.
type authResult struct {
	status  int
	Token   string `json:"token"`
	MFAId   string `json:"mfaId"`
	Message string `json:"message"`
}

// authWithPassword posts to the collection's auth-with-password as the browser behind e.
func (a *api) authWithPassword(e *core.RequestEvent, collection, identity, password string) (authResult, error) {
	h, err := a.handler()
	if err != nil {
		return authResult{}, err
	}
	body, err := json.Marshal(map[string]string{"identity": identity, "password": password})
	if err != nil {
		return authResult{}, err
	}
	req := httptest.NewRequestWithContext(e.Request.Context(), http.MethodPost,
		"/api/collections/"+url.PathEscape(collection)+"/auth-with-password", bytes.NewReader(body))
	// the same client: its address and proxy headers decide rate limits and the superuser IP allowlist
	req.Header = e.Request.Header.Clone()
	for _, k := range []string{"Authorization", "Cookie", "Content-Length", "Content-Encoding", "Accept-Encoding"} {
		req.Header.Del(k)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Host, req.RemoteAddr, req.TLS = e.Request.Host, e.Request.RemoteAddr, e.Request.TLS

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	res := authResult{}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		return res, errors.Join(errors.New("superdash: unexpected answer from auth-with-password"), err)
	}
	res.status = rec.Code
	return res, nil
}

// problem is the page status and message for a sign-in that failed.
func (r authResult) problem() (int, string) {
	switch {
	case r.MFAId != "":
		return http.StatusForbidden, "This account needs a second sign-in step, which this dashboard doesn't support yet."
	case r.status == http.StatusBadRequest:
		return http.StatusUnauthorized, "Wrong email or password."
	case r.status == http.StatusForbidden:
		return http.StatusForbidden, "This account isn't allowed to sign in."
	case r.status == http.StatusTooManyRequests:
		return r.status, "Too many attempts. Wait a few minutes and try again."
	}
	return r.status, "Sign-in failed. Try again."
}
