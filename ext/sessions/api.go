package sessions

import (
	"context"
	"database/sql"
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	sessionsv1 "pocketone.dev/ext/contracts/sessions/v1"
	"pocketone.dev/ext/extkit"
)

var (
	errInteractive = &extkit.Error{Status: 403, Code: "forbidden", Message: "An interactive session is required."}
	errMissing     = &extkit.Error{Status: 404, Code: "not_found", Message: "No such session."}
)

func (s *service) storageError(err error) error {
	s.app.Logger().Error("sessions: storage failure", "error", err)
	return &extkit.Error{Status: 500, Code: "storage_error", Message: "Could not access sessions."}
}

func (s *service) caller(ctx context.Context, a extkit.Auth) (identity, error) {
	i, ok := s.current(ctx)
	if !ok || a.Kind != "record" || a.RecordID != i.record {
		return identity{}, errInteractive
	}
	c, err := s.app.FindCachedCollectionByNameOrId(i.collection)
	if err != nil || a.Collection != c.Name {
		return identity{}, errInteractive
	}
	return i, nil
}

func (s *service) OwnerOf(ctx context.Context, _ string, id string) (extkit.Principal, error) {
	i, ok := s.current(ctx)
	if !ok {
		return extkit.Principal{}, errInteractive
	}
	i.sid = id
	app := extkit.AppFor(ctx, s.app)
	if err := i.live(app); err != nil {
		if errors.Is(err, errEnded) {
			return extkit.Principal{}, errMissing
		}
		return extkit.Principal{}, s.storageError(err)
	}
	c, err := app.FindCachedCollectionByNameOrId(i.collection)
	if err != nil {
		return extkit.Principal{}, errMissing
	}
	return extkit.Principal{Collection: c.Name, ID: i.record}, nil
}

func (s *service) ListSessions(ctx context.Context, a extkit.Auth) (sessionsv1.List, error) {
	var out sessionsv1.List
	i, err := s.caller(ctx, a)
	if err != nil {
		return out, err
	}
	app := extkit.AppFor(ctx, s.app)
	rows, err := app.FindRecordsByFilter(records, "collection_id={:collection} && record_id={:record} && expires_at>{:now}", "-created,id", 0, 0, i.params())
	if err != nil {
		return out, s.storageError(err)
	}
	out.Items = make([]sessionsv1.Session, 0, len(rows))
	for _, r := range rows {
		out.Items = append(out.Items, sessionsv1.Session{ID: r.Id, Platform: r.GetString("platform"), Current: r.Id == i.sid, Created: r.GetDateTime("created").Time().UTC(), ExpiresAt: int64(r.GetInt("expires_at"))})
	}
	return out, nil
}

func (s *service) EndSession(ctx context.Context, a extkit.Auth) (sessionsv1.Empty, error) {
	i, err := s.caller(ctx, a)
	if err != nil {
		return sessionsv1.Empty{}, err
	}
	return sessionsv1.Empty{}, s.end(ctx, i)
}

func (s *service) RevokeSession(ctx context.Context, a extkit.Auth, in sessionsv1.Ref) (sessionsv1.Empty, error) {
	i, err := s.caller(ctx, a)
	if err != nil {
		return sessionsv1.Empty{}, err
	}
	i.sid = in.ID
	return sessionsv1.Empty{}, s.end(ctx, i)
}

func (s *service) end(ctx context.Context, i identity) error {
	err := extkit.AppFor(ctx, s.app).RunInTransaction(func(tx core.App) error {
		// Recheck ownership and expiry in the delete, including for broad grants.
		var id string
		err := tx.DB().NewQuery("DELETE FROM _sessions_records WHERE " + liveSession + " RETURNING id").Bind(i.params()).Row(&id)
		if err != nil {
			return err
		}
		s.afterRemoval(tx, []string{id})
		return nil
	})
	if errors.Is(err, sql.ErrNoRows) {
		return errMissing
	}
	if err != nil {
		return s.storageError(err)
	}
	return nil
}
