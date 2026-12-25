package pages

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
)

// tree is a site's files, opened for one request or one build. Close it when done.
type tree struct {
	fs.FS
	closers []io.Closer
}

func (t *tree) Close() {
	for _, c := range t.closers {
		c.Close()
	}
}

func (t *tree) Open(name string) (fs.File, error)          { return t.FS.Open(path.Clean(name)) }
func (t *tree) Stat(name string) (fs.FileInfo, error)      { return fs.Stat(t.FS, path.Clean(name)) }
func (t *tree) ReadFile(name string) ([]byte, error)       { return fs.ReadFile(t.FS, path.Clean(name)) }
func (t *tree) ReadDir(name string) ([]fs.DirEntry, error) { return fs.ReadDir(t.FS, path.Clean(name)) }

// openDir opens a folder on disk. Names in it can't reach outside it (os.Root).
func openDir(dir string) (*tree, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &tree{FS: root.FS(), closers: []io.Closer{root}}, nil
}

// joined is several file trees as one folder. For a file more than one has, the last one's is used.
type joined struct {
	layers []layer
	own    []string // files only the first layer may have
}

type layer struct {
	at    string // the folder its files are in, "" for the top
	files fs.FS
}

// in is name as the layer's own files call it.
func (l layer) in(name string) (string, bool) {
	if l.at == "" {
		return name, true
	}
	if name == l.at {
		return ".", true
	}
	return strings.CutPrefix(name, l.at+"/")
}

// sameFile are the names a file goes by when it's replaced: a template's in every format, a framework file's as .ts and
// .js. Others only have their own.
func sameFile(name string) []string {
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	switch {
	case templateExt[ext]:
		var out []string
		for e := range templateExt {
			out = append(out, stem+e)
		}
		return out
	case codeExts[ext] && strings.HasPrefix(path.Base(name), "+"):
		return []string{stem + ".ts", stem + ".js"}
	}
	return []string{name}
}

// find is the layer whose name is used, and its name there.
func (j *joined) find(op, name string) (layer, string, error) {
	if !fs.ValidPath(name) {
		return layer{}, "", &fs.PathError{Op: op, Path: name, Err: fs.ErrInvalid}
	}
	for i, l := range slices.Backward(j.layers) {
		if i > 0 && j.isOwn(name) {
			continue
		}
		in, ok := l.in(name)
		if !ok {
			continue
		}
		if _, err := fs.Stat(l.files, in); err == nil {
			return l, in, nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return layer{}, "", err
		}
		for _, other := range sameFile(in) {
			if _, err := fs.Stat(l.files, other); err == nil {
				return layer{}, "", &fs.PathError{Op: op, Path: name, Err: fs.ErrNotExist}
			}
		}
	}
	return layer{}, "", &fs.PathError{Op: op, Path: name, Err: fs.ErrNotExist}
}

func (j *joined) isOwn(name string) bool {
	return slices.ContainsFunc(sameFile(name), func(n string) bool { return slices.Contains(j.own, n) })
}

// Open implements [fs.FS]. A folder opens as the last layer that has it; list one with ReadDir.
func (j *joined) Open(name string) (fs.File, error) {
	l, in, err := j.find("open", name)
	if err != nil {
		return nil, err
	}
	return l.files.Open(in)
}

// Stat implements [fs.StatFS].
func (j *joined) Stat(name string) (fs.FileInfo, error) {
	l, in, err := j.find("stat", name)
	if err != nil {
		return nil, err
	}
	return fs.Stat(l.files, in)
}

// ReadFile implements [fs.ReadFileFS].
func (j *joined) ReadFile(name string) ([]byte, error) {
	l, in, err := j.find("read", name)
	if err != nil {
		return nil, err
	}
	return fs.ReadFile(l.files, in)
}

// ReadDir implements [fs.ReadDirFS]: what every layer has in the folder, by name.
func (j *joined) ReadDir(name string) ([]fs.DirEntry, error) {
	entries := map[string]fs.DirEntry{}
	found := false
	for i, l := range j.layers {
		if rest, ok := l.above(name); ok { // the folder the layer is in, or one on the way to it
			found = true
			info, err := fs.Stat(l.files, ".")
			if err != nil {
				return nil, err
			}
			entries[rest] = fs.FileInfoToDirEntry(named{info, rest})
			continue
		}
		in, ok := l.in(name)
		if !ok {
			continue
		}
		list, err := fs.ReadDir(l.files, in)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		found = true
		for _, d := range list {
			if i > 0 && j.isOwn(path.Join(name, d.Name())) {
				continue
			}
			if !d.IsDir() {
				for _, other := range sameFile(d.Name()) {
					if e := entries[other]; e != nil && !e.IsDir() && !hasEntry(list, other) {
						delete(entries, other)
					}
				}
			}
			entries[d.Name()] = d
		}
	}
	if !found {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}
	out := make([]fs.DirEntry, 0, len(entries))
	for _, d := range entries {
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return out, nil
}

func hasEntry(list []fs.DirEntry, name string) bool {
	return slices.ContainsFunc(list, func(d fs.DirEntry) bool { return d.Name() == name })
}

// above is the next folder from name on the way to the layer's, when name is above it.
func (l layer) above(name string) (string, bool) {
	rest := l.at
	if name != "." {
		var ok bool
		if rest, ok = strings.CutPrefix(l.at, name+"/"); !ok {
			return "", false
		}
	}
	next, _, _ := strings.Cut(rest, "/")
	return next, next != ""
}

// named is a folder's info under another name: a layer's own top folder is called ".".
type named struct {
	fs.FileInfo
	name string
}

func (n named) Name() string { return n.name }
