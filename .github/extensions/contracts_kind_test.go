package main

import "testing"

// The catalogue's Kind comes from the code: operations or a routed API make a wire contract.
func TestContractKind(t *testing.T) {
	for dir, wire := range map[string]bool{
		"remote/v1": true, "mail/feedback/v1": true, "deploy/v1": true, "api-tokens/v1": true,
		"kv/v1": false, "cache/v1": false, "payments/v1": false, "mcp/v1": false,
	} {
		if got := isWire("../../ext/contracts/" + dir); got != wire {
			t.Errorf("%s: wire %v, want %v", dir, got, wire)
		}
	}
}
