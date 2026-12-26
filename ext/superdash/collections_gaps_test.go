package superdash_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestRecordListColumns(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	s.Add("things", map[string]any{"title": "One", "code": "secret-code"})
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	const at = "/_/collections/things"
	s.Page(at, super, 200, []string{">code</a>", "secret-code", `value="code" checked`, `href="/_/api-preview/things/list"`}, []string{" hidden</small>"})

	var keep []string
	for _, f := range c.Fields {
		if f.GetName() != "code" && f.GetName() != "price" {
			keep = append(keep, f.GetName())
		}
	}
	res := s.Do("POST", at+"?sort=title", url.Values{"column": keep}, super)
	if res.StatusCode != 303 || res.Header.Get("Location") != at+"?sort=title" || len(res.Cookies()) != 1 || res.Cookies()[0].Path != at {
		t.Fatalf("%d to %s, %v", res.StatusCode, res.Header.Get("Location"), res.Cookies())
	}
	chosen := superdashtest.After(super, res)
	s.Page(at, chosen, 200, []string{">title</a>", "2 hidden</small>", `value="code">`}, []string{">code</a>", "secret-code", ">price</a>"})
	s.Page(at+"?q=secret-code", chosen, 200, []string{">1 record<"}, nil) // still searched

	// none left but the one that opens the record, then all again
	res = s.Do("POST", at, url.Values{}, super)
	s.Page(at, superdashtest.After(super, res), 200, []string{">title</a>"}, []string{">id</a>", ">created</a>"})
	res = s.Do("POST", at, url.Values{"column": append(keep, "code", "price")}, super)
	if len(res.Cookies()) != 1 || res.Cookies()[0].MaxAge >= 0 {
		t.Errorf("the choice isn't forgotten: %v", res.Cookies())
	}
	if res := s.Do("POST", at, url.Values{}, user); res.StatusCode != 404 {
		t.Errorf("a user: %d", res.StatusCode)
	}
}

func TestDownloadRecords(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	one, two := s.Add("things", map[string]any{"title": "One", "pin": "1234"}), s.Add("things", map[string]any{"title": "Two"})
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/collections/things/download"
	res := s.Do("GET", at+"?id="+two.Id+"&id="+one.Id+"&id=nope", nil, super)
	var list []map[string]any
	if err := json.Unmarshal([]byte(s.Body(res)), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0]["title"] != "Two" || list[1]["title"] != "One" || strings.Contains(fmt.Sprint(list), "$2a$") || res.Header.Get("Content-Disposition") != `attachment; filename="2_things_records.json"` {
		t.Errorf("%v %v", res.Header, list)
	}
	res = s.Do("GET", at+"?id="+one.Id, nil, super)
	if page := s.Body(res); !strings.HasPrefix(page, "{") || !strings.Contains(res.Header.Get("Content-Disposition"), "things_"+one.Id+".json") {
		t.Errorf("%v %s", res.Header, page)
	}
	check(s, want{at, super, 400, nil, nil}, want{at + "?id=nope", super, 404, nil, nil}, want{at + "?id=" + one.Id, s.SignedIn(devusers.UserEmail), 404, nil, nil})
}

func TestFilterWords(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/collections/filter-words"
	var all []struct {
		ID, Name     string
		Auth, System bool
		Fields       []struct {
			Name, Type, To string
			Many           bool
		}
	}
	if err := json.Unmarshal([]byte(s.Body(s.Do("GET", at, nil, super))), &all); err != nil {
		t.Fatal(err)
	}
	tags := s.Collection("tags").Id
	var found []string
	for _, c := range all {
		for _, f := range c.Fields {
			if f.Type == "password" || f.Name == "tokenKey" {
				t.Errorf("%s.%s is suggested", c.Name, f.Name)
			}
			if c.Name == "things" && f.To == tags {
				found = append(found, fmt.Sprint(f.Name, f.Many))
			}
		}
		if (c.Name == "users") != (c.Auth && !c.System) && c.Name != "clients" && c.Name != "nologin" {
			t.Errorf("%s: auth %v, system %v", c.Name, c.Auth, c.System)
		}
	}
	if !slices.Equal(found, []string{"tagfalse", "tagstrue"}) {
		t.Errorf("relations: %v", found)
	}
	s.Add("things", map[string]any{"title": "One"})
	check(s, want{at, s.SignedIn(devusers.UserEmail), 404, nil, nil},
		want{"/_/collections/things", super, 200, []string{`data-words="filter"`, "/collections/words."}, nil},
		want{"/_/collections/things/rules", super, 200, []string{`data-words="rule"`, "/collections/words."}, nil},
		want{"/_/collections/users/sign-in", super, 200, []string{`data-words="rule"`, "/collections/words."}, nil})
}

