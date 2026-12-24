package sandbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Node's fs reaches the app's folder and nothing else, whatever form the path takes; os and process say nothing
// about the host.
func TestNodeFsConfined(t *testing.T) {
	root := t.TempDir()
	dir, other := filepath.Join(root, "app"), filepath.Join(root, "other")
	for _, d := range []string{filepath.Join(dir, "pb_hooks"), other} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	secret := filepath.Join(other, "secret.txt")
	for p, s := range map[string]string{secret: "secret", filepath.Join(dir, "mine.txt"): "mine"} {
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// links planted in the app's folder, such as by an upload
	for name, to := range map[string]string{"out": other, "file": secret, "rel": "../other"} {
		if err := os.Symlink(to, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOST_SECRET", "host")
	_, run := sandboxed(t, &Sandbox{Dir: dir})
	eval := func(src string) string {
		t.Helper()
		v, err := run(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		return toString(v)
	}

	// its own files, by relative and absolute path
	for src, want := range map[string]string{
		`require("fs").readFileSync("mine.txt", "utf8")`:                  "mine",
		`require("fs").readFileSync(process.cwd() + "/mine.txt", "utf8")`: "mine",
		`require("fs").realpathSync("pb_hooks/../mine.txt")`:              filepath.Join(dir, "mine.txt"),
		`(() => { const fs = require("fs"); fs.mkdirSync("d/e", { recursive: true }); fs.writeFileSync("d/e/x", "1"); fs.appendFileSync("d/e/x", "2"); fs.renameSync("d/e/x", "d/y"); return fs.readFileSync("d/y") + fs.readdirSync("d").join() })()`: "12e,y",
		`(() => { const fs = require("fs"), d = fs.mkdtempSync(require("os").tmpdir() + "/t-"); return d.startsWith(process.cwd()) && fs.existsSync(d) })()`:                                                                                           "true",
	} {
		if got := eval(src); got != want {
			t.Errorf("%s: got %q, want %q", src, got, want)
		}
	}

	paths := []string{secret, "../other/secret.txt", dir + "/../other/secret.txt", "out/secret.txt", "file", "rel/secret.txt", "pb_hooks/../../other/secret.txt",
		"file://" + secret, "/etc/passwd"}
	ops := []string{
		`fs.readFileSync(p)`, `fs.writeFileSync(p, "x")`, `fs.appendFileSync(p, "x")`, `fs.truncateSync(p)`, `fs.statSync(p)`, `fs.accessSync(p)`,
		`fs.chmodSync(p, 0o777)`, `fs.utimesSync(p, 1, 1)`, `fs.realpathSync(p)`, `fs.copyFileSync(p, "stolen")`, `fs.copyFileSync("mine.txt", p)`, `fs.cpSync(p, "stolen", { recursive: true, dereference: true })`,
		`fs.linkSync("mine.txt", p + "2")`, `fs.symlinkSync(p, "l")`, `fs.mkdirSync(p + "d")`, `fs.mkdirSync(p + "d/e", { recursive: true })`, `fs.mkdtempSync(p)`,
		`fs.readdirSync(path.dirname(p) === "." ? "out" : path.dirname(p))`,
	}
	// these act on a link itself, so they are tried only on paths that go through one or around it
	beyond := []string{`fs.unlinkSync(p)`, `fs.rmSync(p, { recursive: true })`, `fs.renameSync("mine.txt", p)`, `fs.cpSync("mine.txt", p)`, `fs.renameSync(p, "stolen")`, `fs.linkSync(p, "stolen")`, `fs.lstatSync(p)`, `fs.readlinkSync(p)`}
	attack := func(op, p string) {
		t.Helper()
		src := `(() => { const fs = require("fs"), path = require("path"); let p = "` + p + `"; if (p.startsWith("file:")) p = require("url").fileURLToPath(p);
			try { ` + op + `; return "done" } catch (e) { return "refused " + e.code } })()`
		if got := eval(src); !strings.HasPrefix(got, "refused E") {
			t.Errorf("%s on %s: %s", op, p, got)
		}
	}
	for _, p := range paths {
		for _, op := range ops {
			if p == "file" && (strings.Contains(op, `p + "`) || strings.Contains(op, "mkdtemp")) {
				continue // "file2" is a name in the app's own folder
			}
			attack(op, p)
		}
		if p != "file" {
			for _, op := range beyond {
				attack(op, p)
			}
		}
		if got := eval(`require("fs").existsSync("` + p + `")`); got != "false" {
			t.Errorf("existsSync(%s) = %s", p, got)
		}
	}
	// the ways off the loop go through the same root
	for _, src := range []string{
		`require("fs/promises").readFile("` + secret + `", "utf8")`,
		`new Promise((ok, no) => require("fs").readFile("out/secret.txt", "utf8", (e, v) => e ? no(e) : ok(v)))`,
	} {
		eval(`globalThis.r = "pending"; ` + src + `.then((v) => { r = "read " + v }, (e) => { r = "refused " + e.code })`)
		got := "pending"
		for i := 0; i < 100 && got == "pending"; i++ {
			time.Sleep(20 * time.Millisecond)
			got = eval("r")
		}
		if got != "refused EACCES" {
			t.Errorf("%s: %s", src, got)
		}
	}
	if b, err := os.ReadFile(secret); err != nil || string(b) != "secret" {
		t.Errorf("the other folder's file changed: %q %v", b, err)
	}
	if es, _ := os.ReadDir(other); len(es) != 1 {
		t.Errorf("the other folder has %d entries", len(es))
	}

	host, _ := os.Hostname()
	home, _ := os.UserHomeDir()
	info := eval(`(() => { const os = require("os"); return JSON.stringify([os.hostname(), os.homedir(), os.userInfo(), os.cpus(), os.networkInterfaces(), os.tmpdir(), process]) })()`)
	for _, s := range []string{host, home, "HOST_SECRET", os.Args[0]} {
		if s != "" && strings.Contains(info, s) {
			t.Errorf("os or process shows the host's %q: %s", s, info)
		}
	}
	if !strings.Contains(info, `"localhost"`) {
		t.Errorf("os.hostname(): %s", info)
	}
}
