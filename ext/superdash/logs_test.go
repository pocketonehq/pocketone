package superdash_test

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

func addLog(s *superdashtest.Site, created string, level int, message string, data map[string]any) *core.Log {
	s.T.Helper()
	at, err := types.ParseDateTime(created)
	if err != nil {
		s.T.Fatal(err)
	}
	l := &core.Log{Created: at, Level: level, Message: message, Data: types.JSONMap[any](data)}
	l.MarkAsNew()
	l.Id = core.GenerateDefaultRandomId()
	if err := s.App.AuxSave(l); err != nil {
		s.T.Fatal(err)
	}
	return l
}

func TestLogs(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/logs/"
	s.Page(at, super, 200, []string{"No logs found.", "The app keeps none"}, []string{"Show those too"})
	s.App.Settings().Logs.MaxDays = 1
	s.Page(at, super, 200, []string{"No logs found.", "Requests by superusers are left out.", `href="?superusers=1"`}, []string{`class="chart"`, "<table", `role="search"`})
	s.App.Settings().Logs.MaxDays = 0

	addLog(s, "2026-12-20 08:15:00.000Z", 0, "GET /by-super", map[string]any{"type": "request", "auth": "_superusers", "status": 200})
	addLog(s, "2026-12-20 08:30:00.000Z", 0, "GET /by-guest", map[string]any{"type": "request", "auth": "", "status": 200, "execTime": 1.5, "referer": "https://elsewhere.example/"})
	addLog(s, "2026-12-20 10:59:59.500Z", 4, "a <warning>", map[string]any{"who": "<me>", "error": "it <broke>"})
	addLog(s, "2026-12-21 10:00:00.000Z", 8, "an error", map[string]any{"code": 42})
	addLog(s, "2026-12-21 11:00:00.000Z", 5, "between levels", nil)

	page := s.Page(at, super, 200, []string{"4 entries.", "a &lt;warning&gt;", "who: &lt;me&gt;", "error: it &lt;broke&gt;", `<span class="level bad">ERROR</span>`, `<span class="level warn">WARN</span>`, `<span class="level">INFO</span>`, `<span class="level warn">5</span>`,
		"200 · 1.5 ms · referer: https://elsewhere.example/", "2026-12-20 08:30:00", `<title>2026-12-20 09:00: 0 logs</title>`, `<title>2026-12-20 10:00: 1 log</title>`},
		[]string{"by-super", "<warning>", "<me>", "<broke>"})
	inOrder(t, page, "between levels</a>", "an error</a>", "by-guest</a>")
	if n := strings.Count(page, `class="bar" x=`); n != 28 {
		t.Errorf("%d bars, want one for each of 28 hours", n)
	}

	q := func(pairs ...string) string {
		v := url.Values{}
		for i := 0; i < len(pairs); i += 2 {
			v.Set(pairs[i], pairs[i+1])
		}
		return at + "?" + v.Encode()
	}
	check(s,
		want{q("level", "4"), super, 200, []string{"3 entries.", `<option value="4" selected>`}, []string{"by-guest"}},
		want{q("q", "warning"), super, 200, []string{"1 entry.", "&lt;warning&gt;", ">Clear</a>"}, []string{"an error</a>"}},
		want{q("q", "data.code = 42"), super, 200, []string{"1 entry.", "an error</a>"}, []string{"by-guest"}},
		want{q("q", "nothing like it"), super, 200, []string{"No logs found.", ">Clear</a>"}, nil},
		want{q("q", `nope = "<x>"`), super, 400, []string{`role="alert"`, `value="nope = &#34;&lt;x&gt;&#34;"`}, []string{"No logs found."}},
		want{q("from", "2026-12-20T09:00", "to", "2026-12-21T10:00"), super, 200, []string{"2 entries.", "Show all times", `value="2026-12-20T09:00"`}, []string{"by-guest", "between levels"}},
		want{q("from", "junk", "to", `"||1=1`), super, 200, []string{"4 entries."}, []string{"Show all times"}},
	)

	// a bar leads to its hour, with the chart of that day around it
	bar := regexp.MustCompile(`<a href="([^"]+)"><g[^>]*><title>2026-12-20 10:00:`).FindStringSubmatch(page)
	if bar == nil {
		t.Fatalf("no link on the bar:\n%s", page)
	}
	s.Page(at+html.UnescapeString(bar[1]), super, 200, []string{"1 entry.", "a &lt;warning&gt;</a>", "2026-12-20 08:00: 1 log",
		`<g class="in" data-from="2026-12-20T10:00" data-to="2026-12-20T10:59"><title>2026-12-20 10:00: 1 log`,
		"from=2026-12-20T09%3A00", "to=2026-12-20T09%3A59", "Earlier</a>"}, []string{"by-guest</a>", "2026-12-21 10:00: ", `<g class="in" data-from="2026-12-20T09`})

	// a time that was asked for is drawn whole, and can be moved by its own length and reset, also when it's empty
	zoomed := q("from", "2026-12-20T09:00", "to", "2026-12-20T14:59", "level", "4", "page", "3")
	page = s.Page(zoomed, super, 200, []string{"2026-12-20 09:00: 0 logs", "2026-12-20 14:00: 0 logs", "Show all times",
		"from=2026-12-20T03%3A00", "to=2026-12-20T08%3A59", "Earlier</a>", "from=2026-12-20T15%3A00", "to=2026-12-20T20%3A59", "Later</a>"}, []string{`class="in"`})
	if n := strings.Count(page, `class="bar" x=`); n != 6 {
		t.Errorf("%d bars, want 6", n)
	}
	s.Page(q("from", "2020-01-01T00:00", "to", "2020-01-01T05:59"), super, 200, []string{`class="chart"`, "No logs found.", "Earlier</a>", "Later</a>"}, nil)
	s.Page(q("from", "1000-01-01T00:00", "to", "2999-01-01T00:00"), super, 200, []string{"4 entries.", "Earlier</a>", "2026-12-20 09:00: 0 logs"}, []string{"Later</a>"})
	s.Page(q("from", "2026-12-21T00:00", "to", "2026-12-20T00:00"), super, 200, []string{"No logs found."}, []string{`class="chart"`, "Earlier</a>", "Later</a>"})
	s.Page(q("from", "2026-12-21T00:00"), super, 200, []string{"2 entries.", `class="chart"`}, []string{"Earlier</a>", "Later</a>"})

	// what words.js reads: a search that worked is kept, one that didn't isn't
	s.Page(q("q", "data.code = 42"), super, 200, []string{`data-words="log"`, `data-key="pbLogsSearchHistory" data-search="data.code = 42"`, "/_/collections/words."}, nil)
	s.Page(q("q", "nope = 1"), super, 400, []string{`data-key="pbLogsSearchHistory" data-search=""`}, nil)

	// superusers' requests: a choice that's remembered
	res := s.Do("GET", q("superusers", "1"), nil, super)
	if page := s.Body(res); !strings.Contains(page, "by-super") || !strings.Contains(page, "5 entries.") {
		t.Errorf("superusers' requests are left out:\n%s", page)
	}
	after := superdashtest.After(super, res)
	check(s, want{at, after, 200, []string{"by-super", `<option value="1" selected>`}, nil}, want{q("superusers", "0"), after, 200, nil, []string{"by-super"}})

	// far apart: a bar for every day
	addLog(s, "2026-11-20 08:00:00.000Z", 0, "long ago", nil)
	s.Page(at, super, 200, []string{"<title>2026-12-20: 2 logs</title>", "<title>2026-12-01: 0 logs</title>", "from=2026-12-20T00%3A00&amp;to=2026-12-20T23%3A59"}, nil)

	user := s.SignedIn(devusers.UserEmail)
	for _, p := range []string{"", "settings", "delete", "download?id=x", "x"} {
		if res := s.Do("GET", at+p, nil, user); res.StatusCode != 404 {
			t.Errorf("%s for a user: %d", p, res.StatusCode)
		}
	}
}

