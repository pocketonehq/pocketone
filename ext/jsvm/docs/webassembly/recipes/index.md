---
title: Recipes
description: "WASM modules built on real libraries, each with page code that calls it: Markdown, HTML sanitizing, QR codes, thumbnails, diffs, CSV, EDIFACT and XML orders, and crypto."
---

# Recipes

What a module is good for is computing: turning one thing into another. Each recipe here is a module built on a library from another language, with page code that uses it. Every module is kept built in the repository and checked by the tests.

All of them are Rust: it has the most libraries that build for WASI as they are (see [Rust](../languages/rust.md)). Copy a module's `.pb.wasm` from its folder into your `pb_hooks/`, or build it from its source, and call it from your page code.

## Content

| Recipe | Library | Module | What it does |
|---|---|---|---|
| [Markdown to HTML](markdown.md) | pulldown-cmark | 258 KB | Renders a Markdown field to HTML when a record is saved. |
| [Sanitize HTML](sanitize-html.md) | ammonia | 803 KB | Cleans HTML users wrote, so it's safe to show. |
| [Text diffs](diff.md) | similar | 130 KB | Keeps a revision history of a text field as unified diffs. |

## Files and data

| Recipe | Library | Module | What it does |
|---|---|---|---|
| [Image thumbnails](thumbnail.md) | image | 448 KB | Makes a PNG thumbnail of each uploaded photo. |
| [QR codes](qrcode.md) | qrcode | 109 KB | Draws a QR code as SVG, for a ticket or a check-in link. |
| [CSV import](csv.md) | csv | 108 KB | Reads a CSV file, quoted fields and all, into records. |

## More examples

These answer questions people asked. Each is kept built beside its source.

### Orders from EDIFACT and XML

[`edifact-orders-rust`](../../../wasm/example/edifact-orders-rust/src/main.rs) reads an EDIFACT ORDERS message (raw text, as trading partners send it) into an order: parties, lines, prices and allowances, with the message's own counts checked. [`order-xml`](../../../wasm/example/order-xml/src/main.rs) reads the same order from XML into the same JSON. So one route takes either format and stores one shape:

```ts
// pb_pages/orders.ts: the raw message is the request body, as text: a string goes in as it is
const edifact = require(__hooks + "/edifact-orders-rust.pb.wasm")
const xml = require(__hooks + "/order-xml.pb.wasm")

export async function post(ctx: any) {
  const raw = toString(ctx.req.event.request.body)
  const program = raw.trimStart().startsWith("<") ? xml : edifact
  const order: { number: string; lines: object[] } = JSON.parse(program.run(raw))
  const record = new Record(ctx.app.findCollectionByNameOrId("orders"))
  record.load({ raw, number: order.number, lines: order.lines })
  ctx.app.save(record)
  return ctx.res.json(201, { id: record.id })
}
```

### Crypto in a module

[`waflows`](../../../wasm/example/waflows/src/main.rs) does what a WhatsApp Flows endpoint needs: RSA-OAEP to unwrap the request's key, and AES-GCM with WhatsApp's key and IV. Your page code keeps the JSON, the base64 and the HTTP; the module does only those three steps, with bytes as base64:

```ts
// each waflows function gives { data }: bytes as base64
const waflows = require(__hooks + "/waflows.pb.wasm")

const body = ctx.req.body() // in the endpoint's post handler
const { data: key } = waflows.runJSON({ privateKey, data: body.encrypted_aes_key }, "rsa-decrypt")
const { data: request } = waflows.runJSON({ key, iv: body.initial_vector, data: body.encrypted_flow_data }, "gcm-open")
// ... answer the request, then seal the answer with the flipped IV
const flipped = Buffer.from(body.initial_vector, "base64").map((b) => ~b).toString("base64")
const { data } = waflows.runJSON({ key, iv: flipped, data: Buffer.from(JSON.stringify(answer)).toString("base64") }, "gcm-seal")
```

[`crypto`](../../../wasm/example/crypto/main.go) (Go) is AES-256-GCM with a key your code passes in: `encrypt` takes `{key, text}`, `decrypt` takes `{key, data}`. The module can't keep the key or send it anywhere. Built with Go it's 4 MB: its first call compiles for about a second, and later calls take about 3 ms. Node's `crypto` does the same steps without a module; these show how to pass keys and bytes to one.

## Write your own

A recipe is a module like any other: a program that reads stdin and writes stdout. Pick the library first, then the language it's in, and check it builds for WASI: one that needs threads or sockets won't run. [Choosing a language](../languages/index.md) has the costs, and [Keeping state in JS](../state.md) covers modules that work on a series.
