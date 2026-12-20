# Mail Trap changelog

Changes to `ext/mailtrap`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

## 0.0.1 (2026-12-20)

### Fixed

- A panic on one of its background goroutines is logged (`background panic recovered`) instead of stopping the process.

