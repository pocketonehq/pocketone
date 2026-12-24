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
	return []extkit.Migration{{Name: "0001_plain_names", Up: plainNames}}
}

// before are rows three extensions kept in _params before there was a key-value store, and their names since.
var before = map[string]string{
	"llm":          "_llm/settings",
	"bulkmail":     "_bulkmail/settings",
	"oauth_server": "_api-tokens/oauth-server",
}

// plainNames renames the rows of the store's first releases, which put `kv:` in front of every name, and the rows in
// [before]. A name that's taken (kv:settings, since `settings` is PocketBase's own) keeps its row as it is.
func plainNames(tx core.App) error {
	for old, name := range before {
		// a value already saved under the new name wins, and the old row goes
		var n int
		err := tx.DB().NewQuery("SELECT 1 FROM {{_params}} WHERE [[id]] IN ({:name}, 'kv:' || {:name})").
			Bind(dbx.Params{"name": name}).Row(&n)
		q := "DELETE FROM {{_params}} WHERE [[id]] = {:old}"
		if errors.Is(err, sql.ErrNoRows) {
			q = "UPDATE {{_params}} SET [[id]] = {:name} WHERE [[id]] = {:old}"
		} else if err != nil {
			return err
		}
		if _, err := tx.DB().NewQuery(q).Bind(dbx.Params{"old": old, "name": name}).Execute(); err != nil {
			return err
		}
	}
	_, err := tx.DB().NewQuery("UPDATE {{_params}} SET [[id]] = substr([[id]], 4) WHERE substr([[id]], 1, 3) = 'kv:' AND length([[id]]) > 3 " +
		"AND substr([[id]], 4) NOT IN (SELECT [[id]] FROM {{_params}})").Execute()
	return err
}
