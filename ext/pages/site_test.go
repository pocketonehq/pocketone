package pages

import (
	"bytes"
	"fmt"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pagesv1 "pocketone.dev/ext/contracts/pages/v1"
)

func mapFS(files map[string]string) fstest.MapFS {
	out := fstest.MapFS{}
	for name, text := range files {
		out[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return out
}

// A site's pages from several places work as one folder: built in, an extension's, and the app's own in pb_pages.
func TestSite(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"+layout.ejs":                "PUBLIC <%- slot() %>",
		"index.ejs":                  "home",
		"_desk/+middleware.ts":       "export default () => { throw new Error('the app replaced it') }",
		"_desk/mail/index.ejs":       "app's <%= data.from %> <%- include('card', { n: 1 }) %>",
		"_desk/mail/topics.tsx":      "export default () => <b>tsx topics</b>",
		"_desk/orders/+superdash.ts": "export default { name: 'orders' }",
		"_desk/orders/index.ts":      "export const load = (ctx: any) => ({ who: ctx.auth ? ctx.auth.email() : 'nobody', card: ctx.include('card', { n: 2 }) })\nexport const post = (ctx: any) => { ctx.data.who = 'posted ' + ctx.req.body().x }",
		"_desk/orders/index.ets":     "<%= data.who %> <%- data.card %> <%= asset('app.css') %>",
		"_desk/orders/app.css":       "b{}",
		"_desk/orders/[id].ets":      "order <%= params.id %>",
		"_desk/api/index.ejs":        "a folder named api",
		"_desk/broken.ejs":           "<% throw ctx.httpError(403, 'not you') %>",
		"_desk/_private/other.ejs":   "other",
	})
	h, p := newServer(t, dir)
	s, err := p.Site(pagesv1.Options{
		Name: "desk", Base: "/_/desk", Folder: "_desk", Own: []string{"+middleware.ts"}, Extra: []string{"+superdash"},
		Sources: []pagesv1.Source{
			{Files: mapFS(map[string]string{
				"+layout.ets":       "[<%- slot() %>|<%= data.mw %>|<%= require('./_private/names').list(ctx) %>]",
				"+middleware.ts":    "export default (ctx: any, next: any) => { ctx.data.mw = 'mw'; return next() }",
				"+404.ets":          "none",
				"+error.ets":        "error <%= ctx.error.status %> <%= ctx.error.message %>",
				"index.ets":         "desk",
				"desk.css":          "a{}",
				"_private/card.ets": "card<%= n %>",
				"_private/names.ts": "export const list = (ctx: any) => ctx.req.event.get('folders').map((f: string) => require('../' + f).name).join()",
			})},
			{At: "mail", Files: mapFS(map[string]string{
				"+superdash.ts":  "export default { name: 'mail' }",
				"index.ets":      "built-in",
				"index.ts":       "export const load = () => ({ from: 'code' })",
				"topics.ets":     "ets topics",
				"unchanged.ets":  "unchanged",
				"+middleware.ts": "export default (ctx: any, next: any) => { ctx.data.mw = 'mail'; return next() }",
			})},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if errs := s.(site).p.Errors(); len(errs) > 0 {
		t.Fatal(errs)
	}
	if got := s.Find("+superdash"); !slices.Equal(got, []string{"mail/+superdash.ts", "orders/+superdash.ts"}) {
		t.Errorf("folders: %v", got)
	}
	for path, want := range map[string]bool{"/_/desk/desk.css": true, "/_/desk/orders/app.css": true, "/_/desk/orders": false, "/_/desk/nope.css": false,
		"/_/desk/mail/+superdash.ts": false, "/_/desk/_private/card.ets": false} {
		if s.Static(path) != want {
			t.Errorf("Static(%s) isn't %v", path, want)
		}
	}

	user, err := p.app.FindAuthRecordByEmail("users", "test@example.com")
	if err != nil {
		t.Fatal(err)
	}
	r, err := apis.NewRouter(p.app)
	if err != nil {
		t.Fatal(err)
	}
	r.Any("/_/desk/{path...}", func(e *core.RequestEvent) error {
		e.Auth = user
		e.Set("folders", s.Find("+superdash"))
		return s.Serve(e)
	})
	desk, err := r.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	get := func(h http.Handler, method, path string) (int, string) {
		req := httptest.NewRequest(method, path, strings.NewReader("x=1"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	check := func(method, path string, code int, want string) {
		t.Helper()
		if c, b := get(desk, method, path); c != code || b != want {
			t.Errorf("%s %s: %d %q, want %d %q", method, path, c, b, code, want)
		}
	}
	check("GET", "/_/desk/", 200, "[desk|mw|mail,orders]")
	check("GET", "/_/desk/mail/", 200, "[app's code card1|mail|mail,orders]") // its template replaced, its code kept
	check("GET", "/_/desk/mail/topics", 200, "[<b>tsx topics</b>|mail|mail,orders]")
	check("GET", "/_/desk/mail/unchanged", 200, "[unchanged|mail|mail,orders]")
	check("GET", "/_/desk/orders", 200, "[test@example.com card2 "+p2asset(s, "orders/app.css")+"|mw|mail,orders]")
	check("POST", "/_/desk/orders", 200, "[posted 1 card2 "+p2asset(s, "orders/app.css")+"|mw|mail,orders]")
	check("GET", "/_/desk/orders/7", 200, "[order 7|mw|mail,orders]")
	check("GET", "/_/desk/api", 200, "[a folder named api|mw|mail,orders]")
	check("GET", "/_/desk/nope", 404, "[none|mw|mail,orders]")
	check("GET", "/_/desk/broken", 403, "[error 403 not you|mw|mail,orders]")
	check("GET", p2asset(s, "orders/app.css"), 200, "b{}")
	check("GET", "/_/desk/desk.css", 200, "a{}")

	// the app's own site: nothing of the other one's
	if c, b := get(h, "GET", "/"); c != 200 || b != "PUBLIC home" {
		t.Errorf("the public site: %d %q", c, b)
	}
	if c, _ := get(h, "GET", "/_desk/orders"); c != 404 {
		t.Errorf("the desk's folder on the public site: %d", c)
	}

	// a file added and one taken away show up without a restart
	s.(site).p.cfg.RescanInterval = time.Nanosecond
	if err := os.WriteFile(filepath.Join(dir, "_desk", "new.ets"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "_desk", "mail", "index.ejs")); err != nil {
		t.Fatal(err)
	}
	check("GET", "/_/desk/new", 200, "[new|mw|mail,orders]")
	check("GET", "/_/desk/mail", 200, "[built-in|mail|mail,orders]")
	if err := os.RemoveAll(filepath.Join(dir, "_desk")); err != nil {
		t.Fatal(err)
	}
	check("GET", "/_/desk/", 200, "[desk|mw|mail]")
}

func p2asset(s pagesv1.Site, file string) string { return s.(site).p.Asset(".", "/"+file) }

func TestSiteOptions(t *testing.T) {
	_, p := newServer(t, writeTree(t, map[string]string{"index.ejs": "home"}))
	for name, o := range map[string]pagesv1.Options{
		"name":          {Name: "A b", Base: "/x"},
		"base":          {Name: "a", Base: "/x/"},
		"public folder": {Name: "a", Base: "/x", Folder: "shop"},
		"source":        {Name: "a", Base: "/x", Sources: []pagesv1.Source{{At: "../x", Files: fstest.MapFS{}}}},
	} {
		if _, err := p.Site(o); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// joined lists every layer's files, the last one's for each.
func TestJoinedFS(t *testing.T) {
	j := &joined{layers: []layer{
		{"", mapFS(map[string]string{"a.txt": "1", "p/x.ets": "1", "p/y.txt": "1"})},
		{"p/q", mapFS(map[string]string{"z.txt": "2", "deep/w.txt": "2"})},
		{"", mapFS(map[string]string{"a.txt": "3", "p/x.ejs": "3"})},
	}}
	var files []string
	err := fs.WalkDir(j, ".", func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, name)
		}
		return err
	})
	if want := []string{"a.txt", "p/q/deep/w.txt", "p/q/z.txt", "p/x.ejs", "p/y.txt"}; err != nil || !slices.Equal(files, want) {
		t.Errorf("files: %v, %v, want %v", files, err, want)
	}
	if b, err := j.ReadFile("a.txt"); err != nil || string(b) != "3" {
		t.Errorf("a.txt: %q, %v", b, err)
	}
	if _, err := j.Stat("p/x.ets"); err == nil {
		t.Error("a replaced template is still there")
	}
}

// ctx.pb() sends uploaded files on: one, several, none, and in a list with the names of saved ones.
func TestPBUploads(t *testing.T) {
	h, p := newServer(t, writeTree(t, map[string]string{"up.ts": `export const post = (ctx) => {
		const rec = ctx.pb().collection('docs').create({ title: ctx.req.body().title, one: ctx.req.files('one'), 'many+': ctx.req.files('many') })
		const more = ctx.pb().collection('docs').update(rec.id, { many: [...rec.many, ...ctx.req.files('many')] })
		ctx.res.json({ title: rec.title, one: rec.one, many: rec.many.length, more: more.many.length, kept: rec.many.every((n) => more.many.includes(n)) })
	}`}))
	c := core.NewBaseCollection("docs")
	c.CreateRule = new(string)
	c.UpdateRule = new(string)
	c.ViewRule = new(string)
	c.Fields.Add(&core.TextField{Name: "title"}, &core.FileField{Name: "one", MaxSelect: 1}, &core.FileField{Name: "many", MaxSelect: 9})
	if err := p.app.Save(c); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 1, 3} {
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		_ = w.WriteField("title", "007")
		for i := range n {
			for _, field := range []string{"one", "many"} {
				if field == "one" && i > 0 {
					continue
				}
				part, _ := w.CreateFormFile(field, "file.txt")
				_, _ = part.Write([]byte("text"))
			}
		}
		w.Close()
		req := httptest.NewRequest("POST", "/up", &b)
		req.Header.Set("Content-Type", w.FormDataContentType())
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if got := rec.Body.String(); !strings.Contains(got, fmt.Sprintf(`"many":%d,"more":%d`, n, 2*n)) || !strings.Contains(got, `"kept":true`) || strings.Contains(got, `"one":""`) != (n == 0) {
			t.Errorf("%d files: %s", n, got)
		}
	}
}

// Calls to the app's API come from the visitor's address, by whichever proxy header the app trusts.
func TestPBTrustedProxy(t *testing.T) {
	h, p := newServer(t, writeTree(t, map[string]string{"index.ejs": "<% ctx.pb().collection('demo2').getList(1, 1) %>ok"}))
	p.app.Settings().TrustedProxy.Headers = []string{"fly-client-ip"}
	var ip string
	p.app.OnRecordsListRequest("demo2").BindFunc(func(e *core.RecordsListRequestEvent) error {
		ip = e.RealIP()
		return e.Next()
	})
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Fly-Client-IP", "192.0.2.7")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if ip != "192.0.2.7" {
		t.Errorf("%d: the API saw %q", rec.Code, ip)
	}
}

// Other pages run while one waits for the API.
func TestPBWaits(t *testing.T) {
	h, p := newServer(t, writeTree(t, map[string]string{
		"slow.ejs":  "<% ctx.pb().collection('demo2').getList(1, 1) %>slow",
		"quick.ejs": "quick",
	}))
	asked, answer := make(chan struct{}), make(chan struct{})
	p.app.OnRecordsListRequest("demo2").BindFunc(func(e *core.RecordsListRequestEvent) error {
		close(asked)
		<-answer
		return e.Next()
	})
	get := func(path string) chan string {
		out := make(chan string, 1)
		go func() {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
			out <- rec.Body.String()
		}()
		return out
	}
	slow := get("/slow")
	<-asked
	select {
	case got := <-get("/quick"):
		if got != "quick" {
			t.Errorf("quick: %q", got)
		}
	case <-time.After(10 * time.Second):
		t.Error("the quick page waited for the slow one")
	}
	close(answer)
	if got := <-slow; got != "slow" {
		t.Errorf("slow: %q", got)
	}
}
