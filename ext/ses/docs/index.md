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
through SES's SMTP server, set on **Settings > Mail > Sender and server** ([Setting up email with AWS SES](/docs/guides/ses)).

## Connect SES

Open your app's dashboard at `https://<your app>/_/` and go to **Settings > Mail > Amazon SES**. It lists the steps, with
the next one open. Click **Mark as done** on the ones you do in the AWS console; your app sees the others itself.

1. In **SES**, verify the domain you send from and request production access.
2. In your app, set SES's SMTP server on **Settings > Mail > Sender and server**.
3. In **SNS**, create a topic. In **SES**, open your sending identity, and under **Notifications** set that topic for
   **Bounce** and **Complaint** feedback. Turn on **Include original email headers**, so each report says which message
   and campaign it was about.
4. In **SNS**, create a subscription on the topic: protocol **HTTPS**, endpoint the address the step shows, with a button
   to copy it. Your app confirms the subscription itself; its status turns **Confirmed** in a few seconds.
5. Click **Send test bounce**. Your app mails SES's bounce simulator, which bounces every message without hurting your
   sending reputation. Within a minute or so the bounce comes back and the step is done. If it doesn't within five
   minutes, the step says what to check.

AWS has to reach the endpoint, so this works on your live app, not on `localhost`. The endpoint starts with your
**Application URL**. If that's a separate site AWS can't reach your app through, set your app's address on
**Settings > API URL** first.

Bulk mail holds campaigns until this works (see [Bulk mail](/docs/bulk-mail)). A real bounce or complaint counts too.
If you change the SMTP server, test again.

Your app accepts reports from any topic SNS signed. To take them only from yours, open **Accept only some SNS topics** and
enter their ARNs, comma separated.

## What happens to a report

- A **permanent bounce** (the address doesn't exist) or a **complaint** stops Bulk mail from mailing that address
  again. It's listed under **Mail > Suppressions** in the dashboard, with the campaign that sent it.
- A **temporary bounce** (a full mailbox, a server that was down) only goes in the app's logs, and the address stays
  on your list.

## Reference

- [SES extension](/docs/extensions/ses): every detail, and the events it raises for your own code.
