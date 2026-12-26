package superdash_test

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/dbutils"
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
		want{at, super, 200, []string{`aria-current="page">Rules</a>`, `href="/_/collections/things/schema"`, `value="superusers" checked`}, []string{"<strong>Sign in</strong>"}},
		want{at, user, 404, nil, nil},
		want{"/_/collections/users/rules", super, 200, []string{"<strong>Sign in</strong>", "<strong>Manage</strong>"}, []string{`name="who.manageRule" value="anyone"`}},
		want{"/_/collections/_superusers/rules", super, 200, []string{"<fieldset disabled>"}, []string{">Save<"}},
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

// asked fails the test unless the page came back asking first, with has in it. The result is the page.
func asked(s *superdashtest.Site, res *http.Response, has ...string) string {
	s.T.Helper()
	page := s.Body(res)
	for _, w := range append(has, `role="alert"`, "Nothing is saved yet", `name="confirm"`) {
		if res.StatusCode != http.StatusOK || !strings.Contains(page, w) {
			s.T.Fatalf("status %d, want 200 with %q in\n%s", res.StatusCode, w, page)
		}
	}
	return page
}

// confirmed is the form of a page that asks, sent with the button that confirms it.
func confirmed(s *superdashtest.Site, page string) *superdashtest.Form {
	s.T.Helper()
	m := regexp.MustCompile(`name="confirm" value="([^"]+)"`).FindStringSubmatch(page)
	if m == nil {
		s.T.Fatalf("no button to confirm with in\n%s", page)
	}
	return superdashtest.ReadForm(s.T, page).Set("confirm", m[1])
}

func indexNames(c *core.Collection) (names []string) {
	for _, sql := range c.Indexes {
		names = append(names, dbutils.ParseIndex(sql).IndexName)
	}
	return names
}

