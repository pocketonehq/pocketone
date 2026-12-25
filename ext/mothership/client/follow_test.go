package client

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	watchv1 "pocketone.dev/ext/contracts/instance/watch/v1"
	"pocketone.dev/ext/contracts/types/instance/v1"
	"pocketone.dev/ext/extkit"
)

// cut drops every stream and keeps new ones out until the returned func is called.
func cut(t *testing.T, m *ms, c *Client) (restore func()) {
	t.Helper()
	block := make(chan struct{})
	var blocked atomic.Bool
	blocked.Store(true)
	watchv1.OnStream(m.app, func(e *extkit.CallEvent, in *watchv1.StreamInput) error {
		if blocked.Load() {
			<-block
		}
		return e.Next()
	})
	m.srv.CloseClientConnections()
	waitFor(t, "stream down", func() bool { return !c.Connected() })
	restore = sync.OnceFunc(func() { blocked.Store(false); close(block) })
	t.Cleanup(restore) // a failed test must not leave the server waiting
	return restore
}

func isBlocked(status int) func(instancetypesv1.Instance) bool {
	return func(i instancetypesv1.Instance) bool { return i.Blocked != nil && i.Blocked.Status == status }
}

// waitChange waits for an upsert of id that ok accepts.
func waitChange(t *testing.T, ch <-chan instancetypesv1.Change, id string, ok func(instancetypesv1.Instance) bool) {
	t.Helper()
	for {
		if got := nextChange(t, ch, id); got.Kind == instancetypesv1.Upsert && ok(got.Instance) {
			return
		}
	}
}

var settings = []struct {
	name   string
	fields map[string]any
	ok     func(instancetypesv1.Instance) bool
}{
	{"power", map[string]any{"power": false}, isBlocked(http.StatusConflict)},
	{"suspension", map[string]any{"suspension": "unpaid"}, isBlocked(http.StatusForbidden)},
	{"secrets", map[string]any{"secrets": map[string]string{"K": "new"}}, func(i instancetypesv1.Instance) bool { return i.Secrets["K"] == "new" }},
}

// A setting changed while the stream is down reaches the host once it's back, with no request for the instance.
func TestReconnectChangedWhileDown(t *testing.T) {
	for _, tc := range settings {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := mothershipApp(t)
			c, _, changes, _ := newClient(t, m, "lax-1")
			x := save(t, m.app, "instances", "", map[string]any{"name": "x", "edge": c.SelfRecord(), "power": true})
			lookup(t, c, "x.example.test")
			nextChange(t, changes, x.Id)
			restore := cut(t, m, c)
			save(t, m.app, "instances", x.Id, tc.fields)
			restore()
			waitChange(t, changes, x.Id, tc.ok)
		})
	}
}

// A setting changed after the stream is back, before or after the edge has asked again, reaches the host too.
func TestReconnectChangedAfterReopen(t *testing.T) {
	for _, tc := range settings {
		for _, when := range []string{"before the ask", "after the answer"} {
			t.Run(tc.name+" "+when, func(t *testing.T) {
				t.Parallel()
				m := mothershipApp(t)
				c, bucket, changes, _ := newClient(t, m, "lax-1")
				x := save(t, m.app, "instances", "", map[string]any{"name": "x", "edge": c.SelfRecord(), "power": true})
				lookup(t, c, "x.example.test")
				nextChange(t, changes, x.Id)
				restore := cut(t, m, c)
				if when == "before the ask" {
					var once atomic.Bool
					watchv1.OnWatch(m.app, func(e *extkit.CallEvent, in *watchv1.WatchInput) error {
						if in.Conn != "" && once.CompareAndSwap(false, true) {
							save(t, m.app, "instances", x.Id, tc.fields)
						}
						return e.Next()
					})
					restore()
				} else {
					restore()
					waitFor(t, "x asked again", func() bool {
						_, ok, _ := bucket.Get(t.Context(), key(2, "x.example.test"))
						return ok
					})
					save(t, m.app, "instances", x.Id, tc.fields)
				}
				waitChange(t, changes, x.Id, tc.ok)
			})
		}
	}
}

