package standard_test

import (
	"encoding/json"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/bulkmail"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/standard"
)

// The addresses Mail and Amazon SES used to keep themselves move to the app's API URL the next time it serves: the first
// one, when they differ.
func TestAPIURLsMove(t *testing.T) {
	app, _ := newApp(t, standard.New(), nil)
	su := extkit.Auth{Kind: "superuser"}
	s := settingsv1.Contract.Must(app)
	serve := func() {
		t.Helper()
		r, err := apis.NewRouter(app)
		if err != nil {
			t.Fatal(err)
		}
		if err := app.OnServe().Trigger(&core.ServeEvent{App: app, Router: r}, func(*core.ServeEvent) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	values := func(ext string) map[string]any {
		t.Helper()
		v, err := s.Get(t.Context(), su, settingsv1.Ref{Extension: ext})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]any{}
		if err := json.Unmarshal(v.Values, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	save := func(ext, field, url string) {
		t.Helper()
		v := values(ext)
		v[field] = url
		raw, _ := json.Marshal(v)
		if _, err := s.Save(t.Context(), su, settingsv1.Change{Extension: ext, Values: raw}); err != nil {
			t.Fatal(err)
		}
	}
	notices := func(ext string) string {
		t.Helper()
		l, err := s.List(t.Context(), su)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range l.Sections {
			if x.Extension == ext && len(x.Notices) > 0 && x.Notices[0].Page == settingsv1.PageApplication {
				return x.Notices[0].Text
			}
		}
		return ""
	}
	inUse := func(want string) {
		t.Helper()
		if got := bulkmail.For(app).UnsubscribeURL("a@b.test", ""); !strings.HasPrefix(got, want+"/api/") {
			t.Errorf("mail uses %s, want %s", got, want)
		}
		if got := values("ses")["endpoint"].(string); !strings.HasPrefix(got, want+"/api/") {
			t.Errorf("ses uses %s, want %s", got, want)
		}
		if got := notices("api-url"); !strings.Contains(got, want) {
			t.Errorf("notice: %q, want %s", got, want)
		}
	}
	old := func(name, url string) { // as the previous version stored it
		t.Helper()
		v := map[string]any{}
		if _, err := kvv1.Get(app, name, &v); err != nil {
			t.Fatal(err)
		}
		v["apiUrl"] = url
		if err := kvv1.Set(app, name, v); err != nil {
			t.Fatal(err)
		}
	}

	old("_bulkmail/settings", "https://mail.test")
	old("_ses/settings", "https://ses.test")
	serve()
	u, err := apiurlv1.Get(app)
	if err != nil || (u != "https://mail.test" && u != "https://ses.test") {
		t.Fatalf("the app's: %q %v", u, err)
	}
	inUse(u)
	for _, name := range []string{"_bulkmail/settings", "_ses/settings"} {
		v := map[string]any{}
		if _, err := kvv1.Get(app, name, &v); err != nil || v["apiUrl"] != nil {
			t.Errorf("%s still has it: %v %v", name, v, err)
		}
	}

	save("api-url", "apiUrl", "https://new.test")
	serve()
	inUse("https://new.test")

	// Mail's and Amazon SES's settings say so
	l, err := s.List(t.Context(), su)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range l.Sections {
		if x.Extension != "api-url" {
			continue
		}
		pages := map[string]string{}
		for _, n := range x.Notices {
			pages[n.Page] = n.Text
		}
		for _, page := range []string{settingsv1.PageOf("bulkmail"), settingsv1.PageOf("ses")} {
			if !strings.Contains(pages[page], "https://new.test") {
				t.Errorf("%s says %q", page, pages[page])
			}
		}
	}
}
