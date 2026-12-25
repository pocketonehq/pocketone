package apiurl

import (
	"encoding/json"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
)

func newApp(t *testing.T, on ...extkit.Extension) core.App {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	app.Settings().Meta.AppURL = "https://site.test/"
	if _, err := extkit.Setup(app, append(on, kv.New()), nil, nil); err != nil {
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
