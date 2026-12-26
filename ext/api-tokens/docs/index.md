---
title: API tokens
description: Give a script, a CI job or a service its own long-lived token, limited to what it needs, and revoke it whenever you like.
path: /docs/tokens
section: Users and sign-in
discussion: "pocketone.dev/docs/features/tokens"
---

# API tokens

A script, a CI job or another service can't type a password. Give it an API token instead: a long secret that starts
with `pbt_`, acts as the account that owns it, and can be limited to a few scopes and given an expiry. Revoke it, and
it stops working at once.

This is on for every PocketOne app. You don't need to set anything up. Ordinary PocketBase sign-ins keep working as
before.

## Create a token in the dashboard

1. Sign in to the dashboard as a superuser and open **Settings > Access > API tokens**.
2. Click **New token** and fill in a **Name**, so you can recognize the token later.
3. Optionally set **Expires in days**. Leave it empty and the token never expires.
4. The token is yours by default. To make one for another account, open **Make it for another account** and fill in
   **Account** (an email or id) and **In the collection**.
5. Under **What can it do?**, keep **Only what I choose** and choose the access it needs. Each row names something in the
   app and says what each choice allows. Most offer **Read only** or **Full access**. For a token without limits, choose
   **Everything its owner can do**.
6. Click **Create token**, then copy it. It's shown only once and never stored.

Send it with each request:

```bash
curl -H "Authorization: Bearer pbt_…" https://myapp.example.com/api/collections/notes/records
```

## See and revoke tokens

The same page lists every token: its name, its first characters, owner, what it can do, expiry and when it was last
used. Click a token's name for all its scopes and the IP address that used it last. To delete one, choose **Revoke** in
its **…** menu and confirm. Anything using it stops working at once.

## Let apps and tools sign in

Some clients sign in for you instead of asking for a pasted token: `pocketone login`, AI agents over MCP, or an app of
your own. Each sign-in becomes an API token here, named `<client> (OAuth)`. See
[Sign in with OAuth](/docs/oauth).

## From your terminal

On the machine that runs the app, the `token` command works on the app's data folder, even before the first serve:

```bash
pocketone token create --superuser admin@example.com --name ci --scope deploy --ttl 720h   # prints the secret
pocketone token create --collection users --record user@example.com --name script
pocketone token list
pocketone token revoke <id>
pocketone token revoke --all --superuser admin@example.com
```

`--scope` can be repeated. Without `--ttl` the token never expires.

For CI that runs `pocketone` against your app, put the token in `P1_TOKEN` instead of signing in
([Remote CLI](../../remotes/docs/index.md)).

## From pb_hooks

Add your own scopes, and they show up in the dashboard and on the consent page:

```js
// pb_hooks/scopes.pb.js
$apiTokens.registerScope({ name: 'notes:read', title: 'Notes', description: 'Read notes',
  paths: ['/api/collections/notes/records'], methods: ['GET'] })

routerAdd('GET', '/api/notes/summary', (e) => { /* ... */ },
  $apis.requireAuth(), $apiTokens.requireScope('notes:read'))
```

A collection rule can check a scope too: `@request.headers.x_token_scope_notes_read = "1"`.

A scope can also limit a token to some records. Register it with `values: { description: 'a note id' }`, and a token can
hold `notes=abc123` instead of all of `notes`. Your route checks the record with
`$apiTokens.hasScope(e, 'notes', id)`. In the dashboard, a scope that takes values has a box for them once you choose it; leave it
empty for every value.

## What a token can do

- **No scopes:** everything its owner can do.
- **With scopes:** only the requests its scopes cover. Anything else gets `403`.
- **Which scopes:** the ones features add (`deploy`, and one for each admin feature, often with a `:read`
  version, such as `litestream` and `litestream:read`), plus your own. Some, like `deploy`, only superusers can hold. The
  [CLI reference](/docs/reference/cli) and [MCP reference](/docs/reference/mcp) name the scope each operation needs.
- **Expiry:** never, unless you set one. Tokens from a [sign-in](/docs/oauth) last 30 days, and the client renews
  them; AI agents' tokens never expire. Expired tokens are deleted once a day.
- **Gone with the account:** deleting an account deletes its tokens.
- **No way around a revoke:** a token can't be traded for a PocketBase auth token, so revoking it really ends its
  access.

Only superusers see **Settings > Access > API tokens**. Other signed-in users manage their own tokens through the
[token API](/docs/contracts/api-tokens/v1). A token with scopes can only create tokens within those scopes.

## Change it or turn it off

API tokens are on for every app, and a token does nothing until someone creates one. To limit what a token can do,
give it scopes and an expiry, or revoke it. `api-tokens: {enabled: false}` in `pocketone.yaml` turns them off, and the
OAuth sign-in with them. Every key is in the [pocketone.yaml reference](/docs/config-reference).

## How it works

- [API Tokens](/docs/extensions/api-tokens) stores the tokens (only a hash of each secret), checks them on every request and
  adds the dashboard page.
- It answers the [api-tokens/v1](/docs/contracts/api-tokens/v1) contract.
- [OAuth Server](/docs/extensions/oauth-server) signs clients in and issues them tokens here
  ([Sign in with OAuth](/docs/oauth)).
