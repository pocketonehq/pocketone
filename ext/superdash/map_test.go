package superdash_test

import (
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

// Only a form with a geoPoint field gets the map, and only its page may ask OpenStreetMap for anything.
func TestMap(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	c.Fields.Add(&core.GeoPointField{Name: "from"})
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	thing := "/_/collections/things/records/" + s.Add("things", map[string]any{"title": "x"}).Id
	policy := func(path string, as func(*http.Request)) (string, string) {
		res := s.Do("GET", path, nil, as)
		return regexp.MustCompile(`'nonce-[^']+'`).ReplaceAllString(res.Header.Get("Content-Security-Policy"), "'nonce'"), s.Body(res)
	}

	const usual = "default-src 'none'; img-src 'self' data:; style-src 'self' 'nonce'; script-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-src 'self'; frame-ancestors 'self'"
	const withMap = "default-src 'none'; img-src 'self' https://tile.openstreetmap.org data:; style-src 'self' 'nonce'; script-src 'self'; " +
		"connect-src 'self' https://nominatim.openstreetmap.org/search; form-action 'self'; base-uri 'none'; frame-src 'self'; frame-ancestors 'self'"
	var form string
	for _, path := range []string{"/_/collections/things/new", thing} {
		var got string
		if got, form = policy(path, super); got != withMap {
			t.Errorf("%s: policy %s", path, got)
		}
		if n, m := strings.Count(form, "data-pin-map"), strings.Count(form, "/map."); n != 2 || m != 2 {
			t.Errorf("%s: %d buttons and %d files of the map:\n%s", path, n, m, form)
		}
	}
	for _, path := range []string{"/_/", "/_/collections/things", "/_/collections/tags/new"} {
		if got, page := policy(path, super); got != usual || strings.Contains(page, "/map.") {
			t.Errorf("%s: policy %s", path, got)
		}
	}
	// the dashboard's pages open each other in a panel; the sign-in form goes in no frame
	if got, _ := policy(thing, nil); got != strings.Replace(usual, "frame-src 'self'; frame-ancestors 'self'", "frame-ancestors 'none'", 1) {
		t.Errorf("signed out: policy %s", got)
	}
	// a form shown again with what's wrong still has its map
	if res := s.Send("/_/collections/things/new", super, s.Form("/_/collections/things/new", super).Set("field.at.lat", "91")); res.StatusCode < 400 || !strings.Contains(res.Header.Get("Content-Security-Policy"), "tile.openstreetmap.org") {
		t.Errorf("refused: %d, policy %s", res.StatusCode, res.Header.Get("Content-Security-Policy"))
	}

	// the script's files are there
	files := regexp.MustCompile(`(?:data-(?:js|css|icon|icon2x|shadow)|href|src)="(/_/collections/(?:map|leaflet)[^"]+)"`).FindAllStringSubmatch(form, -1)
	if len(files) != 7 {
		t.Errorf("%d files: %v", len(files), files)
	}
	for _, f := range files {
		if res := s.Do("GET", f[1], nil, super); res.StatusCode != 200 {
			t.Errorf("%s: %d", f[1], res.StatusCode)
		}
	}
	if license, err := os.ReadFile("pages/collections/leaflet-1.9.4/LICENSE.txt"); err != nil || !strings.Contains(string(license), "Volodymyr Agafonkin") {
		t.Errorf("Leaflet's license: %v", err)
	}
}
