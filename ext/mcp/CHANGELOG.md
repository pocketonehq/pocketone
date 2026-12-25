# MCP changelog

Changes to `ext/mcp`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).
Sections named after a PocketOne release are from before extensions had versions of their own.

## Unreleased

### Added

- An agent a superuser connects is told where to get the [Agent Skills](https://pocketone.dev/docs/agents) for writing the app's code.

## 0.0.3 (2026-12-20)

- Contract tools are named by MCP (`mcpv1.ToolName`): `<contract>_<op>` without a repeated last word, so `cache_clear`, `api_tokens_verify`, `llm_search_add_url`. A connection limited to a scope's `:read` half sees that contract's read-only tools; contract operations open to signed-in users are listed for them, not only for superusers.
- Go: `Call.As(user)` and `Call.Run(name, args)` let a superuser's tool run another tool as an app user (support tools); `As` is superuser-only, `Run` only runs tools that account sees, and each run is logged with both records. `mcp.Result` passes a whole tool result through ([Tools from Go](README.md#tools-from-go)).
- Tools have **roles**: `Roles` on an endpoint (`roles` in `$mcp.addEndpoint`, and on `mcpv1.Tool`) lists who sees it in `tools/list`, and every auth collection is a role of the same name, so a tool for `users` isn't listed for superusers and one for `_superusers` isn't listed for users. `$mcp.addEndpoint` also takes `superuserOnly`. Listing only: the endpoint still decides ([Roles](README.md#roles)).
- MCP adds an `## MCP` section to the app's `/llms.txt` (the new [llms.txt](../llms-txt/README.md) extension): the
  `/mcp` URL and how to sign in, so agents browsing the site find the endpoint.
- MCP adds `Disallow: /mcp` to the app's `/robots.txt` (the new [robots.txt](../robots-txt/README.md) extension).

## 0.0.2 (2026-11-21)

- A connection holding a scope for some values only (`notes=abc123`, new in API Tokens) sees the tools that scope covers.

## PocketOne v0.0.1-alpha.2 (2026-11-16)

### Changed

- Every tool is one REST call run as the caller; connections stay signed in; the consent page can limit an agent to some scopes.
