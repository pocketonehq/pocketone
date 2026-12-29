package check

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

// oneMB is PocketBase 0.28's default limit for a json field with no maxSize (it was 5 MB before).
const oneMB = 1 << 20

func openDB(path string) (*sql.DB, error) {
	return sql.Open("sqlite", "file:"+path+"?mode=ro&immutable=1")
}

// json1MB finds json fields with no maxSize that hold a value over 1 MB. Since PocketBase 0.28 such records read
// fine but can't be saved. db is opened read-only; a missing db is no finding.
func json1MB(ctx context.Context, path string) ([]Finding, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, nil
	}
	db, err := openDB(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	// 0.23 and later keep fields in _collections.fields; 0.22 and older in _collections.schema, with options.
	col := "fields"
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('_collections') WHERE name = 'fields'`).Scan(&n); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if n == 0 {
		col = "schema"
	}
	rows, err := db.QueryContext(ctx, `SELECT name, type, `+col+` FROM _collections`)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	type target struct{ collection, field string }
	var targets []target
	for rows.Next() {
		var name, typ string
		var raw sql.NullString
		if err := rows.Scan(&name, &typ, &raw); err != nil {
			rows.Close()
			return nil, err
		}
		if typ == "view" || !raw.Valid {
			continue
		}
		var fields []struct {
			Name    string `json:"name"`
			Type    string `json:"type"`
			MaxSize int64  `json:"maxSize"`
			Options struct {
				MaxSize int64 `json:"maxSize"`
			} `json:"options"`
		}
		if json.Unmarshal([]byte(raw.String), &fields) != nil {
			continue
		}
		for _, f := range fields {
			if f.Type == "json" && f.MaxSize == 0 && f.Options.MaxSize == 0 {
				targets = append(targets, target{name, f.Name})
			}
		}
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	var out []Finding
	for _, t := range targets {
		q := fmt.Sprintf(`SELECT COALESCE(MAX(LENGTH(CAST(%[1]s AS BLOB))), 0), COALESCE(SUM(LENGTH(CAST(%[1]s AS BLOB)) > %[2]d), 0) FROM %[3]s`,
			quoteIdent(t.field), oneMB, quoteIdent(t.collection))
		var biggest, over int64
		if err := db.QueryRowContext(ctx, q).Scan(&biggest, &over); err != nil {
			return nil, fmt.Errorf("reading %s.%s: %w", t.collection, t.field, err)
		}
		if over == 0 {
			continue
		}
		out = append(out, Finding{ID: IDJSON1MB, Severity: Blocks, File: "pb_data/data.db",
			What: fmt.Sprintf("%s.%s is a JSON field with no Max size, and %d record(s) hold more than 1 MB in it "+
				"(the largest %s). Since PocketBase 0.28 a JSON field with no Max size takes up to 1 MB, so "+
				"those records can be read but not saved.", t.collection, t.field, over, humanMB(biggest)),
			Fix: fmt.Sprintf("In the Admin, open the %s collection, edit the %s field and set its Max size to 5 MB "+
				"(or more than the largest value), then save one of those records to confirm.", t.collection, t.field)})
	}
	return out, nil
}

func quoteIdent(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }
