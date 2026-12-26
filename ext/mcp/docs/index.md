---
title: MCP for AI agents
description: Connect an MCP client to your app, sign in once, and let it work with your data and settings with exactly your rights.
path: /docs/mcp
section: AI
discussion: "pocketone.dev/docs/features/mcp"
---

# MCP for AI agents

Point any MCP client at your app and sign in. The agent can then read and change your data, check on
the app and run admin tasks, as you and with your rights, nothing more.

Every PocketOne app serves MCP at `/mcp`. It's on by default. You don't need to set anything up.

## Connect an MCP client

1. In your MCP client, add `https://<your app>/mcp` as a remote MCP server (Streamable HTTP). Some clients call it a
   custom connector.
2. A browser opens on your app's sign-in page. Sign in as an app user, or click **Sign in as a superuser**.
3. The consent page names the client and the account it will act as. Choose **Full access**, or **Only these** and tick
   what the agent may do.
4. Click **Allow**.

The agent stays connected until you disconnect it.

There's no setup on your side: clients that publish a client metadata document connect as they are, and others
register themselves with your app first.

## What the agent can do

Every tool call is one request to your app's own API, made as whoever signed in. Your API rules, hooks and rate limits
apply as they would to any request.

- **PocketBase's whole API**, as built-in tools with names that start with `pb_`: records (`pb_list_records`,
  `pb_create_record`, …), files and auth for everyone; collections, settings, logs, crons, SQL and backups for
  superusers. SQL (`pb_run_sql`) goes straight to
  the database, past API rules and hooks.
- **Admin tasks** each feature adds, such as `litestream_status` and `litestream_restore` to
  [undo a mistake](../../litestream/docs/index.md), or `remote_status` and `remote_logs` to check on the app. The
  [MCP reference](/docs/reference/mcp) lists them all.
- **Your app's own tools**, from `pb_hooks` (below).

A superuser gets what the API gives superusers. An app user gets what your collection rules give them. Each sees only
the tools for their kind of account: an app user doesn't see the superuser tools, and a superuser doesn't see tools
made for app users.

## Add your own tools

Write the endpoint as you would anyway, then declare its tool at the top level of a `pb_hooks` file:

```js
// pb_hooks/blog.pb.js
routerAdd('POST', '/api/blog/posts/{id}/publish', (e) => { /* … */ }, $apis.requireSuperuserAuth())

$mcp.addEndpoint({
  name: 'blog_publish_post',
  description: 'Publish a draft post and email subscribers.',
  method: 'POST',
  path: '/api/blog/posts/{id}/publish', // {id} comes from the tool's id argument
  inputSchema: { type: 'object', required: ['id'], properties: { id: { type: 'string' } } },
})
$mcp.instructions('blog_publish_post also emails subscribers.')
```

The tool runs the request as the caller, so the route's own auth check is what protects it. When your app has its own
tools, agents are told to prefer them over the built-in ones.

[Build your own tools](custom-tools.md) walks through a whole set in TypeScript: arguments, reshaping requests and
results, and a tool for each kind of account.

## What's covered

- **Limited to scopes:** with **Only these**, each call is checked like a request from an
  [API token](../../api-tokens/docs/index.md) with those scopes. Calls they don't cover get `403`, and tools they can't reach
  are hidden.
- **Only for MCP:** the agent's token works on `/mcp` and nowhere else.
- **Not tools:** sign-in endpoints that hand out a new token, and realtime subscriptions. A file download through
  `pb_download_file` is capped at 10 MB.
- **Browsers:** a web page on another site can't call `/mcp`. Clients that send no `Origin` header (hosted connectors
  and command-line clients) can.

Anyone who can sign in to your app can connect an agent, with their own rights. To give an agent less, choose
**Only these**, or sign it in as an account with fewer rights.

## Disconnect an agent

Each connection is an [API token](../../api-tokens/docs/index.md) named `<client> (OAuth)`. Open
**Settings > Access > API tokens**, find the one with the `oauth: <client id>` label, and choose **Revoke** in its **…**
menu.

## Paste a token instead

A client that can't sign in can send a PocketBase auth token, or an API token, as `Authorization: Bearer …`. An API
token with scopes works only if one of them covers `/mcp`, so to limit an agent, use the consent page instead.

## Change it or turn it off

MCP is on in every app, and an agent can do nothing until someone signs it in. Agents that browse your site find it
through your app's [`/llms.txt`](/docs/llms-txt), where MCP adds a section with its address and how to sign in. To turn
MCP off, in `pocketone.yaml`:

```yaml
mcp:
  enabled: false
```

The name agents see is your app's **Settings > App > General > Application name**. Every key is in the
[pocketone.yaml reference](/docs/config-reference).

`$mcp` isn't available in `pb_hooks` when the app runs PocketBase's own JS engine (`jsvm: goja`).

## How it works

- [MCP](/docs/extensions/mcp) serves `/mcp` and turns each tool call into a request to your app's API.
- The [OAuth server](/docs/extensions/oauth-server) runs the sign-in and consent
  pages, and issues the agent's token.
- Admin tools come from the [contracts](/docs/contracts) your app answers. Another MCP server can stand in through
  the [mcp/v1](/docs/contracts/mcp/v1) contract and serve the same tools.

MCP lets an agent work on a running app. To teach a coding agent to write your app's code, install the
[LLM skills for coding agents](/docs/agents). An agent that a superuser connects is told about them.
