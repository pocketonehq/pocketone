package binary

import (
	"context"
	"path/filepath"

	"pocketone.dev/ext/config"
	"pocketone.dev/ext/jsvm"
)

// checkSyntax is `check`'s parser: the QuickJS engine, with the settings of the checked folder's own pocketone.yaml. An
// app that runs PocketBase's engine, or keeps its hooks or migrations in other folders, isn't checked.
func checkSyntax(ctx context.Context, dir string, found func(file string, line int, message string, whenRun bool)) error {
	var app config.AppConfig
	var quickjs jsvm.Settings
	cfg, err := config.Read(config.Options{Dir: dir})
	if err == nil {
		_, err = cfg.DecodeSection(config.App.Name(), &app)
	}
	if err == nil {
		_, err = cfg.DecodeSection(jsvm.Section.Name(), &quickjs)
	}
	if err != nil {
		// a pocketone.yaml that can't be read here (a variable only the server has): report only what fails either way
		app, quickjs = config.AppConfig{}, jsvm.Settings{Strict: new(bool)}
	}
	if app.JSVM == engineGoja || movedTo(cfg, dir, app.HooksDir, "pb_hooks") || movedTo(cfg, dir, app.MigrationsDir, "pb_migrations") {
		return nil
	}
	return quickjs.CheckSyntax(ctx, dir, found)
}

// movedTo reports whether the config's folder setting is another folder than the usual one in dir.
func movedTo(cfg *config.Config, dir, setting, usual string) bool {
	if setting == "" {
		return false
	}
	a, err1 := filepath.Abs(cfg.ResolvePath(setting))
	b, err2 := filepath.Abs(filepath.Join(dir, usual))
	return err1 != nil || err2 != nil || a != b
}
