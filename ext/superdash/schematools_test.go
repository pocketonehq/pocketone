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
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSQL(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	const at = "/_/sql/"
	check(s, want{at, super, 200, []string{`<textarea id="query"`, "1,000 rows"}, []string{"isn't built yet", "data-ran", `id="result"`}}, want{at, user, 404, nil, nil})
	if res := s.Do("POST", at, url.Values{"query": {"SELECT 1"}}, user); res.StatusCode != 404 {
		t.Errorf("a user ran a query: %d", res.StatusCode)
	}
	run := func(form url.Values, has, hasNot []string) string {
		t.Helper()
		res := s.Do("POST", at, form, super)
		page := s.Body(res)
		if res.StatusCode != 200 {
			t.Fatalf("status %d\n%s", res.StatusCode, page)
		}
		for _, w := range has {
			if !strings.Contains(page, w) {
				t.Errorf("lacks %q in\n%s", w, page)
			}
		}
		for _, w := range hasNot {
			if strings.Contains(page, w) {
				t.Errorf("shows %q", w)
			}
		}
		return page
	}

	s.Add("tags", map[string]any{"name": "<script>alert(1)</script>"})
	page := run(s.Form(at, super).With("query", "SELECT name, NULL AS empty, 12 AS n\r\nFROM tags"),
		[]string{"data-ran", `<th scope="col">empty</th>`, "<td>&lt;script&gt;alert(1)&lt;/script&gt;</td><td>NULL</td><td>12</td>", "1 row<", "Time: ", "\nSELECT name, NULL AS empty, 12 AS n\nFROM tags</textarea>"},
		[]string{"<script>alert", "danger", "Show the other"})
	data := regexp.MustCompile(`(?s)id="result">(.*?)</script>`).FindStringSubmatch(page)
	var result struct {
		Columns []string
		Rows    [][]*string
	}
	if err := json.Unmarshal([]byte(data[1]), &result); err != nil || len(result.Rows) != 1 || *result.Rows[0][0] != "<script>alert(1)</script>" || result.Rows[0][1] != nil {
		t.Errorf("%v %s", err, data[1])
	}
	run(url.Values{"query": {"SELECT * FROM tags WHERE 0"}}, []string{"No rows", `<th scope="col">name</th>`}, []string{"Download as CSV"})
	run(url.Values{"query": {"  "}}, nil, []string{"data-ran", `role="alert"`})

	// a write is asked about first; the answer is only for the query it was asked for
	const asks = "may not be possible to undo"
	const insert = "UPDATE tags SET name = 'new'"
	name := func() string {
		rec, err := s.App.FindAllRecords("tags")
		if err != nil {
			t.Fatal(err)
		}
		return rec[0].GetString("name")
	}
	asked := run(url.Values{"query": {insert}}, []string{asks, `class="button danger"`, "UPDATE tags SET name = &#39;new&#39;"}, []string{"data-ran"})
	if name() == "new" {
		t.Fatal("ran without asking")
	}
	confirm := superdashtest.ReadForm(t, asked)
	run(confirm.With("cancel", "1"), []string{"UPDATE tags"}, []string{asks, "data-ran"})
	run(confirm.With("query", "DELETE FROM tags"), []string{asks}, []string{"data-ran"})
	run(confirm.With(), []string{"The query ran.", "It affected 1 row.", "data-ran"}, []string{asks})
	if name() != "new" {
		t.Error("not updated")
	}
	run(url.Values{"query": {"WITH x AS (SELECT 1) DELETE\nFROM tags"}}, []string{asks}, nil)

	page = s.Refused(s.Do("POST", at, url.Values{"query": {"SELECT <nope>"}}, super), "Failed to execute query")
	if !strings.Contains(page, "SELECT &lt;nope&gt;</textarea>") || strings.Contains(page, "data-ran") {
		t.Error("a refused query is lost or taken as one that ran")
	}
	s.Refused(s.Do("POST", at, url.Values{"query": {"SELECT '" + strings.Repeat("x", 5000) + "'"}}, super), "5000")

	// an app that hides its controls asks once, whatever the query
	s.App.Settings().Meta.HideControls = true
	asked = run(url.Values{"query": {"SELECT 1"}}, []string{asks}, []string{"data-ran"})
	ran := run(superdashtest.ReadForm(t, asked).With(), []string{"data-ran"}, nil)
	run(superdashtest.ReadForm(t, ran).With("query", "SELECT 2"), []string{"data-ran"}, []string{asks})
}

