package extkit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type pathAPI interface{ Get(id string) string }

type pathImpl struct{}

func (pathImpl) Get(id string) string { return "got " + id }

type pathIn struct {
	ID string `json:"id"`
}

// A {name} path segment fills the input field of that name, on the host handler and from the client; a fixed segment
// wins over it. The host handler matches as http.ServeMux does: a GET op answers HEAD, a wrong method gets 405.
func TestPathParams(t *testing.T) {
	c := NewContract[pathAPI]("test.path/v1", One).HostProvidable()
	w := NewWire(c, "test_path", func(inner pathAPI, _ *Guard[pathAPI]) pathAPI { return inner },
		Op[pathAPI]{Name: "list", Method: "GET", Path: "all", Public: true, Proof: "none", Out: OutJSON,
			Invoke: func(context.Context, pathAPI, Auth, OpRequest) (any, error) { return "all", nil }},
		Op[pathAPI]{Name: "get", Method: "GET", Path: "{id}", Public: true, Proof: "none", Out: OutJSON,
			Invoke: func(_ context.Context, impl pathAPI, _ Auth, req OpRequest) (any, error) {
				var in pathIn
				if err := DecodeQuery(req.Query, &in); err != nil {
					return nil, err
				}
				return impl.Get(in.ID), nil
			}},
	)
	host := NewScope("test-host")
	prev := host.Registering("test")
	c.ProvideForInstances(host, func(string) pathAPI { return pathImpl{} })
	host.Registering(prev)
	srv := httptest.NewServer(w.HostHandler(host, func(*http.Request) (string, bool) { return "", true },
		func(*http.Request) Auth { return Auth{} }, http.NotFoundHandler()))
	t.Cleanup(srv.Close)

	call := w.Client(srv.URL, "", nil)
	var out string
	if err := call.Call(context.Background(), "GET", "{id}", pathIn{ID: "ams 1"}, &out); err != nil || out != "got ams 1" {
		t.Fatalf("by id: %q %v", out, err)
	}
	if err := call.Call(context.Background(), "GET", "all", struct{}{}, &out); err != nil || out != "all" {
		t.Fatalf("fixed path: %q %v", out, err)
	}
	if res, err := http.Get(srv.URL + "/api/_c/test.path/v1/lax-1/extra"); err != nil || res.StatusCode != 404 {
		t.Fatalf("too many segments: %v %v", res.StatusCode, err)
	}
	if res, err := http.Head(srv.URL + "/api/_c/test.path/v1/lax-1"); err != nil || res.StatusCode != 200 {
		t.Fatalf("HEAD of a GET op: %v %v", res.StatusCode, err)
	}
	if res, err := http.Post(srv.URL+"/api/_c/test.path/v1/lax-1", "application/json", nil); err != nil || res.StatusCode != 405 {
		t.Fatalf("wrong method: %v %v", res.StatusCode, err)
	}
}
