# Litestream changelog

Changes to `ext/litestream`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).
Sections named after a PocketOne release are from before extensions had versions of their own.

## Unreleased

### Added

- Backups > Point-in-time restore in [Superdash](../superdash/README.md): how far back the history goes, restoring to a moment, and where the history is kept. This replaces what the extension showed in PocketBase's dashboard, which is gone. Times are in UTC, and restoring asks on a page of its own first.
- The Point-in-time restore page is built from Superdash's components.
- The page starts with the restore form. Where the history is kept is folded below it, and opens by itself when there's a problem with it.

## 0.1.0 (2026-12-24)

### Upgrading

- PITR is now Litestream. Rename the `pitr` section in `pocketone.yaml` to `litestream`, and an instance's `extensions.pitr` to `extensions.litestream`. The app doesn't start while a `pitr` section is left. The history and the S3 settings saved in the dashboard are kept.
- Use `--litestream` and `--litestreamRetention` instead of `--pitr` and `--pitrRetention`, and `pocketone litestream status|restore` instead of `pocketone pitr status|restore`.
- restore/v1 is replaced by [litestream/v1](../contracts/litestream/v1/README.md): call `GET /api/_c/litestream/v1` and `POST /api/_c/litestream/v1/restore`, `pocketone remote litestream status|restore`, the MCP tools `litestream_status` and `litestream_restore`, and the hook `onLitestreamRestore`. Re-create API tokens that hold the `restore` scope with `litestream`. Status answers `last.at` where it said `last.point`, and `retention`, `destination`, `label` and `size` are no longer under `details`; a moment from before the history is refused as `no_history` (it was `no_point`).
- The settings/v1 values for `litestream` are flat: `{"enabled": true, "bucket": ...}`, not `{"s3": {...}}`.
- Go code imports `pocketone.dev/ext/litestream` instead of `pocketone.dev/ext/pitr`, and sets `set.Litestream` instead of `set.PITR`.

### Changed

- Restoring and the S3 bucket are on one page, Settings → Extensions → Litestream. Settings → Backups is PocketBase's own page again.
- **Undo this restore** is now **Use the time just before it**: it fills in the form, and you click **Restore**. It's hidden once the history no longer reaches that time.
- On a host with many apps, at most four write their daily snapshot at the same time.
- An app takes the day's snapshot soon after its first start that day, also when it wasn't running at midnight UTC.

### Fixed

- With the history in an S3 bucket or the operator's storage, an app that stopped while a snapshot was being written left a cut-off snapshot there, and restores that started from it failed. A write that doesn't finish is no longer stored.
- An app that stops waits for its own snapshots and compactions to end before it closes the database, instead of closing it under them.
- On macOS, a restore could be skipped: the app restarted with the database it already had, because it took its own lock from before the restart for another process.

### Added

- A saved S3 secret can be removed once **Keep the history in my own S3 bucket** is off.

## 0.0.2 (2026-12-20)

### Fixed

- A panic during a restore's restart is logged instead of stopping the process.
- A crash in the middle of swapping in a restore no longer loses the database from before the restore: the next start finishes the swap and keeps it as `before-restore.db`.
- A staged restore is dropped instead of applied when the database was written more than five minutes after it was staged (for example, the restart that should have applied it failed and the app kept running). Before, it applied at the next start, whenever that was, and lost everything written since.
- A `pocketone` command run while the server is up (any command, including `pitr restore`) no longer swaps a staged restore in under the running server. Only the process holding the data folder (`pb_data/litestream/owner.lock`) applies it, and `pitr restore` without `--to` refuses while a server is running.

## PocketOne v0.0.1-alpha.1 (2026-11-16)

### Added

- Point-in-time restore (Litestream), from Settings → Backups or `pocketone pitr restore`.
