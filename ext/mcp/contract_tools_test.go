package mcp

import (
	"context"
	"testing"
	"time"

	litestreamv1 "pocketone.dev/ext/contracts/litestream/v1"
	"pocketone.dev/ext/extkit"
)

// fakeHistory is a litestream/v1 provider that records the moment it was asked for.
type fakeHistory struct{ asked *time.Time }

func (f fakeHistory) Status(context.Context, extkit.Auth) (litestreamv1.Status, error) {
	return litestreamv1.Status{Label: "fake"}, nil
}

func (f fakeHistory) Restore(_ context.Context, a extkit.Auth, in litestreamv1.RestoreInput) (litestreamv1.RestoreResult, error) {
	*f.asked = in.At
	return litestreamv1.RestoreResult{Restoring: true, Message: "via " + a.Via}, nil
}

// Every contract the app provides is on /mcp as tools: listed with a schema from its input type, called through the
// contract (so its superuser check applies), hidden from callers who couldn't use it.
func TestContractOperationsAreTools(t *testing.T) {
	var asked time.Time
	h := newHarness(t, Config{}, func(s *Server) {
		litestreamv1.Contract.Provide(s.App(), fakeHistory{asked: &asked})
	})
	su := h.superuser()

	r := h.rpc(su, "tools/list", map[string]any{})
	names := toolNames(r)
	if !contains(names, "litestream_status") || !contains(names, "litestream_restore") {
		t.Fatalf("contract tools missing: %v", names)
	}
	res, _ := r.body["result"].(map[string]any)
	for _, tl := range res["tools"].([]any) {
		def := tl.(map[string]any)
		if def["name"] != "litestream_restore" {
			continue
		}
		props, _ := def["inputSchema"].(map[string]any)["properties"].(map[string]any)
		if at, _ := props["at"].(map[string]any); at["format"] != "date-time" {
			t.Fatalf("litestream_restore schema: %v", def["inputSchema"])
		}
	}

	out := h.callOK(su, "litestream_restore", map[string]any{"at": "2026-11-10T15:00:00Z"})
	if asked.IsZero() || out["message"] != "via mcp" {
		t.Fatalf("litestream_restore: %v (asked %v)", out, asked)
	}
	if p := h.callOK(su, "litestream_status", map[string]any{}); p["label"] != "fake" {
		t.Fatalf("litestream_status: %v", p)
	}

	// a signed-in app user who isn't a superuser doesn't see them, and can't call them
	user := h.token("users", "test@example.com")
	if contains(toolNames(h.rpc(user, "tools/list", map[string]any{})), "litestream_status") {
		t.Fatal("a user sees litestream_status")
	}
	if res := h.call(user, "litestream_status", map[string]any{}); res["isError"] != true {
		t.Fatalf("a user called litestream_status: %v", res)
	}
}
