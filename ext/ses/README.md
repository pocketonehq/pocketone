---
owners: ["@benallfree"]
version: 0.1.0
title: "Amazon SES"
group: binary
summary: "Amazon SES bounces and complaints, received through SNS and raised as mail feedback events."
---

# Amazon SES

> Walkthrough for app owners: [Amazon SES bounces and complaints](docs/index.md). This page is the technical
> reference.

Receives Amazon SES's bounce and complaint notifications through an SNS HTTPS subscription, checks each delivery's
signature, and raises them as [mail.feedback/v1](../contracts/mail/feedback/v1/README.md) events. Whatever acts on
them (Bulk Mail's suppression list, a CRM, your own hooks) never needs to know they came from SES.

## Install

```go
extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), bulkmail.New(bulkmail.Config{}), ses.New(ses.Config{})}, nil, nil)
```

A standard extension: every PocketOne app has it, and it stays idle until the app's mail goes through SES.

## Configure

**Settings → Extensions → Amazon SES** (settings/v1). The SMTP server itself is set on
**Settings → Mail settings**; while it's SES's, a line there says whether bounce reporting works and links to this page.

| Setting | |
|---|---|
| SNS endpoint | The URL to subscribe (read-only): `<API URL>/api/_c/mail.feedback.ses/v1/sns`. It starts with the app's [API URL](../api-url/README.md). |
| Allowed SNS topic ARNs | Comma separated. Empty accepts any topic whose deliveries SNS signed. |

In AWS:

1. Create an SNS topic, and in SES set it as the identity's bounce and complaint notification topic.
2. Turn on **Include original headers** for those notifications, so events carry the headers the app put on each
   message (Bulk Mail reads its campaign from them).
3. Subscribe the SNS endpoint to the topic (HTTPS). The extension confirms the subscription itself.

Below the settings, **Amazon SES bounce reporting** is a checklist of those steps, each marked done, to do, waiting
or failed. The app sees whether its SMTP server is SES's and whether the subscription was confirmed; the AWS console
steps are ticked by hand. **Send test bounce** sends a message through the app's mail settings to SES's mailbox
simulator (`bounce@simulator.amazonses.com`, which doesn't count against your reputation); when its bounce comes back
through SNS, bounce reporting is verified. A real bounce or complaint verifies it too. Changing the SMTP host, or SNS
unsubscribing the endpoint, needs a new proof.

`Config.HTTPClient` fetches SNS signing certificates and confirms subscriptions (default: a 10 s timeout).

## Use

Each SES notification becomes one event per recipient:

| SES | Event |
|---|---|
| Bounce, `Permanent` | `bounce`, `Permanent: true` |
| Bounce, `Transient` or `Undetermined` | `bounce`, `Permanent: false` |
| Complaint | `complaint` |

The test's own bounce isn't raised. `Status` (mail.feedback/v1) says whether the app sends through SES (an
`email-smtp.<region>.amazonaws.com` SMTP host) and when reporting was last verified; Bulk Mail holds campaigns until it
is.

`Source` is `ses`, `Time` is SES's timestamp, and `MessageID` and `Header(...)` are the original message's, when SES
includes them. Identity notifications and configuration-set event publishing (`eventType`) are both read.

## Integrations

| Extension | How they fit |
|---|---|
| [Bulk Mail](../bulkmail/README.md) | Turns permanent bounces and complaints into suppressions, credited to the campaign that sent the message, and sends campaigns only once SES's reporting is verified. |
| [Settings](../settings/README.md) | The settings are a page of their own, Settings → Extensions → Amazon SES. |
| [KV](../kv/README.md) | Required: the settings are stored there. |
| [Superdash](../superdash/README.md) | Its links in the sidebar: Mail → Amazon SES. The pages only say what they will hold so far. |

## Example

```go
// Command example runs one PocketOne app that takes Amazon SES's bounce and complaint notifications and logs each
// mail.feedback/v1 event.
//
//	go run ./example serve
//
// Then, in the dashboard (admin@example.com / password): Settings → Extensions → Amazon SES shows the SNS endpoint to
// subscribe (it has to be reachable from AWS: a tunnel, say, with its address as the Application URL). Add Bulk Mail (ext/bulkmail) to turn the
// events into suppressions.
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password, app user user@example.com / password.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	feedbackv1 "pocketone.dev/ext/contracts/mail/feedback/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/ses"
	"pocketone.dev/ext/settings"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), ses.New(ses.Config{})}, nil, nil); err != nil {
		log.Fatal(err)
	}
	feedbackv1.OnEvent(app).BindFunc(func(e *feedbackv1.Event) error {
		app.Logger().Info("mail feedback", "kind", e.Kind, "permanent", e.Permanent, "email", e.Email, "messageId", e.MessageID)
		return e.Next()
	})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## How it works

The endpoint is the wire contract [mail.feedback.ses/v1](../contracts/mail/feedback/ses/v1/README.md). A delivery is
accepted only when its signature checks out against a certificate fetched over HTTPS from an
`sns.<region>.amazonaws.com` host (cached per URL), and, when topics are set, its topic is one of them. Subscription
confirmations are confirmed by fetching their `SubscribeURL`, which must be an SNS host too. What the extension saw
(the confirmed subscription, the last report, the last proof and the SMTP host it was for, the pending test, the
ticked steps) is kept in the key-value store as `_ses/state`. The checklist calls the extension's own unpublished routes under
`/api/_ext/ses/` (`setup`, `test`, `tick`; superusers only), which change with the checklist and aren't for other
callers.

## License

MIT
