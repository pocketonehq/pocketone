---
title: Streams and compression
description: Work through large files and downloads piece by piece in PocketOne with web streams and Node's stream and zlib modules, and compress on the way.
---

# Streams and compression

A stream handles data piece by piece, so a file larger than the app's memory limit can go through it. Node's `stream`
module and the web's `ReadableStream` are both here. Use Node's for files and web streams for `fetch`; they connect.

## Download a large file

This downloads a file, compresses it on the way, and saves it:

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
  await pipeline(Readable.fromWeb(res.body!), createGzip(), createWriteStream(file))
  return e.json(200, { bytes: (await stat(file)).size })
}, $apis.requireSuperuserAuth())
```

`pipeline` connects the steps, waits until the last piece is written, and throws if any of them fails. It also slows the
download down when the disk can't keep up, so pieces don't pile up in memory. Prefer it to calling `.pipe()` yourself.

## Read a file line by line

```ts
// pb_hooks/count.pb.ts
import { createReadStream } from "node:fs"

async function* lines(file: string) {
  let rest = ""
  for await (const text of createReadStream(file, "utf8")) {
    const parts = (rest + text).split("\n")
    rest = parts.pop()!
    yield* parts
  }
  if (rest) yield rest
}

routerAdd("GET", "/count", async (e) => {
  let routes = 0
  for await (const line of lines(`${__hooks}/count.pb.ts`)) {
    if (line.startsWith("routerAdd(")) routes++
  }
  return e.json(200, { routes })
})
```

```bash
curl http://127.0.0.1:8090/count
# {"routes":1}
```

For CSV, the [`csv-parse`](npm.md) package reads a stream and handles quotes and line breaks inside fields.

## Change data on the way

An async generator between two steps of a `pipeline` changes what passes through it:

```ts
// pb_hooks/shout.pb.ts
import { PassThrough, Readable } from "node:stream"
import { text } from "node:stream/consumers"
import { pipeline } from "node:stream/promises"

async function* upperCase(source: AsyncIterable<Buffer | string>) {
  for await (const chunk of source) yield String(chunk).toUpperCase()
}

routerAdd("GET", "/shout", async (e) => {
  const out = new PassThrough()
  const [, shouted] = await Promise.all([
    pipeline(Readable.from(["quiet ", "words"]), upperCase, out),
    text(out), // reads a stream to its end, as text
  ])
  return e.string(200, shouted)
})
```

```bash
curl http://127.0.0.1:8090/shout
# QUIET WORDS
```

`node:stream/consumers` also has `json`, `buffer` and `arrayBuffer`.

## Compress a value

For something that's already in memory, `zlib`'s plain functions are simpler than a stream:

```ts
// pb_hooks/pack.pb.ts
import { promisify } from "node:util"
import { gunzip, gzip } from "node:zlib"

const pack = promisify(gzip), unpack = promisify(gunzip)

routerAdd("GET", "/pack", async (e) => {
  const text = "the same words ".repeat(1000)
  const packed = await pack(text)
  const same = (await unpack(packed)).toString() === text
  return e.json(200, { before: text.length, smaller: packed.length < 200, same })
})
```

```bash
curl http://127.0.0.1:8090/pack
# {"before":15000,"smaller":true,"same":true}
```

`zlib` has gzip, deflate and Brotli. It has no Zstandard and no zip archives; for zip files, use an npm package such as
`fflate`.

## Web streams

`fetch` bodies, `Blob.stream()` and the web file system use web streams. `pipeThrough` adds a step, and
`new Response(stream)` reads one to the end:

```ts
// pb_hooks/webstream.pb.ts
routerAdd("GET", "/webstream", async (e) => {
  const small = new Blob(["hello ".repeat(100)]).stream().pipeThrough(new CompressionStream("gzip"))
  const back = small.pipeThrough(new DecompressionStream("gzip"))
  return e.json(200, { length: (await new Response(back).text()).length })
})
```

```bash
curl http://127.0.0.1:8090/webstream
# {"length":600}
```

`Readable.fromWeb(stream)` and `Readable.toWeb(stream)` convert between the two kinds.
