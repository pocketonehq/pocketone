---
title: Web and Node APIs
description: Call other APIs with fetch, read and write files, stream downloads, check webhook signatures, keep a WebSocket open and use npm packages in PocketOne hooks.
---

# Web and Node APIs

Hooks and page code have the web standards you know from browsers (`fetch`, `URL`, `WebSocket`, streams) and many of
Node's built-in modules (`fs`, `path`, `crypto`, `stream`, `zlib`). Web standards are globals; Node's modules you import:

```ts
import { readFile } from "node:fs/promises"
```

The examples are hook files. In a page's `.ts` file they work the same, with `require("node:fs/promises")` in place of
`import`. [The full list](/docs/extensions/jsvm#web-standards-and-nodes-modules) says what each module has.

## Call another API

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

The app serves other requests while this one waits. As in browsers, `fetch` throws when it can't reach the server or
the time is up, and not for an answer like 404 or 500, so check `res.ok`.

To send JSON:

```ts
await fetch("https://api.example.com/orders", {
  method: "POST",
  headers: { "Content-Type": "application/json", Authorization: `Bearer ${process.env.SHOP_KEY}` },
  body: JSON.stringify({ item: "tea", count: 2 }),
})
```

## Read and write files

```ts
// pb_hooks/notes.pb.ts
import { appendFile, mkdir, readFile } from "node:fs/promises"
import path from "node:path"

const dir = path.join($app.dataDir(), "notes") // pb_data/notes

routerAdd("POST", "/notes/{name}", async (e) => {
  const file = path.join(dir, path.basename(e.request.pathValue("name")) + ".txt")
  await mkdir(dir, { recursive: true })
  await appendFile(file, toString(e.request.body) + "\n")
  return e.string(200, await readFile(file, "utf8"))
})
```

```bash
curl -d "buy tea" http://127.0.0.1:8090/notes/today
curl -d "call Sam" http://127.0.0.1:8090/notes/today
# buy tea
# call Sam
```

- **Build paths from a folder you know:** `$app.dataDir()` for data the app writes, `__hooks` for files you ship with
  your code. `path.basename` keeps a name from a URL inside your folder.
- **In a request, use `node:fs/promises`.** `readFileSync` and the other `Sync` calls hold up every other request until
  they finish. They're fine at the top of a hook file, which runs once when the app starts.
- **Files your users upload** belong in a file field of a collection, where API rules decide who can read them.

## Stream a large file

A stream handles a file piece by piece, so its size doesn't count toward the app's 64 MiB of memory. This downloads
one, compresses it on the way, and saves it:

```ts
// pb_hooks/mirror.pb.ts
import { createWriteStream } from "node:fs"
import { stat } from "node:fs/promises"
import path from "node:path"
import { Readable } from "node:stream"
import { pipeline } from "node:stream/promises"
import { createGzip } from "node:zlib"

routerAdd("POST", "/mirror", async (e) => {
  const res = await fetch("https://pocketone.dev/llms-full.txt")
  if (!res.ok) throw new Error(`the download answered ${res.status}`)

  const file = path.join($app.dataDir(), "docs.txt.gz")
  await pipeline(Readable.fromWeb(res.body), createGzip(), createWriteStream(file))
  return e.json(200, { bytes: (await stat(file)).size })
}, $apis.requireSuperuserAuth())
```

`pipeline` waits until the last piece is written, and throws if any step fails.

## Remember a small value

`localStorage` keeps text in the app's [key-value store](/docs/extensions/kv), so it's still there after a restart. This
job asks an API only for what changed since its last run:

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

Every visitor shares `localStorage`, unlike in a browser, so don't keep one user's data in it. Use it inside a hook, a
route or a job, not at the top of a hook file: the database isn't open there yet.

## Check a webhook's signature

Services that call your app, such as Stripe or GitHub, sign what they send with a secret you both know. This checks
GitHub's:

```ts
// pb_hooks/github.pb.ts
import { createHmac, timingSafeEqual } from "node:crypto"

routerAdd("POST", "/webhooks/github", (e) => {
  const body = toString(e.request.body) // the text as it was sent
  const want = Buffer.from("sha256=" + createHmac("sha256", process.env.GITHUB_SECRET).update(body).digest("hex"))
  const got = Buffer.from(e.request.header.get("X-Hub-Signature-256"))
  if (got.length !== want.length || !timingSafeEqual(got, want)) return e.json(401, { error: "wrong signature" })

  const event = JSON.parse(body)
  return e.json(200, { action: event.action })
})
```

Sign the text as it arrived. Parsing it and turning it back into JSON can change the spacing, and then the signature
doesn't match.

## Keep a WebSocket open

A WebSocket opened at the top of a hook file stays open while the app runs. This one counts new posts on Bluesky, and
connects again when the connection drops:

```ts
// pb_hooks/posts.pb.ts
let posts = 0

function connect() {
  const ws = new WebSocket("wss://jetstream2.us-east.bsky.network/subscribe?wantedCollections=app.bsky.feed.post")
  ws.onmessage = (event) => {
    if (JSON.parse(event.data).commit?.operation === "create") posts++
  }
  ws.onclose = () => setTimeout(connect, 5000)
}
connect()

routerAdd("GET", "/posts", (e) => e.json(200, { posts }))
```

One opened in a request closes when the request is answered.

## Use an npm package

Install it in your app's folder, next to `pb_hooks`:

```bash
npm install csv-parse
```

```ts
// pb_hooks/import.pb.ts
import { parse } from "csv-parse/sync"

routerAdd("POST", "/import", (e) => {
  const rows = parse(toString(e.request.body), { columns: true, trim: true })
  return e.json(200, rows)
})
```

```bash
curl --data-binary $'name, city\nAda, London\nLin, Taipei' http://127.0.0.1:8090/import
# [{"name":"Ada","city":"London"},{"name":"Lin","city":"Taipei"}]
```

Packages written for Node run when they need only the modules PocketOne has. Ones that start a server, run other
programs or contain native code don't: the error names what's missing, such as
`http.createServer isn't available in PocketOne`. `pocketone deploy` uploads the packages your `package.json` lists.

## Next

- [Workers](../index.md#workers): run work that computes for long on its own thread.
- [WebAssembly](/docs/wasm): use libraries written in Go, Rust or C.
- [What each module has](/docs/extensions/jsvm#web-standards-and-nodes-modules), and its limits.
