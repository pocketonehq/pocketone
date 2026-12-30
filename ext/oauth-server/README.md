---
owners: ["@benallfree"]
version: 0.3.0
title: "OAuth Server"
group: binary
summary: "An OAuth 2.1 authorization server, so the CLI and MCP clients can sign in and get API tokens."
---

# OAuth Server

> Walkthrough for app owners: [Sign in with OAuth](docs/index.md). This page is the technical reference.

An OAuth 2.1 authorization server for your app: the [oauth/v1](../contracts/oauth/v1/oauth.go) contract.
`pocketone login` signs in to it in the browser (or with a code on another device), and MCP clients register
themselves and connect. Superusers and app users sign in on your app's own pages, through PocketBase's own auth
endpoints. The access tokens it issues are [API tokens](../api-tokens/README.md), issued through
[api-tokens.issue/v1](../contracts/api-tokens/issue/v1/issue.go), so it needs API tokens on.

## Install

It's in every app's [standard set](../standard/README.md) and on by default. Its endpoints are under
`/api/_c/oauth/v1/` (see [Endpoints](#endpoints)); its metadata is at `/.well-known/oauth-authorization-server`.

It requires api-tokens/v1 and api-tokens.issue/v1: with [API Tokens](../api-tokens/README.md) off, it's off too.

To turn it off on a single app, in `pocketone.yaml`:

```yaml
oauth-server:
  enabled: false
```

For a Pocker instance, set `extensions: {oauth-server: {enabled: false}}`. API tokens keep working (created in the
dashboard, the CLI or the token API), and [MCP](../mcp/README.md) then accepts pasted tokens only.

In your own Go build, configure it on the set:

```go
set := standard.New()
set.OAuthServer = oauthserver.New(oauthserver.Config{
	Branding: oauthserver.Branding{Accent: "#4f46e5"},
})
```

Without the standard set, register it after API tokens, with the [Key-Value Store](../kv/README.md), which keeps its key:

```go
extkit.Setup(app, []extkit.Extension{
	kv.New(), apitokens.New(apitokens.Config{}), oauthserver.New(oauthserver.Config{}),
}, nil, nil)
clicmdv1.Mount(app, app.RootCmd) // the oauth and token commands
```

The module is `pocketone.dev/ext/oauth-server`.

## Configure

Besides `enabled`, its `pocketone.yaml` section (or a Pocker instance's `extensions.oauth-server`) takes
`collections: [...]`, the auth collections whose records may sign in. In `pocketone`:
- superusers and every auth collection may sign in;
- access tokens last 30 days, refresh tokens 180 days (renewed on each refresh);
- tokens for [MCP](../mcp/README.md) never expire, since MCP turns that on for `/mcp`;
- client self-registration (`POST /api/_c/oauth/v1/register`) is on, since MCP turns it on;
- Claude and Claude Code connect without registering (their client metadata documents from `claude.ai` and
  `claude.com` are trusted).

A Go build can change these (see [Go config](#go-config)).

### Sign-in methods

The pages offer exactly the methods each auth collection has on, so you set them where you always do: the
collection's options in the dashboard (**Collections →** the collection **→ Options**).
- **Password**, **One-time password** (an emailed code) and **OAuth2** providers each get their own form or button.
- **Multi-factor authentication** adds a second step.
- The collection's auth rule (for example `verified = true`) applies.

OAuth2 providers (Google, GitHub, …) are offered to app users only; PocketBase doesn't allow them for superusers.
**Register `<your app's URL>/api/_c/oauth/v1/provider/callback` as a redirect URI with each provider.**

The pages show **Settings → App → General → Name**.

### Behind a proxy

The server names itself (the issuer) after the scheme and host the browser used, with `https` when the request is TLS
or `X-Forwarded-Proto` says so. If a proxy rewrites the host, set `Config.Issuer` in a Go build so the issuer and the
provider callback URL stay stable.

### Scopes

A client may ask for any of the app's [scopes](../scopes/README.md), including your own from
`$scopes.declare`. `offline_access` is accepted (refresh tokens are always issued).

The consent page lets the user decide: **Full access** (no scopes: the account's full rights) or **Only these**, with a
box for each scope. The scopes the client asked for start ticked; the others the account may hold are there to tick,
except ones that only reach contract APIs under `/api/_c/` (like `deploy`), which appear only when asked for. With no scopes
asked, **Full access** starts selected. Scopes the account doesn't hold aren't shown. When a client asks for nothing but
those, neither choice starts selected, and with no other scopes to choose from, the page asks for another account. The token gets exactly what was ticked, and the token response's `scope` says
which.

### Your own sign-in pages

The built-in pages (sign-in, second step, one-time code, consent, device code, done, error) follow the system's light
or dark mode and work on phones. They're the `oauth` set of [Templates](../templates/README.md); to change them, eject
it:

```bash
pocketone template eject oauth      # asks before overwriting files you changed; --force doesn't ask
```

It copies the built-in Go templates to `pb_templates/oauth/`: `signin.tpl`, `mfa.tpl`, `otp.tpl`, `consent.tpl`,
`device.tpl`, `done.tpl`, `error.tpl`, and the shared `head.tpl` (with the CSS), `foot.tpl` and `hidden.tpl`. From then
on the server renders your copy of each file, read on every request; delete a file to go back to the built-in one. To
restyle every page, edit only `head.tpl`. See [Custom page templates](#custom-page-templates) for the data they get.

## Use

### Signing in

Whenever a client sends someone to your app (`pocketone login`, an MCP client, an app of yours), they see:

1. **Sign in to <app name>**: the form for app users (`users` first; with several user collections, a tab for
   each). At the bottom, **Sign in as a superuser** switches to the superuser form, which looks clearly different:
   a **Superuser** badge, **Superuser sign-in**, its own colors and a warning. **Sign in as a user instead** goes back.
2. **One more step** when the account has MFA, offering its other methods. After a password, when an emailed code is
   the only method left, it's sent right away.
3. **Check your email** for an emailed code.
4. The consent page: the client's name, the account, whether the client will act as a user (and which collection) or
   as a superuser, and the access: **Full access** or **Only these** scopes (see [Scopes](#scopes)). Click **Allow** or
   **Deny**, or **Not <email>? Use another account**.

With no user collection allowed, the superuser form is the only one. A browser stays signed in to these pages for 15
minutes. Failed attempts are limited to 10 per IP in 5 minutes.

On another device (over SSH, say), the client shows a code like `WDJB-MJHT`. Open
`https://<your app>/api/_c/oauth/v1/device/verify`, enter it under **Connect a device**, sign in and allow. Codes last 10 minutes.

### Log in from the command line

```bash
pocketone login prod
```

With OAuth Server on the remote, [Remotes](../remotes/README.md) opens your browser on the pages above, or shows a
device code when there's no browser (`--device` asks for one). The CLI's commands (deploy, remote control) need a
superuser, so it asks for one (`account=_superusers`, below): you land on the superuser form, even if this browser
is signed in there as an app user. The client is the built-in `pocketone-cli`, named
**pocketone CLI** on the consent page (the name follows the command, so another build shows its own).

### See and revoke what's connected

Every sign-in creates an API token named "<client> (OAuth)". They're listed under **Settings → Access → API tokens** with an
`oauth: <client id>` label; click **Revoke** to disconnect a client. Revoking the access token also ends its refresh
token. A client can revoke its own tokens at `POST /api/_c/oauth/v1/revoke`, which `pocketone logout` does.

### Register clients

The CLI and clients with a trusted client metadata document need no registration, and other MCP clients register
themselves. For your own app:

```bash
pocketone oauth clients add --name "My app" --redirect https://myapp.example.com/callback
pocketone oauth clients add --name "Desktop" --redirect http://127.0.0.1/callback --public
pocketone oauth clients list
pocketone oauth clients rm <client_id>
```

`add` prints the client id, and the secret once for a confidential client. `--public` makes a client with no secret
(PKCE only), for desktop and mobile apps. `--redirect` can be repeated.

Redirect URIs must be `https`, `http` on a loopback address, or an app's custom scheme. Loopback URIs match any port
(RFC 8252); others must match exactly.

### When a request fails

If a request has a problem (an unknown scope, no PKCE) or the person clicks **Deny**, what happens depends on who set up
the client:

- A client added with `oauth clients add`, the CLI, or one with a trusted metadata document gets the browser back at its
  redirect URI with `error`, `error_description` and `state` (RFC 6749).
- A client that registered itself chose its own redirect URI, so the browser stays on your app: a page says what went
  wrong and has a **Go to** link that names the address and carries the same parameters to the client (RFC 9700,
  section 4.11.2).
  Only **Allow** sends the browser to such a client.

An unknown client, or a redirect URI the client didn't register, always gets an error page with no link.

### In the logs

- `oauth-server: this collection may sign in but can't own API tokens; add it to apitokens.Config.Collections`, once per
  collection, when API tokens is narrowed in a Go build. The page then says signing in with that account type "isn't set
  up on this server yet".
- `oauth-server: auth methods` (error) when a collection's sign-in methods can't be read.
- `oauth-server: cleanup` (warning) when the removal of expired codes (every 10 minutes) fails.

## Integrations

### Works with

| Extension | How they fit |
|---|---|
| [API Tokens](../api-tokens/README.md) | Required. Access tokens are API tokens owned by whoever signed in, with the client's id, the granted scopes and the audience, issued through api-tokens.issue/v1. Revoking one there takes its refresh token with it. Every registered scope can be requested. |
| [Scopes](../scopes/README.md) | Has the scopes. People can limit a client to some of the ones they hold, such as those their [roles](../roles/README.md) give them. |
| [Remotes](../remotes/README.md) | remote/v1's whoami lists `oauth/v1` (and the `oauth` feature, its metadata); `pocketone login` then signs in in the browser (loopback redirect with PKCE) or with a device code, and renews through the refresh token. |
| [MCP](../mcp/README.md) | MCP points clients here from its protected resource metadata, turns on self-registration, and makes tokens bound to `/mcp` never expire. Tool calls run as whoever signed in. |
| [Deploy](../deploy/README.md) | `pocketone login` gives the deploy commands a token for the account that signed in. |
| [Templates](../templates/README.md) | The pages are its `oauth` set: `pocketone template eject oauth` copies them to `pb_templates/oauth/` to edit. Without Templates, the built-in pages. |

On a [multisite](../multisite/README.md) host every instance that runs PocketOne has it, through the standard set.

### Account type

An `account` parameter on `/api/_c/oauth/v1/authorize` or `/api/_c/oauth/v1/device` names the auth collection the
client needs a token from (`_superusers`, or a user collection). The sign-in page then shows only that form, with no
links to the others. A browser signed in as another account type isn't taken to consent: it gets that form, with a
line saying who's signed in and what the client needs. No other account type is issued a token. An account type that
can't sign in here is an `invalid_request` error (see [When a request fails](#when-a-request-fails); for a device
request, a 400). Without `account`, the user chooses, as before.

### Audience (RFC 8707)

A `resource` parameter on `/api/_c/oauth/v1/authorize`, `/api/_c/oauth/v1/device` or `/api/_c/oauth/v1/token` (a URL on this server) binds the
access token to it: the token then only works under that URL's path. So a token issued for `/mcp` can't deploy, and a
deploy token can't drive MCP. Refreshed tokens keep it.

### Building on the OAuth server

- **Go API.** `oauthserver.For(app)` returns the server (other extensions use oauth/v1). `Issuer(e)` is its public base URL;
  `EnableDynamicRegistration()` turns on `POST /api/_c/oauth/v1/register`; `SetAccessTTL("/mcp", 0)` sets the lifetime of
  tokens bound to a resource (0: never expire). `FindClient`, `ListClients`, `AddClient` and `RemoveClient` manage
  clients.
- **Scopes.** Declare a scope (Go or `$scopes.declare`) and clients can ask for it; nothing else
  is needed.
- **Render the pages yourself.** `Config.Render(e, page, data)` renders any page (return `handled=false` to fall
  back), with `PageData`. It wins over ejected templates.

## Example

One app with API tokens and a branded OAuth server, without the standard set ([example/main.go](example/main.go)):

```go
// Command example runs one PocketOne app with API tokens and the OAuth server: its sign-in and consent pages, its
// metadata at /.well-known/oauth-authorization-server, and the `oauth clients` command. Sign in to it from another
// terminal with `pocketone login http://127.0.0.1:8090`.
//
//	go run ./example serve
//	go run ./example oauth clients add --name "My app" --redirect http://127.0.0.1:3000/callback
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password, app user user@example.com / password.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/api-tokens"
	clicmdv1 "pocketone.dev/ext/contracts/cli/commands/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/oauth-server"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"

	// the access tokens the server issues are API tokens, and its key is in the Key-Value Store
	exts := []extkit.Extension{kv.New(), apitokens.New(apitokens.Config{}), oauthserver.New(oauthserver.Config{
		Branding: oauthserver.Branding{Accent: "#4f46e5", Footer: "Example OAuth server"},
	})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		log.Fatal(err)
	}
	clicmdv1.Mount(app, app.RootCmd) // the oauth and token commands; the standard set does this for pocketone

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## Endpoints

| Path | What |
|---|---|
| `GET /.well-known/oauth-authorization-server` | Metadata (RFC 8414). The issuer is `Config.Issuer`, else the request's own scheme and host. |
| `GET/POST /api/_c/oauth/v1/authorize` | Sign-in and consent pages. Authorization code with PKCE (S256 only; required). Optional `account` (see [Account type](#account-type)) and `resource`. |
| `POST /api/_c/oauth/v1/token` | `authorization_code`, `refresh_token` and `urn:ietf:params:oauth:grant-type:device_code`. Refresh rotates without logouts: the old access token lives out its time, and the old refresh token works again for 2 minutes, so two processes refreshing at once both succeed. |
| `POST /api/_c/oauth/v1/device`, `GET/POST /api/_c/oauth/v1/device/verify` | Device flow (RFC 8628): codes like `WDJB-MJHT`, valid 10 minutes. |
| `POST /api/_c/oauth/v1/revoke` | Revocation (RFC 7009): an access token or a refresh token (revokes both). |
| `GET/POST /api/_c/oauth/v1/provider/callback` | Where OAuth2 providers send the browser back after sign-in. |
| `POST /api/_c/oauth/v1/register` | Dynamic client registration (RFC 7591), when `DynamicRegistration` is on or an extension called `EnableDynamicRegistration()` (MCP does). Public clients by default. |

### Limits

The device and register endpoints answer callers who haven't signed in, so what they save is limited:

| | Per client IP, in 10 minutes | In total | Longest values |
|---|---|---|---|
| `device` | 30 codes | 1,000 unexpired codes | `scope` 3,000 characters |
| `register` | 60 clients | 1,000 clients nobody has approved yet; another one removes the oldest | 4,096 characters of redirect URIs per client |

A request over the per-IP limit gets a 429, and a device request over the total a 503, both with `Retry-After` and the
error `temporarily_unavailable`. A client someone has approved is kept, and so is one added with `oauth clients add`.
A `resource` may be 500 characters long on every endpoint.

The client IP is PocketBase's: behind a proxy, list the header it sends as a trusted proxy header in the app's
settings (**Settings → App → Requests**), or everyone behind it shares one limit. The addresses of one IPv6 /64 count as one client.

Protected resource metadata (RFC 9728) belongs to the resource: MCP serves `/.well-known/oauth-protected-resource`.

## Clients

- **`pocketone-cli`** is built in: public, any `http://127.0.0.1:<port>/…` or `[::1]` redirect, device codes. It's
  what `pocketone login` uses.
- **Client ID metadata documents (CIMD):** an `https://` client id is fetched as a JSON document (`client_id` must
  equal the URL; its `client_name` and `redirect_uris` are used; public clients only; cached 10 minutes). Only
  `Config.CIMDHosts` are trusted (default `claude.ai`, `claude.com`); the metadata says
  `client_id_metadata_document_supported`.
- Registered clients live in `_oauth_server_clients`; codes, device codes and refresh tokens in `_oauth_server_codes`.

## How sign-in works

The pages never check passwords or codes themselves. Each step calls PocketBase's own auth endpoint in-process,
through the app's router, so the collection's auth rule, MFA, rate limits, superuser IP limits and every
`onRecordAuth*Request` hook apply as for the REST API, and the record the endpoint returns is the one signed in:

- password: `POST /api/collections/{c}/auth-with-password`;
- emailed code: `POST …/request-otp`, then `POST …/auth-with-otp`;
- OAuth2: the browser goes to the provider with the state and PKCE from `GET …/auth-methods`, comes back to
  `/api/_c/oauth/v1/provider/callback`, and `POST …/auth-with-oauth2` completes it (account linking and sign-up are
  PocketBase's);
- MFA: when an auth call answers 401 with an `mfaId`, the second page passes it along.

Only collections with a sign-in method on are offered. Access tokens are owned by the signed-in record, so every
collection that may sign in must also be allowed by API tokens (its default is every auth collection). The session is a
15-minute HttpOnly cookie on `/api/_c/oauth/v1`; forms carry a CSRF token; a provider round trip keeps its state in a signed
10-minute cookie.

## Go config

```go
oauthserver.New(oauthserver.Config{
    Collections:         nil,                  // who may sign in; default: _superusers + every auth collection
    AccessTTL:           30 * 24 * time.Hour,  // default; per resource with srv.SetAccessTTL("/mcp", 0)
    RefreshTTL:          180 * 24 * time.Hour, // default, renewed on each refresh
    DynamicRegistration: false,                // POST /api/_c/oauth/v1/register (MCP turns it on)
    CIMDHosts:           nil,                  // default claude.ai, claude.com; an empty non-nil slice turns CIMD off
    Issuer:              "",                   // public base URL; default: the request's scheme and host
    Branding:            oauthserver.Branding{LogoURL: "/logo.svg", Accent: "#4f46e5", Footer: "Acme Inc."},
})
```

`Branding` also takes a `Name` (default: Settings → App → General → Name). `Accent` is the button color (default
`#16161a`).

## Custom page templates

The templates are Go `html/template` files, and their dot is `PageData` (`{{.AppName}}`, `{{.Action}}`, `{{.Hidden}}`,
`{{.CSRF}}`, `{{.ClientName}}`, `{{.Scopes}}`, `{{.ScopeChoices}}`, `{{.Superuser}}`, `{{.Providers}}`, `{{.Error}}`, …;
see `PageData` in [pages.go](pages.go)). Each page includes the others by name (`{{template "head" .}}`).
- Every POST form must include `{{template "hidden" .}}` and a `step` button.
- Steps: `password`, `request_otp`, `otp`, `oauth2:<provider>`, `use:<collection>` (switch forms; `use:` is the
  default user form), `allow`, `deny`, `switch`.
- The done and error pages may have a `{{.ReturnURL}}`, the link back to a client that registered itself; show
  `{{.ClientHost}}` with it.
- Sign-in forms post `collection`; the MFA and code pages also post `mfa_id` / `otp_id`.
- Consent posts `access` = `full`, or `limited` with a `grant` field per ticked scope (from `data.scopeChoices`:
  `name`, `description`, `checked`). A consent form without `access` grants what the client asked for.

## License

MIT