func TestRecordFormExtras(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	c.Fields.GetByName("html").(*core.EditorField).ConvertURLs = true
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	const add = "/_/collections/things/new"
	odd := `<section data-x="1"><custom-tag>&nbsp;é</custom-tag><script>1 < 2</script></section><tr>`
	f := s.Form(add, super).Set("field.title", "One").Set("field.html", odd).Set("field.at.lon", "-119.8").Set("field.at.lat", "39.5").
		Attach("field.docs", "a.txt", []byte("a")).Attach("field.docs", "b.txt", []byte("b")).Attach("field.docs", "c.txt", []byte("c"))
	id := added(s, "things", s.Send(add, super, f))
	at := "/_/collections/things/records/" + id
	page := s.Page(at, super, 200, []string{`data-html="own"`, `data-css="/_/collections/editor.`, "data-json", `data-draft="` + c.Id + "/" + id + `"`,
		"openstreetmap.org/?mlat=39.5&amp;mlon=-119.8", `data-copy="` + id + `"`, `/_/collections/things/download?id=` + id, `data-sort="file"`}, []string{"<custom-tag>"})
	s.Page(add, super, 200, []string{`data-draft="` + c.Id + `/"`}, nil)
	s.Page(at+"/duplicate", super, 200, []string{"Files aren't copied"}, []string{"data-draft"})

	// rich text the editor doesn't know stays as it is
	s.Saved(s.Send(at, super, superdashtest.ReadForm(t, page).Set("field.title", "Two")))
	if got := s.Record("things", id).GetString("html"); got != odd {
		t.Errorf("the HTML became %s", got)
	}

	// files in another order, with one that's added meanwhile and one more
	names := s.Record("things", id).GetStringSlice("docs")
	f = s.Form(at, super)
	s.Saved(s.Send(at, super, s.Form(at, super).Attach("field.docs", "theirs.txt", []byte("t"))))
	f.Values["field.docs.keep"] = []string{names[2], names[0]}
	s.Saved(s.Send(at, super, f.Attach("field.docs", "mine.txt", []byte("m"))))
	now := s.Record("things", id).GetStringSlice("docs")
	if len(now) != 4 || now[0] != names[2] || now[1] != names[0] || !strings.HasPrefix(now[2], "theirs_") || !strings.HasPrefix(now[3], "mine_") {
		t.Errorf("files: %v, were %v", now, names)
	}
	f = s.Form(at, super)
	slices.Reverse(f.Values["field.docs.keep"])
	s.Saved(s.Send(at, super, f)) // only the order
	slices.Reverse(now)
	if got := s.Record("things", id).GetStringSlice("docs"); !slices.Equal(got, now) {
		t.Errorf("files: %v, want %v", got, now)
	}

	s.Page("/_/collections/users/new", super, 200, []string{"data-make-password"}, nil)
	s.Page(add, super, 200, nil, []string{"data-make-password"})

	// a view shows it all, and nothing of it is part of the page
	view := core.NewViewCollection("looks")
	view.ViewQuery = "SELECT id, html, at FROM things"
	if err := s.App.Save(view); err != nil {
		t.Fatal(err)
	}
	s.Page("/_/collections/looks/records/"+id, super, 200, []string{`readonly`, "&lt;custom-tag&gt;", ">39.5, -119.8</a>"}, []string{"<custom-tag>"})
}

func TestPickImage(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	c.Fields.GetByName("photo").(*core.FileField).Thumbs = []string{"20x30"}
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	const add, at = "/_/collections/things/new", "/_/collections/pick-image"
	for _, title := range []string{"One", "Two"} {
		s.Saved(s.Send(add, super, s.Form(add, super).Set("field.title", title).Attach("field.photo", title+"<i>.png", picture(t)).Attach("field.docs", "hidden.png", picture(t))))
	}
	s.Add("things", map[string]any{"title": "None"})
	page := s.Page(at+"?from="+c.Id, super, 200, []string{">things</option>", "?thumb=100x100", "?thumb=20x30"}, []string{"<html", "hidden_", "<i>", "token="})
	if n := strings.Count(page, "<li>"); n != 2 {
		t.Errorf("%d pictures", n)
	}
	m := regexp.MustCompile(`data-image="([^"]+)"`).FindStringSubmatch(page)
	if m == nil || s.Do("GET", m[1], nil, nil).StatusCode != 200 {
		t.Errorf("the picture doesn't open: %v", m)
	}
	if n := strings.Count(s.Page(at+"?q=Two&from="+c.Id, super, 200, nil, nil), "<li>"); n != 1 {
		t.Errorf("%d pictures found", n)
	}
	check(s, want{at + "?q=" + url.QueryEscape("nope = 1") + "&from=" + c.Id, super, 200, []string{`role="alert"`}, []string{"<li>"}}, want{at, s.SignedIn(devusers.UserEmail), 404, nil, nil})
}

