# API URL changelog

Changes to `ext/api-url`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- Site → API URL in the sidebar of [Superdash](../superdash/README.md). This replaces what the extension showed in PocketBase's dashboard, which is gone. The new pages only say what they will hold so far.

## 0.0.1 (2026-12-24)

### Added

- New extension, in the standard set: one **API URL** setting (Settings → Extensions → API URL) for an app whose Application URL is a separate site. Mail, Billing and Amazon SES use it for links and webhook addresses, and a line on Settings → Application and on each of their settings pages says which address is in use. Go code reads it with `apiurlv1.Base(app)` ([api-url/v1](../contracts/api-url/v1/README.md)).

