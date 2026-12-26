# Access changelog

Changes to `ext/access`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- Settings > Access > Permissions in [Superdash](../superdash/README.md): one table of who can use what. Switch off the rows extensions and `pocketone.yaml` bring, and add your own with a form or as text. This replaces what the extension showed in PocketBase's dashboard, which is gone.

## 0.0.1 (2026-12-20)

### Added

- The app's policy of who holds which contract scopes: rows naming an auth collection, an optional filter on the
  caller's own record and the grants (`billing`, `billing:read@all`). Extension defaults, `pocketone.yaml`'s
  `access: rows:` and Settings → Access, where a superuser switches defaults and yaml rows off and adds rows. The
  superusers row (`*@all`) is fixed. Grants are cached ten seconds per account and dropped when its record changes.