func TestFieldOrder(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/collections/things/schema"
	s.Page(at, super, 200, []string{`data-sort="field"`, `form="order" name="field"`, "/_/collections/things/json"}, nil)
	fields := s.Collection("things").Fields
	id := func(name string) string { return fields.GetByName(name).GetId() }
	s.Saved(s.Do("POST", at, url.Values{"action": {"order"}, "field": {id("price"), id("id"), id("title")}}, super))
	names := s.Collection("things").Fields.FieldNames()
	if len(names) != len(fields) || !slices.Equal(names[:4], []string{"price", "id", "title", "code"}) {
		t.Errorf("the order: %v", names)
	}
	// what the collection keeps secret isn't in its JSON
	u := s.Collection("users")
	u.OAuth2.Providers = []core.OAuth2ProviderConfig{{Name: "github", ClientId: "id", ClientSecret: "keep me"}}
	if err := s.App.Save(u); err != nil {
		t.Fatal(err)
	}
	s.Page("/_/collections/users/json", super, 200, []string{"github"}, []string{"keep me", u.AuthToken.Secret})

	s.App.Settings().Meta.HideControls = true
	s.Page(at, super, 200, nil, []string{"data-sort", "Save the order"})
	s.Page("/_/collections/things/fields/"+id("price"), super, 200, nil, []string{">Duplicate<"})
}

func TestDuplicateField(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	super := s.SignedIn(devusers.SuperuserEmail)
	from := func(name string) string {
		return "/_/collections/things/fields/" + c.Fields.GetByName(name).GetId() + "/duplicate"
	}
	s.Page("/_/collections/things/fields/"+c.Fields.GetByName("some").GetId(), super, 200, []string{`href="` + from("some") + `"`, "Duplicate"}, nil)
	s.Saved(s.Do("POST", from("some"), s.Form(from("some"), super).With(), super))
	c = s.Collection("things")
	got, was := c.Fields.GetByName("some_copy").(*core.SelectField), c.Fields.GetByName("some").(*core.SelectField)
	names := c.Fields.FieldNames()
	if got.Id == was.Id || !slices.Equal(got.Values, was.Values) || got.MaxSelect != 3 || slices.Index(names, "some_copy") != slices.Index(names, "some")+1 {
		t.Errorf("%v in %v", got, names)
	}
	check(s, want{from("id"), super, 404, nil, nil}, want{"/_/collections/things/fields/nope/duplicate", super, 404, nil, nil})
	s.Page("/_/collections/things/new-field?type=file", super, 200, []string{`data-add-to="option.mimeTypes"`, "application/pdf"}, nil)
}

// Going from several values to one loses all but the last, so it says how many records that is and asks.
func TestSeveralToOne(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	a, b := s.Add("things", map[string]any{"title": "a", "some": []string{"x", "y"}}), s.Add("things", map[string]any{"title": "b", "some": []string{"z"}})
	super := s.SignedIn(devusers.SuperuserEmail)
	at := "/_/collections/things/fields/" + c.Fields.GetByName("some").GetId()
	page := s.Refused(s.Do("POST", at, s.Form(at, super).With("option.maxSelect", "1", "option.help", "typed"), super), "1 record in things has more than one in some")
	if !strings.Contains(page, `name="lose"`) || !strings.Contains(page, `value="typed"`) || s.Collection("things").Fields.GetByName("some").(*core.SelectField).MaxSelect != 3 {
		t.Errorf("it didn't ask:\n%s", page)
	}
	// renamed at the same time, it asks both, and each answer stays while the other is asked
	page = s.Refused(s.Do("POST", at, superdashtest.ReadForm(t, page).With("name", "only"), super), "<strong>only</strong>")
	s.Refused(s.Do("POST", at, confirmed(s, page).With(), super), "more than one in some")
	page = asked(s, s.Do("POST", at, confirmed(s, page).With("name", "some_one", "lose", "on"), super), "<strong>some_one</strong>", `name="lose" required checked`)
	if s.Record("things", a.Id).GetString("some") == "y" {
		t.Error("saved before it was confirmed")
	}
	s.Saved(s.Do("POST", at, confirmed(s, page).With("name", "some"), super))
	if s.Record("things", a.Id).GetString("some") != "y" || s.Record("things", b.Id).GetString("some") != "z" {
		t.Error("the last one isn't what's left")
	}
	// nothing to lose, nothing to ask
	at = "/_/collections/things/fields/" + c.Fields.GetByName("tags").GetId()
	s.Saved(s.Do("POST", at, s.Form(at, super).With("option.maxSelect", "1"), super))
}

