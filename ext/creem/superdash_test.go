package creem_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/billing"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	"pocketone.dev/ext/creem"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSuperdash(t *testing.T) {
	const at, goodKey, badKey, hook = "/_/creem/", "creem_test_good", "creem_test_bad", "hook_x1"
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != ""+goodKey {
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"status":401,"error":"x","message":["nope"]}`)
			return
		}
		io.WriteString(w, `{"items":[]}`)
	}))
	t.Cleanup(api.Close)
	s := superdashtest.New(t, nil, kv.New(), settings.New(), billing.New(billing.Config{}),
		creem.New(creem.Config{APIBase: api.URL, HTTPClient: api.Client()}))
	// the test app has started already; this runs the extensions' migrations
	if err := s.App.OnBootstrap().Trigger(&core.BootstrapEvent{App: s.App}, func(*core.BootstrapEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	saved := func() creem.Settings {
		t.Helper()
		var got creem.Settings
		if _, err := kvv1.GetObject(s.App, "_creem/settings", &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	s.Page(at, super, 200, []string{"Webhook URL:", `<a href="/_/billing/settings">Billing settings</a>`, "/api/_c/billing/v1/webhook?provider=creem", `value="test" data-stay`, creem.Events[0]}, nil)
	s.Page(at, s.SignedIn(devusers.UserEmail), 404, nil, []string{"Webhook URL"})

	// Test checks what's typed, and saves nothing
	s.Page(at, super, 200, nil, []string{"It works."})
	for key, says := range map[string]string{goodKey: "It works.", badKey: "nope"} {
		res := s.Do("POST", at, s.Form(at, super).With("apiKey", key, "action", "test"), super)
		has(t, s.Body(res), says, key)
	}
	if got := saved(); got.APIKey != "" {
		t.Fatalf("Test saved %+v", got)
	}

	page := s.Refused(s.Do("POST", at, s.Form(at, super).With("apiKey", "wrong_key"), super), "starts with creem_")
	has(t, page, `role="alert"`, "wrong_key")

	s.Saved(s.Do("POST", at, s.Form(at, super).With("apiKey", goodKey, "webhookSecret", hook), super))
	if got := saved(); got.APIKey != goodKey || got.WebhookSecret != hook {
		t.Fatalf("saved %+v", got)
	}
	s.Page(at, super, 200, []string{"Set. Type to replace it.", "Remove the saved one. Without it, checkouts stop"}, []string{goodKey, hook})

	// left empty, a secret stays; ticked, it goes
	s.Saved(s.Do("POST", at, s.Form(at, super).With("remove.webhookSecret", "on"), super))
	if got := saved(); got.APIKey != goodKey || got.WebhookSecret != "" {
		t.Fatalf("saved %+v", got)
	}
}

// has checks what a page says, and that it doesn't have a secret.
func has(t *testing.T, page, says, secret string) {
	t.Helper()
	if !strings.Contains(page, says) || strings.Contains(page, secret) {
		t.Errorf("want %q and no %q in\n%s", says, secret, page)
	}
}
