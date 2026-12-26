# Amazon SES changelog

Changes to `ext/ses`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- Settings > Mail > Amazon SES in [Superdash](../superdash/README.md): a setup checklist with the SNS endpoint to copy and **Send test bounce**, and the setting for allowed SNS topics. This replaces what the extension showed in PocketBase's dashboard, which is gone.
- In Superdash, the checklist says how many steps are done and opens the next one.

## 0.1.0 (2026-12-24)

### Upgrading

- The API URL is now one setting for the whole app, **Settings → Extensions → API URL** ([API URL](../api-url/README.md)). An address saved here before is ignored: if the Application URL is a separate site, enter this app's own address there after upgrading. A script that saves `apiUrl` in Amazon SES's settings should save it in `api-url`'s instead. A Go build that lists its extensions itself adds `apiurl.New()`; without it Amazon SES uses the Application URL.

### Changed

- Amazon SES has its own page in the dashboard, **Settings → Extensions → Amazon SES**, with its settings and the bounce reporting checklist together. Before, they were two sections under PocketBase's form on Settings → Mail settings. The SMTP server is still set there; while it's SES's, a line under the form says whether bounce reporting works and links to the new page.

## 0.0.1 (2026-12-20)

### Added

- **Bounce reporting setup**: a checklist on Settings → Mail settings (Amazon SES bounce reporting) with each step's
  state, ticks for the AWS console steps, and **Send test bounce** (SES's mailbox simulator); its bounce, or any real
  report, verifies reporting for the SMTP host in use. mail.feedback/v1 `Status` reports it. The checklist calls
  the extension's own unpublished routes (`/api/_ext/ses/`), not a contract. Subscriptions confirmed and unsubscribed are recorded.
- In the standard set: every PocketOne app has it, idle until it sends through SES.

- New extension: Amazon SES bounces and complaints, received through SNS at `mail.feedback.ses/v1` and raised as
  mail.feedback/v1 events (soft bounces too, marked not permanent), with the original message's headers. Takes over
  the SES endpoint Bulk Mail used to have.