func TestTryQuery(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	s.Add("things", map[string]any{"title": "<b>One</b>"})
	super := s.SignedIn(devusers.SuperuserEmail)
	const add = "/_/collections/new-collection"
	try := func(at, query string) (*http.Response, string) {
		res := s.Do("POST", at, s.Form(at, super).With("name", "", "type", "view", "query", query, "action", "try"), super)
		return res, s.Body(res)
	}
	if res, page := try(add, "SELECT id, title FROM things"); res.StatusCode != 200 || !strings.Contains(page, "The query works") || !strings.Contains(page, "&lt;b&gt;One") || !strings.Contains(page, "SELECT id, title FROM things</textarea>") {
		t.Errorf("%d\n%s", res.StatusCode, page)
	}
	if _, page := try(add, "SELECT nope"); !strings.Contains(page, `<pre class="err">`) {
		t.Errorf("a wrong query:\n%s", page)
	}
	s.Saved(s.Do("POST", add, s.Form(add, super).With("name", "titles", "type", "view", "query", "SELECT id, title FROM things"), super))
	if _, page := try("/_/collections/titles/schema", "SELECT id, price FROM things WHERE price > 9"); !strings.Contains(page, "finds nothing now") || s.Collection("titles").ViewQuery != "SELECT id, title FROM things" {
		t.Errorf("trying it saved it, or failed:\n%s", page)
	}
}

// An OIDC provider pointed at another server may give someone else the id an account is linked by.
func TestOIDCMoved(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	u := s.Collection("users")
	u.OAuth2.Enabled = true
	u.OAuth2.Providers = []core.OAuth2ProviderConfig{{Name: "oidc", DisplayName: "Ours", ClientId: "id", ClientSecret: "secret", AuthURL: "https://old.example.com/a", TokenURL: "https://old.example.com/t", UserInfoURL: "https://old.example.com/u"}}
	if err := s.App.Save(u); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/collections/users/sign-in/providers/oidc"
	move := func(to string) string {
		res := s.Do("POST", at, s.Form(at, super).With("authURL", to), super)
		s.Saved(res)
		return s.Body(s.Do("GET", "/_/collections/users/sign-in", nil, superdashtest.After(super, res)))
	}
	if page := move("https://new.example.com/a"); strings.Contains(page, "_externalAuths") {
		t.Error("nobody is linked")
	}
	account, err := s.App.FindAuthRecordByEmail("users", devusers.UserEmail)
	if err != nil {
		t.Fatal(err)
	}
	link := core.NewExternalAuth(s.App)
	link.SetCollectionRef(u.Id)
	link.SetRecordRef(account.Id)
	link.SetProvider("oidc")
	link.SetProviderId("1")
	if err := s.App.Save(link); err != nil {
		t.Fatal(err)
	}
	if page := move("https://new.example.com/b"); strings.Contains(page, "_externalAuths") {
		t.Error("it's the same server")
	}
	page := asked(s, s.Do("POST", at, s.Form(at, super).With("authURL", "https://third.example.com/a", "clientSecret", "new secret"), super),
		"1 account is linked by an id from new.example.com", "third.example.com", "Type the client secret again", "/_/collections/_externalAuths?q=")
	if p := s.Collection("users").OAuth2.Providers[0]; p.AuthURL != "https://new.example.com/b" || strings.Contains(page, "new secret") {
		t.Errorf("saved before it was confirmed, or the secret is on the page: %v", p)
	}
	asked(s, s.Do("POST", at, confirmed(s, page).With("authURL", "https://fourth.example.com/a"), super), "fourth.example.com")
	s.Saved(s.Do("POST", at, confirmed(s, page).With("clientSecret", "new secret"), super))
	if p := s.Collection("users").OAuth2.Providers[0]; p.AuthURL != "https://third.example.com/a" || p.ClientSecret != "new secret" {
		t.Errorf("not saved: %v", p)
	}
}
