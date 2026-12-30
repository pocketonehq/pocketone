package check

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// outgoingWhat is the outgoing-calls finding's text for an app with one hook file ("" no finding).
func outgoingWhat(t *testing.T, hook string) string {
	t.Helper()
	return finding(t, app(t, map[string]string{"pb_hooks/a.pb.js": hook}), Options{From: "p1", Outgoing: true, OwnHosts: []string{"host.example"}})
}

func finding(t *testing.T, dir string, opts Options) string {
	t.Helper()
	what := ""
	for _, f := range run(t, dir, opts).Findings {
		if f.ID != IDOutgoingCalls {
			continue
		}
		if what != "" {
			t.Fatal("more than one outgoing-calls finding")
		}
		if f.Severity != Check || f.File != "" || f.Doc != DocBase+"#outgoing-calls" {
			t.Fatalf("%+v", f)
		}
		what = f.What
	}
	return what
}

func TestOutgoingTargets(t *testing.T) {
	const (
		api     = "This app connects to other services: api.example.com (pb_hooks/a.pb.js:%d)."
		runtime = "One call builds its address at run time: pb_hooks/a.pb.js:%d."
	)
	at := func(s string, line int) string { return strings.Replace(s, "%d", itoa(line), 1) }
	from := func(env string, line int) string {
		return "One call builds its address at run time, from " + env + ": pb_hooks/a.pb.js:" + itoa(line) + "."
	}
	for name, c := range map[string]struct{ hook, want string }{
		"literal":                 {`$http.send({ url: "https://api.example.com/v1?key=SECRET", method: "POST" })`, at(api, 1)},
		"async":                   {`await $http.send.async({ method: "GET", url: 'https://api.example.com' })`, at(api, 1)},
		"port and user name":      {`$http.send({ url: "https://me:SECRET@API.example.com:8443/x" })`, at(api, 1)},
		"template path":           {"$http.send({ url: `https://api.example.com/${id}/x` })", at(api, 1)},
		"template query":          {"$http.send({ url: `https://api.example.com?a=${id}` })", at(api, 1)},
		"template after the host": {"$http.send({ url: `https://api.example.com${path}` })", at(api, 1)},
		"key added from env":      {`$http.send({ url: "https://api.example.com/x?key=" + $os.getenv("API_KEY") })`, at(api, 1)},
		"key in a template":       {"$http.send({ url: `https://api.example.com/x?key=${process.env.API_KEY}` })", at(api, 1)},
		"path added":              {`$http.send({ url: "https://api.example.com" + path })`, at(api, 1)},
		"const":                   {"const BASE = 'https://api.example.com'\n\n$http.send({ url: BASE + '/x' })", at(api, 3)},
		"const in a template":     {"const BASE = 'https://api.example.com'\n$http.send({ url: `${BASE}/x` })", at(api, 2)},
		"const with a key":        {"const u = `https://api.example.com/x?k=${process.env.K}`;\n$http.send({ url: u })", at(api, 2)},
		"config object":           {"const cfg = { base: 'https://api.example.com', n: 1 }\n$http.send({ url: cfg.base + '/x' })", at(api, 2)},
		"shorthand":               {"const url = 'https://api.example.com/x'\n$http.send({ method: 'GET', url })", at(api, 2)},
		"options in a variable":   {"const opts = {\n  url: 'https://api.example.com/x',\n}\n$http.send(opts)", at(api, 4)},
		"nearest const wins":      {"const url = 'https://old.example.com'\n{\nconst url = 'https://api.example.com'\n$http.send({ url })\n}", at(api, 4)},
		"file from a URL":         {"$filesystem.fileFromURL('https://api.example.com/a.png', 15)", at(api, 1)},
		"nested url isn't it":     {`$http.send({ body: JSON.stringify({ url: "https://other.example.com" }), url: "https://api.example.com" })`, at(api, 1)},
		"text before it":          {"const s = 'é, (ü'; $http.send({ url: 'https://api.example.com/x' })", at(api, 1)},

		"parameter":            {"const url = 'https://api.example.com'\nconst get = (url) => $http.send({ url })", at(runtime, 2)},
		"part of the host":     {"$http.send({ url: `https://${region}.example.com/x` })", at(runtime, 1)},
		"rest of the host":     {`$http.send({ url: "https://api." + region + ".example.com" })`, at(runtime, 1)},
		"password in a host":   {"$http.send({ url: `https://me.x:${pw}@api.example.com` })", at(runtime, 1)},
		"unknown":              {"$http.send({ url: conf.get('x') })", at(runtime, 1)},
		"env":                  {"$http.send({ url: $os.getenv('BILLING_URL') + '/x' })", from("BILLING_URL", 1)},
		"env in a const":       {"const BASE = process.env.BILLING_URL || 'https://x.example.com'\n$http.send({ url: `${BASE}/x` })", from("BILLING_URL", 2)},
		"env by index":         {"$http.send({ url: `${process.env['BILLING_URL']}/x` })", from("BILLING_URL", 1)},
		"env host":             {"$http.send({ url: `https://${process.env.BILLING_HOST}/x` })", from("BILLING_HOST", 1)},
		"env host added":       {`$http.send({ url: "https://" + $os.getenv("BILLING_HOST") + "/x" })`, from("BILLING_HOST", 1)},
		"env isn't the source": {`$http.send({ url: base() + "?k=" + process.env.API_KEY })`, at(runtime, 1)},

		"itself":          {`$http.send({ url: "http://localhost:8090/api/health" })`, ""},
		"private network": {`$http.send({ url: "http://10.0.0.5/x" })`, ""},
		"the host's own":  {`$http.send({ url: "https://app.host.example/x" }); $http.send({ url: "https://host.example" })`, ""},
		"commented out":   {`// $http.send({ url: "https://api.example.com" })`, ""},
		"browser code":    {`fetch("https://api.example.com")`, ""},
		"not a URL":       {`$http.send({ url: "/api/x" })`, ""},
	} {
		if got := outgoingWhat(t, c.hook); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", name, got, c.want)
		}
	}
	if got := outgoingWhat(t, `$http.send({ url: "https://nothost.example" })`); got == "" {
		t.Error("a name that only ends like the host's own is another service")
	}
}

