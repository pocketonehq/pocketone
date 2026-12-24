---
title: "QuickJS hooks: async, import and TypeScript"
description: PocketOne runs pb_hooks on QuickJS, with PocketBase's JS API plus imports, TypeScript, async handlers, shared globals and hard memory and time limits.
path: /docs/quickjs
section: Server code
nav: QuickJS
---

# QuickJS hooks: async, import and TypeScript

PocketOne runs your `pb_hooks` and `pb_migrations` on [QuickJS](/docs/extensions/jsvm) instead of goja, the engine
stock PocketBase uses. It's the same JS API (`$app`, `routerAdd`, `onRecordCreate`, `cronAdd`, `$http`, …), so your
PocketBase hook files run unchanged, with [a few exceptions](goja.md). On top of that you get:

- **Shared globals.** Top-level helpers and state are visible to every handler.
- **Imports.** ES modules with `import`/`export`, and `node_modules` packages.
- **TypeScript.** `.ts` hooks run directly.
- **Async.** Handlers can `await`, and the app keeps serving other requests while they wait.
- **Web and Node APIs.** `fetch`, streams, `WebSocket`, `fs`, `crypto`, `http` and more, so many npm packages run.
- **Workers.** Long computing runs on its own thread.
- **Limits.** Set a memory or time limit, and a runaway script stops with an error instead of taking the app down.

Each app gets one QuickJS VM. The engine is pure Go, so builds need no cgo, as with stock PocketBase.

This tutorial builds a small app that tries each of these. Every example below was run on `pocketone`, and the outputs
are real.

## Set up

Make a folder for the app, create a superuser, and start it:

```bash
mkdir -p qjs/pb_hooks/lib && cd qjs
pocketone superuser upsert admin@example.com password --dir=pb_data
pocketone serve --dir=pb_data
```

Leave it running. PocketOne watches `pb_hooks`, so each file you add below is picked up without a restart.

## 1. PocketBase hook files run here

Here's a hook written for stock PocketBase, with `require()` inside the handler and the global `$app`:

```js
// pb_hooks/legacy.pb.js
routerAdd("GET", "/legacy", (e) => {
  const util = require(`${__hooks}/lib/util.cjs`)
  return e.json(200, { shout: util.shout("hello"), users: $app.countRecords("users") })
})
```

```js
// pb_hooks/lib/util.cjs
module.exports = { shout: (s) => s.toUpperCase() + "!" }
```

```bash
curl http://127.0.0.1:8090/legacy
# {"shout":"HELLO!","users":0}
```

A plain `.pb.js` file is still a CommonJS script, as in PocketBase. One difference to know about: a
`require()`d file is shared by every request, so don't keep one request's data in its variables ([QuickJS and goja](goja.md)).

## 2. Top-level code is shared by every handler

On goja, each handler runs in a separate runtime from a pool, so it can't see the variables at the top of its own file.
That's why PocketBase hooks call `require()` inside every handler. On QuickJS, every hook file runs in the app's one
global scope:

```js
// pb_hooks/counter.pb.js
let hits = 0
function greet(name) {
  return `hi ${name}`
}

routerAdd("GET", "/hits", (e) => {
  hits++
  return e.json(200, { hits, msg: greet("there") })
})
```

```bash
curl http://127.0.0.1:8090/hits   # {"hits":1,"msg":"hi there"}
curl http://127.0.0.1:8090/hits   # {"hits":2,"msg":"hi there"}
```

The same file on goja (`pocketone serve --jsvm goja`) answers every request with a 400, because the handler can't see
`hits` or `greet`.

Globals live as long as the app's VM. A restart or a change to `pb_hooks` starts a fresh one (`hits` goes back to 0),
so keep anything that must last in the database. Use globals for caches, helpers and constants.

Hook files run before the app opens its database, as in PocketBase. A `$app` query at a file's top level fails, so to
fill a global from the database, do it in `onBootstrap`:

```js
let users = null
onBootstrap((e) => {
  e.next() // the database is open after this
  users = e.app.findCollectionByNameOrId("users")
})
```

## 3. Split your code into modules

Name a hook file `.pb.mjs` and it's an ES module, with `import` and `export`:

```js
// pb_hooks/lib/slug.mjs
export const slugify = (s) =>
  s.toLowerCase().trim().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "")
```

```js
// pb_hooks/modules.pb.mjs
import { slugify } from "./lib/slug.mjs"

routerAdd("GET", "/slug/{text}", (e) => {
  return e.json(200, { slug: slugify(e.request.pathValue("text")) })
})
```

