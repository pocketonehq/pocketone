package binary

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pocketone.dev/ext/check"
)

// The check command's parser on real folders: what it finds, and the settings it takes from the folder's config.
func TestCheckSyntax(t *testing.T) {
	const octal = "var a = 010" // an error in strict mode only
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"broken files", map[string]string{
			"pb_hooks/a.pb.js":    "const a = 1\nconst b = = 2",
			"pb_hooks/b.pb.ts":    "const a: = 1",
			"pb_hooks/mail.pb.js": `{\rtf1\ansi}`,
			"pb_hooks/ok.pb.js":   "const { x } = require(`${__hooks}/x.js`)",
			"pb_hooks/ok.pb.mjs":  "export const a = await 1",
			"pb_hooks/ok.pb.ts":   "const a: number = 1",
		}, []string{"pb_hooks/a.pb.js:2", "pb_hooks/b.pb.ts:1", "pb_hooks/mail.pb.js:1"}},
		{"strict", map[string]string{"pb_hooks/a.pb.js": octal}, []string{"pb_hooks/a.pb.js:1"}},
		{"not strict", map[string]string{"pb_hooks/a.pb.js": octal, "pocketone.yaml": "quickjs: { strict: false }"}, nil},
		{"a config only the server can read", map[string]string{"pb_hooks/a.pb.js": octal, "pb_hooks/b.pb.js": "(", "pocketone.yaml": "app: { dir: $NOT_SET_HERE }"}, []string{"pb_hooks/b.pb.js:1"}},
		{"goja", map[string]string{"pb_hooks/a.pb.js": "(", "pocketone.yaml": "app: { jsvm: goja }"}, nil},
		{"hooks elsewhere", map[string]string{"pb_hooks/a.pb.js": "(", "pocketone.yaml": "app: { hooks_dir: hooks }"}, nil},
		{"hooks named", map[string]string{"pb_hooks/a.pb.js": "(", "pocketone.yaml": "app: { hooks_dir: ./pb_hooks }"}, []string{"pb_hooks/a.pb.js:1"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for rel, body := range tt.files {
				p := filepath.Join(dir, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			r, err := check.Run(context.Background(), dir, check.Options{Syntax: checkSyntax})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range r.Findings {
				got = append(got, f.File+":"+string(rune('0'+f.Line)))
				if f.ID != check.IDSyntaxError || f.Severity != check.Blocks || strings.Contains(f.File, "mail") != strings.Contains(f.What, "rich text") {
					t.Errorf("%+v", f)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("found %v, want %v", got, tt.want)
			}
		})
	}
}
