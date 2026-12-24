# Settings changelog

Changes to `ext/settings`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

## 0.1.0 (2026-12-24)

### Upgrading

- `Group` is gone from a section's `Info`: remove it. Every section gets its own page under **Settings → Extensions**. To say something on another settings page, give the section a `Notices` method. `window.pocketone.settings.mount` takes an extension's name instead of a group, and shows that extension's form.
- If your extension has a `secret` field, read it in `Save` and `Test` with `settingsv1.Secret(values, key, typed, saved)`. Until it does, the new **Remove** link leaves the saved secret in place.

### Added

- An extension can add to its section in the dashboard, beyond its fields: `mount:settingsSection:<extension>` fires with the section's element, which fires `saved` after each save.
- An extension can draw its own page under **Settings → Extensions** when a form can't hold it: `window.pocketone.settingsPages["<extension>"] = { title, draw }` in its dashboard script ([A page you draw yourself](../../docs/extensions.md#a-page-you-draw-yourself)).
- **Settings → Extensions** links to the settings of features that have their own screens: Billing and Mail. An extension adds such a link with `{ title, href }` in `window.pocketone.settingsPages`.
- A field can depend on a switch: `ShowIf` names a `bool` field, and the form shows the field only while that one is on. `TestIf` on the section's `Info` does the same for Test.
- An extension can show one line under the form on Settings → Mail settings, with a puzzle icon and a link to its own page if it has one, while it matters there. In Go, a section with a `Notices` method (`settingsv1.Noticer`); `GET /api/_c/settings/v1` returns them as `notices`.

- A notice can go on Settings → Application too: `settingsv1.PageApplication`.
- A notice can go on another extension's settings: `settingsv1.PageOf("billing")`. A page an extension draws itself shows them with `window.pocketone.settings.notices("extensions/<name>")`.
- A saved secret can be removed: a **Remove** link under the field, applied by Save. Over the API, save `null`. A field's `OnRemove` says what stops working without it.
- A notice can carry a value with a copy button: `Copy` on `settingsv1.Notice`.
- A section can link to what its settings produce: `ViewPath` on `settingsv1.Info` (`/robots.txt`).

### Changed

- The pages under **Extensions** are listed by title.
- Each extension's settings have their own page in the dashboard, listed by name under **Extensions** in the Settings sidebar. Before, every form was on one Settings → Extensions page; its address now opens the first extension's page.
- A field for several lines starts at four and grows as you add lines.
- Settings only the host can change say "Only the host can change these."

### Fixed

- The Settings sidebar shows the extensions' settings right after signing in. Before, the link was missing until the page was reloaded.
- A drop-down in a section's form shows a value that isn't one of its choices (set in `pocketone.yaml` or through the API). Before, it showed another choice.

## 0.0.2 (2026-12-20)

### Fixed

- Sections in the `mail` group (Amazon SES) show on Settings → Mail settings, under the mail server form. They didn't
  show anywhere before.

## 0.0.1 (2026-12-03)

- New: a section can declare its fields (text, secret, bool, number, select, url, readonly) and a group. The dashboard
  renders it as a form with Save and Test on its group's page, or under Settings → Extensions when it has no group.

