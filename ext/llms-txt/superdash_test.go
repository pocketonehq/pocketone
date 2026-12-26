package llmstxt_test

import (
	"net/http"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	llmstxtv1 "pocketone.dev/ext/contracts/llmstxt/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	llmstxt "pocketone.dev/ext/llms-txt"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSuperdash(t *testing.T) {
	const at = "/_/llms-txt/"
	s := superdashtest.New(t, nil, kv.New(), settings.New(), llmstxt.New())
	s.App.Settings().Meta.AppName = "Acme Notes"
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page(at, super, 200, []string{`<textarea id="preamble"`, `href="/llms.txt" target="_blank"`, "<pre tabindex=\"0\"># Acme Notes\n</pre>"}, []string{"the start of it"})
	s.Page(at, s.SignedIn(devusers.UserEmail), 404, nil, []string{"preamble"})
	if res := s.Do("GET", "/api/_ext/llms-txt/file", nil, nil); res.StatusCode != 401 {
		t.Errorf("a guest's preview: %d", res.StatusCode)
	}

	s.Saved(s.Do("POST", at, s.Form(at, super).With("preamble", "> Notes for <b>teams</b>.\r\n\r\nTwo."), super))
	if got, err := llmstxt.LoadSettings(s.App); err != nil || got.Preamble != "> Notes for <b>teams</b>.\n\nTwo." {
		t.Fatalf("saved %+v, %v", got, err)
	}
	s.Page(at, super, 200, []string{"<pre tabindex=\"0\"># Acme Notes\n\n&gt; Notes for &lt;b&gt;teams&lt;/b&gt;.\n\nTwo.\n</pre>"}, []string{"<b>teams"})

	old := s.Form(at, super)
	s.Saved(s.Do("POST", at, s.Form(at, super).With("preamble", "theirs"), super))
	page := s.Refused(s.Do("POST", at, old.With("preamble", "mine"), super), "Someone else changed this")
	if f := superdashtest.ReadForm(t, page); f.Values.Get("preamble") != "mine" {
		t.Errorf("what was typed is gone: %v", f.Values)
	}

	llmstxtv1.Add(s.App, llmstxtv1.Section{Heading: "Long", Content: strings.Repeat("a line\n", 5000)})
	s.Page(at, super, 200, []string{"This is the start of it."}, nil)
}

// The page shows the app's own file when it has one.
func TestSuperdashOwnFile(t *testing.T) {
	s := superdashtest.New(t, nil, kv.New(), settings.New(), llmstxt.New(), route{"/llms.txt", "my own file"})
	s.Page("/_/llms-txt/", s.SignedIn(devusers.SuperuserEmail), 200, []string{"<pre tabindex=\"0\">my own file</pre>"}, nil)
}

// route is an app that serves a file of its own.
type route struct{ path, text string }

func (route) Name() string { return "own-file" }

func (r route) Register(app core.App, _ extkit.Config) error {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET(r.path, func(e *core.RequestEvent) error { return e.String(http.StatusOK, r.text) })
		return se.Next()
	})
	return nil
}