// A result as big as PocketBase gives is drawn in part and quickly; the rest goes with the page.
func TestSQLLong(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	cols := strings.Repeat(", printf('value %d', n)", 19)
	q := url.Values{"query": {"WITH RECURSIVE c(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM c WHERE n < 3000) SELECT n" + cols + " FROM c"}}
	s.Do("POST", "/_/sql/", q, super)
	start := time.Now()
	page := s.Body(s.Do("POST", "/_/sql/", q, super))
	t.Logf("1,000 rows of 20 columns: %s, %d KB", time.Since(start), len(page)>>10)
	if n := strings.Count(page, "<tr>"); n != 251 || !strings.Contains(page, "1,000 rows<") || !strings.Contains(page, "Show the other 750<") || !strings.Contains(page, `["1000","value 1000"`) {
		t.Errorf("%d rows drawn", n)
	}
	page = s.Body(s.Do("POST", "/_/sql/", url.Values{"query": {"SELECT printf('%.3000c', 'é')"}}, super))
	if !strings.Contains(page, "<td>"+strings.Repeat("é", 2000)+"…</td>") || !strings.Contains(page, strings.Repeat("é", 3000)) {
		t.Error("a long value isn't cut in the table, or is cut in the CSV")
	}
}

func TestDiagram(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	things := everyField(s)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	tags := s.Collection("tags")
	tags.Fields.Add(&core.RelationField{Name: "parent", CollectionId: tags.Id, MaxSelect: 1}, &core.RelationField{Name: "back", CollectionId: things.Id, MaxSelect: 1}) // to itself, and in a circle
	if err := s.App.Save(tags); err != nil {
		t.Fatal(err)
	}
	const at = "/_/schema/diagram"
	check(s,
		want{at, super, 200, []string{"<svg", `<a href="/_/collections/things/schema">`, "<title>things.tags → tags</title>", "<title>tags.parent → tags</title>", "tags: Relation, many, to tags",
			"margin: Plain text, hidden", `href="?system=1"`, "Show system collections", `href="/_/schema/diagram/rules"`}, []string{"_superusers", "isn't built yet", "NaN"}},
		want{at + "?system=1", super, 200, []string{`<a href="/_/collections/_superusers/schema">`, "Hide system collections", `href="/_/schema/diagram/rules?system=1"`}, []string{"NaN"}},
		want{at, user, 404, nil, nil},
	)

	// nothing is drawn on top of anything else, however many collections there are
	for i := range 60 {
		c := core.NewBaseCollection(fmt.Sprintf("many_%d", i))
		for j := range i % 9 {
			c.Fields.Add(&core.TextField{Name: fmt.Sprintf("f%d", j)})
		}
		if i%3 != 0 {
			c.Fields.Add(&core.RelationField{Name: "owner", CollectionId: s.Collection([]string{"users", "tags", "many_0"}[i%3]).Id, MaxSelect: 1})
		}
		if err := s.App.Save(c); err != nil {
			t.Fatal(err)
		}
	}
	s.Do("GET", at, nil, super)
	start := time.Now()
	page := s.Body(s.Do("GET", at, nil, super))
	t.Logf("%d KB in %s", len(page)>>10, time.Since(start))
	type box struct{ x, y, w, h int }
	var boxes []box
	for _, m := range regexp.MustCompile(`translate\((\d+) (\d+)\)"><rect width="(\d+)" height="(\d+)"`).FindAllStringSubmatch(regexp.MustCompile(`>\s+<`).ReplaceAllString(page, "><"), -1) {
		var b box
		fmt.Sscan(strings.Join(m[1:], " "), &b.x, &b.y, &b.w, &b.h)
		boxes = append(boxes, b)
	}
	var w, h int
	fmt.Sscanf(regexp.MustCompile(`viewBox="0 0 (\d+ \d+)"`).FindStringSubmatch(page)[1], "%d %d", &w, &h)
	t.Logf("%d collections in %d x %d", len(boxes), w, h)
	if len(boxes) < 62 {
		t.Fatalf("%d collections drawn", len(boxes))
	}
	for i, a := range boxes {
		if a.x+a.w > w || a.y+a.h > h {
			t.Errorf("%v is outside %d x %d", a, w, h)
		}
		for _, b := range boxes[i+1:] {
			if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
				t.Errorf("%v and %v overlap", a, b)
			}
		}
	}
}

