package apiurl_test

import (
	"testing"

	apiurl "pocketone.dev/ext/api-url"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSuperdash(t *testing.T) {
	const at = "/_/api-url/"
	s := superdashtest.New(t, nil, kv.New(), settings.New(), apiurl.New())
	s.App.Settings().Meta.AppURL = "https://site.test"
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page(at, super, 200, []string{`type="url" id="apiUrl"`, `placeholder="https://site.test"`}, nil)
	s.Page(at, s.SignedIn(devusers.UserEmail), 404, nil, []string{"apiUrl"})

	page := s.Refused(s.Do("POST", at, s.Form(at, super).With("apiUrl", "https://api.test?<b>"), super), "must be an http(s) address")
	if f := superdashtest.ReadForm(t, page); f.Values.Get("apiUrl") != "https://api.test?<b>" {
		t.Errorf("what was typed is gone: %v", f.Values)
	}

	s.Saved(s.Do("POST", at, s.Form(at, super).With("apiUrl", " https://api.test/ "), super))
	if u, err := apiurlv1.Base(s.App); err != nil || u != "https://api.test" {
		t.Fatalf("base %q, %v", u, err)
	}
	s.Page(at, super, 200, []string{`value="https://api.test"`}, nil)
}
