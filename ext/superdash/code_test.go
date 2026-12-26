package superdash_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

// The parts of code that get a color, run in the app's JS engine.
func TestCodeParts(t *testing.T) {
	t.Parallel()
	script, err := os.ReadFile("pages/code.js")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ Lang, Text, Want string }{
		{"sql", `SELECT a1, "from" FROM t WHERE n='it''s' and x > 1.5e3 -- 'hi'`, `keyword:SELECT keyword:FROM keyword:WHERE string:'it' string:'s' keyword:and number:1.5e3 comment:-- 'hi'`},
		{"sql", "[select] `from` /* a\n'b' */ 'open\nselect", "comment:/* a\n'b' */ string:'open\nselect"},
		{"filter", `@request.auth.id != "" && title ?~ 'a\'b' || geoDistance(at.lon, 12) >= 2 // true`, `name:@request.auth.id keyword:!= string:"" keyword:&& keyword:?~ string:'a\'b' keyword:|| keyword:geoDistance number:12 keyword:>= number:2 comment:// true`},
		{"filter", `done = true && truest = "open\`, `keyword:= keyword:true keyword:&& keyword:= string:"open\`},
		{"json", `{"a\"b" : [-2.5e+3, true, null, "x: y"], "open`, `name:"a\"b" number:-2.5e+3 keyword:true keyword:null string:"x: y" string:"open`},
		{"html", `<!-- <b> --><a href="{APP_URL}/x>y">Hi {RECORD:name} &amp; 1 < 2</a><br/>`, `comment:<!-- <b> --> name:<a string:" keyword:{APP_URL} string:/x>y" name:> keyword:{RECORD:name} number:&amp; name:</a name:> name:<br name:/>`},
		{"html", `<script>alert("x")</script>`, `name:<script name:> name:</script name:>`},
		{"json", "", ""},
	}
	// what's left open, or almost something, over and over: no text is lost
	for _, lang := range []string{"sql", "filter", "json", "html"} {
		for _, s := range []string{`"\`, `"`, `'`, "[", "/*", `<a "`, "<!--", "{A", `"a" `} {
			cases = append(cases, struct{ Lang, Text, Want string }{lang, strings.Repeat(s, 500/len(s)), "*"})
		}
	}
	in, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	s := superdashtest.New(t, nil)
	s.Write("parts/index.ts", string(script)+"\nexport const get = (ctx) => ctx.res.json("+string(in)+".map((c) => codeParts(c.Text, c.Lang)))")
	var out [][][2]string
	if err := json.Unmarshal([]byte(s.Body(s.Do("GET", "/_/parts/", nil, s.SignedIn(devusers.SuperuserEmail)))), &out); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		var all strings.Builder
		var colored []string
		for _, p := range out[i] {
			all.WriteString(p[1])
			if p[0] != "" {
				colored = append(colored, p[0]+":"+p[1])
			}
		}
		if all.String() != c.Text {
			t.Errorf("%s: %.80q became %.80q", c.Lang, c.Text, all.String())
		}
		if got := strings.Join(colored, " "); c.Want != "*" && got != c.Want {
			t.Errorf("%s: %s\n got %s\nwant %s", c.Lang, c.Text, got, c.Want)
		}
	}
}

func TestCodePages(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	c.AddIndex("idx_title", false, "title", "")
	if err := s.App.Save(c); err != nil {
		t.Fatal(err)
	}
	v := core.NewViewCollection("seen")
	v.ViewQuery = "SELECT id, html FROM things"
	if err := s.App.Save(v); err != nil {
		t.Fatal(err)
	}
	rec := s.Add("things", map[string]any{"title": "One", "html": "<p>a</p>", "extra": `{"a":"</pre><b>"}`})
	super := s.SignedIn(devusers.SuperuserEmail)
	const sql, filter, asJSON, html = `data-code="sql"`, `data-code="filter"`, `data-code="json"`, `data-code="html"`
	for at, has := range map[string][]string{
		"/_/sql/": {sql}, "/_/schema/export/import": {asJSON}, "/_/collections/new-collection": {sql},
		"/_/collections/seen/schema": {sql}, "/_/collections/seen/json": {asJSON}, "/_/collections/seen/records/" + rec.Id: {html, asJSON},
		"/_/collections/things/rules": {filter}, "/_/collections/things/new-index": {sql}, "/_/collections/things/indexes/idx_title": {sql},
		"/_/collections/things/new": {asJSON, html}, "/_/collections/things/records/" + rec.Id: {asJSON, html, `&lt;/pre&gt;&lt;b&gt;`},
		"/_/collections/users/sign-in": {filter}, "/_/collections/users/sign-in/emails/otp": {html},
	} {
		s.Page(at, super, 200, append(has, `src="/_/code.`, `href="/_/code.`), nil)
	}
	s.Page("/_/collections/things", super, 200, nil, []string{"/_/code."})
}

// OAuth2 that's on with no provider shows in the list of collections.
func TestNoProviders(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	const warning = `href="/_/collections/users/sign-in"><span class="badge warn">OAuth2 is on without a provider</span></a>`
	for _, c := range []struct {
		on        bool
		providers []core.OAuth2ProviderConfig
		warned    bool
	}{{false, nil, false}, {true, nil, true}, {true, []core.OAuth2ProviderConfig{{Name: "github", ClientId: "id", ClientSecret: "secret"}}, false}} {
		u := s.Collection("users")
		u.OAuth2.Enabled, u.OAuth2.Providers = c.on, c.providers
		if err := s.App.Save(u); err != nil {
			t.Fatal(err)
		}
		if page := s.Page("/_/collections/", super, 200, nil, nil); strings.Contains(page, warning) != c.warned {
			t.Errorf("on %v with %d providers:\n%s", c.on, len(c.providers), page)
		}
	}
}

// What a JSON field's settings say about text is what PocketBase does.
func TestFieldNotes(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	c := everyField(s)
	super := s.SignedIn(devusers.SuperuserEmail)
	at := func(name string) string { return "/_/collections/things/fields/" + c.Fields.GetByName(name).GetId() }
	check(s, want{at("extra"), super, 200, []string{"How text is converted", "<code>true, false, null</code>", "<code>{&#34;a&#34;:1}</code>"}, []string{"100x50t"}},
		want{at("photo"), super, 200, []string{"<code>100x50</code>", "<code>100x50t</code>", "<code>100x50b</code>", "<code>100x50f</code>", "<code>0x50</code>", "<code>100x0</code>"}, []string{"How text is converted"}},
		want{at("title"), super, 200, nil, []string{"How text is converted", "100x50t"}})
	for text, stored := range map[string]string{
		"true": "true", "false": "false", "null": "null", "12.5": "12.5", "[1,2,3]": "[1,2,3]", `{"a":1}`: `{"a":1}`, `"12.5"`: `"12.5"`,
		"": `""`, "hello": `"hello"`, "12 apples": `"12 apples"`, "[1,": `"[1,"`, `{"data": "12.5"}`: `{"data": "12.5"}`,
	} {
		r := core.NewRecord(c)
		r.Set("extra", text)
		if got := r.GetRaw("extra").(types.JSONRaw).String(); got != stored {
			t.Errorf("%q is stored as %s, want %s", text, got, stored)
		}
	}
}
