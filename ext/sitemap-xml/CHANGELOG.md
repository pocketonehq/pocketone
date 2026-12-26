# sitemap.xml changelog

Changes to `ext/sitemap-xml`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- Settings > Search engines > sitemap.xml in [Superdash](../superdash/README.md): the settings, and the file as it's served. This replaces what the extension showed in PocketBase's dashboard, which is gone.

### Changed

- Settings > Search engines > sitemap.xml in Superdash shows the file folded below the settings, with a button that copies it.

## 0.0.2 (2026-12-24)

### Changed

- **Settings → Extensions → sitemap.xml** links to `/sitemap.xml`.

## 0.0.1 (2026-12-20)

### Added

- A generated `/sitemap.xml`: Pages' pages, `pb_public`'s HTML files, extra URLs from Settings, and URLs extensions
  and `pb_hooks` add (`$sitemapXml.add(...)`), private paths left out, empty in dev mode and on apps kept out of
  search. Past 50,000 URLs it becomes a sitemap index. Your own `sitemap.xml` answers instead. Off with
  `sitemap-xml: {enabled: false}`.

