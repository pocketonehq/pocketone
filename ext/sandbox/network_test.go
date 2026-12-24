package sandbox

import (
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

// fetch, Node's http and WebSocket follow the egress policy and the body cap, as $http.send does.
func TestWebAPIsFollowNetworkRules(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Header.Get("Upgrade") == "websocket": // two messages, together over the cap, and then nothing
			sum := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
			conn, rw, err := w.(http.Hijacker).Hijack()
			if err != nil {
				return
			}
			defer conn.Close()
			fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(sum[:]))
			for range 2 {
				rw.WriteString("\x81\x7e\x03\x00" + strings.Repeat("w", 0x300))
			}
			_ = rw.Flush()
			_, _ = io.Copy(io.Discard, conn)
		case r.URL.Path == "/go":
			http.Redirect(w, r, "http://10.255.255.1/", http.StatusFound)
		case r.URL.Path == "/big":
			for range 4 {
				_, _ = io.WriteString(w, strings.Repeat("x", 512))
				w.(http.Flusher).Flush()
			}
		default:
			_, _ = io.WriteString(w, "hello")
		}
	}))
	defer srv.Close()
	_, run := sandboxed(t, &Sandbox{Dir: t.TempDir(), HTTPSendMaxTimeout: 5, HTTPSendMaxBody: 1024})
	ask := func(url, src string) string {
		t.Helper()
		if _, err := run(`globalThis.r = "pending"; (async (url) => { const get = (u) => new Promise((ok, no) => require("http").get(u, (res) => require("stream/consumers").text(res).then(ok, no)).on("error", no))
			const ws = (u) => new Promise((ok, no) => { let n = 0; const s = new WebSocket(u.replace("http", "ws")); s.onmessage = (e) => { if ((n += e.data.length) > 1024) ok("open " + n) }; s.onerror = (e) => no(e.error) })
			return ` + src + ` })("` + url + `").then((v) => { r = "ok " + v }, (e) => { r = "refused " + (e.cause ?? e).message })`); err != nil {
			t.Fatal(err)
		}
		for range 250 {
			v, err := run("r")
			if err != nil {
				t.Fatal(err)
			}
			if s := toString(v); s != "pending" {
				return s
			}
			time.Sleep(20 * time.Millisecond)
		}
		return "pending"
	}
	const fetched, got, socket = `(await fetch(url)).text()`, `get(url)`, `ws(url)`

	InstallEgressPolicy(EgressPolicy{})
	t.Cleanup(UninstallEgressPolicy)
	for _, url := range []string{srv.URL, "http://169.254.169.254/latest", "http://localhost:1/", "http://[::1]:1/"} {
		for _, src := range []string{fetched, got, socket} {
			if s := ask(url, src); !strings.HasPrefix(s, "refused") || !strings.Contains(s, "not allowed") {
				t.Errorf("%s of %s: %s", src, url, s)
			}
		}
	}

	InstallEgressPolicy(EgressPolicy{Allow: []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}})
	for _, c := range []struct{ path, src, want string }{
		{"/", fetched, "ok hello"}, {"/", got, "ok hello"}, {"/", socket, "ok open 1536"},
		{"/big", fetched, "refused response body larger than"}, {"/go", fetched, "refused"},
	} {
		s := ask(srv.URL+c.path, c.src)
		if !strings.HasPrefix(s, c.want) || c.path == "/go" && !strings.Contains(s, "not allowed") {
			t.Errorf("%s of %s: %s, want %s", c.src, c.path, s, c.want)
		}
	}
	if s := ask(srv.URL+"/big", got); !strings.HasPrefix(s, "refused") {
		t.Errorf("http.get over the cap: %s", s)
	}
}
