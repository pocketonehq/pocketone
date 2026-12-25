---
title: Web and Node APIs
description: The web standards and Node.js modules built into PocketOne's JS engine, what each is for, and how to use them in hooks and pages.
---

# Web and Node APIs

Hooks and page code have the web standards you know from browsers and many of Node's built-in modules. You can use them
beside PocketBase's own API (`$app`, `$http`, `$os`), and npm packages that need them run.

## What's there

| To | Use |
|---|---|
| [Call another API](requests.md) | `fetch`, `FormData`, or Node's `http` and `https` |
| [Read and write files](files.md) | Node's `fs` and `path`, or the web file system |
| [Work through large data piece by piece](streams.md) | web streams, or Node's `stream` and `zlib` |
| [Hash, sign and encrypt](crypto.md) | Node's `crypto`, or `crypto.subtle` |
| [Remember a small value](storage.md) | `localStorage`, `sessionStorage` |
| [Keep a connection open](websockets.md) | `WebSocket` |
| [Compute for a long time](workers.md) | `Worker` |
| [Convert text, bytes and URLs](data.md) | `URL`, `TextDecoder`, `Buffer`, `Blob`, `structuredClone` |
| [Wait, cancel and signal](events.md) | timers, `AbortController`, `EventTarget`, Node's `events` |
| [Use a library from npm](npm.md) | `import` and `require()` |
| [Run code written in Rust, Go or C](webassembly/index.md) | `WebAssembly` |

## Globals and modules

Web standards are globals, so there's nothing to import. Node's modules you import, with or without `node:` in front:

```ts
// pb_hooks/checksum.pb.ts
import { createHash } from "node:crypto"

routerAdd("GET", "/checksum/{text}", (e) => {
  const text = decodeURIComponent(e.request.pathValue("text")) // a global
  return e.string(200, createHash("sha256").update(text).digest("hex")) // from a module
})
```

```bash
curl http://127.0.0.1:8090/checksum/hello
# 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
```

In a `.pb.js` hook file or a page, use `require()` instead:

```ts
const { createHash } = require("node:crypto")
```

Node's `Buffer`, `process`, `global` and `setImmediate` are globals too, as in Node.

## Web or Node?

Many jobs can be done both ways, such as `crypto.subtle` and `node:crypto`. Use whichever you know or whichever your
library expects. Data passes between them: `Readable.fromWeb` turns a web stream into a Node one, and a `Buffer` is a
`Uint8Array`.

PocketBase's own functions remain a good choice too. `$http.send` and `fetch` both call another server; `fetch` is what
npm packages use, and it can read an answer as it arrives.

## Waiting without holding up the app

Your app's JS runs one piece at a time, as in Node. How you call a function decides whether other requests can run
meanwhile:

- **Promises and callbacks let them run:** `await fetch(...)`, `await readFile(...)`, `pbkdf2(..., callback)`.
- **Names ending in `Sync` don't:** `readFileSync`, `gzipSync`, `scryptSync`. Use them at the top of a hook file, which
  runs once when the app starts, or for something tiny.
- **Computing in JS doesn't either.** Put work that computes for long in a [worker](workers.md).

## Limits

An app and its workers share one memory limit, 64 MiB by default, and what these APIs hold counts toward it. They can
also have at most 256 WebSockets, 256 files and 512 `fetch` answers open at once. An answer is open until you've read its body to
the end or cancelled it. [Memory and time limits](index.md#6-memory-and-time-limits) covers the rest.

[Node's modules](node-modules.md) lists every module, what's in it and what's missing.
