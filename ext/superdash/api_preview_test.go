package superdash_test

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

const apiPreview = "/_/api-preview/"

var (
	callLink = regexp.MustCompile(`<li><a href="(/_/api-preview/[^"]+)"`)
	markup   = regexp.MustCompile(`<[^>]*>`)
	answers  = regexp.MustCompile(`(?s)<summary><span class="badge \w+">(\d+)</span></summary>\s*<div class="codebox"><pre[^>]*>(.*?)</pre>`)
)

// text is a page as someone reads it.
func text(page string) string { return html.UnescapeString(markup.ReplaceAllString(page, "")) }

func TestAPIPreview(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	things := everyField(s)
	things.ListRule, things.ViewRule = types.Pointer(""), types.Pointer("title != '<b>'")
	things.Fields.GetByName("one").(*core.SelectField).Values = []string{"</pre><script>", "b"}
	if err := s.App.Save(things); err != nil {
		t.Fatal(err)
	}
	s.App.Settings().Batch.Enabled = false
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	const at = apiPreview + "things"

	check(s,
		want{apiPreview, user, 404, nil, []string{"things"}},
		want{at, user, 404, nil, nil},
		want{at + "/list", user, 404, nil, []string{"getList"}},
		want{apiPreview + "nope", super, 404, nil, nil},
		want{apiPreview + "nope/list", super, 404, nil, nil},
		want{at + "/nope", super, 404, nil, nil},
		want{at + "/auth-refresh", super, 404, nil, nil},
		want{at + "/list", super, 200, []string{`aria-current="page">API</a>`, `<h2 class="call">List and search</h2>`, "Anyone, signed in or not.", "@rowid", `data-copy-from="code"`, "&#34;totalItems&#34;", `aria-current="page">List and search</a>`, `href="/_/api-preview/things/list?code=dart">Dart</a>`, `href="/_/api-preview/things/list?code=curl">curl</a>`}, []string{"superuser's token", `<summary><span class="badge warn">403`}},
		want{at + "/view", super, 200, []string{"anyone else when this is true:", "title != &#39;&lt;b&gt;&#39;"}, []string{"'<b>'"}},
		want{at + "/create", super, 200, []string{"Superusers only.", "superuser&#39;s token", `<summary><span class="badge warn">403`, "What it&#39;s &lt;called&gt;"}, []string{"</pre><script>", "requestVerification"}},
		want{at + "/create?code=dart", super, 200, []string{`href="/_/api-preview/things/view?code=dart"`, "&lt;String, dynamic&gt;"}, []string{"new File("}},
		want{at + "/batch", super, 200, []string{"<strong>off</strong>"}, nil},
	)
	if to := s.Do("GET", apiPreview, nil, super).Header.Get("Location"); to != "/_/collections/" {
		t.Errorf("the address without a collection goes to %q", to)
	}
	if to := s.Do("GET", at+"?code=curl", nil, super).Header.Get("Location"); to != at+"/list?code=curl" {
		t.Errorf("a collection's address goes to %q", to)
	}

	page := text(s.Page(at+"/create", super, 200, nil, nil))
	for _, w := range []string{
		"new PocketBase('http://example.com')", "pb.collection('things').create(body)", `"photo": new File([...], 'test1.txt')`, `"tags": [`, `"pin": "123456789"`,
		"title (required)", "code (optional)", "POST /api/collections/things/records", `"collectionName": "things"`, `"photo": "test1_`,
	} {
		if !strings.Contains(page, w) {
			t.Errorf("create lacks %q in\n%s", w, page)
		}
	}
	if strings.Contains(page, "margin") {
		t.Error("shows a hidden field")
	}

	// every call of every kind of collection, in every language
	for _, c := range []string{"things", "users", "_superusers", "view1"} {
		_, calls, _ := strings.Cut(s.Page(apiPreview+c+"/list", super, 200, nil, nil), `aria-label="Calls"`)
		links := callLink.FindAllStringSubmatch(calls, -1)
		for _, l := range links {
			for _, code := range []string{"js", "dart", "curl"} {
				page := s.Page(strings.Split(l[1], "?")[0]+"?code="+code, super, 200, []string{"http://example.com"}, []string{"undefined", "[object ", "⟦"})
				for _, a := range answers.FindAllStringSubmatch(page, -1) {
					if !json.Valid([]byte(text(a[2]))) {
						t.Errorf("%s: %s isn't JSON:\n%s", l[1], a[1], a[2])
					}
				}
			}
		}
		if n := map[string]int{"things": 7, "view1": 2}[c]; n > 0 && len(links) != n {
			t.Errorf("%s has %d links", c, len(links))
		}
	}
	check(s, want{apiPreview + "view1/list", super, 200, nil, []string{"@rowid", "Create", "Realtime"}},
		want{apiPreview + "_superusers/list", super, 200, []string{"Impersonate"}, []string{"OAuth2", "Verify an email", "Change an email"}})

	// only what the collection has on
	users := s.Collection("users")
	users.OTP.Enabled, users.OAuth2.Enabled, users.PasswordAuth.Enabled = false, false, true
	users.AuthRule = types.Pointer("verified = true")
	if err := s.App.Save(users); err != nil {
		t.Fatal(err)
	}
	const of = apiPreview + "users/"
	check(s,
		want{of + "list", super, 200, []string{"(OTP) (off)", "OAuth2 (off)", "password-reset"}, []string{"users/auth-with-otp", "users/auth-with-oauth2"}},
		want{of + "auth-with-otp", super, 404, nil, nil},
		want{of + "auth-with-password", super, 200, []string{"accounts this is true for:", "verified = true", "identityField"}, nil},
		want{of + "auth-methods", super, 200, []string{"identityFields"}, nil},
		want{of + "update", super, 200, []string{"oldPassword", "ends every token"}, []string{"tokenKey"}},
	)
}