func TestRulesOverview(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	c.ListRule, c.ViewRule = types.Pointer("title != '<b>'"), types.Pointer("")
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/schema/diagram/rules"
	const superusers, anyone = `<td><small>Superusers only</small></td>`, `<td><span class="badge warn">Anyone</span></td>`
	row := func(name string, cells ...string) string {
		return `<td><a data-panel="wide" href="/_/collections/` + name + `/rules">` + name + `</a></td>` + strings.Join(cells, "")
	}
	check(s,
		want{at, super, 200, []string{
			row("things", "<td><code>title != &#39;&lt;b&gt;&#39;</code></td>", anyone, superusers, superusers, superusers),
			"Second step (MFA)", "<h2>Accounts</h2>", "<td>Off</td>", "Decides who can delete a record.", `aria-current="true">Overview</a>`, "Show system collections",
		}, []string{"_superusers", "rule=viewRule"}},
		want{at + "?system=1", super, 200, []string{">_superusers<", "Hide system collections", `href="/_/schema/diagram?system=1"`}, nil},
		want{at, s.SignedIn(devusers.UserEmail), 404, nil, nil},
	)
}

func TestExport(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	users := s.Collection("users")
	users.OAuth2.Enabled = true
	users.OAuth2.Providers = []core.OAuth2ProviderConfig{{Name: "github", ClientId: "the-client", ClientSecret: "the-secret"}}
	if err := s.App.Save(users); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/schema/export"
	check(s, want{at, super, 200, []string{"&#34;name&#34;: &#34;things&#34;", `value="` + c.Id + `" checked`, "System collections", `aria-current="page">Import and export</a>`, `href="/_/schema/export/import"`}, []string{"the-client", "the-secret", "isn't built yet", `&#34;providers&#34;`}},
		want{at, s.SignedIn(devusers.UserEmail), 404, nil, nil},
		want{at + "?pick=1", super, 200, []string{">[]</pre>"}, []string{" checked"}})
	res := s.Do("GET", at+"?pick=1&download=1&id="+c.Id+"&id="+users.Id, nil, super)
	var got []map[string]any
	if err := json.Unmarshal([]byte(s.Body(res)), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0]["name"] != "users" || got[1]["name"] != "things" || got[0]["created"] != nil || !strings.Contains(res.Header.Get("Content-Disposition"), "pb_schema.json") {
		t.Errorf("%v %v", res.Header, got)
	}
}

