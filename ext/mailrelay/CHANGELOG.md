# Mail Relay changelog

Changes to `ext/mailrelay`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- Mail → Mail relay in the sidebar of [Superdash](../superdash/README.md). This replaces what the extension showed in PocketBase's dashboard, which is gone. The new pages only say what they will hold so far.

## 0.0.1 (2026-12-24)

### Changed

- The relay's note on Settings → Mail settings is one line under the form, with the extension's name: the address the app sends as and its daily limit. It shows only while SMTP is off. The limit per minute and today's count are no longer in the dashboard; `GET /api/_c/settings/v1/get?extension=mailrelay` still returns them.

