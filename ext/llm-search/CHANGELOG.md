# LLM Search changelog

Changes to `ext/llm-search`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Fixed

- A document replaced while its earlier version was being embedded is no longer marked failed when that earlier embedding fails: the error belonged to the old text, and the new version embeds as usual.

## 0.1.1 (2026-12-20)

- Its token scopes are `llm_search` and `llm_search:read` (were `search` and `search:read`); `llm_search` also covers the reads.

### Fixed

- Stopping or restarting an app while it embedded documents could read its closed database and crash the process (every instance on a multisite host). The embedding worker and source reads now stop with the app, and the app waits for them before closing its databases.

## 0.1.0 (2026-11-24)

### Added

- `$llm.search.sample({ buckets, count, prefix })` (`sample` in `llm.search/v1`): chunks picked at random from a bucket, with no query and nothing embedded, to draw material from (a story topic nobody has asked about, say).
- LLM Search (`ext/llm-search`, contract `llm.search/v1`, `$llm.search` in page code): named buckets of content an app searches by meaning. An app makes the bucket it needs with `$llm.search.ensure({ name, description })`; admins fill it on the dashboard's new **Search** screen with sources, each one tracked unit: files, folders and zips they drop, pasted text, web pages and Git repositories (read again every hour, day or week), and collections (kept in sync as records are saved and deleted). Adding a source of the same name replaces it; unchanged files cost nothing, missing ones are removed, and identical content anywhere in the app is embedded once. Every bucket uses the app's one embedding model, picked automatically from Settings → LLM and changeable on the screen (everything re-embeds in the background, with progress shown). `await $llm.search.searchAsync({ query, buckets, viewer })` ranks across buckets by meaning and keywords together; `viewer` applies collections' view rules. `enrich` on `$llm` calls adds the best passages to the prompt. `$llm.search.addFolder({ bucket, path, include, exclude, url })` adds a folder of the app's own files on the server (your docs pages, say), read again every five minutes; with `url: "/docs/{path}"` each result's `url` links to its page and section (`/docs/guides/install#macos`).

