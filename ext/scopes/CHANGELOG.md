# Scopes changelog

Changes to `ext/scopes` (named `ext/access` until 2026-12-27), newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Fixed

- `pocketone token create --scope` takes the scopes of contracts, such as `files:read`, `litestream` and `settings`, and `pocketone token scopes` lists them. Before, the command refused them with `unknown scope`, and only the dashboard and the API could make such a token.

## 0.1.0 (2026-12-27)

### Upgrading

- In `pocketone.yaml`, rename `access:` to `scopes:`. The app doesn't start until you do. What you saved in the dashboard is kept.
- In a PocketHost or Pocker instance's `extensions`, rename `access` to `scopes`.
- In a Go build, `ext/access` is `ext/scopes`, `access.New()` is `scopes.New()`, and `pocketone.dev/ext/contracts/access/v1` (`accessv1`) is `pocketone.dev/ext/contracts/scopes/v1` (`scopesv1`), whose `Policy` is `Scopes`.
- Scopes you registered with `$apiTokens.registerScope` are declared with `$scopes.declare` now: see [API tokens' changelog](../api-tokens/CHANGELOG.md).

### Added

- `$scopes.declare({ 'posts:publish': 'Publish posts' })` declares what your app's code can do for someone, and `$scopes.can(e.auth, 'posts:publish')`, `$scopes.require('posts:publish')` and the API rule `@request.auth.scopes ?= "posts:publish"` check it. Before, only extensions' operations had scopes that accounts could hold.
- `for: ['users']` in a declaration gives the scope to every account of a collection. A superuser can switch it off.
- Declaring a name twice is an error that says where both are.
- Settings > Access > Scopes in [Superdash](../superdash/README.md): one table of who can use what. Switch off the rows that extensions, your code and `pocketone.yaml` bring, and add your own with a form or as text.

### Changed

- The extension was called Access. Its page in PocketBase's dashboard is **Settings → Extensions → Scopes**, with one table of who can use what and a form that adds a row. **Edit as text** still shows yours as lines.

## 0.0.1 (2026-12-20)

### Added

- The app's policy of who holds which contract scopes: rows naming an auth collection, an optional filter on the
  caller's own record and the grants (`billing`, `billing:read@all`). Extension defaults, `pocketone.yaml`'s
  `access: rows:` and Settings → Access, where a superuser switches defaults and yaml rows off and adds rows. The
  superusers row (`*@all`) is fixed. Grants are cached ten seconds per account and dropped when its record changes.

