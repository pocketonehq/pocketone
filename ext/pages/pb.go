package pages

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	"pocketone.dev/ext/extkit"
)

// ctx.pb(): the bundled synchronous PocketBase JS SDK (see sdk/README.md), with a transport that hands each request
// to the app's own router in-process. No network, no port; API rules apply exactly as for a browser.

//go:embed sdk/pocketbase.cjs.js
var sdkSource string

// sdkWrapped evaluates to a function of (module, exports) that returns the SDK's Client class.
var sdkWrapped = "(function (module, exports) {\n" + sdkSource + "\nreturn module.exports;\n})"

// sdkBaseURL is the base URL the SDK is created with; only its path matters.
const sdkBaseURL = "http://pocketbase.internal"

// apiHandler returns a handler built from the app's router (the same routes, middlewares and API rules the server
// uses). It's built on first use, after every OnServe hook has registered its routes.
func (p *Pages) apiHandler() (http.Handler, error) {
	if p.parent != nil {
		return p.parent.apiHandler()
	}
	p.muxOnce.Do(func() {
		if p.router == nil {
			p.muxErr = errors.New("ctx.pb(): the app isn't serving")
			return
		}
		p.mux, p.muxErr = p.router.BuildMux()
	})
	return p.mux, p.muxErr
}

// authToken returns a token for the signed-in record ("" for guests), made once per request.
func (r *request) authToken() (string, error) {
	if r.auth == nil {
		return "", nil
	}
	if r.token == "" || r.tokenFor != r.auth.Id {
		t, err := r.auth.NewAuthToken()
		if err != nil {
			return "", err
		}
		r.token, r.tokenFor = t, r.auth.Id
	}
	return r.token, nil
}

// apiSend is the SDK's transport: same arguments and result shape as $http.send.
func (r *request) apiSend(opts map[string]any) (map[string]any, error) {
	raw, _ := opts["url"].(string)
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("ctx.pb(): bad url %q", raw)
	}
	if !strings.HasPrefix(u.Path, "/api/") {
		return nil, fmt.Errorf("ctx.pb(): only /api/ routes can be called, not %q", u.Path)
	}
	method, _ := opts["method"].(string)
	if method == "" {
		method = http.MethodGet
	}
	var body io.Reader
	switch b := opts["body"].(type) {
	case nil:
	case string:
		body = strings.NewReader(b)
	default:
		j, err := json.Marshal(b)
		if err != nil {
			return nil, err
		}
		body = strings.NewReader(string(j))
	}

	files, _ := opts["files"].(map[string]any)
	contentType := ""
	if len(files) > 0 {
		form, ct := multipartForm(body, files)
		defer form.Close() // ends the writer when the app doesn't read the whole form
		body, contentType = form, ct
	}

	h, err := r.p.apiHandler()
	if err != nil {
		return nil, err
	}
	req := httptest.NewRequestWithContext(r.e.Request.Context(), method, u.RequestURI(), body)
	req.Host = r.e.Request.Host
	req.RemoteAddr = r.e.Request.RemoteAddr
	// the visitor's address, for the API's rate limits and superuser IPs
	for _, k := range append([]string{"X-Forwarded-For", "X-Real-IP", "CF-Connecting-IP", "X-Forwarded-Proto"}, r.e.App.Settings().TrustedProxy.Headers...) {
		if v := r.e.Request.Header.Values(k); len(v) > 0 {
			req.Header[http.CanonicalHeaderKey(k)] = v
		}
	}
	if hs, ok := opts["headers"].(map[string]any); ok {
		for k, v := range hs {
			if v != nil {
				req.Header.Set(k, fmt.Sprint(v))
			}
		}
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if req.MultipartForm != nil { // the temporary files of a large upload, which only a real server removes by itself
		_ = req.MultipartForm.RemoveAll()
	}

	headers := map[string]any{}
	for k := range rec.Header() {
		headers[strings.ToLower(k)] = rec.Header().Get(k)
	}
	text := rec.Body.String()
	var parsed any
	if text != "" {
		_ = json.Unmarshal([]byte(text), &parsed)
	}
	return map[string]any{"statusCode": rec.Code, "headers": headers, "raw": text, "json": parsed}, nil
}

// filesOf is v's uploaded files: what ctx.req.files returns, or one of them. Empty for anything else.
func filesOf(v any) []*filesystem.File {
	switch f := v.(type) {
	case *filesystem.File:
		return []*filesystem.File{f}
	case []*filesystem.File:
		return f
	case []any:
		var out []*filesystem.File
		for _, x := range f {
			one, ok := x.(*filesystem.File)
			if !ok {
				return nil
			}
			out = append(out, one)
		}
		return out
	}
	return nil
}

// multipartForm is a form with a JSON body's values and files, written as it's read so files aren't held in memory.
func multipartForm(body io.Reader, files map[string]any) (*io.PipeReader, string) {
	pr, pw := io.Pipe()
	w := multipart.NewWriter(pw)
	go func() {
		defer extkit.Recover(nil, "pages: a form's files")
		defer pw.CloseWithError(io.ErrUnexpectedEOF) // after a panic the reader gets this; otherwise the pipe is closed already
		pw.CloseWithError(writeForm(w, body, files))
	}()
	return pr, w.FormDataContentType()
}

func writeForm(w *multipart.Writer, body io.Reader, files map[string]any) error {
	if body != nil {
		part, err := w.CreateFormField(router.JSONPayloadKey)
		if err != nil {
			return err
		}
		if _, err := io.Copy(part, body); err != nil {
			return err
		}
	}
	for name, v := range files {
		for _, f := range filesOf(v) {
			if err := writeFile(w, name, f); err != nil {
				return err
			}
		}
	}
	return w.Close()
}

func writeFile(w *multipart.Writer, name string, f *filesystem.File) error {
	src, err := f.Reader.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	part, err := w.CreateFormFile(name, f.OriginalName)
	if err != nil {
		return err
	}
	_, err = io.Copy(part, src)
	return err
}

// authRecordJSON is the signed-in record as the SDK's auth store expects it.
func (r *request) authRecordJSON() string {
	if r.auth == nil {
		return "null"
	}
	b, err := json.Marshal(r.auth)
	if err != nil {
		return "null"
	}
	return string(b)
}
