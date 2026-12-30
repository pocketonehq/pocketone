# LLM Search changelog

Changes to `ext/llm-search`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

## 0.2.2 (2026-12-29)

### Fixed

- Changing the embedding model while documents were being added or embedded, or when the change failed part way, could leave documents that were never embedded with the new model. A model you set is also no longer replaced by the automatic choice. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).
- Words in a web page with a link, bold or other tag inside them were split (`un believ able`), and a space was added before punctuation after a tag. **Refresh** a source to read its pages again. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).
- Markdown headings such as `## C#` and indented ones, and code blocks fenced with more than three marks, were read wrong, and some links to a section didn't match the id Pages gives its heading. **Refresh** a source to split its documents again. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).
- A document with thousands of headings of the same name took seconds to split. Thanks to @barakplasma ([pull request 23](https://github.com/pocketonehq/pocketone/pull/23)).

## 0.2.1 (2026-12-27)

### Added

- **AI → Search** in [Superdash](../superdash/README.md): make buckets and set their limits, add and refresh sources, read any document with its chunks, cost and error, and change the embedding model.
- **Try it** searches your buckets or chats with a model that answers from them. **Random passages** shows what `$llm.search.sample` returns.

### Changed

- In PocketBase's dashboard, **Search** and **Try it** are under **AI** in the header. **Settings → Extensions → Search** links there.

### Fixed

- Changing the embedding model in the dashboard works when there's content to embed again, and a source whose chunks failed to embed says how many failed.

## 0.2.0 (2026-12-24)

### Upgrading

- Search moved in the dashboard, from its own item in the top menu to **Settings → Extensions → Search**. Update bookmarks: addresses that start with `#/search` are gone.
- The cron job `__pocketoneLlmSearchRefresh__` is now `__p1_ext_llm-search_refresh__`. If a script of yours runs it by name, use the new name.

### Changed

- Search is one page with tabs: **Buckets**, **Try a search**, **Try a chat** and **Embedding model**. The two tests show what your app's searches and AI answers get from your buckets.
- Changing the embedding model asks in the dashboard's own dialog, and says your AI provider may charge for embedding everything again.
- With no embedding model to choose from, the page says so and links to where a provider is added. It also names any provider that didn't list its models, and why.

### Fixed

- In search results and a bucket's documents, a link to a record opens that record. It only opened the collection.

## 0.1.1 (2026-12-20)

- Its token scopes are `llm_search` and `llm_search:read` (were `search` and `search:read`); `llm_search` also covers the reads.

### Fixed

- Stopping or restarting an app while it embedded documents could read its closed database and crash the process (every instance on a multisite host). The embedding worker and source reads now stop with the app, and the app waits for them before closing its databases.
- A document replaced while its earlier version was being embedded is no longer marked failed when that earlier embedding fails: the error belonged to the old text, and the new version embeds as usual.

## 0.1.0 (2026-11-24)

### Added

- `$llm.search.sample({ buckets, count, prefix })` (`sample` in `llm.search/v1`): chunks picked at random from a bucket, with no query and nothing embedded, to draw material from (a story topic nobody has asked about, say).
- LLM Search (`ext/llm-search`, contract `llm.search/v1`, `$llm.search` in page code): named buckets of content an app searches by meaning. An app makes the bucket it needs with `$llm.search.ensure({ name, description })`; admins fill it on the dashboard's new **Search** screen with sources, each one tracked unit: files, folders and zips they drop, pasted text, web pages and Git repositories (read again every hour, day or week), and collections (kept in sync as records are saved and deleted). Adding a source of the same name replaces it; unchanged files cost nothing, missing ones are removed, and identical content anywhere in the app is embedded once. Every bucket uses the app's one embedding model, picked automatically from Settings → LLM and changeable on the screen (everything re-embeds in the background, with progress shown). `await $llm.search.searchAsync({ query, buckets, viewer })` ranks across buckets by meaning and keywords together; `viewer` applies collections' view rules. `enrich` on `$llm` calls adds the best passages to the prompt. `$llm.search.addFolder({ bucket, path, include, exclude, url })` adds a folder of the app's own files on the server (your docs pages, say), read again every five minutes; with `url: "/docs/{path}"` each result's `url` links to its page and section (`/docs/guides/install#macos`).

