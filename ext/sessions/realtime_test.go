package sessions_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/subscriptions"
)

// Exercise native subscription routing and the send hook without a network timer.
// The SDK test exercises the actual stream.
type stream struct {
	f      *fixture
	client *subscriptions.DefaultClient
}

func connect(t *testing.T, f *fixture) *stream {
	t.Helper()
	s := &stream{f: f, client: subscriptions.NewDefaultClient()}
	b := f.SubscriptionsBroker()
	b.Register(s.client)
	t.Cleanup(func() { b.Unregister(s.client.Id()) })
	return s
}

func (s *stream) subscribe(tok string) response {
	return s.f.request("POST", "/api/realtime", tok, map[string]any{"clientId": s.client.Id(), "subscriptions": []string{"test"}})
}

func open(t *testing.T, f *fixture, tok string) *stream {
	t.Helper()
	s := connect(t, f)
	s.subscribe(tok).want(t, 204)
	s.live(t)
	return s
}

func (s *stream) delivers() bool {
	if s.client.IsDiscarded() {
		return false
	}
	r := &core.RequestEvent{App: s.f.App}
	r.Request = httptest.NewRequest("GET", "/api/realtime", nil)
	r.Response = httptest.NewRecorder()
	e := &core.RealtimeMessageEvent{RequestEvent: r, Client: s.client, Message: &subscriptions.Message{Name: "test", Data: []byte("{}")}}
	sent := false
	_ = s.f.OnRealtimeMessageSend().Trigger(e, func(*core.RealtimeMessageEvent) error { sent = true; return nil })
	return sent
}

func (s *stream) live(t *testing.T) { t.Helper(); require(t, s.delivers(), "expected delivery") }

func (s *stream) closed(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !s.client.IsDiscarded() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	_, err := s.f.SubscriptionsBroker().ClientById(s.client.Id())
	require(t, s.client.IsDiscarded() && err != nil, "broker retained revoked client")
}

func TestNativeBrokerControl(t *testing.T) {
	f := start(t, nil)
	a := f.login(t, "")
	s := open(t, f, a)
	f.SubscriptionsBroker().Unregister(s.client.Id())
	s.closed(t)
}

func TestRealtimeEviction(t *testing.T) {
	f := newFixture(t)
	a, d := f.login(t, ""), f.login(t, "desktop")
	one, two, keep := open(t, f, a), open(t, f, a), open(t, f, d)
	b := f.login(t, "web")
	one.closed(t)
	two.closed(t)
	keep.live(t)
	s := open(t, f, b)
	f.revoke(d, sid(t, f.user, b)).want(t, 200)
	s.closed(t)
	keep.live(t)
	f.logout(d).want(t, 200)
	keep.closed(t)
}

func TestRealtimeBinding(t *testing.T) {
	f := newFixture(t)
	a, b := f.login(t, ""), f.login(t, "mobile")
	s := open(t, f, a)
	s.subscribe(f.refresh(a).token(t)).want(t, 204)
	s.subscribe(b).want(t, 403)
	s.live(t)
	f.logout(a).want(t, 200)
	s.closed(t)
	f.read(b).want(t, 200)
}

func TestSubscribeFailure(t *testing.T) {
	for _, mode := range []string{"error", "response", "storage"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			a := f.login(t, "")
			s := connect(t, f)
			if mode == "storage" {
				// Fail the second read, after the request middleware has authenticated.
				f.OnRealtimeSubscribeRequest().Bind(&hook.Handler[*core.RealtimeSubscribeRequestEvent]{Priority: -10000, Func: func(e *core.RealtimeSubscribeRequestEvent) error {
					f.exec(t, "DROP TABLE %s")
					return e.Next()
				}})
				r := s.subscribe(a).want(t, 500)
				require(t, !strings.Contains(string(r.body), table), "storage detail leaked")
			} else {
				f.OnRealtimeSubscribeRequest().Bind(&hook.Handler[*core.RealtimeSubscribeRequestEvent]{Priority: 10000, Func: func(e *core.RealtimeSubscribeRequestEvent) error {
					if mode == "response" {
						return e.JSON(403, map[string]string{"message": "test refusal"})
					}
					return e.ForbiddenError("test refusal", nil)
				}})
				s.subscribe(a).want(t, 403)
				f.read(a).want(t, 200)
			}
			s.closed(t)
		})
	}
}

func TestRealtimeGuards(t *testing.T) {
	for _, mode := range []string{"auth cleared", "owner changed", "key changed", "collection secret", "expired row", "missing row", "missing table"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			a := f.login(t, "")
			s := open(t, f, a)
			switch mode {
			case "auth cleared":
				s.client.Unset(apis.RealtimeClientAuthKey)
			case "owner changed":
				s.client.Set(apis.RealtimeClientAuthKey, addUser(t, f.App, f.user.Collection(), "", "other@example.test"))
			case "key changed":
				_, err := f.DB().NewQuery("UPDATE users SET tokenKey='rotated'").Execute()
				check(t, err)
			case "collection secret":
				c := f.user.Collection()
				c.AuthToken.Secret = security.RandomString(50)
				check(t, f.Save(c))
			case "expired row":
				f.exec(t, "UPDATE %s SET expires_at=1")
			case "missing row":
				f.exec(t, "DELETE FROM %s")
			case "missing table":
				f.exec(t, "DROP TABLE %s")
			}
			require(t, !s.delivers(), "stale event reached client")
		})
	}
}

