package superdash_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

func TestCrons(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	const at = "/_/crons/"
	page := s.Page(at, super, 200, []string{"__pbLogsCleanup__"}, []string{"app&#39;s jobs", "Extensions"})
	if strings.Contains(page, `role="alert"`) {
		t.Error("an alert")
	}
	ran := make(chan string, 9)
	for _, id := range []string{"<b>", "123", "__p1_ext_notes_sync__"} {
		if err := s.App.Cron().Add(id, "*/5 * * * *", func() { ran <- id }); err != nil {
			t.Fatal(err)
		}
	}
	page = s.Page(at, super, 200, []string{"*/5 * * * *", `value="&lt;b&gt;"`}, []string{"<b>"})
	inOrder(t, page, "app&#39;s jobs", ">123<", "Extensions&#39; jobs", "__p1_ext_notes_sync__", "PocketBase&#39;s jobs", "__pbLogsCleanup__")
	for _, id := range []string{"<b>", "123"} {
		res := s.Do("POST", at, url.Values{"id": {id}}, super)
		s.Saved(res)
		select {
		case got := <-ran:
			if got != id {
				t.Errorf("ran %q, not %q", got, id)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("%q didn't run", id)
		}
		if id == "123" {
			s.Page(at, superdashtest.After(super, res), 200, []string{"Started 123."}, nil)
		}
	}
	s.Refused(s.Do("POST", at, url.Values{"id": {"nope"}}, super), "Missing or invalid cron job")
	if res := s.Do("POST", at, url.Values{"id": {"123"}}, user); res.StatusCode != 404 || len(ran) > 0 {
		t.Errorf("a user ran a job: %d", res.StatusCode)
	}
}
