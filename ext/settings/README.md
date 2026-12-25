---
owners: ["@benallfree"]
version: 0.1.0
title: "Settings"
group: binary
summary: "One API for the settings an app's admins change for its extensions. On by default."
---

# Settings

One API for the settings an app's admins change for its extensions: Litestream's S3 bucket, Bulk Mail's sending settings,
and any extension that registers a section. The dashboard screens, the CLI and agents all use it.

## Install

Settings is built into `pocketone` and **on by default**; there's nothing to install. In your own Go build:

```go
extkit.Setup(app, []extkit.Extension{settings.New(), litestream.New(litestream.Config{})}, nil, nil)
```

The module is `pocketone.dev/ext/settings`.

## Configure

There's nothing to configure.

## Use

It provides the [settings/v1](../contracts/settings/v1/README.md) contract (superusers only):

```bash
curl -H "Authorization: $TOKEN" https://app.example.com/api/_c/settings/v1                      # which extensions
curl -H "Authorization: $TOKEN" "https://app.example.com/api/_c/settings/v1/get?extension=litestream" # one extension's
```

Agents get the same through MCP (`settings_list`, `settings_get`, `settings_save`, `settings_test`).

## Integrations

| Extension | How they fit |
|---|---|
| [Litestream](../litestream/README.md) | Its S3 destination is a section. |
| [Bulk Mail](../bulkmail/README.md) | Its sending settings are a section. |
| [Contracts](../contracts/README.md) | settings/v1 is the contract; a host could provide it instead. |

## Example

An app with one extension that has settings, [`signupalert`](example/signupalert/signupalert.go).
[Admin settings](../../docs/extensions.md#admin-settings) in the extension guide explains its code.

```go
// Command example is a PocketOne app with one extension that has admin settings, signupalert: Settings → Extensions →
// Signup alert in the dashboard, and `curl -H "Authorization: <superuser token>" http://127.0.0.1:8090/api/_c/settings/v1`.
// With a `signup-alert: {url: ...}` section in pocketone.yaml, the same page is read-only.
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password.
package main

import (
	"log"
	"os"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/config"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/settings/example/signupalert"
)

func main() {
	if _, err := config.Load(config.FromArgs(os.Args[1:])); err != nil { // pocketone.yaml, if there is one
		log.Fatal(err)
	}
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), signupalert.New()}, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## License

MIT