func TestImport(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	things := everyField(s)
	s.Add("tags", map[string]any{"name": "one"})
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	const at = "/_/schema/export/import"
	check(s, want{at, super, 200, []string{`value="replace" checked`, `aria-current="true">Import and export</a>`}, []string{"isn't built yet", "Clear"}}, want{at, user, 404, nil, nil})
	if to := s.Do("GET", "/_/schema/import", nil, super).Header.Get("Location"); to != at { // where PocketBase's own links lead
		t.Errorf("the old address leads to %q", to)
	}

	export := func() []map[string]any {
		t.Helper()
		var list []map[string]any
		if err := json.Unmarshal([]byte(s.Body(s.Do("GET", "/_/schema/export?download=1", nil, super))), &list); err != nil {
			t.Fatal(err)
		}
		return list
	}
	text := func(v any) string {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	find := func(list []map[string]any, name string) map[string]any {
		return list[slices.IndexFunc(list, func(c map[string]any) bool { return c["name"] == name })]
	}
	field := func(c map[string]any, name string) map[string]any {
		for _, f := range c["fields"].([]any) {
			if f := f.(map[string]any); f["name"] == name {
				return f
			}
		}
		t.Fatalf("no field %s", name)
		return nil
	}
	drop := func(c map[string]any, name string) {
		c["fields"] = slices.DeleteFunc(c["fields"].([]any), func(f any) bool { return f.(map[string]any)["name"] == name })
	}
	send := func(json, mode string) *http.Response {
		t.Helper()
		return s.Send(at, super, s.Form(at, super).Set("json", json).Set("mode", mode))
	}
	review := func(json, mode string) string {
		t.Helper()
		res := send(json, mode)
		page := s.Body(res)
		if res.StatusCode != 200 {
			t.Fatalf("status %d\n%s", res.StatusCode, page)
		}
		return page
	}
	press := func(page, action string, more ...string) *http.Response {
		f := superdashtest.ReadForm(t, page).Set("action", action)
		for i := 0; i < len(more); i += 2 {
			f.Set(more[i], more[i+1])
		}
		return s.Send(at, super, f)
	}
	shows := func(page string, has ...string) {
		t.Helper()
		for _, w := range has {
			if !strings.Contains(page, w) {
				t.Errorf("lacks %q in\n%s", w, page)
			}
		}
	}

	for bad, why := range map[string]string{"": "valid JSON", "{<b>": "valid JSON", "{}": "list with at least one", "[]": "at least one", `[null]`: "id and a name", `[{"id":"x"}]`: "id and a name", `[{"id":"x","name":"y","fields":[3]}]`: "have to be a list"} {
		page := s.Refused(send(bad, "merge"), why)
		if strings.Contains(page, "<b>") || !strings.Contains(page, `value="merge" checked`) || superdashtest.ReadForm(t, page).Values.Get("json") != bad {
			t.Errorf("%q wasn't kept", bad)
		}
	}
	shows(review(text(export()), "replace"), "nothing to import")
	shows(review(text([]any{find(export(), "tags")}), "merge"), "nothing to import")

	// a rule, a field's option, a new and a deleted field, a new collection, and the ones that aren't there
	list := []map[string]any{find(export(), "things"), {"id": "pbc_new", "name": "<i>new", "type": "base", "fields": []any{map[string]any{"name": "a", "type": "text"}, map[string]any{"name": "b", "type": "text"}}}}
	list[0]["listRule"] = ""
	field(list[0], "title")["max"] = 77
	drop(list[0], "code")
	list[0]["fields"] = append(list[0]["fields"].([]any), map[string]any{"id": "text777", "name": "extra2", "type": "text"})
	page := review(text(list), "replace")
	shows(page, `<span class="badge bad">Deleted</span> <strong>tags</strong>`, `<span class="badge info">Changed</span> <strong>things</strong>`, `<span class="badge ok">Added</span> <strong>&lt;i&gt;new</strong>`, `<td>listRule</td>`, "<pre>Superusers only</pre></td><td><pre>Anyone</pre>",
		`Field title: max</td>`, "<pre>77</pre>", "Field code <strong>deleted</strong>", "Field extra2 <strong>added</strong>", "Field a <strong>added</strong>", "Field b <strong>added</strong>", " deleted, 1 changed, 1 added.", "tags, with its 1 record and their files", "things.code, in 0 records")
	if strings.Contains(page, "Deleted</span> <strong>_") || strings.Contains(page, "Field title: min") {
		t.Error("says a system collection is deleted, or shows what doesn't change")
	}
	page = s.Refused(press(page, "import"), "Tick the box")
	shows(page, "Field title: max")
	back := s.Body(press(page, "edit"))
	if got := superdashtest.ReadForm(t, back).Values.Get("json"); got != text(list) {
		t.Errorf("going back lost the text: %s", got)
	}
	// PocketBase's own refusal: a name that isn't valid
	page = s.Refused(press(page, "import", "lose", "on"), "Failed to import")
	if s.Collection("tags").Id == "" || superdashtest.ReadForm(t, page).Values.Get("json") != text(list) {
		t.Error("a refused import lost something")
	}

	// kept: the others. Someone else's change in between is asked about.
	list[1]["name"] = "added"
	page = review(text(list), "merge")
	if strings.Contains(page, "Deleted: ") {
		t.Error("a merge deletes")
	}
	things = s.Collection("things")
	things.DeleteRule = types.Pointer("id = 'x'")
	if err := s.App.Save(things); err != nil {
		t.Fatal(err)
	}
	page = s.Refused(press(page, "import", "lose", "on"), "changed since you reviewed")
	shows(page, "deleteRule")
	res := press(page, "import", "lose", "on")
	s.Saved(res)
	things = s.Collection("things")
	if things.ListRule == nil || *things.ListRule != "" || things.Fields.GetByName("code") != nil || things.Fields.GetByName("extra2") == nil || things.Fields.GetByName("title").(*core.TextField).Max != 77 || things.DeleteRule != nil {
		t.Errorf("not imported: %s", things)
	}
	s.Collection("tags")
	if s.Collection("added").Fields.GetByName("b") == nil {
		t.Error("a field without an id was lost")
	}
	check(s, want{"/_/schema/diagram", superdashtest.After(super, res), 200, []string{"Imported the collections."}, nil})

	// the same collections from another app have other ids, which would delete these and their records
	list = []map[string]any{find(export(), "tags"), find(export(), "things")}
	old := list[0]["id"].(string)
	list[0]["id"] = "pbc_other"
	field(list[0], "name")["id"] = "text_other"
	field(list[1], "tag")["collectionId"] = "pbc_other"
	field(list[1], "tags")["collectionId"] = "pbc_other"
	list[0]["indexes"] = []string{"CREATE INDEX `idx_pbc_other` ON `tags` (`name`)"}
	page = review(text(list), "merge")
	shows(page, "Use the app&#39;s ids")
	page = s.Body(press(page, "ids"))
	shows(page, "idx_"+old)
	if strings.Contains(page, "pbc_other") || strings.Contains(page, "text_other") || strings.Contains(page, "These are deleted") || strings.Contains(page, "Use the app") {
		t.Errorf("ids left:\n%s", page)
	}
	s.Saved(press(page, "import"))
	if n, err := s.App.CountRecords("tags"); err != nil || n != 1 || len(s.Collection("tags").Indexes) != 1 {
		t.Errorf("%d records left: %v", n, err)
	}

	// a file, with the mark some editors put first
	res = s.Send(at, super, s.Form(at, super).Set("json", "not this").Attach("file", "pb_schema.json", []byte("\ufeff"+text(export()))))
	shows(s.Body(res), "nothing to import")

	// replace really deletes, and leaves the system collections
	list = []map[string]any{find(export(), "users")}
	drop(list[0], "rel") // to a collection that goes
	page = review(text(list), "replace")
	s.Saved(press(page, "import", "lose", "on"))
	if _, err := s.App.FindCollectionByNameOrId("things"); err == nil {
		t.Error("things is still there")
	}
	s.Collection("_superusers")
}
