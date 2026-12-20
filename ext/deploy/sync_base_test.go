package deploy

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// A server edit that lands after dev fetched the tree and before it pushed its own edit of the same file isn't
// overwritten: the push says what it was based on, the server refuses the changed file, and the next round saves
// the server's copy aside as a conflict, as it does for an edit it saw.
func TestSyncPushChecksBase(t *testing.T) {
	r := newP1Remote(t)
	ctx := context.Background()
	c := r.client(t, r.token(t, "_superusers", "test@example.com", ScopeDeploy, "remote", "remote:read"))
	project := t.TempDir()
	write := func(root, rel, content string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(root, rel string) string {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return "<missing>"
		}
		return string(b)
	}
	write(project, "pb_hooks/a.pb.js", "hook v1")
	write(project, "pb_hooks/gone.pb.js", "to delete")
	s, err := NewSyncer(c, SyncOptions{CollectOptions: CollectOptions{Dir: project}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Sync(ctx); err != nil {
		t.Fatal(err)
	}

	write(project, "pb_hooks/a.pb.js", "hook mine")
	os.Remove(filepath.Join(project, "pb_hooks/gone.pb.js"))
	s.beforePush = func() { // the server edits both after dev's fetch
		write(r.dir, "pb_hooks/a.pb.js", "hook theirs")
		write(r.dir, "pb_hooks/gone.pb.js", "edited on the server")
		s.beforePush = nil
	}
	if err := s.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	if got := read(project, ".pocketone/conflicts/pb_hooks/a.pb.js"); got != "hook theirs" {
		t.Fatalf("the server's edit made during the sync was lost (conflict copy %q, server %q)", got, read(r.dir, "pb_hooks/a.pb.js"))
	}
	if got := read(r.dir, "pb_hooks/a.pb.js"); got != "hook mine" {
		t.Fatalf("server a.pb.js = %q, want ours after the conflict", got)
	}
	// deleted here, changed there: the change wins (comes back down), as when dev sees it in time
	if got, here := read(r.dir, "pb_hooks/gone.pb.js"), read(project, "pb_hooks/gone.pb.js"); got != "edited on the server" || here != "edited on the server" {
		t.Fatalf("a delete removed a file the server changed meanwhile: server %q, here %q", got, here)
	}
}
