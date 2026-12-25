package extkit

import (
	"context"
	"runtime"
	"testing"
	"time"
	"weak"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func callOn(owner any, op string) error {
	g := &Guard[accessIface]{w: accessWire, owner: owner, impl: ownersImpl{}}
	_, err := Run(context.Background(), g, Auth{}, op, &ownedIn{}, func(*ownedIn) (struct{}, error) { return struct{}{}, nil })
	return err
}

// An app's action hooks fire for its own calls only, and neither they nor a call keep the app in memory.
func TestActionHooksBelongToTheApp(t *testing.T) {
	fired := map[string]int{}
	var apps []weak.Pointer[core.BaseApp]
	func() {
		for _, name := range []string{"a", "b"} {
			app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
			apps = append(apps, weak.Make(app))
			accessWire.On(app, "open").BindFunc(func(e *CallEvent) error { _ = app; fired[name]++; return e.Next() })
			for range len(apps) { // a once, b twice
				if err := callOn(app, "open"); err != nil {
					t.Fatal(err)
				}
			}
		}
	}()
	if fired["a"] != 1 || fired["b"] != 2 {
		t.Errorf("hooks fired %v, want a once and b twice", fired)
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		runtime.GC()
		if apps[0].Value() == nil && apps[1].Value() == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("an app nothing uses any more is still in memory")
		}
	}
}

// A call leaves nothing behind for an owner without hooks: each transaction has an app of its own.
func TestCallKeepsNoHooks(t *testing.T) {
	app := newBootstrapped(t)
	for range 3 {
		if err := app.RunInTransaction(func(tx core.App) error { return callOn(tx, "open") }); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(accessWire.hooksOf(app).m); n != 0 {
		t.Errorf("%d owners kept after calls without hooks", n)
	}
}
