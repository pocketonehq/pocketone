package superdash

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	"pocketone.dev/ext/devusers"
)

func (s *site) collection(name string) *core.Collection {
	s.t.Helper()
	c, err := s.app.FindCollectionByNameOrId(name)
	if err != nil {
		s.t.Fatal(err)
	}
	return c
}

func (s *site) form(at string, as func(*http.Request)) *form {
	s.t.Helper()
	return readForm(s.t, body(s.t, s.do("GET", at, nil, as)))
}

// with is the form with some of its inputs changed: name, value, name, value...
func (f *form) with(pairs ...string) url.Values {
	v := url.Values{}
	for name, values := range f.values {
		v[name] = slices.Clone(values)
	}
	for i := 0; i < len(pairs); i += 2 {
		v.Set(pairs[i], pairs[i+1])
	}
	return v
}

// refused fails the test unless the page says why it didn't save.
func (s *site) refused(res *http.Response, why string) string {
	s.t.Helper()
	page := body(s.t, res)
	if res.StatusCode != 400 || !strings.Contains(page, `role="alert"`) || !strings.Contains(page, why) {
		s.t.Errorf("status %d, want 400 with %q in\n%s", res.StatusCode, why, page)
	}
	return page
}

func rule(r *string) string {
	if r == nil {
		return "nil"
	}
	return "=" + *r
}

func TestRules(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	everyField(s)
	super, user := s.signedIn(devusers.SuperuserEmail), s.signedIn(devusers.UserEmail)
	const at = "/_/collections/things/rules"
	post := func(v url.Values) *http.Response { return s.do("POST", at, v, super) }
	s.check(
		want{at, super, 200, []string{`aria-current="page">Rules</a>`, `href="/_/collections/things/schema"`, `value="superusers" checked`}, []string{"Sign in</legend>"}},
		want{at, user, 404, nil, nil},
		want{"/_/collections/users/rules", super, 200, []string{"Sign in</legend>", "Manage</legend>"}, []string{`name="who.manageRule" value="anyone"`}},
		want{"/_/collections/_superusers/rules", super, 200, []string{"<fieldset disabled>"}, nil},
	)

	s.saved(post(s.form(at, super).with("who.listRule", "anyone", "who.viewRule", "some", "rule.viewRule", " title != '' ")))
	c := s.collection("things")
	if rule(c.ListRule) != "=" || rule(c.ViewRule) != "=title != ''" || c.CreateRule != nil || c.UpdateRule != nil || c.DeleteRule != nil {
		t.Errorf("rules: %s %s %s", rule(c.ListRule), rule(c.ViewRule), rule(c.CreateRule))
	}
	// an empty rule would be open to anyone, so it isn't taken as one
	s.refused(post(s.form(at, super).with("who.deleteRule", "some", "rule.deleteRule", "  ")), "Write the rule")
	page := s.refused(post(s.form(at, super).with("who.deleteRule", "some", "rule.deleteRule", "nope = 1")), "Invalid rule")
	if !strings.Contains(page, "nope = 1") || s.collection("things").DeleteRule != nil {
		t.Error("a rule that isn't valid was lost or saved")
	}
	s.refused(post(url.Values{}), "Choose who can")

	// someone else changes one rule meanwhile
	f := s.form(at, super)
	c = s.collection("things")
	c.ListRule, c.UpdateRule = nil, types.Pointer("done = true")
	if err := s.app.Save(c); err != nil {
		t.Fatal(err)
	}
	page = s.refused(post(f.with("who.listRule", "some", "rule.listRule", "price > 1")), "Someone else changed this")
	if s.collection("things").ListRule != nil {
		t.Error("their rule was replaced without asking")
	}
	s.saved(post(readForm(t, page).with()))
	if c := s.collection("things"); rule(c.ListRule) != "=price > 1" || rule(c.UpdateRule) != "=done = true" {
		t.Errorf("after the clash: %s %s", rule(c.ListRule), rule(c.UpdateRule))
	}
	if res := s.do("POST", at, f.with("who.listRule", "anyone"), user); res.StatusCode != 404 {
		t.Errorf("a user changed the rules: %d", res.StatusCode)
	}
}

