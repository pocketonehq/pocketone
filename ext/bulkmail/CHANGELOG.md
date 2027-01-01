# Bulk Mail changelog

Changes to `ext/bulkmail`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Changed

- **There is no daily limit when the app sends through its own SMTP server** (Settings > Mail settings). The default of 5,000 messages a day now applies only with SMTP off. The limit of 5 messages a second stays, and a `daily` that a host or a custom build sets still applies. `$bulkmail.limits()` returns `daily: 0` when there is no daily limit.

## 0.3.0 (2026-12-27)

### Upgrading

- `$bulkmail.send` has no `app` option any more: it's part of the transaction it's called in. Remove `app: txApp` from your calls; one left in is ignored.

### Added

- Mail > Campaigns, Templates, Topics and Suppressions, and Settings > Mail > Bulk mail, in [Superdash](../superdash/README.md).
- In Superdash, a draft campaign has three steps, Message, Audience and Send, and Send lists what's still missing. A campaign that was started opens on Results, with its numbers and recipients.
- In Superdash, a campaign's or template's preview opens beside the message you're writing, with **Send test** under it.
- **A page asks before a campaign starts or is canceled**, with how many people it reaches or who won't get it.
- **Duplicate** makes a new draft of a campaign. Until now a canceled campaign could only be written again.
- **Search for a whole address on Suppressions** to see what it gets.
- **Bulk Mail's section in [settings/v1](../contracts/settings/v1/README.md) describes its fields**, so any settings page can show them as a form.

### Changed

- `$bulkmail.suppress`, `unsuppress`, `isSuppressed` and `unsubscribe` are part of the transaction they're called in. Before, a write there waited forever.
- **Mail** in PocketBase's dashboard has the same campaigns, templates and topics, each opened in a panel over its list.

### Fixed

- A preview or test of a campaign uses its variables as they are now. For a while after an edit it could show an SQL variable's old value.
- Saving Bulk Mail's settings while a transaction called `$bulkmail.send` could leave both waiting forever.
- `bulkmail: {enabled: false}` in `pocketone.yaml` turns it off. It was accepted and ignored.

## 0.2.0 (2026-12-24)

### Upgrading

- The API URL is now one setting for the whole app, **Settings → Extensions → API URL** ([API URL](../api-url/README.md)). An address saved here before is ignored: if the Application URL is a separate site, enter this app's own address there after upgrading. A script that saves `apiUrl` in Bulk Mail's settings should save it in `api-url`'s instead. A Go build that lists its extensions itself adds `apiurl.New()`; without it Bulk Mail uses the Application URL.
- `defaultApiUrl` in Bulk Mail's settings and `Config.PublicURL` in Go are gone. A Go build that sets `PublicURL` sets the app's API URL instead.

### Changed

- **`List-Id` uses the Application URL's host**, not the API URL's, so setting an API URL doesn't rename a list and break readers' mail filters.

- **The bounce reporting link opens the provider's own setup page** (for Amazon SES, Settings → Extensions → Amazon SES), and its text no longer names Settings → Mail settings.

- **The preferences page shows only the reader's topics.** It lists the topics the address has received mail about,
  plus any it unsubscribed from, instead of every topic in the app, so one audience no longer sees another's topics.
  Saving changes only those topics. An address with no topic mail gets just an **Unsubscribe from everything**
  button. Both ledgers get an index on the address.

## 0.1.0 (2026-12-20)

- **Unsubscribing from everything keeps the topic choices.** On the preferences page it's now a small link beside
  **Save**; afterwards the page shows the topics greyed out with a **Subscribe again** link that brings them back as
  they were. Everything covers topics added later, and so does saving with every topic off (before, that
  unsubscribed only from the topics that existed then). An address that already bounced or complained keeps that
  reason instead of becoming "unsubscribed" (which would let transactional mail reach it again).

- **A campaign or mail template that isn't transactional needs a topic to send.** Starting, sending and test-sending
  one without a topic are refused ("choose a topic, or mark it transactional"), and a run that loses its topic
  mid-send pauses. Before, such a campaign sent, and its unsubscribe link unsubscribed the reader from everything.

  **Upgrading:** give a topic to every campaign and mail template that isn't transactional, or mark it
  transactional. A repeating campaign without one pauses at its next run until you do.

- **Suppressions shows both levels**: an **All mail** tab (addresses that get no campaign mail) and a **By topic**
  tab (people unsubscribed from one topic), each with a count. Rows show the campaign, run or mail template that
  caused them by name, linked to its page, and how they got there in words. Search by email, filter by reason or
  topic, remove a row with its trash icon, and export what the tab shows. Each topic's unsubscribe count on **Topics**
  links to its list.

