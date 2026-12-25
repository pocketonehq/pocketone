---
title: PocketBase compatibility
description: Live results of PocketBase's own test suite, unmodified, run against PocketOne's core on every core change and daily.
---

# PocketBase compatibility

PocketBase's own test suite, exactly as PocketBase wrote it, runs against PocketOne's core on every core change and
every day.

<%- include('compat-live.ejs') %>

## Known exceptions

Tests skipped because PocketOne changes what they check on purpose. Everything else must pass.

| Test | Package | Why |
|---|---|---|
| `TestHooksBindsCount` | `plugins/jsvm` | Counts JS hook binds: 84 with our `onFilesystemCreate`, 83 upstream |

## Hooks

PocketBase hook files run unchanged on PocketOne's JS engine, with [a few exceptions](/docs/quickjs/goja).

## Run it yourself

On a scratch checkout (the script rewrites test files):

```bash
git remote add upstream https://github.com/pocketonehq/pocketbase.git
git config remote.upstream.tagopt --no-tags
git fetch upstream master
.github/upstream-tests/run.sh
```

| Source | |
|---|---|
| Workflow | [`upstream-tests.yml`](https://github.com/pocketonehq/pocketone/blob/main/.github/workflows/upstream-tests.yml) |
| Script | [`run.sh`](https://github.com/pocketonehq/pocketone/blob/main/.github/upstream-tests/run.sh) |
| Exceptions | [`known-deviations.txt`](https://github.com/pocketonehq/pocketone/blob/main/.github/upstream-tests/known-deviations.txt) |
| Every core change | [Changes we made to PocketBase](https://github.com/pocketonehq/pocketone#changes-we-made-to-pocketbase) |