func TestOutgoingIsOneFinding(t *testing.T) {
	dir := app(t, map[string]string{
		"pb_hooks/a.pb.js": "$http.send({ url: 'https://api.example.com/a' })\n$http.send({ url: 'https://api.example.com/b' })\n" +
			"$http.send({ url: x })\n$http.send({ url: $os.getenv('BILLING_URL') })\n",
		"pb_pages/index.ets":     "<p>https://docs.example.com</p>\n<% $http.send({ url: 'https://cms.example.com' }) %>\n",
		"pb_migrations/1_x.js":   "$http.send({ url: 'https://once.example.com' })",
		"pb_hooks/lib/sms.js":    "module.exports = () => $http.send({ url: 'https://sms.example.com' })",
		"pb_public/js/client.js": "$http.send({ url: 'https://browser.example.com' })",
	})
	want := "This app connects to other services: api.example.com (pb_hooks/a.pb.js:1 and 1 more), " +
		"sms.example.com (pb_hooks/lib/sms.js:1), cms.example.com (pb_pages/index.ets:2). " +
		"2 more calls build their address at run time: pb_hooks/a.pb.js:3, pb_hooks/a.pb.js:4 (from BILLING_URL)."
	if got := finding(t, dir, Options{From: "0.36.0", Outgoing: true}); got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
	if got := finding(t, dir, Options{From: "0.36.0"}); got != "" {
		t.Errorf("off unless asked for: %s", got)
	}
	many := ""
	for i := range 25 {
		many += "$http.send({ url: 'https://s" + itoa(i) + ".example.com' })\n"
	}
	if got := outgoingWhat(t, many); !strings.HasSuffix(got, "s19.example.com (pb_hooks/a.pb.js:20) and 5 more.") {
		t.Errorf("%s", got)
	}
}

