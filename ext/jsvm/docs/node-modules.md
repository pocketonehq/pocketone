---
title: Node's modules
description: Every Node.js built-in module and web standard global in PocketOne's JS engine, what each has and what's missing.
---

# Node's modules

Import these by name, with or without `node:`. They follow Node 22. [Web and Node APIs](web-apis.md) has a page of
examples for each kind.

## Built in

| Module | What's there |
|---|---|
| `assert`, `assert/strict` | All of it |
| `buffer` | `Buffer`, `Blob`, `File`, `atob`, `btoa`, `isUtf8`, `isAscii`, `transcode` |
| `crypto` | Hashes, HMAC, random values, `pbkdf2`, `scrypt`, `hkdf`, ciphers, keys, signatures, ECDH ([Cryptography](crypto.md)) |
| `events` | `EventEmitter`, `once`, `on` and the rest |
| `fs`, `fs/promises` | Files, folders, links, permissions, open files, `createReadStream`, `createWriteStream`, `cp`, `openAsBlob` ([Files](files.md)). No `watch` or `chown` |
| `http`, `https` | `request`, `get`, `Agent`, `STATUS_CODES`. No servers |
| `module` | `createRequire`, `builtinModules`, `isBuiltin` |
| `os` | `platform`, `tmpdir`, `homedir`, `hostname`, `cpus`, `EOL` and the rest |
| `path` | All of it, with `path.posix` and `path.win32` |
| `perf_hooks` | `performance.now()` and `timeOrigin` |
| `process` | `env`, `argv`, `platform`, `version`, `cwd`, `nextTick`, `hrtime`, `uptime`, `memoryUsage`, `stdout`, `stderr` |
| `punycode`, `querystring`, `string_decoder` | All of it |
| `stream`, `stream/promises`, `stream/consumers`, `stream/web` | All of it ([Streams](streams.md)) |
| `timers`, `timers/promises` | All of it |
| `url` | `URL`, `fileURLToPath`, `pathToFileURL`, and the older `parse` and `format` |
| `util` | `promisify`, `inspect`, `format`, `isDeepStrictEqual`, `styleText`, `types` and more. No `parseArgs` |
| `wasi` | Runs WASI programs, with a `WASI.run` of PocketOne's own ([WebAssembly](webassembly/index.md#more-control)) |
| `zlib` | gzip, deflate and Brotli, as functions and streams. No Zstandard |

## There in name only

These load, so a package that mentions one works, and throw an error with their name when something in them is used:
`async_hooks`, `child_process`, `cluster`, `dgram`, `dns`, `http2`, `inspector`, `net`, `readline`, `repl`, `tls`, `v8`,
`vm`, `worker_threads`.

| In place of | Use |
|---|---|
| `http.createServer` | `routerAdd`, or [Pages](/docs/pages) |
| `worker_threads` | [`Worker`](workers.md) |
| `child_process` | `$os.cmd` |
| `process.exit` | Nothing: it throws, since other requests are running in the same process |

## Web standard globals

| For | Globals |
|---|---|
| [Requests](requests.md) | `fetch`, `Headers`, `Request`, `Response`, `FormData` |
| [WebSockets](websockets.md) | `WebSocket`, `MessageEvent`, `CloseEvent` |
| [Streams](streams.md) | `ReadableStream`, `WritableStream`, `TransformStream`, `CompressionStream`, `DecompressionStream`, `TextEncoderStream`, `TextDecoderStream` |
| [Text, bytes and URLs](data.md) | `URL`, `URLSearchParams`, `TextEncoder`, `TextDecoder`, `atob`, `btoa`, `Blob`, `File`, `structuredClone` |
| [Cryptography](crypto.md) | `crypto.subtle`, `crypto.getRandomValues`, `crypto.randomUUID` |
| [Storage](storage.md) | `localStorage`, `sessionStorage`, `navigator.storage` |
| [Workers](workers.md) | `Worker`, `MessageChannel`, `MessagePort` |
| [Timers, cancelling and events](events.md) | `setTimeout`, `setInterval`, `queueMicrotask`, `AbortController`, `AbortSignal`, `Event`, `EventTarget`, `CustomEvent` |
| [WebAssembly](webassembly/index.md) | `WebAssembly` |
| The rest | `performance`, `navigator.userAgent`, `DOMException`, `self`, `console` |

There's no `window`, `document` or anything else that belongs to a page in a browser.

A hook file can declare its own variable by any of these names.

## What they cost

Each one loads when it's first used. An app that uses none pays about 70 KB of memory and 1 ms at start. The first
`fetch` takes 0.4 MB and 5 ms, and Node's streams 0.8 MB and 14 ms.
