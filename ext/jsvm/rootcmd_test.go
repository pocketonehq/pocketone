package jsvm

import (
	"os"
	"path/filepath"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// In a standalone app $app.rootCmd is the process's command line: a hook file's command is added to it and runs, and
// installerFunc takes null or a function.
func TestStandaloneRootCmdAndInstaller(t *testing.T) {
	dir := t.TempDir()
	hooks := filepath.Join(dir, "pb_hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "main.pb.js"), []byte(`
		if ($app.rootCmd) {
			$app.rootCmd.addCommand(new Command({ use: "hello", run: (cmd, args) => { $app.store().set("ran", args.join()) } }))
		}
		$app.onServe().bindFunc((e) => { e.installerFunc = e.app.store().get("own") ? (() => {}) : null; return e.next() })
	`), 0o644); err != nil {
		t.Fatal(err)
	}
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: filepath.Join(dir, "pb_data")})
	if err := Register(app, Config{HooksDir: hooks, MigrationsDir: filepath.Join(dir, "pb_migrations")}); err != nil {
		t.Fatal(err)
	}
	app.RootCmd.SetArgs([]string{"hello", "a", "b"})
	if err := app.RootCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := app.Store().Get("ran"); got != "a,b" {
		t.Fatalf("the command got %v, want a,b", got)
	}
	if err := app.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.ResetBootstrapState() }()
	for _, own := range []bool{false, true} {
		app.Store().Set("own", own)
		router, err := apis.NewRouter(app)
		if err != nil {
			t.Fatal(err)
		}
		e := &core.ServeEvent{App: app, Router: router, InstallerFunc: func(core.App, *core.Record, string) error { return nil }}
		if err := app.OnServe().Trigger(e); err != nil {
			t.Fatal(err)
		}
		if (e.InstallerFunc != nil) != own {
			t.Errorf("own installer %v: set %v", own, e.InstallerFunc != nil)
		}
	}
}
