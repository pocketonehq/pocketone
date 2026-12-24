---
title: "PocketOne alpha.17: faster hooks and MFA sign-in"
description: PocketOne v0.0.1-alpha.17 speeds up JavaScript hooks and WASM modules, signs in superusers with multi-factor authentication from the CLI, gives every extension its own settings page, and renames point-in-time restore to Litestream.
date: 2026-12-24
author: Ben Allfree
tags: release
---

Most of this release is speed. There are a few renames too, so read the upgrade steps before you update.

**Faster JavaScript.** `JSON.stringify` in a hook runs 15 to 19 times as fast as it did in alpha.16, and `JSON.parse` about 4 times. Hooks also stopped waiting on each other. When one is waiting for a query, an outgoing request or a file, other JavaScript in the app keeps running. I wrote up [how that works](/blog/faster-json-and-javascript-in-your-hooks), with charts.

**Faster WASM modules.** A module stays loaded after its first call now. For one written in Go, a later call starts in about 2.4 ms instead of 45 ms. [That one has a post too](/blog/faster-wasm-modules).

**MFA sign-in.** If your superuser has multi-factor authentication on, `pocketone login`, `link` and `clone` now ask for the one-time code PocketBase emails you. If your app can't send email, use a superuser token with `--token-stdin`. Pages got the same thing, so `ctx.session` can sign in accounts that need a second factor.

**Settings pages.** Every extension has its own page under Settings → Extensions, listed by name. LLM has a Usage tab that shows what you spent by model and by person. The API token form lists what a token can do in plain words, and you pick no access, read only or full access for each part.

**API URL.** If your site and your app live at different addresses, there's one API URL setting for the whole app now. Mail, Billing and Amazon SES each had their own before.

**Fixes.** An `onRecordEnrich` hook could lock up an app when a create hook called `e.next()` while realtime clients were connected. An app's JavaScript stayed broken after one call ran out of memory, until you restarted it. `e.requestEvent` works in request hooks, the same as on PocketBase's own engine.

### Install

```bash
brew install pocketonehq/tap/pocketone
```

or `curl -fsSL https://pocketone.dev/install.sh | sh` on macOS and Linux, or Scoop on Windows ([Installation](/docs/installation)).

### Upgrade

Check your `pocketone.yaml` first. The app won't start with an old section in it.

- **Point-in-time restore** is called Litestream now. Rename the `pitr` section to `litestream`, and use `--litestream` instead of `--pitr`.
- **The Backups extension** is gone. Remove a `backups` section, and a `restore/v1` line under `providers`. PocketBase's own backups are still on Settings → Backups.

Then run `pocketone upgrade`. After that:

- **API URL:** if you had set one in Mail, Billing or Amazon SES, enter it again under Settings → Extensions → API URL. The old ones are ignored.
- **Cron jobs** that extensions add have new names, like `__p1_ext_billing_reconcile__`. Update any script that runs one by name.
- **Your own Go build or extension:** shared contract types moved to new packages, and the OAuth server is its own extension.

The [release notes](https://github.com/pocketonehq/pocketone/releases/tag/v0.0.1-alpha.17) have every step.
