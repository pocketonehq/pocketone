package sandbox

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"pocketone.dev/ext/extkit/js"
)

// FileSystem implements the jsvm extension method: Node's fs module reaches the app's folder only, through the same
// os.Root as $os.
func (s *Sandbox) FileSystem(js.Runtime) js.FileSystem {
	if err := s.open(); err != nil {
		panic(err)
	}
	return files{s}
}

type files struct{ s *Sandbox }

// on runs f with p's path inside the root.
func on[T any](s *Sandbox, p string, f func(string) (T, error)) (T, error) {
	r, err := s.rel(p)
	if err != nil {
		var none T
		return none, err
	}
	return f(r)
}

func do(s *Sandbox, p string, f func(string) error) error {
	r, err := s.rel(p)
	if err != nil {
		return err
	}
	return f(r)
}

func (f files) two(a, b string, op func(string, string) error) error {
	return do(f.s, a, func(a string) error { return do(f.s, b, func(b string) error { return op(a, b) }) })
}

func (f files) OpenFile(p string, flag int, perm fs.FileMode) (*os.File, error) {
	return on(f.s, p, func(r string) (*os.File, error) { return f.s.root.OpenFile(r, flag, perm) })
}
func (f files) Stat(p string) (fs.FileInfo, error)  { return on(f.s, p, f.s.root.Stat) }
func (f files) Lstat(p string) (fs.FileInfo, error) { return on(f.s, p, f.s.root.Lstat) }
func (f files) ReadDir(p string) ([]fs.DirEntry, error) {
	r, err := f.s.fsPath(p)
	if err != nil {
		return nil, err
	}
	return fs.ReadDir(f.s.root.FS(), r)
}
func (f files) Mkdir(p string, perm fs.FileMode) error {
	return do(f.s, p, func(r string) error { return f.s.root.Mkdir(r, perm) })
}
func (f files) MkdirAll(p string, perm fs.FileMode) error {
	return do(f.s, p, func(r string) error { return f.s.root.MkdirAll(r, perm) })
}
func (f files) Remove(p string) error             { return do(f.s, p, f.s.root.Remove) }
func (f files) RemoveAll(p string) error          { return do(f.s, p, f.s.root.RemoveAll) }
func (f files) Rename(from, to string) error      { return f.two(from, to, f.s.root.Rename) }
func (f files) Link(from, to string) error        { return f.two(from, to, f.s.root.Link) }
func (f files) Readlink(p string) (string, error) { return on(f.s, p, f.s.root.Readlink) }

// Symlink refuses: the root never follows a link out of the folder, but the host's own tools (backups, a deploy)
// might.
func (f files) Symlink(string, string) error { return fmt.Errorf("fs.symlink: %w", ErrSandboxed) }

func (f files) RealPath(p string) (string, error) {
	return on(f.s, p, func(r string) (string, error) {
		if _, err := f.s.root.Stat(r); err != nil { // refuses a path that leads out
			return "", err
		}
		real, err := filepath.EvalSymlinks(filepath.Join(f.s.dir, r))
		if err != nil {
			return "", err
		}
		if r, err = f.s.rel(real); err != nil {
			return "", err
		}
		return f.s.abs(r), nil
	})
}
func (f files) Chmod(p string, perm fs.FileMode) error {
	return do(f.s, p, func(r string) error { return f.s.root.Chmod(r, perm) })
}
func (f files) Chtimes(p string, atime, mtime time.Time) error {
	return do(f.s, p, func(r string) error { return f.s.root.Chtimes(r, atime, mtime) })
}
func (f files) Getwd() (string, error) { return f.s.dir, nil }
func (f files) TempDir() string        { return f.s.tempDir() }

// tempDir is the app's own folder for temporary files.
func (s *Sandbox) tempDir() string {
	_ = s.root.MkdirAll(filepath.Join("pb_data", ".pocker_tmp"), 0o755)
	return s.abs("pb_data/.pocker_tmp")
}
