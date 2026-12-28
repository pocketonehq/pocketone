---
title: Move checks
description: What each pocketone check finding means and how to fix it, before an app runs on PocketOne and the newest PocketBase.
path: /docs/move-checks
section: Deploy and run
---

# Move checks

`pocketone check` reads an app folder and lists what won't work, or might not, once the app runs on PocketOne and the
newest PocketBase. Hosts run the same checks when an app moves onto them; PocketHost runs them on every copy made with
Duplicate. Each finding links to its section below.

```sh
pocketone check                 # the app in this folder
pocketone check --from 0.22.10  # only what matters coming from PocketBase 0.22.10
pocketone check --db            # also read pb_data/data.db (read-only; use a copy or a stopped app)
pocketone check --outgoing      # also list the services the app connects to
pocketone check --json          # the report as JSON
```

It exits with 1 when a finding blocks. A finding is one of:

- **blocks**: the app won't start, or that part of it fails every time, until it's changed.
- **check**: it might work differently. Look at it and test it.

Apart from `syntax-error`, which parses the files, the checks look for known patterns in `pb_hooks`, `pb_migrations` and `pb_pages` (`node_modules` is skipped, apart
from the PocketPages version). Code that builds names or URLs at run time isn't seen, so test the app after the
findings are fixed.

**With an LLM.** The JSON report and this page are enough for a coding agent to make the changes: give it
`pocketone check --json` from the app folder and this page's Markdown, have it fix one finding id at a time, and run
`pocketone check` again until nothing blocks.

<a id="syntax-error"></a>

## syntax-error

**Blocks.**

A hook or migration file that isn't valid JavaScript or TypeScript stops the app from starting:

```
failed to execute main.pb.js:
 - SyntaxError: unexpected token in expression: '=' at pb_hooks/main.pb.js:12:15
```

In dev mode, or with `--hooksWatch` on (`pocketone serve` has it on by default), the app logs the error and starts
without that hook file. A broken migration stops it either way.

The check parses the files with PocketOne's own JavaScript engine, without running them:

- the files that load at start: `*.pb.js`, `.cjs`, `.mjs`, `.ts`, `.cts` and `.mts` directly in `pb_hooks`, and the
  migrations directly in `pb_migrations`
- the files their `import` statements name, and the ones those import. Files loaded with `require()` or `import()`
  aren't checked.

A migration that calls `migrate()` is parsed only when it runs, so an error in it is listed only with `--db`, and only
if the database shows that it hasn't run yet.