func TestSchemaFields(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	c := everyField(s)
	super := s.signedIn(devusers.SuperuserEmail)
	const at = "/_/collections/things"
	s.check(want{at + "/schema", super, 200, []string{">title</a>", "Plain text", "required", "to tags", "up to 3 of x, y, z", "No indexes"}, nil},
		want{at + "/schema", s.signedIn(devusers.UserEmail), 404, nil, nil},
		want{at + "/new-field?type=nope", super, 404, nil, nil}, want{at + "/new-field?type=toString", super, 404, nil, nil}, want{at + "/fields/nope", super, 404, nil, nil})

	// saving any field as it is changes nothing
	before := s.collection("things").Fields.String()
	for _, f := range c.Fields {
		s.saved(s.do("POST", at+"/fields/"+f.GetId(), s.form(at+"/fields/"+f.GetId(), super).with(), super))
		if after := s.collection("things").Fields.String(); after != before {
			t.Fatalf("saving %s changed\n%s\nto\n%s", f.GetName(), before, after)
		}
	}
	for _, name := range []string{"id", "email", "password", "tokenKey", "verified"} { // PocketBase's own
		f := s.collection("users").Fields.GetByName(name)
		at := "/_/collections/users/fields/" + f.GetId()
		before := s.collection("users").Fields.String()
		s.saved(s.do("POST", at, s.form(at, super).with(), super))
		if after := s.collection("users").Fields.String(); after != before {
			t.Errorf("saving users.%s changed\n%s\nto\n%s", name, before, after)
		}
		s.check(want{at + "/delete", super, 404, nil, nil})
	}

	// one of each type is added
	tags := s.collection("tags").Id
	for typ, more := range map[string][]string{"text": {"option.max", "9"}, "editor": nil, "number": {"option.min", "-1.5"}, "bool": {"option.required", "on"}, "email": {"option.onlyDomains", "a.com\r\n b.com "},
		"url": nil, "date": {"option.min", "2026-01-02T03:04"}, "autodate": nil, "select": {"option.values", "a\r\nb\r\n", "option.maxSelect", "2"}, "file": {"option.thumbs", "10x10"},
		"relation": {"option.collectionId", tags}, "json": nil, "geoPoint": nil, "password": nil} {
		page := at + "/new-field?type=" + typ
		s.saved(s.do("POST", page, s.form(page, super).with(append([]string{"name", "new_" + typ}, more...)...), super))
	}
	c = s.collection("things")
	field := func(name string) core.Field { return s.collection("things").Fields.GetByName(name) }
	if f := field("new_email").(*core.EmailField); !slices.Equal(f.OnlyDomains, []string{"a.com", "b.com"}) {
		t.Errorf("domains: %q", f.OnlyDomains)
	}
	if f := field("new_number").(*core.NumberField); f.Min == nil || *f.Min != -1.5 || f.Max != nil {
		t.Errorf("number: %v %v", f.Min, f.Max)
	}
	if f := field("new_date").(*core.DateField); f.Min.String() != "2026-01-02 03:04:00.000Z" || !f.Max.IsZero() {
		t.Errorf("date: %v", f.Min)
	}
	if f := field("new_select").(*core.SelectField); !slices.Equal(f.Values, []string{"a", "b"}) || f.MaxSelect != 2 {
		t.Errorf("select: %v", f)
	}
	names := c.Fields.FieldNames()
	if i := slices.Index(names, "created"); i < slices.Index(names, "new_text") || names[len(names)-1] == "new_text" {
		t.Errorf("new fields go before the automatic dates: %v", names)
	}

	// refused: what was typed stays, by its input
	page := at + "/new-field?type=select"
	s.refused(s.do("POST", page, s.form(page, super).with("name", "bad name", "option.help", "typed <this>"), super), `id="option.values-error"`)
	got := s.refused(s.do("POST", page, s.form(page, super).with("name", "TITLE", "option.values", "a", "option.help", "typed <this>"), super), `id="name-error"`)
	if !strings.Contains(got, "typed &lt;this&gt;") {
		t.Error("what was typed is lost")
	}
	page = at + "/new-field?type=number"
	s.refused(s.do("POST", page, s.form(page, super).with("name", "n", "option.min", "x"), super), "This must be a number")

	// moved, and someone else's change of another field stays
	titleAt := at + "/fields/" + c.Fields.GetByName("title").GetId()
	f := s.form(titleAt, super)
	other := s.collection("things")
	other.Fields.GetByName("mail").(*core.EmailField).Required = true
	if err := s.app.Save(other); err != nil {
		t.Fatal(err)
	}
	s.saved(s.do("POST", titleAt, f.with("after", c.Fields.GetByName("price").GetId()), super))
	c = s.collection("things")
	if names := c.Fields.FieldNames(); slices.Index(names, "title") != slices.Index(names, "price")+1 || !c.Fields.GetByName("mail").(*core.EmailField).Required {
		t.Errorf("moved: %v", names)
	}
	// and of the same field asks first
	f = s.form(titleAt, super)
	other = s.collection("things")
	other.Fields.GetByName("title").(*core.TextField).Max = 77
	if err := s.app.Save(other); err != nil {
		t.Fatal(err)
	}
	s.refused(s.do("POST", titleAt, f.with("option.max", "5"), super), "Someone else changed this")
	if field("title").(*core.TextField).Max != 77 {
		t.Error("their change was replaced without asking")
	}
}

