---
title: Text, bytes and URLs
description: Build and read URLs, convert between text, bytes, base64 and hex, decode old text encodings, and copy values in PocketOne hooks.
---

# Text, bytes and URLs

## URLs

`URL` reads and builds addresses, and takes care of escaping:

```ts
// pb_hooks/urls.pb.ts
routerAdd("GET", "/search-link", (e) => {
  const url = new URL("https://example.com/search?page=2")
  url.searchParams.set("q", "tea & biscuits")
  url.searchParams.delete("page")
  return e.json(200, { link: url.href, host: url.host })
})
```

```bash
curl http://127.0.0.1:8090/search-link
# {"link":"https://example.com/search?q=tea+%26+biscuits","host":"example.com"}
```

`new URL(text)` throws when the text isn't an address. `URL.canParse(text)` checks first, for an address a visitor
typed. `new URLSearchParams(text)` reads a query string or a plain form body.

## Text and bytes

Bytes are a `Uint8Array`. Node's `Buffer` is one too, with conversions built in:

| From | To | |
|---|---|---|
| Text | bytes | `Buffer.from(text)` or `new TextEncoder().encode(text)` |
| Bytes | text | `buffer.toString()` or `new TextDecoder().decode(bytes)` |
| Bytes | base64 | `Buffer.from(bytes).toString("base64")` |
| Base64 | bytes | `Buffer.from(text, "base64")` |
| Bytes | hex | `Buffer.from(bytes).toString("hex")` |
| A request's body | text | `toString(e.request.body)` |
| A request's body | bytes | `new Uint8Array(toBytes(e.request.body))` |

`"base64url"` in place of `"base64"` is the kind that's safe in a link. `atob` and `btoa` only handle characters up to
`ÿ`, so use `Buffer` for text people wrote:

```ts
// pb_hooks/encode.pb.ts
routerAdd("GET", "/encode", (e) => {
  const encoded = Buffer.from("crème brûlée 🍮").toString("base64url")
  return e.json(200, { encoded, back: Buffer.from(encoded, "base64url").toString() })
})
```

```bash
curl http://127.0.0.1:8090/encode
# {"encoded":"Y3LDqG1lIGJyw7tsw6llIPCfja4","back":"crème brûlée 🍮"}
```

## Files from older systems

`TextDecoder` reads more than UTF-8. A CSV from an old Windows program is often `windows-1252`:

```ts
// pb_hooks/old-text.pb.ts
routerAdd("GET", "/old-text", (e) => {
  const bytes = new Uint8Array([0x63, 0x61, 0x66, 0xe9]) // "café" as Windows wrote it
  return e.string(200, new TextDecoder("windows-1252").decode(bytes))
})
```

```bash
curl http://127.0.0.1:8090/old-text
# café
```

Text always goes out as UTF-8. To write another encoding, use the `iconv-lite` package.

## Blobs and files

A `Blob` is a piece of data with a type, and a `File` is one with a name. `fetch` takes and gives them:

```ts
const report = new File(["a,b\n1,2\n"], "report.csv", { type: "text/csv" })
report.size // 8
await report.text() // or .arrayBuffer(), .bytes(), .stream()
```

These are the web's. A record's file field takes PocketBase's own files: see [Save a download in a
record](requests.md#save-a-download-in-a-record).

## Copies

`structuredClone(value)` copies an object and everything in it, dates, maps and typed arrays included, where
`JSON.parse(JSON.stringify(value))` would turn a date into text. It can't copy a record or a function.

## Look inside a value

`util.inspect` prints any value for a log, as `console.log` does, with as much depth as you ask for:

```ts
// pb_hooks/inspect.pb.ts
import { inspect } from "node:util"

routerAdd("GET", "/inspect", (e) => {
  const value = { when: new Date(0), tags: new Set(["a"]), deep: { x: { y: { z: 1 } } } }
  return e.string(200, inspect(value, { depth: null }))
})
```

```bash
curl http://127.0.0.1:8090/inspect
# {
#   when: 1970-01-01T00:00:00.000Z,
#   tags: Set(1) { 'a' },
#   deep: { x: { y: { z: 1 } } }
# }
```