Hook files are read in strict mode, unless the app's `pocketone.yaml` has `quickjs: { strict: false }`
([Hook files run in strict mode](/docs/quickjs/goja#hook-files-run-in-strict-mode)).

Go to the line in the finding and fix the error there or just before it. If the app doesn't need the file, remove it or
rename it so that it no longer ends in `.pb.js`.

**Rich text.** If the finding says the file is a rich text document, it was saved in the RTF format under a `.js`
name. It begins with `{\rtf`, and the code is inside the document. Open it in the program that made it, copy the code,
and save it as plain text. In TextEdit, choose Format > Make Plain Text before you save.

**Confirm:** `pocketone check --db` (on a copy or a stopped app) shows no `syntax-error`, and the app starts.

<a id="hooks-0.22-api"></a>

## hooks-0.22-api

**Blocks. Checked when the app comes from PocketBase 0.22 or older.**

PocketBase 0.23 rewrote the JavaScript hooks API. Code written for 0.22 stops at the first old name: the app logs
`ReferenceError: 'onAfterBootstrap' is not defined` (or another old name) and doesn't start. The check finds:

- hook names 0.23 replaced: `onAfterBootstrap`, `onBeforeBootstrap`, `onBeforeServe`, `onBeforeApiError`,
  `onAfterApiError`, and the record and model hooks with `Before` or `After` in the name
  (`onRecordBeforeCreateRequest`, `onModelAfterUpdate`, ...)
- the 0.22 data API: `$app.dao()` and `new Dao(...)`
- 0.22 migrations: `migrate((db) => ...)`
- 0.22 (echo) routes and middleware: `(next) => (c) => ...`, `c.json(...)`, `c.request()`, `c.pathParam(...)`,
  `c.queryParam(...)`, `c.get("authRecord")` and the like

In 0.23 and later every hook gets one event `e` and calls `e.next()` to go on. Code that ran before the action goes
before `e.next()`; code that ran after it goes after.

### Bootstrap

```js
// 0.22
onAfterBootstrap((e) => {
  console.log('ready')
})

// 0.23 and later
onBootstrap((e) => {
  e.next()
  console.log('ready')
})
```

`onBeforeBootstrap` becomes `onBootstrap` with the code before `e.next()`. `onBeforeServe` has no JavaScript
replacement: register routes with `routerAdd` at the top level of a `pb_hooks` file (below), and put other startup code
in `onBootstrap`.

### Record hooks

| 0.22 | 0.23 and later |
|---|---|
| `onRecordBeforeCreateRequest` | `onRecordCreateRequest`, code before `e.next()` |
| `onRecordAfterCreateRequest` | `onRecordCreateRequest`, code after `e.next()` |
| `onModelBeforeCreate` | `onRecordCreate`, code before `e.next()` |
| `onModelAfterCreate` | `onRecordAfterCreateSuccess` |

The same goes for `Update` and `Delete`, and for collections (`onCollectionCreate`, ...). The record is `e.record`, and
in a request hook the signed-in user is `e.auth`.

```js
// 0.22
onRecordBeforeCreateRequest((e) => {
  e.record.set('slug', slugify(e.record.get('title')))
}, 'posts')

// 0.23 and later
onRecordCreateRequest((e) => {
  e.record.set('slug', slugify(e.record.get('title')))
  e.next()
}, 'posts')
```

### Data

`$app` has the finders and writes `$app.dao()` had:

```js
// 0.22
const post = $app.dao().findRecordById('posts', id)
$app.dao().saveRecord(post)
$app.dao().deleteRecord(post)
$app.dao().runInTransaction((txDao) => { /* ... */ })

// 0.23 and later
const post = $app.findRecordById('posts', id)
$app.save(post)
$app.delete(post)
$app.runInTransaction((txApp) => { /* use txApp, not $app, inside */ })
```

`findFirstRecordByData`, `findRecordsByFilter` and the other finders keep their names on `$app`.

### Migrations

```js
// 0.22
migrate((db) => {
  const dao = new Dao(db)
  const posts = dao.findCollectionByNameOrId('posts')
  // ...
  dao.saveCollection(posts)
})

// 0.23 and later
migrate((app) => {
  const posts = app.findCollectionByNameOrId('posts')
  // ...
  app.save(posts)
})
```

A collection's `schema` is `fields` since 0.23. Migrations that already ran on the old PocketBase don't run again, so
the usual fix for old migrations that won't load is to rewrite them in the new shape or remove them once the database
has them.

### Routes and middleware

```js
// 0.22
routerAdd('GET', '/hello/:name', (c) => {
  const name = c.pathParam('name')
  const user = c.get('authRecord')
  return c.json(200, { message: 'Hello ' + name })
})
routerUse((next) => (c) => {
  return next(c)
})

// 0.23 and later
routerAdd('GET', '/hello/{name}', (e) => {
  const name = e.request.pathValue('name')
  const user = e.auth
  return e.json(200, { message: 'Hello ' + name })
})
routerUse((e) => {
  return e.next()
})
```

| 0.22 | 0.23 and later |
|---|---|
| `/path/:name` | `/path/{name}` |
| `c.pathParam('x')` | `e.request.pathValue('x')` |
| `c.queryParam('x')` | `e.requestInfo().query['x']` |
| `c.request()` | `e.request` |
| `c.get('authRecord')` | `e.auth` |
| `c.bind(data)` | `e.bindBody(data)` |
| `c.json`, `c.string`, `c.html` | `e.json`, `e.string`, `e.html` |
| `$apis.requestInfo(c)` | `e.requestInfo()` (`.data` is `.body`, `.authRecord` is `.auth`) |

**Confirm:** `pocketone check --from 0.22` shows no `hooks-0.22-api`, and the app starts and serves its routes.

<a id="pocketpages-0.9"></a>

## pocketpages-0.9

**Blocks.**

PocketPages 0.9 and older (the npm package) were written for PocketBase 0.22, so they don't start on 0.23 or later. The
check finds `require('pocketpages/dist/hooks.pb')` in a boot file, or PocketPages below 0.10 in `node_modules`.
PocketPages 0.10 to 0.22 run on PocketOne as they are.

Fix it one of two ways:

- upgrade the npm package to 0.10 or later and follow its changes, or
- move the site to Pages, built into PocketOne: [Moving from PocketPages 0.x](/docs/pages/moving-from-0x) covers every
  version from 0.0 to 0.22.

**Confirm:** `pocketone check` shows no `pocketpages-0.9`, and the site's pages load.

<a id="pocketpages-0.x"></a>

## pocketpages-0.x

**Check.**

The site uses the PocketPages npm package, 0.10 or later. PocketPages 0.x is retired: Pages, built into PocketOne,
replaces it. 0.10 to 0.22 run on PocketOne as they are, but get no more fixes. The check reads the version from
`node_modules`, else from `package.json`, else finds `require('pocketpages')` in the code.

Move the site to Pages: [Moving from PocketPages 0.x](/docs/pages/moving-from-0x) covers every version from 0.0 to
0.22. Until then the site keeps running.

**Confirm:** `pocketone check` shows no `pocketpages-0.x`, and the site's pages load.

<a id="sandbox-api"></a>

## sandbox-api

**Blocks.**

A host that runs many apps side by side (PocketOne's isolates mode, which PocketHost's regions use) turns off
`$os.exec`, `$os.cmd`, `$os.exit` and `$filesystem.local`. Each call fails every time.

Move that work out of the app: a separate service the app calls over HTTP (`$http.send`), or a webhook the host calls
on a schedule. For files, use the app's own storage (`$app.newFilesystem()`) or a file field on a record.

**Confirm:** `pocketone check` shows no `sandbox-api`.

<a id="sandbox-path"></a>

## sandbox-path

**Check.**

On a shared host the app reads and writes only inside its own folder. A fixed absolute path such as `/pb_data/x.json`
or `/tmp/out` may point outside it. Build paths from where the app is:

```js
// before
const config = require('/pb/pb_hooks/config.js')

// after
const config = require(`${__hooks}/config.js`)
const file = `${$app.dataDir()}/exports/latest.csv`
```

**Confirm:** the code that uses the path works when you test the app.

<a id="root-cmd"></a>

## root-cmd

**Check.**

`$app.rootCmd.addCommand(...)` adds a command to the app's command line. On a host that runs many apps side by side an
app has none, so the command is ignored and the app's log says so. On PocketOne v0.0.1-alpha.18 and older `$app.rootCmd`
is `undefined` there, and the app stops at that line:

```
TypeError: cannot read property 'addCommand' of undefined
```

This works everywhere:

```js
if ($app.rootCmd) {
  $app.rootCmd.addCommand(new Command({ use: 'cleanup', run: () => { /* ... */ } }))
}
```

If you ran the command by hand or from a scheduler, use a route or a `cronAdd` job instead.

**Confirm:** `pocketone check` shows no `root-cmd`, and the app starts.

<a id="installer-func"></a>

## installer-func

**Blocks for a function, Check for `null`.**

`event.installerFunc = null` turns off the page PocketBase opens to create the first superuser. A host that runs many
apps side by side never opens it. There, PocketOne v0.0.1-alpha.18 and older refuse the assignment, and the app doesn't
start:

```
cannot set "installerFunc" on *core.ServeEvent
```

Newer versions accept `null`. No version accepts a function on such a host, because the installer is handed superuser
access. This works everywhere:

```js
$app.onServe().bindFunc((event) => {
  if (event.installerFunc) {
    event.installerFunc = null
  }
  return event.next()
})
```

**Confirm:** `pocketone check` shows no `installer-func`, and the app starts.

<a id="egress-private"></a>

## egress-private

**Blocks.**

On a shared host the app can't reach other services on the same machine or on private networks. The check finds
`$http.send` calls with a literal URL on `localhost` or `127.0.0.1` (other than port 8090), or on a private address
(`10.x`, `172.16.x` to `172.31.x`, `192.168.x`, `169.254.x`).

Call that service at its public address. The app's own API is the exception: `http://localhost:8090` (and
`127.0.0.1:8090`) still reaches the app itself.

**Confirm:** `pocketone check` shows no `egress-private`, and the call works when you test the app.

<a id="json-1mb"></a>

## json-1mb

**Blocks. Checked with `--db` when the app comes from PocketBase 0.27 or older.**

Since PocketBase 0.28 a JSON field with no Max size holds at most 1 MB (it was 5 MB). Records that already hold more
are read as before, but saving them fails. The finding names the collection, the field and how many records are over.

In the Admin, open the collection, edit the field, set its **Max size** to 5 MB or more (enough for the largest value),
and save the collection. The app has to be running for this. Then save one of those records to confirm.

**Confirm:** `pocketone check --db` (on a copy or a stopped app) shows no `json-1mb`.

<a id="auth-header-0.42"></a>

## auth-header-0.42

**Check. Checked when the app comes from PocketBase 0.41 or older.**

Since PocketBase 0.42 a request that carries an unknown or expired token gets a `401` error, even for public records.
Before, PocketBase answered it as if nobody was signed in. The check finds hook code that reads the `Authorization`
header.

Look at what that code does with a missing or bad token, and make sure the app's clients send a valid token or none. A
client that keeps an old token (the PocketBase JavaScript SDK does, until the app clears it) should refresh it when the
app starts and clear it on a `401`:

```js
if (pb.authStore.token) {
  try {
    await pb.collection('users').authRefresh()
  } catch (err) {
    if (err.status === 401) pb.authStore.clear()
  }
}
```

**Confirm:** sign in, let the token expire or sign out elsewhere, and check that the app recovers.

<a id="outgoing-calls"></a>

## outgoing-calls

**Check. Checked with `--outgoing`, and by hosts when an app moves to another server.**

The app connects to other services, and on another server those calls come from a different IP address. Most services
don't mind. Some accept calls only from addresses you've given them. The finding lists what `$http.send` and
`$filesystem.fileFromURL` call in `pb_hooks` and `pb_pages`, and with `--db` the app's mail server, S3 storage and
backups, and sign-in providers with their own addresses.

1. For each host in the finding, look in that service's settings for an IP allowlist, or ask its support.
2. If it has one, add the new server's IPv4 address and, if it has one, its IPv6 address: a call can come from either.
   Keep the old one until you've switched.
3. For a call whose address is built at run time, look at the code or its environment variables to see where it goes.
4. Make one call to each of those services from the moved app. These are real calls: use a small payment or a test
   recipient.

**Confirm:** each service answers the moved app. The finding stays in the list, since the app still makes the calls.
