---
title: Coming from PocketBase
description: PocketOne is PocketBase with more built in. What stays the same, and how each added feature compares.
---

# Coming from PocketBase

PocketOne is PocketBase with more built in. Run `pocketone` the way you run `pocketbase`: the same commands and flags,
the same API, the same dashboard and the same `pb_data`, `pb_hooks` and `pb_migrations` folders.

## What stays the same

- **Your API and SDKs.** Collections, records, auth, files and realtime work as in PocketBase. The JS and Dart SDKs
  work unchanged.
- **Your hooks.** The JS API (`$app`, `routerAdd`, `onRecordCreate`, `cronAdd`, …) is PocketBase's, so your
  hook files run unchanged, with [a few exceptions](/docs/quickjs/goja). They run on [QuickJS](/docs/quickjs), which
  adds imports, TypeScript and async handlers.
- **PocketBase's own tests.** PocketBase's test suite runs unmodified against PocketOne's core on every change and
  every day. See the live results on [PocketBase compatibility](/docs/compatibility).

PocketOne is built on PocketBase v0.42. When pocketbase.io describes a newer release, some of it may not be in
PocketOne yet.

## What's added

Everything below is on by default. For each one, here's how you'd handle it in PocketBase and what PocketOne brings.

### Hooks

PocketBase runs `pb_hooks` on goja: CommonJS `require`, synchronous handlers, and a pool of runtimes that each load
your hook files. PocketOne runs the same JS API on QuickJS, with [a few differences](/docs/quickjs/goja), and adds `async`/`await`, ES
module `import` with `node_modules` packages, `.pb.ts` TypeScript, globals shared by every handler, and memory and time
limits. [QuickJS hooks](/docs/quickjs)

### Sites

PocketBase serves static files and single-page apps from `pb_public`, and hooks can render HTML with `$template`.
PocketOne adds server-rendered pages: a `.tsx`, `.jsx`, `.ejs` or `.md` file in `pb_pages` becomes a route, with
`await` everywhere and no build step. [Pages](/docs/pages/sites)

### Many apps on one server

A PocketBase app is one process, and you host several by running a process, container or VM for each. PocketOne can
run hundreds of apps as isolates inside one process; each starts on its first request in tens of milliseconds, uses
about 3 MB and is sandboxed from the others. [PocketBase isolates](/docs/isolates)

### Backups and restore

PocketBase makes backups on a schedule, to local disk or S3, and restores a whole backup. PocketOne also records every
change, so you can restore to any second in the last 72 hours, and undo the restore. [Point-in-time
restore](/docs/restore)

### Deploying

A PocketBase app is a folder you copy to the server; hooks reload when they change, and migrations run on the next
start. PocketOne adds `pocketone deploy`, which uploads only what changed, and `pocketone dev`, which keeps a local
folder and the running app in step both ways and streams the logs. [Deploy and live sync](/docs/deploy)

### Admin from anywhere

PocketBase's CLI runs on the machine that holds `pb_data`, and the dashboard and REST API work from anywhere. PocketOne
adds a remote CLI: sign in once, then run admin commands against any app from your terminal, a script or an agent.
[Remote CLI](/docs/remote)

### Tokens

A PocketBase auth token acts as its account, and changing the account's token key signs out all of its tokens at once.
PocketOne adds named, scoped API tokens that you revoke one by one, and makes your app an OAuth server that apps and
agents sign in through. [API tokens and OAuth](/docs/tokens)

### AI agents

PocketBase offers a REST API and realtime subscriptions, with official JavaScript and Dart SDKs. PocketOne also serves
MCP at `/mcp` on every app, with OAuth sign-in, so AI agents work with your app as you, using your own
tools from `pb_hooks` too. [MCP for AI agents](/docs/mcp)

### Mail

PocketBase sends account mail (verification, password reset, email change, one-time codes), and your hooks can send any
message through its mailer. PocketOne adds campaigns from the dashboard, with unsubscribes, suppression and pacing
handled. [Bulk mail](/docs/bulk-mail)

### Desktop apps

A PocketBase app is a server: you host it, and people reach it from a browser. PocketOne can also build the same app
folder into a native desktop app for macOS, Windows and Linux, with your hooks, migrations and public files inside one
executable and each user's data on their own machine. It's a preview. [Desktop apps](/docs/desktop)

### Configuration

In PocketBase, app settings live in the dashboard and `serve` takes its options as command-line flags. PocketOne adds
`pocketone.yaml`, one file next to your app for those options and every extension's, with a `.env` for secrets.
[pocketone.yaml](/docs/pocketone-yaml)

Smaller additions are listed under [Also built in](/docs/features#also-built-in).