// The refusals the pages show are what the API answers.
func TestAPIPreviewRefusals(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	everyField(s)
	super := s.SignedIn(devusers.SuperuserEmail)
	token := func(collection, email string) string {
		rec, err := s.App.FindAuthRecordByEmail(collection, email)
		if err != nil {
			t.Fatal(err)
		}
		token, err := rec.NewAuthToken()
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	admin, user := token("_superusers", devusers.SuperuserEmail), token("users", devusers.UserEmail)
	for _, c := range []struct{ page, method, path, body, token string }{
		{"things/list", "GET", "things/records", "", ""},
		{"things/list", "GET", "things/records?filter=nope", "", admin},
		{"things/view", "GET", "things/records/nope", "", admin},
		{"things/create", "POST", "things/records", "{}", admin},
		{"things/create", "POST", "things/records", "{}", ""},
		{"things/delete", "DELETE", "things/records/nope", "", admin},
		{"users/auth-with-password", "POST", "users/auth-with-password", `{"identity":"a@example.com","password":"nope"}`, ""},
		{"users/auth-with-otp", "POST", "users/request-otp", `{"email":"nope"}`, ""},
		{"users/auth-with-otp", "POST", "users/auth-with-otp", `{"password":"1"}`, ""},
		{"users/auth-refresh", "POST", "users/auth-refresh", "", ""},
		{"users/auth-refresh", "POST", "users/auth-refresh", "", admin},
		{"users/verification", "POST", "users/request-verification", "{}", ""},
		{"users/verification", "POST", "users/confirm-verification", "{}", ""},
		{"users/password-reset", "POST", "users/request-password-reset", "{}", ""},
		{"users/email-change", "POST", "users/request-email-change", "{}", user},
		{"users/impersonate", "POST", "users/impersonate/nope", "{}", user},
		{"users/impersonate", "POST", "users/impersonate/nope", "{}", admin},
	} {
		req := httptest.NewRequest(c.method, "/api/collections/"+c.path, strings.NewReader(c.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", c.token)
		rec := httptest.NewRecorder()
		s.Handler.ServeHTTP(rec, req)
		var got struct {
			Message string
			Data    map[string]struct{ Code, Message string }
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code < http.StatusBadRequest {
			t.Errorf("%s %s: %d %s", c.method, c.path, rec.Code, rec.Body)
			continue
		}
		found := false
		for _, a := range answers.FindAllStringSubmatch(s.Page(apiPreview+c.page, super, 200, nil, nil), -1) {
			shown := text(a[2])
			ok := a[1] == strconv.Itoa(rec.Code) && strings.Contains(shown, strconv.Quote(got.Message))
			for field, e := range got.Data {
				if strings.Contains(shown, `"`+field+`"`) {
					ok = ok && strings.Contains(shown, strconv.Quote(e.Code)) && strings.Contains(shown, strconv.Quote(e.Message))
				}
			}
			found = found || ok
		}
		if !found {
			t.Errorf("%s doesn't show what %s %s answers: %d %s", c.page, c.method, c.path, rec.Code, rec.Body)
		}
	}
}
