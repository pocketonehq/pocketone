package check

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// app writes files (slash paths relative to a new folder) and returns the folder.
func app(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func run(t *testing.T, dir string, opts Options) Report {
	t.Helper()
	r, err := Run(context.Background(), dir, opts)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// got lists the findings as "id file:line" for comparing.
func got(r Report) []string {
	var out []string
	for _, f := range r.Findings {
		out = append(out, f.ID+" "+f.File+":"+itoa(f.Line))
	}
	return out
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func same(t *testing.T, r Report, want ...string) {
	t.Helper()
	g := got(r)
	if strings.Join(g, "\n") != strings.Join(want, "\n") {
		t.Fatalf("findings:\n%s\nwant:\n%s", strings.Join(g, "\n"), strings.Join(want, "\n"))
	}
}

const hooks022App = `// onBeforeServe((e) => {}) is commented out
/* $app.dao() too */
onAfterBootstrap((e) => {
  const rec = $app.dao().findRecordById("posts", "x")
})
routerAdd("GET", "/hello", (c) => {
  return c.json(200, { ok: true })
})
onRecordAfterCreateSuccess((e) => { e.next() })
const s = "onBeforeServe( in a string is not a call"
onRecordBeforeCreateRequest((e) => {}, "posts")
`

func TestHooks022(t *testing.T) {
	dir := app(t, map[string]string{
		"pb_hooks/main.pb.js":          hooks022App,
		"pb_migrations/1_init.js":      "migrate((db) => {\n  const dao = new Dao(db)\n})\n",
		"pb_hooks/node_modules/x/a.js": "onAfterBootstrap(() => {})",
	})
	r := run(t, dir, Options{From: "0.22.10"})
	same(t, r,
		"hooks-0.22-api pb_hooks/main.pb.js:3",
		"hooks-0.22-api pb_hooks/main.pb.js:4",
		"hooks-0.22-api pb_hooks/main.pb.js:7",
		"hooks-0.22-api pb_hooks/main.pb.js:11",
		"hooks-0.22-api pb_migrations/1_init.js:1",
		"hooks-0.22-api pb_migrations/1_init.js:2",
	)
	if r.Findings[0].StartErrors[0] != "'onAfterBootstrap' is not defined" {
		t.Fatalf("start errors: %v", r.Findings[0].StartErrors)
	}
	if r.Findings[0].Doc != "https://pocketone.dev/docs/move-checks#hooks-0.22-api" || !r.Blocking() {
		t.Fatalf("doc %q blocking %v", r.Findings[0].Doc, r.Blocking())
	}
	same(t, run(t, dir, Options{From: "0.23.1"}))
	same(t, run(t, dir, Options{From: "p1:0.0.12"}))
	if len(run(t, dir, Options{}).Findings) != 6 {
		t.Fatal("an unknown version runs every check")
	}
}

func TestPocketPages09(t *testing.T) {
	dir := app(t, map[string]string{
		"pb_hooks/pocketpages.pb.js":            "require('pocketpages/dist/hooks.pb')\n",
		"node_modules/pocketpages/package.json": `{"name":"pocketpages","version":"0.9.6"}`,
	})
	same(t, run(t, dir, Options{From: "0.22.10"}),
		"pocketpages-0.9 node_modules/pocketpages/package.json:0",
		"pocketpages-0.9 pb_hooks/pocketpages.pb.js:1",
	)
	ok := app(t, map[string]string{
		"pb_hooks/pocketpages.pb.js":                     "require('pocketpages')\n",
		"pb_hooks/node_modules/pocketpages/package.json": `{"name":"pocketpages","version":"0.22.6"}`,
	})
	same(t, run(t, ok, Options{From: "0.36.2"}),
		"pocketpages-0.x pb_hooks/node_modules/pocketpages/package.json:0",
	)
	// no node_modules: package.json says which, else a require('pocketpages') in the code
	same(t, run(t, app(t, map[string]string{
		"package.json":               `{"dependencies":{"pocketpages":">=0.22.3"}}`,
		"pb_hooks/pocketpages.pb.js": "require('pocketpages')\n",
	}), Options{}), "pocketpages-0.x package.json:0")
	same(t, run(t, app(t, map[string]string{
		"pb_hooks/pocketpages.pb.js": "require('pocketpages')\n",
	}), Options{}), "pocketpages-0.x pb_hooks/pocketpages.pb.js:1")
	// Pages, built in, has no npm package: nothing to say
	same(t, run(t, app(t, map[string]string{"pb_pages/index.ets": "<h1>hi</h1>\n"}), Options{}))
}

func TestPocketPages0xIsCheck(t *testing.T) {
	r := run(t, app(t, map[string]string{
		"node_modules/pocketpages/package.json": `{"name":"pocketpages","version":"0.22.3"}`,
	}), Options{})
	if len(r.Findings) != 1 || r.Findings[0].Severity != Check || r.Findings[0].Doc != "https://pocketone.dev/docs/pages/moving-from-0x" || r.Blocking() {
		t.Fatalf("%+v", r.Findings)
	}
}

func TestSandboxAndEgress(t *testing.T) {
	dir := app(t, map[string]string{
		"pb_hooks/jobs.pb.js": `cronAdd("x", "* * * * *", () => {
  $os.exec("ls")
  const f = $filesystem.local("/tmp/x")
  // $os.cmd("commented")
  $http.send({ url: "http://localhost:8090/api/health" })
  $http.send({ url: "http://127.0.0.1:3000/x" })
  $http.send({ url: "http://10.0.0.5/x" })
  $http.send({ url: "https://example.com/x" })
  $http.send({ url: ` + "`http://localhost:${port}/x`" + ` })
})
`,
		"pb_pages/index.ejs": "<p>Use $os.exec( carefully</p>\n<% $os.exit(1) %>\n<%# $os.cmd('x') %>\n",
	})
	same(t, run(t, dir, Options{From: "0.36.0"}),
		"sandbox-api pb_hooks/jobs.pb.js:2",
		"sandbox-api pb_hooks/jobs.pb.js:3",
		"egress-private pb_hooks/jobs.pb.js:6",
		"egress-private pb_hooks/jobs.pb.js:7",
		"sandbox-api pb_pages/index.ejs:2",
		"sandbox-path pb_hooks/jobs.pb.js:3",
	)
}

// A finding names the host of a private address, never the rest of the URL.
func TestEgressPrivateHidesTheURL(t *testing.T) {
	r := run(t, app(t, map[string]string{
		"pb_hooks/a.pb.js": "$http.send({ url: 'http://me:PASSWORD@10.0.0.5:9000/x?key=SECRET' })\n$http.send({ url: 'http://localhost:3000/hook/SECRET' })\n",
	}), Options{})
	same(t, r, "egress-private pb_hooks/a.pb.js:1", "egress-private pb_hooks/a.pb.js:2")
	for i, host := range []string{"10.0.0.5:9000 is a private", "localhost:3000 is on this machine"} {
		if w := r.Findings[i].What; !strings.HasPrefix(w, host) || strings.Contains(w, "SECRET") || strings.Contains(w, "PASSWORD") {
			t.Errorf("%s", w)
		}
	}
}

func TestAuthHeader(t *testing.T) {
	dir := app(t, map[string]string{
		"pb_hooks/auth.pb.js": "routerAdd('GET', '/me', (e) => {\n  const h = e.request.header.get('Authorization')\n  return e.json(200, {})\n})\n",
	})
	same(t, run(t, dir, Options{From: "0.41.0"}), "auth-header-0.42 pb_hooks/auth.pb.js:2")
	if run(t, dir, Options{From: "0.41.0"}).Blocking() {
		t.Fatal("auth-header-0.42 is a check, not a block")
	}
	same(t, run(t, dir, Options{From: "0.42.0"}))
}

// Only code that reads the header is a finding, not code that sends one.
func TestAuthHeaderSentIsFine(t *testing.T) {
	same(t, run(t, app(t, map[string]string{
		"pb_hooks/send.pb.js": `$http.send({ url: "https://api.example.com", headers: { "Authorization": "Bearer " + key } })
$http.send({
  url: "https://api.example.com",
  headers: {
    "content-type": "application/json", // comment
    'authorization': "Bearer " + key,
  },
})
req.header.set("Authorization", "Bearer " + key)
headers["Authorization"] = "Bearer " + key
headers.authorization = key
`,
	}), Options{}))
	same(t, run(t, app(t, map[string]string{
		"pb_hooks/read.pb.js": `const a = e.request.header.get("Authorization")
const b = e.requestInfo().headers["authorization"]
const c = e.requestInfo().headers.authorization
if (headers["authorization"] === x) {}
const { "authorization": d, "x-b": f } = e.requestInfo().headers
const name = "Authorization"
const h = ok ? "authorization" : "x-token"
$http.send({ headers: { "Authorization": e.request.header.get("Authorization") } })
`,
	}), Options{}),
		"auth-header-0.42 pb_hooks/read.pb.js:1",
		"auth-header-0.42 pb_hooks/read.pb.js:2",
		"auth-header-0.42 pb_hooks/read.pb.js:3",
		"auth-header-0.42 pb_hooks/read.pb.js:4",
		"auth-header-0.42 pb_hooks/read.pb.js:5",
		"auth-header-0.42 pb_hooks/read.pb.js:6",
		"auth-header-0.42 pb_hooks/read.pb.js:7",
		"auth-header-0.42 pb_hooks/read.pb.js:8",
	)
}

// A string added to a path isn't an absolute path; the string a path starts with is.
func TestSandboxPathAddedToAFolder(t *testing.T) {
	same(t, run(t, app(t, map[string]string{
		"pb_hooks/paths.pb.js": `const a = $os.readFile(__hooks + "/data/graph.json")
const b = __hooks +
  "/data/graph.json"
let c = __hooks
c += "/data/graph.json"
const d = $os.readFile("/data/graph.json")
const e = "/pb_data" + "/data/x"
const f = "/tmp/out"
`,
	}), Options{}),
		"sandbox-path pb_hooks/paths.pb.js:6",
		"sandbox-path pb_hooks/paths.pb.js:7",
		"sandbox-path pb_hooks/paths.pb.js:8",
	)
}

func TestRegexLiteralNotAComment(t *testing.T) {
	dir := app(t, map[string]string{
		"pb_hooks/re.pb.js": "const r = /\\/\\/'\"/g\nconst half = 4 / 2 // half\n$os.exec('x')\n",
	})
	same(t, run(t, dir, Options{From: "0.36.0"}), "sandbox-api pb_hooks/re.pb.js:3")
}

// db makes pb_data/data.db with one collection "docs" whose json field "body" has maxSize, and a row per size given.
func db(t *testing.T, dir string, legacy bool, maxSize int, sizes ...int) {
	t.Helper()
	p := filepath.Join(dir, "pb_data", "data.db")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	d, err := sql.Open("sqlite", p)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	col, field := "fields", `[{"name":"body","type":"json","maxSize":`+itoa(maxSize)+`}]`
	if legacy {
		col, field = "schema", `[{"name":"body","type":"json","options":{"maxSize":`+itoa(maxSize)+`}}]`
	}
	stmts := []string{
		`CREATE TABLE _collections (id TEXT, name TEXT, type TEXT, ` + col + ` JSON)`,
		`INSERT INTO _collections VALUES ('c1', 'docs', 'base', '` + field + `')`,
		`INSERT INTO _collections VALUES ('c2', 'docs_view', 'view', '` + field + `')`,
		`CREATE TABLE docs (id TEXT, body JSON)`,
	}
	for _, s := range stmts {
		if _, err := d.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	for i, n := range sizes {
		if _, err := d.Exec(`INSERT INTO docs VALUES (?, ?)`, itoa(i), `"`+strings.Repeat("x", n)+`"`); err != nil {
			t.Fatal(err)
		}
	}
}

func TestJSON1MB(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		dir := app(t, nil)
		db(t, dir, legacy, 0, 10, 2<<20, 3<<20)
		r := run(t, dir, Options{From: "0.27.2", DB: true})
		same(t, r, "json-1mb pb_data/data.db:0")
		if !strings.Contains(r.Findings[0].What, "docs.body") || !strings.Contains(r.Findings[0].What, "2 record(s)") {
			t.Fatalf("what: %s", r.Findings[0].What)
		}
		same(t, run(t, dir, Options{From: "0.27.2"}))           // no --db
		same(t, run(t, dir, Options{From: "0.28.0", DB: true})) // already on the 1 MB default
	}
	limited := app(t, nil)
	db(t, limited, false, 5<<20, 2<<20)
	same(t, run(t, limited, Options{From: "0.27.2", DB: true}))
	same(t, run(t, app(t, nil), Options{DB: true})) // no database
}

func TestCap(t *testing.T) {
	r := Report{Findings: []Finding{{ID: "a"}, {ID: "b"}, {ID: "b"}}}
	r.Cap(1)
	if len(r.Findings) != 1 || r.More["b"] != 2 {
		t.Fatalf("%+v", r)
	}
}

func TestCommand(t *testing.T) {
	dir := app(t, map[string]string{"pb_hooks/main.pb.js": "onBeforeServe((e) => {})\n"})
	var out bytes.Buffer
	cmd := NewCommand("pocketone test", nil)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{dir, "--json", "--from", "0.22.1"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("a blocking finding exits with an error")
	}
	var r Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if r.Checker != "pocketone test" || len(r.Findings) != 1 || r.Findings[0].ID != IDHooks022 {
		t.Fatalf("%+v", r)
	}

	out.Reset()
	clean := app(t, map[string]string{"pb_hooks/main.pb.js": "onBootstrap((e) => { e.next() })\n"})
	cmd = NewCommand("pocketone test", nil)
	cmd.SetOut(&out)
	cmd.SetArgs([]string{clean})
	if err := cmd.Execute(); err != nil || !strings.Contains(out.String(), "No known problems found.") {
		t.Fatalf("%v: %s", err, out.String())
	}
}

// Every finding links a page that says how to fix it; PocketPages links its own migration guide.
func TestDocFor(t *testing.T) {
	for id, want := range map[string]string{
		IDHooks022:      "https://pocketone.dev/docs/move-checks#hooks-0.22-api",
		IDJSON1MB:       "https://pocketone.dev/docs/move-checks#json-1mb",
		IDPocketPages09: "https://pocketone.dev/docs/pages/moving-from-0x",
		IDPocketPages0x: "https://pocketone.dev/docs/pages/moving-from-0x",
	} {
		if got := DocFor(id); got != want {
			t.Errorf("%s: %s, want %s", id, got, want)
		}
	}
}

// Every check id has its section in the guide its links point to: an <a id> anchor (the site's heading ids drop the
// dots) before its heading.
func TestGuideHasEveryCheck(t *testing.T) {
	b, err := os.ReadFile("docs/index.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{IDSyntaxError, IDHooks022, IDPocketPages09, IDPocketPages0x, IDSandboxAPI, IDSandboxPath, IDEgressPrivate, IDJSON1MB, IDAuthHeader042, IDOutgoingCalls} {
		if !strings.Contains(string(b), "\n<a id=\""+id+"\"></a>\n\n## "+id+"\n") {
			t.Errorf("docs/index.md has no anchored section ## %s", id)
		}
	}
}

func TestRootCmdAndInstallerFunc(t *testing.T) {
	r := run(t, app(t, map[string]string{
		"pb_hooks/bare.pb.js": `// $app.rootCmd.addCommand(x)
$app.rootCmd.addCommand(new Command({ use: "a" }))
if ($app.rootCmd) { console.log("there") }
$app.rootCmd.addCommand(new Command({ use: "b" }))
$app.onServe().bindFunc((event) => {
  event.installerFunc = null
  return event.next()
})
$app.onServe().bindFunc((e) => {
  e.installerFunc = (app, superuser, url) => {}
  return e.next()
})
if (!$app.rootCmd) { console.log("none") }
$app.rootCmd
  .addCommand(new Command({ use: "c" }))
const s = "$app.rootCmd.addCommand("
`,
		"pb_hooks/guarded.pb.js": `if ($app.rootCmd) {
  const c = new Command({ use: "a", run: () => { console.log("x") } })
  $app.rootCmd.addCommand(c)
}
if (process.env.X && typeof $app.rootCmd !== "undefined") $app.rootCmd.addCommand(c)
$app.rootCmd?.addCommand(c)
$app.rootCmd && $app.rootCmd.addCommand(new Command({}))
const n = $app.rootCmd ? $app.rootCmd.commands() : []
if (!$app.rootCmd) { console.log("none") } else { $app.rootCmd.addCommand(c) }
const add = (c) => {
  if (!$app.rootCmd) return
  $app.rootCmd.addCommand(c)
}
try { $app.rootCmd.addCommand(c) } catch (e) {}
$app.onServe().bindFunc((e) => {
  if (e.installerFunc) {
    e.installerFunc = null
  }
  if (e.installerFunc) e.installerFunc = () => {}
  if (e.installerFunc === null) console.log("off")
  return e.next()
})
`,
	}), Options{From: "0.42.0"})
	same(t, r,
		"installer-func pb_hooks/bare.pb.js:10",
		"root-cmd pb_hooks/bare.pb.js:2",
		"root-cmd pb_hooks/bare.pb.js:4",
		"installer-func pb_hooks/bare.pb.js:6",
		"root-cmd pb_hooks/bare.pb.js:14",
	)
	if r.Findings[0].Severity != Blocks || r.Findings[1].Severity != Check || r.Findings[3].Severity != Check {
		t.Errorf("only a function installer blocks: %+v", r.Findings)
	}
}
