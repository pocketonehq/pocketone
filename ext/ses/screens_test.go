package ses

import (
	"net/http"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
)

// The checklist's unpublished routes: superusers only, errors as extkit errors, and not a contract's.
func TestChecklistRoutes(t *testing.T) {
	factory := func(t testing.TB) *tests.TestApp {
		app, err := tests.NewTestApp()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), New(Config{})}, nil, nil); err != nil {
			t.Fatal(err)
		}
		return app
	}
	token := func() string {
		app := factory(t)
		defer app.Cleanup()
		su, err := app.FindAuthRecordByEmail(core.CollectionNameSuperusers, "test@example.com")
		if err != nil {
			t.Fatal(err)
		}
		tok, err := su.NewAuthToken()
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}()
	auth := map[string]string{"Authorization": token}
	for _, sc := range []tests.ApiScenario{
		{Name: "setup", Method: http.MethodGet, URL: "/api/_ext/ses/setup", Headers: auth, ExpectedStatus: 200,
			ExpectedContent: []string{`"id":"identity"`, `"endpoint":`}, TestAppFactory: factory},
		{Name: "setup as guest", Method: http.MethodGet, URL: "/api/_ext/ses/setup", ExpectedStatus: 401,
			ExpectedContent: []string{`"data":{}`}, TestAppFactory: factory},
		{Name: "tick", Method: http.MethodPost, URL: "/api/_ext/ses/tick", Headers: auth,
			Body: strings.NewReader(`{"step":"identity","done":true}`), ExpectedStatus: 200,
			ExpectedContent: []string{`"detail":"Ticked `}, TestAppFactory: factory},
		{Name: "tick an automatic step", Method: http.MethodPost, URL: "/api/_ext/ses/tick", Headers: auth,
			Body: strings.NewReader(`{"step":"smtp","done":true}`), ExpectedStatus: 400,
			ExpectedContent: []string{`"code":"bad_request"`, `isn't a step you tick`}, TestAppFactory: factory},
		{Name: "test without SES", Method: http.MethodPost, URL: "/api/_ext/ses/test", Headers: auth, ExpectedStatus: 400,
			ExpectedContent: []string{`doesn't send through SES yet`}, TestAppFactory: factory},
		{Name: "mail.feedback/v1 status, one entry per provider", Method: http.MethodGet, URL: "/api/_c/mail.feedback/v1/status",
			Headers: auth, ExpectedStatus: 200,
			ExpectedContent: []string{`"providers":[{"provider":"ses","result":{"carries":false`, `"summary":"Amazon SES`},
			TestAppFactory:  factory},
		{Name: "mail.feedback/v1 status as guest", Method: http.MethodGet, URL: "/api/_c/mail.feedback/v1/status",
			ExpectedStatus: 401, ExpectedContent: []string{`"unauthorized"`}, TestAppFactory: factory},
		{Name: "gone from the contract", Method: http.MethodGet, URL: "/api/_c/mail.feedback.ses/v1/setup", Headers: auth,
			ExpectedStatus: 404, ExpectedContent: []string{`"data":{}`}, TestAppFactory: factory},
	} {
		sc.Test(t)
	}
}

// Status is an MCP tool on every app that provides mail.feedback/v1, named for the contract.
func TestStatusIsATool(t *testing.T) {
	s, _ := setup(t)
	for _, tool := range extkit.ProvidedTools(s.app) {
		if tool.Contract == "mail.feedback/v1" && tool.Op == "status" && tool.ReadOnly {
			res, err := tool.Call(t.Context(), extkit.Internal, nil)
			if err != nil {
				t.Fatal(err)
			}
			f, ok := res.(extkit.Fanout[any])
			if !ok || len(f.Providers) != 1 || f.Providers[0].Provider != "ses" {
				t.Fatalf("result: %#v", res)
			}
			return
		}
	}
	t.Fatal("no mail.feedback/v1 status tool")
}
