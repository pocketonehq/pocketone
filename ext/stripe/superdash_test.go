package stripe_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/billing"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/stripe"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSuperdash(t *testing.T) {
	const at, goodKey, badKey, hook = "/_/stripe/", "sk_test_good", "sk_test_bad", "whsec_x1"
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+goodKey {
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"error":{"type":"x","message":"nope"}}`)
			return
		}
		io.WriteString(w, `{"data":[]}`)
	}))
	t.Cleanup(api.Close)
	s := superdashtest.New(t, nil, kv.New(), settings.New(), billing.New(billing.Config{}),
		stripe.New(stripe.Config{APIBase: api.URL, HTTPClient: api.Client()}))
	// the test app has started already; this runs the extensions' migrations
	if err := s.App.OnBootstrap().Trigger(&core.BootstrapEvent{App: s.App}, func(*core.BootstrapEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	super := s.SignedIn(devusers.SuperuserEmail)
	saved := func() stripe.Settings {
		t.Helper()
		var got stripe.Settings
		if _, err := kvv1.GetObject(s.App, "_stripe/settings", &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	s.Page(at, super, 200, []string{"Webhook URL:", `<a href="/_/billing/settings">Billing settings</a>`, "/api/_c/billing/v1/webhook?provider=stripe", `value="test" data-stay`, stripe.Events[0]}, nil)
	s.Page(at, s.SignedIn(devusers.UserEmail), 404, nil, []string{"Webhook URL"})

	// Test checks what's typed, and saves nothing
	s.Page(at, super, 200, nil, []string{"It works."})
	for key, says := range map[string]string{goodKey: "It works.", badKey: "nope"} {
		res := s.Do("POST", at, s.Form(at, super).With("secretKey", key, "action", "test"), super)
		has(t, s.Body(res), says, key)
	}
	if got := saved(); got.SecretKey != "" {
		t.Fatalf("Test saved %+v", got)
	}

	page := s.Refused(s.Do("POST", at, s.Form(at, super).With("secretKey", "wrong_key"), super), "starts with sk_ or rk_")
	has(t, page, `role="alert"`, "wrong_key")

	s.Saved(s.Do("POST", at, s.Form(at, super).With("secretKey", goodKey, "webhookSecret", hook), super))
	if got := saved(); got.SecretKey != goodKey || got.WebhookSecret != hook || !got.ManagedPayments {
		t.Fatalf("saved %+v", got)
	}
	s.Page(at, super, 200, []string{"Set. Type to replace it.", "Remove the saved one. Without it, checkouts stop"}, []string{goodKey, hook})

	// left empty, a secret stays; ticked, it goes
	s.Saved(s.Do("POST", at, s.Form(at, super).With("remove.webhookSecret", "on"), super))
	if got := saved(); got.SecretKey != goodKey || got.WebhookSecret != "" {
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
