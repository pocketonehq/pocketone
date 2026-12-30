# OAuth Server changelog

Changes to `ext/oauth-server`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

## 0.3.0 (2026-12-29)

### Upgrading

- If you ejected the `oauth` templates, add the **Go to** link (`{{.ReturnURL}}`) from the built-in `done.tpl` and
  `error.tpl` to your copies. Without it, those pages show the message only.

### Changed

- When a client that registered itself sends a request with a problem, or the person clicks **Deny**, the browser stays on
  a page that says so and links to the client's address, instead of being redirected there. Clients added with
  `oauth clients add`, the CLI and clients with a trusted metadata document are redirected as before
  ([When a request fails](README.md#when-a-request-fails)).

## 0.2.0 (2026-12-27)

### Upgrading

- In a Go build without the standard set, call `clicmdv1.Mount(app, app.RootCmd)` after `extkit.Setup` to get the `oauth` command.

### Added

- The consent page lists the [scopes](../scopes/README.md) the person holds, such as those their [roles](../roles/README.md) give them, so they can limit a client to some.

### Changed

- Device sign-ins are limited to 30 new codes per client IP in 10 minutes and 1,000 unexpired codes in total, client
  self-registration to 60 per client IP in 10 minutes and 1,000 clients nobody has approved yet (the oldest make room),
  and a `resource` to 500 characters. Expired codes are removed every 10 minutes
  ([Limits](README.md#limits)).

### Fixed

- Sign-in page: pressing Enter signs you in. In an app with several kinds of accounts it switched to the first tab and cleared the form.
- Consent page: ticking a scope selects **Only these**. It left **Full access** selected.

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