// settingsDB makes pb_data/data.db with the settings row and one auth collection, in 0.22's shape or today's.
func settingsDB(t *testing.T, dir string, legacy bool, settings, options string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "pb_data"), 0o755); err != nil {
		t.Fatal(err)
	}
	d, err := sql.Open("sqlite", filepath.Join(dir, "pb_data", "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	stmts := [][]any{
		{`CREATE TABLE _params (id TEXT, value JSON)`}, {`INSERT INTO _params VALUES ('settings', ?)`, settings},
		{`CREATE TABLE _collections (id TEXT, name TEXT, type TEXT, fields JSON, options JSON)`},
		{`INSERT INTO _collections VALUES ('c1', 'users', 'auth', '[]', ?)`, options},
	}
	if legacy {
		stmts[0], stmts[1] = []any{`CREATE TABLE _params (id TEXT, key TEXT, value JSON)`}, []any{`INSERT INTO _params VALUES ('x1', 'settings', ?)`, settings}
	}
	for _, s := range stmts {
		if _, err := d.Exec(s[0].(string), s[1:]...); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOutgoingSettings(t *testing.T) {
	const shared = `"smtp":{"enabled":true,"host":"smtp.example.com","port":587,"username":"u","password":"SECRET"},
		"s3":{"enabled":true,"endpoint":"https://s3.example.com/x","secret":"SECRET"},
		"backups":{"s3":{"enabled":true,"endpoint":"backups.example.com"}}`
	now := `{"meta":{"appURL":"https://shop.example.com"},` + shared + `}`
	opts := Options{From: "p1", DB: true, Outgoing: true}

	dir := app(t, map[string]string{"pb_hooks/a.pb.js": "$http.send({ url: 'https://shop.example.com/api' })"})
	settingsDB(t, dir, false, now, `{"oauth2":{"enabled":true,"providers":[{"name":"google","clientSecret":"SECRET"},
		{"name":"oidc","authURL":"https://login.example.com/auth","tokenURL":"https://id.example.com/token","userInfoURL":"https://id.example.com/me"}]}}`)
	want := "This app connects to other services: smtp.example.com (mail settings), s3.example.com (file storage settings), " +
		"backups.example.com (backup settings), id.example.com (sign-in with oidc)."
	if got := finding(t, dir, opts); got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
	if got := finding(t, dir, Options{From: "p1", Outgoing: true}); !strings.Contains(got, "shop.example.com") {
		t.Errorf("without --db the settings aren't read: %s", got)
	}

	old := app(t, nil)
	settingsDB(t, old, true, `{"meta":{"appUrl":"https://shop.example.com"},`+shared+`,"googleAuth":{"enabled":true},
		"gitlabAuth":{"enabled":false,"tokenUrl":"https://off.example.com"},
		"oidcAuth":{"enabled":true,"tokenUrl":"https://id.example.com/token","userApiUrl":"https://id.example.com/me"}}`, `{}`)
	if got := finding(t, old, opts); got != want {
		t.Errorf("0.22:\n got %s\nwant %s", got, want)
	}

	off := app(t, nil)
	settingsDB(t, off, false, `{"smtp":{"enabled":false,"host":"smtp.example.com"},"s3":{"endpoint":"s3.example.com"}}`,
		`{"oauth2":{"enabled":false,"providers":[{"name":"oidc","tokenURL":"https://id.example.com"}]}}`)
	if got := finding(t, off, opts); got != "" {
		t.Errorf("settings that are off: %s", got)
	}

	enc := app(t, nil)
	settingsDB(t, enc, false, "c2VjcmV0", `{}`)
	if got := finding(t, enc, opts); got != "This app's settings are encrypted, so its mail, storage and sign-in servers couldn't be read." {
		t.Errorf("encrypted: %s", got)
	}
	if got := finding(t, app(t, nil), opts); got != "" {
		t.Errorf("no database: %s", got)
	}
}

func TestOutgoingFlag(t *testing.T) {
	dir := app(t, map[string]string{"pb_hooks/a.pb.js": "$http.send({ url: 'https://api.example.com' })\n"})
	for _, on := range []bool{false, true} {
		var out bytes.Buffer
		cmd := NewCommand("pocketone test", nil)
		cmd.SetOut(&out)
		args := []string{dir}
		if on {
			args = append(args, "--outgoing")
		}
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(out.String(), "the app [check] outgoing-calls"); got != on {
			t.Errorf("--outgoing %v: %s", on, out.String())
		}
	}
}
