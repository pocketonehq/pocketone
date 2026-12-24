package apiurl

import (
	"encoding/json"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	"pocketone.dev/ext/extkit"
)

func newApp(t *testing.T, on ...extkit.Extension) core.App {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	app.Settings().Meta.AppURL = "https://site.test/"
	if _, err := extkit.Setup(app, on, nil, nil); err != nil {
		t.Fatal(err)
	}
	return app
}

func base(t *testing.T, app core.App) string {
	t.Helper()
	u, err := apiurlv1.Base(app)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestBase(t *testing.T) {
	if u := base(t, newApp(t)); u != "https://site.test" {
		t.Fatalf("without a provider: %s", u)
	}
	app := newApp(t, New())
	if u := base(t, app); u != "https://site.test" {
		t.Fatalf("not set: %s", u)
	}
	x := section{address{app}}
	for _, bad := range []string{"api.test", "ftp://api.test", "https://", "https://api.test?x=1", "https://api.test/#a"} {
		raw, _ := json.Marshal(settings{APIURL: bad})
		if _, err := x.Save(t.Context(), raw); err == nil {
			t.Errorf("saved %q", bad)
		}
	}
	if raw, err := x.Save(t.Context(), json.RawMessage(`{"apiUrl":" https://api.test/ "}`)); err != nil || string(raw) != `{"apiUrl":"https://api.test"}` {
		t.Fatalf("save: %s %v", raw, err)
	}
	if u := base(t, app); u != "https://api.test" {
		t.Fatalf("set: %s", u)
	}
	apiurlv1.AddUse(app, apiurlv1.Use{Extension: "shop", Text: "Webhook URLs start with"})
	n, err := x.Notices(t.Context())
	if err != nil || len(n) != 2 || n[1].Page != "extensions/shop" || n[1].Text != "Webhook URLs start with https://api.test." || !strings.Contains(n[0].Text, "https://api.test") {
		t.Fatalf("notices: %+v %v", n, err)
	}
}

func TestMove(t *testing.T) {
	app := newApp(t, New())
	move := func(own string, want bool) {
		t.Helper()
		if got, err := apiurlv1.Move(app, "test", own); err != nil || got != want {
			t.Fatalf("move %q: %v %v, want %v", own, got, err, want)
		}
	}
	move("", false)
	move("https://a.test/", true)
	move("https://a.test", true) // a second extension with the same one
	move("https://b.test", true) // another one: dropped, the first stays
	if moved, err := apiurlv1.Move(newApp(t), "test", "https://a.test"); err != nil || moved {
		t.Fatalf("moved without a provider: %v", err)
	}
	if u := base(t, app); u != "https://a.test" {
		t.Fatalf("base: %s", u)
	}
	// an admin emptied it: nothing fills it again
	if _, err := (section{address{app}}).Save(t.Context(), json.RawMessage(`{"apiUrl":""}`)); err != nil {
		t.Fatal(err)
	}
	move("https://b.test", true)
	if u := base(t, app); u != "https://site.test" {
		t.Fatalf("base after emptying: %s", u)
	}
}
