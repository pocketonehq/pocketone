// Package collections is Superdash's plugin for the app's collections: a page that lists them, and one for each
// with its newest 100 records in a table. For superusers only.
package collections

import (
	"bytes"
	"database/sql"
	"embed"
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

const title = "Collections"

//go:embed *.tpl
var files embed.FS

var (
	list  = template.Must(template.ParseFS(files, "list.tpl"))
	table = template.Must(template.ParseFS(files, "table.tpl"))
)

// New returns the plugin.
func New() pluginv1.Plugin { return plugin{} }

type plugin struct{}

func (plugin) Name() string { return "collections" }

// Menu is one link, to the list.
func (plugin) Menu(e *core.RequestEvent) ([]pluginv1.Section, error) {
	if !e.Auth.IsSuperuser() {
		return nil, nil
	}
	return []pluginv1.Section{{Heading: pluginv1.HeadingCollections, Links: []pluginv1.Link{{Label: title}}}}, nil
}

// Page is the list of collections, or the table of the collection named path.
func (plugin) Page(e *core.RequestEvent, path string) (*pluginv1.Page, error) {
	if !e.Auth.IsSuperuser() {
		return nil, nil
	}
	if path == "" {
		return listPage(e.App)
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
		Name    string
		View    bool
		Auth    bool
	}{Count: count(len(records), int(total), col.IsView()), Name: col.Name, View: col.IsView(), Auth: col.IsAuth()}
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
	return &pluginv1.Page{Title: col.Name, Parents: []pluginv1.Link{{Label: title}}, Body: template.HTML(body.String())}, nil
}

// group is some of the collections, under a heading.
type group struct {
	Heading string
	Rows    []*core.Collection
}

// listPage lists every collection by name, PocketBase's and the extensions' own (system) ones after the app's.
func listPage(app core.App) (*pluginv1.Page, error) {
	cols, err := app.FindAllCollections()
	if err != nil {
		return nil, err
	}
	slices.SortFunc(cols, func(a, b *core.Collection) int { return strings.Compare(a.Name, b.Name) })
	groups := []group{{}, {Heading: "System"}}
	for _, c := range cols {
		g := &groups[0]
		if c.System {
			g = &groups[1]
		}
		g.Rows = append(g.Rows, c)
	}
	var body bytes.Buffer
	if err := list.Execute(&body, groups); err != nil {
		return nil, err
	}
	return &pluginv1.Page{Title: title, Body: template.HTML(body.String())}, nil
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
