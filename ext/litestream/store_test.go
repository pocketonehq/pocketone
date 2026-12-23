package litestream

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// With every snapshot slot taken by other apps, an app waits for one before its snapshot, and can stop meanwhile.
func TestSnapshotsWaitForASlot(t *testing.T) {
	p := New(Config{SnapshotInterval: time.Second, Logger: quiet})
	defer p.Close(context.Background())
	for range maxSnapshots {
		p.snapshots <- struct{}{}
	}
	snapshots := func(dir string) int {
		files, _ := filepath.Glob(filepath.Join(dir, DirName, "replica", "ltx", "9", "*.ltx"))
		return len(files)
	}
	dir, other := t.TempDir(), t.TempDir()
	ta, tb := startTestApp(t, p, dir), startTestApp(t, p, other)
	defer ta.stop()
	time.Sleep(3 * time.Second)
	if n := snapshots(dir) + snapshots(other); n != 0 {
		t.Fatalf("%d snapshots written with no slot free", n)
	}
	start := time.Now()
	tb.stop()
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("stopping an app that waits for a slot took %v", d)
	}
	<-p.snapshots
	for end := time.Now().Add(10 * time.Second); snapshots(dir) == 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no snapshot after a slot came free")
		}
	}
}
