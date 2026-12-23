package jsvm

import (
	"net/http/httptest"
	"testing"
	"time"
)

// $http.send and $filesystem.fileFromURL let other JS run while they wait: a hook can call a route of its own app.
func TestHTTPLetsOtherJSRun(t *testing.T) {
	_, vm, h := pbAppNoClose(t, deadlockCfg(), `
		routerAdd("GET", "/inner", (e) => { sleep(20); return e.string(200, "inner") })
		routerAdd("GET", "/send", (e) => e.string(200, $http.send({ url: base + "/inner", timeout: 5 }).raw))
		routerAdd("GET", "/file", (e) => e.string(200, "size " + $filesystem.fileFromURL(base + "/inner", 5).size))
	`)
	srv := httptest.NewServer(h)
	defer srv.Close()
	if err := vm.Eval(`globalThis.base = "`+srv.URL+`"`, "base.js"); err != nil {
		t.Fatal(err)
	}
	for url, want := range map[string]string{"/send": "inner", "/file": "size 5"} {
		start := time.Now()
		if code, b := send(h, "GET", url, ""); code != 200 || b != want {
			t.Errorf("%s: %d %s after %s", url, code, b, time.Since(start))
		}
	}
}
