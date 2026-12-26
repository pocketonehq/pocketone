---
title: Sign in with OAuth
description: Let pocketone login, AI agents and your own apps sign in to your app in the browser and get an API token for what you approve.
path: /docs/oauth
section: Users and sign-in
discussion: "pocketone.dev/docs/features/oauth"
---

# Sign in with OAuth

Some clients sign in for you instead of asking for a pasted [API token](/docs/tokens): `pocketone login`,
[AI agents](../../mcp/docs/index.md) over MCP, or an app of your own. Your app runs an OAuth server for them, with its
own sign-in and consent pages. Each sign-in ends with an API token for exactly what you approved.

This is on for every PocketOne app. You don't need to set anything up.

## Sign in and allow a client

When a client sends you to your app's sign-in page:

1. Sign in with whatever the collection allows: a password, an emailed code, or (for app users) Google and
   other providers, plus a second step if the account has MFA. Click **Sign in as a superuser** to sign in as one.
2. The consent page names the client and the account it will act as. Choose **Full access**, or **Only these** and
   tick the scopes it may use.
3. Click **Allow**.

On a machine with no browser (over SSH, say), the client shows a code instead. Open
`https://<your app>/api/_c/oauth/v1/device/verify`, enter it under **Connect a device**, sign in and allow. Codes last
10 minutes.

## See and disconnect clients

Each sign-in becomes an API token named `<client> (OAuth)`, bound to exactly what you approved. It shows up under
**Settings → Access → API tokens** with an `oauth: <client id>` label. Choose **Revoke** in its … menu to disconnect the client; it can't
renew its access after that. `pocketone logout` revokes a browser login from your terminal.

Tokens from a sign-in last 30 days, and the client renews them. AI agents' tokens never expire.

## Register your own app

The `pocketone` CLI and MCP clients don't need registering. To let an app of your own sign people in, register it
once:

```bash
pocketone oauth clients add --name "My app" --redirect https://myapp.example.com/callback
```

It prints the client id, and a secret once. Add `--public` for a desktop or mobile app with no secret.

## Change it or turn it off

To restyle the sign-in pages, copy them into your app with `pocketone template eject oauth`.

To turn the OAuth server off on an app, in `pocketone.yaml`:

```yaml
oauth-server:
  enabled: false
```

API tokens keep working: create them in the dashboard or with `pocketone token create`, and paste them where a client
asks. AI agents then connect with a pasted token. Turn it off if your app runs its own OAuth server. Every key is in the [pocketone.yaml reference](/docs/config-reference).

## How it works

- [OAuth Server](/docs/extensions/oauth-server) runs the sign-in and consent pages and issues an API token for what
  you approved. It answers the [oauth/v1](/docs/contracts/oauth/v1) contract.
- [API Tokens](/docs/extensions/api-tokens) stores those tokens and checks them on every request. The OAuth server
  needs it: with API tokens off, it's off too.
- [Templates](/docs/extensions/templates) lets you restyle the sign-in pages.
