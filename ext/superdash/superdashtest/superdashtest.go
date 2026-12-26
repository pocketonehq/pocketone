// Package superdashtest tests an extension's pages in Superdash the way a browser uses them: sign in, open a page, fill in
// its form and send it.
//
//	s := superdashtest.New(t, nil, settings.New(), kv.New(), robotstxt.New())
//	super := s.SignedIn(devusers.SuperuserEmail)
//	s.Page("/_/robots-txt/", super, 200, []string{"robots.txt"}, nil)
//	s.Saved(s.Do("POST", "/_/robots-txt/", s.Form("/_/robots-txt/", super).With("aiTraining", "block"), super))
package superdashtest

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/net/html"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/logger"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/pages"
	"pocketone.dev/ext/superdash"
)

// Site is a running app with Superdash and the extensions under test.
type Site struct {
	T       *testing.T
	App     *tests.TestApp
	Handler http.Handler
	Pages   string // the app's pb_pages
}

// New serves an app the way apis.Serve does, PocketBase's own dashboard included, with the devusers accounts. layers is
// each extension's config, as pocketone.yaml has it; nil for none.
func New(t *testing.T, layers extkit.Config, more ...extkit.Extension) *Site {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	cheapPasswords(t, app)
	if err := devusers.Ensure(app); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	s := &Site{T: t, App: app, Pages: filepath.Join(dir, "pb_pages")}
	exts := append([]extkit.Extension{superdash.New(superdash.Config{}), pages.New(pages.Config{Dir: s.Pages, RescanInterval: time.Nanosecond})}, more...)
	if !slices.ContainsFunc(more, func(x extkit.Extension) bool { return x.Name() == kv.Name }) {
		exts = append(exts, kv.New()) // superdash needs it
	}
	jsvm.MustRegister(app, jsvm.Config{HooksDir: filepath.Join(dir, "pb_hooks"), MigrationsDir: filepath.Join(dir, "pb_migrations"), TypesDir: dir,
		OnInit: func(rt js.Runtime) { extkit.BindJS(app, rt, exts...) }})
	if _, err := extkit.Setup(app, exts, func(string) extkit.Config { return layers }, nil); err != nil {
		t.Fatal(err)
	}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	err = app.OnServe().Trigger(&core.ServeEvent{App: app, Router: r}, func(e *core.ServeEvent) error {
		// the wildcard PocketBase mounts its dashboard on, which Superdash's routes must live beside
		e.Router.GET("/_/{path...}", func(e *core.RequestEvent) error { return e.String(http.StatusOK, "stock") })
		s.Handler, err = e.Router.BuildMux()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// cheapPasswords lowers the hashing cost of the test app's passwords: every sign-in checks several, and at the real
// cost under -race the tests take a minute. It also turns off the two-step sign-in the test app's users have.
func cheapPasswords(t *testing.T, app core.App) {
	t.Helper()
	cols, err := app.FindAllCollections(core.CollectionTypeAuth)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cols {
		c.Fields.GetByName(core.FieldNamePassword).(*core.PasswordField).Cost = bcrypt.MinCost
		if c.Name == "users" {
			c.OTP.Enabled, c.MFA.Enabled, c.MFA.Rule = true, false, ""
		}
		if err := app.Save(c); err != nil {
			t.Fatal(err)
		}
		// PocketBase checks a failed sign-in against an existing record, so the seeded hashes count too
		recs, err := app.FindAllRecords(c)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range recs {
			r.SetPassword("1234567890")
			if err := app.SaveNoValidate(r); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Do sends a request. as is from SignedIn, or nil for someone who isn't.
func (s *Site) Do(method, path string, form url.Values, as func(*http.Request)) *http.Response {
	s.T.Helper()
	return s.answer(func() *http.Request {
		req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if as != nil {
			as(req)
		}
		return req
	})
}

// answer runs a request. When a page fails it only says that it did, so the request runs again with the app's logs on, to
// print why. They are off until then: PocketBase logs requests in the background, which races with a saved setting.
func (s *Site) answer(make func() *http.Request) *http.Response {
	s.T.Helper()
	rec := httptest.NewRecorder()
	s.Handler.ServeHTTP(rec, make())
	if rec.Code < 500 {
		return rec.Result()
	}
	if logs := &s.App.Settings().Logs; logs.MaxDays == 0 {
		logs.MaxDays = 1
	}
	s.Handler.ServeHTTP(httptest.NewRecorder(), make())
	if h, ok := s.App.Logger().Handler().(*logger.BatchHandler); ok {
		_ = h.WriteAll(context.WithValue(context.Background(), logger.BlockKey, true))
	}
	var logs []*core.Log
	if err := s.App.LogQuery().AndWhere(dbx.NewExp("message LIKE 'pages:%'")).OrderBy("rowid DESC").Limit(1).All(&logs); err != nil {
		s.T.Log(err)
	}
	for _, l := range logs {
		s.T.Logf("%s %s", l.Message, l.Data)
	}
	return rec.Result()
}

// Body is what a response says.
func (s *Site) Body(res *http.Response) string {
	s.T.Helper()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		s.T.Fatal(err)
	}
	return string(b)
}

// SignedIn signs one of the devusers accounts in: devusers.SuperuserEmail or devusers.UserEmail.
func (s *Site) SignedIn(email string) func(*http.Request) {
	s.T.Helper()
	res := s.Do("POST", superdash.LoginPath, url.Values{"identity": {email}, "password": {devusers.Password}}, nil)
	if res.Header.Get("Location") != superdash.HomePath || len(res.Cookies()) == 0 {
		s.T.Fatalf("%s: not signed in", email)
	}
	return After(nil, res)
}

// After is as with the cookies of a response, such as the message the next page shows.
func After(as func(*http.Request), res *http.Response) func(*http.Request) {
	return func(r *http.Request) {
		if as != nil {
			as(r)
		}
		for _, c := range res.Cookies() {
			r.AddCookie(c)
		}
	}
}

// Write adds a file to the app's own pages in pb_pages/_superdash.
func (s *Site) Write(name, text string) {
	s.T.Helper()
	file := filepath.Join(s.Pages, superdash.AppFolder, name)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		s.T.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		s.T.Fatal(err)
	}
}

// Page opens a page and checks its status, what it has and what it hasn't. The result is the page.
func (s *Site) Page(path string, as func(*http.Request), status int, has, hasNot []string) string {
	s.T.Helper()
	res := s.Do("GET", path, nil, as)
	page := s.Body(res)
	if res.StatusCode != status {
		s.T.Errorf("%s: status %d, want %d", path, res.StatusCode, status)
	}
	for _, w := range has {
		if !strings.Contains(page, w) {
			s.T.Errorf("%s: lacks %q in\n%s", path, w, page)
		}
	}
	for _, w := range hasNot {
		if strings.Contains(page, w) {
			s.T.Errorf("%s: shows %q", path, w)
		}
	}
	return page
}

// Form is a page's form as a browser would send it.
type Form struct {
	Values url.Values
	Files  map[string]map[string][]byte // by input, then by file name
}

func attr(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}

// ReadForm is the first form with method=post inside a page's main.
func ReadForm(t *testing.T, page string) *Form {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(page[max(0, strings.Index(page, "<main")):]))
	if err != nil {
		t.Fatal(err)
	}
	var found *html.Node
	for n := range doc.Descendants() {
		if m, _ := attr(n, "method"); n.Data == "form" && m == "post" {
			found = n
			break
		}
	}
	if found == nil {
		t.Fatalf("no form in\n%s", page)
	}
	f := &Form{Values: url.Values{}, Files: map[string]map[string][]byte{}}
	for n := range found.Descendants() {
		name, _ := attr(n, "name")
		value, hasValue := attr(n, "value")
		_, checked := attr(n, "checked")
		switch kind, _ := attr(n, "type"); {
		case name == "" || n.Data == "button" || kind == "file":
		case kind == "checkbox" || kind == "radio":
			if !hasValue {
				value = "on"
			}
			if checked {
				f.Values.Add(name, value)
			}
		case n.Data == "input":
			f.Values.Add(name, value)
		case n.Data == "textarea":
			text := ""
			if n.FirstChild != nil {
				text = n.FirstChild.Data
			}
			f.Values.Add(name, strings.ReplaceAll(text, "\n", "\r\n"))
		case n.Data == "select":
			picked, first, any := "", "", false
			for o := range n.Descendants() {
				if o.Data != "option" {
					continue
				}
				v, _ := attr(o, "value")
				if !any {
					first, any = v, true
				}
				if _, ok := attr(o, "selected"); ok {
					picked = v
				}
			}
			if picked == "" {
				picked = first
			}
			f.Values.Add(name, picked)
		}
	}
	return f
}

// Form opens a page and reads its form.
func (s *Site) Form(path string, as func(*http.Request)) *Form {
	s.T.Helper()
	return ReadForm(s.T, s.Body(s.Do("GET", path, nil, as)))
}

// With is the form's values with some changed: name, value, name, value... For Do.
func (f *Form) With(pairs ...string) url.Values {
	v := url.Values{}
	for name, values := range f.Values {
		v[name] = slices.Clone(values)
	}
	for i := 0; i < len(pairs); i += 2 {
		v.Set(pairs[i], pairs[i+1])
	}
	return v
}

// Set fills in an input, with several values for several ticks or none. For Send.
func (f *Form) Set(input string, values ...string) *Form {
	f.Values[input] = values
	return f
}

// Attach picks a file. For Send.
func (f *Form) Attach(input, name string, content []byte) *Form {
	if f.Files[input] == nil {
		f.Files[input] = map[string][]byte{}
	}
	f.Files[input][name] = content
	return f
}

// Send sends a form with its files.
func (s *Site) Send(path string, as func(*http.Request), f *Form) *http.Response {
	s.T.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for name, values := range f.Values {
		for _, v := range values {
			_ = w.WriteField(name, v)
		}
	}
	for input, files := range f.Files {
		for name, content := range files {
			part, err := w.CreateFormFile(input, name)
			if err != nil {
				s.T.Fatal(err)
			}
			_, _ = part.Write(content)
		}
	}
	w.Close()
	return s.answer(func() *http.Request {
		req := httptest.NewRequest("POST", path, bytes.NewReader(b.Bytes()))
		req.Header.Set("Content-Type", w.FormDataContentType())
		as(req)
		return req
	})
}

// Saved fails the test unless a form was taken and the browser sent on to another page. The result is the last part of
// that page's address, such as a new record's id.
func (s *Site) Saved(res *http.Response) string {
	s.T.Helper()
	to := res.Header.Get("Location")
	if res.StatusCode != http.StatusSeeOther {
		s.T.Fatalf("status %d\n%s", res.StatusCode, s.Body(res))
	}
	return to[strings.LastIndex(to, "/")+1:]
}

// Refused fails the test unless the page came back saying why it didn't save. The result is the page.
func (s *Site) Refused(res *http.Response, why string) string {
	s.T.Helper()
	page := s.Body(res)
	if res.StatusCode != http.StatusBadRequest || !strings.Contains(page, `role="alert"`) || !strings.Contains(page, why) {
		s.T.Errorf("status %d, want 400 with %q in\n%s", res.StatusCode, why, page)
	}
	return page
}

// Collection is a collection as it's saved now.
func (s *Site) Collection(name string) *core.Collection {
	s.T.Helper()
	c, err := s.App.FindCollectionByNameOrId(name)
	if err != nil {
		s.T.Fatal(err)
	}
	return c
}

// Record is a record as it's saved now.
func (s *Site) Record(collection, id string) *core.Record {
	s.T.Helper()
	r, err := s.App.FindRecordById(collection, id)
	if err != nil {
		s.T.Fatal(err)
	}
	return r
}

// Add saves a new record.
func (s *Site) Add(collection string, data map[string]any) *core.Record {
	s.T.Helper()
	r := core.NewRecord(s.Collection(collection))
	r.Load(data)
	if err := s.App.SaveNoValidate(r); err != nil {
		s.T.Fatal(err)
	}
	return r
}
