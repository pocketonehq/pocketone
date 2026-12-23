package litestream

import (
	"context"
	"crypto/rand"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/superfly/ltx"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

// An app that stops while the background snapshot of its database is being written must not leave a cut-off file in
// its history: restores start from the newest snapshot.
func TestStopDuringSnapshot(t *testing.T) {
	for _, kind := range []string{"local", "storage"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			dir, served := t.TempDir(), t.TempDir()
			p := New(Config{SnapshotInterval: time.Second, Logger: quiet}) // a snapshot is nearly always being written
			defer p.Close(context.Background())
			root := filepath.Join(dir, DirName, "replica")
			if kind == "storage" {
				root = served
			}
			start := func() *testApp {
				app := core.NewBaseApp(core.BaseAppConfig{DataDir: dir})
				if kind == "storage" {
					app.OnFilesystemCreate().BindFunc(func(e *core.FilesystemCreateEvent) error {
						if e.Kind == Kind {
							fsys, err := filesystem.NewLocal(served)
							if err != nil {
								return err
							}
							e.Filesystem = fsys
						}
						return e.Next()
					})
				}
				return serveTestApp(t, p, app)
			}
			ta := start()
			if _, err := ta.app.DB().NewQuery("CREATE TABLE blobs (b BLOB)").Execute(); err != nil {
				t.Fatal(err)
			}
			for range 48 {
				b := make([]byte, 1<<20)
				_, _ = rand.Read(b)
				if _, err := ta.app.DB().NewQuery("INSERT INTO blobs VALUES ({:b})").Bind(map[string]any{"b": b}).Execute(); err != nil {
					t.Fatal(err)
				}
			}
			stopped := 0
			for i := range 4 {
				if i > 0 {
					ta = start()
				}
				if _, err := ta.app.DB().NewQuery("INSERT INTO blobs VALUES ('x')").Execute(); err != nil {
					t.Fatal(err)
				}
				if waitPartialSnapshot(root) {
					stopped++
				}
				ta.stop()
				time.Sleep(200 * time.Millisecond)
			}
			t.Logf("stopped during a snapshot: %d of 4", stopped)
			if stopped == 0 {
				t.Fatal("never stopped during a snapshot")
			}
			bad, good := 0, 0
			_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || !strings.HasSuffix(path, ".ltx") {
					return nil
				}
				f, err := os.Open(path)
				if err != nil {
					return nil
				}
				defer f.Close()
				if err := ltx.NewDecoder(f).Verify(); err != nil {
					bad++
					t.Errorf("damaged history file %s: %v", path[len(root):], err)
				} else {
					good++
				}
				return nil
			})
			t.Logf("history files: %d good, %d damaged", good, bad)
			ta = start()
			defer ta.stop()
			if err := restoreTo(context.Background(), p.appFor(ta.app), time.Now(), filepath.Join(t.TempDir(), "out.db")); err != nil {
				t.Errorf("restore: %v", err)
			}
		})
	}
}

// waitPartialSnapshot waits until a snapshot's temporary file is being written.
func waitPartialSnapshot(root string) bool {
	for end := time.Now().Add(4 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		found := false
		{
			_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() && !strings.HasSuffix(path, ".ltx") && strings.Contains(path, string(filepath.Separator)+"9"+string(filepath.Separator)) {
					if fi, err := d.Info(); err == nil && fi.Size() > 1<<20 {
						found = true
					}
				}
				return nil
			})
		}
		if found {
			return true
		}
	}
	return false
}
