package pocker

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// `extensions.quickjs: {strict: false}` turns strict mode off for one instance; the others in the process keep it.
// pocker's isolate_config sets it for all of them, and an instance's own setting wins.
func TestQuickJSStrictPerInstance(t *testing.T) {
	root := t.TempDir()
	quickjs := func(v any) map[string]any { return map[string]any{"quickjs": v} }
	loose := map[string]any{"strict": false}
	files := map[string]string{
		// what strict mode refuses, in a handler and at the top of a file
		"handler": `routerAdd("GET", "/n", (e) => { n = 1; return e.string(200, "n is " + n) })`,
		"top":     "n = 1\n" + `routerAdd("GET", "/n", (e) => e.string(200, "n is " + n))`,
	}
	start := func(id, file string, all, own map[string]any) (*runningApp, error) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(root, id, "pb_hooks"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, id, "pb_hooks/main.pb.js"), []byte(files[file]), 0o644); err != nil {
			t.Fatal(err)
		}
		opts := appOptions{Standard: testStandard, PBRoot: root, Defaults: DefaultLimits(), IsolateConfig: map[string]map[string]any{"quickjs": all}}
		app, err := startApp(opts, Instance{ID: id, Extensions: own})
		if err == nil {
			t.Cleanup(func() { stopApp(app) })
		}
		return app, err
	}
	get := func(app *runningApp) (int, string) {
		w := httptest.NewRecorder()
		app.handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/n", nil))
		return w.Code, w.Body.String()
	}

	apps := map[string]*runningApp{} // all running at once
	for _, c := range []struct {
		id, file string
		all, own map[string]any
	}{
		{"off", "handler", nil, quickjs(loose)},
		{"off-top", "top", nil, quickjs(loose)},
		{"off-for-all", "top", loose, nil},
		{"neighbour", "handler", nil, nil},
		{"back-on", "handler", loose, quickjs(map[string]any{"strict": true})},
	} {
		app, err := start(c.id, c.file, c.all, c.own)
		if err != nil {
			t.Fatalf("%s: %v", c.id, err)
		}
		apps[c.id] = app
	}
	for _, id := range []string{"off", "off-top", "off-for-all"} {
		if code, body := get(apps[id]); code != 200 || body != "n is 1" {
			t.Errorf("%s: %d %s", id, code, body)
		}
	}
	for _, id := range []string{"neighbour", "back-on"} {
		if code, body := get(apps[id]); code == 200 {
			t.Errorf("%s isn't strict: %s", id, body)
		}
	}

	if _, err := start("neighbour-top", "top", nil, nil); err == nil || !strings.Contains(err.Error(), "'n' is not defined") {
		t.Errorf("neighbour-top: %v", err)
	}
	for id, bad := range map[string]any{"bad-value": map[string]any{"strict": "no"}, "bad-shape": "loose"} {
		if _, err := start(id, "handler", nil, quickjs(bad)); err == nil || !strings.Contains(err.Error(), "instance settings for quickjs") {
			t.Errorf("%s: %v", id, err)
		}
	}
}

// Turning it off or on restarts a running app, as any extension setting does.
func TestQuickJSStrictChangeRestarts(t *testing.T) {
	a, b := Instance{ID: "a"}, Instance{ID: "a", Extensions: map[string]any{"quickjs": map[string]any{"strict": false}}}
	if sameRuntime(a, b) {
		t.Fatal("a changed quickjs setting must restart the app")
	}
}
