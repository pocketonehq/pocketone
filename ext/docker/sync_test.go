package docker

import (
	"testing"

	"pocketone.dev/ext/multisite"
)

// A pb_hooks change restarts the container from the instance as the source last sent it: a settings change that
// was waiting for the next request (dirty) isn't replaced by the settings the container started with.
func TestHooksRestartUsesLatestInstance(t *testing.T) {
	old := multisite.Instance{ID: "a", Secrets: map[string]string{"API_KEY": "old"}}
	rt := &Runtime{ctrs: map[string]*ctr{}}
	c := &ctr{inst: "a", container: "c1", hash: "h1", last: &old}
	rt.ctrs["a"] = c

	updated := multisite.Instance{ID: "a", Secrets: map[string]string{"API_KEY": "new"}}
	rt.Sync(multisite.Change{Kind: multisite.Upsert, Instance: updated}, &old)
	if !c.dirty {
		t.Fatal("the change didn't mark the container dirty")
	}
	inst := c.restartFrom()
	if inst == nil || inst.Secrets["API_KEY"] != "new" {
		t.Fatalf("a pb_hooks restart would start %+v, not the latest instance", inst)
	}

	// an adopted container (never started by this process) has nothing to restart from until the source sends it
	adopted := &ctr{inst: "b", container: "c2"}
	if adopted.restartFrom() != nil {
		t.Fatal("adopted container: want nil")
	}
}
