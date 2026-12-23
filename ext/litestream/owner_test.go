package litestream

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

// A second process opening the app (a CLI command while the server runs) doesn't swap a staged restore in under the
// server, which still has data.db open; the process that owns the data folder does.
func TestStagedRestoreAppliesOnlyInTheOwner(t *testing.T) {
	dataDir, _ := stagedDir(t, pending{At: time.Now().Add(-time.Hour), StagedAt: time.Now()})
	server, err := lockFile(filepath.Join(dataDir, DirName, ownerLockName)) // another process: the running server
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, DirName, ownerLockName), []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	swapped, owner, err := applyIfOwner(dataDir)
	if took := time.Since(start); took > ownerWait/2 {
		t.Fatalf("waited %s for another process's lock", took)
	}
	if err != nil || swapped || owner {
		t.Fatalf("with the server running: swapped %v, owner %v, err %v", swapped, owner, err)
	}
	if got := read(t, filepath.Join(dataDir, "data.db")); got != "current" {
		t.Fatalf("a CLI process swapped the restore in under the server: data.db = %q", got)
	}
	server()
	swapped, owner, err = applyIfOwner(dataDir)
	if err != nil || !swapped || !owner {
		t.Fatalf("once the server stopped: swapped %v, owner %v, err %v", swapped, owner, err)
	}
	if got := read(t, filepath.Join(dataDir, "data.db")); got != "restored" {
		t.Fatalf("data.db = %q, want the restore", got)
	}
	// the same process bootstrapping the app again (an in-process restart) still owns it
	if _, owner, err := applyIfOwner(dataDir); err != nil || !owner {
		t.Fatalf("re-bootstrap in the owning process: owner %v, err %v", owner, err)
	}
	releaseOwner(dataDir)
}

// `litestream restore` in place refuses while another process (the server) holds the data folder.
func TestRestoreCommandRefusesWithServerRunning(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	os.MkdirAll(filepath.Join(app.DataDir(), DirName), 0o755)
	server, err := lockFile(filepath.Join(app.DataDir(), DirName, ownerLockName))
	if err != nil {
		t.Fatal(err)
	}
	defer server()
	cmd := New(Config{}).Command(app)
	cmd.SetArgs([]string{"restore", "--at", time.Now().Add(-time.Minute).Format(time.RFC3339)})
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	err = cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "server is running") {
		t.Fatalf("restore with the server running: %v", err)
	}
	if _, err := os.Stat(filepath.Join(app.DataDir(), DirName, pendingName)); !os.IsNotExist(err) {
		t.Fatalf("a restore was staged: %v", err)
	}
}
