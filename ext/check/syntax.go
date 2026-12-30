package check

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// SyntaxFunc parses the JavaScript and TypeScript files the app in dir loads when it starts, without running them. It
// calls found for each file with a syntax error: the path relative to dir (slash-separated), the line (0 when unknown)
// and the error as the app shows it. whenRun is true for a migration that is parsed only when it runs.
type SyntaxFunc = func(ctx context.Context, dir string, found func(file string, line int, message string, whenRun bool)) error

// --- syntax-error: hook and migration files the engine can't parse ---

func syntaxErrors(ctx context.Context, dir string, opts Options) ([]Finding, error) {
	if opts.Syntax == nil {
		return nil, nil
	}
	var out, whenRun []Finding
	err := opts.Syntax(ctx, dir, func(file string, line int, message string, later bool) {
		what := "It has a syntax error: " + strings.TrimPrefix(message, "SyntaxError: ") + "."
		fix := "Fix the error. If the app doesn't need the file, remove it."
		if isRTF(dir, file) {
			what = "It's a rich text document, not JavaScript: a word processor or TextEdit saved it as RTF."
			fix = "Open it, copy the code, and save it as plain text under the same name. If the app doesn't need the file, remove it."
		}
		if strings.HasPrefix(file, "pb_migrations/") {
			what += " The app won't start until the file is fixed or removed."
		} else {
			what += " The app won't start until the file is fixed or removed. Only in dev mode, or with --hooksWatch on, does it start without the file."
		}
		f := Finding{ID: IDSyntaxError, Severity: Blocks, File: file, Line: line, What: what, Fix: fix,
			StartErrors: []string{strings.TrimPrefix(message, "TypeScript: ")}}
		if later {
			whenRun = append(whenRun, f)
		} else {
			out = append(out, f)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("checking the syntax: %w", err)
	}
	if len(whenRun) == 0 || !opts.DB {
		return out, nil // without the database nobody knows whether they ran already, and then they stop nothing
	}
	applied, err := appliedMigrations(ctx, filepath.Join(dir, "pb_data", "data.db"))
	if err != nil {
		return nil, err
	}
	for _, f := range whenRun {
		if !applied[path.Base(f.File)] {
			out = append(out, f)
		}
	}
	return out, nil
}

// isRTF reports whether the app's file is a rich text document.
func isRTF(dir, file string) bool {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false
	}
	defer root.Close()
	f, err := root.Open(filepath.FromSlash(file))
	if err != nil {
		return false
	}
	defer f.Close()
	const magic = `{\rtf`
	b := make([]byte, len(magic))
	_, err = io.ReadFull(f, b)
	return err == nil && string(b) == magic
}

// appliedMigrations are the migration files the app's database has run; none when there's no database yet.
func appliedMigrations(ctx context.Context, file string) (map[string]bool, error) {
	if _, err := os.Stat(file); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	db, err := openDB(file)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = '_migrations'`).Scan(&n); err != nil {
		return nil, fmt.Errorf("reading %s: %w", file, err)
	}
	if n == 0 {
		return nil, nil
	}
	rows, err := db.QueryContext(ctx, `SELECT file FROM _migrations`)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", file, err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out[name] = true
	}
	return out, rows.Err()
}