func TestRealtimeJWTExpiry(t *testing.T) {
	f := newFixture(t)
	a := f.login(t, "")
	m := claims(t, f.user, a)
	until := time.Now().Unix() + 3
	m["exp"] = until
	short, err := security.NewJWT(m, f.user.TokenKey()+f.user.Collection().AuthToken.Secret, 3*time.Second)
	check(t, err)
	old, renewed := open(t, f, short), open(t, f, short)
	renewed.subscribe(f.refresh(short).token(t)).want(t, 204)
	time.Sleep(time.Until(time.Unix(until, 0)))
	require(t, !old.delivers(), "expired JWT still receives messages")
	renewed.live(t)
}

func TestRealtimeReadBudget(t *testing.T) {
	var reads atomic.Int64
	f := observeDB(t, func(db *dbx.DB) {
		db.QueryLogFunc = func(_ context.Context, _ time.Duration, q string, _ *sql.Rows, _ error) {
			if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(q)), "SELECT") {
				reads.Add(1)
			}
		}
	})
	s := open(t, f, f.login(t, ""))
	reads.Store(0)
	s.live(t)
	if n := reads.Load(); n != 1 {
		t.Fatalf("got %d reads per message, want one", n)
	}
}

func TestAccountLifecycle(t *testing.T) {
	for _, change := range []string{"password", "key", "delete"} {
		t.Run(change, func(t *testing.T) {
			f := newFixture(t)
			a, d := f.login(t, ""), f.login(t, "desktop")
			s := open(t, f, a)
			f.user.Set("name", "updated")
			check(t, f.Save(f.user))
			f.read(a).want(t, 200)
			s.live(t)
			mutate := func(tx core.App) error {
				u, err := tx.FindRecordById("users", memberID)
				if err != nil {
					return err
				}
				switch change {
				case "password":
					u.SetPassword("updated-password")
				case "key":
					u.RefreshTokenKey()
				case "delete":
					return tx.Delete(u)
				}
				return tx.Save(u)
			}
			rollback := errors.New("rollback")
			err := f.RunInTransaction(func(tx core.App) error {
				if err := mutate(tx); err != nil {
					return err
				}
				n, err := tx.CountRecords(table)
				if err != nil {
					return err
				}
				if n != 0 || s.client.IsDiscarded() {
					return errors.New("cleanup outside transaction")
				}
				return rollback
			})
			require(t, errors.Is(err, rollback), "rollback not exercised")
			s.live(t)
			f.read(a).want(t, 200)
			f.count(t, 2)
			check(t, mutate(f.App))
			s.closed(t)
			f.refresh(d).want(t, 401)
			f.count(t, 0)
		})
	}
}

func TestCollectionLifecycle(t *testing.T) {
	f := newFixture(t)
	a := f.login(t, "")
	s := open(t, f, a)
	c := f.user.Collection()
	c.Name = "members"
	check(t, f.Save(c))
	r := f.request("POST", "/api/collections/members/auth-refresh", a, nil)
	b := r.token(t)
	require(t, sid(t, f.user, a) == sid(t, f.user, b), "rename changed SID")
	s.subscribe(b).want(t, 204)
	s.live(t)
	toggle(t, f, false, "")
	f.request("GET", base+"list", b, nil).want(t, 403)
	toggle(t, f, true, "")
	require(t, len(f.list(t, b)) == 1, "grant lost after rename")
	rollback := errors.New("rollback")
	drop := func(tx core.App) error {
		cur, err := tx.FindCollectionByNameOrId(c.Id)
		if err != nil {
			return err
		}
		return tx.Delete(cur)
	}
	err := f.RunInTransaction(func(tx core.App) error {
		if e := drop(tx); e != nil {
			return e
		}
		if s.client.IsDiscarded() {
			return errors.New("disconnected before commit")
		}
		return rollback
	})
	require(t, errors.Is(err, rollback), "collection rollback")
	s.live(t)
	f.count(t, 1)
	check(t, drop(f.App))
	s.closed(t)
	f.count(t, 0)
	fresh := core.NewAuthCollection("members")
	check(t, f.Save(fresh))
	u := addUser(t, f.App, fresh, memberID, email)
	tok := f.request("POST", "/api/collections/members/auth-with-password", "", map[string]string{"identity": email, "password": password}).token(t)
	require(t, claims(t, u, tok)["sid"] == nil, "new collection inherited deleted scope")
}