// Asks that fail after a reconnect are tried again until they're answered.
func TestReconnectRetries(t *testing.T) {
	m := mothershipApp(t)
	c, _, changes, _ := newClient(t, m, "lax-1")
	c.followRetry = 20 * time.Millisecond
	x := save(t, m.app, "instances", "", map[string]any{"name": "x", "edge": c.SelfRecord(), "power": true})
	lookup(t, c, "x.example.test")
	nextChange(t, changes, x.Id)
	restore := cut(t, m, c)
	var failed atomic.Int32
	watchv1.OnWatch(m.app, func(e *extkit.CallEvent, in *watchv1.WatchInput) error {
		if in.Conn != "" && failed.Add(1) <= 3 {
			return errors.New("not now")
		}
		return e.Next()
	})
	save(t, m.app, "instances", x.Id, map[string]any{"power": false})
	restore()
	waitChange(t, changes, x.Id, isBlocked(http.StatusConflict))
	if n := failed.Load(); n != 4 {
		t.Fatalf("%d asks, want 3 failed and 1 answered", n)
	}
}

// An instance deleted or moved to another edge while the stream is down; one renamed keeps running when another of
// its hostnames still answers it.
func TestReconnectGoneAndRenamed(t *testing.T) {
	m := mothershipApp(t)
	c, _, changes, _ := newClient(t, m, "lax-1")
	self := c.SelfRecord()
	sgp := save(t, m.app, "edges", "", map[string]any{"edge_id": "sgp-1", "internal_url": "http://10.0.0.4:8080"})
	gone := save(t, m.app, "instances", "", map[string]any{"name": "gone", "edge": self, "power": true})
	moved := save(t, m.app, "instances", "", map[string]any{"name": "moved", "edge": self, "power": true})
	named := save(t, m.app, "instances", "", map[string]any{"name": "named", "hosts": []string{"named.custom.test"}, "edge": self, "power": true})
	for _, h := range []string{"gone", "moved", "named"} {
		lookup(t, c, h+".example.test")
	}
	restore := cut(t, m, c)
	if err := m.app.Delete(gone); err != nil {
		t.Fatal(err)
	}
	save(t, m.app, "instances", moved.Id, map[string]any{"edge": sgp.Id})
	save(t, m.app, "instances", named.Id, map[string]any{"name": "renamed"})
	restore()
	got := map[string]instancetypesv1.Change{}
	timeout := time.After(5 * time.Second)
	done := func() bool {
		n := got[named.Id].Instance.Hosts
		return got[gone.Id].Kind == instancetypesv1.Delete && got[moved.Id].Instance.Remote == "edge:"+sgp.Id &&
			len(n) > 0 && n[0] == "renamed.example.test"
	}
	for !done() {
		select {
		case ch := <-changes:
			got[ch.Instance.ID] = ch
		case <-timeout:
			t.Fatalf("changes after the reconnect: %+v", got)
		}
	}
	if got[named.Id].Kind != instancetypesv1.Upsert {
		t.Fatalf("the renamed instance was dropped: %+v", got[named.Id])
	}
}

// An instance first served while the stream was down (answered in the reply) is followed once it's back.
func TestReconnectFollowsInstancesServedWhileDown(t *testing.T) {
	m := mothershipApp(t)
	c, _, changes, _ := newClient(t, m, "lax-1")
	x := save(t, m.app, "instances", "", map[string]any{"name": "x", "edge": c.SelfRecord(), "power": true})
	restore := cut(t, m, c)
	if _, ok := lookup(t, c, "x.example.test"); !ok {
		t.Fatal("x not answered while down")
	}
	if got := nextChange(t, changes, x.Id); got.Kind != instancetypesv1.Upsert || got.Instance.Blocked != nil {
		t.Fatalf("the host isn't told about x: %+v", got)
	}
	save(t, m.app, "instances", x.Id, map[string]any{"power": false})
	restore()
	waitChange(t, changes, x.Id, isBlocked(http.StatusConflict))
}

// The mothership restarts, and the instance is powered off before the edge is back.
func TestReconnectMothershipRestart(t *testing.T) {
	m := mothershipApp(t)
	c, _, changes, _ := newClient(t, m, "lax-1")
	x := save(t, m.app, "instances", "", map[string]any{"name": "x", "edge": c.SelfRecord(), "power": true})
	lookup(t, c, "x.example.test")
	nextChange(t, changes, x.Id)

	addr := m.srv.Listener.Addr().String()
	m.srv.CloseClientConnections()
	m.srv.Close()
	waitFor(t, "stream down", func() bool { return !c.Connected() })
	app, err := tests.NewTestApp(m.app.DataDir()) // a new process on the same data
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	save(t, core.App(app), "instances", x.Id, map[string]any{"power": false})
	serveMothership(t, app, func(h http.Handler) *httptest.Server {
		l, err := net.Listen("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		s := &httptest.Server{Listener: l, Config: &http.Server{Handler: h}}
		s.Start()
		return s
	})
	waitChange(t, changes, x.Id, isBlocked(http.StatusConflict))
}
