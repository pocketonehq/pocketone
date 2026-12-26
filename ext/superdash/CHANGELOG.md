# Superdash changelog

Changes to `ext/superdash`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

- New: a second dashboard at `/_/` that superusers and your app's own users can both sign in to. PocketBase's opens until a superuser chooses this one with **Try the new Superdash!**. Each superuser's choice is saved with their account. Users sign in at `/_/login`.
- New: a sidebar with an item for each area of the app, and tabs for its pages. Superdash has the pages for PocketBase's features, and every extension can bring its own through `superdash.pages/v1`. They are a folder of [Pages](../pages/README.md) files, and an app adds its own, or replaces a page, in `pb_pages/_superdash/`. Collections lists the app's collections, and each opens its records to search, sort, add, edit, duplicate and delete, with their files. Its Schema and Rules tabs change its fields, indexes and API rules, and collections can be added, renamed, duplicated and deleted. Auth collections have a Sign-in tab.
- New: pages for the rest of PocketBase's dashboard: a diagram of the collections with their rules, export, import with a review of every change, API preview, a SQL console, application, request, mail and file storage settings, superusers, backups, scheduled jobs and logs.
- New: sign in with a password, a one-time password, OAuth2 or MFA, reset a forgotten password, and go on to the page you asked for. The links in PocketBase's emails, the link to set up a new app, and bookmarks of its dashboard open in Superdash.
- New: pick a geoPoint field's place on a map in a record's form, with an address search.
- New: a kit of components for the dashboard's pages and yours (`require('ui')`): buttons, inputs, tables, tabs, notices, badges, menus and the rest, listed in the README and shown at `/_/kit`. Every [Lucide](https://lucide.dev) icon is there by name, for `ui.icon()` and for a sidebar item's `icon` in `+superdash.ts`; `/_/kit/icons` searches them.
- New: light, dark or auto colors, chosen in the header, and links to the docs and the versions at the bottom of every page for superusers.
- New: SQL, rules, JSON and HTML have colors where you write them.
- New: it asks before it deletes an index, emails an account or signs it out everywhere, changes `verified` by hand, renames a collection or field, saves API rules on https, or points an OIDC provider with linked accounts at another server.
- New: the logs search suggests names and keeps recent searches. Drag across the chart to zoom, and move it earlier or later.
- New: `superdashtest`, for testing an extension's dashboard pages.