func TestSchemaRename(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	c := everyField(s)
	c.ListRule = types.Pointer(`title != "title" && @request.body.title:isset = false && tag.name != 'title' && @collection.things.title ?= title // title`)
	c.Indexes = types.JSONArray[string]{"CREATE UNIQUE INDEX `idx_title` ON `things` (`title`, price DESC) WHERE title != 'title'", "CREATE INDEX `idx_price` ON `things` (`price`)"}
	if err := s.app.Save(c); err != nil {
		t.Fatal(err)
	}
	tags := s.collection("tags")
	tags.ListRule = types.Pointer("things_via_tag.title != ''")
	if err := s.app.Save(tags); err != nil {
		t.Fatal(err)
	}
	r := s.add("things", map[string]any{"title": "kept", "price": 1})
	super := s.signedIn(devusers.SuperuserEmail)
	at := "/_/collections/things/fields/" + c.Fields.GetByName("title").GetId()
	res := s.do("POST", at, s.form(at, super).with("name", "headline"), super)
	s.saved(res)
	c = s.collection("things")
	if want := `=headline != "title" && @request.body.headline:isset = false && tag.name != 'title' && @collection.things.headline ?= headline // title`; rule(c.ListRule) != want {
		t.Errorf("the rule\n%s\nwant\n%s", rule(c.ListRule), want)
	}
	if idx := c.GetIndex("idx_title"); !strings.Contains(idx, "`headline`") || !strings.Contains(idx, "'title'") || strings.Contains(idx, "`title`,") {
		t.Errorf("the index: %s", idx)
	}
	if got := s.record("things", r.Id).GetString("headline"); got != "kept" {
		t.Errorf("the value: %q", got)
	}
	// told about the rule of another collection
	req := func(r *http.Request) {
		super(r)
		for _, c := range res.Cookies() {
			r.AddCookie(c)
		}
	}
	if page := body(t, s.do("GET", "/_/collections/things/schema", nil, req)); !strings.Contains(page, "still mention title, so check them: tags (List and search rule), things (List and search rule)") {
		t.Errorf("no warning in\n%s", page)
	}

	// deleting: refused while a rule uses it, and takes its index with it
	s.check(want{at + "/delete", super, 200, []string{"the 1 record", "idx_title"}, []string{"idx_price"}})
	s.refused(s.do("POST", at+"/delete", nil, super), "List and search rule: Invalid rule")
	c.ListRule = nil
	if err := s.app.Save(c); err != nil {
		t.Fatal(err)
	}
	s.saved(s.do("POST", at+"/delete", nil, super))
	if c := s.collection("things"); c.Fields.GetByName("headline") != nil || len(c.Indexes) != 1 {
		t.Errorf("deleted: %v %v", c.Fields.FieldNames(), c.Indexes)
	}

	// an account field that's signed in with, and mapped from a provider
	u := s.collection("users")
	u.Fields.Add(&core.TextField{Name: "handle"})
	u.AddIndex("idx_handle", true, "handle", "handle != ''")
	u.PasswordAuth.IdentityFields = []string{"email", "handle"}
	u.OAuth2.Providers = []core.OAuth2ProviderConfig{{Name: "github", ClientId: "id", ClientSecret: "keep me"}}
	u.OAuth2.MappedFields.Username = "handle"
	if err := s.app.Save(u); err != nil {
		t.Fatal(err)
	}
	at = "/_/collections/users/fields/" + u.Fields.GetByName("handle").GetId()
	s.saved(s.do("POST", at, s.form(at, super).with("name", "nick"), super))
	u = s.collection("users")
	if !slices.Equal(u.PasswordAuth.IdentityFields, []string{"email", "nick"}) || u.OAuth2.MappedFields.Username != "nick" || len(u.OAuth2.Providers) != 1 || u.OAuth2.Providers[0].ClientSecret != "keep me" {
		t.Errorf("sign-in options: %v %v %v", u.PasswordAuth, u.OAuth2.MappedFields, u.OAuth2.Providers)
	}
}

