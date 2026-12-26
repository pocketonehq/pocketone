package superdash_test

import (
	"bytes"
	"fmt"
	"html"
	"image"
	"image/png"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

// everyField is a collection with a field of every type.
func everyField(s *superdashtest.Site) *core.Collection {
	s.T.Helper()
	tags := core.NewBaseCollection("tags")
	tags.Fields.Add(&core.TextField{Name: "name"})
	if err := s.App.Save(tags); err != nil {
		s.T.Fatal(err)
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
	if err := s.App.Save(c); err != nil {
		s.T.Fatal(err)
	}
	return c
}

// added fails the test unless a record was added and the browser sent on to the list. The result is its id.
func added(s *superdashtest.Site, collection string, res *http.Response) string {
	s.T.Helper()
	if to := s.Saved(res); to != collection {
		s.T.Errorf("sent on to %s, not the list", to)
	}
	var ids []string
	if err := s.App.RecordQuery(collection).Select("id").OrderBy("rowid DESC").Limit(1).Column(&ids); err != nil || len(ids) == 0 {
		s.T.Fatalf("nothing in %s: %v", collection, err)
	}
	return ids[0]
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
	s := superdashtest.New(t, nil)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	all, err := s.App.FindAllCollections()
	if err != nil {
		t.Fatal(err)
	}
	list := s.Body(s.Do("GET", "/_/collections/", nil, super))
	names := regexp.MustCompile(`<a href="/_/collections/([^"/]+)"><svg.+?</svg>([^<]+)</a>`).FindAllStringSubmatch(list, -1)
	if len(names) != len(all) || strings.Index(list, ">users<") > strings.Index(list, "System collections (") || strings.Index(list, "System collections (") > strings.Index(list, ">_superusers<") {
		t.Errorf("%d of %d collections:\n%s", len(names), len(all), list)
	}
	s.Page("/_/collections/?q=superu", super, 200, []string{`<details class="system" open>`, `class="none" hidden`}, nil)
	s.Page("/_/collections/?q=nope", super, 200, nil, []string{`class="none" hidden`})
	recordLink, opened := regexp.MustCompile(`<td[^>]*><a data-panel href="(/_/collections/[^"/]+/records/[^"]+)">`), 0
	for _, m := range names { // each opens, and so does its first record; neither shows a password hash or a token key
		at := "/_/collections/" + m[1]
		pages := []string{at}
		if link := recordLink.FindStringSubmatch(s.Body(s.Do("GET", at, nil, super))); link != nil {
			pages = append(pages, link[1])
			opened++
		}
		for _, at := range pages {
			res := s.Do("GET", at, nil, super)
			page := s.Body(res)
			if res.StatusCode != 200 {
				t.Errorf("%s: %d\n%s", at, res.StatusCode, page)
			}
			for _, secret := range []string{"tokenKey", "$2a$"} {
				if strings.Contains(page, secret) {
					t.Errorf("%s: shows %s", at, secret)
				}
			}
			if res := s.Do("GET", at, nil, user); res.StatusCode != 404 {
				t.Errorf("%s for a user: %d", at, res.StatusCode)
			}
		}
	}
	if opened == 0 {
		t.Error("no list links to its records")
	}
	check(s, want{"/_/collections/nope", super, 404, nil, nil}, want{"/_/collections/users/records/nope", super, 404, nil, nil},
		want{"/_/collections/users/nope", super, 404, nil, nil})
}

func TestRecordList(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	red, blue := s.Add("tags", map[string]any{"name": "Red"}), s.Add("tags", map[string]any{"name": "Blue"})
	for i := range 205 {
		tag := red
		if i%2 == 1 {
			tag = blue
		}
		s.Add("things", map[string]any{"title": fmt.Sprintf("<b>n %03d</b>", i), "price": i, "margin": "in the margin", "tag": tag.Id,
			"link": "javascript:alert(1)", "extra": strings.Repeat("é", 200), "code": "<i>code</i>", "html": "<p>x</p>&lt;script&gt;", "mail": "<u>@example.com"})
	}
	view := core.NewViewCollection("titles")
	view.ViewQuery = "SELECT id, title FROM things ORDER BY title"
	if err := s.App.Save(view); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/collections/things"
	q := func(q string) string { return at + "?q=" + url.QueryEscape(q) }
	check(s,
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
		want{"/_/collections/titles", super, 200, []string{"1 to 100 of 205 records", "n 000", "Download as JSON"}, []string{"n 100", "New record", ">Delete<"}},
		want{"/_/collections/titles/new", super, 404, nil, nil},
		want{"/_/collections/tags/pick?type=radio&name=field.tag&q=re", super, 200, []string{`type="radio" name="field.tag" value="` + red.Id + `"`, "Red"}, []string{"Blue", "<html"}},
	)
	v, err := s.App.FindFirstRecordByFilter("titles", "id != ''")
	if err != nil {
		t.Fatal(err)
	}
	check(s, want{"/_/collections/titles/records/" + v.Id, super, 200, []string{"&lt;b&gt;n"}, []string{"Save</button>", ">Delete<"}})
	if res := s.Send("/_/collections/titles/records/"+v.Id, super, &superdashtest.Form{}); res.StatusCode != 404 {
		t.Errorf("a view's record was changed: %d", res.StatusCode)
	}
}

func TestRecordForm(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	red, blue := s.Add("tags", map[string]any{"name": "Red"}), s.Add("tags", map[string]any{"name": "Blue"})
	super := s.SignedIn(devusers.SuperuserEmail)
	const add = "/_/collections/things/new"

	// the app's request hooks run, as for any other change
	hooks := 0
	s.App.OnRecordCreateRequest("things").BindFunc(func(e *core.RecordRequestEvent) error { hooks++; return e.Next() })
	s.App.OnRecordUpdateRequest("things").BindFunc(func(e *core.RecordRequestEvent) error { hooks++; return e.Next() })

	blank := s.Body(s.Do("GET", add, nil, super))
	for _, w := range []string{"What it&#39;s &lt;called&gt;", "margin (hidden)", "due (UTC)", "title *"} {
		if !strings.Contains(blank, w) {
			t.Errorf("the form lacks %q", w)
		}
	}
	f := superdashtest.ReadForm(t, blank)
	f.Set("field.title", "Two\r\nlines").Set("field.price", "2.5").Set("field.done", "on").Set("field.mail", "a@example.com").Set("field.link", "https://example.com/").
		Set("field.html", "<p>Hi</p>").Set("field.due", "2026-12-25T07:36").Set("field.extra", `{"big": 12345678901234567890, "s": "x"}`).Set("field.one", "b").Set("field.some", "x", "z").
		Set("field.tag", red.Id).Set("field.tags", blue.Id, red.Id).Set("field.at.lon", "-119.8").Set("field.at.lat", "39.5").Set("field.pin", "1234").Set("field.margin", "hidden").
		Attach("field.photo", "portrait.png", picture(t)).Attach("field.docs", "alpha.txt", []byte("a")).Attach("field.docs", "beta.txt", []byte("b"))
	id := added(s, "things", s.Send(add, super, f))
	r := s.Record("things", id)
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
	open := func() *superdashtest.Form {
		t.Helper()
		return superdashtest.ReadForm(t, s.Body(s.Do("GET", at, nil, super)))
	}
	without := func(r *core.Record) string {
		data := r.FieldsData()
		delete(data, "updated")
		return fmt.Sprint(data)
	}
	before := without(r)
	s.Saved(s.Send(at, super, open()))
	if after := without(s.Record("things", id)); after != before {
		t.Errorf("an untouched form changed the record:\n%s\n%s", before, after)
	}

	// files show, protected ones with a token that opens them
	page := s.Body(s.Do("GET", at, nil, super))
	doc := regexp.MustCompile(`href="(/api/files/[^"]+alpha_[^"]+\.txt\?token=[^"]+)"`).FindStringSubmatch(page)
	if doc == nil || s.Body(s.Do("GET", html.UnescapeString(doc[1]), nil, nil)) != "a" || !strings.Contains(page, "?thumb=100x100") {
		t.Errorf("files: %v in\n%s", doc, page)
	}
	docs := r.GetStringSlice("docs")
	f = open()
	f.Values["field.docs.keep"] = docs[1:]
	f.Values["field.some"], f.Values["field.tag"], f.Values["field.done"] = nil, []string{""}, nil
	f.Attach("field.docs", "gamma.txt", []byte("c")).Attach("field.photo", "another.png", picture(t))
	f.Set("field.due", "").Set("field.extra", "").Set("field.price", "")
	s.Saved(s.Send(at, super, f))
	now := s.Record("things", id)
	if got := now.GetStringSlice("docs"); len(got) != 2 || got[0] != docs[1] || !strings.HasPrefix(got[1], "gamma_") {
		t.Errorf("docs: %v, was %v", got, docs)
	}
	if !strings.HasPrefix(now.GetString("photo"), "another_") || now.GetString("tag") != "" || now.GetBool("done") || len(now.GetStringSlice("some")) != 0 ||
		now.GetString("due") != "" || now.GetFloat("price") != 0 || now.GetString("extra") != "null" || now.GetString("pin:hash") != r.GetString("pin:hash") {
		t.Errorf("emptied fields: %v", now.FieldsData())
	}

	// a big upload, more than other forms may send
	s.Saved(s.Send(at, super, open().Attach("field.docs", "big.bin", make([]byte, 35<<20))))

	// refused: what was typed stays, and nothing is saved
	refused := s.Send(at, super, open().Set("field.title", "").Set("field.mail", "nope").Set("field.margin", "typed <this>"))
	page = s.Body(refused)
	if refused.StatusCode != 400 || !strings.Contains(page, "typed &lt;this&gt;") || strings.Count(page, `class="wrong"`) != 2 {
		t.Errorf("refused: %d\n%s", refused.StatusCode, page)
	}
	s.Saved(s.Send(at, super, superdashtest.ReadForm(t, page).Set("field.title", "again").Set("field.mail", ""))) // corrected and sent again
	if now := s.Record("things", id); now.GetString("title") != "again" || now.GetString("margin") != "typed <this>" {
		t.Errorf("corrected: %v", now.FieldsData())
	}
	for field, bad := range map[string]string{"extra": "{", "price": "x"} {
		if res := s.Send(at, super, open().Set("field."+field, bad)); res.StatusCode != 400 || !strings.Contains(s.Body(res), `id="field.`+field+`-error"`) {
			t.Errorf("%s %q: %d", field, bad, res.StatusCode)
		}
	}

	// someone else saves while the form is open: their other fields stay, and the same field asks first
	f = open()
	other := s.Record("things", id)
	other.Load(map[string]any{"title": "theirs", "mail": "theirs@example.com"})
	if err := s.App.Save(other); err != nil {
		t.Fatal(err)
	}
	res := s.Send(at, super, f.Set("field.title", "mine").Set("field.price", "7"))
	page = s.Body(res)
	if res.StatusCode != 400 || !strings.Contains(page, "Someone else changed this") || s.Record("things", id).GetString("title") != "theirs" {
		t.Errorf("a clash: %d\n%s", res.StatusCode, page)
	}
	s.Saved(s.Send(at, super, superdashtest.ReadForm(t, page)))
	if now := s.Record("things", id); now.GetString("title") != "mine" || now.GetString("mail") != "theirs@example.com" || now.GetFloat("price") != 7 {
		t.Errorf("after the clash: %v", now.FieldsData())
	}

	// a duplicate has the values, and neither the id nor the files
	dup := s.Record("things", added(s, "things", s.Send(at+"/duplicate", super, s.Form(at+"/duplicate", super))))
	if dup.Id == id || dup.GetString("title") != "mine" || dup.GetString("photo") != "" || dup.GetFloat("price") != 7 {
		t.Errorf("duplicate: %v", dup.FieldsData())
	}

	if res := s.Send(at, s.SignedIn(devusers.UserEmail), open().Set("field.title", "user")); res.StatusCode != 404 {
		t.Errorf("a user changed a record: %d", res.StatusCode)
	}
	if res := s.Send(at, func(r *http.Request) { super(r); r.Header.Set("Sec-Fetch-Site", "cross-site") }, open().Set("field.title", "x")); res.StatusCode != 403 {
		t.Errorf("a form from another site: %d", res.StatusCode)
	}
}

func TestDeleteRecords(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	things := everyField(s)
	tag := things.Fields.GetByName("tag").(*core.RelationField)
	tag.Required = true
	if err := s.App.Save(things); err != nil {
		t.Fatal(err)
	}
	used, free, more := s.Add("tags", map[string]any{"name": "Used"}), s.Add("tags", map[string]any{"name": "Free"}), s.Add("tags", map[string]any{"name": "More"})
	s.Add("things", map[string]any{"title": "t", "tag": used.Id})
	super := s.SignedIn(devusers.SuperuserEmail)
	at := "/_/collections/tags/delete?back=" + url.QueryEscape("?q=e") + "&id=" + used.Id + "&id=" + free.Id
	check(s, want{at, super, 200, []string{"these 2 records", "Used", "Free", `href="/_/collections/tags?q=e" data-back>Cancel`}, []string{"More"}},
		want{"/_/collections/tags/delete?id=nope", super, 200, []string{"nothing selected"}, nil},
		want{"/_/collections/tags/delete?id=" + free.Id + "&back=//example.com", super, 200, []string{"Delete <strong>Free</strong>?", `href="/_/collections/tags" data-back>Cancel`}, nil})
	res := s.Send(at, super, &superdashtest.Form{})
	page := s.Body(res)
	if res.StatusCode != 400 || !strings.Contains(page, "Deleted 1 record.") || !strings.Contains(page, ">Used</a>") {
		t.Errorf("one refused: %d\n%s", res.StatusCode, page)
	}
	s.Record("tags", used.Id)
	if _, err := s.App.FindRecordById("tags", free.Id); err == nil {
		t.Error("Free is still there")
	}
	res = s.Send("/_/collections/tags/delete?back="+url.QueryEscape("?q=e")+"&id="+more.Id, super, &superdashtest.Form{})
	if res.StatusCode != 303 || res.Header.Get("Location") != "/_/collections/tags?q=e" {
		t.Errorf("deleted: %d to %s", res.StatusCode, res.Header.Get("Location"))
	}
}

func TestAccounts(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	const add = "/_/collections/users/new"
	f := superdashtest.ReadForm(t, s.Body(s.Do("GET", add, nil, super))).Set("field.email", "new@example.com").Set("field.password", "longenough1")
	f.Values.Set("passwordConfirm", "different1")
	res := s.Send(add, super, f)
	page := s.Body(res)
	if res.StatusCode != 400 || !strings.Contains(page, `id="field.password-error"`) || strings.Contains(page, "longenough1") {
		t.Errorf("passwords that differ: %d\n%s", res.StatusCode, page)
	}
	f = superdashtest.ReadForm(t, page).Set("field.password", "longenough1")
	f.Values.Set("passwordConfirm", "longenough1")
	id := added(s, "users", s.Send(add, super, f))
	if u := s.Record("users", id); !u.ValidatePassword("longenough1") || u.Email() != "new@example.com" {
		t.Errorf("the account: %v", u.PublicExport())
	}

	at := "/_/collections/users/records/" + id
	sent := s.App.TestMailer.TotalSend()
	// each is a page that asks, and only its form does it
	for _, action := range []string{"verify", "reset"} {
		page := at + "/" + action
		check(s, want{at, super, 200, []string{`href="` + page + `"`}, []string{`name="action"`}}, want{page, super, 200, []string{"<strong>new@example.com</strong>"}, nil}, want{page, s.SignedIn(devusers.UserEmail), 404, nil, nil})
		s.Do("POST", at, url.Values{"action": {action}}, super)
		s.Refused(s.Do("POST", page, nil, super), "Nothing was sent")
		s.Refused(s.Do("POST", page, url.Values{"email": {"old@example.com"}}, super), "Nothing was sent")
		if n := s.App.TestMailer.TotalSend(); n != sent {
			t.Fatalf("%s: %d emails before it was confirmed", action, n-sent)
		}
		s.Saved(s.Do("POST", page, s.Form(page, super).With(), super))
		for range 100 { // PocketBase sends them in the background
			if s.App.TestMailer.TotalSend() > sent {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if n := s.App.TestMailer.TotalSend(); n != sent+1 {
			t.Errorf("%s: %d emails", action, n-sent)
		}
		sent = s.App.TestMailer.TotalSend()
	}
	check(s, want{at + "/nope", super, 404, nil, nil}, want{at + "/toString", super, 404, nil, nil}, want{"/_/collections/things/records/x/signout", super, 404, nil, nil})

	res = s.Do("POST", at+"/token", url.Values{"minutes": {"5"}}, super)
	page = s.Body(res)
	for _, w := range []string{"import PocketBase from", "package:pocketbase/pocketbase.dart", "http://example.com", "js-sdk", "dart-sdk"} {
		if !strings.Contains(page, w) {
			t.Errorf("the token's page lacks %q in\n%s", w, page)
		}
	}
	m := regexp.MustCompile(`aria-label="Token">([^<]+)<`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("no token: %d", res.StatusCode)
	}
	if who, err := s.App.FindAuthRecordByToken(m[1], core.TokenTypeAuth); err != nil || who.Id != id {
		t.Errorf("the token signs in %v, %v", who, err)
	}
	if res := s.Do("POST", at+"/token", url.Values{"minutes": {"0"}}, super); res.StatusCode != 400 {
		t.Errorf("a token for no time: %d", res.StatusCode)
	}
	s.Do("POST", at, url.Values{"action": {"signout"}}, super)
	s.Page(at+"/signout", super, 200, []string{"new@example.com", "every device"}, []string{"stay signed in"})
	if _, err := s.App.FindAuthRecordByToken(m[1], core.TokenTypeAuth); err != nil {
		t.Error("signed out before it was confirmed")
	}
	s.Saved(s.Do("POST", at+"/signout", nil, super))
	if _, err := s.App.FindAuthRecordByToken(m[1], core.TokenTypeAuth); err == nil {
		t.Error("the token still works after signing out everywhere")
	}

	users, err := s.App.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	link := core.NewExternalAuth(s.App)
	link.SetCollectionRef(users.Id)
	link.SetRecordRef(id)
	link.SetProvider("github")
	link.SetProviderId("1")
	if err := s.App.Save(link); err != nil {
		t.Fatal(err)
	}
	check(s, want{at, super, 200, []string{`/_/collections/_externalAuths/records/` + link.Id + `">github</a>`}, nil},
		want{"/_/collections/_externalAuths/records/" + link.Id, super, 200, []string{"github"}, nil})
}

// Changing verified by hand needs its box ticked. Adding a record doesn't, nor does a superuser, who always is.
func TestVerifiedByHand(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	u := s.Collection("users")
	u.Fields.Add(&core.FileField{Name: "papers", MaxSelect: 2, MaxSize: 1 << 20})
	if err := s.App.Save(u); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	const add, box, sure = "/_/collections/users/new", "field.verified", "sure.verified"
	s.Page(add, super, 200, []string{box}, []string{sure})
	f := s.Form(add, super).Set("field.email", "new@example.com").Set("field.password", "longenough1").Set(box, "on")
	id := added(s, "users", s.Send(add, super, f.Set("passwordConfirm", "longenough1")))
	at := "/_/collections/users/records/" + id
	verified := func() bool { return s.Record("users", id).Verified() }
	if !verified() {
		t.Fatal("not added as verified")
	}

	s.Page(at, super, 200, []string{`data-by-hand="on"`, "not verified by hand"}, nil)
	s.Saved(s.Send(at, super, s.Form(at, super).Set("field.name", "Renamed"))) // nothing to ask
	f = s.Form(at, super).Set("field.name", "Again").Set("field.password", "longenough2").Set("passwordConfirm", "longenough2").Attach("field.papers", "a.txt", []byte("a"))
	delete(f.Values, box)
	page := s.Refused(s.Send(at, super, f), "Tick the box to change this by hand.")
	for _, w := range []string{"Pick the files again.", "Type the password again.", `value="Again"`, `data-by-hand="on"`} {
		if !strings.Contains(strings.ReplaceAll(page, ">\nAgain<", `value="Again"`), w) {
			t.Errorf("lacks %q in\n%s", w, page)
		}
	}
	if r := s.Record("users", id); !r.Verified() || r.GetString("name") != "Renamed" || strings.Contains(page, "longenough2") {
		t.Error("something was saved before it was confirmed, or the password is on the page")
	}
	s.Saved(s.Send(at, super, superdashtest.ReadForm(t, page).Set(sure, "on")))
	if verified() || s.Record("users", id).GetString("name") != "Again" {
		t.Error("not changed once it was confirmed")
	}

	// with the box ticked right away, the files and the password are saved too
	s.Page(at, super, 200, []string{`data-by-hand="off"`, "as verified by hand"}, nil)
	s.Saved(s.Send(at, super, s.Form(at, super).Set(box, "on").Set(sure, "on").Set("field.password", "longenough3").Set("passwordConfirm", "longenough3").Attach("field.papers", "a.txt", []byte("a"))))
	if r := s.Record("users", id); !r.Verified() || !r.ValidatePassword("longenough3") || len(r.GetStringSlice("papers")) != 1 {
		t.Errorf("saved: %v", r.FieldsData())
	}

	// verified by its owner meanwhile: a form that doesn't touch it neither asks nor changes it back
	r := s.Record("users", id)
	r.SetVerified(false)
	if err := s.App.Save(r); err != nil {
		t.Fatal(err)
	}
	f = s.Form(at, super).Set("field.name", "Third")
	r.SetVerified(true)
	if err := s.App.Save(r); err != nil {
		t.Fatal(err)
	}
	s.Saved(s.Send(at, super, f))
	if !verified() {
		t.Error("changed back")
	}

	me, err := s.App.FindAuthRecordByEmail(core.CollectionNameSuperusers, devusers.SuperuserEmail)
	if err != nil {
		t.Fatal(err)
	}
	s.Page("/_/collections/_superusers/records/"+me.Id, super, 200, []string{box}, []string{sure})
}

// Saving, adding and deleting go back to the list the record was opened from, with its search. Ctrl+S stays.
func TestBackToTheList(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	things := everyField(s)
	things.Fields.GetByName("tag").(*core.RelationField).CascadeDelete = true
	if err := s.App.Save(things); err != nil {
		t.Fatal(err)
	}
	red := s.Add("tags", map[string]any{"name": "Red"})
	super := s.SignedIn(devusers.SuperuserEmail)
	from := func(list string) func(*http.Request) {
		return func(r *http.Request) { super(r); r.Header.Set("Referer", "http://example.com"+list) }
	}
	action := regexp.MustCompile(`<form class="record" method="post" action="([^"]+)"`)
	at := "/_/collections/tags/records/" + red.Id
	for list, want := range map[string]string{
		"/_/collections/tags?q=e&page=2":  "/_/collections/tags?q=e&page=2",
		"/_/collections/things?sort=tag":  "/_/collections/things?sort=tag", // from a relation there
		"/_/collections/tags/schema":      "/_/collections/tags",
		"/_/logs/":                        "/_/collections/tags",
		"/_/collections/pick-image?q=tag": "/_/collections/tags",
	} {
		page := s.Page(at, from(list), 200, nil, nil)
		to := html.UnescapeString(action.FindStringSubmatch(page)[1])
		if res := s.Send(to, super, superdashtest.ReadForm(t, page)); res.StatusCode != 303 || res.Header.Get("Location") != want {
			t.Errorf("from %s: saved, then %s", list, res.Header.Get("Location"))
		}
		if res := s.Send(to, super, superdashtest.ReadForm(t, page).Set("stay", "1")); !strings.HasPrefix(res.Header.Get("Location"), at) {
			t.Errorf("from %s: Ctrl+S went to %s", list, res.Header.Get("Location"))
		}
	}
	for _, elsewhere := range []string{"//example.com", "https://example.com/_/collections/tags", "/_/collections/tags/../../x"} {
		if res := s.Send(at+"?back="+url.QueryEscape(elsewhere), super, s.Form(at, super)); res.Header.Get("Location") != "/_/collections/tags" {
			t.Errorf("back=%s went to %s", elsewhere, res.Header.Get("Location"))
		}
	}

	s.Page(at+"/delete", super, 200, []string{"Delete <strong>Red</strong>?", "Records in things that point to it", `href="` + at + `">Cancel`}, []string{"files", "data-back>Cancel"})
	s.Page("/_/collections/things/records/nope/delete", super, 404, nil, nil)
	check(s, want{at + "/delete", s.SignedIn(devusers.UserEmail), 404, nil, nil})
	if res := s.Send(at+"/delete?back="+url.QueryEscape("?q=e"), super, &superdashtest.Form{}); res.StatusCode != 303 || res.Header.Get("Location") != "/_/collections/tags?q=e" {
		t.Errorf("deleted: %d to %s", res.StatusCode, res.Header.Get("Location"))
	}
	if _, err := s.App.FindRecordById("tags", red.Id); err == nil {
		t.Error("still there")
	}
	s.Page("/_/collections/tags", super, 200, []string{"No records yet", ">New record</a>"}, []string{`role="search"`, "Columns"})
}

// The list of collections asks for the numbers of records.
func TestCollectionCounts(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	s.Add("things", map[string]any{"title": "One"})
	view := core.NewViewCollection("titles")
	view.ViewQuery = "SELECT id, title FROM things"
	if err := s.App.Save(view); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/collections/counts"
	check(s, want{at, super, 200, []string{`"` + c.Id + `":1`}, []string{view.Id, s.Collection("_superusers").Id}},
		want{at + "?system=1", super, 200, []string{`"` + s.Collection("_superusers").Id + `":`}, []string{c.Id}},
		want{at, s.SignedIn(devusers.UserEmail), 404, nil, nil})
}
