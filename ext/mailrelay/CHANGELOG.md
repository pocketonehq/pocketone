# Mail Relay changelog

Changes to `ext/mailrelay`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Changed

- The relay has a read-only page in the dashboard, **Settings → Extensions → Mail Relay**: the address the app sends as, its limits and how many messages it sent today. Settings → Mail settings has one line that links to it, while SMTP is off, instead of the whole note.
