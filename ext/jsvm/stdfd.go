package jsvm

import (
	"context"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"syscall"

	"pocketone.dev/ext/extkit/js"
)

// maxOpenFiles is how many files an app's JS, its workers' included, may hold open at once, so one app can't use up the
// process's.
const maxOpenFiles = 256

// openFiles are the files JS opened with fs.open, by the number JS knows them as (not the system's). What an app
// leaves open is closed with its VM.
type openFiles struct {
	mu   sync.Mutex
	m    map[int]*openFile
	app  *atomic.Int64 // how many the app has
	done bool
}

type openFile struct {
	*os.File
	append bool
}

func (o *openFiles) add(f *os.File, appending bool) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.done || !takeOne(o.app, maxOpenFiles) {
		_ = f.Close()
		return 0, syscall.EMFILE
	}
	if o.m == nil {
		o.m = map[int]*openFile{}
	}
	fd := 3
	for o.m[fd] != nil {
		fd++
	}
	o.m[fd] = &openFile{f, appending}
	return fd, nil
}

func (o *openFiles) get(fd int, remove bool) (*openFile, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	f := o.m[fd]
	if f == nil {
		return nil, syscall.EBADF
	}
	if remove {
		delete(o.m, fd)
		o.app.Add(-1)
	}
	return f, nil
}

func (o *openFiles) closeAll() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.done = true
	for _, f := range o.m {
		_ = f.Close()
		o.app.Add(-1)
	}
	o.m = nil
}

// fdFiles is the VM's open files, made at the first fs.open.
func (vm *VM) fdFiles() *openFiles {
	vm.openOnce.Do(func() { vm.open.app = &vm.inUse.files; context.AfterFunc(vm.base, vm.open.closeAll) })
	return &vm.open
}

// fdOp runs one call on an open file. n is how many bytes to read, or the length to cut to; at < 0 is the file's own
// position.
func fdOp(fsys js.FileSystem, files *openFiles, limit int64, op, p string, fd int, data []byte, flag int, perm uint32, n, at float64) *fsResult {
	fail := func(err error) *fsResult {
		if err == nil {
			return &fsResult{}
		}
		return fsError(err)
	}
	if op == "open" {
		f, err := openRegular(fsys, p, flag, os.FileMode(perm&0o777))
		if err == nil {
			fd, err = files.add(f, flag&os.O_APPEND != 0)
		}
		if err != nil {
			return fail(err)
		}
		return &fsResult{N: fd}
	}
	f, err := files.get(fd, op == "close")
	if err != nil {
		return fail(err)
	}
	switch op {
	case "close":
		return fail(f.Close())
	case "read":
		b := make([]byte, int(min(n, float64(limit))))
		var got int
		if at >= 0 {
			got, err = f.ReadAt(b, int64(at))
		} else {
			got, err = f.Read(b)
		}
		if err != nil && err != io.EOF {
			return fail(err)
		}
		return &fsResult{Data: b[:got], N: got}
	case "readAll":
		b, err := io.ReadAll(io.LimitReader(f, limit+1))
		if err != nil {
			return fail(err)
		}
		if int64(len(b)) > limit {
			return &fsResult{Code: "ERR_FS_FILE_TOO_LARGE", Message: fsLimitError{int64(len(b)), limit}.Error()}
		}
		return &fsResult{Data: b, N: len(b)}
	case "write":
		var wrote int
		if at >= 0 && !f.append {
			wrote, err = f.WriteAt(data, int64(at))
		} else {
			wrote, err = f.Write(data)
		}
		if err != nil {
			return fail(err)
		}
		return &fsResult{N: wrote}
	case "stat":
		i, err := f.Stat()
		if err != nil {
			return fail(err)
		}
		return &fsResult{Stat: statOf(i)}
	case "sync":
		return fail(f.Sync())
	case "truncate":
		return fail(f.Truncate(int64(n)))
	case "chmod":
		return fail(f.Chmod(os.FileMode(perm & 0o777)))
	}
	return &fsResult{Code: "ERR_METHOD_NOT_IMPLEMENTED", Message: "fs: " + op + " isn't supported"}
}
