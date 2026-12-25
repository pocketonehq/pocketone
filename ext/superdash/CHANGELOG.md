# Superdash changelog

Changes to `ext/superdash`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

- New: a dashboard at `/_/` that superusers and your app's own users can both sign in to with a password. PocketBase's dashboard is at `/_classic/`.
- New: a sidebar with an item for each area of the app, and tabs for its pages, all made of plugins. Superdash has its own for PocketBase's features, and every extension can bring one through `dashboard.plugin/v1`. A plugin is a folder of [Pages](../pages/README.md) files, and an app adds its own, or replaces a page, in `pb_pages/_superdash/`. Collections lists the app's collections, and each opens its records to search, sort, add, edit, duplicate and delete, with their files. Its Schema and Rules tabs change its fields, indexes and API rules, and collections can be added, renamed, duplicated and deleted. The other pages only say what they will hold so far.
