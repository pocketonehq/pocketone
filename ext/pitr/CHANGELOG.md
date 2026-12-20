# PITR changelog

Changes to `ext/pitr`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).
Sections named after a PocketOne release are from before extensions had versions of their own.

## Unreleased

### Fixed

- A `pocketone` command run while the server is up (any command, including `pitr restore`) no longer swaps a staged restore in under the running server. Only the process holding the data folder (`pb_data/litestream/owner.lock`) applies it, and `pitr restore` without `--to` refuses while a server is running.

## 0.0.2 (2026-12-20)

### Fixed

- A panic during a restore's restart is logged instead of stopping the process.
- A crash in the middle of swapping in a restore no longer loses the database from before the restore: the next start finishes the swap and keeps it as `before-restore.db`.
- A staged restore is dropped instead of applied when the database was written more than five minutes after it was staged (for example, the restart that should have applied it failed and the app kept running). Before, it applied at the next start, whenever that was, and lost everything written since.

## PocketOne v0.0.1-alpha.1 (2026-11-16)

### Added

- Point-in-time restore (Litestream), from Settings → Backups or `pocketone pitr restore`.
