# Superdash changelog

Changes to `ext/superdash`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

- New: a dashboard at `/_/` that superusers and your app's own users can both sign in to with a password. PocketBase's dashboard is at `/_classic/`.
- New: a sidebar made of plugins. Superdash has its own for PocketBase's features, and every extension can bring one through `dashboard.plugin/v1`. Collections shows each collection's newest 100 records; the other pages only say what they will hold so far.
