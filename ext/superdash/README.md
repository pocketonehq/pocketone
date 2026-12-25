---
owners: ["@benallfree"]
version: 0.0.1
title: "Superdash"
group: authors
summary: "A dashboard at /_/ that superusers and your app's own users sign in to. Plugins add its pages. An early version."
---

# Superdash

Superdash replaces the dashboard at `/_/` with one that superusers and your app's own users can both sign in to. This
is an early version: it has the sign-in page and a home page, and plugins add the rest. PocketBase's dashboard, with
collections, logs and settings, is at `/_classic/`.

## Install

Superdash isn't in the `pocketone` binary. Add it to your own Go build:

```go
extkit.Setup(app, []extkit.Extension{superdash.New(superdash.Config{})}, nil, nil)
```

The module is `pocketone.dev/ext/superdash`.

## Configure

| Setting | Default | What it does |
|---|---|---|
| `collections` | every auth collection with password sign-in on | The auth collections whose accounts may sign in, in the order they're tried. Superusers always can. |

In `pocketone.yaml`:

```yaml
superdash:
  collections: [staff]
```

## Use

Open `/_/` and sign in with your email (or username) and password. There's no account type to choose: Superdash tries
the superusers, then each auth collection that may sign in, and uses the first account the password fits.

- If the same email and password work for a superuser and a user, you're signed in as the superuser.
- Sign-in follows the collection's own rules: its auth rule, rate limits, the superuser IP allowlist and your
  `onRecordAuthWithPasswordRequest` hooks. The hooks run once for each collection tried.
- Accounts that need a second step (MFA) can't sign in here yet, and there are no one-time codes or OAuth2 providers.
  Superusers with MFA can use `/_classic/`.
- You stay signed in for as long as the collection's auth token lasts. Changing the password signs the account out.
- `/_classic/` has its own sign-in, for superusers.
- Links to `/_/#/...`, such as the ones in PocketBase's password reset and email confirmation messages, open in
  `/_classic/`.

### The sidebar and tabs

The sidebar has one item for each area of the app, and an area's pages are tabs. The items are in
three groups: Data, Features and Settings. They all come from plugins. Superdash has its own for PocketBase's features
([superdash/plugins](plugins)), and each extension brings one for its own features: an app with
[Stripe](../stripe/README.md) has a Stripe tab in Billing, and an app without it doesn't. When the app starts, Superdash asks
which plugins there are, so there's no list to keep and nothing to add to your build.

Superdash's own, for superusers only:

| Item | Tabs |
|---|---|
| Collections | No tabs: a list of every collection by name, with the system ones below yours. Each opens a table of its newest 100 records. |
| Database | Fields and rules, Diagram, Export, Import, API preview, SQL console |
| Mail | Sender and server |
| Site | Application |
| Access | Superusers |
| System | Requests, Logs, Scheduled jobs, Backups, File storage |

Only Collections works so far, and only for reading: records can't be searched, added or changed there yet. The other
pages say what they will hold and link to the page in PocketBase's dashboard
that does it for now.

- A collection's table shows every field, hidden ones included, except passwords and token keys. Long values are cut at
  120 characters. A view shows its first 100 records, in the order of its query.

To add pages from your own extension, see [dashboard.plugin/v1](../contracts/dashboard/plugin/v1/README.md). Each
plugin decides what the signed-in account may see.

## Integrations

| Extension | How they fit |
|---|---|
| [Templates](../templates/README.md) | The pages are the `superdash` template set: `template eject superdash` copies them to `pb_templates/superdash/` to edit. Without Templates the built-in pages are served. |
| [UI Cache](../uicache/README.md) | Superdash's pages are never cached. The files PocketBase's dashboard loads keep UI Cache's headers. |
| Every extension with pages of its own | They're tabs when the app has the extension. |

## Example

A PocketBase app with Superdash.

```go
// Command example is a PocketBase app with Superdash at /_/. Run `go run . serve` and open http://127.0.0.1:8090/_/.
//
// Logins (ext/devusers, local testing only): superuser admin@example.com / password, and user user@example.com /
// password.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/superdash"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	if _, err := extkit.Setup(app, []extkit.Extension{superdash.New(superdash.Config{})}, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## How it works

PocketBase serves its dashboard from the wildcard route `/_/{path...}`. Superdash registers exact routes for `/_/`,
`/_/login`, `/_/logout` and each plugin's folder, which take precedence, so no PocketBase code changes. The sign-in form calls
PocketBase's own `auth-with-password` endpoint in-process and keeps the token in an HttpOnly, SameSite=Lax cookie
limited to `/_/`. The API ignores that cookie. Forms posted from another site are refused.

## License

MIT
