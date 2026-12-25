package superdash_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

func rule(r *string) string {
	if r == nil {
		return "nil"
	}
	return "=" + *r
}

func TestRules(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	const at = "/_/collections/things/rules"
	post := func(v url.Values) *http.Response { return s.Do("POST", at, v, super) }
	check(s,
		want{at, super, 200, []string{`aria-current="page">Rules</a>`, `href="/_/collections/things/schema"`, `value="superusers" checked`}, []string{"Sign in</legend>"}},
		want{at, user, 404, nil, nil},
		want{"/_/collections/users/rules", super, 200, []string{"Sign in</legend>", "Manage</legend>"}, []string{`name="who.manageRule" value="anyone"`}},
		want{"/_/collections/_superusers/rules", super, 200, []string{"<fieldset disabled>"}, nil},
	)

	s.Saved(post(s.Form(at, super).With("who.listRule", "anyone", "who.viewRule", "some", "rule.viewRule", " title != '' ")))
	c := s.Collection("things")
	if rule(c.ListRule) != "=" || rule(c.ViewRule) != "=title != ''" || c.CreateRule != nil || c.UpdateRule != nil || c.DeleteRule != nil {
		t.Errorf("rules: %s %s %s", rule(c.ListRule), rule(c.ViewRule), rule(c.CreateRule))
	}
	// an empty rule would be open to anyone, so it isn't taken as one
	s.Refused(post(s.Form(at, super).With("who.deleteRule", "some", "rule.deleteRule", "  ")), "Write the rule")
	page := s.Refused(post(s.Form(at, super).With("who.deleteRule", "some", "rule.deleteRule", "nope = 1")), "Invalid rule")
	if !strings.Contains(page, "nope = 1") || s.Collection("things").DeleteRule != nil {
		t.Error("a rule that isn't valid was lost or saved")
	}
	s.Refused(post(url.Values{}), "Choose who can")

	// someone else changes one rule meanwhile
	f := s.Form(at, super)
	c = s.Collection("things")
	c.ListRule, c.UpdateRule = nil, types.Pointer("done = true")
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	page = s.Refused(post(f.With("who.listRule", "some", "rule.listRule", "price > 1")), "Someone else changed this")
	if s.Collection("things").ListRule != nil {
		t.Error("their rule was replaced without asking")
	}
	s.Saved(post(superdashtest.ReadForm(t, page).With()))
	if c := s.Collection("things"); rule(c.ListRule) != "=price > 1" || rule(c.UpdateRule) != "=done = true" {
		t.Errorf("after the clash: %s %s", rule(c.ListRule), rule(c.UpdateRule))
	}
	if res := s.Do("POST", at, f.With("who.listRule", "anyone"), user); res.StatusCode != 404 {
		t.Errorf("a user changed the rules: %d", res.StatusCode)
	}
}

