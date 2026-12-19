package sandbox

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"

	"pocketone.dev/ext/extkit/js"
)

// errBodyTooLarge is what $http.send reports when a response is over HTTPSendMaxBody.
var errBodyTooLarge = errors.New("$http.send: response body larger than the allowed size")

// HTTPClient is the app's client for $http.send (a jsvm extension method, js.HTTPClienter).
func (s *Sandbox) HTTPClient(js.Runtime) *http.Client { return s.httpClient() }

// httpClient is the app's client for $http.send: it dials through Go's default transport (so
// the egress policy applies when installed) with this app's timeout and response size caps.
func (s *Sandbox) httpClient() *http.Client {
	s.clientOnce.Do(func() {
		c := &http.Client{Transport: &bodyCapTransport{max: s.HTTPSendMaxBody, self: s.Self}}
		if s.HTTPSendMaxTimeout > 0 {
			c.Timeout = time.Duration(s.HTTPSendMaxTimeout) * time.Second // the caller's own timeout still applies when shorter
		}
		s.client = c
	})
	return s.client
}

// bodyCapTransport reads each response body up front (at most max+1 bytes) and fails the request when it's larger,
// so the error reaches the JS caller instead of a silently truncated body.
type bodyCapTransport struct {
	max  int64
	base http.RoundTripper // nil = http.DefaultTransport, looked up per request so a later InstallEgressPolicy applies
	self func() http.Handler
}

func (t *bodyCapTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var res *http.Response
	var err error
	if h := t.selfHandler(req.URL); h != nil {
		res = serveSelf(h, req)
	} else {
		base := t.base
		if base == nil {
			base = http.DefaultTransport
		}
		res, err = base.RoundTrip(req)
	}
	if err != nil || t.max <= 0 {
		return res, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, t.max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > t.max {
		return nil, errBodyTooLarge
	}
	res.Body = io.NopCloser(bytes.NewReader(body))
	res.ContentLength = int64(len(body))
	return res, nil
}

// selfPort is the port PocketBase listens on by default, where an app in a one-app container reached itself.
const selfPort = "8090"

// selfHandler is the app's own handler when u is its old loopback address (see Sandbox.Self), else nil.
func (t *bodyCapTransport) selfHandler(u *url.URL) http.Handler {
	if t.self == nil || u == nil || u.Scheme != "http" || u.Port() != selfPort {
		return nil
	}
	switch host := u.Hostname(); host {
	case "localhost", "0.0.0.0":
	default:
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return nil
		}
	}
	return t.self()
}

// serveSelf answers req with the app's own handler, in-process, as if it came in over loopback.
func serveSelf(h http.Handler, req *http.Request) *http.Response {
	r := req.Clone(req.Context())
	r.RequestURI = req.URL.RequestURI()
	r.RemoteAddr = "127.0.0.1:0"
	if r.Body == nil {
		r.Body = http.NoBody
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	res := rec.Result()
	res.Request = req
	return res
}
