package sessions

import (
	"crypto/sha256"
	"errors"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const bindingKey = "sessions.binding"

type binding struct {
	identity
	signing [32]byte
}

func (s *service) subscribe(e *core.RealtimeSubscribeRequestEvent) error {
	i, ok := s.current(e.Request.Context())
	if !ok {
		if e.Client.Get(bindingKey) != nil {
			return e.ForbiddenError("Session mismatch.", nil)
		}
		return e.Next()
	}
	b := binding{i, sha256.Sum256([]byte(e.Auth.TokenKey() + e.Auth.Collection().AuthToken.Secret))}
	s.bind.Lock()
	old, bound := e.Client.Get(bindingKey).(binding)
	conflict := bound && old.sid != i.sid
	if !conflict {
		e.Client.Set(bindingKey, b)
	}
	s.bind.Unlock()
	if conflict {
		return e.ForbiddenError("Session mismatch.", nil)
	}
	// Recheck after claiming the client, so a concurrent revoke either sees
	// the binding or makes this check fail.
	if err := i.live(e.App); err != nil {
		s.app.SubscriptionsBroker().Unregister(e.Client.Id())
		if errors.Is(err, errEnded) {
			return e.UnauthorizedError("Session ended.", nil)
		}
		return e.InternalServerError("Could not check session.", err)
	}
	err := e.Next()
	if err != nil || e.Status() >= 400 {
		s.app.SubscriptionsBroker().Unregister(e.Client.Id())
	}
	return err
}

func (s *service) send(e *core.RealtimeMessageEvent) error {
	b, ok := e.Client.Get(bindingKey).(binding)
	if !ok {
		return e.Next()
	}
	r, _ := e.Client.Get(apis.RealtimeClientAuthKey).(*core.Record)
	if r == nil || r.Id != b.record || r.Collection().Id != b.collection || !b.valid(s.app) {
		s.app.SubscriptionsBroker().Unregister(e.Client.Id())
		return nil
	}
	return e.Next()
}

func (b binding) valid(app core.App) bool {
	if b.expires <= time.Now().Unix() {
		return false
	}
	c, err := app.FindCachedCollectionByNameOrId(b.collection)
	if err != nil {
		return false
	}
	// The table name comes from trusted collection metadata, never from the token.
	var key string
	err = app.DB().NewQuery("SELECT u.tokenKey FROM _sessions_records s JOIN {{" + c.Name + "}} u ON u.id=s.record_id WHERE s.id={:sid} AND s.collection_id={:collection} AND s.record_id={:record} AND s.expires_at>{:now}").Bind(b.params()).Row(&key)
	return err == nil && sha256.Sum256([]byte(key+c.AuthToken.Secret)) == b.signing
}

func (s *service) disconnect(ids []string) {
	ended := make(map[string]bool, len(ids))
	for _, id := range ids {
		ended[id] = true
	}
	broker := s.app.SubscriptionsBroker()
	for id, client := range broker.Clients() {
		if b, ok := client.Get(bindingKey).(binding); ok && ended[b.sid] {
			broker.Unregister(id)
		}
	}
}
