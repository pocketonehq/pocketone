package superdash_test

import (
	"encoding/json"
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
	page := s.Page(at, super, 200, []string{"__pbLogsCleanup__"}, []string{"Your app", "__p1_ext_"})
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
	inOrder(t, page, ">123<", "<td>Your app</td>", "Sync<br><small>__p1_ext_notes_sync__", "Every 5 minutes<br><small>*/5 * * * *", "<td>notes</td>", "Delete old logs", "__pbLogsCleanup__", "<td>PocketBase</td>")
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

// Cron expressions in words, and when they're due next, run in the app's JS engine.
func TestCronWords(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	s.Write("words/index.ts", `import { next, words } from '../crons/_private/cron'
export const get = (ctx) => ctx.res.json(ctx.req.query('e', { all: true }).map((e) => [words(e), next(e, new Date('2026-12-25T10:07:30Z'))?.toISOString().slice(0, 16) ?? '']))`)
	cases := [][3]string{
		{"* * * * *", "Every minute", "2026-12-25T10:08"},
		{"*/5 * * * *", "Every 5 minutes", "2026-12-25T10:10"},
		{"*/7 * * * *", "", "2026-12-25T10:14"},
		{"@hourly", "Every hour", "2026-12-25T11:00"},
		{"2 * * * *", "Every hour, 2 minutes past", "2026-12-25T11:02"},
		{"0 */6 * * *", "Every 6 hours", "2026-12-25T12:00"},
		{"17 3 * * *", "Every day at 03:17 UTC", "2026-12-26T03:17"},
		{"0 9,17 * * *", "Every day at 09:00 and 17:00 UTC", "2026-12-25T17:00"},
		{"0 0 * * 1,3", "Every Monday and Wednesday at 00:00 UTC", "2026-12-28T00:00"},
		{"30 2 * * 1-5", "Monday to Friday at 02:30 UTC", "2026-12-28T02:30"},
		{"@monthly", "On the 1st of every month at 00:00 UTC", "2027-01-01T00:00"},
		{"@yearly", "Every year on 1 January at 00:00 UTC", "2027-01-01T00:00"},
		{"0 0 13 * 5", "", "2027-08-13T00:00"}, // both have to match, unlike in other crons
		{"0 0 31 2 *", "", ""},                 // never
	}
	q := url.Values{}
	for _, c := range cases {
		q.Add("e", c[0])
	}
	var got [][2]string
	if err := json.Unmarshal([]byte(s.Body(s.Do("GET", "/_/words/?"+q.Encode(), nil, s.SignedIn(devusers.SuperuserEmail)))), &got); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got[i] != [2]string{c[1], c[2]} {
			t.Errorf("%s: %q, want %q", c[0], got[i], c[1:])
		}
	}
}
