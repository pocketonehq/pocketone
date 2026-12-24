package jsvm

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
)

// A package's "exports" and "imports" maps, as Node reads them: the first condition that holds wins, in the order the
// file lists them, so the maps are decoded with their order.

type exportMap struct {
	keys   []string
	values []any // string, nil, exportMap or []any
}

func (m exportMap) get(key string) (any, bool) {
	if i := slices.Index(m.keys, key); i >= 0 {
		return m.values[i], true
	}
	return nil, false
}

// packageJSON is what module resolution reads of a package.json.
type packageJSON struct {
	Name    string          `json:"name"`
	Type    string          `json:"type"`
	Main    string          `json:"main"`
	Exports json.RawMessage `json:"exports"`
	Imports json.RawMessage `json:"imports"`
}

func (m *moduleState) packageAt(dir string) (*packageJSON, bool) {
	b, ok := m.read(filepath.Join(dir, "package.json"))
	if !ok {
		return nil, false
	}
	var p packageJSON
	if json.Unmarshal(b, &p) != nil {
		return nil, false
	}
	return &p, true
}

// scope is the package the files in dir belong to: the nearest folder up with a package.json.
func (m *moduleState) scope(dir string) (string, *packageJSON, bool) {
	for d := dir; filepath.Base(d) != "node_modules"; d = filepath.Dir(d) {
		if p, ok := m.packageAt(d); ok {
			return d, p, true
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	return "", nil, false
}

func decodeExports(raw json.RawMessage) any {
	d := json.NewDecoder(bytes.NewReader(raw))
	v, err := decodeOrdered(d)
	if err != nil {
		return nil
	}
	return v
}

func decodeOrdered(d *json.Decoder) (any, error) {
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch t {
	case json.Delim('{'):
		var m exportMap
		for d.More() {
			k, err := d.Token()
			if err != nil {
				return nil, err
			}
			v, err := decodeOrdered(d)
			if err != nil {
				return nil, err
			}
			m.keys, m.values = append(m.keys, k.(string)), append(m.values, v)
		}
		_, err := d.Token()
		return m, err
	case json.Delim('['):
		var l []any
		for d.More() {
			v, err := decodeOrdered(d)
			if err != nil {
				return nil, err
			}
			l = append(l, v)
		}
		_, err := d.Token()
		return l, err
	}
	return t, nil
}

// exportTarget is the file "exports" gives for sub ("." or "./x"), relative to the package; "" when it gives none.
func exportTarget(raw json.RawMessage, sub string, esm bool) string {
	v := decodeExports(raw)
	m, ok := v.(exportMap)
	if !ok || len(m.keys) == 0 || !strings.HasPrefix(m.keys[0], ".") { // one entry, for the package itself
		if sub != "." {
			return ""
		}
		return pickTarget(v, "", esm)
	}
	return mapTarget(m, sub, esm)
}

// mapTarget looks key up in a map of paths: as it is, else by the longest pattern ("./features/*").
func mapTarget(m exportMap, key string, esm bool) string {
	if v, ok := m.get(key); ok && !strings.Contains(key, "*") {
		return pickTarget(v, "", esm)
	}
	best, bestStar := -1, ""
	for i, k := range m.keys {
		before, after, ok := strings.Cut(k, "*")
		if !ok || !strings.HasPrefix(key, before) || !strings.HasSuffix(key, after) || len(key) < len(k) {
			continue
		}
		if best >= 0 {
			if b, _, _ := strings.Cut(m.keys[best], "*"); len(before) < len(b) || len(before) == len(b) && len(k) <= len(m.keys[best]) {
				continue
			}
		}
		best, bestStar = i, key[len(before):len(key)-len(after)]
	}
	if best < 0 {
		return ""
	}
	return pickTarget(m.values[best], bestStar, esm)
}

// pickTarget resolves a target's conditions: import or require, node, default.
func pickTarget(v any, star string, esm bool) string {
	switch x := v.(type) {
	case string:
		return strings.ReplaceAll(x, "*", star)
	case []any:
		for _, e := range x {
			if t := pickTarget(e, star, esm); t != "" {
				return t
			}
		}
	case exportMap:
		for i, c := range x.keys {
			if c == "node" || c == "default" || c == "import" && esm || c == "require" && !esm {
				if t := pickTarget(x.values[i], star, esm); t != "" {
					return t
				}
			}
		}
	}
	return ""
}

// splitPackage splits "pkg/sub/file" and "@scope/pkg/sub/file" into the package's name and "./sub/file" ("." for the
// package itself).
func splitPackage(spec string) (name, sub string) {
	n := 1
	if strings.HasPrefix(spec, "@") {
		n = 2
	}
	parts := strings.SplitN(spec, "/", n+1)
	if len(parts) <= n || parts[n] == "" {
		return strings.TrimSuffix(spec, "/"), "."
	}
	return strings.Join(parts[:n], "/"), "./" + parts[n]
}

// inPackage finds sub of the package in folder p. A path "exports" doesn't list is looked up as a file: Node refuses
// it, but such imports worked here before "exports" was read.
func (m *moduleState) inPackage(p, sub string, esm bool) (string, []byte, bool) {
	if sub == "." {
		return m.tryFile(p, esm)
	}
	file, src, ok := m.tryFile(filepath.Join(p, sub), esm)
	if pkg, has := m.packageAt(p); has {
		if t := exportTarget(pkg.Exports, sub, esm); strings.HasPrefix(t, "./") {
			if f, b, found := m.tryFile(filepath.Join(p, t), esm); found && inside(p, f) {
				// as for the package itself: require() of a path that "exports" gives only as an ES module takes
				// the CommonJS file of that name, if there is one
				if !esm && ok && m.isESM(f) && !m.isESM(file) {
					return file, src, true
				}
				return f, b, true
			}
		}
	}
	return file, src, ok
}

func inside(dir, p string) bool {
	return strings.HasPrefix(p, strings.TrimSuffix(dir, string(filepath.Separator))+string(filepath.Separator))
}

// importsOf resolves "#name" through the "imports" of the package dir belongs to.
func (m *moduleState) importsOf(dir, spec string, esm bool) (string, []byte, bool) {
	at, pkg, ok := m.scope(dir)
	if !ok {
		return "", nil, false
	}
	names, ok := decodeExports(pkg.Imports).(exportMap)
	if !ok {
		return "", nil, false
	}
	t := mapTarget(names, spec, esm)
	switch {
	case t == "" || strings.HasPrefix(t, "#"):
		return "", nil, false
	case strings.HasPrefix(t, "./"):
		f, b, ok := m.tryFile(filepath.Join(at, t), esm)
		return f, b, ok && inside(at, f)
	}
	return m.resolve(at, t, esm)
}
