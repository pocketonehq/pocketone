---
title: Workers
description: Run work that computes for a long time on its own thread in PocketOne with the web's Worker, so the rest of your app keeps answering.
---

# Workers

Your app's JS runs one piece at a time. While a handler computes, every other request waits. A `Worker` runs a script on its own thread, beside the rest
of your app. It's the same `Worker` as in browsers:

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

That took 7.9 s, and other requests were answered in under a millisecond meanwhile. In the handler itself, the same loop
would hold up all of them, and on a multisite host the [time limit](index.md#6-memory-and-time-limits) would stop it
after 5 s.

You don't need a worker for waiting. `await fetch(...)`, a database query or a `sleep` already lets other requests run.

## What a worker can use

A worker has the [web standards and Node's modules](web-apis.md), so it can `fetch`, read files, `import` npm packages
and run [WebAssembly](webassembly/index.md). It has no `$app`, `$http`, hooks or other PocketBase API, and no
`localStorage`.

So read the records first, send the worker what it needs, and save what comes back:

```ts
// pb_hooks/lib/stats-worker.ts
self.onmessage = (e: MessageEvent<number[]>) => {
  const sorted = e.data.sort((a, b) => a - b)
  postMessage({ median: sorted[Math.floor(sorted.length / 2)], max: sorted.at(-1) })
}
```

```ts
// pb_hooks/stats.pb.ts
routerAdd("GET", "/lengths", async (e) => {
  const users = await e.app.findAllRecords.async("users") // here, not in the worker
  const lengths = [...users.map((u) => u.getString("name").length), 3, 9, 4]

  const worker = new Worker("lib/stats-worker.ts") // a path from pb_hooks
  const stats = await new Promise((resolve, reject) => {
    worker.onmessage = (event) => resolve(event.data)
    worker.onerror = (event) => reject(event.error)
    worker.postMessage(lengths)
  })
  return e.json(200, stats)
})
```

```bash
curl http://127.0.0.1:8090/lengths
# {"median":4,"max":9}
```

## Sending data

`postMessage` copies the value: objects, arrays, dates, maps, typed arrays, files. Functions and records can't be sent;
send a record's fields.

To hand over a large `ArrayBuffer` without copying it, name it in the second argument. Your side can't use it any more:

```ts
worker.postMessage(buffer, [buffer])
```

`MessageChannel` makes a pair of connected ports. Send one to a worker, and two parts of your code can talk to it
separately.

## Split work between several workers

Each worker is a thread, so several can use several cores at once:

```ts
// pb_hooks/split.pb.ts
const run = (upTo: number) => new Promise<number>((resolve, reject) => {
  const worker = new Worker("lib/primes.mjs")
  worker.onmessage = (e) => { worker.terminate(); resolve(e.data.count) }
  worker.onerror = (e) => reject(e.error)
  worker.postMessage({ upTo })
})

routerAdd("GET", "/split", async (e) => {
  return e.json(200, await Promise.all([1000, 10_000, 100_000].map(run)))
})
```

```bash
curl http://127.0.0.1:8090/split
# [168,1229,9592]
```

## Run a WebAssembly program in a worker

A WebAssembly program that computes for more than a moment, such as one that resizes large images, goes in a worker like
any other long work. Import it there:

```ts
// pb_hooks/lib/markdown-worker.ts
import { run } from "../markdown.pb.wasm"

self.onmessage = (e: MessageEvent<string>) => postMessage(run(e.data))
```

## How long it lives

- **It ends with the request or job that started it,** or when you call `terminate()`. One started at the top of a hook
  file runs until the app stops or its hooks reload.
- **It may compute for as long as it needs,** or for the app's await time where there is one (15 minutes on a multisite
  host).
- **An error in the worker** arrives at `worker.onerror`. Without a handler it's logged.

## Limits

There's no limit on how many you start. Each takes about 3 MB, and 13 ms to start and answer. Where your app has a
[memory limit](index.md#6-memory-and-time-limits), such as the 64 MiB on a multisite host, its workers and hooks share it.

The script is a file of your app: a `file:` URL, as `new URL("./lib/primes.mjs", import.meta.url)` gives, or a path from
`pb_hooks`. It can be TypeScript. Scripts from `blob:` and `data:` URLs aren't supported.

For work that takes minutes, answer the request first and save the result on a record: see [Jobs that take
minutes](index.md#jobs-that-take-minutes).