// On https the changed rules are shown before they're saved, the way PocketBase's own dashboard does it.
func TestRulesAsk(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/collections/things/rules"
	proxied := func(proto string) func(*http.Request) {
		return func(r *http.Request) { super(r); r.Header.Set("X-Forwarded-Proto", proto) }
	}
	for name, to := range map[string]struct {
		path string
		as   func(*http.Request)
	}{"TLS": {"https://example.com" + at, super}, "a proxy with TLS": {at, proxied("https")}} {
		c := s.Collection("things")
		c.ListRule, c.ViewRule = nil, types.Pointer("done = true")
		if err := s.App.Save(c); err != nil {
			t.Fatal(err)
		}
		post := func(v url.Values) *http.Response { return s.Do("POST", to.path, v, to.as) }
		s.Saved(post(s.Form(at, super).With())) // nothing changed
		page := asked(s, post(s.Form(at, super).With("who.listRule", "anyone", "rule.viewRule", "title != '<b>'")),
			"<strong>List and search</strong><br>Old: Superusers only<br>New: Anyone, signed in or not",
			"<strong>View</strong><br>Old: <code>done = true</code><br>New: <code>title != &#39;&lt;b&gt;&#39;</code>")
		if strings.Contains(page, "<strong>Create</strong><br>") {
			t.Errorf("%s: shows a rule that stays", name)
		}
		// something else than what was asked about asks again
		asked(s, post(confirmed(s, page).With("who.deleteRule", "anyone")), "<strong>Delete</strong>")
		if c := s.Collection("things"); c.ListRule != nil || rule(c.ViewRule) != "=done = true" || c.DeleteRule != nil {
			t.Fatalf("%s: saved before it was confirmed", name)
		}
		// and so does someone else's change meanwhile
		c.ViewRule = types.Pointer("done = false")
		if err := s.App.Save(c); err != nil {
			t.Fatal(err)
		}
		page = s.Refused(post(confirmed(s, page).With()), "Someone else changed this")
		page = asked(s, post(superdashtest.ReadForm(t, page).With()), "Old: <code>done = false</code>")
		s.Saved(post(confirmed(s, page).With()))
		if c := s.Collection("things"); rule(c.ListRule) != "=" || rule(c.ViewRule) != "=title != '<b>'" {
			t.Errorf("%s: rules: %s %s", name, rule(c.ListRule), rule(c.ViewRule))
		}
	}
	s.Saved(s.Do("POST", at, s.Form(at, super).With("who.listRule", "superusers"), proxied("http")))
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
	page := asked(s, s.Do("POST", at, s.Form(at, super).With("name", "headline", "option.max", "55"), super),
		"field <strong>title</strong> to <strong>headline</strong>", "<li>tags (List and search rule)</li><li>things (List and search rule)</li>")
	if f := s.Collection("things").Fields.GetByName("title").(*core.TextField); f.Max != 0 {
		t.Error("something was saved before it was confirmed")
	}
	// another name than the one asked about asks again, and someone else's change is still noticed
	asked(s, s.Do("POST", at, confirmed(s, page).With("name", "heading"), super), "<strong>heading</strong>")
	other := s.Collection("things")
	other.Fields.GetByName("title").(*core.TextField).Min = 1
	if err := s.App.Save(other); err != nil {
		t.Fatal(err)
	}
	page = s.Refused(s.Do("POST", at, confirmed(s, page).With(), super), "Someone else changed this")
	page = asked(s, s.Do("POST", at, superdashtest.ReadForm(t, page).With(), super), "<strong>headline</strong>")
	res := s.Do("POST", at, confirmed(s, page).With(), super)
	s.Saved(res)
	if f := s.Collection("things").Fields.GetByName("headline").(*core.TextField); f.Max != 55 {
		t.Error("what was typed with the new name is lost")
	}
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
	s.Page("/_/collections/things/schema", superdashtest.After(super, res), 200, []string{"Saved."}, []string{"still mention"}) // said before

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
	s.Saved(s.Do("POST", at, confirmed(s, asked(s, s.Do("POST", at, s.Form(at, super).With("name", "nick"), super))).With(), super))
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
	check(s, want{at + "/schema", super, 200, []string{"idx_mine", "(price DESC)", ">Unique</span>"}, nil}, want{at + "/indexes/nope", super, 404, nil, nil})
	mine := at + "/indexes/idx_mine"
	f := s.Form(mine, super)
	s.Saved(s.Do("POST", mine, f.With("sql", "CREATE INDEX `idx_mine` ON `things` (`done`)"), super))
	s.Refused(s.Do("POST", mine, f.With(), super), "Someone else changed this")

	// deleting asks, about the index as it is now
	del := mine + "/delete"
	check(s, want{mine, super, 200, []string{`href="` + del + `"`}, nil}, want{del, super, 200, []string{"(`done`)"}, []string{"unique"}},
		want{del, s.SignedIn(devusers.UserEmail), 404, nil, nil}, want{at + "/indexes/nope/delete", super, 404, nil, nil},
		want{at + "/indexes/" + indexNames(c)[0] + "/delete", super, 200, []string{"unique index"}, nil})
	s.Do("POST", mine, s.Form(mine, super).With("action", "delete"), super)
	f = s.Form(del, super)
	c = s.Collection("things")
	c.AddIndex("idx_mine", false, "price", "")
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	s.Refused(s.Do("POST", del, f.With(), super), "Someone else changed this index")
	s.Refused(s.Do("POST", del, nil, super), "Someone else changed this index")
	if c := s.Collection("things"); len(c.Indexes) != 2 {
		t.Errorf("deleted without asking: %v", c.Indexes)
	}
	s.Saved(s.Do("POST", del, s.Form(del, super).With(), super))
	if c := s.Collection("things"); len(c.Indexes) != 1 || c.GetIndex("idx_mine") != "" {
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
		want{"/_/collections/titles/rules", super, 200, []string{"<strong>View</strong>"}, []string{"<strong>Create</strong>"}})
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
	check(s, want{"/_/collections/things/schema", super, 200, []string{`href="/_/collections/things/rename"`, `href="/_/collections/things/delete-collection"`}, nil},
		want{"/_/collections/_superusers/schema", super, 200, []string{"delete-all"}, []string{"_superusers/rename", "delete-collection"}}, want{"/_/collections/_superusers/rename", super, 404, nil, nil},
		want{"/_/collections/things/rename", s.SignedIn(devusers.UserEmail), 404, nil, nil})
	at := "/_/collections/things/rename"
	s.Saved(s.Do("POST", at, s.Form(at, super).With(), super)) // the same name
	f := s.Form(at, super)
	s.Refused(s.Do("POST", at, f.With("name", "bad name"), super), `id="name-error"`)
	s.Refused(s.Do("POST", at, f.With("name", "items", "was", "other"), super), "Someone else changed this")
	page := asked(s, s.Do("POST", at, s.Form(at, super).With("name", "items"), super), "collection <strong>things</strong> to <strong>items</strong>", "<li>titles (query)</li>")
	if strings.Contains(page, "things (View rule)") {
		t.Error("it asks to check a rule that is changed with the name")
	}
	if n, _ := s.App.CountRecords("things"); n != 1 {
		t.Error("renamed before it was confirmed")
	}
	asked(s, s.Do("POST", at, confirmed(s, page).With("name", "stuff"), super), "<strong>stuff</strong>")
	s.Saved(s.Do("POST", at, confirmed(s, page).With(), super))
	if q := s.Collection("titles").ViewQuery; !strings.Contains(q, "things") {
		t.Errorf("the query it said to check has the new name: %s", q)
	}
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
	controls := []string{"New collection", "/collections/things/schema", "/_/schema/export", "Unlock"} // importing is reached from the export page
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
