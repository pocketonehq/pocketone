package sandbox

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A worker is as confined as the hooks of its app: the same folder, environment and network rules, and no way to the app.
func TestWorkerConfined(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "app")
	if err := os.MkdirAll(filepath.Join(dir, "pb_hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(root, "secret.txt")
	for p, s := range map[string]string{secret: "secret", filepath.Join(dir, "mine.txt"): "mine", filepath.Join(dir, "w.mjs"): `
		import fs from "node:fs"
		const { WASI } = require("wasi")
		const said = async (f) => { try { return "ok " + await f() } catch (e) { return "refused" } }
		onmessage = async ({ data: { secret, outer } }) => {
			const nested = () => new Promise((ok, no) => { const w = new Worker(outer); w.onmessage = (e) => ok(e.data); w.onerror = no })
			postMessage([
				await said(() => fs.readFileSync("mine.txt", "utf8")),
				await said(() => fs.readFileSync(secret, "utf8")),
				await said(() => fs.writeFileSync(secret, "x")),
				await said(() => import(secret)),
				await said(() => new WASI({ version: "preview1", preopens: { "/": outer } }) && fs.readdirSync(outer)),
				await said(() => fetch("http://127.0.0.1:1/").catch((e) => { throw e.cause ?? e })),
				await said(nested),
				process.env.APP_KEY, String(process.env.HOST_SECRET), process.argv.length,
				typeof $app, typeof $os, typeof $http, typeof $dbx, typeof __hooks,
			].join("|"))
		}`} {
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOST_SECRET", "host")
	InstallEgressPolicy(EgressPolicy{})
	t.Cleanup(UninstallEgressPolicy)
	_, run := sandboxed(t, &Sandbox{Dir: dir, Env: map[string]string{"APP_KEY": "app"}})
	if _, err := run(`globalThis.r = "pending"
		const w = new Worker("` + filepath.Join(dir, "w.mjs") + `")
		w.onmessage = (e) => { r = e.data }
		w.onerror = (e) => { r = "error " + e.message }
		w.postMessage({ secret: "` + secret + `", outer: "` + root + `" })`); err != nil {
		t.Fatal(err)
	}
	got := "pending"
	for range 250 {
		v, err := run("r")
		if err != nil {
			t.Fatal(err)
		}
		if got = toString(v); got != "pending" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if want := "ok mine|refused|refused|refused|refused|refused|refused|app|undefined|0|undefined|undefined|undefined|undefined|string"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if b, _ := os.ReadFile(secret); string(b) != "secret" {
		t.Errorf("the secret is now %q", b)
	}
}