func TestSchemaIndexes(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	everyField(s)
	super := s.signedIn(devusers.SuperuserEmail)
	const at = "/_/collections/things"
	add := func(v url.Values) *http.Response { return s.do("POST", at+"/new-index", v, super) }
	s.refused(add(url.Values{}), "Tick the fields")
	s.saved(add(url.Values{"field": {"title", "price"}, "unique": {"on"}}))
	s.saved(add(url.Values{"sql": {"CREATE INDEX `idx_mine` ON `things` (`price` DESC)"}}))
	c := s.collection("things")
	if len(c.Indexes) != 2 || !strings.HasPrefix(c.Indexes[0], "CREATE UNIQUE INDEX `idx_") || !strings.Contains(c.Indexes[0], "`price`") {
		t.Fatalf("indexes: %v", c.Indexes)
	}
	s.refused(add(url.Values{"sql": {"nonsense"}}), "Invalid CREATE INDEX")
	s.check(want{at + "/schema", super, 200, []string{"idx_mine", "(price DESC)", "yes"}, nil}, want{at + "/indexes/nope", super, 404, nil, nil})
	mine := at + "/indexes/idx_mine"
	f := s.form(mine, super)
	s.saved(s.do("POST", mine, f.with("sql", "CREATE INDEX `idx_mine` ON `things` (`done`)"), super))
	s.refused(s.do("POST", mine, f.with("action", "delete"), super), "Someone else changed this")
	s.saved(s.do("POST", mine, s.form(mine, super).with("action", "delete"), super))
	if c := s.collection("things"); len(c.Indexes) != 1 {
		t.Errorf("indexes: %v", c.Indexes)
	}
}

