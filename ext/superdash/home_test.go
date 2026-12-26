package superdash_test

import (
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

const homePath = "/_/"

// todos are the lines of the home page's list.
func todos(page string) []string {
	_, list, _ := strings.Cut(page, `<h2 id="todo">`)
	list, _, _ = strings.Cut(list, "</section>")
	var out []string
	for _, m := range regexp.MustCompile(`<a href="([^"]+)">`).FindAllStringSubmatch(list, -1) {
		out = append(out, html.UnescapeString(m[1]))
	}
	return out
}

func has(list []string, start string) bool {
	for _, s := range list {
		if strings.HasPrefix(s, start) {
			return true
		}
	}
	return false
}

func TestHome(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	set := s.App.Settings()
	set.Meta.AppName, set.Meta.AppURL = "Acme <1>", "http://localhost:8090"
	set.SMTP.Enabled, set.Backups.Cron = false, ""

	page := s.Page(homePath, super, 200, []string{"<h1>Welcome to Acme &lt;1&gt;</h1>", "Newest records", `<a href="/_/collections/users">users</a>`}, []string{"nothing here"})
	for _, to := range []string{"/_/application/", "/_/mail/", "/_/backups/settings"} {
		if !has(todos(page), to) {
			t.Errorf("no line that leads to %s: %v", to, todos(page))
		}
	}

	// on the developer's own computer the address is right
	local := func(r *http.Request) { super(r); r.Host = "127.0.0.1:8090" }
	if page := s.Body(s.Do("GET", homePath, nil, local)); has(todos(page), "/_/application/") {
		t.Error("asks for the app's address on localhost")
	}

	// a mail server without an address of one's own to send from
	set.SMTP.Enabled, set.Meta.SenderAddress = true, "support@example.com"
	s.Page(homePath, super, 200, []string{"Set the sender&#39;s address"}, []string{"Set up mail"})

	// all done: the list is gone
	set.Meta.AppURL, set.Meta.SenderAddress, set.Backups.Cron = "https://acme.test", "hi@acme.test", "0 0 * * *"
	s.Page(homePath, super, 200, nil, []string{`id="todo"`, "Last backup"})

	dir := filepath.Join(s.App.DataDir(), "backups")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.zip"), make([]byte, 2048), 0o644); err != nil {
		t.Fatal(err)
	}
	s.Page(homePath, super, 200, []string{"Last backup", "Just now", "2 KB"}, nil)
	set.Backups.S3.Enabled = true // elsewhere: not looked up
	s.Page(homePath, super, 200, nil, []string{"Last backup"})
}

func TestHomeRequests(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page(homePath, super, 200, nil, []string{"Last 24 hours"}) // the test app logs nothing
	s.App.Settings().Logs.MaxDays = 5
	s.Page(homePath, super, 200, []string{"No requests."}, []string{`class="day"`})

	now := time.Now().UTC().Format("2006-01-02 15:04:05.000Z")
	request := func(level, status int, auth string) {
		addLog(s, now, level, "GET /x", map[string]any{"type": "request", "auth": auth, "status": status})
	}
	request(0, 200, "")
	request(0, 200, "users")
	request(8, 404, "") // someone else's mistake
	request(0, 200, "_superusers")
	request(8, 500, "_superusers")
	addLog(s, "2020-01-01 00:00:00.000Z", 8, "long ago", nil)
	s.Page(homePath, super, 200, []string{"<strong>3</strong> requests", "<strong>0</strong> errors", "3 requests, 0 errors"}, []string{"Look at"})

	request(8, 500, "")
	addLog(s, now, 8, "a job <failed>", nil)
	page := s.Page(homePath, super, 200, []string{"<strong>4</strong> requests", "<strong>2</strong> errors", "Look at 2 errors"}, nil)
	list := todos(page)
	if !has(list, "/_/logs/?") {
		t.Fatalf("no line for the errors: %v", list)
	}
	logs := s.Page(list[0], super, 200, []string{"a job &lt;failed&gt;"}, []string{"long ago"})
	if n := strings.Count(logs, "GET /x</a>"); n != 1 {
		t.Errorf("the errors' page has %d requests, want the one that failed", n)
	}
}

func TestHomeFolders(t *testing.T) {
	t.Parallel()
	const orders = `import { card } from 'ui'
export default { menu: [{ heading: 'Shop', tabs: [{ label: 'Orders' }, { label: 'Refunds', path: 'refunds' }] }], allow: (ctx) => true`
	s := superdashtest.New(t, nil)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	s.Page(homePath, user, 200, []string{"There&#39;s nothing here for your account yet."}, []string{"Collections", `id="todo"`})

	// a folder without a card is a card of links
	s.Write("orders/index.ets", "orders")
	s.Write("orders/+superdash.ts", orders+` }`)
	s.Page(homePath, user, 200, []string{`<a href="/_/orders/refunds">Refunds</a></li>`}, []string{"nothing here", "Newest records"})

	s.Write("orders/+superdash.ts", orders+`, home: () => [{ title: 'To <pack>', path: 'refunds', order: 1, content: ['3 <orders>'] }, { todo: true, title: 'Pack them', path: 'refunds?late=1&all=1', content: 'They are late' }] }`)
	s.Write("secret/+superdash.ts", `export default { home: () => ({ title: 'For superusers', content: '' }) }`)
	s.Write("broken/+superdash.ts", `export default { allow: () => true, home: () => { throw new Error('no') } }`)
	const card = `<h2><a href="/_/orders/refunds">To &lt;pack&gt;</a></h2>3 &lt;orders&gt;`
	check(s,
		want{homePath, user, 200, []string{card, `<a href="/_/orders/refunds?late=1&amp;all=1">Pack them</a>`, "They are late"}, []string{"For superusers", "Newest records"}},
		want{homePath, super, 200, []string{card, "For superusers", "Newest records"}, nil})
}