func TestLogPages(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	start := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	for i := range 120 {
		addLog(s, start.Add(time.Duration(i)*time.Minute).Format(types.DefaultDateLayout), 0, fmt.Sprintf("entry %03d.", i), nil)
	}
	next := regexp.MustCompile(`<a href="([^"]+)" rel="next">`)
	page := s.Page("/_/logs/", super, 200, []string{"entry 119.", "entry 070.", "120 entries."}, []string{"entry 069.", `rel="prev"`})
	addLog(s, "2026-12-20 23:00:00.000Z", 0, "newer than page 1", nil)
	for i, want := range [][2]string{{"entry 069.", "entry 020."}, {"entry 019.", "entry 000."}} {
		m := next.FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("no next page after %d", i+1)
		}
		page = s.Page("/_/logs/"+html.UnescapeString(m[1]), super, 200, []string{want[0], want[1], `rel="prev"`}, []string{"newer than page 1", "entry 070."})
	}
	if next.MatchString(page) {
		t.Error("the last page has a next one")
	}
}

func TestLogEntry(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	a := addLog(s, "2026-12-20 08:15:00.123Z", 8, "it's <bad>", map[string]any{"zeta": map[string]any{"deep": "<i>"}, "error": "<oops>", "status": 500, "empty": "", "no": false})
	b := addLog(s, "2026-12-21 08:15:00.000Z", 0, "fine", nil)
	page := s.Page("/_/logs/"+a.Id, super, 200, []string{"ERROR (8)", "2026-12-20 08:15:00.123Z", "it&#39;s &lt;bad&gt;", "&#34;deep&#34;: &#34;&lt;i&gt;&#34;", "<dd>false <button", "N/A",
		`<h1>it&#39;s &lt;bad&gt;</h1>`, `data-copy-from="json"`, `<div role="alert">&lt;oops&gt;`, `href="/_/logs/download?id=` + a.Id}, []string{"<bad>", "<i>", "<oops>"})
	inOrder(t, page, "data.status", "data.error", "data.zeta")
	s.Page("/_/logs/nope", super, 404, nil, nil)

	download := func(ids ...string) (string, string) {
		res := s.Do("GET", "/_/logs/download?"+url.Values{"id": ids}.Encode(), nil, super)
		return res.Header.Get("Content-Disposition"), s.Body(res)
	}
	name, text := download(a.Id)
	var one core.Log
	if err := json.Unmarshal([]byte(text), &one); err != nil || one.Id != a.Id || one.Message != a.Message || name != `attachment; filename="log_20261220T081500123Z.json"` {
		t.Errorf("one: %v %s\n%s", err, name, text)
	}
	name, text = download(a.Id, b.Id)
	var both []core.Log
	if err := json.Unmarshal([]byte(text), &both); err != nil || len(both) != 2 || both[0].Id != b.Id ||
		name != `attachment; filename="2_logs_20261220T081500123Z_to_20261221T081500000Z.json"` {
		t.Errorf("two: %v %s\n%s", err, name, text)
	}
	s.Page("/_/logs/download", super, 400, nil, nil)
	s.Page("/_/logs/download?id=nope", super, 404, nil, nil)
}

