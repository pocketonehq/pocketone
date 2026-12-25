package jsvm

import (
	"os"
	"path/filepath"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit/js"
)

// Register stops the VM it made when a hook or migration file fails to load.
func TestRegisterClosesVMOnError(t *testing.T) {
	for _, file := range []string{"pb_hooks/bad.pb.js", "pb_migrations/1_bad.js"} {
		t.Run(file, func(t *testing.T) {
			dir := t.TempDir()
			for _, sub := range []string{"pb_hooks", "pb_migrations"} {
				if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, file), []byte(`throw new Error("no")`), 0o644); err != nil {
				t.Fatal(err)
			}
			var vm *VM
			app := core.NewBaseApp(core.BaseAppConfig{DataDir: filepath.Join(dir, "pb_data")})
			err := Register(app, Config{
				HooksDir:      filepath.Join(dir, "pb_hooks"),
				MigrationsDir: filepath.Join(dir, "pb_migrations"),
				Extensions:    []any{vmGrabber{&vm}},
			})
			if err == nil {
				t.Fatal("Register loaded a broken file")
			}
			select {
			case <-vm.done:
			default:
				t.Error("the VM is still open")
			}
		})
	}
}

type vmGrabber struct{ vm **VM }

func (g vmGrabber) OnInit(rt js.Runtime) { *g.vm = rt.(jsRuntime).vm }
