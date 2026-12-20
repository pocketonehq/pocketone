# Check changelog

Changes to `ext/check`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- `pocketone check [folder]`: lists what to change before an app runs on PocketOne and the newest PocketBase (PocketBase
  0.22 hooks, PocketPages 0.9 and older, calls and requests a shared host refuses, JSON values over 1 MB, the
  Authorization header change in 0.42), with a fix and a guide link for each. `--json` for tools and LLMs.
- The move checks guide (pocketone.dev/docs/move-checks): a section per check with before and after code; each
  finding's `doc` links its section, and a PocketPages finding links Moving from PocketPages 0.x.
