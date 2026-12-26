# robots.txt changelog

Changes to `ext/robots-txt`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- Settings > Search engines > robots.txt in [Superdash](../superdash/README.md): the settings, with the less common ones under **More options**. This replaces what the extension showed in PocketBase's dashboard, which is gone.

## 0.1.0 (2026-12-24)

### Upgrading

- If a script or agent saves robots.txt's settings through settings/v1 (`settings_save`), send the new values: `searchEngines` (`list`, `ask`, `hide`), `aiAnswers` (`allow`, `ask`) and `aiTraining` (`allow`, `ask`, `block`) replace `noIndex`, `blockAITraining`, `search`, `aiInput` and `aiTrain`. All three are required in every save. Saved settings and `pocketone.yaml` stay as they are.

### Changed

- **Settings → Extensions → robots.txt** has one drop-down each for search engines, AI answers and AI training, instead of five switches. Before, two of them could disagree: with training crawlers blocked, the page could still show training as allowed.
- The page links to `/robots.txt`.

## 0.0.1 (2026-12-20)

### Added

- A generated `/robots.txt`: the dashboard (`/_/`) closed, rules from extensions and `pb_hooks`
  (`$robotsTxt.add({ disallow })`), private paths (Settings, Pages' `+config` `private:`, `$robotsTxt.private`) kept
  out of search with `X-Robots-Tag: noindex`, a `Sitemap:` line, and a switch to block AI training crawlers. Dev mode
  and **Keep this app out of search results** send `noindex` everywhere. Your own `robots.txt` in `pb_public` or
  `pb_pages` answers instead. Off with `robots-txt: {enabled: false}`.
- A `Content-Signal` line (contentsignals.org): `search=yes, ai-input=yes, ai-train=no` for every crawler by default.
  Set each signal and the user agents in Settings, or under `robots-txt: content_signal:` in `pocketone.yaml`; a
  value saved in Settings is used over the file's. `search=no` while the app is kept out of search, `ai-train=no`
  while AI training crawlers are blocked.

