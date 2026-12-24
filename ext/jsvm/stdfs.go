package jsvm

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"pocketone.dev/ext/extkit/js"
)

// Node's fs module (std/fs.js) on a js.FileSystem: the sandbox's, or the whole disk.

type osFS struct{}

func (osFS) OpenFile(p string, flag int, perm fs.FileMode) (*os.File, error) {
	return os.OpenFile(p, flag, perm)
}
func (osFS) Stat(p string) (fs.FileInfo, error)             { return os.Stat(p) }
func (osFS) Lstat(p string) (fs.FileInfo, error)            { return os.Lstat(p) }
func (osFS) ReadDir(p string) ([]fs.DirEntry, error)        { return os.ReadDir(p) }
func (osFS) Mkdir(p string, perm fs.FileMode) error         { return os.Mkdir(p, perm) }
func (osFS) MkdirAll(p string, perm fs.FileMode) error      { return os.MkdirAll(p, perm) }
func (osFS) Remove(p string) error                          { return os.Remove(p) }
func (osFS) RemoveAll(p string) error                       { return os.RemoveAll(p) }
func (osFS) Rename(from, to string) error                   { return os.Rename(from, to) }
func (osFS) Link(from, to string) error                     { return os.Link(from, to) }
func (osFS) Symlink(target, p string) error                 { return os.Symlink(target, p) }
func (osFS) Readlink(p string) (string, error)              { return os.Readlink(p) }
func (osFS) Chmod(p string, perm fs.FileMode) error         { return os.Chmod(p, perm) }
func (osFS) Chtimes(p string, atime, mtime time.Time) error { return os.Chtimes(p, atime, mtime) }
func (osFS) Getwd() (string, error)                         { return os.Getwd() }
func (osFS) TempDir() string                                { return os.TempDir() }
func (osFS) RealPath(p string) (string, error) {
	p, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", err
	}
	return filepath.Abs(p)
}

func (vm *VM) files() js.FileSystem {
	if vm.FileSystem != nil {
		return vm.FileSystem
	}
	return osFS{}
}

// fsResult is what one file call returns. Code is Node's error code ("ENOENT"), "" when it worked.
type fsResult struct {
	Code, Message string
	Data          []byte
	Text          string
	N             int // bytes read or written, or an open file's number
	Stat          []float64
	Entries       []string // name, then its type, for each entry of a folder
}

// fsCodes are the errors Go names on every platform; the rest go by errno.
var fsCodes = []struct {
	err  error
	code string
	msg  string
}{
	{syscall.ENOTEMPTY, "ENOTEMPTY", "directory not empty"},
	{syscall.EEXIST, "EEXIST", "file already exists"},
	{syscall.EISDIR, "EISDIR", "illegal operation on a directory"},
	{syscall.ENOTDIR, "ENOTDIR", "not a directory"},
	{syscall.ELOOP, "ELOOP", "too many symbolic links encountered"},
	{syscall.EXDEV, "EXDEV", "cross-device link not permitted"},
	{syscall.ENOSPC, "ENOSPC", "no space left on device"},
	{syscall.EMFILE, "EMFILE", "too many open files"},
	{syscall.EROFS, "EROFS", "read-only file system"},
	{syscall.EBADF, "EBADF", "bad file descriptor"},
	{syscall.EINVAL, "EINVAL", "invalid argument"},
	{syscall.ENAMETOOLONG, "ENAMETOOLONG", "name too long"},
	{syscall.EPERM, "EPERM", "operation not permitted"},
	{fs.ErrNotExist, "ENOENT", "no such file or directory"},
	{fs.ErrExist, "EEXIST", "file already exists"},
	{fs.ErrClosed, "EBADF", "bad file descriptor"},
	{fs.ErrPermission, "EACCES", "permission denied"},
}

func fsError(err error) *fsResult {
	for _, c := range fsCodes {
		if errors.Is(err, c.err) {
			return &fsResult{Code: c.code, Message: c.msg}
		}
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err // the path is added in JS
	}
	return &fsResult{Code: "EACCES", Message: err.Error()}
}

type fsLimitError struct{ size, limit int64 }

func (e fsLimitError) Error() string {
	return fmt.Sprintf("file size (%d bytes) is over this app's JS memory limit of %d bytes", e.size, e.limit)
}

func fileType(m fs.FileMode) string {
	switch {
	case m.IsRegular():
		return "f"
	case m.IsDir():
		return "d"
	case m&fs.ModeSymlink != 0:
		return "l"
	case m&fs.ModeNamedPipe != 0:
		return "p"
	case m&fs.ModeSocket != 0:
		return "s"
	case m&fs.ModeCharDevice != 0:
		return "c"
	}
	return "b"
}

// statOf is [mode, size, mtime ms, atime ms, ctime ms, birthtime ms, ino, dev, nlink, uid, gid].
func statOf(i fs.FileInfo) []float64 {
	mode := float64(i.Mode().Perm())
	switch fileType(i.Mode()) {
	case "f":
		mode += 0o100000
	case "d":
		mode += 0o040000
	case "l":
		mode += 0o120000
	case "p":
		mode += 0o010000
	case "s":
		mode += 0o140000
	case "c":
		mode += 0o020000
	default:
		mode += 0o060000
	}
	ms := float64(i.ModTime().UnixNano()) / 1e6
	out := []float64{mode, float64(i.Size()), ms, ms, ms, ms, 0, 0, 1, 0, 0}
	sysStat(i, out)
	return out
}

