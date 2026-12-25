# Key-Value Store changelog

Changes to `ext/kv`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Upgrading

- **Values are renamed on the first start.** A value's row in `_params` is now its plain name (`storytime/settings`), not `kv:storytime/settings`. This happens by itself. A name that's already a row there keeps its old one: a value you stored as `settings` is now named `kv:settings`, since `settings` is PocketBase's own.
- **Going back to an earlier release:** it won't find the renamed values, extensions' settings included. Take a backup before upgrading and restore it if you go back.
- **Only code in the app reaches the store.** `/api/_c/kv/v1`, `pocketone remote kv`, the `kv_*` MCP tools, the `onKv...` action hooks and the `kv` and `kv:read` token scopes are gone. If you used them, add a route to `pb_hooks` that calls `$kv` and decides who may ([an example](docs/index.md#from-outside-the-app)). Change an extension's settings on its page in Settings, or through `settings/v1`.
- **Go code:** `kvv1.Get` and `kvv1.Set` are `kvv1.GetObject` and `kvv1.SetObject`, and call the app's kv/v1 provider: declare `Requires: extkit.IDs("kv/v1")`, register `kv.New()`, and don't call them in `Register`. `Lookup`, `SetRaw`, `MoveParam`, `MoveParamOnce`, `ParamID` and the private-name helpers are gone.

### Added

- `kvv1.GetString`, `SetString`, `GetInt` and `SetInt`, for Go code that stores plain strings and numbers.

### Changed

- Another extension can provide kv/v1, and everything then reads and writes through it. Before, extensions wrote to `_params` whatever the provider was.
- Names can be any text, and a value any string up to 1 MiB.
- `$kv` calls are part of the transaction they're made in, `$app.runInTransaction`'s or a hook's: a rollback undoes them. Before, a write there waited forever.
- In Go, a call made with `app.WithContext(ctx)` lasts no longer than `ctx`.

## 0.0.1 (2026-11-24)

### Added

- New: the app's key-value store. Named JSON values kept without a collection or a migration (rows `kv:<name>` in
  PocketBase's `_params`, so they ride along in backups): `$kv.get/set/delete/list` in page code and pb_hooks, the
  [kv/v1](../contracts/kv/v1/README.md) helpers (`kvv1.Get`, `kvv1.Set`, ...) for Go, and superuser operations at
  `/api/_c/kv/v1` (also `pocketone remote kv ...` and MCP). On by default. Names starting with `_` are private to Go
  code (the API and `$kv` refuse them); LLM, Bulk Mail and API Tokens keep their settings and keys there.

