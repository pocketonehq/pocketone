# llms.txt changelog

Changes to `ext/llms-txt`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- Settings > Search engines > llms.txt in [Superdash](../superdash/README.md): the preamble, and the file as it's served. This replaces what the extension showed in PocketBase's dashboard, which is gone.

### Changed

- Settings > Search engines > llms.txt in Superdash shows the file folded below the settings, with a button that copies it.

## 0.0.2 (2026-12-24)

### Changed

- **Settings → Extensions → llms.txt** links to `/llms.txt`.

## 0.0.1 (2026-12-20)

### Added

- A generated `/llms.txt` for agents browsing your app: your app's name, a preamble you write in Settings →
  Extensions → llms.txt, then sections extensions and `pb_hooks` add (`$llmsTxt.add(heading, content)`, merged by
  heading). Your own `llms.txt` in `pb_public` or `pb_pages` answers instead. Off with `llms-txt: {enabled: false}`.
- With [Pages](../pages/README.md), a `## Pages` section lists every page with its title; private paths
  ([robots.txt](../robots-txt/README.md)) are left out.

