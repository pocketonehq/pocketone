package sandbox

import (
	"database/sql/driver"
	"testing"
)

// reusingConn stands in for a SQLite connection whose handle address is reused by a new connection as soon as it is
// freed: its Close registers the new connection's authorizer entry at the same address.
type reusingConn struct {
	driver.Conn
	handle uintptr
}

func (c *reusingConn) Close() error {
	authorizers.Lock()
	authorizers.m[c.handle] = "/new/app"
	authorizers.Unlock()
	return nil
}

// Closing a connection never removes the entry of a newer connection that got the same handle address: that would
// deny every statement on the new connection (an outage for its app).
func TestCloseKeepsReusedHandleEntry(t *testing.T) {
	const handle = uintptr(0xdead0)
	authorizers.Lock()
	authorizers.m[handle] = "/old/app"
	authorizers.Unlock()
	t.Cleanup(func() {
		authorizers.Lock()
		delete(authorizers.m, handle)
		authorizers.Unlock()
	})

	c := &guardConn{inner: &reusingConn{handle: handle}, handle: handle}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	authorizers.RLock()
	dir, ok := authorizers.m[handle]
	authorizers.RUnlock()
	if !ok || dir != "/new/app" {
		t.Fatalf("entry after close = %q, %v; want the new connection's /new/app", dir, ok)
	}
}
