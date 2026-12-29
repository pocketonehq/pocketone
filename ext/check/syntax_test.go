package check

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type syntaxError struct {
	file    string
	line    int
	message string
	whenRun bool
}

// finds is a parser that finds errs.
func finds(errs ...syntaxError) SyntaxFunc {
	return func(_ context.Context, _ string, found func(string, int, string, bool)) error {
		for _, e := range errs {
			found(e.file, e.line, e.message, e.whenRun)
		}
		return nil
	}
}

func TestSyntaxError(t *testing.T) {
	dir := app(t, map[string]string{
		"pb_hooks/a.pb.js":    "const a = = 1",
		"pb_hooks/mail.pb.js": `{\rtf1\ansi}`,
		"pb_hooks/tiny.pb.js": "{",
	})
	r := run(t, dir, Options{Syntax: finds(
		syntaxError{"pb_hooks/tiny.pb.js", 1, "SyntaxError: unexpected end", false},
		syntaxError{"pb_hooks/mail.pb.js", 1, `SyntaxError: unexpected token in expression: '\'`, false},
		syntaxError{"pb_hooks/a.pb.ts", 2, "TypeScript: pb_hooks/a.pb.ts:2:9: Unexpected \"=\"", false},
	)})
	same(t, r, "syntax-error pb_hooks/a.pb.ts:2", "syntax-error pb_hooks/mail.pb.js:1", "syntax-error pb_hooks/tiny.pb.js:1")
	ts, rtf, tiny := r.Findings[0], r.Findings[1], r.Findings[2]
	if !r.Blocking() || tiny.Severity != Blocks || tiny.Doc != DocBase+"#syntax-error" {
		t.Errorf("%+v", tiny)
	}
	if !strings.Contains(tiny.What, "unexpected end") || strings.Contains(tiny.What, "rich text") {
		t.Errorf("what: %s", tiny.What)
	}
	if !strings.Contains(rtf.What, "rich text") || !strings.Contains(rtf.Fix, "plain text") {
		t.Errorf("rich text: %+v", rtf)
	}
	if e := `SyntaxError: unexpected token in expression: '\'`; len(rtf.StartErrors) != 1 || rtf.StartErrors[0] != e {
		t.Errorf("start errors: %q", rtf.StartErrors)
	}
	if e := `pb_hooks/a.pb.ts:2:9: Unexpected "="`; len(ts.StartErrors) != 1 || ts.StartErrors[0] != e {
		t.Errorf("start errors: %q", ts.StartErrors)
	}
	same(t, run(t, dir, Options{})) // no parser
}

// A migration that is parsed only when it runs counts only when the database says it hasn't.
func TestSyntaxErrorInMigration(t *testing.T) {
	dir := app(t, nil)
	opts := Options{Syntax: finds(
		syntaxError{"pb_migrations/1_old.js", 3, "SyntaxError: x", true},
		syntaxError{"pb_migrations/2_new.js", 4, "SyntaxError: x", true},
		syntaxError{"pb_migrations/3_now.js", 5, "SyntaxError: x", false},
	)}
	same(t, run(t, dir, opts), "syntax-error pb_migrations/3_now.js:5")
	opts.DB = true
	all := []string{"syntax-error pb_migrations/1_old.js:3", "syntax-error pb_migrations/2_new.js:4", "syntax-error pb_migrations/3_now.js:5"}
	same(t, run(t, dir, opts), all...) // no database yet: all of them will run

	if err := os.MkdirAll(filepath.Join(dir, "pb_data"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "pb_data", "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{
		"CREATE TABLE _collections (name TEXT, type TEXT, fields TEXT)",
		"CREATE TABLE _migrations (file VARCHAR(255) PRIMARY KEY NOT NULL, applied INTEGER NOT NULL)",
		"INSERT INTO _migrations VALUES ('1_old.js', 1)",
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	same(t, run(t, dir, opts), all[1:]...)
}

func TestSyntaxCheckFails(t *testing.T) {
	_, err := Run(context.Background(), app(t, nil), Options{Syntax: func(context.Context, string, func(string, int, string, bool)) error {
		return errors.New("no engine")
	}})
	if err == nil || !strings.Contains(err.Error(), "no engine") {
		t.Fatal(err)
	}
}
