package superdash

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"

	pagesv1 "pocketone.dev/ext/contracts/pages/v1"
)

// dash is the extension on one app.
type dash struct {
	declared atomic.Bool // the pages' scopes, since the start
	app      core.App
	cfg      Config
	builtin  *template.Template // the built-in template set, for an app without templates/v1
	api      api
	site     pagesv1.Site // its pages, made when the app starts serving
	uploads  uploads      // backups on their way in (parts.go)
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

// answer is what an endpoint said: the parts these pages use.
type answer struct {
	status  int
	Token   string         `json:"token"`
	MFAId   string         `json:"mfaId"`
	OTPId   string         `json:"otpId"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"` // of an error, by input
	OAuth2  struct {
		Providers []struct {
			Name         string `json:"name"`
			State        string `json:"state"`
			AuthURL      string `json:"authURL"` // ends with "redirect_uri="
			CodeVerifier string `json:"codeVerifier"`
		} `json:"providers"`
	} `json:"oauth2"`
}

func (a answer) ok() bool { return a.status >= 200 && a.status < 300 }

// wrong is what the endpoint said about an input, "" for nothing.
func (a answer) wrong(input string) string {
	about, _ := a.Data[input].(map[string]any)
	msg, _ := about["message"].(string)
	return msg
}

// request is a call to the API.
type request struct {
	method, path string
	token        string // the Authorization header
	contentType  string
	body         io.Reader
}

// auth posts to one of a collection's auth endpoints as the browser behind e.
func (a *api) auth(e *core.RequestEvent, c *core.Collection, endpoint string, body map[string]string) (answer, error) {
	return a.post(e, "", "/api/collections/"+url.PathEscape(c.Id)+"/"+endpoint, body)
}

func (a *api) post(e *core.RequestEvent, token, path string, body map[string]string) (answer, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return answer{}, err
	}
	return a.send(e, request{method: http.MethodPost, path: path, token: token, contentType: "application/json", body: bytes.NewReader(b)})
}

// send makes a call as the browser behind e: its address and proxy headers decide rate limits and the superuser IP
// allowlist.
func (a *api) send(e *core.RequestEvent, r request) (answer, error) {
	h, err := a.handler()
	if err != nil {
		return answer{}, err
	}
	req := httptest.NewRequestWithContext(e.Request.Context(), r.method, r.path, r.body)
	req.Header = e.Request.Header.Clone()
	for _, k := range []string{"Authorization", "Cookie", "Content-Length", "Content-Type", "Content-Encoding", "Accept-Encoding"} {
		req.Header.Del(k)
	}
	if r.contentType != "" {
		req.Header.Set("Content-Type", r.contentType)
	}
	if r.token != "" {
		req.Header.Set("Authorization", r.token)
	}
	req.Host, req.RemoteAddr, req.TLS = e.Request.Host, e.Request.RemoteAddr, e.Request.TLS

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	res := answer{}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			return res, fmt.Errorf("superdash: unexpected answer from %s: %w", r.path, err)
		}
	}
	res.status = rec.Code
	return res, nil
}
