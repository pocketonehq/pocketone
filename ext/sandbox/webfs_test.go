package sandbox

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"pocketone.dev/ext/extkit/js"
	"pocketone.dev/ext/jsvm"
)

// The web's file system stays in the app's folder, also where a link in it leads out.
func TestWebFileSystemConfined(t *testing.T) {
	root := t.TempDir()
	dir, other := filepath.Join(root, "app"), filepath.Join(root, "other")
	files := filepath.Join(dir, "pb_data", "opfs", "files")
	for _, d := range []string{filepath.Join(dir, "pb_hooks"), files, other} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	secret := filepath.Join(other, "secret.txt")
	if err := os.WriteFile(secret, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, to := range map[string]string{"out": other, "file": secret} {
		if err := os.Symlink(to, filepath.Join(files, name)); err != nil {
			t.Fatal(err)
		}
	}
	app, run := sandboxed(t, &Sandbox{Dir: dir})
	if err := js.Run(app, func(rt js.Runtime) error {
		rt.Engine().(*jsvm.VM).StorageDir = filepath.Join(dir, "pb_data", "opfs")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := run(`globalThis.r = "pending"; (async () => {
		const top = await navigator.storage.getDirectory()
		const said = async (f) => { try { return "ok " + await f() } catch (e) { return "refused" } }
		const write = async (d, name) => { const w = await (await d.getFileHandle(name, { create: true })).createWritable(); await w.write("x"); await w.close(); return (await (await d.getFileHandle(name)).getFile()).text() }
		return [
			await said(() => write(top, "mine")),
			await said(async () => (await (await top.getFileHandle("file")).getFile()).text()),
			await said(async () => (await (await (await top.getDirectoryHandle("out")).getFileHandle("secret.txt")).getFile()).text()),
			await said(async () => write(await top.getDirectoryHandle("out"), "secret.txt")),
			await said(async () => write(await top.getDirectoryHandle("out"), "new")),
			await said(() => top.getFileHandle("../../../other/secret.txt")),
			await said(() => top.getDirectoryHandle("..")),
		].join("|")
	})().then((v) => { r = v }, (e) => { r = "error " + e.message })`); err != nil {
		t.Fatal(err)
	}
	got := "pending"
	for i := 0; i < 250 && got == "pending"; i++ {
		time.Sleep(20 * time.Millisecond)
		v, err := run("r")
		if err != nil {
			t.Fatal(err)
		}
		got = toString(v)
	}
	if want := "ok x|refused|refused|refused|refused|refused|refused"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if b, _ := os.ReadFile(secret); string(b) != "secret" {
		t.Errorf("the secret is now %q", b)
	}
	if es, _ := os.ReadDir(other); len(es) != 1 {
		t.Errorf("the other folder has %d entries", len(es))
	}
}
