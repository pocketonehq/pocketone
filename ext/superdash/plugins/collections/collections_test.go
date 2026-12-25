package collections

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
	"pocketone.dev/ext/devusers"
)

func setup(t *testing.T) (as func(collection, email string) *core.RequestEvent) {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if err := devusers.Ensure(app); err != nil {
		t.Fatal(err)
	}
	notes := core.NewBaseCollection("notes")
	notes.Fields.Add(&core.TextField{Name: "title"}, &core.TextField{Name: "margin", Hidden: true}, &core.BoolField{Name: "done"})
	if err := app.Save(notes); err != nil {
		t.Fatal(err)
	}
	for i := range Limit + 1 {
		r := core.NewRecord(notes)
		r.Set("title", fmt.Sprintf("<b>note %03d</b>", i))
		r.Set("margin", "in the margin")
		if err := app.Save(r); err != nil {
			t.Fatal(err)
		}
	}
	view := core.NewViewCollection("note_titles")
	view.ViewQuery = "SELECT id, title FROM notes ORDER BY title"
	if err := app.Save(view); err != nil {
		t.Fatal(err)
	}
	return func(collection, email string) *core.RequestEvent {
		rec, err := app.FindAuthRecordByEmail(collection, email)
		if err != nil {
			t.Fatal(err)
		}
		return &core.RequestEvent{App: app, Auth: rec}
	}
}

func TestPlugin(t *testing.T) {
	t.Parallel()
	as := setup(t)
	super := as(core.CollectionNameSuperusers, devusers.SuperuserEmail)

	menu, err := plugin{}.Menu(super)
	if err != nil || len(menu) != 1 || len(menu[0].Links) != 1 || menu[0].Links[0] != (pluginv1.Link{Label: "Collections"}) {
		t.Fatalf("menu: %+v, %v", menu, err)
	}
	all, err := super.App.FindAllCollections()
	if err != nil {
		t.Fatal(err)
	}
	listed, err := plugin{}.Page(super, "")
	if err != nil || listed == nil || listed.Title != "Collections" || len(listed.Parents) != 0 {
		t.Fatalf("list: %+v, %v", listed, err)
	}
	var names []string
	for _, m := range regexp.MustCompile(`<a href="/_/collections/([^"]+)">([^<]+)</a>`).FindAllStringSubmatch(string(listed.Body), -1) {
		name := m[1]
		names = append(names, name)
		// every collection's page opens, and never shows a password hash or a token key
		page, err := plugin{}.Page(super, name)
		if err != nil || page == nil || page.Title != m[2] || len(page.Parents) != 1 || page.Parents[0] != menu[0].Links[0] {
			t.Errorf("%s: %+v, %v", name, page, err)
			continue
		}
		for _, secret := range []string{">password<", ">tokenKey<", "$2a$"} {
			if strings.Contains(string(page.Body), secret) {
				t.Errorf("%s: shows %s", name, secret)
			}
		}
	}
	joined := " " + strings.Join(names, " ") + " "
	if len(names) != len(all) || strings.Index(joined, " users ") > strings.Index(joined, " _superusers ") {
		t.Errorf("%d of %d collections, in the order%s", len(names), len(all), joined)
	}

	page, _ := plugin{}.Page(super, "notes")
	for want, n := range map[string]int{"<tr>": Limit + 1, "The newest 100 of 101 records": 1, "&lt;b&gt;note 100&lt;/b&gt;": 1, "note 000": 0, "<b>note": 0,
		">margin</th>": 1, "in the margin": Limit, "<td>false</td>": Limit} {
		if got := strings.Count(string(page.Body), want); got != n {
			t.Errorf("notes: %q %d times, want %d", want, got, n)
		}
	}
	page, _ = plugin{}.Page(super, "note_titles")
	if b := string(page.Body); !strings.Contains(b, "The first 100 of 101 records") || !strings.Contains(b, "note 000") || strings.Contains(b, "note 100") {
		t.Errorf("a view: %.300s", b)
	}
	for name, want := range map[string][2]bool{"notes": {true, false}, "note_titles": {false, false}, "users": {true, true}} {
		page, _ := plugin{}.Page(super, name)
		b := string(page.Body)
		if !strings.Contains(b, "/_classic/#/collections?collection="+name) || strings.Contains(b, "Add, edit") != want[0] || strings.Contains(b, "Sign in as") != want[1] {
			t.Errorf("%s: what's to come: %s", name, b[strings.LastIndex(b, "<ul>"):])
		}
	}
	for _, path := range []string{"nope", "notes/x"} {
		if page, err := (plugin{}).Page(super, path); page != nil || err != nil {
			t.Errorf("%q: %+v, %v", path, page, err)
		}
	}

	user := as("users", devusers.UserEmail)
	if menu, err := (plugin{}).Menu(user); menu != nil || err != nil {
		t.Errorf("a user's menu: %+v, %v", menu, err)
	}
	if page, err := (plugin{}).Page(user, "notes"); page != nil || err != nil {
		t.Errorf("a user's page: %+v, %v", page, err)
	}
	if page, err := (plugin{}).Page(user, ""); page != nil || err != nil {
		t.Errorf("a user's list: %+v, %v", page, err)
	}
}
