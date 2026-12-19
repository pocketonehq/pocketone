package sandbox

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// $http.send to the app's old loopback address (http://localhost:8090 and friends) is served by Self in-process, even
// with the egress policy on; other loopback ports, https and other hosts go through the dialer as before.
func TestHTTPSendToLocalhost8090IsServedBySelf(t *testing.T) {
	InstallEgressPolicy(EgressPolicy{})
	t.Cleanup(UninstallEgressPolicy)

	var got []string
	self := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, r.Method+" "+r.URL.RequestURI()+" "+string(body)+" "+r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	sb := &Sandbox{Self: func() http.Handler { return self }, HTTPSendMaxBody: 1 << 20}
	c := sb.httpClient()

	for _, u := range []string{
		"http://localhost:8090/api/health?x=1",
		"http://127.0.0.1:8090/api/health?x=1",
		"http://[::1]:8090/api/health?x=1",
		"http://0.0.0.0:8090/api/health?x=1",
	} {
		req, _ := http.NewRequest(http.MethodPost, u, strings.NewReader("hi"))
		req.Header.Set("Authorization", "tok")
		res, err := c.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", u, err)
		}
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode != 200 || string(b) != `{"ok":true}` {
			t.Fatalf("%s: %d %s", u, res.StatusCode, b)
		}
	}
	if len(got) != 4 || got[0] != "POST /api/health?x=1 hi tok" {
		t.Fatalf("self saw %q", got)
	}

	for _, u := range []string{"http://localhost:8091/", "https://localhost:8090/", "http://10.0.0.1:8090/"} {
		if _, err := c.Get(u); err == nil || !strings.Contains(err.Error(), "not allowed") {
			t.Errorf("%s: want the egress policy's refusal, got %v", u, err)
		}
	}

	// before the handler exists (Self returns nil), the request is dialed and refused, as without Self
	sb2 := &Sandbox{Self: func() http.Handler { return nil }}
	if _, err := sb2.httpClient().Get("http://localhost:8090/"); err == nil {
		t.Error("nil Self: request went through")
	}
}
