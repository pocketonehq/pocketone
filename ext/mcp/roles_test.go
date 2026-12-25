package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	apitokens "pocketone.dev/ext/api-tokens"
	mcpv1 "pocketone.dev/ext/contracts/mcp/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
)

// Roles: every auth collection is a role of the same name, and tools/list shows a tool with Roles (or SuperuserOnly)
// only to callers holding one. It's presentation: a call still goes to the endpoint, which decides.
func TestRoles(t *testing.T) {
	h := newHarness(t, Config{}, func(s *Server) {
		s.MustAddEndpoint(Endpoint{Name: "app_list_mine", Description: "Mine.", Method: "GET", Path: "/api/health", Roles: []string{"users"}})
		s.MustAddEndpoint(Endpoint{Name: "app_admin_stats", Description: "Stats.", Method: "GET", Path: "/api/health", Roles: []string{"_superusers"}})
		s.MustAddEndpoint(Endpoint{Name: "app_admin_old", Description: "Old style.", Method: "GET", Path: "/api/health", SuperuserOnly: true})
		s.MustAddEndpoint(Endpoint{Name: "app_both", Description: "Both.", Method: "GET", Path: "/api/health", Roles: []string{"users", "_superusers"}})
		s.MustAddEndpoint(Endpoint{Name: "app_everyone", Description: "Anyone.", Method: "GET", Path: "/api/health"})
		mcpv1.AddTool(s.App(), mcpv1.Tool{Name: "app_contract_mine", Description: "Contract, users.", ReadOnly: true, Roles: []string{"users"},
			Call: func(context.Context, extkit.Auth, json.RawMessage) (any, error) {
				return map[string]any{"ok": true}, nil
			}})
	})
	su, user := h.superuser(), h.token("users", "test@example.com")

	check := func(who, tok string, see, hide []string) {
		t.Helper()
		names := toolNames(h.rpc(tok, "tools/list", map[string]any{}))
		for _, n := range see {
			if !contains(names, n) {
				t.Errorf("%s should see %s: %v", who, n, names)
			}
		}
		for _, n := range hide {
			if contains(names, n) {
				t.Errorf("%s shouldn't see %s", who, n)
			}
		}
	}
	check("superuser", su,
		[]string{"app_admin_stats", "app_admin_old", "app_both", "app_everyone", "pb_list_collections", "pb_list_records"},
		[]string{"app_list_mine", "app_contract_mine"})
	check("user", user,
		[]string{"app_list_mine", "app_contract_mine", "app_both", "app_everyone", "pb_list_records"},
		[]string{"app_admin_stats", "app_admin_old", "pb_list_collections"})

	// a tool hidden from you still reaches its endpoint, which decides
	if res := h.call(su, "app_list_mine", map[string]any{}); res["isError"] == true {
		t.Fatalf("hidden tool call should go to the endpoint: %v", res)
	}

	// the instructions say which kind of account this is when tools for others are hidden
	init := h.rpc(user, "initialize", map[string]any{}).body["result"]
	if !strings.Contains(init.(map[string]any)["instructions"].(string), "signed in with a users account") {
		t.Fatalf("instructions: %v", init)
	}
}

// Only a superuser's agent is told where the Agent Skills are, and not by a server with instructions of its own.
func TestSkillsPointer(t *testing.T) {
	instructions := func(h *harness, tok string) string {
		return h.rpc(tok, "initialize", map[string]any{}).body["result"].(map[string]any)["instructions"].(string)
	}
	h := newHarness(t, Config{})
	if got := instructions(h, h.superuser()); !strings.Contains(got, skillsPointer) {
		t.Errorf("a superuser isn't told: %q", got)
	}
	if got := instructions(h, h.token("users", "test@example.com")); strings.Contains(got, skillsPointer) {
		t.Errorf("a user is told: %q", got)
	}
	own := newHarness(t, Config{Instructions: "Be nice."})
	if got := instructions(own, own.superuser()); strings.Contains(got, skillsPointer) {
		t.Errorf("a server with its own instructions says it: %q", got)
	}
}

func TestRolesFromJS(t *testing.T) {
	h := newHarness(t, Config{})
	vm := jsVM(t, func(rt js.Runtime) { BindJS(h.app, rt) })
	if _, err := vm.RunString(`
		$mcp.addEndpoint({ name: "js_list_mine", description: "x", method: "GET", path: "/api/health", roles: ["users"] })
		$mcp.addEndpoint({ name: "js_admin", description: "x", method: "GET", path: "/api/health", superuserOnly: true })
	`); err != nil {
		t.Fatal(err)
	}
	if got := h.srv.tool("js_list_mine").Roles; len(got) != 1 || got[0] != "users" {
		t.Fatalf("roles: %v", got)
	}
	if !h.srv.tool("js_admin").SuperuserOnly {
		t.Fatal("superuserOnly not set")
	}
	if _, err := vm.RunString(`$mcp.addEndpoint({ name: "js_bad", description: "x", method: "GET", path: "/api/health", roles: "users" })`); err == nil {
		t.Fatal("roles that aren't a list should throw")
	}
}

// A scoped connection's scope filter applies on top of roles.
func TestRolesWithScopes(t *testing.T) {
	o := newOAuthEnv(t)
	recs := "/api/collections/notes/records"
	o.tk.MustRegisterScope(apitokens.Scope{Name: "notes:read", Description: "Read notes", Paths: []string{recs}, Methods: []string{"GET"}})
	o.tk.MustRegisterScope(apitokens.Scope{Name: "notes:write", Description: "Add notes", Paths: []string{recs}, Methods: []string{"POST"}})
	s := For(o.app)
	s.MustAddEndpoint(Endpoint{Name: "admin_notes_list", Description: "x", Method: "GET", Path: recs, Roles: []string{"_superusers"}})
	s.MustAddEndpoint(Endpoint{Name: "admin_notes_add", Description: "x", Method: "POST", Path: recs, Roles: []string{"_superusers"}})
	s.MustAddEndpoint(Endpoint{Name: "user_notes_list", Description: "x", Method: "GET", Path: recs, Roles: []string{"users"}})

	// o.connect signs in as the test superuser
	access := o.connect("notes:read offline_access")["access_token"].(string)
	_, list := o.mcp(access, "tools/list", nil)
	names := toolsOf(list)
	if !contains(names, "admin_notes_list") {
		t.Errorf("admin_notes_list missing: %v", names)
	}
	if contains(names, "admin_notes_add") {
		t.Error("admin_notes_add listed outside the connection's scopes")
	}
	if contains(names, "user_notes_list") {
		t.Error("user_notes_list listed for a superuser")
	}
}
