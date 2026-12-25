package collections

import (
	"fmt"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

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
	if err != nil || len(menu) != 1 || menu[0].Heading != "Collections" {
		t.Fatalf("menu: %+v, %v", menu, err)
	}
	all, err := super.App.FindAllCollections()
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(menu[0].Links))
	for i, l := range menu[0].Links {
		names[i] = l.Path
		// every collection's page opens, and never shows a password hash or a token key
		page, err := plugin{}.Page(super, l.Path)
		if err != nil || page == nil || page.Title != l.Label {
			t.Errorf("%s: %+v, %v", l.Path, page, err)
			continue
		}
		for _, secret := range []string{">password<", ">tokenKey<", "$2a$"} {
			if strings.Contains(string(page.Body), secret) {
				t.Errorf("%s: shows %s", l.Path, secret)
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
	for _, path := range []string{"", "nope", "notes/x"} {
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
}
