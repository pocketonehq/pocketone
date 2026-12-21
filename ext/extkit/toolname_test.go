package extkit

import (
	"testing"
)

func TestToolName(t *testing.T) {
	for _, c := range []struct{ id, op, want string }{
		{"mail.suppression/v1", "check", "mail_suppression_check"},
		{"cache.clear/v1", "clear", "cache_clear"},
		{"api-tokens.verify/v1", "verify", "api_tokens_verify"},
		{"llm.search/v1", "add_url", "llm_search_add_url"},
		{"llm.chat/v1", "send_stream", "llm_chat_send_stream"},
		{"remote/v1", "status", "remote_status"},
	} {
		if got := ToolName(ContractID(c.id), c.op); got != c.want {
			t.Errorf("ToolName(%s, %s) = %s, want %s", c.id, c.op, got, c.want)
		}
	}
}
