package kv

import (
	"database/sql"
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// Migrations implements [extkit.Migrator].
func (*Extension) Migrations() []extkit.Migration {
	return []extkit.Migration{{Name: "0001_older_rows", Up: olderRows}}
}

// before are rows three extensions kept in _params before there was a key-value store, and their names in it.
var before = map[string]string{
	"llm":          "_llm/settings",
	"bulkmail":     "_bulkmail/settings",
	"oauth_server": "_api-tokens/oauth-server",
}

// olderRows moves the rows in [before] into the store. A value already saved there wins, and the old row goes.
func olderRows(tx core.App) error {
	for old, name := range before {
		var n int
		err := tx.DB().NewQuery("SELECT 1 FROM {{_params}} WHERE [[id]] = {:id}").Bind(dbx.Params{"id": prefix + name}).Row(&n)
		q := "DELETE FROM {{_params}} WHERE [[id]] = {:old}"
		if errors.Is(err, sql.ErrNoRows) {
			q = "UPDATE {{_params}} SET [[id]] = {:id} WHERE [[id]] = {:old}"
		} else if err != nil {
			return err
		}
		if _, err := tx.DB().NewQuery(q).Bind(dbx.Params{"old": old, "id": prefix + name}).Execute(); err != nil {
			return err
		}
	}
	return nil
}
