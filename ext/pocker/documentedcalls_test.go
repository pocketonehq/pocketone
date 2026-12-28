package pocker

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// startWithHook starts an instance whose only hook file is hook, and returns it with its folder.
func startWithHook(t *testing.T, hook string) (*runningApp, string, error) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "a")
	if err := os.MkdirAll(filepath.Join(dir, "pb_hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pb_hooks", "main.pb.js"), []byte(hook), 0o644); err != nil {
		t.Fatal(err)
	}
	running, err := startApp(appOptions{Standard: testStandard, PBRoot: root, Defaults: DefaultLimits()}, Instance{ID: "a"})
	if err == nil {
		t.Cleanup(func() { stopApp(running) })
	}
	return running, dir, err
}

// serves asks the app for /ok, a route its hook file adds after the code under test.
func serves(t *testing.T, running *runningApp) string {
	t.Helper()
	w := httptest.NewRecorder()
	running.handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ok", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("/ok: %d %s", w.Code, w.Body.String())
	}
	return w.Body.String()
}

// Calls PocketBase's docs show, which have nothing to do on a hosted app, let it start.
func TestDocumentedCallsStart(t *testing.T) {
	const ok = "\nrouterAdd('GET', '/ok', (e) => e.string(200, 'ok'))\n"
	for name, hook := range map[string]string{
		"installer null":      `$app.onServe().bindFunc((event) => { event.installerFunc = null; return event.next() })`,
		"installer undefined": `$app.onServe().bindFunc((event) => { event.installerFunc = undefined; return event.next() })`,
		"installer guarded":   `$app.onServe().bindFunc((event) => { if (event.installerFunc) { event.installerFunc = null }; return event.next() })`,
		"command":             `$app.rootCmd.addCommand(new Command({ use: "hello", run: (cmd, args) => { console.log("Hello world!") } }))`,
		"command guarded":     `if ($app.rootCmd) { $app.rootCmd.addCommand(new Command({ use: "hello" })) }`,
		"command optional":    `$app.rootCmd?.addCommand(new Command({ use: "hello" }))`,
		"command with flags": `
			const sub = new Command({ use: "sub [name]", short: "a subcommand" })
			sub.flags().stringP("name", "n", "", "a name")
			sub.persistentFlags().bool("dry", false, "")
			sub.markFlagRequired("name")
			const cmd = new Command({ use: "parent" })
			cmd.addCommand(sub)
			cmd.short = "set later"
			if (sub.name() !== "sub" || sub.short !== "a subcommand" || cmd.short !== "set later") throw new Error("fields")
			$app.rootCmd.addCommand(cmd, sub)`,
	} {
		t.Run(name, func(t *testing.T) {
			running, _, err := startWithHook(t, hook+ok)
			if err != nil {
				t.Fatal(err)
			}
			if got := serves(t, running); got != "ok" {
				t.Fatalf("/ok: %q", got)
			}
		})
	}
}

// The installer is handed a superuser: a hook can turn it off, never put its own there or read it.
func TestInstallerFuncRefusesAFunction(t *testing.T) {
	for _, value := range []string{`(app, superuser, url) => {}`, `"x"`, `{}`, `$app.save`} {
		_, _, err := startWithHook(t, `$app.onServe().bindFunc((event) => { event.installerFunc = `+value+`; return event.next() })`)
		if err == nil || !strings.Contains(err.Error(), `cannot set "installerFunc"`) {
			t.Errorf("installerFunc = %s: %v, want it refused", value, err)
		}
	}
	running, _, err := startWithHook(t, `
		let seen = ""
		$app.onServe().bindFunc((event) => { event.installerFunc = null; seen = typeof event.installerFunc + "|" + typeof event.server; return event.next() })
		routerAdd("GET", "/ok", (e) => e.string(200, seen))`)
	if err != nil {
		t.Fatal(err)
	}
	if got := serves(t, running); got != "undefined|undefined" {
		t.Fatalf("read back: %q", got)
	}
}

// Ignored commands leave one line in the app's log, however many there are.
func TestIgnoredCommandsLogOnce(t *testing.T) {
	running, dir, err := startWithHook(t, `
		for (const use of ["a", "b", "c"]) $app.rootCmd.addCommand(new Command({ use, run: () => { throw new Error("ran") } }))
		routerAdd("GET", "/ok", (e) => e.string(200, $app.findCollectionByNameOrId("users").name))`)
	if err != nil {
		t.Fatal(err)
	}
	if got := serves(t, running); got != "users" {
		t.Fatalf("/ok: %q", got)
	}
	log, err := os.ReadFile(filepath.Join(dir, "logs", "exec.log"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(log), "Commands don't run on a hosted app"); n != 1 {
		t.Fatalf("%d lines about commands, want 1:\n%s", n, log)
	}
}
