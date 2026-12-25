package access_test

import (
	"testing"

	"pocketone.dev/ext/access"
	accessv1 "pocketone.dev/ext/contracts/access/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestSuperdash(t *testing.T) {
	const page = "/_/access/"
	s := superdashtest.New(t, nil, settings.New(), kv.New(), access.New())
	accessv1.AddDefault(s.App, "billing", accessv1.Default{Name: "owners", Who: "users", Grant: []string{"billing"}, Description: "Owners <manage> their own."})
	super := s.SignedIn(devusers.SuperuserEmail)
	rows := func() map[string]accessv1.Row {
		t.Helper()
		policy, _ := accessv1.Contract.Of(s.App)
		all, err := policy.Rows(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]accessv1.Row{}
		for _, r := range all {
			out[r.ID] = r
		}
		return out
	}

	s.Page(page, super, 200, []string{"Superusers can always do everything", "users =&gt; billing", "Owners &lt;manage&gt; their own. From the billing extension.", "More rows"}, []string{"isn't built yet", "<manage>"})
	const line = "users where verified = true => billing:refunds, billing:read@all"
	form := s.Form(page, super).With("rows", line)
	form.Del("row:billing.owners") // unticked
	s.Saved(s.Do("POST", page, form, super))
	got := rows()
	if got["billing.owners"].Enabled || got["settings.1"].Where != "verified = true" || len(got["settings.1"].Grant) != 2 {
		t.Fatalf("saved %+v", got)
	}

	const bad = "nobody => <b>billing"
	again := s.Refused(s.Do("POST", page, s.Form(page, super).With("rows", bad), super), "nobody")
	if typed := superdashtest.ReadForm(t, again).Values.Get("rows"); typed != bad {
		t.Fatalf("typed %q, shown %q", bad, typed)
	}
	if len(rows()) != len(got) {
		t.Fatal("a refused row was saved")
	}
	s.Page(page, s.SignedIn(devusers.UserEmail), 404, nil, nil)
}
