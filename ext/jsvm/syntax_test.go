package jsvm

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// syntaxOf is what CheckSyntax finds in dir, as "file:line message", with " (when run)" after a lazy migration's.
func syntaxOf(t *testing.T, s Settings, dir string) []string {
	t.Helper()
	var got []string
	if err := s.CheckSyntax(context.Background(), dir, func(file string, line int, message string, whenRun bool) {
		if whenRun {
			message += " (when run)"
		}
		got = append(got, fmt.Sprintf("%s:%d %s", file, line, message))
	}); err != nil {
		t.Fatal(err)
	}
	return got
}

// startOf loads dir's hooks and migrations as an app does outside dev mode.
func startOf(t *testing.T, s Settings, dir string) error {
	t.Helper()
	app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir(), AppMigrations: &core.MigrationsList{}})
	return Register(app, Config{HooksDir: filepath.Join(dir, "pb_hooks"), MigrationsDir: filepath.Join(dir, "pb_migrations"), TypesDir: t.TempDir(), QuickJS: s})
}

var loose = Settings{Strict: new(bool)}

func TestCheckSyntax(t *testing.T) {
	const esm = "import { a } from './lib/a.mjs'\nexport const b = await Promise.resolve(a)\n"
	for _, tt := range []struct {
		name  string
		s     Settings
		files map[string]string
		want  []string // the start of each finding
	}{
		{"script", Settings{}, map[string]string{"pb_hooks/a.pb.js": "const a = 1\nconst b = = 2\n"},
			[]string{"pb_hooks/a.pb.js:2 SyntaxError: "}},
		{"rich text", Settings{}, map[string]string{"pb_hooks/mail.pb.js": "{\\rtf1\\ansi\n}"},
			[]string{`pb_hooks/mail.pb.js:1 SyntaxError: unexpected token in expression: '\'`}},
		{"every broken file", Settings{}, map[string]string{"pb_hooks/a.pb.js": "(", "pb_hooks/b.pb.cjs": "(", "pb_hooks/c.pb.mjs": "(", "pb_hooks/d.pb.js": "let ok"},
			[]string{"pb_hooks/a.pb.js:1 ", "pb_hooks/b.pb.cjs:1 ", "pb_hooks/c.pb.mjs:1 "}},
		{"typescript", Settings{}, map[string]string{"pb_hooks/a.pb.ts": "const a: number = 1\nconst b: = 2\n", "pb_hooks/b.pb.cts": "type = ;"},
			[]string{"pb_hooks/a.pb.ts:2 TypeScript: pb_hooks/a.pb.ts:2:", "pb_hooks/b.pb.cts:1 TypeScript: "}},
		{"an import statement's file, once", Settings{}, map[string]string{
			"pb_hooks/a.pb.mjs": "import './my lib/x.mjs'", "pb_hooks/b.pb.mjs": "import './my lib/x.mjs'", "pb_hooks/my lib/x.mjs": "\n\nlet let = 1"},
			[]string{"pb_hooks/my lib/x.mjs:3 SyntaxError: "}},
		{"an imported typescript file", Settings{}, map[string]string{"pb_hooks/a.pb.ts": "import './x'", "pb_hooks/x.ts": "\nconst a: ="},
			[]string{"pb_hooks/x.ts:2 TypeScript: pb_hooks/x.ts:2:"}},
		{"an imported CommonJS file", Settings{}, map[string]string{"pb_hooks/a.pb.mjs": "import x from './x.js'", "pb_hooks/x.js": "\nmodule.exports = = 1"},
			[]string{"pb_hooks/x.js:2 SyntaxError: "}},
		{"strict", Settings{}, map[string]string{"pb_hooks/a.pb.js": "var a = 010"}, []string{"pb_hooks/a.pb.js:1 "}},
		{"not strict", loose, map[string]string{"pb_hooks/a.pb.js": "var a = 010\nwith ({}) {}"}, nil},
		{"use strict", loose, map[string]string{"pb_hooks/a.pb.js": "'use strict'\nvar a = 010"}, []string{"pb_hooks/a.pb.js:2 "}},
		{"migrations", Settings{}, map[string]string{"pb_migrations/1.js": "(", "pb_migrations/2.mjs": "\nmigrate(() => {)"},
			[]string{"pb_migrations/1.js:1 ", "pb_migrations/2.mjs:2 "}},
		{"valid", Settings{}, map[string]string{
			"pb_hooks/a.pb.js":           "#!/usr/bin/env node\nconst u = require(`${__hooks}/u.js`)\nfunction f() { return u.n }\n<!-- an old comment\n",
			"pb_hooks/b.pb.cjs":          "const { n } = require('./u.js'); async function g() { for await (const x of []) {} }",
			"pb_hooks/c.pb.mjs":          esm + "import cjs, { n } from './u.js'\nimport data from './d.json'\nimport fs from 'node:fs'\nexport default class { #p = 1; static { } }\n",
			"pb_hooks/d.pb.ts":           "import type { T } from './none'\nimport { a } from './lib/a.mjs'\nenum E { A }\nexport const x: E = E.A satisfies E\nconst y = <T,>(v: T) => v!\n",
			"pb_hooks/e.pb.mts":          "export const x = 1 as number",
			"pb_hooks/f.pb.cts":          "const z: string = 'z'; interface I { a?: string }",
			"pb_hooks/empty.pb.js":       "\n",
			"pb_hooks/u.js":              "exports.n = 010; return",
			"pb_hooks/d.json":            "{}",
			"pb_hooks/lib/a.mjs":         "import './b.mjs'; export const a = 1",
			"pb_hooks/lib/b.mjs":         "import './a.mjs'",
			"pb_hooks/notes.js":          "not ( loaded",
			"pb_hooks/lib/broken.pb.js":  "not ( loaded",
			"pb_hooks/main.pb.js.bak":    "not ( loaded",
			"pb_migrations/1.js":         "/// <reference path=\"../pb_data/types.d.ts\" />\nmigrate((app) => {}, (app) => {}) // end",
			"pb_migrations/2.mjs":        "export const a = 1",
			"pb_migrations/3.ts":         "const a: number = 1",
			"pb_migrations/4.js":         "if (1) return\nvar a = 010",
			"pb_migrations/sub/bad.js":   "not ( loaded",
			"pb_hooks/node_modules/x.js": "not ( loaded",
		}, nil},
		{"no folders", Settings{}, nil, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, tt.files)
			got := syntaxOf(t, tt.s, dir)
			if !slices.EqualFunc(got, tt.want, strings.HasPrefix) {
				t.Errorf("found\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
			// the app agrees
			if err := startOf(t, tt.s, dir); (err != nil) != (len(tt.want) > 0) {
				t.Errorf("starting it: %v", err)
			}
		})
	}
}

