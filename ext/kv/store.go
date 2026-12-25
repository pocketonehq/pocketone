package kv

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	"pocketone.dev/ext/extkit"
)

// maxValueBytes is the largest value the store takes.
const maxValueBytes = 1 << 20

// prefix starts the _params id of every value: "storytime/settings" is the row "kv:storytime/settings". It keeps the
// store apart from the table's other rows, such as PocketBase's own settings, and nothing outside this package sees it.
const prefix = "kv:"

// store is kv/v1 over PocketBase's _params.
type store struct{ app core.App }

// db is the app to read and write with: the caller's transaction when the call is part of one, else the app, for as long
// as ctx lasts.
func (s store) db(ctx context.Context) core.App {
	if app := extkit.AppFor(ctx, s.app); extkit.InTx(app) {
		return app
	}
	return s.app.WithContext(ctx)
}

// row is a _params row, with its value read and written as text.
type row struct {
	core.BaseModel

	Created types.DateTime `db:"created"`
	Updated types.DateTime `db:"updated"`
	Value   text           `db:"value"`
}

func (*row) TableName() string { return "_params" }

func (r *row) entry() kvv1.Entry {
	return kvv1.Entry{Name: strings.TrimPrefix(r.Id, prefix), Value: string(r.Value), Created: r.Created.Time(), Updated: r.Updated.Time()}
}

// text is a string in the value column. SQLite gives that column (declared JSON) numeric affinity: a string that looks
// like a number would come back as SQLite writes the number ("007" as 7, "1.0" as 1). Those are stored as a blob,
// which SQLite leaves alone. So are strings with a NUL, where SQLite stops reading a number.
type text string

func (t text) Value() (driver.Value, error) {
	s := string(t)
	if strings.Contains(s, "\x00") {
		return []byte(s), nil
	}
	if _, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil || errors.Is(err, strconv.ErrRange) {
		if n, err := strconv.ParseInt(s, 10, 64); err != nil || strconv.FormatInt(n, 10) != s {
			return []byte(s), nil
		}
	}
	return s, nil
}

func (t *text) Scan(v any) error {
	switch v := v.(type) {
	case nil:
		*t = ""
	case string:
		*t = text(v)
	case []byte:
		*t = text(v)
	default: // a number, from a row stored as one
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("kv: value: %w", err)
		}
		*t = text(b)
	}
	return nil
}

// find returns name's row, nil when there is none.
func find(app core.App, name string) (*row, error) {
	if name == "" {
		return nil, kvv1.ErrInvalidName
	}
	r := &row{}
	err := app.ModelQuery(r).Model(prefix+name, r)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (s store) List(ctx context.Context, start string) ([]kvv1.Entry, error) {
	var rows []*row
	err := s.db(ctx).ModelQuery(&row{}).
		AndWhere(dbx.NewExp("substr([[id]], 1, length({:p})) = {:p}", dbx.Params{"p": prefix + start})).All(&rows)
	if err != nil {
		return nil, err
	}
	out := make([]kvv1.Entry, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.entry())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s store) Get(ctx context.Context, name string) (string, bool, error) {
	r, err := find(s.db(ctx), name)
	if err != nil || r == nil {
		return "", false, err
	}
	return string(r.Value), true, nil
}

func (s store) Set(ctx context.Context, name, value string) error {
	if len(value) > maxValueBytes {
		return kvv1.ErrTooLarge
	}
	return s.db(ctx).RunInTransaction(func(tx core.App) error {
		now := types.NowDateTime()
		r, err := find(tx, name)
		if err != nil {
			return err
		}
		if r == nil {
			r = &row{Created: now}
			r.Id = prefix + name
			r.MarkAsNew()
		}
		r.Updated, r.Value = now, text(value)
		return tx.Save(r)
	})
}

func (s store) Delete(ctx context.Context, name string) error {
	r, err := find(s.db(ctx), name)
	if err != nil || r == nil {
		return err
	}
	return s.db(ctx).Delete(r)
}
