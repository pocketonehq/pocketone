# Backups changelog

Changes to `ext/backups`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Fixed

- Two restores asked for at once: the second is refused as busy while the first is under way, instead of both being told the app is restoring.

## 0.0.1 (2026-12-20)

### Fixed

- A panic during a restore is logged instead of stopping the process.

