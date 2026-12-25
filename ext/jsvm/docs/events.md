---
title: Timers, cancelling and events
description: Wait, run something later, give up on slow work with AbortController, and send events between parts of your app in PocketOne.
---

# Timers, cancelling and events

## Wait and repeat

`setTimeout`, `setInterval` and `queueMicrotask` work as in browsers. To wait inside an `async` function, Node's
`timers/promises` is the shortest way:

```ts
// pb_hooks/wait.pb.ts
import { setTimeout as wait } from "node:timers/promises"

routerAdd("GET", "/wait", async (e) => {
  const start = performance.now()
  await wait(300)
  return e.json(200, { waited: performance.now() - start >= 299 })
})
```

```bash
curl http://127.0.0.1:8090/wait
# {"waited":true}
```

A timer set in a request is cleared once the request is answered. One set at the top of a hook file runs until the app
stops. For something that should run at a certain time, use `cronAdd`. [Timers](index.md#timers) has the details.

## Give up on slow work

An `AbortSignal` tells work to stop. `AbortSignal.timeout(ms)` gives up after a while, and an `AbortController` when you
say so. `fetch`, streams, timers and most packages take a `signal`:

```ts
// pb_hooks/fastest.pb.ts
import { setTimeout as wait } from "node:timers/promises"

routerAdd("GET", "/fastest", async (e) => {
  const others = new AbortController()
  const ask = async (name: string, ms: number) => {
    await wait(ms, null, { signal: others.signal }) // stands in for a call to a server
    return name
  }
  const winner = await Promise.any([ask("near", 50), ask("far", 5000)])
  others.abort() // the slower one stops now
  return e.json(200, { winner })
})
```

```bash
curl http://127.0.0.1:8090/fastest
# {"winner":"near"}
```

What was stopped throws. The error's `name` is `TimeoutError` after a timeout and `AbortError` after `abort()`.
`AbortSignal.any([a, b])` stops at whichever comes first.

In your own function, call `signal.throwIfAborted()` between steps.

## Events inside your app

An `EventEmitter` lets one part of your code announce something without knowing who listens. A module loads once per app,
so every hook file that imports this gets the same one:

```ts
// pb_hooks/lib/bus.ts
import { EventEmitter } from "node:events"

export const bus = new EventEmitter()
```

```ts
// pb_hooks/listen.pb.ts
import { bus } from "./lib/bus"

let last = "nothing"
bus.on("paid", (order: string) => { last = order })

routerAdd("GET", "/pay/{order}", (e) => {
  bus.emit("paid", e.request.pathValue("order"))
  return e.json(200, { last })
})
```

```bash
curl http://127.0.0.1:8090/pay/A17
# {"last":"A17"}
```

- **Add listeners at the top of a hook file,** not in a handler: a handler would add another one on every request.
- **For "a record was saved", use PocketBase's hooks** such as `onRecordAfterCreateSuccess`. They run for changes from the
  dashboard and the API as well.
- **Events stay inside one app process** and aren't kept. For work that must survive a restart, save a record.

`EventTarget`, `Event` and `CustomEvent` are the web's version, for code that also runs in a browser.
