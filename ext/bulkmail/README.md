---
owners: ["@benallfree"]
version: 0.3.0
title: "Bulk Mail"
group: binary
summary: "Campaigns to your app's own users, with audiences from a collection, a view or SQL."
---

# Bulk Mail

> Walkthrough for app owners: [Bulk mail](docs/index.md). This page is the technical reference.

Campaigns to your app's own users, from the dashboard. You pick who gets the mail with a collection, a view or SQL,
write the message, and Bulk Mail sends it at a steady pace through your app's mail settings. It adds one-click
unsubscribe, keeps a list of addresses that must never be mailed again, and handles bounces and spam complaints.

## Install

Bulk Mail is built into `pocketone` and **on** for every app. Nothing is sent until a superuser starts a campaign.

In your own Go build, register the extension before the app starts. Bind it into the JS runtime too if you want
`$bulkmail` in `pb_hooks`:

```go
mail := bulkmail.New(bulkmail.Config{})

app := pocketbase.New()
extkit.MustRegister(app, kv.New(), mail) // kv keeps its settings
jsvm.MustRegister(app, jsvm.Config{OnInit: func(rt js.Runtime) { extkit.BindJS(app, rt, mail) }})
app.Start()
```

The module is `pocketone.dev/ext/bulkmail`.

## Configure

`pocketone.yaml` has one key, the campaign footer:

```yaml
bulkmail:
  footer: |
    <div style="color:#999;font-size:11px;line-height:1.5">
    <a href="{{unsubscribe_url}}" style="color:#999">Unsubscribe</a> &middot;
    <a href="{{settings_url}}" style="color:#999">Settings</a><br>{{postal_address}}</div>
```