- **Delete a campaign** from the campaign list or its page. Its runs and their recipient lists go with it. A campaign
  that's sending can't be deleted; pause or cancel it first.

- **Campaigns have runs**: each time a campaign sends is a run (new `_bulkmail_runs`) with its own ledger, status and
  progress. A repeating campaign stays one campaign and gets a run each time it repeats, instead of a new campaign per
  send. The campaign list shows one row per campaign with its schedule (**Every week · next** and the time), its
  number of runs and what it has sent so far; the campaign page has a **Runs** tab, and each run has its own page with its
  recipients. **Cancel** ends a repeating campaign. The campaign page is split into tabs (General, Content, Audience,
  Variables, Schedule, Test, Runs), with **Preview** on Content. The campaign record keeps `status` (its current run's) and its
  counters (all runs added up), so bulkmail/v1 and the records API read as before.

- **Send test goes to you by default**: a campaign test with no address and no **Test address**, and a mail
  template test with no address, go to the signed-in user's own email (the dashboard's superuser, or the owner of the
  API token or MCP connection). The campaign's Test address field shows your email as its placeholder.

- **Campaigns wait for bounce reporting**: those that aren't transactional send only once a mail.feedback/v1 provider
  carrying the app's mail has verified its reports arrive (for SES, a test bounce on Settings → Mail settings); one
  already sending pauses if that stops. Mail → Settings shows the status with a link to the setup, and **Send without
  bounce reporting** (`sendWithoutReporting`) overrides it. Dev mode with SMTP off is exempt.

- The suppression list (mail.suppression/v1) needs `mail_suppression` / `mail_suppression:read` (were `suppression` / `suppression:read`); `bulkmail` now also covers `bulkmail_count` and `bulkmail_preview`.

### Upgrading

- Migration `0002_runs` runs on start: every campaign that has sent becomes a campaign with runs, and each old repeat
  series (one campaign per send, linked by `repeat_next`) becomes one campaign with the series' latest content. The
  ledger (`_bulkmail_sends`) gains `run` and is unique per run and address; `repeat_next` is dropped. Code that read
  `repeat_next`, or a campaign's ledger as one send, reads `_bulkmail_runs` instead.

### Added

- **Topics**: every campaign that isn't transactional has a topic (`topic`), picked from one dropdown that also holds
  **Transactional** and **+ New topic**. The unsubscribe link and one-click header remove the reader from that topic
  only. The footer is two links, **Unsubscribe** and **Settings** (a page with every topic), then the postal address. **Mail → Topics** lists,
  renames, describes, orders and deletes them. New collections `_bulkmail_topics` and `_bulkmail_unsubscribes`;
  messages carry `List-Id`; `{{topic}}` and `{{settings_url}}` placeholders. mail.suppression/v1 gains the preferences
  page and a `topic` on check, suppress and unsuppress; bulkmail/v1 count takes `topic`.