func TestSchemaFields(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/collections/things"
	check(s, want{at + "/schema", super, 200, []string{">title</a>", "Plain text", "required", "to tags", "up to 3 of x, y, z", "No indexes"}, nil},
		want{at + "/schema", s.SignedIn(devusers.UserEmail), 404, nil, nil},
		want{at + "/new-field?type=nope", super, 404, nil, nil}, want{at + "/new-field?type=toString", super, 404, nil, nil}, want{at + "/fields/nope", super, 404, nil, nil})

	// saving any field as it is changes nothing
	before := s.Collection("things").Fields.String()
	for _, f := range c.Fields {
		s.Saved(s.Do("POST", at+"/fields/"+f.GetId(), s.Form(at+"/fields/"+f.GetId(), super).With(), super))
		if after := s.Collection("things").Fields.String(); after != before {
			t.Fatalf("saving %s changed\n%s\nto\n%s", f.GetName(), before, after)
		}
	}
	for _, name := range []string{"id", "email", "password", "tokenKey", "verified"} { // PocketBase's own
		f := s.Collection("users").Fields.GetByName(name)
		at := "/_/collections/users/fields/" + f.GetId()
		before := s.Collection("users").Fields.String()
		s.Saved(s.Do("POST", at, s.Form(at, super).With(), super))
		if after := s.Collection("users").Fields.String(); after != before {
			t.Errorf("saving users.%s changed\n%s\nto\n%s", name, before, after)
		}
		check(s, want{at + "/delete", super, 404, nil, nil})
	}

	// one of each type is added
	tags := s.Collection("tags").Id
	for typ, more := range map[string][]string{"text": {"option.max", "9"}, "editor": nil, "number": {"option.min", "-1.5"}, "bool": {"option.required", "on"}, "email": {"option.onlyDomains", "a.com\r\n b.com "},
		"url": nil, "date": {"option.min", "2026-01-02T03:04"}, "autodate": nil, "select": {"option.values", "a\r\nb\r\n", "option.maxSelect", "2"}, "file": {"option.thumbs", "10x10"},
		"relation": {"option.collectionId", tags}, "json": nil, "geoPoint": nil, "password": nil} {
		page := at + "/new-field?type=" + typ
		s.Saved(s.Do("POST", page, s.Form(page, super).With(append([]string{"name", "new_" + typ}, more...)...), super))
	}
	c = s.Collection("things")
	field := func(name string) core.Field { return s.Collection("things").Fields.GetByName(name) }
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
	s.Refused(s.Do("POST", page, s.Form(page, super).With("name", "bad name", "option.help", "typed <this>"), super), `id="option.values-error"`)
	got := s.Refused(s.Do("POST", page, s.Form(page, super).With("name", "TITLE", "option.values", "a", "option.help", "typed <this>"), super), `id="name-error"`)
	if !strings.Contains(got, "typed &lt;this&gt;") {
		t.Error("what was typed is lost")
	}
	page = at + "/new-field?type=number"
	s.Refused(s.Do("POST", page, s.Form(page, super).With("name", "n", "option.min", "x"), super), "This must be a number")

	// moved, and someone else's change of another field stays
	titleAt := at + "/fields/" + c.Fields.GetByName("title").GetId()
	f := s.Form(titleAt, super)
	other := s.Collection("things")
	other.Fields.GetByName("mail").(*core.EmailField).Required = true
	if err := s.App.Save(other); err != nil {
		t.Fatal(err)
	}
	s.Saved(s.Do("POST", titleAt, f.With("after", c.Fields.GetByName("price").GetId()), super))
	c = s.Collection("things")
	if names := c.Fields.FieldNames(); slices.Index(names, "title") != slices.Index(names, "price")+1 || !c.Fields.GetByName("mail").(*core.EmailField).Required {
		t.Errorf("moved: %v", names)
	}
	// and of the same field asks first
	f = s.Form(titleAt, super)
	other = s.Collection("things")
	other.Fields.GetByName("title").(*core.TextField).Max = 77
	if err := s.App.Save(other); err != nil {
		t.Fatal(err)
	}
	s.Refused(s.Do("POST", titleAt, f.With("option.max", "5"), super), "Someone else changed this")
	if field("title").(*core.TextField).Max != 77 {
		t.Error("their change was replaced without asking")
	}
}

func TestSchemaRename(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	c.ListRule = types.Pointer(`title != "title" && @request.body.title:isset = false && tag.name != 'title' && @collection.things.title ?= title // title`)
	c.Indexes = types.JSONArray[string]{"CREATE UNIQUE INDEX `idx_title` ON `things` (`title`, price DESC) WHERE title != 'title'", "CREATE INDEX `idx_price` ON `things` (`price`)"}
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	tags := s.Collection("tags")
	tags.ListRule = types.Pointer("things_via_tag.title != ''")
	if err := s.App.Save(tags); err != nil {
		t.Fatal(err)
	}
	r := s.Add("things", map[string]any{"title": "kept", "price": 1})
	super := s.SignedIn(devusers.SuperuserEmail)
	at := "/_/collections/things/fields/" + c.Fields.GetByName("title").GetId()
	res := s.Do("POST", at, s.Form(at, super).With("name", "headline"), super)
	s.Saved(res)
	c = s.Collection("things")
	if want := `=headline != "title" && @request.body.headline:isset = false && tag.name != 'title' && @collection.things.headline ?= headline // title`; rule(c.ListRule) != want {
		t.Errorf("the rule\n%s\nwant\n%s", rule(c.ListRule), want)
	}
	if idx := c.GetIndex("idx_title"); !strings.Contains(idx, "`headline`") || !strings.Contains(idx, "'title'") || strings.Contains(idx, "`title`,") {
		t.Errorf("the index: %s", idx)
	}
	if got := s.Record("things", r.Id).GetString("headline"); got != "kept" {
		t.Errorf("the value: %q", got)
	}
	// told about the rule of another collection
	req := func(r *http.Request) {
		super(r)
		for _, c := range res.Cookies() {
			r.AddCookie(c)
		}
	}
	if page := s.Body(s.Do("GET", "/_/collections/things/schema", nil, req)); !strings.Contains(page, "still mention title, so check them: tags (List and search rule), things (List and search rule)") {
		t.Errorf("no warning in\n%s", page)
	}

	// deleting: refused while a rule uses it, and takes its index with it
	check(s, want{at + "/delete", super, 200, []string{"the 1 record", "idx_title"}, []string{"idx_price"}})
	s.Refused(s.Do("POST", at+"/delete", nil, super), "List and search rule: Invalid rule")
	c.ListRule = nil
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	s.Saved(s.Do("POST", at+"/delete", nil, super))
	if c := s.Collection("things"); c.Fields.GetByName("headline") != nil || len(c.Indexes) != 1 {
		t.Errorf("deleted: %v %v", c.Fields.FieldNames(), c.Indexes)
	}

	// an account field that's signed in with, and mapped from a provider
	u := s.Collection("users")
	u.Fields.Add(&core.TextField{Name: "handle"})
	u.AddIndex("idx_handle", true, "handle", "handle != ''")
	u.PasswordAuth.IdentityFields = []string{"email", "handle"}
	u.OAuth2.Providers = []core.OAuth2ProviderConfig{{Name: "github", ClientId: "id", ClientSecret: "keep me"}}
	u.OAuth2.MappedFields.Username = "handle"
	if err := s.App.Save(u); err != nil {
		t.Fatal(err)
	}
	at = "/_/collections/users/fields/" + u.Fields.GetByName("handle").GetId()
	s.Saved(s.Do("POST", at, s.Form(at, super).With("name", "nick"), super))
	u = s.Collection("users")
	if !slices.Equal(u.PasswordAuth.IdentityFields, []string{"email", "nick"}) || u.OAuth2.MappedFields.Username != "nick" || len(u.OAuth2.Providers) != 1 || u.OAuth2.Providers[0].ClientSecret != "keep me" {
		t.Errorf("sign-in options: %v %v %v", u.PasswordAuth, u.OAuth2.MappedFields, u.OAuth2.Providers)
	}
}

