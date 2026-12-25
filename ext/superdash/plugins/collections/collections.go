// Package collections is Superdash's plugin for the app's collections: it lists them in the sidebar and shows a
// collection's newest 100 records in a table. For superusers only.
package collections

import (
	"bytes"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"slices"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	pluginv1 "pocketone.dev/ext/contracts/dashboard/plugin/v1"
)

// Limit is how many records a page shows.
const Limit = 100

//go:embed table.tpl
var tableSource string

var table = template.Must(template.New("table").Parse(tableSource))

// New returns the plugin.
func New() pluginv1.Plugin { return plugin{} }

type plugin struct{}

func (plugin) Name() string { return "collections" }

// Menu lists every collection by name, PocketBase's and the extensions' own (system) ones after the app's.
func (plugin) Menu(e *core.RequestEvent) ([]pluginv1.Section, error) {
	if !e.Auth.IsSuperuser() {
		return nil, nil
	}
	cols, err := e.App.FindAllCollections()
	if err != nil {
		return nil, err
	}
	slices.SortFunc(cols, func(a, b *core.Collection) int {
		if a.System != b.System {
			if a.System {
				return 1
			}
			return -1
		}
		return strings.Compare(a.Name, b.Name)
	})
	s := pluginv1.Section{Heading: pluginv1.HeadingCollections}
	for _, c := range cols {
		s.Links = append(s.Links, pluginv1.Link{Label: c.Name, Path: c.Name})
	}
	return []pluginv1.Section{s}, nil
}

// Page is the table of the collection named path.
func (plugin) Page(e *core.RequestEvent, path string) (*pluginv1.Page, error) {
	if !e.Auth.IsSuperuser() {
		return nil, nil
	}
	col, err := e.App.FindCachedCollectionByNameOrId(path)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var records []*core.Record
	q := e.App.RecordQuery(col).Limit(Limit)
	if !col.IsView() { // a view has no rowid, and its query sets the order
		q.OrderBy("_rowid_ DESC")
	}
	if err := q.All(&records); err != nil {
		return nil, err
	}
	total, err := e.App.CountRecords(col)
	if err != nil {
		return nil, err
	}

	data := struct {
		Count   string
		Columns []string
		Rows    [][]string
	}{Count: count(len(records), int(total), col.IsView())}
	for _, f := range col.Fields {
		if shown(f) {
			data.Columns = append(data.Columns, f.GetName())
		}
	}
	for _, r := range records {
		row := make([]string, len(data.Columns))
		for i, name := range data.Columns {
			row[i] = cell(r.Get(name))
		}
		data.Rows = append(data.Rows, row)
	}
	var body bytes.Buffer
	if err := table.Execute(&body, data); err != nil {
		return nil, err
	}
	return &pluginv1.Page{Title: col.Name, Body: template.HTML(body.String())}, nil
}

// shown leaves out password hashes and token keys, which PocketBase's API gives to nobody either.
func shown(f core.Field) bool {
	return f.Type() != core.FieldTypePassword && f.GetName() != core.FieldNameTokenKey
}

func count(shown, total int, view bool) string {
	switch {
	case total == 0:
		return "No records"
	case total == 1:
		return "1 record"
	case shown >= total:
		return fmt.Sprintf("%d records", total)
	case view:
		return fmt.Sprintf("The first %d of %d records", shown, total)
	}
	return fmt.Sprintf("The newest %d of %d records", shown, total)
}

// cell is a field's value as text, cut to a length that fits a table.
func cell(v any) string {
	var s string
	switch x := v.(type) {
	case nil:
	case string:
		s = x
	case bool:
		s = strconv.FormatBool(x)
	case float64:
		s = strconv.FormatFloat(x, 'f', -1, 64)
	case []string:
		s = strings.Join(x, ", ")
	case types.DateTime:
		s = x.String()
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return "?"
		}
		s = string(b)
	}
	const limit = 120
	if r := []rune(s); len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return s
}
