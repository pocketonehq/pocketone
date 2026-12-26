# Mail Relay changelog

Changes to `ext/mailrelay`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- Settings > Mail > Mail relay in [Superdash](../superdash/README.md): whether the host sends the app's mail, as which address, how many messages it sent today, and the limits.
- In Superdash, Mail relay shows today's count and the limit per minute as numbers.

## 0.0.1 (2026-12-24)

### Changed

- The relay's note on Settings → Mail settings is one line under the form, with the extension's name: the address the app sends as and its daily limit. It shows only while SMTP is off. The limit per minute and today's count are no longer in the dashboard; `GET /api/_c/settings/v1/get?extension=mailrelay` still returns them.