func TestSchemaIndexes(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/collections/things"
	add := func(v url.Values) *http.Response { return s.Do("POST", at+"/new-index", v, super) }
	s.Refused(add(url.Values{}), "Tick the fields")
	s.Saved(add(url.Values{"field": {"title", "price"}, "unique": {"on"}}))
	s.Saved(add(url.Values{"sql": {"CREATE INDEX `idx_mine` ON `things` (`price` DESC)"}}))
	c := s.Collection("things")
	if len(c.Indexes) != 2 || !strings.HasPrefix(c.Indexes[0], "CREATE UNIQUE INDEX `idx_") || !strings.Contains(c.Indexes[0], "`price`") {
		t.Fatalf("indexes: %v", c.Indexes)
	}
	s.Refused(add(url.Values{"sql": {"nonsense"}}), "Invalid CREATE INDEX")
	check(s, want{at + "/schema", super, 200, []string{"idx_mine", "(price DESC)", "yes"}, nil}, want{at + "/indexes/nope", super, 404, nil, nil})
	mine := at + "/indexes/idx_mine"
	f := s.Form(mine, super)
	s.Saved(s.Do("POST", mine, f.With("sql", "CREATE INDEX `idx_mine` ON `things` (`done`)"), super))
	s.Refused(s.Do("POST", mine, f.With("action", "delete"), super), "Someone else changed this")
	s.Saved(s.Do("POST", mine, s.Form(mine, super).With("action", "delete"), super))
	if c := s.Collection("things"); len(c.Indexes) != 1 {
		t.Errorf("indexes: %v", c.Indexes)
	}
}

