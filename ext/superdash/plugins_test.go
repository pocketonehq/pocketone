package superdash

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
	"pocketone.dev/ext/extkit"
)

// named is an extension with an empty plugin.
type named struct{ ext, plugin string }

func (n named) Name() string { return n.ext }
func (n named) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("dashboard.plugin/v1")}
}
func (n named) Register(app core.App, _ extkit.Config) error {
	pluginv1.Contract.Provide(app, pluginv1.Plugin{Name: n.plugin, Files: fstest.MapFS{}})
	return nil
}

func TestPluginNames(t *testing.T) {
	t.Parallel()
	for names, ok := range map[string]bool{"notes": true, "my-notes": true, "assets": false, "login": false, "collections": false, "No": false, "a/b": false, "": false, "a a": false} {
		app, err := tests.NewTestApp()
		if err != nil {
			t.Fatal(err)
		}
		var exts []extkit.Extension
		for i, n := range strings.Split(names, " ") {
			exts = append(exts, named{fmt.Sprint("ext-", i), n})
		}
		if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := sources(app); (err == nil) != ok {
			t.Errorf("%q: %v", names, err)
		}
		app.Cleanup()
	}
}
