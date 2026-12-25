---
title: npm packages
description: Install npm packages next to pb_hooks and import them in PocketOne hooks and pages, which packages run, and what to do when one doesn't.
---

# npm packages

Install a package in your app's folder, next to `pb_hooks`:

```bash
npm install csv-parse
```

Then import it by name:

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

There's no build step. ES modules and CommonJS packages both work, with `import` or `require()`. `pocketone deploy`
uploads the packages your `package.json` lists.

## Which packages run

A package runs when it needs only JavaScript, the web standards and the [Node modules PocketOne has](node-modules.md).
PocketOne's own tests run these:

| For | Packages |
|---|---|
| APIs and HTTP | `openai`, `axios`, `node-fetch`, `form-data` |
| Tokens and ids | `jose`, `jsonwebtoken`, `uuid`, `nanoid` |
| Text and data | `csv-parse`, `js-yaml`, `xml2js`, `gray-matter`, `markdown-it`, `iconv-lite`, `mime-types`, `joi` |
| Documents and databases | `pdfkit`, `sql.js`, `@sqlite.org/sqlite-wasm` |
| Other | `hash-wasm`, `yoga-layout`, `comlink` |

These kinds don't run:

- **Database drivers and others that open raw connections,** such as `pg`, `mysql2` and `ioredis`. They need Node's
  `net` or `tls`. Many services also have an HTTP API you can call with `fetch`.
- **Packages with native code,** such as `sharp`, `bcrypt` and `better-sqlite3`. Look for one built with
  WebAssembly, or write the step as a [WebAssembly program](webassembly/index.md).
- **Servers,** such as `express`. Use `routerAdd` or [Pages](/docs/pages).
- **Ones that run other programs or need a browser page,** such as `puppeteer`.

## When one doesn't work

Node modules PocketOne doesn't have still load, so a package that only mentions one works. The error comes when it uses
one, and names what's missing: `http.createServer isn't available in PocketOne`.

Things to try:

- **Look for a build for browsers or edge runtimes.** It uses `fetch` and `crypto.subtle` in place of Node's network
  modules.
- **Import only the part you need,** such as `csv-parse/sync`.
- **Bundle it** with a tool like esbuild, if it relies on a bundler to load.

A package that computes for long belongs in a [worker](workers.md), which can import packages too.

## Memory

Each package loads once per app, when a file first imports it, and its code and data count toward the app's
[memory limit](index.md#6-memory-and-time-limits) if it has one.
`import()` loads one only when it's needed:

```ts
// pb_hooks/lib/invoice.ts
export async function invoice() {
  const { default: PDFDocument } = await import("pdfkit") // loaded by the first invoice
  return new PDFDocument()
}
```

## Names that clash

A Node module wins over a package with the same name, as in Node. For the `events` package from npm, write
`require("events/")` with a slash.
