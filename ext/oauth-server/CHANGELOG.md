# OAuth Server changelog

Changes to `ext/oauth-server`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

## 0.1.0 (2026-12-24)

### Upgrading

- The cron job `__pbOAuthCleanup__` is now `__p1_ext_oauth-server_cleanup__`. If a script of yours runs it by name, use the new name.

### Changed

- The OAuth server is its own extension, `oauth-server`, split out of `api-tokens`. It provides oauth/v1 and requires
  api-tokens/v1 and the new api-tokens.issue/v1, through which it issues its access tokens. Turn it off on its own with
  `oauth-server: {enabled: false}` in pocketone.yaml (`extensions.oauth-server.enabled: false` for a Pocker instance);
  `collections: [...]` there picks who may sign in. Its collections are renamed on the first start (ids, and so their
  rows, unchanged): `_api_tokens_oauth_clients` → `_oauth_server_clients`, `_api_tokens_oauth_codes` →
  `_oauth_server_codes`. Its signing key and its pages' template set (`oauth`) are unchanged, so signed-in clients stay
  signed in.

  **Upgrading** (Go builds): `apitokens.Config{OAuth: ...}` is now `oauthserver.Config` on `set.OAuthServer`
  (`oauthserver.New(...)`), or `oauthserver.MustRegister(app, ...)` after `apitokens.MustRegister` without the set.
  `apitokens.OAuth(app)` is `oauthserver.For(app)`, `apitokens.OAuthServer` is `oauthserver.Server`, and
  `OAuthConfig.Disabled` is gone: leave the extension out, or turn it off as above. The browser test helper
  `pocketone.dev/ext/api-tokens/apitokenstest` is `pocketone.dev/ext/oauth-server/oauthservertest`.

