package jsvm

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Other JS runs while a hook reads the body of a client that sends it slowly.
func TestSlowBodyLetsOtherJSRun(t *testing.T) {
	const form = "application/x-www-form-urlencoded"
	const multi = "multipart/form-data; boundary=B"
	const file = "--B\r\nContent-Disposition: form-data; name=\"f\"; filename=\"a.txt\"\r\n\r\nhello\r\n--B--\r\n"
	for name, c := range map[string]struct{ js, contentType, body, want string }{
		"requestInfo":        {`e.requestInfo().body.a`, "application/json", `{"a":"b"}`, "b"},
		"bindBody":           {`(() => { const d = new DynamicModel({ a: "" }); e.bindBody(d); return d.a })()`, "application/json", `{"a":"b"}`, "b"},
		"findUploadedFiles":  {`e.findUploadedFiles("f")[0].originalName`, multi, file, "a.txt"},
		"toString":           {`toString(e.request.body)`, "text/plain", "0123456789", "0123456789"},
		"toBytes":            {`"" + toBytes(e.request.body).length`, "text/plain", "0123456789", "10"},
		"readerToString":     {`readerToString(e.request.body)`, "text/plain", "0123456789", "0123456789"},
		"toString.async":     {`await toString.async(e.request.body)`, "text/plain", "0123456789", "0123456789"},
		"formValue":          {`e.request.formValue("a")`, form, "a=b&c=d12345", "b"},
		"postFormValue":      {`e.request.postFormValue("a")`, form, "a=b&c=d12345", "b"},
		"parseForm":          {`(e.request.parseForm(), e.request.form.get("a"))`, form, "a=b&c=d12345", "b"},
		"parseMultipartForm": {`(e.request.parseMultipartForm(1 << 20), "ok")`, multi, file, "ok"},
		"middleware":         {`"after"`, "application/json", `{"a":"b"}`, "after"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fn := "(e) =>"
			if strings.Contains(c.js, "await") {
				fn = "async (e) =>"
			}
			mw := ""
			if name == "middleware" {
				mw = `routerUse((e) => { if (e.request.method == "POST") e.requestInfo(); return e.next() })`
			}
			_, _, h := pbAppNoClose(t, deadlockCfg(), mw+`
				routerAdd("GET", "/ok", (e) => e.string(200, "ok"))
				routerAdd("POST", "/read", `+fn+` { const v = `+c.js+`; return e.string(200, v) })`)
			srv := httptest.NewServer(h)
			defer srv.Close()
			pr, pw := io.Pipe()
			release := make(chan struct{})
			go func() {
				half := len(c.body) / 2
				_, _ = io.WriteString(pw, c.body[:half])
				<-release
				_, _ = io.WriteString(pw, c.body[half:])
				_ = pw.Close()
			}()
			got := make(chan string, 1)
			go func() {
				res, err := http.Post(srv.URL+"/read", c.contentType, pr)
				if err != nil {
					got <- err.Error()
					return
				}
				defer res.Body.Close()
				b, _ := io.ReadAll(res.Body)
				got <- string(b)
			}()
			time.Sleep(300 * time.Millisecond) // the hook is reading
			cl := http.Client{Timeout: 3 * time.Second}
			res, err := cl.Get(srv.URL + "/ok")
			if err != nil {
				t.Errorf("another request waited for the slow body: %v", err)
			} else {
				res.Body.Close()
			}
			close(release)
			if b := <-got; b != c.want {
				t.Errorf("read %q, want %q", b, c.want)
			}
		})
	}
}
