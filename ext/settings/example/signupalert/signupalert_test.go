package signupalert_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/conformance"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/settings/example/signupalert"
)

func TestConformance(t *testing.T) {
	conformance.Run(t, func() extkit.Extension { return signupalert.New() },
		conformance.Options{Deps: []extkit.Extension{kv.New()}})
}

// setup is an app with the extension, given an instance's settings, and its settings/v1.
func setup(t *testing.T, instance map[string]any) settingsv1.Settings {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	layers := func(name string) extkit.Config {
		if name == signupalert.Name && instance != nil {
			return extkit.Config{instance}
		}
		return nil
	}
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), signupalert.New()}, layers, nil); err != nil {
		t.Fatal(err)
	}
	return settingsv1.Contract.Must(app)
}

var superuser = extkit.Auth{Kind: "superuser"}

func change(values string) settingsv1.Change {
	return settingsv1.Change{Extension: signupalert.Name, Values: json.RawMessage(values)}
}

func TestSaveAndTest(t *testing.T) {
	var token string
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { token = r.Header.Get("Authorization") }))
	defer hook.Close()
	s, ctx := setup(t, nil), context.Background()

	v, err := s.Save(ctx, superuser, change(`{"on": true, "url": "`+hook.URL+`", "token": "abc"}`))
	if err != nil || strings.Contains(string(v.Values), "abc") || !strings.Contains(string(v.Values), `"tokenSet":true`) {
		t.Fatalf("save: %s %v", v.Values, err)
	}
	// an empty token keeps the saved one
	r, err := s.Test(ctx, superuser, change(`{"on": true, "url": "`+hook.URL+`", "token": ""}`))
	if err != nil || !r.OK || token != "Bearer abc" {
		t.Fatalf("test: %+v %v, sent %q", r, err, token)
	}
	// but not for another address
	r, err = s.Test(ctx, superuser, change(`{"on": true, "url": "`+hook.URL+`/other", "token": ""}`))
	if err != nil || !r.OK || token != "" {
		t.Fatalf("test of another URL: %+v %v, sent %q", r, err, token)
	}
	v, err = s.Save(ctx, superuser, change(`{"on": true, "url": "`+hook.URL+`", "token": null}`))
	if err != nil || !strings.Contains(string(v.Values), `"tokenSet":false`) {
		t.Fatalf("remove the token: %s %v", v.Values, err)
	}
	var e *extkit.Error
	if _, err := s.Save(ctx, superuser, change(`{"on": true, "url": "hooks"}`)); !errors.As(err, &e) || e.Status != 400 {
		t.Fatalf("a bad URL: %v", err)
	}
}

func TestSetByTheHost(t *testing.T) {
	s, ctx := setup(t, map[string]any{"on": true, "url": "https://hooks.example.com", "token": "abc"}), context.Background()
	l, err := s.List(ctx, superuser)
	if err != nil || len(l.Sections) != 1 || !l.Sections[0].ReadOnly || l.Sections[0].Testable {
		t.Fatalf("list: %+v %v", l, err)
	}
	v, err := s.Get(ctx, superuser, settingsv1.Ref{Extension: signupalert.Name})
	if err != nil || strings.Contains(string(v.Values), "abc") || !strings.Contains(string(v.Values), "https://hooks.example.com") {
		t.Fatalf("get: %s %v", v.Values, err)
	}
	if _, err := s.Save(ctx, superuser, change(`{"on": false}`)); !errors.Is(err, settingsv1.ErrReadOnly) {
		t.Fatalf("save: %v", err)
	}
}

// The guide (docs/extensions.md) shows this extension's code whole.
func TestGuideShowsTheCode(t *testing.T) {
	guide, err := os.ReadFile("../../../../docs/extensions.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"signupalert.go", "ui/main.js"} {
		code, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(guide), "\n"+string(code)+"```") {
			t.Errorf("docs/extensions.md must show ext/settings/example/signupalert/%s exactly", name)
		}
	}
}
