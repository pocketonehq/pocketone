package superdash

import (
	_ "embed"
	"encoding/json"
	"io"
	"io/fs"
	"sort"
	"strings"
	"sync"
	"time"
)

// The icons are Lucide's (https://lucide.dev, ISC: icons/LICENSE), every one of the release in icons/VERSION.
// icons/update.go writes lucide.txt: an icon a line, sorted by name, each the name, a tab and what's inside its <svg>.
//
// One file, not one per icon: 2,500 files would be walked by everything that reads the repo or the site's folders. The
// text stays in the binary as it is. A page's code asks for an icon by name (pages/_private/ui.tsx), and only the ones
// asked for ever reach a JS runtime.
//
//go:embed icons/lucide.txt
var lucide string

//go:embed icons/VERSION
var lucideVersion string

// iconLines are where each line of lucide starts, found on first use.
var iconLines = sync.OnceValue(func() []int32 {
	at := make([]int32, 0, 3000)
	for i := 0; i < len(lucide); i = i + strings.IndexByte(lucide[i:], '\n') + 1 {
		at = append(at, int32(i))
	}
	return at
})

func iconLine(i int) (name, inside string) {
	at := iconLines()
	line := lucide[at[i]:]
	line = line[:strings.IndexByte(line, '\n')]
	name, inside, _ = strings.Cut(line, "\t")
	return name, inside
}

// icon is what's inside the <svg> of the Lucide icon called name.
func icon(name string) (string, bool) {
	n := len(iconLines())
	i := sort.Search(n, func(i int) bool { got, _ := iconLine(i); return got >= name })
	if i == n {
		return "", false
	}
	got, inside := iconLine(i)
	return inside, got == name
}

// An Icon is one found by [findIcons].
type Icon struct {
	Name   string `json:"name"`
	Inside string `json:"inside"`
}

// findIcons are the icons with every word of search in their name, up to limit of them, and how many there are in all.
func findIcons(search string, limit int) (found []Icon, total int) {
	words := strings.Fields(strings.ToLower(search))
	for i := range iconLines() {
		name, inside := iconLine(i)
		ok := true
		for _, w := range words {
			ok = ok && strings.Contains(name, w)
		}
		if !ok {
			continue
		}
		if total++; len(found) < limit {
			found = append(found, Icon{name, inside})
		}
	}
	return found, total
}

// iconFiles is the site's folder _private/icons: <name>.json for each icon, holding what's inside its <svg> as a JSON
// string, which page code loads with require. It lists nothing: a file is there when asked for by name, so what walks
// the site's folders (the route table, the check for changed files) doesn't pass 2,500 entries.
type iconFiles struct{}

func (iconFiles) Open(name string) (fs.File, error) {
	if name == "." {
		return &iconFile{name: ".", dir: true}, nil
	}
	if n, ok := strings.CutSuffix(name, ".json"); ok {
		if inside, ok := icon(n); ok {
			text, _ := json.Marshal(inside)
			return &iconFile{name: name, text: string(text)}, nil
		}
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

type iconFile struct {
	name string
	text string
	dir  bool
	read int
}

func (f *iconFile) Stat() (fs.FileInfo, error) { return f, nil }
func (f *iconFile) Close() error               { return nil }
func (f *iconFile) Read(b []byte) (int, error) {
	if f.dir {
		return 0, &fs.PathError{Op: "read", Path: f.name, Err: fs.ErrInvalid}
	}
	if f.read >= len(f.text) {
		return 0, io.EOF
	}
	n := copy(b, f.text[f.read:])
	f.read += n
	return n, nil
}
func (f *iconFile) ReadDir(int) ([]fs.DirEntry, error) { return nil, nil }

func (f *iconFile) Name() string { return f.name }
func (f *iconFile) Size() int64  { return int64(len(f.text)) }
func (f *iconFile) Mode() fs.FileMode {
	if f.dir {
		return fs.ModeDir | 0o555
	}
	return 0o444
}
func (f *iconFile) ModTime() time.Time { return time.Time{} }
func (f *iconFile) IsDir() bool        { return f.dir }
func (f *iconFile) Sys() any           { return nil }
