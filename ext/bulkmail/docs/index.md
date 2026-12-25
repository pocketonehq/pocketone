---
title: Bulk mail
description: Send a newsletter or announcement to your app's own users, from the dashboard, your terminal or an agent.
path: /docs/bulk-mail
section: Email
discussion: "pocketone.dev/docs/features/bulk-mail"
---

# Bulk mail

Got a newsletter, a launch or a change to announce? Write it once, pick which users get it, and your app sends it at a
steady pace through its own mail settings. Every message gets an unsubscribe link, and people who unsubscribe, bounce
or complain are never mailed again.

This is on for every PocketOne app. Nothing is sent until a superuser starts a campaign.

## Before your first campaign

1. Sign in to the dashboard as a superuser and open **Mail → Sender and server**. Set up your mail server and sender
   there, as you would for any PocketBase app. Campaigns send through them.
2. Open **Mail → Bulk mail settings** and fill in **Postal address**. It's shown in every campaign footer, and
   anti-spam laws require one: no campaign sends without it. Click **Save**.
3. Open **Site → Application** and check that **Application URL** is the address people reach your app on.
   Unsubscribe links are built from it.

## Send a campaign from the dashboard

1. Open **Mail → Campaigns** and click **New campaign**. It starts as a draft for the verified users of `users`.
2. The campaign has a tab for each part, and each tab has its own **Save**. On **Message**, fill in **Name** and pick
   a **Topic**, or type a new one under it (see [Topics](#topics)). Fill in **Subject** and **Body (HTML)**. Use
   `{{record.name}}` (any field of the user's record), `{{email}}` and `{{campaign.name}}` to fill in each message.
   Click **Save and preview** to see it for the first recipient.
3. On **Audience**, pick who gets it: the **Collection**, an optional **Filter** in the same syntax as API rules (such
   as `verified = true`), and the **Email field**. Click **Count recipients** to see how many match, how many are
   suppressed, and a few sample addresses. Click **Save**.
4. To mail yourself a copy, open **Preview and test** and click **Send test**.
5. Click **Send**. The next page says how many people it reaches. Click **Send** there to start.

The campaign's page shows its progress, and the **Runs** tab lists each time it sent. Click a run to see who it went
to. While it runs, you can pause, resume or cancel it. To send a canceled campaign after all, click **Duplicate** and
send the copy.

To delete a campaign, click **Delete** on it or in the list. Pause or cancel it first if it's sending.

To send later, set **Send at (UTC)** on **Schedule** and save. The button then says **Schedule**. To send slower than
your app's limit, set **Most messages a second** there.

For audiences a filter can't express, choose people with **SQL** and write a read-only `SELECT` that returns an
`email` column. Every other column it returns can be used in the message as `{{record.column}}`. A view works too:
pick it as the **Collection**.

## Send it again to new users

Each address gets a run at most once. Click **Send to new matches** on a finished campaign and only users who match now but weren't
mailed by its last run get it.

## Repeat it

To mail the same campaign every week (a reminder, a digest), set **Repeat** on **Schedule** to **Every week**, and optionally
**Repeat until**. It stays one campaign: when a run starts, the next run is scheduled a week after this run's
scheduled time, and the campaign list shows **Every week** and the next time. Each run looks up its audience
again when it starts, so whoever matches then gets it, including people the last run already mailed, and people who
stopped matching (say, they did what the reminder asked) don't. Edits to the campaign apply to the runs to come. To
stop it, click **Cancel campaign**.

## Topics

Every campaign has a topic, such as "New speakers" or "Announcements", so people can stop one kind of email and keep
the rest. Its footer has two links: **Unsubscribe**, which stops that topic only, and **Settings**, a page where they
tick the topics they want (only those they've had mail about: one audience never sees another's topics), or click **Unsubscribe from everything**, which also covers topics you add later.
**Subscribe again** on the same page brings back the topics they had picked.

**Mail → Topics** lists your topics. Rename or describe one (the description shows on the preferences page), move it up
or down to set the order people see, or delete one no campaign or mail template uses.

An account notice, such as a billing change, isn't about a topic: pick **Transactional (account notice)** instead. It
has no unsubscribe link and still reaches people who unsubscribed, so keep it to the notice itself.

## Send one when something happens

Some emails go to one person when something happens: a welcome email when someone verifies their account, or a note
when a talk is accepted. Write those as **mail templates** and send them from a hook:

1. Under **Mail → Templates**, click **New template**. Give it a name (`welcome`), a topic, a subject and a body. Use
   `{{record.name}}` for the recipient's fields and vars such as `{{app}}` for anything else.
2. Send it from `pb_hooks`:

```js
onRecordAfterUpdateSuccess((e) => {
  if (e.record.getBool("verified")) {
    $bulkmail.send("welcome", {
      to: e.record,       // or an address, a filter, or a list
      key: e.record.id,   // once per user
      hold: "10m",        // time to cancel a mistake
    })
  }
  e.next()
}, "users")
```

The `key` makes it once-only: sending it again for the same user sends nothing. The template's page previews it for
any record, sends you a test, lists every send with its status, and has **Cancel** for sends still waiting. **Pause**
holds all its sends until you unpause. You can change the wording there any time.

## From your terminal

Write the campaign in the dashboard first. Then sign in to your app once
([Remote CLI](../../remotes/docs/index.md)) and run it from your terminal:

```bash
pocketone remote bulkmail preview --campaign <id>                  # see the message
pocketone remote bulkmail test --campaign <id> --to you@example.com
pocketone remote bulkmail start --campaign <id>
pocketone remote bulkmail pause --campaign <id>                    # also resume, cancel
```

`--limit 100` on `start` queues at most 100 new recipients, to send a campaign in batches. To see who an audience
reaches before you send:

```bash
pocketone remote bulkmail count --audience '{"collection": "users", "filter": "verified = true", "email_field": "email"}'
```

## From pb_hooks

`$bulkmail` does the same from your JS hooks:

```js
const { count, suppressed } = $bulkmail.count({ collection: "users", filter: "verified = true", email_field: "email" })
$bulkmail.start("CAMPAIGN_ID")
$bulkmail.suppress("someone@example.com")
```

## From an agent

An agent connected to your app over [MCP](/docs/reference/mcp) has a tool for each step: `bulkmail_count`,
`bulkmail_preview`, `bulkmail_test`, `bulkmail_start`, `bulkmail_pause`, `bulkmail_resume`, `bulkmail_cancel` and
`bulkmail_send` (sends a mail template).
Count and preview need a token with the `bulkmail:read` scope, the rest the `bulkmail` scope. Only superusers can run
campaigns.

## Unsubscribes, bounces and complaints

- **Unsubscribe:** every message ends with a footer holding an **Unsubscribe** link (for its topic), a **Settings**
  link (their topics) and your postal address. It also carries the one-click unsubscribe headers that Gmail and Yahoo require from
  bulk senders. Opening the link shows a confirm button, so link scanners can't unsubscribe anyone.
- **Suppressions:** **Mail → Suppressions** has two tabs. **All mail** lists the addresses that never get campaign
  mail, whatever the audience says: unsubscribes from everything, bounces and complaints are added automatically.
  **By topic** lists the people who unsubscribed from one topic and still get the others. Each row links to the
  campaign that caused it. Search, filter by reason or topic, type a whole address to see what it gets, click **Add address** to add one by hand, or **Export
  CSV** to download what the tab shows. Each topic's count on **Topics** opens its list.
- **Bounces and complaints:** your mail provider reports them; permanent bounces and complaints are suppressed and
  credited to the campaign that sent the message. For Amazon SES, set it up and send a test bounce on **Mail →
  Amazon SES** ([Amazon SES](/docs/ses)).
- **Campaigns wait for bounce reporting.** Until a bounce has come back from your provider, campaigns don't send (test
  sends do): **Mail → Bulk mail settings** says why, with a link to the setup. If your mail server can't report bounces, tick
  **Send without bounce reporting** there; addresses that bounce or complain then keep getting mail, which can get
  your mail blocked.

## Limits

- Your app sends at most **5 messages a second** and **5,000 a day** (UTC), across all campaigns. **Mail → Bulk mail
  settings** shows your app's limits and how many it sent today. A host may set other limits for your app.
- A message counts as sent only once the mail server accepts it, so a restart doesn't send twice or skip anyone.
- A permanent error from the mail server fails that recipient. Other errors are retried, up to three attempts.
- A campaign pauses itself when more than 5% of its sends fail after the first 100, or when spam complaints pass 0.3%
  of its sends (at least 3). The reason shows next to its status.

## Try it locally

In dev mode with SMTP off, `pocketone` catches every mail, campaigns included, in an inbox at http://127.0.0.1:8025:

```bash
pocketone serve --dev
```

## Change it

Every campaign ends with a footer of two links, **Unsubscribe** and **Settings**, then your postal address. To word it
your way, edit **Footer** on **Mail → Bulk mail settings**: HTML with
`{{unsubscribe_url}}` and `{{postal_address}}` (both required) and `{{settings_url}}`. **Preview the footer in a new tab** shows it
before you save. Empty it and save to put the default back. To set it for the app in code instead,
put it in `pocketone.yaml`; the setting wins over it:

```yaml
bulkmail:
  footer: |
    <div style="color:#999;font-size:11px;line-height:1.5">
    <a href="{{unsubscribe_url}}" style="color:#999">Unsubscribe</a> &middot;
    <a href="{{settings_url}}" style="color:#999">Settings</a><br>{{postal_address}}</div>
```

Sending uses the server and sender on **Mail → Sender and server**, and you lower the pace per campaign with **Most messages a second**.

## How it works

- [Bulk Mail](/docs/extensions/bulkmail) runs the campaigns, the pages in the dashboard and `$bulkmail`.
- [bulkmail/v1](/docs/contracts/bulkmail/v1) is the contract behind the command, the REST API and the MCP tools.
- [mail.suppression/v1](/docs/contracts/mail.suppression/v1) keeps the suppression list and the unsubscribe link.
- [mail.feedback/v1](/docs/contracts/mail.feedback/v1) carries bounce and complaint reports from your mail provider's
  extension.