func TestLogSettings(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/logs/settings"
	page := s.Refused(s.Do("POST", at, s.Form(at, super).With("logs.maxDays", "-3"), super), `id="logs.maxDays-error"`)
	if !strings.Contains(page, `value="-3"`) {
		t.Errorf("what was typed is gone:\n%s", page)
	}
	f := s.Form(at, super)
	f.Values.Del("logs.logIP")
	s.Saved(s.Do("POST", at, f.With("logs.maxDays", "9", "logs.minLevel", "-4", "logs.maxDataSize", "2048", "logs.logAuthId", "on"), super))
	if now := s.App.Settings().Logs; now.MaxDays != 9 || now.MinLevel != -4 || now.MaxDataSize != 2048 || now.LogIP || !now.LogAuthId {
		t.Errorf("saved %+v", now)
	}

	addLog(s, "2026-12-20 08:15:00.000Z", 0, "one", nil)
	s.Page("/_/logs/delete", super, 200, []string{"Delete all logs (", "be undone"}, nil)
	s.Saved(s.Do("POST", "/_/logs/delete", url.Values{}, super))
	if logs := s.Page("/_/logs/?superusers=1", super, 200, nil, nil); strings.Contains(logs, ">one</a>") {
		t.Error("the logs are still there")
	}
}
