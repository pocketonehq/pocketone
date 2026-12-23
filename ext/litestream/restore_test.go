package litestream

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// stagedDir lays out a data dir with a live data.db and a staged restore.
func stagedDir(t *testing.T, p pending) (dataDir, dir string) {
	t.Helper()
	dataDir = t.TempDir()
	dir = filepath.Join(dataDir, DirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dataDir, "data.db"), "current")
	write(t, filepath.Join(dir, pendingDBName), "restored")
	if err := writeJSON(filepath.Join(dir, pendingName), p); err != nil {
		t.Fatal(err)
	}
	return dataDir, dir
}

func write(t *testing.T, path, s string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return "<" + err.Error() + ">"
	}
	return string(b)
}

// A crash after the live database was moved aside, before the staged one took its place: the next start finishes
// the swap and keeps the moved-aside database as before-restore.db (it used to delete it first, the only copy).
func TestApplyPendingResumesAfterCrash(t *testing.T) {
	dataDir, dir := stagedDir(t, pending{At: time.Now().Add(-time.Hour), StagedAt: time.Now(), Swapping: true})
	write(t, filepath.Join(dataDir, "data.db-wal"), "current-wal")
	// the crash: data.db and its WAL were renamed to before-restore.db
	if err := os.Rename(filepath.Join(dataDir, "data.db"), filepath.Join(dir, beforeName)); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dataDir, "data.db-wal"), filepath.Join(dir, beforeName+"-wal")); err != nil {
		t.Fatal(err)
	}
	swapped, err := applyPending(dataDir)
	if err != nil || !swapped {
		t.Fatalf("swapped %v, err %v", swapped, err)
	}
	if got := read(t, filepath.Join(dataDir, "data.db")); got != "restored" {
		t.Fatalf("data.db = %q", got)
	}
	if got := read(t, filepath.Join(dir, beforeName)); got != "current" {
		t.Fatalf("before-restore.db = %q, want the database from before the restore", got)
	}
	if got := read(t, filepath.Join(dir, beforeName+"-wal")); got != "current-wal" {
		t.Fatalf("before-restore.db-wal = %q", got)
	}
}

// A crash after the staged database took data.db's place, before the marker was removed: the restore is done, so the
// next start records it as done (not as "staged database missing") and leaves both databases alone.
func TestApplyPendingFinishesAfterCrash(t *testing.T) {
	dataDir, dir := stagedDir(t, pending{At: time.Now().Add(-time.Hour), StagedAt: time.Now(), Swapping: true})
	if err := os.Rename(filepath.Join(dataDir, "data.db"), filepath.Join(dir, beforeName)); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, pendingDBName), filepath.Join(dataDir, "data.db")); err != nil {
		t.Fatal(err)
	}
	swapped, err := applyPending(dataDir)
	if err != nil || !swapped {
		t.Fatalf("swapped %v, err %v", swapped, err)
	}
	if read(t, filepath.Join(dataDir, "data.db")) != "restored" || read(t, filepath.Join(dir, beforeName)) != "current" {
		t.Fatal("databases moved")
	}
	if l := readLastRestore(dataDir); l == nil || l.Error != "" {
		t.Fatalf("last restore: %+v", l)
	}
	if _, err := os.Stat(filepath.Join(dir, pendingName)); !os.IsNotExist(err) {
		t.Fatal("pending.json left behind")
	}
}

// A restore staged long before the start, with the live database written since (the restart after staging failed
// and the app kept running), is dropped: swapping it in would lose everything written since.
func TestApplyPendingDropsStaleRestore(t *testing.T) {
	staged := time.Now().Add(-2 * time.Hour)
	dataDir, dir := stagedDir(t, pending{At: staged.Add(-time.Hour), StagedAt: staged})
	swapped, err := applyPending(dataDir) // data.db was just written: after the restore was staged
	if err != nil || swapped {
		t.Fatalf("swapped %v, err %v", swapped, err)
	}
	if got := read(t, filepath.Join(dataDir, "data.db")); got != "current" {
		t.Fatalf("data.db = %q", got)
	}
	if l := readLastRestore(dataDir); l == nil || !strings.Contains(l.Error, "changed after") {
		t.Fatalf("last restore: %+v", l)
	}
	for _, f := range []string{pendingName, pendingDBName} {
		if _, err := os.Stat(filepath.Join(dir, f)); !os.IsNotExist(err) {
			t.Fatalf("%s left behind", f)
		}
	}
}

// Staged with the server stopped and started later: nothing wrote the database in between, so it applies however
// long ago it was staged.
func TestApplyPendingOldButUntouched(t *testing.T) {
	staged := time.Now().Add(-2 * time.Hour)
	dataDir, _ := stagedDir(t, pending{At: staged.Add(-time.Hour), StagedAt: staged})
	old := staged.Add(-time.Minute)
	if err := os.Chtimes(filepath.Join(dataDir, "data.db"), old, old); err != nil {
		t.Fatal(err)
	}
	swapped, err := applyPending(dataDir)
	if err != nil || !swapped || read(t, filepath.Join(dataDir, "data.db")) != "restored" {
		t.Fatalf("swapped %v, err %v", swapped, err)
	}
}
