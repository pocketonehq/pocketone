---
owners: ["@benallfree"]
version: 0.0.1
title: "API URL"
group: binary
summary: "One setting for the address this app is reached at, for links and webhook addresses, when the Application URL is a separate site."
---

# API URL

PocketBase's **Application URL** is where people open your site. When the site is somewhere else than this app (a
frontend on another host), extensions can't use that address for links and webhook addresses that have to reach the
app. This extension adds one setting for the right one. [Bulk Mail](../bulkmail/README.md) uses it for unsubscribe and
email settings links, [Billing](../billing/README.md) for webhook and checkout-page URLs, and
[Amazon SES](../ses/README.md) for its SNS endpoint.

It provides the [api-url/v1](../contracts/api-url/v1/README.md) contract.

## Install

API URL is built into `pocketone` and **on by default**. In your own Go build:

```go
extkit.Setup(app, []extkit.Extension{settings.New(), apiurl.New()}, nil, nil)
```

The module is `pocketone.dev/ext/api-url`.

## Configure

In the dashboard (`/_/`), open **Settings → Extensions → API URL**. A line on **Settings → Application** says which
address is in use and links there, and so does a line on the settings page of each extension that uses it.

| Setting | What it does |
|---|---|
| API URL | Empty: extensions use the Application URL. Set it when that's a separate site: with the site at `https://example.com` and this app at `https://api.example.com`, enter `https://api.example.com`. |

PocketBase's own emails (password reset, verification) keep using the Application URL.

An app turns the extension off with `api-url: {enabled: false}` in its `pocketone.yaml`. Extensions then use the
Application URL.

### Addresses saved before this setting

Bulk Mail, Billing and Amazon SES each had an API URL of their own. The first start with this extension moves the
address here. If they held different ones, the first one found is used for all of them, and the others are dropped with a
line in the app's log.

## Use

Go code asks for the address with `apiurlv1.Base(app)` each time it builds a link:

```go
base, err := apiurlv1.Base(app) // https://api.example.com
```

## Integrations

| Extension | How they fit |
|---|---|
| [Bulk Mail](../bulkmail/README.md) | Unsubscribe and email settings links start with this address. |
| [Billing](../billing/README.md) | Webhook and checkout-page URLs start with it. |
| [Amazon SES](../ses/README.md) | The SNS endpoint starts with it. |
| [Settings](../settings/README.md) | Shows the setting in the dashboard, and the lines that link to it. |

## Example

An app with the setting, and an endpoint that shows the address in use.

```go
// Command example runs one PocketOne app with the API URL setting and an endpoint that shows the address in use.
//
//	go run ./example serve
//	curl http://127.0.0.1:8090/address
//
// Set another one in the dashboard, Settings → Extensions → API URL, and run curl again.
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password.
package main

import (
	"log"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	apiurl "pocketone.dev/ext/api-url"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/settings"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	if _, err := extkit.Setup(app, []extkit.Extension{settings.New(), apiurl.New()}, nil, nil); err != nil {
		log.Fatal(err)
	}
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/address", func(e *core.RequestEvent) error {
			base, err := apiurlv1.Base(e.App)
			if err != nil {
				return err
			}
			return e.String(http.StatusOK, base+"\n")
		})
		return se.Next()
	})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## How it works

The setting is stored in the app's [key-value store](../kv/README.md) under the private name `_api-url/settings`, so it
goes along with backups.

## License

MIT
