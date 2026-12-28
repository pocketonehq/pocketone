package sessions

import (
	"database/sql"
	"errors"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const owner = "collection_id={:collection} AND record_id={:record}"
const liveSession = owner + " AND id={:sid} AND expires_at>{:now}"
const loginGroup = owner + " AND platform={:platform}"

func (i identity) params() dbx.Params {
	return dbx.Params{"collection": i.collection, "record": i.record, "sid": i.sid, "now": time.Now().Unix()}
}

func (i identity) live(app core.App) error {
	var found int
	err := app.DB().NewQuery("SELECT 1 FROM _sessions_records WHERE " + liveSession).Bind(i.params()).Row(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return errEnded
	}
	return err
}

// A refresh extends its existing slot. Only a new login allocates a sequence.
func (s *service) commit(i identity, platform, key string) error {
	return s.app.RunInTransaction(func(tx core.App) error {
		r, err := tx.FindRecordById(i.collection, i.record)
		if err != nil {
			return err
		}
		if r.TokenKey()+r.Collection().AuthToken.Secret != key || i.expires <= time.Now().Unix() {
			return errEnded
		}
		if platform == "" {
			p := i.params()
			p["expiry"] = i.expires
			result, err := tx.DB().NewQuery(`UPDATE _sessions_records SET expires_at=max(expires_at,{:expiry}),
				updated=strftime('%Y-%m-%d %H:%M:%fZ','now') WHERE ` + liveSession).Bind(p).Execute()
			if err != nil {
				return err
			}
			n, err := result.RowsAffected()
			if err == nil && n == 0 {
				return errEnded
			}
			return err
		}
		return s.insert(tx, i, platform)
	})
}

func (s *service) insert(tx core.App, i identity, platform string) error {
	p := i.params()
	limits, err := s.limits(tx)
	if err != nil {
		return err
	}
	limit := limits.Web
	switch platform {
	case "desktop":
		limit = limits.Desktop
	case "mobile":
		limit = limits.Mobile
	}
	p["platform"] = platform
	if err := s.remove(tx, loginGroup+" AND expires_at<={:now}", p); err != nil {
		return err
	}
	var next int
	if err := tx.DB().NewQuery("SELECT coalesce(max(seq),0)+1 FROM _sessions_records WHERE " + loginGroup).Bind(p).Row(&next); err != nil {
		return err
	}
	c, err := tx.FindCachedCollectionByNameOrId(records)
	if err != nil {
		return err
	}
	row := core.NewRecord(c)
	row.Id = i.sid
	row.Set("collection_id", i.collection)
	row.Set("record_id", i.record)
	row.Set("platform", platform)
	row.Set("seq", next)
	row.Set("expires_at", i.expires)
	if err := tx.Save(row); err != nil {
		return err
	}
	if limit == 0 {
		return nil
	}
	p["limit"] = limit
	return s.remove(tx, "id IN (SELECT id FROM _sessions_records WHERE "+loginGroup+" ORDER BY seq DESC LIMIT -1 OFFSET {:limit})", p)
}

// Collect only affected IDs. A rollback must leave their connections open.
func (s *service) remove(tx core.App, where string, p dbx.Params) error {
	var ids []string
	if err := tx.DB().NewQuery("DELETE FROM _sessions_records WHERE " + where + " RETURNING id").Bind(p).Column(&ids); err != nil {
		return err
	}
	s.afterRemoval(tx, ids)
	return nil
}

func (s *service) afterRemoval(tx core.App, ids []string) {
	if len(ids) > 0 {
		tx.TxInfo().OnComplete(func(err error) error {
			if err == nil {
				s.disconnect(ids)
			}
			return nil
		})
	}
}

func (s *service) cleanup() {
	for {
		result, err := s.app.DB().NewQuery(`DELETE FROM _sessions_records WHERE id IN
			(SELECT id FROM _sessions_records WHERE expires_at<={:now} LIMIT 500)`).Bind(dbx.Params{"now": time.Now().Unix()}).Execute()
		if err != nil {
			s.app.Logger().Error("sessions: cleaning up expired logins", "error", err)
			return
		}
		if n, err := result.RowsAffected(); err != nil || n < 500 {
			return
		}
	}
}

// PocketBase can change the token key during the update itself.
func (s *service) accountChange(e *core.RecordEvent) error {
	app := e.App
	defer func() { e.App = app }()
	return app.RunInTransaction(func(tx core.App) error {
		var key string
		if e.Type == core.ModelEventTypeUpdate {
			before, err := tx.FindRecordById(e.Record.Collection(), e.Record.Id)
			if err != nil {
				return err
			}
			key = before.TokenKey()
		}
		e.App = tx
		if err := e.Next(); err != nil {
			return err
		}
		if e.Type == core.ModelEventTypeUpdate && key == e.Record.TokenKey() {
			return nil
		}
		return s.remove(tx, owner, dbx.Params{"collection": e.Record.Collection().Id, "record": e.Record.Id})
	})
}

func (s *service) deleteCollection(e *core.CollectionEvent) error {
	app := e.App
	defer func() { e.App = app }()
	return app.RunInTransaction(func(tx core.App) error {
		e.App = tx
		if err := e.Next(); err != nil {
			return err
		}
		return s.remove(tx, "collection_id={:collection}", dbx.Params{"collection": e.Collection.Id})
	})
}
