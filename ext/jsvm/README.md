---
owners: ["@benallfree"]
version: 0.3.1
title: "JSVM"
group: binary
summary: "PocketOne's JS engine: one QuickJS VM per app, real globals, async handlers, hard limits."
---

# JSVM

PocketOne's JS engine for `pb_hooks` and `pb_migrations`. It runs the same JS API as PocketBase (`$app`, `onX`,
`routerAdd`, `cronAdd`, `$http`, `$security`, ...) on QuickJS, with one VM per app:

- **Real globals.** Every hook file runs in the app's one global scope, so top-level helpers, constants and state are
  visible to every handler. No more `require()` inside each handler.
- **ES modules.** `*.pb.mjs` (and TypeScript `*.pb.ts`/`*.pb.mts`) hook files and modules use `import`/`export`,
  including top-level `await`; `*.pb.js` and `*.pb.cjs` stay scripts with `require()`. Both share the same module
  instances.
- **TypeScript.** `.ts`, `.mts` and `.cts` hooks, migrations and modules run directly (types stripped by esbuild,
  linked into the binary), with error positions in your `.ts` source.
- **Waiting lets other JS run.** While a handler waits in Go (a query, `$http.send`, `sleep`, a hook's `e.next()`), the
  app runs other requests and hooks, and each handler goes on as soon as its own call returns.
- **Async.** Handlers can be `async`. Every Go function has an `.async(...)` twin that returns a promise, so a handler
  can wait for several calls at once: `await $app.findRecordById.async("posts", id)`.
- **Timers.** `setTimeout`, `setInterval`, `clearTimeout`, `clearInterval` and `queueMicrotask`, as in browsers and
  Node.js. A timer set while serving a request is cleared once the request is answered or its client goes away.
- **npm packages.** The web's APIs (`fetch`, streams, `WebSocket`, `crypto.subtle`, `WebAssembly`) and Node's modules
  (`fs`, `crypto`, `http`, `stream`, `zlib`, ...) are built in, so many packages written for Node run unchanged.
- **Workers.** `new Worker(...)` runs JS on its own thread, for work that takes long to compute.
- **Cancellation.** Go contexts, as in PocketBase: `TimeoutContext` and `$app.withContext(ctx)`, plus `CancelContext`
  for stopping work for any other reason. A Go function that takes a `context.Context` gets one, and
  `fn.async(ctx, ...args)` rejects as soon as `ctx` ends.
- **Hard limits per app.** A memory cap (JS heap plus Go objects JS holds), a CPU and a wall-clock budget per task, and
  caps on queued tasks and async calls. A runaway script stops with an error; other apps in the process keep running.
- **Migrations load when they run.** A migration file is read only when it runs, up or down, and freed afterwards;
  applied files are never read again, so memory doesn't grow with migration history. While one runs, the memory cap
  is raised to `MigrationMemoryLimit` (512 MiB), so a large data import fits.
- **Real error positions.** Stack traces name `pb_hooks/<file>:<line>`.

Every PocketOne app runs on it: a standalone app or an instance on a multisite host, whatever the runtime. PocketBase's
own `plugins/jsvm` (goja) is for pure PocketBase compatibility only: `jsvm: goja` under `app:` in `pocketone.yaml` (or
`--jsvm goja`) runs a standalone app on it, with pages, `$mcp`, `$scopes`, `$bulkmail` and JS contracts off.

## Install

The engine is pure Go (QuickJS translated to Go by [modernc.org/libquickjs](https://pkg.go.dev/modernc.org/libquickjs),
the way PocketBase uses modernc.org/sqlite; PocketOne uses a renamed copy, [pocketone.dev/quickjs](https://github.com/pocketonehq/quickjs)), so it needs no cgo: `CGO_ENABLED=0` builds and cross-compiles work as with
stock PocketBase. In your own Go build, register it where you'd register `plugins/jsvm`:

```go
jsvm.MustRegister(app, jsvm.Config{HooksDir: "pb_hooks", MigrationsDir: "pb_migrations"})
```

The module is `pocketone.dev/ext/jsvm`.

## Configure

`Config` takes PocketBase's jsvm fields (`HooksDir`, `HooksWatch`, `HooksFilesPattern`, `MigrationsDir`,
`MigrationsFilesPattern`, `TypesDir`; `HooksPoolSize` is accepted and ignored) plus:

- `OnInit func(rt js.Runtime)`: add globals after everything else is set up.
- `MigrationMemoryLimit`: the VM's memory limit while a migration file loads and runs (default 512 MiB). Migration
  files are evaluated only when they run, not at every start: one already applied is never parsed again. A file with
  no `migrate()` call, and an ES module (`.mjs`, `.mts`), is still evaluated at start.
- `VM`: the limits. The defaults here are for a host that runs several owners' apps in one process. For an app that is
  alone in its process, `jsvm.VMConfig{}.OrNoLimits()` turns off the time, memory and recursion limits you leave at 0, or
  set one to `jsvm.NoLimit`; `standard.Set.Register`, which the `pocketone` binary uses, does this. `MemoryLimit` (JS heap plus the Go objects JS holds, default 64 MiB), `TaskBudget` (JS time per
  stretch, default 5 s), `TaskWall` (wall time per stretch, sync Go calls included, default 30 s), `AwaitLimit` (a
  whole async handler, awaits included, default 15 min), `WaitTimeout` (a handler's synchronous part, queue wait
  included, default 30 s), `QueueSize` (calls waiting to start, default 1024), `MaxAsync` (`.async` calls in flight,
  default 256; `e.next.async()` doesn't count), `MaxTimers` (timers pending at once, default 1024), `MaxSleep` (the
  longest `sleep()`, default 10 s), `StackSize` (how deep JS calls may nest, default 5,000; `NoLimit` is 40,000). Each call waiting
  in Go counts 24 KiB toward `MemoryLimit`, plus 8 KiB for each JS function call it waits inside beyond the first few;
  when it's full, the next call that would wait throws and those already waiting go on. A stretch is the JS between two `await`s, so time spent awaiting an `.async` call counts only toward
  `AwaitLimit`. Time in a hook event's `next()` or `next.async()` counts toward none of them, since it lasts as long as
  the request does. Past `AwaitLimit`, or when the HTTP request a
  handler serves ends (the client went away), the call fails and the handler stops at its next `await`: async calls it
  started are cancelled, except for work another request also waits for. A detached promise outlives its handler. A handler that called
  `e.next()` or `e.next.async()` isn't stopped when the client goes away, so the code after it always runs. If the client
  left before that call, the call throws. A timer belongs to
  the call that set it: each run is a task of its own (its own `TaskBudget` and `TaskWall`), it's cleared when that
  call is given up, and for a request also when the request is answered (a callback that is running then finishes first, for up to
  `WaitTimeout`). Timers set at the top of a file run until
  cleared. The `pocketone`
  binary sets `memory`, `task_time`, `task_wall` and `await_time` in `pocketone.yaml`'s `app: js_limits:`
  ([QuickJS hooks](docs/index.md#6-memory-and-time-limits)).
  Array methods that walk every index (`join`, `indexOf`, `slice`, `forEach`, `concat`, `flat`, ...) and arrays passed
  to Go throw a `RangeError` past `MemoryLimit / 16` elements: QuickJS doesn't check `TaskBudget` inside those loops,
  and a sparse array (`new Array(1e9)`) or array-like costs no memory, so the cap is what stops them. No dense array
  that long fits in `MemoryLimit`.
- `QuickJS`: `Settings{Strict: &off}` runs hook files without strict mode
  ([Hook files run in strict mode](docs/goja.md#hook-files-run-in-strict-mode)). The `pocketone` binary reads it from
  `pocketone.yaml`'s `quickjs: { strict: false }`, and Pocker from an instance's `extensions.quickjs`.
- `Extensions`: values that extend it (below).

## Use

Write hooks and migrations as in PocketBase's [JS docs](https://pocketbase.io/docs/js-overview/); PocketBase's hook files run
unchanged, with [a few exceptions](docs/goja.md). What's new:

```js
// pb_hooks/main.pb.js
const cache = new Map()

routerAdd("GET", "/post/{slug}", async (e) => {
	const slug = e.request.pathValue("slug")
	if (!cache.has(slug)) {
		cache.set(slug, await e.app.findFirstRecordByData.async("posts", "slug", slug))
	}
	return e.json(200, cache.get(slug))
})
```

- Hook files run before the app opens its database, as in PocketBase, so a `$app` query at a file's top level fails.
  Read data in `onBootstrap` after `e.next()`, or in a handler:

  ```js
  let users = null
  onBootstrap((e) => {
  	e.next()
  	users = e.app.findCollectionByNameOrId("users")
  })
  ```
- Globals live as long as the app's VM. A restart or a hooks reload starts a fresh one, so keep durable data in the
  database. A call that runs out of memory fails, and the VM goes on with its globals.
- After an `await`, other requests may have run, but `$app` is still the handler's own (the transaction's, in a
  transaction), as `e.app` is. Work the handler leaves behind when it returns gets the app's `$app`. Keep transactions
  short across `await`s (they hold SQLite's write lock).
- In a `$app.runInTransaction((txApp) => ...)` callback, `$app` is the app outside the transaction, as in PocketBase, and
  PocketOne's own calls (`$kv`, `$bulkmail.send`) are part of the transaction. A plain `$app.save()` there, which would
  wait for the transaction forever, throws; use `txApp.save()`. `$app.save.async()` and SQL written through `$app.db()`
  aren't checked and still wait.
- Requests can share a promise (`cache ??= load()`). If the client whose request started the work leaves, the work goes
  on for the others that wait for it. If none does, it stops at its next `await` and goes on when a later request awaits
  the promise. A shared promise that waits for a `setTimeout` is the exception: the timer goes with the request that set
  it, so use `sleep.async()` there.
- Other requests run while a call waits, with or without `.async`: under load, a plain `sleep(100)` keeps pace with
  `await sleep.async(100)` ([benchmark](docs/index.md#how-it-performs)). `.async` takes less memory for each waiting
  call and lets one handler wait for several things at once.
- Web standard globals and Node's built-in modules are there ([below](#web-standards-and-nodes-modules)).

### Cancelling Go calls

A Go function whose first parameter is a `context.Context` gets one from the engine; JS passes only the other
arguments (or a Go context of its own, such as `e.request.context()`, first). The context is cancelled when the
request or hook the call runs for is given up (its client went away, `AwaitLimit` passed) and when the VM closes,
so abandoned work stops instead of running on. Answering the request doesn't cancel it: background work keeps going.

To stop a call early, pass it a Go context of your own as its first argument. `new TimeoutContext(seconds, [parent])`
ends after a time; `new CancelContext([parent])` ends when you call `ctx.cancel([reason])`, for any other reason (a
user pressed stop, another request said so). Make one the other's parent to stop at whichever comes first:

```js
// a model call that gives up after a minute, even in background work after the response was sent
const ctx = new TimeoutContext(60)
try {
	const reply = await callModel.async(ctx, prompt)
} finally {
	ctx.cancel() // frees its timer
}

// stop it yourself, or after a minute, whichever comes first
const stop = new CancelContext()
const either = new TimeoutContext(60, stop)
// elsewhere: stop.cancel("the user pressed stop")
```

When the context ends, the promise rejects at once with its cause (`context deadline exceeded`, `context canceled`,
or `context canceled: <reason>`), and the Go function's context is cancelled with it. The context also ends
when the request is given up or the VM closes. A `TimeoutContext` runs on a Go timer, so it keeps working after the
request is answered, where `setTimeout` is refused.

App methods take no context argument: call them through `$app.withContext(ctx)`, a copy of `$app` whose queries use
`ctx` (`await $app.withContext(ctx).findRecordById.async("articles", id)`). A Go function that takes no context
can't be stopped; give it one if it should be.

### Modules: import and require

Name a file for what it is: `.mjs` is an ES module, `.cjs` is CommonJS. A plain `.js` file is CommonJS, as in
PocketBase (inside `node_modules`, Node's rule applies: `"type": "module"` in the package's
`package.json` makes its `.js` files ES modules). TypeScript is written as ES modules, so `.ts` and `.mts` are ES
modules and `.cts` is the CommonJS exception.

| File | Runs as | Shares through |
|---|---|---|
| `pb_hooks/*.pb.mjs`, `*.pb.ts`, `*.pb.mts` | ES module: `import`, `export`, top-level `await`, `import.meta` | `export` / `import`; its top-level names are private |
| `pb_hooks/*.pb.js`, `*.pb.cjs`, `*.pb.cts` | strict-mode script (unless `quickjs: { strict: false }`) in the app's one global scope, with `require()` | globals |
| `pb_migrations/*.mjs`, `*.ts`, `*.mts` | ES module | each migration has its own scope either way |
| `pb_migrations/*.js`, `*.cjs`, `*.cts` | script in its own function scope | |

All of them run in the app's one VM: scripts and modules share the global object (a module can read a script's
globals) and one instance of every module.

```js
// pb_hooks/lib/store.mjs
export const state = { hits: 0 }
export const bump = () => ++state.hits

// pb_hooks/main.pb.mjs
import { bump } from "./lib/store.mjs"
import legacy from "./lib/legacy.cjs"      // CommonJS: module.exports is the default export
import { hello } from "some-package"       // node_modules, CommonJS or ES
const { greeting } = await import("./lib/greeting.mjs")      // top-level await: done before the app serves

routerAdd("GET", "/hit", (e) => e.json(200, { hits: bump() }))
```

- `import` and `require()` resolve the same way: relative paths (`.js`, `.mjs`, `.cjs`, `.json` and `index.*`
  tried in turn), then `node_modules` packages by `package.json` `exports` (the `import` or `require` condition) or
  `main`.
- A module loads once per app, however many files import or require it, so its state is shared by every request.
  Importing a CommonJS module gives its `module.exports` as the default export, its keys as named exports, and the same
  instance `require()` returns. A request that needs a module another one is still loading waits for it. A CommonJS
  module that throws while it loads is loaded anew by the next `require()`, as in Node.
- `require()` of an ES module returns its namespace (the same instance `import` gives), as in Node 22, as long as the
  module has no top-level `await`; for one that does, use `await import("./lib/x.mjs")`.
- A `.wasm` file loads by its full name. A WASI program gives `run` and `runJSON`, which run it with an input and return
  what it prints, and `module`, the compiled `WebAssembly.Module`. Any other file gives what it exports, as in Node
  ([WebAssembly](docs/webassembly/index.md)).

### Web standards and Node's modules

[Web and Node APIs](docs/web-apis.md) has examples of the common ones.

Globals, as in browsers and Node:

| For | Globals |
|---|---|
| Requests | `fetch`, `Headers`, `Request`, `Response`, `FormData`, `WebSocket`, `AbortController`, `AbortSignal` |
| Data | `Blob`, `File`, `ReadableStream`, `WritableStream`, `TransformStream`, `CompressionStream`, `DecompressionStream`, `TextEncoder`, `TextDecoder` and their streams, `atob`, `btoa`, `structuredClone`, `URL`, `URLSearchParams` |
| Cryptography | `crypto.subtle`, `crypto.getRandomValues`, `crypto.randomUUID` |
| Other threads | `Worker`, `MessageChannel`, `MessagePort` ([Workers](docs/workers.md)) |
| WebAssembly | `WebAssembly` ([WebAssembly](docs/webassembly/index.md)) |
| Files | `navigator.storage.getDirectory()`, the web file system |
| Text under keys | `localStorage`, kept in the app's [key-value store](../kv/README.md); `sessionStorage`, kept in memory until the app stops or its hooks reload |
| The rest | `Event`, `EventTarget`, `CustomEvent`, `DOMException`, `performance`, `navigator.userAgent`, `self`, and Node's `Buffer`, `process`, `global` and `setImmediate` |

A hook file can declare its own variable by any of these names.

In a browser, `localStorage` and `sessionStorage` belong to one visitor. Here every visitor shares them, so don't keep one
user's data in them. Workers have neither. `localStorage`:

- keeps an item as the value `localStorage/<key>` in whatever provides [`kv/v1`](../contracts/kv/v1/README.md), so its
  items are in the app's backups. With the [Key-Value Store](../kv/README.md), an item holds up to 1 MiB of text; a larger
  one throws a `QuotaExceededError`.
- throws when the app has no key-value store, and at the top level of a hook file, which runs before the database is
  open. Use it in a hook, a route or a job.
- is part of the transaction it's used in: a hook's, or a `$app.runInTransaction` callback's. If that rolls back, so do
  its changes.

Built-in modules, by `import` or `require()`, as `fs` or `node:fs`:

| Module | What's there |
|---|---|
| `fs`, `fs/promises` | files, folders, links and permissions, open files, `createReadStream` and `createWriteStream`, in blocking, callback and promise forms. No watching, no `chown` |
| `crypto` | hashes, HMAC, random values, `pbkdf2`, `scrypt`, `hkdf`, AES (CBC, CTR, ECB, GCM) and ChaCha20-Poly1305, keys and signatures (RSA, ECDSA, Ed25519), ECDH and X25519 |
| `http`, `https` | `request` and `get`. No servers: use `routerAdd` |
| `stream`, `stream/promises`, `stream/consumers`, `stream/web`, `zlib` | as in Node; `zlib` has gzip, deflate and Brotli, no Zstandard |
| `wasi` | runs WASI programs, with a `WASI.run` of PocketOne's own |
| `path`, `util`, `events`, `url`, `assert`, `querystring`, `string_decoder`, `punycode`, `buffer`, `os`, `timers`, `perf_hooks`, `module` | as in Node |

```js
import { createReadStream } from "node:fs"
import { createHash } from "node:crypto"
import { pipeline } from "node:stream/promises"
import path from "node:path"

routerAdd("GET", "/sum/{name}", async (e) => {
  const hash = createHash("sha256")
  await pipeline(createReadStream(`${__hooks}/../files/${path.basename(e.request.pathValue("name"))}`), hash)
  return e.string(200, hash.digest("hex"))
})
```

- Node's other modules (`net`, `tls`, `dns`, `child_process`, `worker_threads`, ...) load, so a package that only
  mentions one works. Using one throws an error with its name: `http.createServer isn't available in PocketOne`.
  `process.exit` throws too.
- A built-in module comes before an npm package of the same name, as in Node. `require("events/")`, with a slash, loads
  the package.
- Relative paths in `fs` start from the folder the app was started in; `__hooks` is the hooks folder. Under the sandbox
  extension, `fs` reaches only the app's folder.
- The blocking forms (`readFileSync`) hold up the app's other requests while they run; the promise and callback forms
  don't.
- `fetch`, `http`, `https` and `WebSocket` go out as `$http.send` does, so the sandbox extension's network rules apply
  to them. A request belongs to the call that made it, and ends when that call is given up. An app and its
  workers can have 256 WebSockets, 256 files and 512 responses open at once; a response is open until its body is read
  to the end or cancelled. A WebSocket opened at the top of a hook file stays open.
- `http.request` refuses what PocketOne can't do for it (an agent for a proxy, `createConnection`, `socketPath`, TLS
  options of its own, `rejectUnauthorized: false`) with an error that names the option.
- RSA keys are 1024 to 4096 bits, with the usual exponent, 65537. The curve secp256k1 and classic Diffie-Hellman aren't
  there.
- The web file system keeps its files in `pb_data/opfs`, so they're in the app's backups. The app and its workers share
  it. As in browsers, `createSyncAccessHandle()` works only in a worker.
- One `scrypt` call may use as much memory as the app's `MemoryLimit` and go through 1 GB in all
  (`N * r * p * 128`); above that it throws. An app's `pbkdf2`, `scrypt` and `hkdf` calls with a callback run one at a
  time. The `Sync` forms hold up its other requests, so use the callback forms in a sign-in route.
- Each one loads when it's first used, so an app that uses none pays about 70 KB of memory and 1 ms at start. The
  first `fetch` takes 0.4 MB and 5 ms, Node's streams 0.8 MB and 14 ms.

### TypeScript

`.ts`, `.mts` and `.cts` files run as they are: esbuild strips the types when the file loads, and each file's source
map is kept, so an error names `pb_hooks/main.pb.mts:12:5` in your source, not in the stripped code.

- There's no type checking at runtime. Check with `tsc --noEmit` or your editor; `types.d.ts` and `tsconfig.json`
  in the project root type the whole JS API.
- Imports may name the compiled file, as TypeScript's `NodeNext` style does: `import { add } from "./math.js"` loads
  `math.ts` when there's no `math.js`.
- `import type` and other type-only imports disappear, so a `*.pb.cts` script can use them and stay a script.
- A `.cts` module may still be written with `import`/`export`; it's turned into CommonJS.

### Types

When the app starts, `types.d.ts` in the project root (the folder holding `pb_hooks`, next to `pb_data` and
`pocketone.yaml`) gets the declarations of the whole JS API, for your editor and `tsc`:

- PocketBase's API generated from PocketOne's core (its extra hooks included), by PocketBase's own generator.
- What this engine adds ([`pocketone.d.ts`](pocketone.d.ts)): `.async` on every Go function, fully typed
  (`await $app.findRecordById.async(...)` is a `Promise<core.Record>`, and a `context.Context` first parameter is
  optional), `CancelContext`, `require`, `console`, `import.meta`, the web standard globals and Node's modules. You
  don't need `@types/node`; with it installed, both work together.
- Each extension's own API, for the extensions on in that app (`$mcp`, `$scopes`, `$bulkmail`, `onContracts` and
  the contracts' action hooks).

Beside it, the app writes a `tsconfig.json` when the folder has none, so your editor and `tsc --noEmit` work right
away. It's yours from then on: the app never overwrites it.

```json
{
  "compilerOptions": {
    "target": "ES2022",
    "module": "ESNext",
    "moduleResolution": "Bundler",
    "lib": ["ES2022"],
    "strict": true,
    "noEmit": true,
    "allowImportingTsExtensions": true,
    "skipLibCheck": true
  },
  "include": ["types.d.ts", "pb_hooks/**/*", "pb_migrations/**/*", "pb_pages/**/*"]
}
```

`skipLibCheck` skips two type errors inside PocketBase's own generated declarations. Commit both files: a fresh
checkout is then typed before the app first runs, and a diff in `types.d.ts` shows what an upgrade or a new extension
changed in the JS API. Empty hook files get a `/// <reference path="../types.d.ts" />` line.

`Config.TypesDir` puts both somewhere else. With hooks embedded in the binary ([Bundle](/docs/extensions/bundle)) and
no `TypesDir`, neither is written. In a PocketOne checkout,
`go generate` in `ext/jsvm` regenerates the declarations after a core change (the `TestTypes` tests fail until you
do).

## Integrations

Extensions plug in through `Config.Extensions` with the engine-neutral types in
[`ext/extkit/js`](../extkit/js/js.go). A value implements any of:

- `OnInit(rt)`: set up the VM. `BindJS(app, rt)`: expose a Go API. `TypeScript()`: declare it for editors and
  `tsc` (appended to `types.d.ts`). `FilterTypes(decl)`: change the finished declarations (the sandbox
  declares what it hides `never`).
- `OnCall(rt)`: wrap every handler call; an error refuses it.
- `HTTPClient(rt)`: the client `$http.send`, `fetch`, `http` and `WebSocket` use.
- `FileSystem(rt)`: the files Node's `fs` and the web file system reach. An app with one shares its host, so `os` and `process` give no
  details of the machine.
- `HookFiles`, `MigrationFiles`, `Modules`: hooks, migrations and `require()` modules from somewhere other than disk.
- `OnLoad(rt, root, file, content)`: wrap loading each hook file.

`js.Run(app, fn)` runs Go code on the app's VM; a `js.Func` kept from JS can be called from any goroutine.

**Transactions.** The context the engine gives a Go function also carries the transaction the calling JS runs in: a
`$app.runInTransaction` callback's, a hook's or a migration's. Read and write the database through `extkit.AppFor`, and
your calls are part of it, with nothing to pass from JS:

```go
n.Set("log", js.Blocking{Funcs: func(ctx context.Context, note string) error {
	return save(extkit.AppFor(ctx, app), note) // the transaction's app, or app outside one
}})
```

It holds for the length of the call: background work uses `app`. Don't join a call that talks to another service, which a
rollback can't undo and which would hold the write lock while it waits.

To make your extension's calls cancellable, give the Go function a `ctx context.Context` first parameter. JS passes
the other arguments and the engine fills in the context, which is cancelled when the request is given up.

In PocketBase's JS API, a context comes with the object you call: `$app.withContext(ctx)` returns a copy of `$app`
whose every call uses `ctx`, and `$app.context()` returns it. An extension API that page code can set a time limit on
or cancel follows the same convention, with `withContext(ctx)` and `context()`, so page code writes
`$mine.withContext(deadline).completeAsync(...)`. [`$llm`](../llm/README.md) works this
way:

```js
// Go: n.Set("call", func(ctx context.Context, kind, op, opts string) (string, error) { ... })
const build = (ctx) => {
  const callAsync = async (kind, op, o) => {
    const s = JSON.stringify(o ?? {})
    return JSON.parse(await (ctx == null ? n.call.async(kind, op, s) : n.call.async(ctx, kind, op, s)))
  }
  return Object.freeze({
    withContext: (c) => build(c),
    context: () => ctx ?? n.background, // n.background: context.Background(), as an unbound $app.context()
    completeAsync: (o) => callAsync("text", "complete", o),
  })
}
globalThis.$mine = build(null)
```

The same function called without `.async` gets the handler's context, so one Go function serves both. Under goja
(`jsvm: goja`), JS must pass the context itself, and `CancelContext` doesn't exist.

[Bundle](../bundle/README.md) uses these to serve hooks and migrations embedded in the binary.

## Example

```go
// Command example serves example/pb_hooks with the jsvm extension: one QuickJS VM for the app, so the hook file's
// top-level helpers and state are visible to every handler.
//
//	cd example && go run . serve
//	curl http://127.0.0.1:8090/hello/world
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/jsvm"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app)
	jsvm.MustRegister(app, jsvm.Config{HooksDir: "pb_hooks", MigrationsDir: "pb_migrations"})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## How it works

- Each app has one VM, and one goroutine at a time has its turn. A hook or route runs its JS on the goroutine that
  called it, with a QuickJS stack of its own (`turn.go`). A Go call that may wait gives the turn up and takes it back
  when it returns, so handlers wait side by side and finish in any order. Calls under way go before new ones.
- Which Go calls give up the turn: PocketBase's own that do I/O (`VM.Blocking`), a hook event's `next()`, and an
  extension's functions wrapped in `js.Blocking`. An extension function that saves records, sends something or waits
  must be wrapped, and must not touch the VM; one left unwrapped holds up the app's other JS until it returns.
- The code after an `await`, and a `then()` callback, run as part of the call they were written in, whichever call's work
  settled the promise (`continuations.go`).
- Go values cross live through two QuickJS classes: `GoObject` (property get/set/has/keys go to Go by reflection, with
  PocketBase's JS names) and `GoFunc` (calls go to Go). Each holds a handle into the VM's table; QuickJS's refcounting
  frees it as soon as JS drops it.
- Memory: QuickJS caps its own heap. Go objects JS holds are charged to the same budget: a per-type estimate, and a
  reachability walk for fresh results of Go calls.
- QuickJS is [pocketone.dev/quickjs](https://github.com/pocketonehq/quickjs), Bellard's QuickJS translated to Go by
  [modernc.org/libquickjs](https://pkg.go.dev/modernc.org/libquickjs), so there is no cgo. The copy differs only in
  package names: it carries its own libc, so SQLite keeps the exact libc version it needs. On one thread it's about twice
  as fast as goja ([How it performs](docs/index.md#how-it-performs)). Deep recursion stops at `VM.StackSize` (QuickJS stack
  slots, about one per call; default 5000) with "InternalError: stack overflow". Hooks that run inside one another (a hook
  that saves a record of its own collection) share that depth and stop after about 450 levels.
- Benchmarks and the red team (27 attacks against 50 VMs in one process) are in the package's tests
  (`ASYNCVM_BENCH=1`, `ASYNCVM_REDTEAM=1`).

## License

MIT
