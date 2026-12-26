# Vacuum changelog

Changes to `ext/vacuum`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- Database > Size in [Superdash](../superdash/README.md): each database's size and the free space in it, the last and next run, the schedule, and **Compact now**, which runs it at once. This replaces what the extension showed in PocketBase's dashboard, which is gone.
- The Size page is built from Superdash's components.
- **Compact now** is at the top of the Size page, and the sizes, the last and next run and the schedule are below it.

## 0.0.4 (2026-12-24)

### Changed

- The Vacuum section moved from Settings → Backups to its own page, Settings → Extensions → Vacuum. On a host that provides vacuum/v1, the section is a read-only settings/v1 one with the host's schedule.

## 0.0.3 (2026-12-20)

### Fixed

- The vacuum schedule stops with the app, which waits for a vacuum in progress before closing its databases; a panic in it is logged instead of stopping the process.
- Two saves of the vacuum settings at the same moment leave one schedule running. Before, each save could start its own, and the extra ones vacuumed the databases again every period (writes wait while a vacuum runs) until the app stopped.

## 0.0.2 (2026-11-17)

### Added

- New extension: compacts the app's SQLite databases (`data.db`, `auxiliary.db`) on a schedule, only when enough of a database is free space. The app's admins turn it on and set how often in the Vacuum section of Settings → Backups, which also shows the last and next run; `pocketone.yaml`'s `vacuum` section sets the defaults. Its status is vacuum/v1. On a host that provides vacuum/v1 for its instances, it steps aside and the section shows the host's status, read-only.

