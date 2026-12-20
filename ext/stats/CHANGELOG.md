# Stats changelog

Changes to `ext/stats`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Fixed

- When reporting measured disk sizes fails, the round is reported again with the next activity report, so the instances' last-active times and sizes are no longer lost.

## 0.0.1 (2026-12-20)

### Fixed

- A panic while measuring one instance's disk use skips that instance instead of stopping the host.