// A migration with a migrate() call is parsed only when it runs.
func TestCheckSyntaxLazyMigration(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"pb_migrations/1.js":  "migrate((app) => {\n  const a = = 1\n})",
		"pb_migrations/2.ts":  "\nmigrate((app) => {)",
		"pb_migrations/3.cts": "\nmigrate((app) => {)",
	})
	got := syntaxOf(t, Settings{}, dir)
	if len(got) != 3 || !strings.HasPrefix(got[0], "pb_migrations/1.js:2 ") || !strings.HasSuffix(got[0], "(when run)") ||
		strings.HasSuffix(got[1], "(when run)") || !strings.HasPrefix(got[2], "pb_migrations/3.cts:2 ") || !strings.HasSuffix(got[2], "(when run)") {
		t.Fatal(strings.Join(got, "\n"))
	}
}

// None of the app's code runs, and nothing outside its folder is read.
func TestCheckSyntaxRunsAndReadsNothingElse(t *testing.T) {
	outside := t.TempDir()
	writeFiles(t, outside, map[string]string{"secret.mjs": "secret = = 1", "linked.pb.js": "secret = = 1"})
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"pb_hooks/a.pb.js":   "throw new Error('ran')",
		"pb_hooks/b.pb.mjs":  "import './c.js'\nimport './gone.mjs'\nimport 'gone'\nimport '" + filepath.ToSlash(outside) + "/secret.mjs'\nthrow new Error('ran')",
		"pb_hooks/c.js":      "throw new Error('ran')",
		"pb_migrations/1.js": "throw new Error('ran')",
	})
	if err := os.Symlink(filepath.Join(outside, "linked.pb.js"), filepath.Join(dir, "pb_hooks", "linked.pb.js")); err != nil {
		t.Skip(err)
	}
	if got := syntaxOf(t, Settings{}, dir); got != nil {
		t.Fatal(strings.Join(got, "\n"))
	}
}

// Code too deep for the engine isn't called a syntax error.
func TestCheckSyntaxDeep(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"pb_hooks/a.pb.js": strings.Repeat("[", 200000) + strings.Repeat("]", 200000)})
	if got := syntaxOf(t, Settings{}, dir); got != nil {
		t.Fatalf("%.300s", strings.Join(got, "\n"))
	}
}
