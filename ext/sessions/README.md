---
owners: ["@xhmax1018"]
version: 0.1.0
title: "Sessions"
group: services
summary: "Sign out individual logins and limit concurrent sessions on web, desktop and mobile."
---

# Sessions

A user can sign out a laptop while keeping a phone signed in. Each successful interactive login gets a session ID
in its PocketBase JWT. Refresh preserves that ID. Clients sharing a JWT share the same session.

## Install

Add `sessions.New(sessions.Config{Collections: []string{"users"}})` to the app's extension set. Include KV for
settings and Scopes for self-service. The extension is opt-in and manages no collections by default.

**Before enabling a collection**, ask existing clients to sign in again. Their old tokens have no session ID.
Disabling management or removing the extension stops session checks. A revoked JWT that still passes native
authentication can then work again. Keep management enabled until those tokens expire or rotate their signing keys.

## Configure

In `pocketone.yaml`, choose the auth collections to manage and the number of logins each account may keep.

```yaml
sessions:
  collections: [users]
  limits:
    web: 1
    desktop: 1
    mobile: 1
```

Use collection IDs if collections may be renamed. Names resolve at startup. A collection can appear once, by name
or ID. Superusers cannot be managed. An empty list clears inherited collections. Zero removes that platform's limit.
Go defaults apply first, then the process configuration, instance settings and finally the app's saved limits.
In Settings, open Sessions to edit the three limits. On Superdash it is under Access.
Saving in Settings replaces all three limits. Supply a non-negative integer for each platform, including zero
for any platform you want to leave unlimited. Omitted YAML limits inherit their configured defaults.
A lower limit takes effect on the next successful login on that platform, oldest login first.

## Use

Sign in with password, OTP or OAuth2. Optionally send one `X-Session-Platform` header containing `web` (default),
`desktop` or `mobile` on the request completing login. The platform is a client hint. It cannot identify a physical
device. A new login beyond the limit signs out the oldest session on that platform. Refresh keeps the same slot.

With the returned JWT in `Authorization`, call [sessions/v1](../contracts/sessions/v1/README.md).

- `GET /api/_c/sessions/v1/list` returns active sessions. The calling session has `current: true`.
- `POST /api/_c/sessions/v1/revoke` with `{"id":"<id from list>"}` ends a selected login.
- `POST /api/_c/sessions/v1/logout` with `{}` ends the calling login. Clear the client's local auth store too.

On a 401, prompt the user to sign in again. Password and other token-key changes end all that account's sessions.
Expired records stop authorizing requests immediately. An hourly job removes them in batches.

## Integrations

**Scopes.** Each managed collection gets switchable default grants for `sessions:read` and `sessions:revoke`.
Without Scopes, login limits still work but ordinary accounts have no self-service grants. An API token cannot
stand in for an interactive login. The generated CLI and MCP operations enforce the same rule.

**PocketBase.** Normal SDK login and refresh work without a second credential. A managed login response is buffered
until MFA, downstream hooks and the database transaction succeed. Keep the JSON body within 4 MiB, including OAuth
metadata. Finish login outside an existing transaction. Impersonation and tokens minted directly in Go do not create
sessions. Session checks cover authenticated HTTP requests and bound realtime subscriptions. Custom token consumers,
Pages restoring cookies, signed file URLs and work already in progress have their own lifetimes.

**Multisite.** Add the extension to every app build. Pocker applies per-instance `extensions.sessions` overrides.
A standalone process or container needs its own app configuration. Each app uses its own database, settings and
broker. A committed sign-out disconnects the affected local clients. There is no cross-replica broadcast or presence
tracking. With multiple replicas, a remote connection may stay open until its next validation.

## Example

```go
// Command example runs Sessions with a one-login limit on each platform.
// Run go run ./example serve and sign in as user@example.com with password "password".
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/scopes"
	"pocketone.dev/ext/sessions"
	"pocketone.dev/ext/settings"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local example only
	logins := sessions.New(sessions.Config{
		Collections: []string{"users"},
		Limits:      sessions.Limits{Web: 1, Desktop: 1, Mobile: 1},
	})
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), scopes.New(), settings.New(), logins}, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## SDK tests

Run these commands from `ext/sessions` with Node.js 22.16.0 and npm available.

```sh
npm install --no-save --no-package-lock pocketbase@0.29.0
go test -race -count=1 -v -run '^Test(JavaScriptSDK|NativeSDKControl)$' .
```

Both tests must pass before release. A normal Go run skips them when Node.js or the SDK is missing.
The managed test waits for an actual record update over SSE after refresh. The control runs without Sessions.

## License

MIT
