---
title: HTTP requests
description: Call other APIs from PocketOne hooks and pages with fetch, with JSON, forms, uploads, timeouts, retries and answers read as they arrive.
---

# HTTP requests

`fetch` calls another server, as in browsers and Node:

```ts
// pb_hooks/repo.pb.ts
routerAdd("GET", "/repo/{name}", async (e) => {
  const name = encodeURIComponent(e.request.pathValue("name"))
  const res = await fetch(`https://api.github.com/repos/pocketonehq/${name}`, {
    signal: AbortSignal.timeout(5000), // give up after 5 seconds
  })
  if (res.status === 404) return e.json(404, { error: "no such repository" })
  if (!res.ok) throw new Error(`GitHub answered ${res.status}`)

  const repo = await res.json()
  return e.json(200, { name: repo.full_name, language: repo.language })
})
```

```bash
curl http://127.0.0.1:8090/repo/pocketone
# {"name":"pocketonehq/pocketone","language":"Go"}
```

The app serves other requests while this one waits.

## When it fails

`fetch` throws when it can't reach the server or the time is up. An answer like 404 or 500 isn't an error to it, so
check `res.ok` or `res.status`.

This tries three times, waiting longer after each failure:

```ts
// pb_hooks/lib/retry.ts
import { setTimeout as wait } from "node:timers/promises"

export async function fetchRetry(url: string, options: RequestInit = {}, tries = 3): Promise<Response> {
  for (let n = 1; ; n++) {
    try {
      const res = await fetch(url, { ...options, signal: AbortSignal.timeout(5000) })
      if (res.status < 500 || n === tries) return res
      await res.body?.cancel() // not reading it, so let it go
    } catch (err) {
      if (n === tries) throw err
    }
    await wait(n * 500)
  }
}
```

Retry only what's safe to send twice. A `POST` that creates an order isn't, unless the API takes a key that marks
repeats.

## Send JSON

```ts
// pb_hooks/lib/orders.ts
export async function placeOrder(item: string, count: number) {
  const res = await fetch("https://api.example.com/orders", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${process.env.SHOP_KEY}`,
    },
    body: JSON.stringify({ item, count }),
  })
  if (!res.ok) throw new Error(`the shop answered ${res.status}: ${await res.text()}`)
  return res.json()
}
```

Keep keys in environment variables, read with `process.env`, and out of your code.

## Send a form or a file

A `URLSearchParams` body is sent as a plain form, and a `FormData` body as a form with files. `fetch` sets the
`Content-Type` for both. This one sends a file to a route of the same app, so you can see what arrives:

```ts
// pb_hooks/upload.pb.ts
routerAdd("POST", "/receive", (e) => {
  const file = e.findUploadedFiles("report")[0]
  return e.json(200, { title: e.request.formValue("title"), file: file.originalName, size: file.size })
})

routerAdd("GET", "/send", async (e) => {
  const form = new FormData()
  form.set("title", "March")
  form.set("report", new File(["name,total\nAda,3\n"], "march.csv", { type: "text/csv" }))

  const res = await fetch("http://127.0.0.1:8090/receive", { method: "POST", body: form })
  return e.json(200, await res.json())
})
```

```bash
curl http://127.0.0.1:8090/send
# {"title":"March","file":"march.csv","size":17}
```

To send a file from disk without loading it into memory, use `await openAsBlob(path)` from `node:fs` in place of the
`File`.

## Save a download in a record

`$filesystem.fileFromBytes` turns bytes into a file for a record's file field:

```ts
// pb_hooks/logo.pb.ts
routerAdd("POST", "/logo", async (e) => {
  const res = await fetch("https://github.com/pocketonehq.png")
  if (!res.ok) throw new Error(`the download answered ${res.status}`)

  const file = $filesystem.fileFromBytes(await res.bytes(), "logo.png")
  return e.json(200, { name: file.originalName, empty: file.size === 0 })
})
```

```bash
curl -X POST http://127.0.0.1:8090/logo
# {"name":"logo.png","empty":false}
```

With a record at hand, it's `record.set("logo", file)` and then a save. For a large download, [stream it to a
file](streams.md#download-a-large-file) instead.

## Read an answer as it arrives

An answer's `body` is a stream. AI providers send text a few words at a time this way, as do APIs that send one JSON
object per line:

```ts
// pb_hooks/lines.pb.ts
routerAdd("GET", "/feed", (e) => e.string(200, '{"n":1}\n{"n":2}\n{"n":3}\n'))

routerAdd("GET", "/lines", async (e) => {
  const res = await fetch("http://127.0.0.1:8090/feed")
  let sum = 0
  let rest = ""
  for await (const text of res.body!.pipeThrough(new TextDecoderStream())) {
    const lines = (rest + text).split("\n")
    rest = lines.pop()! // the last line may not be complete yet
    for (const line of lines) sum += JSON.parse(line).n
  }
  return e.json(200, { sum })
})
```

```bash
curl http://127.0.0.1:8090/lines
# {"sum":6}
```

## Good to know

- **Read or cancel every body.** An answer whose body you ignore stays open until the request that made it ends. Call
  `await res.body?.cancel()` when you don't need it.
- **A `fetch` belongs to the request or job it's made in.** When a visitor leaves, the `fetch` calls made for them stop.
- **There's no CORS here.** That's a browser's rule; your server can call any address.
- **On a host that runs many apps,** the host's network rules apply to `fetch` as they do to `$http.send`: private
  addresses can be off limits, and answers can have a largest size.
- **Node's `http` and `https`** have `request` and `get`, which is what older packages use. They can't start a server;
  use `routerAdd` for that. Options PocketOne can't honor, such as `rejectUnauthorized: false`, throw an error that
  names the option.
