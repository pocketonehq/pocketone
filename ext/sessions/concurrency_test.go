package sessions_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
)

func TestConcurrentLogin(t *testing.T) {
	f := newFixture(t)
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan response, 6)
	for range cap(results) {
		wg.Go(func() { <-start; results <- f.sign(email, password) })
	}
	close(start)
	wg.Wait()
	seen := map[string]string{}
	for range cap(results) {
		r := <-results
		tok := r.token(t)
		id := sid(t, f.user, tok)
		require(t, seen[id] == "", "SID reused")
		seen[id] = tok
	}
	// Count after all commits, since an earlier winner can still be replaced.
	rows, err := f.FindAllRecords(table)
	check(t, err)
	require(t, len(rows) == 1 && seen[rows[0].Id] != "", "wrong surviving login")
	for id, tok := range seen {
		if id == rows[0].Id {
			f.read(tok).want(t, 200)
		} else {
			f.read(tok).want(t, 401)
		}
	}
}

// Pause the request at a known hook boundary. A locked transaction across
// downstream hooks would prevent the competing write from completing.
type gate struct {
	entered, resume chan struct{}
	once            sync.Once
}

func newGate(t *testing.T) *gate {
	g := &gate{entered: make(chan struct{}), resume: make(chan struct{})}
	t.Cleanup(g.release)
	return g
}

func (g *gate) release() { g.once.Do(func() { close(g.resume) }) }

func (g *gate) pause() error {
	close(g.entered)
	select {
	case <-g.resume:
		return nil
	case <-time.After(15 * time.Second):
		return errors.New("hook barrier timeout")
	}
}

func (g *gate) race(t *testing.T, call func() response, change func()) response {
	t.Helper()
	done := make(chan response, 1)
	var wg sync.WaitGroup
	wg.Go(func() { done <- call() })
	defer wg.Wait()
	defer g.release()
	select {
	case <-g.entered:
	case r := <-done:
		t.Fatalf("request returned %d before barrier", r.code)
	case <-time.After(10 * time.Second):
		t.Fatal("request did not reach barrier")
	}
	change()
	g.release()
	select {
	case r := <-done:
		return r
	case <-time.After(10 * time.Second):
		t.Fatal("request did not finish")
		return response{}
	}
}

func TestAuthRaces(t *testing.T) {
	for _, mode := range []string{"refresh logout", "refresh expiry", "refresh password", "login password", "login delete"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			a := f.login(t, "")
			g := newGate(t)
			f.OnRecordAuthRequest("users").Bind(&hook.Handler[*core.RecordAuthRequestEvent]{Priority: 10000, Func: func(e *core.RecordAuthRequestEvent) error {
				if err := e.Next(); err != nil {
					return err
				}
				return g.pause()
			}})
			r := g.race(t, func() response {
				if mode == "refresh logout" || mode == "refresh password" || mode == "refresh expiry" {
					return f.refresh(a)
				}
				return f.sign(email, password)
			}, func() {
				switch mode {
				case "refresh logout":
					f.logout(a).want(t, 200)
				case "refresh expiry":
					f.exec(t, "UPDATE %s SET expires_at=1")
				case "login delete":
					check(t, f.Delete(f.user))
				default:
					f.user.SetPassword("changed-password")
					check(t, f.Save(f.user))
				}
			})
			r.failed(t)
			if mode == "refresh expiry" {
				f.read(a).want(t, 401)
			} else {
				f.count(t, 0)
			}
		})
	}
}

func TestSubscribeRace(t *testing.T) {
	f := newFixture(t)
	a := f.login(t, "")
	s := connect(t, f)
	g := newGate(t)
	f.OnRealtimeSubscribeRequest().Bind(&hook.Handler[*core.RealtimeSubscribeRequestEvent]{Priority: -10000, Func: func(e *core.RealtimeSubscribeRequestEvent) error {
		if err := g.pause(); err != nil {
			return err
		}
		return e.Next()
	}})
	r := g.race(t, func() response { return s.subscribe(a) }, func() { f.logout(a).want(t, 200) })
	r.want(t, 401)
	require(t, !s.client.HasSubscription("test"), "stale subscription installed")
}

func TestCompetingSubscriptions(t *testing.T) {
	f := newFixture(t)
	a, b := f.login(t, ""), f.login(t, "desktop")
	s := connect(t, f)
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan response, 2)
	for _, tok := range []string{a, b} {
		wg.Go(func() { <-start; results <- s.subscribe(tok) })
	}
	close(start)
	wg.Wait()
	x, y := (<-results).code, (<-results).code
	require(t, min(x, y) == 204 && max(x, y) == 403, "two sessions claimed one client")
}

func TestRefreshConcurrency(t *testing.T) {
	f := newFixture(t)
	a := f.login(t, "")
	results := make(chan response, 2)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 2 {
		wg.Go(func() { <-start; results <- f.refresh(a) })
	}
	close(start)
	wg.Wait()
	for range 2 {
		tok := (<-results).token(t)
		require(t, sid(t, f.user, a) == sid(t, f.user, tok), "refresh forked")
	}
	f.count(t, 1)
}
