---
title: "PocketOne alpha.16: mail templates"
description: PocketOne v0.0.1-alpha.16 adds mail templates for emails your code sends, adds `pocketone check` for moving an app over, fixes MCP tool calls that could exceed the auth token's scopes, and moves to PocketBase v0.43.3.
date: 2026-12-20
author: Ben Allfree
tags: release
---

This one is mostly about email, plus a check for moving apps over and a security fix.

**Mail templates.** Bulk Mail does one-off emails now, like a welcome email when somebody verifies their account. You write the template under Mail → Templates, with `{{record.name}}` and friends for the details, and send it from a hook:

```js
onRecordAfterUpdateSuccess((e) => {
  if (e.record.getBool("verified")) {
    $bulkmail.send("welcome", { to: e.record, key: e.record.id })
  }
  e.next()
}, "users")
```

The `key` makes it once-only, so sending it again for the same user does nothing. Each template has a preview, a test send, a pause switch and a list of everything it sent, and you can change the wording without touching code. Campaigns also got topics, so people can unsubscribe from one kind of email and keep the rest, and they can repeat on a schedule. A repeating campaign stays one campaign now, with a run for each send, and the campaign page is split into tabs. The [Bulk mail docs](/docs/bulk-mail#send-one-when-something-happens) walk through it.

**`//op:` operations.** This part is for extension authors. Mark a contract method with `//op:` and it becomes an operation: an HTTP endpoint, an MCP tool, a CLI command and a hook, all from that one line. Methods without it stay plain Go, so one contract can have both. GET and DELETE operations can take path parameters now (`//op: GET /{id}`). `//contract:kind` and `//contract:scope` are gone. [Adding a contract](/docs/contracts/adding) has the details.

**Crawler files.** Every app now generates its own `robots.txt`, `sitemap.xml` and `llms.txt` from your pages and settings, and your own file still wins if you have one. robots.txt keeps the dashboard closed and sends a `Content-Signal` line that says no to AI training by default. Amazon SES bounces and complaints come in through SNS now, with a checklist in Settings → Mail settings to set it up and a button that sends a test bounce.

**`pocketone check`.** If you're moving an app from PocketBase or PocketPages, run `pocketone check` in its folder first. It lists what needs to change: PocketBase 0.22-style hooks, PocketPages 0.x, calls a shared host won't allow, JSON values over 1 MB. Each item has the fix and a link to its section of the [move checks guide](/docs/move-checks). Add `--json` if you want to hand the list to a tool or an LLM. [Moving from PocketPages 0.x](/docs/pages/moving-from-0x) now covers every version, 0.0 through 0.22.

**Fixes.** MCP tool calls could exceed the auth token's scopes. Every call is checked against the token's scopes now.

A panic in an extension's background work used to stop the whole process, and on a multisite host that meant every instance. Now it's logged and the app keeps going. Bulk Mail campaigns with an SQL audience fill in every column in real sends, not just in the preview. On Docker hosts, powering off an instance stops its container right away instead of waiting for its connections to close. A migration with a lot of data inline no longer runs the app out of memory at start. Concurrent requests that call `$app.runInTransaction` no longer lock the app up. PocketPages 0.x sites that call their own API at `localhost:8090` work again after a move from a container. A crash in the middle of a point-in-time restore no longer loses the database from before it. With point-in-time restore on, a transaction that reads and then writes no longer fails with `database is locked` when Litestream writes to the database at the same time.

**PocketBase v0.43.3.** This brings a security fix for file handling on new records, and the database optimize job runs twice a day now. PocketBase also fixed superuser realtime filters on hidden fields the same way I had, so I dropped my copy.

### Install

```bash
brew install pocketonehq/tap/pocketone
```

or `curl -fsSL https://pocketone.dev/install.sh | sh` on macOS and Linux, or Scoop on Windows ([Installation](/docs/installation)).

### Upgrade

Run `pocketone upgrade`. Then:

- **Billing** sells SKUs instead of products. Follow Billing's upgrade steps.
- **API tokens** holding `chat`, `search`, `cache`, `suppression` or `fleet` need to be re-created with `llm_chat`, `llm_search`, `cache_clear`, `mail_suppression` or `instance_watch`.
- **Accounts that aren't superusers** get what Settings → Access grants them. Billing's admin operations need `billing:admin` and refunds need `billing:refunds`, so give those to a role with a row.
- **Bulk Mail** campaigns send only once a postal address is set and bounce reporting is verified (Mail → Settings shows what's missing). A saved Links URL is dropped: set it again as API URL. A migration turns each repeat series into one campaign with runs. Code that read `repeat_next` reads `_bulkmail_runs` instead. A campaign or mail template that isn't transactional needs a topic to send now: give each one a topic or mark it transactional.
- **MCP tools** `cache_clear_clear`, `api-tokens_verify_verify`, `llm_search_add_u_r_l` and `llm_search_detect_u_r_l` are now `cache_clear`, `api_tokens_verify`, `llm_search_add_url` and `llm_search_detect_url`.
- **Your own contracts:** replace `//contract:scope` and `//contract:kind` with `//op:` lines, then `go generate ./...`.

The [release notes](https://github.com/pocketonehq/pocketone/releases/tag/v0.0.1-alpha.16) have every step.
