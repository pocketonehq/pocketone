# PITR changelog

Changes to `ext/pitr`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).
Sections named after a PocketOne release are from before extensions had versions of their own.

## Unreleased

## 0.0.2 (2026-12-20)

### Fixed

- A panic during a restore's restart is logged instead of stopping the process.

## PocketOne v0.0.1-alpha.1 (2026-11-16)

### Added

- Point-in-time restore (Litestream), from Settings → Backups or `pocketone pitr restore`.