func fsTime(ms float64) time.Time { return time.Unix(0, int64(ms*1e6)) }

// fsOp runs one file call: op on path a (and b), with data, a flag or mode, and two numbers. It runs on the loop for
// the Sync functions and on a goroutine of its own for the others.
func fsOp(fsys js.FileSystem, limit int64, op, a, b string, data []byte, flag int, perm uint32, x, y float64) *fsResult {
	mode := fs.FileMode(perm & 0o777)
	fail := func(err error) *fsResult {
		if err == nil {
			return &fsResult{}
		}
		var l fsLimitError
		if errors.As(err, &l) {
			return &fsResult{Code: "ERR_FS_FILE_TOO_LARGE", Message: l.Error()}
		}
		return fsError(err)
	}
	info := func(i fs.FileInfo, err error) *fsResult {
		if err != nil {
			return fail(err)
		}
		return &fsResult{Stat: statOf(i)}
	}
	switch op {
	case "read":
		f, err := openRegular(fsys, a, os.O_RDONLY, 0)
		if err != nil {
			return fail(err)
		}
		defer f.Close()
		if i, err := f.Stat(); err == nil && i.Size() > limit {
			return fail(fsLimitError{i.Size(), limit})
		}
		out, err := io.ReadAll(io.LimitReader(f, limit+1))
		if err != nil {
			return fail(err)
		}
		if int64(len(out)) > limit {
			return fail(fsLimitError{int64(len(out)), limit})
		}
		return &fsResult{Data: out}
	case "write":
		f, err := openRegular(fsys, a, flag, mode)
		if err != nil {
			return fail(err)
		}
		_, err = f.Write(data)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		return fail(err)
	case "copy":
		return fail(copyFile(fsys, a, b, flag))
	case "truncate":
		f, err := openRegular(fsys, a, os.O_WRONLY, 0)
		if err != nil {
			return fail(err)
		}
		defer f.Close()
		return fail(f.Truncate(int64(x)))
	case "stat":
		return info(fsys.Stat(a))
	case "lstat":
		return info(fsys.Lstat(a))
	case "readdir":
		es, err := fsys.ReadDir(a)
		if err != nil {
			return fail(err)
		}
		r := &fsResult{Entries: make([]string, 0, 2*len(es))}
		for _, e := range es {
			r.Entries = append(r.Entries, e.Name(), fileType(e.Type()))
		}
		return r
	case "mkdir":
		return fail(fsys.Mkdir(a, mode))
	case "mkdirAll":
		if i, err := fsys.Stat(a); err == nil && !i.IsDir() {
			return fail(syscall.EEXIST)
		}
		return fail(fsys.MkdirAll(a, mode))
	case "mkdtemp":
		for range 100 {
			p := a + strconv.FormatUint(rand.Uint64N(36*36*36*36*36*35)+36*36*36*36*36, 36)
			err := fsys.Mkdir(p, 0o700)
			if err == nil {
				return &fsResult{Text: p}
			}
			if !errors.Is(err, fs.ErrExist) {
				return fail(err)
			}
		}
		return fail(fs.ErrExist)
	case "unlink":
		i, err := fsys.Lstat(a)
		if err == nil && i.IsDir() {
			return fail(syscall.EPERM)
		}
		if err == nil {
			err = fsys.Remove(a)
		}
		return fail(err)
	case "rmdir":
		i, err := fsys.Lstat(a)
		if err == nil && !i.IsDir() {
			return fail(syscall.ENOTDIR)
		}
		if err == nil {
			err = fsys.Remove(a)
		}
		return fail(err)
	case "removeAll":
		return fail(fsys.RemoveAll(a))
	case "rename":
		return fail(fsys.Rename(a, b))
	case "link":
		return fail(fsys.Link(a, b))
	case "symlink":
		return fail(fsys.Symlink(a, b))
	case "readlink", "realpath":
		f := fsys.Readlink
		if op == "realpath" {
			f = fsys.RealPath
		}
		p, err := f(a)
		if err != nil {
			return fail(err)
		}
		return &fsResult{Text: p}
	case "chmod":
		return fail(fsys.Chmod(a, mode))
	case "utimes":
		return fail(fsys.Chtimes(a, fsTime(x), fsTime(y)))
	}
	return &fsResult{Code: "ERR_METHOD_NOT_IMPLEMENTED", Message: "fs: " + op + " isn't supported"}
}

// openRegular opens a file, refusing folders the way Node does, and pipes and devices, which could block for good.
func openRegular(fsys js.FileSystem, p string, flag int, perm fs.FileMode) (*os.File, error) {
	if i, err := fsys.Stat(p); err == nil {
		if i.IsDir() {
			return nil, syscall.EISDIR
		}
		if !i.Mode().IsRegular() {
			return nil, syscall.EINVAL
		}
	}
	return fsys.OpenFile(p, flag, perm)
}

func copyFile(fsys js.FileSystem, from, to string, excl int) error {
	in, err := openRegular(fsys, from, os.O_RDONLY, 0)
	if err != nil {
		return err
	}
	defer in.Close()
	i, err := in.Stat()
	if err != nil {
		return err
	}
	if o, err := fsys.Stat(to); err == nil && os.SameFile(i, o) {
		return nil // opening it for writing would empty it
	}
	flag := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if excl != 0 {
		flag = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}
	out, err := openRegular(fsys, to, flag, i.Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}