```bash
curl "http://127.0.0.1:8090/slug/Hello%20World%21"
# {"slug":"hello-world"}
```

- `.mjs` files are ES modules; `.js` and `.cjs` files are CommonJS. Both kinds can load each other.
- `import` and `require()` find files the same way: relative paths first, then packages in `node_modules`.
- Node's `fs`, `path`, `crypto`, `http`, `stream`, `zlib`, `util`, `events` and others are built in, and so are web
  standards such as `fetch`, `URL`, `WebSocket` and `crypto.subtle`. The JSVM extension's page lists
  [what each one has](/docs/extensions/jsvm#web-standards-and-nodes-modules), and [Web and Node APIs](guides/web-and-node.md)
  has examples.
- A module loads once per app, so every file that imports it shares the same instance and its state. If two requests need
  a new module at the same moment, the second one waits until it's loaded.

## 4. Write hooks in TypeScript

Name the file `.pb.ts` and write TypeScript:

```ts
// pb_hooks/typed.pb.ts
interface Total {
  count: number
  label: string
}

function total(count: number): Total {
  return { count, label: `${count} users` }
}

routerAdd("GET", "/typed", (e) => {
  return e.json(200, total(e.app.countRecords("users")))
})
```

```bash
curl http://127.0.0.1:8090/typed
# {"count":0,"label":"0 users"}
```

PocketOne removes the types when it loads the file, with no build step. An error names the line in your `.ts` file.
Types aren't checked at run time: run `tsc --noEmit` or rely on your editor. The app writes the whole JS API's types to
`types.d.ts` in your project folder, next to `pb_hooks`, and a `tsconfig.json` that uses it if you don't have one
([JSVM page](/docs/extensions/jsvm#types)).

## 5. Async handlers

While a handler waits for a Go call (a query, `$http.send`, `sleep`, a hook's `e.next()`), the app runs other requests
and hooks. That holds with and without `async`.

A handler can also be `async`. Every Go function has an `.async` twin that does its work outside the VM and returns a
promise:

```js
// pb_hooks/async.pb.js
routerAdd("GET", "/slow", async (e) => {
  await sleep.async(2000) // waits outside the VM
  const n = await e.app.countRecords.async("users")
  return e.json(200, { waited: "2s", users: n })
})
```

Call `/slow`, and call `/hits` while it waits:

```bash
curl http://127.0.0.1:8090/slow &
curl http://127.0.0.1:8090/hits
```

`/hits` answered after 0.35 s, and `/slow` after 2.06 s. The app went on serving requests while `/slow` waited.

Use `.async` to wait for several calls at once (`await Promise.all([...])`), and for waits that last (a stream, a
middleware around realtime connections): a handler waiting at an `await` takes about 3 KB of the app's memory limit, and
one waiting in a plain call takes 24 KB.

### Middleware and realtime connections

A realtime connection is one long request, so a middleware's `e.next()` waits for as long as the client stays connected.
That time counts toward no limit, and the code after `e.next()` runs when the client leaves:

```js
// pb_hooks/online.pb.js
let online = 0
routerUse(async (e) => {
  online++
  try {
    await e.next.async()
  } finally {
    online--
  }
})
```

A plain `e.next()` works too. With the default 64 MiB, an app held about 2,600 realtime clients behind a plain
middleware; behind an async one it held 20,000. When the memory limit is reached, new requests that have to wait get an
error (`too many JS calls are waiting` in the request log) and open connections stay up.

Two things to watch:
- After a call that waits, other requests may have run in between, so a global may have changed.
- A transaction holds SQLite's write lock, so keep it short across `await`s.

### Transactions

Inside `$app.runInTransaction`, save with the callback's app. `$kv` and `$bulkmail.send` are part of the transaction by
themselves:

```js
$app.runInTransaction((txApp) => {
  txApp.save(order)
  $kv.set("shop/last-order", order.id)
  $bulkmail.send("receipt", { to: order.get("email"), key: order.id })
}) // if it fails, nothing is saved or sent
```

The same goes for hooks that `txApp.save(order)` sets off: they run inside the transaction. `$app.save()` in the callback
throws, since it would wait for the transaction to end. Work the callback starts but doesn't await runs outside the
transaction once that has ended.

### Timers

`setTimeout`, `setInterval`, `clearTimeout`, `clearInterval` and `queueMicrotask` work as in browsers and Node.js, so
code and npm packages that use them run unchanged:

```js
// pb_hooks/timers.pb.js
routerAdd("GET", "/later", async (e) => {
  const word = await new Promise((resolve) => setTimeout(resolve, 500, "later"))
  return e.string(200, word)
})
```

Each run of a timer's callback is a separate task with its own time limits. A thrown error is logged and the app carries
on.

A timer set while a request is being served belongs to that request: it's cleared once the request has its answer, or
when the client goes away. So a callback never writes to a response that's already finished. A handler that streams
from a timer stays open by waiting (`await new Promise(() => {})`) until the client leaves. Timers set at the top of a
hook file or in a cron job run until cleared. An app can have 1024 timers pending at once.

### Why there's no VM pool

goja runs JS synchronously: while a handler waits on the database or an HTTP call, its runtime can't do anything else.
To serve requests at the same time, PocketBase keeps a pool of runtimes (15 by default, `--hooksPool`) and makes more
when they're all busy. Each runtime loads every hook file separately. That's why a handler can't see the top of its own
file, why state can't be shared between requests, and why memory grows with load.

QuickJS here works like a Node.js process. Each app has one VM. While a handler waits, the app runs other requests, and
the handler picks up again when its result arrives, whether it used `await` or a plain call. There's one copy of your code and your
globals, so nothing needs a pool (`--hooksPool` is accepted and ignored).

As in Node.js, the JS itself runs one piece at a time. A handler that computes for a long time holds up the others until it
finishes, or hits its time limit if you set one. Move heavy work into a [worker](#workers), or into Go.

## 6. Memory and time limits

You can cap the memory an app's JS uses and the time each task takes:

```yaml
# pocketone.yaml
app:
  js_limits:
    memory: 64MiB
    task_time: 5s
```

```js
// pb_hooks/limits.pb.js
routerAdd("GET", "/hog", (e) => {
  const junk = []
  while (true) junk.push("x".repeat(1024 * 1024))
})

routerAdd("GET", "/spin", (e) => {
  while (true) {}
})
```

Both requests fail and the app keeps running:

| Request | Stopped after | Error in the request log |
|---|---|---|
| `/hog` | 0.08 s | `InternalError: out of memory at pb_hooks/limits.pb.js:3:36` |
| `/spin` | 5.0 s | `InternalError: interrupted at pb_hooks/limits.pb.js:5:27` |

Calls to `/hits` right after each one answered normally.

An app you run yourself has no limits until you set them, as in PocketBase. A hook that never ends then holds up the
app's other JS until you restart it, and one that keeps taking memory ends when the system runs out. On a multisite host
every app has the limits below:

| Limit | What it counts | On a multisite host | `js_limits` key |
|---|---|---|---|
| Memory | The JS heap plus the Go objects JS holds, for the whole app | 64 MiB | `memory` |
| JS time | Time spent running JS in one stretch of a task | 5 s | `task_time` |
| Wall time | Clock time of one stretch, sync Go calls (`sleep`, `$http.send`, queries) included | 30 s | `task_wall` |
| Await time | Clock time of a whole async handler, from its start until it returns, awaits included | 15 min | `await_time` |

A stretch is the JS between two `await`s: the start of a handler up to its first `await`, then each part that runs
when an awaited result comes back. A handler without `await` is one stretch. JS time and wall time start over with each
stretch. While a handler is awaiting an `.async` call (`sleep.async`, `e.app.save.async`, an `$llm` provider call,
`$http.send.async`), no JS runs and the VM serves other requests, so the wait counts toward none of the first three
limits, only toward await time.

Time in a hook event's `e.next()` or `await e.next.async()` counts toward no time limit at all: it lasts as long as the
rest of the request does.

So a handler can await a slow provider call for a minute or two, and a loop of awaits can run for several minutes,
while a loop that computes without awaiting is still stopped at the JS time limit:

```js
// pb_hooks/long.pb.js
routerAdd("GET", "/long", async (e) => {
  for (let i = 0; i < 6; i++) {
    await sleep.async(10000) // 60 s in all, none of it JS time
  }
  return e.json(200, { waited: "60s" })
})
```

When a handler passes its await time, or the client goes away (the browser closed the tab, a proxy gave up), the
request fails and the handler stops at its next `await`: the result of the call it's waiting for is dropped, and the code
after the `await` never runs. A handler that called `e.next.async()` is the
exception when the client goes away: it runs to its end, so a middleware's code after the `await` always runs. If the client left
before that call, `e.next()` and `e.next.async()` throw, so put cleanup that must always run in a `finally`. Work it handed off with no `await` (a detached
promise) keeps running after the handler returns. Work that another request also waits for, such as a lookup both share
through one promise, goes on for that request.

Set limits for your own app in `pocketone.yaml` ([pocketone.yaml](/docs/pocketone-yaml)). Each one you leave out stays
off:

```yaml
app:
  js_limits:
    memory: 128MiB # the JS heap plus the Go objects JS holds
    task_time: 10s # JS time per stretch
    task_wall: 60s # wall time per stretch, sync Go calls included
    await_time: 30m # a whole async handler, awaits included
```

With `task_time: 1s`, `/spin` stopped after 1.0 s instead of 5. A custom Go build sets the same limits in
`jsvm.Config.VM` ([JSVM](/docs/extensions/jsvm#configure)). On a multisite host each app has its own VM and its own
limits, so one app's runaway script doesn't stop the others.

Where memory is limited, migrations get 512 MiB while they run, so a large one-off data import fits; the app's own limit
is back before it serves requests. Each migration file is read only when it runs and freed afterwards, so
applied migrations take no memory ([Migrations](/docs/migrations#files-load-only-when-they-run)). A custom Go build
sets this with `jsvm.Config.MigrationMemoryLimit`.

### Jobs that take minutes

Await time allows a long request, but the network in front of your app usually doesn't. Cloudflare closes a proxied
request after about 100 seconds with no answer, and other proxies and browsers have their own limits. A request that
waits through minutes of work gets cut off on the way, and its handler stops with it.

For work that takes longer than a few seconds (generating images or audio, a chain of provider calls, a big import),
answer at once and do the work in the background:

1. The request saves a record for the job, starts the work without awaiting it, and answers with the record's id.
2. The work saves its progress and results on that record as it goes.
3. The page polls the record (or subscribes to it with realtime) and shows the progress.

```js
// pb_hooks/jobs.pb.js
routerAdd("POST", "/jobs", (e) => {
  const job = new Record(e.app.findCollectionByNameOrId("jobs"))
  job.set("status", "running")
  e.app.save(job)
  runJob(e.app, job.id) // no await: it keeps running after this answer
  return e.json(202, { id: job.id })
})

async function runJob(app, id) {
  const save = async (fields) => {
    const job = await app.findRecordById.async("jobs", id)
    for (const [k, v] of Object.entries(fields)) job.set(k, v)
    await app.save.async(job)
  }
  try {
    for (let step = 1; step <= 5; step++) {
      await sleep.async(10000) // stands in for a slow provider call
      await save({ progress: step * 20 })
    }
    await save({ status: "done" })
  } catch (err) {
    await save({ status: "failed", error: String(err) })
  }
}
```

The page then reads `/api/collections/jobs/records/<id>` every few seconds until `status` is `done`. A detached job
isn't tied to any request, so await time and abandoned requests don't stop it, but it isn't saved anywhere either: a
restart (a deploy, a hooks change) ends it. Keep its state on the record, so a job left `running` after a restart can
be found and started again (by a `cronAdd` job, say).

## Workers

A `Worker` runs a script on its own thread, beside the rest of your app. Use one for work that computes for long, which
would otherwise hold up every other request and stop after 5 seconds. It's the same `Worker` as in browsers:

```js
// pb_hooks/lib/primes.mjs
// runs in the worker
onmessage = (e) => {
  let count = 0
  for (let n = 2; n <= e.data.upTo; n++) {
    let prime = true
    for (let d = 2; d * d <= n; d++) if (n % d === 0) { prime = false; break }
    if (prime) count++
  }
  postMessage({ count })
}
```

```js
// pb_hooks/primes.pb.mjs
const countPrimes = (upTo) => new Promise((resolve, reject) => {
  const worker = new Worker(new URL("./lib/primes.mjs", import.meta.url))
  worker.onmessage = (e) => { worker.terminate(); resolve(e.data.count) }
  worker.onerror = (e) => reject(e.error)
  worker.postMessage({ upTo })
})

routerAdd("GET", "/primes", async (e) => {
  return e.json(200, { count: await countPrimes(2_000_000) })
})
```

```bash
curl http://127.0.0.1:8090/primes
# {"count":148933}
```

That took 7.9 s, and `/hits` answered in under a millisecond meanwhile. The same loop in the handler itself stops with
an error after 5 s.

- **A worker gets only what you send it.** `postMessage` copies the value: objects, arrays, dates, maps, typed arrays,
  files. To hand over a large `ArrayBuffer` without copying it, name it in the second argument:
  `worker.postMessage(buffer, [buffer])`.
- **It can't reach your app.** There's no `$app`, `$http`, hooks or other PocketBase API in a worker. Read the records
  first, send what the worker needs, and save what comes back. It does have the web standards and Node's modules, so it
  can `fetch`, read files and `import` npm packages.
- **It ends with the request or job that started it,** or when you call `terminate()`. One started at the top of a hook
  file runs until the app stops or its hooks reload.
- **Limits.** A worker may compute for as long as the app's await time (15 minutes by default). There's no limit on how
  many you start, but they share the app's 64 MiB of memory with your hooks. Each takes about 3 MB, and 13 ms to start
  and answer.
- **The script is a file of your app:** a `file:` URL as above, or a path from `pb_hooks` (`new Worker("lib/primes.mjs")`).
  It can be TypeScript. Scripts from `blob:` and `data:` URLs aren't supported.

## How it performs

The same hook file, on the `pocketone` binary with each engine (QuickJS, and `--jsvm goja` with its default pool of 15):

```js
// pb_hooks/bench.pb.js
routerAdd("GET", "/b/ping", (e) => e.json(200, { ok: true }))
routerAdd("GET", "/b/db", (e) => e.json(200, { n: e.app.findRecordsByFilter("_superusers", "id != ''", "", 10, 0).length }))
routerAdd("GET", "/b/cpu", (e) => {
  const items = []
  for (let i = 0; i < 2000; i++) items.push({ id: i, name: "item" + i, tags: ["a", "b", "c"] })
  return e.json(200, { n: JSON.parse(JSON.stringify(items)).length })
})
routerAdd("GET", "/b/wait", (e) => { sleep(100); return e.json(200, { ok: true }) })
routerAdd("GET", "/b/waitasync", async (e) => { await sleep.async(100); return e.json(200, { ok: true }) })
```

Each route got 50 concurrent clients (`hey -c 50 -z 2s`, after a warm-up; the middle of three runs), with `--dev=false`,
on an Apple M1 Max (10 cores):

| Route | QuickJS req/s | p50 | p99 | goja req/s | p50 | p99 |
|---|---|---|---|---|---|---|
| A JSON reply | 35,845 | 1.3 ms | 2.9 ms | 79,479 | 0.4 ms | 3.9 ms |
| A database query (10 rows) | 14,830 | 3.1 ms | 5.4 ms | 34,896 | 0.7 ms | 13.3 ms |
| CPU-heavy JS (2,000-object JSON round trip) | 81 | 612 ms | 629 ms | 463 | 65 ms | 497 ms |
| Waits 100 ms with `sleep(100)` | 473 | 105 ms | 111 ms | 492 | 101 ms | 106 ms |
| Waits 100 ms with `await sleep.async(100)` | 480 | 104 ms | 110 ms | – | – | – |

| Memory (resident) | QuickJS | goja |
|---|---|---|
| Idle, after start | 55 MB | 56 MB |
| After all the routes above | 156 MB | 3.4 GB |

What it shows:

- **goja does more requests a second.** Its pool runs handlers on every core at once. QuickJS runs one piece of an
  app's JS at a time, like Node.js: about 35,000 short requests a second for one app. With one client, where the pool
  can't help, both answer the short request about 12,000 times a second.
- **QuickJS uses far less memory under load.** goja's runtimes each hold a copy of every hook file, and it makes more of them
  as load grows. On a host running many apps, that's the difference that counts.
- **Waiting doesn't hold up other requests.** A plain `sleep(100)` and `await sleep.async(100)` both kept pace with
  goja's pool.
- **CPU-heavy JS is slower.** Move heavy work into Go or a [worker](#workers).

## Going back to goja

To run an app on PocketBase's own engine, set it in `pocketone.yaml`:

```yaml
app:
  jsvm: goja
```

You can also pass `--jsvm goja`. The startup lines list what that turns off: pages, `$mcp`, `$tokens`, `$bulkmail`, JS
contracts, shared globals and async handlers.

## Next

- [QuickJS and goja](goja.md): how the engines differ, for hook files written for PocketBase.
- [Web and Node APIs](guides/web-and-node.md): `fetch`, files, streams, webhooks, WebSockets and npm packages, by example.
- [JSVM](/docs/extensions/jsvm): every file type, module resolution rule and setting.
- [Hooks](/docs/hooks) and [Custom routes](/docs/routes): what to write in a hook file.
- [JavaScript API](/docs/reference/javascript/pocketbase): every global, hook and type.
- [LLM skills for coding agents](/docs/agents): give your agent the PocketOne skill so it writes hooks the QuickJS way.
