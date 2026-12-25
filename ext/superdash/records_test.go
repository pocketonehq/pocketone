package superdash

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"golang.org/x/net/html"
	"pocketone.dev/ext/devusers"
)

// form is a page's form as a browser would send it.
type form struct {
	values url.Values
	files  map[string]map[string][]byte // by input, then by file name
}

func attr(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}

// readForm is the first form with method=post inside main.
func readForm(t *testing.T, page string) *form {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(page[strings.Index(page, "<main"):]))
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
	f := &form{values: url.Values{}, files: map[string]map[string][]byte{}}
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
				f.values.Add(name, value)
			}
		case n.Data == "input":
			f.values.Add(name, value)
		case n.Data == "textarea":
			text := ""
			if n.FirstChild != nil {
				text = n.FirstChild.Data
			}
			f.values.Add(name, strings.ReplaceAll(text, "\n", "\r\n"))
		case n.Data == "select":
			picked := ""
			for o := range n.Descendants() {
				if _, ok := attr(o, "selected"); ok {
					picked, _ = attr(o, "value")
				}
			}
			f.values.Add(name, picked)
		}
	}
	return f
}

func (f *form) set(field string, values ...string) *form {
	f.values["field."+field] = values
	return f
}

func (f *form) attach(field, name string, content []byte) *form {
	field = "field." + field
	if f.files[field] == nil {
		f.files[field] = map[string][]byte{}
	}
	f.files[field][name] = content
	return f
}

