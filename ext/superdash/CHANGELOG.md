# Superdash changelog

Changes to `ext/superdash`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

- Fixed: a backup over 100 MB couldn't be uploaded to an app behind Cloudflare, and the page said "Uploading…" for good. The browser now sends a backup in parts of 32 MB, so neither Cloudflare's limit nor the 5 minutes a request may take applies to the whole file. It shows how much has been sent, sends a part again when the connection breaks, and says why when the upload fails. **Start from a backup instead**, on the page that sets up a new app, does the same.

## 0.0.2 (2026-12-29)

- Fixed: buttons that test something without leaving the page said "Not found. There's no such page, or your account can't open it." instead of the result. They are the S3 tests in File storage and Backups, **Send test email**, **Try the query**, **Count recipients** in Bulk Mail, and the tests of AI providers, payment processors and extension settings. File storage runs its test when it opens, so it showed this each time with S3 on.

## 0.0.1 (2026-12-27)

- New: a second dashboard at `/_/` that superusers and your app's own users can both sign in to. PocketBase's opens until a superuser chooses this one with **Try the new Superdash!**. **Go back to the old superadmin** in Superdash, and **Use the classic superadmin** on its sign-in page, switch back. Everyone's choice is saved with their account.
- New: your app's own users can use PocketBase's dashboard too, once their collection is let in. They see the collections that their roles and the API rules let them list, and can change what the rules allow. An app adds screens of its own there with `pocketone.screen`, and the `+superdash.ts` of the same page in Superdash has their place in the menu and who may open them. An account that may open any gets those instead of the collections.
- New: Settings > Extensions > Superdash in PocketBase's dashboard chooses whose accounts can sign in.
- New: a sidebar with what you work in: Home, Collections, Database, Mail, AI, Billing, your app's own pages, Logs, Files, Backups and Scheduled jobs. What you set up once is in Settings, by group. **Go to…** (Cmd+K or Ctrl+K) finds any page or collection.
- New: a **Superdash** switch on an auth collection's Sign-in tab lets its accounts sign in. It works at once, without a restart.
- New: a folder's `+superdash.ts` can declare or name `scopes`, which superusers put in [roles](../roles/README.md). People with any of them can open its pages.
- New: a home page with what needs doing, the last day's requests, the newest records and a card for each area in use. Extensions and your app add their own with `home` in `+superdash.ts`.
- New: records, log entries and forms open in a panel over their list, so the list stays where it is.
- New: Superdash has the pages for PocketBase's features, and every extension can bring its own through `superdash.pages/v1`. They are a folder of [Pages](../pages/README.md) files, and an app adds its own, or replaces a page, in `pb_pages/_superdash/`. Collections lists the app's collections, and each opens its records to search, sort, add, edit, duplicate and delete, with their files. Its Schema and Rules tabs change its fields, indexes and API rules, its API tab has the calls with examples, and collections can be added, renamed, duplicated and deleted. Auth collections have a Sign-in tab.
- New: pages for the rest of PocketBase's dashboard: a diagram of the collections with their rules, export, import with a review of every change, a SQL console, application, request, mail and file storage settings, superusers, backups, scheduled jobs and logs.
- New: sign in with a password, a one-time password, OAuth2 or MFA, reset a forgotten password, and go on to the page you asked for. The links in PocketBase's emails, the link to set up a new app, and bookmarks of its dashboard open in Superdash.
- New: pick a geoPoint field's place on a map in a record's form, with an address search.
- New: a kit of components for the dashboard's pages and yours (`require('ui')`): buttons, inputs, tables, tabs, notices, badges, menus and the rest, listed in the README and shown at `/_/kit`. Every [Lucide](https://lucide.dev) icon is there by name, for `ui.icon()` and for a sidebar item's `icon` in `+superdash.ts`; `/_/kit/icons` searches them.
- New: light, dark or auto colors, chosen in your account's menu, and links to the docs and the versions at the bottom of every page for superusers.
- New: SQL, rules, JSON and HTML have colors where you write them.
- New: it asks before it deletes an index, emails an account or signs it out everywhere, changes `verified` by hand, renames a collection or field, saves API rules on https, or points an OIDC provider with linked accounts at another server.
- New: the logs search suggests names and keeps recent searches. Drag across the chart to zoom, and move it earlier or later.
- New: `superdashtest`, for testing an extension's dashboard pages.

