package jsvm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

// lazyApp registers a test app on the given folder's pb_migrations, with the default 64 MB VM limit. Its wait and
// wall limits are 5 minutes, not 30 s: QuickJS is Go code here, so under -race parsing the 12 MB import takes
// about 30 s (1 s without it).
func lazyApp(t *testing.T, dir string, app *tests.TestApp) *VM {
	t.Helper()
	saved := core.AppMigrations
	t.Cleanup(func() { core.AppMigrations = saved })
	core.AppMigrations = core.MigrationsList{}
	if err := Register(app, Config{HooksDir: filepath.Join(dir, "pb_hooks"), MigrationsDir: filepath.Join(dir, "pb_migrations"), TypesDir: dir, VM: VMConfig{WaitTimeout: 5 * time.Minute, TaskWall: 5 * time.Minute}}); err != nil {
		t.Fatal(err)
	}
	return app.Store().Get("__pocketone_js_runner").(*VM)
}

// bigImport is a migration that creates a collection and inserts rows it carries inline, ~n MB of source.
func bigImport(mb int) string {
	var b strings.Builder
	b.WriteString("migrate((app) => {\n  const DATI = [")
	row := `{"data":"2025-01-01","conto":"C00001","causale":"Causale 1","descrizione":"Descrizione movimento numero 123456","importo":1234.56,"valuta":"EUR","azienda":"az001","note":"n1"},`
	for b.Len() < mb<<20 {
		b.WriteString(row)
	}
	b.WriteString(`];
  const c = new Collection({ name: "movimenti", type: "base", fields: [{ name: "importo", type: "number" }] })
  app.save(c)
  const r = new Record(c, { importo: DATI.length })
  app.save(r)
}, (app) => {
  app.delete(app.findCollectionByNameOrId("movimenti"))
})
`)
	return b.String()
}

// A migration that imports ~12 MB of rows inline (parsing it needs more than the VM's 64 MB) applies under the
// migration memory limit, leaves the VM under 64 MB afterwards, and once applied is never evaluated again: a
// restart doesn't parse it, so a file that would now throw doesn't stop the app. migrate down evaluates it again.
func TestLazyMigrations(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"pb_migrations/1700000000_import.js": bigImport(12),
		"pb_migrations/1700000001_small.js":  `migrate((app) => { $app.save(new Collection({ name: "small", type: "base" })) })`,
		"pb_migrations/1700000002_helper.js": `globalThis.helperLoaded = true`, // no migrate(): evaluated at start, as before
	})
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	vm := lazyApp(t, dir, app)
	if err := app.RunAppMigrations(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"movimenti", "small"} {
		if _, err := app.FindCollectionByNameOrId(name); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	vm.GC()
	if s := vm.Stats(); s.JSBytes > 32<<20 {
		t.Fatalf("the VM holds %d MB after the migrations ran", s.JSBytes>>20)
	}
	var helper string
	_ = vm.Do(func() { helper, err = vm.evalString("String(globalThis.helperLoaded)", "check") })
	if helper != "true" {
		t.Fatalf("the file with no migrate() wasn't evaluated at start: %q %v", helper, err)
	}

	// the applied import now throws if evaluated; a restart on the same data runs nothing and loads fine
	os.WriteFile(filepath.Join(dir, "pb_migrations/1700000000_import.js"), []byte(`throw new Error("evaluated"); migrate(() => {})`), 0o644)
	app2 := app // same data, a fresh VM and migrations list, as at a restart
	lazyApp(t, dir, app2)
	if err := app2.RunAppMigrations(); err != nil {
		t.Fatalf("an applied migration was evaluated again: %v", err)
	}

	// down evaluates the file it reverts
	os.WriteFile(filepath.Join(dir, "pb_migrations/1700000000_import.js"), []byte(bigImport(1)), 0o644)
	reverted, err := core.NewMigrationsRunner(app2, core.AppMigrations).Down(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(reverted) != 2 {
		t.Fatalf("reverted %v", reverted)
	}
	if _, err := app2.FindCollectionByNameOrId("movimenti"); err == nil {
		t.Fatal("down didn't run")
	}
}
