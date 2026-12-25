package sandbox

import (
	"errors"
	"os"
	"testing"
)

// Close closes the folder handle; file access fails after it, and a sandbox closed before its first use never opens one.
func TestClose(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/a.txt", []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &Sandbox{Dir: dir}
	if err := s.open(); err != nil {
		t.Fatal(err)
	}
	if b, err := s.readFileCapped("a.txt"); err != nil || string(b) != "a" {
		t.Fatalf("before Close: %q, %v", b, err)
	}
	for range 2 {
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.readFileCapped("a.txt"); !errors.Is(err, os.ErrClosed) {
		t.Errorf("after Close: %v, want os.ErrClosed", err)
	}

	unused := &Sandbox{Dir: dir}
	if err := unused.Close(); err != nil {
		t.Fatal(err)
	}
	if err := unused.open(); !errors.Is(err, os.ErrClosed) || unused.root != nil {
		t.Errorf("open after Close: %v, want os.ErrClosed and no handle", err)
	}
}