func TestSchemaCollections(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	c.ViewRule = types.Pointer("@collection.things.title ?= title")
	c.AddIndex("idx_t", false, "title", "")
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	s.Add("things", map[string]any{"title": "one"})
	super := s.SignedIn(devusers.SuperuserEmail)
	const add = "/_/collections/new-collection"
	create := func(pairs ...string) *http.Response {
		return s.Do("POST", add, s.Form(add, super).With(pairs...), super)
	}
	check(s, want{add, s.SignedIn(devusers.UserEmail), 404, nil, nil})
	s.Saved(create("name", "posts"))
	s.Saved(create("name", "members", "type", "auth"))
	s.Saved(create("name", "titles", "type", "view", "query", "SELECT id, title FROM things"))
	if posts := s.Collection("posts"); !slices.Equal(posts.Fields.FieldNames(), []string{"id", "created", "updated"}) || posts.ListRule != nil {
		t.Errorf("posts: %v, %s", posts.Fields.FieldNames(), rule(posts.ListRule))
	}
	if !s.Collection("members").IsAuth() || !s.Collection("titles").IsView() {
		t.Error("the types are wrong")
	}
	s.Refused(create("name", "posts"), `id="name-error"`)
	s.Refused(create("name", "broken", "type", "view", "query", "SELECT nope"), `id="query-error"`)

	// a view's query
	check(s, want{"/_/collections/titles/schema", super, 200, []string{"SELECT id, title FROM things"}, []string{"Add field", "Add index", "Delete all records"}},
		want{"/_/collections/titles/new-field?type=text", super, 404, nil, nil}, want{"/_/collections/titles/delete-all", super, 404, nil, nil},
		want{"/_/collections/titles/rules", super, 200, nil, []string{"Create</legend>"}})
	s.Saved(s.Do("POST", "/_/collections/titles/schema", s.Form("/_/collections/titles/schema", super).With("query", "SELECT id, title, price FROM things"), super))
	if s.Collection("titles").Fields.GetByName("price") == nil {
		t.Error("the query wasn't changed")
	}

	// duplicates
	for _, name := range []string{"things", "users", "titles"} {
		at := add + "?from=" + s.Collection(name).Id
		s.Saved(s.Do("POST", at, s.Form(at, super).With(), super))
		if got, want := s.Collection(name+"_copy"), s.Collection(name); !slices.Equal(got.Fields.FieldNames(), want.Fields.FieldNames()) || rule(got.ViewRule) != rule(want.ViewRule) || len(got.Indexes) != len(want.Indexes) {
			t.Errorf("the copy of %s: %v %v", name, got.Fields.FieldNames(), got.Indexes)
		}
	}

	// renamed
	at := "/_/collections/things/schema"
	f := s.Form(at, super)
	s.Saved(s.Do("POST", at, f.With("name", "items"), super))
	if c := s.Collection("items"); rule(c.ViewRule) != "=@collection.items.title ?= title" {
		t.Errorf("renamed: %s", rule(c.ViewRule))
	}
	if n, _ := s.App.CountRecords("items"); n != 1 {
		t.Errorf("%d records after renaming", n)
	}

	// deleting asks for the name
	all, whole := "/_/collections/items/delete-all", "/_/collections/items/delete-collection"
	check(s, want{all, super, 200, []string{"all 1 record"}, nil}, want{whole, super, 200, []string{"its 1 record"}, nil}, want{"/_/collections/_superusers/delete-collection", super, 404, nil, nil})
	s.Refused(s.Do("POST", all, url.Values{"name": {"item"}}, super), "Type items")
	s.Refused(s.Do("POST", whole, nil, super), "Type items")
	s.Saved(s.Do("POST", all, url.Values{"name": {"items"}}, super))
	if n, _ := s.App.CountRecords("items"); n != 0 {
		t.Errorf("%d records after deleting them all", n)
	}
	views := []string{"titles", "titles_copy"}
	for _, name := range views { // they read from it
		v := s.Collection(name)
		v.ViewQuery = "SELECT id, title FROM items"
		if err := s.App.Save(v); err != nil {
			t.Fatal(err)
		}
	}
	s.Refused(s.Do("POST", whole, url.Values{"name": {"items"}}, super), "These views may read from it: titles, titles_copy")
	for _, name := range views {
		s.Saved(s.Do("POST", "/_/collections/"+name+"/delete-collection", url.Values{"name": {name}}, super))
	}
	s.Saved(s.Do("POST", whole, url.Values{"name": {"items"}}, super))
	if _, err := s.App.FindCollectionByNameOrId("items"); err == nil {
		t.Error("items is still there")
	}
	s.Refused(s.Do("POST", "/_/collections/tags/delete-collection", url.Values{"name": {"tags"}}, super), "things_copy") // a relation points to it
}

// "Hide collection controls" takes away what changes the collections, and a record has to be unlocked first.
func TestHideControls(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	things := everyField(s)
	at := "/_/collections/things/records/" + s.Add(things.Name, map[string]any{"title": "One"}).Id
	controls := []string{"New collection", "/collections/things/schema", "/_/schema/import", "/_/schema/export", "Unlock"}
	page := func(path string) string { return s.Body(s.Do("GET", path, nil, super)) }
	all := page("/_/collections/") + page("/_/collections/things") + page(at) + page("/_/schema/diagram")
	s.App.Settings().Meta.HideControls = true
	hidden := page("/_/collections/") + page("/_/collections/things") + page(at) + page("/_/schema/diagram")
	for _, c := range controls {
		if strings.Contains(all, c) != (c != "Unlock") || strings.Contains(hidden, c) != (c == "Unlock") {
			t.Errorf("%q: shown %v, and %v with the controls hidden", c, strings.Contains(all, c), strings.Contains(hidden, c))
		}
	}
	s.Page(at, super, 200, []string{"<fieldset disabled>"}, []string{">Save<"})
	s.Page(at+"?unlock=1", super, 200, []string{">Save<"}, []string{"<fieldset disabled>", "Unlock"})
}
