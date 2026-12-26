package superdash

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	superdashv1 "pocketone.dev/ext/contracts/superdash/pages/v1"
	"pocketone.dev/ext/extkit"
)

// named is an extension with an empty folder of pages.
type named struct{ ext, folder string }

func (n named) Name() string { return n.ext }
func (n named) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("superdash.pages/v1")}
}
func (n named) Register(app core.App, _ extkit.Config) error {
	superdashv1.Contract.Provide(app, superdashv1.Pages{Name: n.folder, Files: fstest.MapFS{}})
	return nil
}

func TestFolderNames(t *testing.T) {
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
