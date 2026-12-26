---
owners: ["@benallfree"]
version: 0.0.1
title: "Mail Trap"
group: authors
summary: "Dev mode: mail from an app without SMTP lands in a built-in inbox."
---

# Mail Trap

A development mail catcher (like MailDev or Mailpit) for testing an extension or app that sends mail. In dev mode, an
app whose SMTP is off sends its mail here instead of the host's `sendmail`, and you read it at http://127.0.0.1:8025.

## Install

Mail Trap is built into `pocketone`, for every app it runs: a standalone app, or an instance on a multisite host.
There's nothing to install: run `pocketone serve --dev` with SMTP off and it's active.

In your own Go build, register it before the app starts:

```go
app := pocketbase.New()
mailtrap.MustRegister(app)
app.Start()
```

With ext/standard's set, add it as an extra, as the stock binary does: `set.Add(mailtrap.New())`. The module is
`pocketone.dev/ext/mailtrap`.

## Configure

There is no `pocketone.yaml` section or settings screen. It turns itself on only when both are true:

- the app is in dev mode (`serve --dev`, or a dev instance on a multisite host), and
- the app's SMTP is off (Settings → Mail → Sender and server).

Turn SMTP on, or run without `--dev`, and it does nothing. Two environment variables move its ports:

| Variable | Default |
|---|---|
| `P1_MAILTRAP_HTTP` | `127.0.0.1:8025` (the web inbox) |
| `P1_MAILTRAP_SMTP` | `127.0.0.1:1025` (SMTP) |

Never expose these ports: anyone who can reach them can read the mail.

## Use

1. Start the app with `--dev`. It prints the inbox address once it's active.
2. Make your extension or app send mail: a verification, a password reset, `$app.newMailClient()`, a bulk mail campaign.
   Each caught message is also printed as one line in the terminal.
3. Open http://127.0.0.1:8025. The list refreshes every 2 seconds. Click a message to see it as **HTML**, **Text** or
   **Raw** source. **Clear** empties the inbox.

It keeps the last 500 messages, in memory only; they're gone when the process exits. If its ports are taken, it still
catches mail and prints each message in the terminal.

## Integrations

### Works with

| Extension | How they fit |
|---|---|
| [Contracts](../contracts/README.md) | Provides `mail.fallback/v1`: with SMTP off, an app's mail goes to the contract's providers in order (`providers: { mail.fallback/v1: [mailtrap, mailrelay] }`); in dev mode Mail Trap takes it, otherwise it passes it on. |
| [Multisite](../multisite/README.md) | With an isolate runtime ([Pocker](../pocker/README.md)), one inbox for every dev instance. Each message is labeled with the instance that sent it (its `X-Pocker-Instance` header), and the inbox filters by instance. |
| [Mail Relay](../mailrelay/README.md) | Mail Relay's example uses the trap's SMTP port as its relay, so relayed mail goes through the real SMTP path and lands here. |
| [Bulk Mail](../bulkmail/README.md) | In dev mode with SMTP off, campaign mail lands in the inbox instead of being sent. |

### Building on Mail Trap

- **Its hook runs last.** It binds `OnMailerSend` after the app's own hooks, so your `onMailerSend` hooks still run
  and can change the message first. When it takes a message it never calls the next handler, so `sendmail` never runs.
- **SMTP for other tools.** The SMTP listener accepts any message (and any AUTH), so anything that speaks SMTP can
  send to it.
- **Go API.** `mailtrap.Default(reason)` returns the process-wide trap, starting it on first use. A `Trap` has
  `Messages()`, `Clear()`, `Add(from, to, raw, label)` and `AddMessage(msg, label)`, and `Handler()` serves the inbox.
  `Trap{SMTPAddr, HTTPAddr}.Start(ctx)` runs a separate trap, for example in a test.
- **Inbox API.** `GET /api/messages` (newest first, without bodies), `GET /api/messages/{id}`,
  `GET /api/messages/{id}/raw` (.eml) and `DELETE /api/messages`, on the inbox address.

## Example

[`example/main.go`](example/main.go) runs one app in dev mode with the trap. Run `go run ./example serve --dev` from
this folder, request a password reset for `user@example.com` (password `password`) from the dashboard (log in as
`admin@example.com` / `password`), and read the mail at http://127.0.0.1:8025.

```go
// Command example runs one app in dev mode with the dev mail trap: request a password reset for user@example.com
// in the dashboard and read the mail at http://127.0.0.1:8025.
//
//	go run ./example serve --dev
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/mailtrap"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app)
	mailtrap.MustRegister(app)
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## How it works

It's built on PocketBase's own `OnMailerSend` hook (the same way [Mail Relay](../mailrelay/README.md) takes over an
instance's mail), so PocketBase is unchanged.

## License

MIT