func (s *site) send(at string, as func(*http.Request), f *form) *http.Response {
	s.t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for name, values := range f.values {
		for _, v := range values {
			_ = w.WriteField(name, v)
		}
	}
	for field, files := range f.files {
		for name, content := range files {
			part, err := w.CreateFormFile(field, name)
			if err != nil {
				s.t.Fatal(err)
			}
			_, _ = part.Write(content)
		}
	}
	w.Close()
	req := httptest.NewRequest("POST", at, &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	as(req)
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	return rec.Result()
}

// saved fails the test unless res went on to the page it saved, whose record id it returns.
func (s *site) saved(res *http.Response) string {
	s.t.Helper()
	to := res.Header.Get("Location")
	if res.StatusCode != http.StatusSeeOther {
		s.t.Fatalf("status %d\n%s", res.StatusCode, body(s.t, res))
	}
	return to[strings.LastIndex(to, "/")+1:]
}

func (s *site) record(collection, id string) *core.Record {
	s.t.Helper()
	r, err := s.app.FindRecordById(collection, id)
	if err != nil {
		s.t.Fatal(err)
	}
	return r
}

// everyField is a collection with a field of every type.
func everyField(s *site) *core.Collection {
	s.t.Helper()
	tags := core.NewBaseCollection("tags")
	tags.Fields.Add(&core.TextField{Name: "name"})
	if err := s.app.Save(tags); err != nil {
		s.t.Fatal(err)
	}
	c := core.NewBaseCollection("things")
	c.Fields.Add(
		&core.TextField{Name: "title", Required: true, Help: "What it's <called>"},
		&core.TextField{Name: "code", AutogeneratePattern: "[a-z]{8}"},
		&core.NumberField{Name: "price"}, &core.BoolField{Name: "done"}, &core.EmailField{Name: "mail"}, &core.URLField{Name: "link"},
		&core.EditorField{Name: "html"}, &core.DateField{Name: "due"}, &core.JSONField{Name: "extra"},
		&core.SelectField{Name: "one", Values: []string{"a", "b"}, MaxSelect: 1}, &core.SelectField{Name: "some", Values: []string{"x", "y", "z"}, MaxSelect: 3},
		&core.RelationField{Name: "tag", CollectionId: tags.Id, MaxSelect: 1}, &core.RelationField{Name: "tags", CollectionId: tags.Id, MaxSelect: 9},
		&core.FileField{Name: "photo", MaxSelect: 1, MaxSize: 1 << 20}, &core.FileField{Name: "docs", MaxSelect: 5, MaxSize: 40 << 20, Protected: true},
		&core.GeoPointField{Name: "at"}, &core.PasswordField{Name: "pin"}, &core.TextField{Name: "margin", Hidden: true},
		&core.AutodateField{Name: "created", OnCreate: true}, &core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	if err := s.app.Save(c); err != nil {
		s.t.Fatal(err)
	}
	return c
}

func (s *site) add(collection string, data map[string]any) *core.Record {
	s.t.Helper()
	c, err := s.app.FindCollectionByNameOrId(collection)
	if err != nil {
		s.t.Fatal(err)
	}
	r := core.NewRecord(c)
	r.Load(data)
	if err := s.app.SaveNoValidate(r); err != nil {
		s.t.Fatal(err)
	}
	return r
}

func picture(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestCollections(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	super, user := s.signedIn(devusers.SuperuserEmail), s.signedIn(devusers.UserEmail)
	all, err := s.app.FindAllCollections()
	if err != nil {
		t.Fatal(err)
	}
	list := body(t, s.do("GET", "/_/collections/", nil, super))
	names := regexp.MustCompile(`<a href="/_/collections/([^"]+)">([^<]+)</a>`).FindAllStringSubmatch(list, -1)
	if len(names) != len(all) || strings.Index(list, ">users<") > strings.Index(list, ">_superusers<") {
		t.Errorf("%d of %d collections:\n%s", len(names), len(all), list)
	}
	recordLink := regexp.MustCompile(`<td><a href="(/_/collections/[^"/]+/records/[^"]+)">`)
	for _, m := range names { // each opens, and so does its first record; neither shows a password hash or a token key
		at := "/_/collections/" + m[1]
		pages := []string{at}
		if link := recordLink.FindStringSubmatch(body(t, s.do("GET", at, nil, super))); link != nil {
			pages = append(pages, link[1])
		}
		for _, at := range pages {
			res := s.do("GET", at, nil, super)
			page := body(t, res)
			if res.StatusCode != 200 {
				t.Errorf("%s: %d\n%s", at, res.StatusCode, page)
			}
			for _, secret := range []string{"tokenKey", "$2a$"} {
				if strings.Contains(page, secret) {
					t.Errorf("%s: shows %s", at, secret)
				}
			}
			if res := s.do("GET", at, nil, user); res.StatusCode != 404 {
				t.Errorf("%s for a user: %d", at, res.StatusCode)
			}
		}
	}
	s.check(want{"/_/collections/nope", super, 404, nil, nil}, want{"/_/collections/users/records/nope", super, 404, nil, nil},
		want{"/_/collections/users/nope", super, 404, nil, nil})
}

func TestRecordList(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	everyField(s)
	red, blue := s.add("tags", map[string]any{"name": "Red"}), s.add("tags", map[string]any{"name": "Blue"})
	for i := range 205 {
		tag := red
		if i%2 == 1 {
			tag = blue
		}
		s.add("things", map[string]any{"title": fmt.Sprintf("<b>n %03d</b>", i), "price": i, "margin": "in the margin", "tag": tag.Id,
			"link": "javascript:alert(1)", "extra": strings.Repeat("é", 200), "code": "<i>code</i>", "html": "<p>x</p>&lt;script&gt;", "mail": "<u>@example.com"})
	}
	view := core.NewViewCollection("titles")
	view.ViewQuery = "SELECT id, title FROM things ORDER BY title"
	if err := s.app.Save(view); err != nil {
		t.Fatal(err)
	}
	super := s.signedIn(devusers.SuperuserEmail)
	const at = "/_/collections/things"
	q := func(q string) string { return at + "?q=" + url.QueryEscape(q) }
	s.check(
		want{at, super, 200, []string{"1 to 100 of 205 records", "&lt;b&gt;n 204", ">Red</a>", ">margin</a>", "in the margin", `href="?page=2" rel="next"`, "Page 1 of 3",
			strings.Repeat("é", 119) + "…"}, []string{"<b>n", "<i>code", "<u>", "<script>", "n 104&", `rel="prev"`, `href="javascript`}},
		want{at + "?page=3", super, 200, []string{"201 to 205 of 205 records", "n 000", `href="?page=2" rel="prev"`}, []string{`rel="next"`}},
		want{at + "?page=9", super, 200, []string{"Go to the first page"}, nil},
		want{at + "?sort=price", super, 200, []string{"n 000", `aria-sort="ascending"`, `href="?sort=-price"`, `href="?sort=price&amp;page=2"`}, []string{"n 204"}},
		want{at + "?sort=-tag", super, 200, []string{">Red</a>"}, []string{">Blue</a>, "}},
		want{at + "?sort=nope", super, 200, []string{"n 204"}, nil},
		want{q("n 01"), super, 200, []string{"10 records", "n 019", ">Clear</a>"}, []string{"n 020"}},
		want{q("price > 200 && tag.name = 'Red'"), super, 200, []string{"2 records", "n 202", "n 204"}, []string{"n 203"}},
		want{q("O'Hara \"x"), super, 200, []string{"No records match"}, nil},
		want{q("in the margin"), super, 200, []string{"No records match"}, nil}, // a hidden field is searched only by name
		want{q("nope = 1"), super, 400, []string{`role="alert"`, `value="nope = 1"`}, nil},
		want{"/_/collections/titles", super, 200, []string{"1 to 100 of 205 records", "n 000"}, []string{"n 100", "New record", "Delete selected", `class="tick"`}},
		want{"/_/collections/titles/new", super, 404, nil, nil},
		want{"/_/collections/tags/pick?type=radio&name=field.tag&q=re", super, 200, []string{`type="radio" name="field.tag" value="` + red.Id + `"`, "Red"}, []string{"Blue", "<html"}},
	)
	v, err := s.app.FindFirstRecordByFilter("titles", "id != ''")
	if err != nil {
		t.Fatal(err)
	}
	s.check(want{"/_/collections/titles/records/" + v.Id, super, 200, []string{"&lt;b&gt;n"}, []string{"Save</button>", ">Delete<"}})
	if res := s.send("/_/collections/titles/records/"+v.Id, super, &form{}); res.StatusCode != 404 {
		t.Errorf("a view's record was changed: %d", res.StatusCode)
	}
}

func TestRecordForm(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	everyField(s)
	red, blue := s.add("tags", map[string]any{"name": "Red"}), s.add("tags", map[string]any{"name": "Blue"})
	super := s.signedIn(devusers.SuperuserEmail)
	const add = "/_/collections/things/new"

	// the app's request hooks run, as for any other change
	hooks := 0
	s.app.OnRecordCreateRequest("things").BindFunc(func(e *core.RecordRequestEvent) error { hooks++; return e.Next() })
	s.app.OnRecordUpdateRequest("things").BindFunc(func(e *core.RecordRequestEvent) error { hooks++; return e.Next() })

	blank := body(t, s.do("GET", add, nil, super))
	for _, w := range []string{"What it&#39;s &lt;called&gt;", "margin (hidden)", "due (UTC)", "title *"} {
		if !strings.Contains(blank, w) {
			t.Errorf("the form lacks %q", w)
		}
	}
	f := readForm(t, blank)
	f.set("title", "Two\r\nlines").set("price", "2.5").set("done", "on").set("mail", "a@example.com").set("link", "https://example.com/").
		set("html", "<p>Hi</p>").set("due", "2026-12-25T07:36").set("extra", `{"big": 12345678901234567890, "s": "x"}`).set("one", "b").set("some", "x", "z").
		set("tag", red.Id).set("tags", blue.Id, red.Id).set("at.lon", "-119.8").set("at.lat", "39.5").set("pin", "1234").set("margin", "hidden").
		attach("photo", "portrait.png", picture(t)).attach("docs", "alpha.txt", []byte("a")).attach("docs", "beta.txt", []byte("b"))
	id := s.saved(s.send(add, super, f))
	r := s.record("things", id)
	for field, want := range map[string]string{"title": "Two\nlines", "price": "2.5", "done": "true", "mail": "a@example.com", "link": "https://example.com/", "html": "<p>Hi</p>",
		"due": "2026-12-25 07:36:00.000Z", "one": "b", "tag": red.Id, "margin": "hidden", "at": `{"lon":-119.8,"lat":39.5}`} {
		if got := r.GetString(field); got != want {
			t.Errorf("%s: %q, want %q", field, got, want)
		}
	}
	if !strings.Contains(r.GetString("extra"), "12345678901234567890") {
		t.Errorf("a long number in JSON was rounded: %s", r.GetString("extra"))
	}
	if !slices.Equal(r.GetStringSlice("some"), []string{"x", "z"}) || !slices.Equal(r.GetStringSlice("tags"), []string{blue.Id, red.Id}) {
		t.Errorf("some %v, tags %v", r.GetStringSlice("some"), r.GetStringSlice("tags"))
	}
	if len(r.GetString("code")) != 8 || r.GetString("pin:hash") == "" || len(r.GetStringSlice("docs")) != 2 || r.GetString("photo") == "" {
		t.Errorf("code %q, docs %v, photo %q", r.GetString("code"), r.GetStringSlice("docs"), r.GetString("photo"))
	}
	if hooks != 1 {
		t.Errorf("%d request hooks ran", hooks)
	}

	// saving the form as it is changes nothing
	at := "/_/collections/things/records/" + id
	open := func() *form { t.Helper(); return readForm(t, body(t, s.do("GET", at, nil, super))) }
	without := func(r *core.Record) string {
		data := r.FieldsData()
		delete(data, "updated")
		return fmt.Sprint(data)
	}
	before := without(r)
	s.saved(s.send(at, super, open()))
	if after := without(s.record("things", id)); after != before {
		t.Errorf("an untouched form changed the record:\n%s\n%s", before, after)
	}

	// files show, protected ones with a token that opens them
	page := body(t, s.do("GET", at, nil, super))
	doc := regexp.MustCompile(`href="(/api/files/[^"]+alpha_[^"]+\.txt\?token=[^"]+)"`).FindStringSubmatch(page)
	if doc == nil || body(t, s.do("GET", html.UnescapeString(doc[1]), nil, nil)) != "a" || !strings.Contains(page, "?thumb=100x100") {
		t.Errorf("files: %v in\n%s", doc, page)
	}
	docs := r.GetStringSlice("docs")
	f = open()
	f.values["field.docs.keep"] = docs[1:]
	f.values["field.some"], f.values["field.tag"], f.values["field.done"] = nil, []string{""}, nil
	f.attach("docs", "gamma.txt", []byte("c")).attach("photo", "another.png", picture(t))
	f.set("due", "").set("extra", "").set("price", "")
	s.saved(s.send(at, super, f))
	now := s.record("things", id)
	if got := now.GetStringSlice("docs"); len(got) != 2 || got[0] != docs[1] || !strings.HasPrefix(got[1], "gamma_") {
		t.Errorf("docs: %v, was %v", got, docs)
	}
	if !strings.HasPrefix(now.GetString("photo"), "another_") || now.GetString("tag") != "" || now.GetBool("done") || len(now.GetStringSlice("some")) != 0 ||
		now.GetString("due") != "" || now.GetFloat("price") != 0 || now.GetString("extra") != "null" || now.GetString("pin:hash") != r.GetString("pin:hash") {
		t.Errorf("emptied fields: %v", now.FieldsData())
	}

	// a big upload, more than other forms may send
	s.saved(s.send(at, super, open().attach("docs", "big.bin", make([]byte, 35<<20))))

	// refused: what was typed stays, and nothing is saved
	refused := s.send(at, super, open().set("title", "").set("mail", "nope").set("margin", "typed <this>"))
	page = body(t, refused)
	if refused.StatusCode != 400 || !strings.Contains(page, "typed &lt;this&gt;") || strings.Count(page, `class="wrong"`) != 2 {
		t.Errorf("refused: %d\n%s", refused.StatusCode, page)
	}
	s.saved(s.send(at, super, readForm(t, page).set("title", "again").set("mail", ""))) // corrected and sent again
	if now := s.record("things", id); now.GetString("title") != "again" || now.GetString("margin") != "typed <this>" {
		t.Errorf("corrected: %v", now.FieldsData())
	}
	for field, bad := range map[string]string{"extra": "{", "price": "x"} {
		if res := s.send(at, super, open().set(field, bad)); res.StatusCode != 400 || !strings.Contains(body(t, res), `id="field.`+field+`-error"`) {
			t.Errorf("%s %q: %d", field, bad, res.StatusCode)
		}
	}

	// someone else saves while the form is open: their other fields stay, and the same field asks first
	f = open()
	other := s.record("things", id)
	other.Load(map[string]any{"title": "theirs", "mail": "theirs@example.com"})
	if err := s.app.Save(other); err != nil {
		t.Fatal(err)
	}
	res := s.send(at, super, f.set("title", "mine").set("price", "7"))
	page = body(t, res)
	if res.StatusCode != 400 || !strings.Contains(page, "Someone else changed this") || s.record("things", id).GetString("title") != "theirs" {
		t.Errorf("a clash: %d\n%s", res.StatusCode, page)
	}
	s.saved(s.send(at, super, readForm(t, page)))
	if now := s.record("things", id); now.GetString("title") != "mine" || now.GetString("mail") != "theirs@example.com" || now.GetFloat("price") != 7 {
		t.Errorf("after the clash: %v", now.FieldsData())
	}

	// a duplicate has the values, and neither the id nor the files
	dup := s.record("things", s.saved(s.send(add+"?from="+id, super, readForm(t, body(t, s.do("GET", add+"?from="+id, nil, super))))))
	if dup.Id == id || dup.GetString("title") != "mine" || dup.GetString("photo") != "" || dup.GetFloat("price") != 7 {
		t.Errorf("duplicate: %v", dup.FieldsData())
	}

	if res := s.send(at, s.signedIn(devusers.UserEmail), open().set("title", "user")); res.StatusCode != 404 {
		t.Errorf("a user changed a record: %d", res.StatusCode)
	}
	if res := s.send(at, func(r *http.Request) { super(r); r.Header.Set("Sec-Fetch-Site", "cross-site") }, open().set("title", "x")); res.StatusCode != 403 {
		t.Errorf("a form from another site: %d", res.StatusCode)
	}
}

func TestDeleteRecords(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	things := everyField(s)
	tag := things.Fields.GetByName("tag").(*core.RelationField)
	tag.Required = true
	if err := s.app.Save(things); err != nil {
		t.Fatal(err)
	}
	used, free, more := s.add("tags", map[string]any{"name": "Used"}), s.add("tags", map[string]any{"name": "Free"}), s.add("tags", map[string]any{"name": "More"})
	s.add("things", map[string]any{"title": "t", "tag": used.Id})
	super := s.signedIn(devusers.SuperuserEmail)
	at := "/_/collections/tags/delete?back=" + url.QueryEscape("?q=e") + "&id=" + used.Id + "&id=" + free.Id
	s.check(want{at, super, 200, []string{"these 2 records", "Used", "Free", `href="/_/collections/tags?q=e">Cancel`}, []string{"More"}},
		want{"/_/collections/tags/delete?id=nope", super, 200, []string{"nothing selected"}, nil},
		want{"/_/collections/tags/delete?id=" + free.Id + "&back=//example.com", super, 200, []string{`href="/_/collections/tags">Cancel`}, nil})
	res := s.send(at, super, &form{})
	page := body(t, res)
	if res.StatusCode != 400 || !strings.Contains(page, "Deleted 1 record.") || !strings.Contains(page, ">Used</a>") {
		t.Errorf("one refused: %d\n%s", res.StatusCode, page)
	}
	s.record("tags", used.Id)
	if _, err := s.app.FindRecordById("tags", free.Id); err == nil {
		t.Error("Free is still there")
	}
	res = s.send("/_/collections/tags/delete?back="+url.QueryEscape("?q=e")+"&id="+more.Id, super, &form{})
	if res.StatusCode != 303 || res.Header.Get("Location") != "/_/collections/tags?q=e" {
		t.Errorf("deleted: %d to %s", res.StatusCode, res.Header.Get("Location"))
	}
}

func TestAccounts(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	super := s.signedIn(devusers.SuperuserEmail)
	const add = "/_/collections/users/new"
	f := readForm(t, body(t, s.do("GET", add, nil, super))).set("email", "new@example.com").set("password", "longenough1")
	f.values.Set("passwordConfirm", "different1")
	res := s.send(add, super, f)
	page := body(t, res)
	if res.StatusCode != 400 || !strings.Contains(page, `id="field.password-error"`) || strings.Contains(page, "longenough1") {
		t.Errorf("passwords that differ: %d\n%s", res.StatusCode, page)
	}
	f = readForm(t, page).set("password", "longenough1")
	f.values.Set("passwordConfirm", "longenough1")
	id := s.saved(s.send(add, super, f))
	if u := s.record("users", id); !u.ValidatePassword("longenough1") || u.Email() != "new@example.com" {
		t.Errorf("the account: %v", u.PublicExport())
	}

	at := "/_/collections/users/records/" + id
	act := func(action string) *http.Response { return s.do("POST", at, url.Values{"action": {action}}, super) }
	for _, action := range []string{"verify", "reset"} {
		if res := act(action); res.StatusCode != 303 {
			t.Errorf("%s: %d\n%s", action, res.StatusCode, body(t, res))
		}
	}
	if res := act("nope"); res.StatusCode != 400 {
		t.Errorf("an unknown action: %d", res.StatusCode)
	}

	res = s.do("POST", at+"/token", url.Values{"minutes": {"5"}}, super)
	m := regexp.MustCompile(`aria-label="Token">([^<]+)<`).FindStringSubmatch(body(t, res))
	if m == nil {
		t.Fatalf("no token: %d", res.StatusCode)
	}
	if who, err := s.app.FindAuthRecordByToken(m[1], core.TokenTypeAuth); err != nil || who.Id != id {
		t.Errorf("the token signs in %v, %v", who, err)
	}
	if res := s.do("POST", at+"/token", url.Values{"minutes": {"0"}}, super); res.StatusCode != 400 {
		t.Errorf("a token for no time: %d", res.StatusCode)
	}
	if res := act("signout"); res.StatusCode != 303 {
		t.Errorf("signout: %d", res.StatusCode)
	}
	if _, err := s.app.FindAuthRecordByToken(m[1], core.TokenTypeAuth); err == nil {
		t.Error("the token still works after signing out everywhere")
	}

	users, err := s.app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	link := core.NewExternalAuth(s.app)
	link.SetCollectionRef(users.Id)
	link.SetRecordRef(id)
	link.SetProvider("github")
	link.SetProviderId("1")
	if err := s.app.Save(link); err != nil {
		t.Fatal(err)
	}
	s.check(want{at, super, 200, []string{`/_/collections/_externalAuths/records/` + link.Id + `">github</a>`}, nil},
		want{"/_/collections/_externalAuths/records/" + link.Id, super, 200, []string{"github"}, nil})
}
