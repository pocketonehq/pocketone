---
title: Storage
description: Keep small values in PocketOne with localStorage, which survives restarts, and sessionStorage, which stays in memory, and when to use $kv or a collection instead.
---

# Storage

`localStorage` keeps text under a name, as in browsers, and it's still there after a restart. This job asks an API only
for what changed since its last run:

```ts
// pb_hooks/sync.pb.ts
cronAdd("sync", "*/10 * * * *", async () => {
  const since = localStorage.getItem("lastSync") ?? "2026-01-01T00:00:00Z"
  const now = new Date().toISOString()

  const res = await fetch(`https://api.github.com/repos/pocketonehq/pocketone/commits?since=${since}`)
  if (!res.ok) throw new Error(`GitHub answered ${res.status}`)
  const commits = await res.json()
  console.log(`${commits.length} commits since ${since}`)

  localStorage.setItem("lastSync", now)
})
```

**Every visitor shares it.** In a browser, `localStorage` belongs to one person. On your server there's one for the whole
app, so don't keep one user's data in it.

## Store more than text

Values are text. Turn anything else into JSON:

```ts
// pb_hooks/settings.pb.ts
routerAdd("POST", "/theme/{color}", (e) => {
  const settings = JSON.parse(localStorage.getItem("settings") ?? "{}")
  settings.color = e.request.pathValue("color")
  localStorage.setItem("settings", JSON.stringify(settings))
  return e.json(200, settings)
})
```

```bash
curl -X POST http://127.0.0.1:8090/theme/green
# {"color":"green"}
```

## sessionStorage

`sessionStorage` works the same way but keeps its items in memory, until the app stops or its hooks reload. It's shared by
every visitor too. A plain variable at the top of a hook file does the same job; `sessionStorage` is there for packages
that expect it.

## Which one to use

| For | Use |
|---|---|
| A few values your code keeps for itself | [`$kv`](/docs/kv), which stores objects as they are, or `localStorage` |
| A package or shared code that expects `localStorage` | `localStorage` |
| Something you can lose on a restart | a variable at the top of a hook file, or `sessionStorage` |
| Data about users, or that you want to search, list or show | a [collection](/docs/collections) |

## Good to know

- **Use `localStorage` in a hook, a route or a job.** At the top of a hook file it throws, because the database isn't open yet.
- **It's part of the transaction it's used in,** a hook's or a `$app.runInTransaction` callback's. If that rolls back, so
  do its changes.
- **Items are in the app's [Key-Value Store](/docs/kv),** under `localStorage/`, so they're in backups. An item holds up to
  1 MiB; a larger one throws a `QuotaExceededError`. With the Key-Value Store turned off, `localStorage` throws.
- **`length`, `key()` and `Object.keys(localStorage)` read every item,** so keep them for a small number of items.
- **[Workers](workers.md) have neither,** as in browsers.