- **Footer you can word**: the campaign footer is a template (`{{unsubscribe_url}}` and `{{postal_address}}` required,
  `{{settings_url}}`). Built-in default "Unsubscribe · Settings", overridden by `bulkmail.footer` in
  `pocketone.yaml` (Bulk Mail's first yaml key, also per instance on Pocker), overridden by the **Footer** setting.
  Mail → Settings shows the footer filled in with the default, **Reset to default**, and a live **Preview** (HTML and
  text) from Bulk Mail's own unpublished API (`/api/_ext/bulkmail/preview-footer`, superusers only, not part of bulkmail/v1). The default footer is small grey text (11px, `#999`, links included), styled in the template;
  the footer no longer gets a rule or a grey paragraph around it, only a top margin.
- **Mail templates** (Mail → Templates, `_bulkmail_templates`): an email code sends when something happens, with no
  audience or schedule. `$bulkmail.send(name, {to, key, vars, hold, app})`, `Send` in Go and bulkmail/v1's `send`
  (superusers) send it to a record, an address, a filter (`{collection, filter, params}`, params bound) or a list;
  `key` sends once per template, key and address; `hold` holds sends to cancel a mistake; inside a transaction nothing
  sends if it rolls back. Returns `{queued, skipped}`. Sends (`_bulkmail_template_sends`) go out ahead of campaigns
  under the same rate and daily limit, with the same suppression, topic, postal address and bounce reporting checks,
  footer and headers (`X-Bulkmail-Template`). The template's page shows the send snippet, Preview, Send test, Pause,
  and its sends with Cancel on held and queued ones. Created by the extension's first native migration
  (`0001_mail_templates`). They replace triggered campaigns: status `template`, `template_of`, `trigger_key`,
  `$bulkmail.trigger`, `Trigger` and the `trigger` operation are gone, and the migration turns `template` campaigns
  into mail templates with the same ids.
- **Transactional (account notice)** on a campaign (`transactional`): no unsubscribe footer or `List-Unsubscribe`
  headers, and unsubscribed addresses still get it; bounced, complained and manually suppressed addresses are still
  skipped. For notices about someone's account or subscription. `bulkmail/v1` count takes `transactional` to count the
  same way. Existing campaigns collections get the field on start.
- **Repeat** (every day, 3 days, week, 2 weeks, 3 weeks or 30 days) and **Repeat until (UTC)** on a campaign (`repeat_days`, `repeat_until`): when a run starts,
  the next is scheduled as a new campaign with the same content and audience, so a reminder can go out every week
  until a date. Each run looks up its audience again. Existing campaigns collections get the new fields on start.

### Changed

- **Links URL is now API URL** (`linksUrl` → `apiUrl`): it's where this app's API is reached, and the field shows
  the Application URL as its placeholder. A saved Links URL is dropped: set it again.
- **Bounces and complaints are two settings** on Mail → Settings, replacing **Unverify accounts on a bounce or
  complaint** (`unverifyOnFeedback`): **Unverify accounts on a bounce** (`unverifyOnBounce`, on by default) and
  **Unsubscribe from everything on a spam complaint** (`complaintUnsubscribesAll`, on by default; off, a complaint
  unsubscribes the address from the complained-about campaign's topic only). A complaint no longer unverifies accounts.
  A saved `unverifyOnFeedback` is ignored.
- **Unsubscribe mailbox setting removed** (`unsubscribeMailto`): nothing read that mailbox. `List-Unsubscribe` carries
  only the unsubscribe link, the one in the footer, which mail apps' one-click Unsubscribe buttons POST to.
- **Bulk mail settings moved to Mail → Settings**, a page in the Mail sidebar, from under the form on Settings → Mail
  settings. The mail server and sender stay on Settings → Mail settings.
- **No bulk mail without a postal address**: a campaign or mail template that isn't transactional won't start, test-send,
  send or resume until **Postal address** is set, and one sending when it's cleared pauses.
- Bulk Mail no longer receives mail providers' reports: it acts on mail.feedback/v1 events from whichever extension
  does ([Amazon SES](../ses/README.md) for SES). The SES (SNS) endpoint, the allowed SNS topics, the generic webhook
  and its secret are gone from the Bulk mail settings; `Config.HTTPClient` is removed. Set the topics in the Amazon
  SES section and subscribe its endpoint instead.
- A bounce or complaint is credited to its campaign by the `X-Bulkmail-Campaign` header, else the send whose
  `Message-ID` it names (sends gain an index on `message_id`, added on start), else the campaign that last mailed the
  address in the past week, so the complaint brake works when the provider leaves the headers out. Soft bounces are
  logged.

### Fixed

- The sender stops with the app, which waits for it before closing its databases; a panic in it is logged instead of stopping the process.
- **SQL audiences send every column**: a real send now renders `{{record.<column>}}` and `{{if record.<column>}}` from each person's row, as Preview and Send test do; it used to get only `email` and `id`. The row is saved on the send (`_bulkmail_sends.data`) when the campaign queues, so the message shows the data as of queueing.

- **Pause** and **Cancel** on a sending campaign stick. The sender saved its own copy of the campaign after each
  message (to update the counters), which put the status back to sending and cleared the reason whenever a Pause or
  Cancel landed while a message was going out, so a steadily sending campaign could not be paused. The sender now
  changes only the fields it means to, checks the status again before each message, and finishes, brakes or marks
  the daily limit only while the campaign is still sending. Cancel skips the queue and sets the status in one step.

## 0.0.2 (2026-12-03)

### Added

- **Links URL** setting (Settings → Mail → Bulk mail, `linksUrl`): the base of unsubscribe links and the feedback URLs,
  for an app whose Application URL doesn't reach its API.
- **Unverify accounts on a bounce or complaint** (Settings → Mail → Bulk mail, `unverifyOnFeedback`, off by
  default): a permanent bounce or a complaint also marks the accounts with that address unverified.

### Changed

- A campaign's vars are edited as a list (**New var**: name, type, value) instead of a JSON box; an SQL var gets
  its own query field.

### Fixed

- Recipients of a collection or view audience are looked up again just before sending: one deleted since the campaign
  was queued, or no longer matching its filter or view, is skipped instead of mailed.

## 0.0.1 (2026-11-24)

### Changed

- The settings are kept in the app's key-value store (kv/v1) under the private name `_bulkmail/settings`; the old
  `_params` row `bulkmail` moves there by itself the first time they're read, so unsubscribe links keep working.

### Fixed

- An address whose suppression check fails (a database error) is skipped and the error logged, instead of being
  mailed as if it weren't suppressed.