The footer is a small template in the campaign syntax ([Placeholders](#placeholders)): `{{unsubscribe_url}}` and
`{{postal_address}}` are required, and `{{settings_url}}`, `{{topic}}` and `{{app_name}}` are there too. Without it the
footer is the built-in one above: small grey text, styled in the template itself, so a footer of your own sets its own
look. The **Footer** setting overrides it. The plain-text
part shows each link as `label: url`.

The limits are fixed in the binary; `pocketone` uses the defaults:

| Limit | Default | What it does |
|---|---|---|
| Per second | 5 | The most messages this app sends per second. A campaign can only lower it. |
| Per day | None with your own SMTP server, else 5,000 | The most messages this app sends per UTC day, across all campaigns and mail templates. |

Your own SMTP server is the one on **Settings > Mail settings**; the daily limit follows that switch right away.

In a custom build, set them with `bulkmail.Config{Rate, Daily}`. A `Daily` you set also applies with SMTP on.
`Daily: bulkmail.NoBulkMail` forbids sending; the pages then say so.

### Mail > Settings

Campaigns send through the app's own mail server and sender, both set on **Settings > Mail settings**.
Bulk Mail's own settings are on **Mail > Settings** (**Settings > Extensions** links there too):

- **Postal address**: shown in every campaign footer. Anti-spam laws require one, so until it's set no campaign
  sends except [transactional](#transactional) ones: Start, test sends and mail template sends say so, and a campaign sending when
  it's cleared pauses until it's back.
- **Footer**: the campaign footer as a template, over the built-in one and `bulkmail.footer` in `pocketone.yaml`. It
  starts as the default, and you edit it from there. It must contain `{{unsubscribe_url}}` and `{{postal_address}}`.
  The preview under it shows it as you type, with its plain-text version and the reason when it can't be saved.
  **Reset to default** brings the default back. Saved as the default, it follows `pocketone.yaml`.
- **Unverify accounts on a bounce**: on by default. A permanent bounce suppresses the address and also marks the
  accounts with it unverified (in every auth collection but superusers), so mail that checks `verified` stops until
  the owner confirms an address again. Off, the address is only suppressed.
- **Unsubscribe from everything on a spam complaint**: on by default, so a complaint suppresses the address from all
  bulk mail. Off, a complaint unsubscribes it only from the topic of the campaign it was about; when that campaign
  isn't known, or was transactional, the address is still suppressed. Topic unsubscribes a complaint made count
  toward the campaign's complaint brake.
- **Bounce reporting**: the page says whether bounces and complaints reach the app, from each
  [mail.feedback/v1](../contracts/mail/feedback/v1/README.md) provider's `Status`, with a link to where it's set up.
  Campaigns that aren't transactional wait (Start, mail template sends, Resume, and mid-send, which pauses) until a provider that
  carries the app's mail has verified its reports arrive: [Amazon SES](../ses/README.md) by a test bounce on
  **Settings > Extensions > Amazon SES**. Test sends don't wait. In dev mode with SMTP off (the mail trap) nothing waits.
- **Send without bounce reporting**: off by default. On, campaigns send without it, for a mail server that doesn't
  report bounces; addresses that bounce or complain keep getting mail.

Bounces and complaints reach Bulk Mail as mail.feedback/v1 events, from whichever extension receives your mail
provider's reports. Bulk Mail knows no provider.

The top of the page shows this app's limits and how many messages it sent today.

Unsubscribe links are built from **Settings > Application > Application URL**, so set it to
the address people reach your app on. When that address is a site that doesn't reach this app's API (a separate
frontend, say), set **Settings > Extensions > API URL** to the address that does. For example, with the site on Vercel at
`https://example.com` (the Application URL, which PocketBase's own password-reset and verification links must open)
and this app at `https://api.example.com`, set it to `https://api.example.com`; otherwise unsubscribe links open
the frontend, which has no such page, and one-click unsubscribe fails.

The settings are stored in the app's [key-value store](../kv/README.md) as `_bulkmail/settings`, so they go along with its
backups. The page never shows secrets again after saving; the app's own code can read them in the store.

## Use

The dashboard's **Mail** section has **Campaigns**, **Templates**, **Topics**, **Suppressions** and **Settings**. Click a
row in a list to open it. Only superusers see them.

### Write a campaign

1. Open **Mail > Campaigns** and click **New campaign**. Fill in **Name** and pick its **Topic** (see
   [Topics](#topics)): one of yours, **A new topic…**, or **None: a notice about their account** (see
   [Transactional](#transactional)). It starts as a draft for verified users of `users`, with four tabs: **Message**,
   **Audience**, **Send** and **Results**. **Save changes** saves all of them.
2. On **Message**, fill in **Subject** and **Message (HTML)**. **Variables** holds values the message uses
   ([Placeholders](#placeholders)). **Preview and test** saves, then shows the message as the first recipient
   would get it. **Send test** in the preview mails it to the addresses you type, or to you (the signed-in superuser) when that's empty.
3. On **Audience**, choose who gets it:
   - **A collection or view**: a **Collection** (or a view), an optional **Filter** in the same syntax as API
     rules, and the **Email field** that holds the address (an email or text field, or a view's computed column).
   - **A SQL query**: a read-only `SELECT` that returns an `email` column. Every other column is available to the
     message (`{{record.<column>}}`), as it was when sending started.

   Click **Count recipients** to see how many match, how many are suppressed, and a few sample addresses. It counts
   what's in the form, saved or not.
4. **Send** lists what the campaign still needs, or how many people it's ready to go to. Optional: **Send at (UTC)**;
   **Repeat** (every day, 3 days, week, 2 weeks, 3 weeks or 30 days) with **Repeat until (UTC)** (see
   [Repeat](#repeat)); and **Most messages a second** to send slower than the app's limit.

The preview runs no scripts and is kept apart from the dashboard, whatever the message holds. Pictures
from the web don't show in it; a test send has them.

A view is the easy way to build a dynamic audience: it picks who gets mail and computes the columns the message
uses. The [example](example/demo.go) creates one called `newsletter_audience`.

### Placeholders

In the subject and body:

- `{{record.field}}`: a field or column of the recipient's row, for example `{{record.name}}`.
- `{{email}}`, `{{campaign.name}}`, `{{topic}}` (the topic's name), `{{unsubscribe_url}}` (that topic only) and
  `{{settings_url}}` (the reader's topics).
- Campaign vars, added under **Variables** on the campaign's **Message** tab: a name, a type (Text, Number, SQL or JSON) and its value. A
  var `promo` is `{{promo}}`. A SQL var is a read-only `SELECT` run once when sending starts; its first row's `value`
  column is the var, for example `SELECT COUNT(*) AS value FROM users`. The query runs as written: other vars aren't
  substituted into it. Over the API, vars are `{"promo": "X", "count": {"sql": "SELECT ..."}}`.
- `{{if record.field}}…{{else}}…{{end}}` blocks, and `{{if !record.field}}` for the opposite.

Values are HTML-escaped in the body. A footer with **Unsubscribe** and **Settings** links and your postal address is
added ([Configure](#configure) changes it), except to a [transactional](#transactional) campaign.

### Send

Click **Send…**. A question says how many people it reaches, how many it leaves out and when it repeats, and nothing is
sent or scheduled until you answer it. Each time a campaign sends is a **run**: a campaign that
doesn't repeat has one, a repeating one gets a run each time it repeats.

A campaign that was started opens on **Results**. With one run, that's its progress and its recipients, and you can search them and filter them by
status. With more, the runs are listed; click one for its recipients. The numbers update by themselves while a campaign
sends.

While it runs you can **Pause** or **Resume** it. **Cancel campaign**, in the **⋯** menu, asks first and says how many
people won't get it. A campaign paused before its run started asks again when you click **Resume**, since that sends it.
Pause and Cancel take effect at once: at most the one message already going out is sent, and the
sender's own updates (progress counters, finishing the run) never undo them. A canceled campaign can't be started again.
**Duplicate** makes a new draft of any campaign, with no time set.

**Delete** asks first. The campaign's runs and their ledgers go with it. A campaign that's sending can't be deleted
(through the API too): pause or cancel it first.

- Every address is queued once per run. Sending a finished campaign again sends its last run to new matches only.
- Just before its message goes out, each recipient of a collection or view audience is looked up again: one deleted
  since it was queued, or no longer matching the filter or view, is skipped, not failed. A view's rows are matched by
  address.
- A message counts as sent only once the mail server accepts it, so a restart doesn't send twice or skip anyone.
- A permanent error (SMTP 5xx) fails that recipient. Other errors are retried, up to three attempts.
- A run pauses itself when more than 5% of its sends fail after the first 100, or when spam complaints about the
  campaign pass 0.3% of what it has sent (at least 3). The reason shows next to its status.

### Repeat

A campaign with a **Repeat** choice (`repeat_days`: 1, 3, 7, 14, 21 or 30 in the dashboard; any whole number of days
over the API) sends again every that many days:

- When a run starts, the campaign's next run is scheduled (`_bulkmail_runs`, status `scheduled`), `repeat_days` after
  this run's scheduled time (or after it started, when it wasn't scheduled). A run that starts late keeps the series'
  time of day. The campaign shows `scheduled` with that time as `scheduled_at`; changing `scheduled_at` moves it.
  The dashboard refuses to clear that time or set one that has passed, since the run would go out at once.
- No run is scheduled after **Repeat until** (`repeat_until`). Empty: until you cancel the campaign.
- Each run has its own ledger and resolves its audience when it starts, so everyone who matches then is mailed,
  including addresses an earlier run already mailed. Use the audience to drop the people who are done (a filter or
  SQL that leaves out whoever already acted).
- Every run sends the campaign as it is when the run starts: edit the campaign to change the runs to come.
- **Cancel** ends the campaign: the run that's sending stops and the scheduled one is canceled.

### Topics

Every campaign that isn't transactional has a topic (`topic`), such as "New speakers" or "Announcements". Readers
unsubscribe per topic:

- The footer has two links: **Unsubscribe** (also the `List-Unsubscribe` header), which removes the reader from that
  topic only, and **Settings**, a page listing the reader's topics with a checkbox each, **Save**, and **Unsubscribe
  from everything**. Your postal address follows, when set. Messages also carry `List-Id: "<topic>" <slug.host>`,
  with the Application URL's host.
- Before queueing and before each send, an address unsubscribed from the campaign's topic is skipped (ledger reason
  `unsubscribed from this topic`). **Count recipients** counts it as suppressed.
- Everyone gets every topic until they unsubscribe from it.

**Mail > Topics** lists them (`_bulkmail_topics`: `name`, `description`, `sort`). Click a topic to rename or describe
it (the description shows on the preferences page). The arrows in its row move it up or down (the preferences page's
order). **Delete**, in its **⋯** menu, works when no campaign or mail template uses it. Campaigns and unsubscribes point at a topic's id, so renaming it changes nothing else. To ship topics
with an app, create them in a migration with fixed ids; after that they're edited here.

Unsubscribes from a topic are rows in `_bulkmail_unsubscribes` (`email`, `topic`, `source`, `campaign`). An
`unsubscribed` suppression means every topic. A campaign or mail template that isn't transactional must have a
topic: starting it, sending it and test-sending it are refused without one, and a run that loses its topic mid-send
pauses. So a campaign's unsubscribe link only ever removes the reader from one topic. (A link in mail sent before
this rule, from a campaign without a topic, still unsubscribes from everything.)

### Mail templates

A **mail template** is an email your code sends when something happens: a welcome email, a receipt, a "your talk was
accepted". It has no audience or schedule; the code that sends it says who gets it. Write it under **Mail > Templates**
(name, topic, subject, message, default values), then send it from a hook:

```js
// pb_hooks/welcome.pb.js
onRecordAfterUpdateSuccess((e) => {
  const user = e.record
  if (user.getBool("verified")) {
    $bulkmail.send("welcome", {
      to: user,          // a record, "ann@example.com", {collection, filter, params}, or a list of these
      key: user.id,      // once per user: verifying again sends nothing
      hold: "10m",       // optional: time to cancel a mistake on the template's page
    })
  }
  e.next()
}, "users")
```

- `to` is a record (its `email`, and `{{record.field}}` placeholders), an address, a filter
  (`{collection: "users", filter: "team = {:t}", params: {t: team}}`; params are bound, never pasted into the
  filter; `email_field` names another field), or a list of these. Each address gets one send.
- `key` makes it once-only: a template sends once per key and address, and a repeat counts as skipped. Without a key,
  every call sends.
- `vars` fill `{{name}}` placeholders, over the template's **Default values**.
- `hold` ("10m", "2h"; default now) holds the sends that long; until then **Cancel** on the template's **Sends** tab stops one.
- `send` returns `{queued, skipped}`. Called inside a transaction (`$app.runInTransaction`, a hook that runs
  in one), it's part of it: nothing is sent if the transaction rolls back. So are `suppress`, `unsuppress`,
  `isSuppressed` and `unsubscribe`. Start, pause, resume and cancel campaigns after the transaction.
- It throws for an unknown template, a template that can't render, or a marketing template while the postal address
  is missing. Suppressed addresses and addresses unsubscribed from the template's topic are skipped with a reason.
- Template sends go out first, ahead of campaigns, under the same rate and daily limit. A template that isn't
  transactional waits while bounce reporting is unverified, like campaigns.
- **Pause** in the template's **⋯** menu holds its sends until you unpause; too many failures or complaints pause it too.
- The template's **Message** tab shows the code that sends it. **Preview and test** saves it, shows it for a record or an
  address and sends a test. The **Sends** tab lists its sends (`_bulkmail_template_sends`) with their status and reason.
- Edit the wording in the dashboard any time; the wiring stays in `pb_hooks`.

From Go, `bulkmail.For(app).Send(name, bulkmail.SendInput{To, Key, Vars, Hold, App})`; `To` takes a
`*core.Record`, a string, a `bulkmail.SendFilter` or a slice of these. Superusers can send over HTTP and MCP with the
`send` operation of [bulkmail/v1](../contracts/bulkmail/v1/README.md).

### Transactional

Pick **None: a notice about their account** as the topic (`transactional`) for a notice about someone's account or subscription, such
as a billing change, that they should get even if they unsubscribed from your other mail. A transactional campaign:

- has no topic, no unsubscribe footer and no `List-Unsubscribe` headers, and `{{unsubscribe_url}}` is empty;
- still goes to unsubscribed addresses;
- still skips bounced, complained and manually suppressed addresses (mailing those hurts your sending reputation);
- stays transactional for every run when it repeats.

Keep it to the account notice itself. A message that also promotes something is marketing, which the law requires
to carry an unsubscribe link. **Count recipients** counts the way the campaign will send.

### Suppressions

**Mail > Suppressions** has two lists:

- **All campaigns** (`_bulkmail_suppressions`): addresses that never receive campaigns, whatever the audience says.
  Unsubscribes from everything, permanent bounces and complaints are added automatically. Bounced, complained and
  hand-added addresses don't get [transactional](#transactional) mail either; unsubscribed ones still do.
- **One topic** (`_bulkmail_unsubscribes`): addresses that unsubscribed from one [topic](#topics) and still get the
  others.

Each row shows its reason or topic, how it got there (such as the unsubscribe link, the preferences page, the mail
provider or your code), and the campaign or mail template that caused it, linked to its page. Search by address and
filter by reason or topic. Search for a whole address to see what it gets: whether it's on the list and why, or which
topics it unsubscribed from.

**Add address** adds one by hand. Click an address to edit it, or to take it off with **Remove** (**Subscribe again** on
**One topic**) in its **⋯** menu. **Export as CSV** downloads what the list shows, every page of it. The list, filter and search are in the page's address, and each topic's count on **Topics** links to
its unsubscribes.

### Unsubscribing

Every message that isn't [transactional](#transactional) has a signed unsubscribe link and the `List-Unsubscribe` and
`List-Unsubscribe-Post: One-Click`
headers that Gmail and Yahoo require for bulk senders. The link unsubscribes from the campaign's [topic](#topics)
only. Opening it shows a confirm button, so link scanners can't unsubscribe anyone. The one-click request from a mail
provider unsubscribes directly. The preferences page (`{{settings_url}}`) changes nothing until **Save**.
It lists only the topics the address has received mail about (a campaign or mail template about it was sent to it),
plus any it unsubscribed from so it can opt back in; other topics belong to other audiences, so the page never names
them, and saving never changes them (`TopicsFor` is that list). An address with no such mail gets just an
**Unsubscribe from everything** button. The page lists those topics with **Save**, and a small **Unsubscribe from everything** link beside it. The link puts the
address on the **All campaigns** list, so topics added later don't reach it either, and keeps the topic choices: the
page then shows them greyed out with a **Subscribe again** link, which brings them back as they were. Saving with
every topic off counts as everything too. An address that already bounced or complained keeps that reason.

### Try it locally

In dev mode with SMTP off, `pocketone` catches every mail, bulk mail included, in an inbox at
http://127.0.0.1:8025:

```bash
pocketone serve --dev
```

## Integrations

### Works with

| Extension | How they fit |
|---|---|
| [Multisite](../multisite/README.md) | Bulk Mail is a standard member, so every PocketOne app has it, standalone or an instance on a multisite host (reconfigure it with `set.BulkMail = bulkmail.New(...)` on the host's standard set). On Pocker each instance can override its limits (below). `$bulkmail` only reaches the instance's own data, so it's safe for untrusted tenants. |
| [Mailtrap](../mailtrap/README.md) | In dev mode with SMTP off, campaign mail lands in the local inbox instead of being sent. |
| [Superdash](../superdash/README.md) | The same pages are under Mail there, and the settings at Settings > Mail > Bulk mail. |

### Per-instance settings (Pocker)

On Pocker, each instance's `extensions.bulkmail` settings apply over the `Config` given to `bulkmail.New`. A `daily` set
here also applies when the instance uses its own SMTP server:

```yaml
instances:
  - id: abc
    extensions: { bulkmail: { rate: 2, daily: 1000, footer: '<a href="{{unsubscribe_url}}">Stop</a>' } }
  - id: free-plan-app
    extensions: { bulkmail: { daily: 0 } }      # may not send bulk mail
  - id: other
    extensions: { bulkmail: { enabled: false } } # no Bulk Mail at all
```

### Go API

`bulkmail.For(app)` returns the app's service: `Start`, `StartLimit`, `Pause`, `Resume`, `Cancel`, `Preview`, `Test`,
`CountAudience`, `Suppress`, `Unsuppress`, `IsSuppressed`, `Unsubscribe`, `UnsubscribeURL`, `SettingsURL`, `Topics`,
`CreateTopic`, `UnsubscribeFromTopic`, `ResubscribeToTopic`, `IsUnsubscribedFrom`, `UnsubscribedTopics`, `TopicsFor`,
`SetPreferences`, `Send`, `PreviewTemplate`, `TestTemplate`, `CancelTemplateSend`, `SetTemplatePaused`, `Limits`,
and the hooks:

- `OnSend` fires before every campaign and mail template message (not test sends); `e.Template` is set for a mail
  template. Change the message, or return an error to fail that
  recipient.
- `OnUnsubscribe` fires when someone unsubscribes through a link, the one-click header or the preferences page. For an
  unsubscribe from one topic, `e.Topic` holds its id and `e.Suppression` is nil.
- `OnFeedback` fires for each bounce or complaint a provider reports.

`Config.Mailer` swaps the mail client, for example for a platform relay.

### JS API

`$bulkmail` in `pb_hooks`:

```js
$bulkmail.start(id, [limit])     // limit: queue only the next N new recipients
$bulkmail.pause(id); $bulkmail.resume(id); $bulkmail.cancel(id)
$bulkmail.test(id, [to]); $bulkmail.preview(id, [email])
$bulkmail.count({collection, filter, email_field} | {sql})   // {count, suppressed, sample}
$bulkmail.suppress(email, [reason]); $bulkmail.unsuppress(email); $bulkmail.isSuppressed(email)
$bulkmail.unsubscribe(email, [campaignId]); $bulkmail.unsubscribeURL(email, [campaignId]); $bulkmail.settingsURL(email)
$bulkmail.send(template, {to, key, vars, hold})   // send a mail template; returns {queued, skipped}
$bulkmail.limits()               // {rate, daily, sentToday}; daily is 0 when there's no daily limit
```

React to activity with record hooks on the collections below, for example
`onRecordAfterCreateSuccess((e) => { … }, "_bulkmail_suppressions")`.

### API: contracts

Bulk Mail's API is two contracts it provides, plus a section in
[settings/v1](../contracts/settings/v1/README.md) (`?extension=bulkmail`: sender details and limits; the link-signing
secret is never returned):

| Contract | What it covers |
|---|---|
| [bulkmail/v1](../contracts/bulkmail/v1/README.md) | Count an audience; start, pause, resume, cancel, preview and test a campaign; send a mail template (superusers). |
| [mail.suppression/v1](../contracts/mail/suppression/v1/README.md) | The suppression list (check, suppress, unsuppress) and the unsubscribe link in every message (public, signed). Bulk Mail keeps it by default; when another extension provides it, Bulk Mail asks that one before queueing and before each send. |

Its dashboard pages also call a few unpublished routes under `/api/_ext/bulkmail/` (superusers only), such as the
footer preview on Mail > Settings. They change with the pages and aren't for other callers.

Campaigns and suppressions are created and edited through the regular records API. A campaign's `from_name` and
`from_address` override the app's sender, but only through the records API, JS or Go (the dashboard doesn't show
them), since the app's mail account can usually send only as identities it has verified.

## Example

[`example/main.go`](example/main.go) runs one app with bulk mail: the Mail page, campaigns to the app's own users and `$bulkmail` in JS hooks. Run it with `go run ./example serve --dev` from this folder; the dev mail trap at http://127.0.0.1:8025 catches every mail.

```go
// Command example runs one PocketOne app with bulk mail: a "Mail" page in the dashboard, campaigns to the app's
// own users, and $bulkmail in JS hooks.
//
// Run it in dev mode: while SMTP is off, PocketOne's dev mail trap catches every mail (bulk mail included) and
// shows it at http://127.0.0.1:8025, with nothing else to install:
//
//	go run ./example serve --dev
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password, app user user@example.com / password.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/bulkmail"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"

	registerDemoView(app) // a "newsletter_audience" view to use as a campaign audience (demo.go)

	// the same extension value a multisite host gives every instance (set.BulkMail = mail on its standard set)
	mail := bulkmail.New(bulkmail.Config{
		Rate: 5, // messages per second
	})
	extkit.MustRegister(app, kv.New(), mail) // kv keeps its settings

	jsvm.MustRegister(app, jsvm.Config{
		OnInit: func(rt js.Runtime) { extkit.BindJS(app, rt, mail) }, // $bulkmail in JS hooks
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## How it works

- Go module `pocketone.dev/ext/bulkmail`, an [`extkit`](../extkit/extkit.go) extension.
  [`example/main.go`](example/main.go) runs one app with Bulk Mail (`go run ./example serve --dev`).
- The audience is resolved when a run starts and queued into a ledger first (one row per run and address, unique). A background sender then mails one message at a time through the app's mail client, at the lower of the
  app's rate and the campaign's.
- `send` queues mail template sends in `_bulkmail_template_sends` (one row per address; with a key, unique per
  template, key and address). The same sender takes due template sends before campaign rows, renders them at send time
  (so a record recipient's fields are current) and checks suppressions and unsubscribes again.
- SQL audiences and SQL vars run with SQLite's `query_only` on, inside a transaction that is always rolled back.
- Unsubscribe links are signed with HMAC and a per-app secret, generated on first use.
- Feedback: Bulk Mail binds [mail.feedback/v1](../contracts/mail/feedback/v1/README.md)'s `OnEvent`. A permanent
  bounce or a complaint goes on the suppression list (soft bounces are only logged), credited to its campaign: the
  `X-Bulkmail-Campaign` header every campaign message carries (`X-Bulkmail-Template` for a mail template), when the provider returns the original headers; else
  the send whose `Message-ID` the report names; else the campaign that last mailed the address in the past week. An
  unsubscribe event suppresses the address as unsubscribed.

### Data

| Collection | What |
|---|---|
| `_bulkmail_campaigns` | Content, audience, vars, schedule, repeat; and, set by Bulk Mail from its runs, status (the current run's), started and finished times, and counters (all runs added up). |
| `_bulkmail_runs` | Each time a campaign sends: campaign, number (`n`), status (`scheduled`, `sending`, `paused`, `done`, `canceled`), reason, scheduled, started and finished times, counters. |
| `_bulkmail_sends` | The ledger: campaign, run, email, status (`queued`, `sent`, `skipped`, `failed`), reason, attempts, and an SQL audience's row (`data`). |
| `_bulkmail_suppressions` | Addresses that never receive campaign mail, with the reason. |
| `_bulkmail_templates` | Mail templates: name, topic, subject, body, default vars, paused. |
| `_bulkmail_template_sends` | Each mail template send: template, key, email, record, vars, status (`queued`, `held`, `sent`, `skipped`, `failed`, `canceled`), reason, due. |

All are superuser-only system collections with fixed collection and field ids ([`schema.go`](schema.go)). Fields a
newer version adds are added to existing collections when the app starts; bigger changes are native migrations
([`migrations.go`](migrations.go), recorded in `_extension_migrations`). `0001_mail_templates` creates the mail template
collections and turns old triggered campaigns (status `template`) into mail templates with the same ids. `0002_runs`
gives each campaign that has sent its runs (each campaign record becomes a run with the same id), merges each old
repeat series (one campaign per run, linked by `repeat_next`) into one campaign, makes the ledger unique per run and
address, and drops `repeat_next`. Unsubscribe links and feedback that name an old run's id still find its campaign.
`LegacyJSMigration()` emits a PocketBase JS migration that creates the same collections, for apps that move onto this
schema before they run this extension.

## License

MIT