func TestSchemaCollections(t *testing.T) {
	t.Parallel()
	s := newSite(t, nil)
	c := everyField(s)
	c.ViewRule = types.Pointer("@collection.things.title ?= title")
	c.AddIndex("idx_t", false, "title", "")
	if err := s.app.Save(c); err != nil {
		t.Fatal(err)
	}
	s.add("things", map[string]any{"title": "one"})
	super := s.signedIn(devusers.SuperuserEmail)
	const add = "/_/collections/new-collection"
	create := func(pairs ...string) *http.Response {
		return s.do("POST", add, s.form(add, super).with(pairs...), super)
	}
	s.check(want{add, s.signedIn(devusers.UserEmail), 404, nil, nil})
	s.saved(create("name", "posts"))
	s.saved(create("name", "members", "type", "auth"))
	s.saved(create("name", "titles", "type", "view", "query", "SELECT id, title FROM things"))
	if posts := s.collection("posts"); !slices.Equal(posts.Fields.FieldNames(), []string{"id", "created", "updated"}) || posts.ListRule != nil {
		t.Errorf("posts: %v, %s", posts.Fields.FieldNames(), rule(posts.ListRule))
	}
	if !s.collection("members").IsAuth() || !s.collection("titles").IsView() {
		t.Error("the types are wrong")
	}
	s.refused(create("name", "posts"), `id="name-error"`)
	s.refused(create("name", "broken", "type", "view", "query", "SELECT nope"), `id="query-error"`)

	// a view's query
	s.check(want{"/_/collections/titles/schema", super, 200, []string{"SELECT id, title FROM things"}, []string{"Add field", "Add index", "Delete all records"}},
		want{"/_/collections/titles/new-field?type=text", super, 404, nil, nil}, want{"/_/collections/titles/delete-all", super, 404, nil, nil},
		want{"/_/collections/titles/rules", super, 200, nil, []string{"Create</legend>"}})
	s.saved(s.do("POST", "/_/collections/titles/schema", s.form("/_/collections/titles/schema", super).with("query", "SELECT id, title, price FROM things"), super))
	if s.collection("titles").Fields.GetByName("price") == nil {
		t.Error("the query wasn't changed")
	}

	// duplicates
	for _, name := range []string{"things", "users", "titles"} {
		at := add + "?from=" + s.collection(name).Id
		s.saved(s.do("POST", at, s.form(at, super).with(), super))
		if got, want := s.collection(name+"_copy"), s.collection(name); !slices.Equal(got.Fields.FieldNames(), want.Fields.FieldNames()) || rule(got.ViewRule) != rule(want.ViewRule) || len(got.Indexes) != len(want.Indexes) {
			t.Errorf("the copy of %s: %v %v", name, got.Fields.FieldNames(), got.Indexes)
		}
	}

	// renamed
	at := "/_/collections/things/schema"
	f := s.form(at, super)
	s.saved(s.do("POST", at, f.with("name", "items"), super))
	if c := s.collection("items"); rule(c.ViewRule) != "=@collection.items.title ?= title" {
		t.Errorf("renamed: %s", rule(c.ViewRule))
	}
	if n, _ := s.app.CountRecords("items"); n != 1 {
		t.Errorf("%d records after renaming", n)
	}

	// deleting asks for the name
	all, whole := "/_/collections/items/delete-all", "/_/collections/items/delete-collection"
	s.check(want{all, super, 200, []string{"all 1 record"}, nil}, want{whole, super, 200, []string{"its 1 record"}, nil}, want{"/_/collections/_superusers/delete-collection", super, 404, nil, nil})
	s.refused(s.do("POST", all, url.Values{"name": {"item"}}, super), "Type items")
	s.refused(s.do("POST", whole, nil, super), "Type items")
	s.saved(s.do("POST", all, url.Values{"name": {"items"}}, super))
	if n, _ := s.app.CountRecords("items"); n != 0 {
		t.Errorf("%d records after deleting them all", n)
	}
	views := []string{"titles", "titles_copy"}
	for _, name := range views { // they read from it
		v := s.collection(name)
		v.ViewQuery = "SELECT id, title FROM items"
		if err := s.app.Save(v); err != nil {
			t.Fatal(err)
		}
	}
	s.refused(s.do("POST", whole, url.Values{"name": {"items"}}, super), "These views may read from it: titles, titles_copy")
	for _, name := range views {
		s.saved(s.do("POST", "/_/collections/"+name+"/delete-collection", url.Values{"name": {name}}, super))
	}
	s.saved(s.do("POST", whole, url.Values{"name": {"items"}}, super))
	if _, err := s.app.FindCollectionByNameOrId("items"); err == nil {
		t.Error("items is still there")
	}
	s.refused(s.do("POST", "/_/collections/tags/delete-collection", url.Values{"name": {"tags"}}, super), "things_copy") // a relation points to it
}
