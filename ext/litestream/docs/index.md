---
title: Point-in-time restore
description: Put your app's data back as it was at any moment in the last few days, from the dashboard, your terminal or an agent.
path: /docs/restore
section: Deploy and run
nav: "Backups and restore"
discussion: "pocketone.dev/docs/features/restore"
---

# Point-in-time restore

Deleted the wrong records, ran a bad migration, or let a script loose on production? Pick a moment from before it
happened, and your app's database goes back to how it was then.

This is on for every PocketOne app. You don't need to set anything up.

## How far back you can go

PocketOne records every change to your database as it happens and keeps **the last 72 hours**. You can restore to any
second inside that window.

For an older moment, restore one of your PocketBase backups on **Backups** instead. Turn on automatic backups
there if you want to go back further than the history does.

## Restore from the dashboard

1. Sign in to the dashboard as a superuser and open **Backups > Point-in-time restore**.
2. The top of the page says how far back you can go.
3. Under **Restore to**, pick the date and time to go back to, in UTC, then click **Restore**.
4. The next page says what will be replaced. Click **Restore** there to go ahead.

The app keeps serving while it rebuilds the old data, then restarts with it. That takes a few seconds for most apps.

## Go back to before a restore

Changes keep being recorded after a restore, so if you picked the wrong time, restore again. The page shows when the
last restore ran. Click **Use the time just before it** to fill in that time, then click **Restore**. Anything changed
since the first restore is replaced too.

## What's covered

- **Restored:** your database: records, collections, rules, settings and superusers.
- **Not restored:** uploaded files, `pb_hooks`, `pb_public` and the logs. Keep those in your PocketBase backups, or in
  your own source control.

Restoring a PocketBase backup replaces uploaded files too. The history survives it, so you can put the database back to
just before you restored the backup, but not the uploads it replaced.

Only superusers can see or run a restore.

## From your terminal

Sign in to your app once ([Remote CLI](../../remotes/docs/index.md)), then:

```bash
pocketone remote litestream status             # how far back you can go
pocketone remote litestream restore --at -2h   # back to two hours ago
```

`--at` takes a duration from now (`-2h`, `-30m`), a local time (`2026-11-10 15:00`) or an RFC 3339 time
(`2026-11-10T15:00:00Z`).

On the machine that runs the app, you can also work from its files directly. Pull a copy of the old database to look
through without touching the live one, or restore in place while the server is stopped (it's swapped in at the next
start):

```bash
pocketone litestream restore --at 2026-11-10T15:00:00Z --to /tmp/then.db   # a copy, safe any time
pocketone litestream restore --at 2026-11-10T15:00:00Z                     # in place, server stopped
```

## From an agent

An agent connected to your app over [MCP](/docs/reference/mcp) has two tools: `litestream_status` to see how far back
it can go, and `litestream_restore` to restore. It needs a token with the `litestream` scope, and only a superuser can grant
one.

## Keep history somewhere safer

By default, history is kept on the same disk as your database. That protects you from mistakes, but not from losing the
disk. To keep it in your own S3-compatible bucket, open **Backups > Point-in-time restore**, then **The history is kept
on the server's disk** below the form. Turn on **Keep the history in my own S3 bucket**, fill in the bucket details,
click **Test**, then **Save**.

## Change how far back it goes, or turn it off

In `pocketone.yaml`:

```yaml
litestream:
  retention: 168h   # keep a week instead of 72 hours
  # enabled: false  # stop recording
```

A longer window uses more storage. Every key is in the [pocketone.yaml reference](/docs/config-reference).

## How it works

- [Litestream](/docs/extensions/litestream) records the history and restores from it.
- The dashboard, the command and the MCP tools all call its contract, [litestream/v1](/docs/contracts/litestream/v1).
