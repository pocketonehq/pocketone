---
title: Amazon SES bounces and complaints
description: When your app sends through Amazon SES, learn which addresses bounced or complained, so Bulk mail stops mailing them.
path: /docs/ses
section: Email
---

# Amazon SES bounces and complaints

When your app sends mail through Amazon SES, some messages bounce and some people mark them as spam. SES reports each
one. This extension receives those reports, so your app knows which addresses to stop mailing. With
[Bulk mail](/docs/bulk-mail), an address that bounced for good or complained is never sent another campaign.

Every PocketOne app has it; it waits until your app sends through SES. Sending itself goes
through SES's SMTP server, set on **Settings → Mail settings** ([Setting up email with AWS SES](/docs/guides/ses)).

## Where the settings are

Open your app's dashboard at `https://<your app>/_/`, click **Settings**, then **Amazon SES** in the sidebar, under
**Extensions**. When your mail server is SES's, **Mail settings** links to it too.

| Setting | What it does |
|---|---|
| **SNS endpoint** | The address SES's reports go to. Copy it for the next step. You can't edit it. |
| **Allowed SNS topic ARNs** | Optional. The SNS topics to accept reports from, comma separated. Empty accepts any topic SNS signed. |

Click **Save** after changing them.

The endpoint starts with your **Application URL**. If that's a separate site AWS can't reach your app through, set your
app's address on **Settings → Extensions → API URL** first.

## Connect SES

In the AWS console:

1. In **SNS**, create a topic.
2. In **SES**, open your sending identity, and under **Notifications** set that topic for **Bounce** and
   **Complaint** feedback. Turn on **Include original email headers**, so each report says which message and
   campaign it was about.
3. Back in **SNS**, create a subscription on the topic: protocol **HTTPS**, endpoint the **SNS endpoint** from your
   app's settings. Your app confirms the subscription itself; its status turns **Confirmed** in a few seconds.

AWS has to reach the endpoint, so this works on your live app, not on `localhost`.

## Check that it works

Below the settings, **Amazon SES bounce reporting** lists these steps with a mark for each: done, to do, waiting or
failed. Tick the ones done in the AWS console yourself; your app sees the others. Then click **Send test bounce**: your
app mails SES's bounce simulator, which bounces every message without hurting your sending reputation. Within a minute
or so the bounce comes back and the last step turns done. If it doesn't within five minutes, the step says what to
check.

Bulk mail holds campaigns until this works (see [Bulk mail](/docs/bulk-mail)). A real bounce or complaint counts too.
If you change the SMTP server, test again.

## What happens to a report

- A **permanent bounce** (the address doesn't exist) or a **complaint** stops Bulk mail from mailing that address
  again. It's listed under **Mail → Suppressions** in the dashboard, with the campaign that sent it.
- A **temporary bounce** (a full mailbox, a server that was down) only goes in the app's logs, and the address stays
  on your list.

## Reference

- [SES extension](/docs/extensions/ses): every detail, and the events it raises for your own code.
