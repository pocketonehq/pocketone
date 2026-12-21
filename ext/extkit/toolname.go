package extkit

import "strings"

// ToolName is the MCP tool of operation op of contract id: the contract's name with dots and dashes as "_", then the
// op, without repeating a last word the name already ends with (mail.suppression/v1's check is
// mail_suppression_check, cache.clear/v1's clear is cache_clear). Naming is MCP's business, not the contract's:
// mcp/v1 names its tools with it, and cli.commands/v1's reference lists the names.
func ToolName(id ContractID, op string) string {
	base := strings.NewReplacer(".", "_", "-", "_").Replace(strings.SplitN(string(id), "/", 2)[0])
	op = strings.ReplaceAll(op, "-", "_")
	if base == op || strings.HasSuffix(base, "_"+op) {
		return base
	}
	return base + "_" + op
}
