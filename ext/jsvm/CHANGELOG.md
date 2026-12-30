# JSVM changelog

Changes to `ext/jsvm`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).
Sections named after a PocketOne release are from before extensions had versions of their own.

## Unreleased

## 0.3.2 (2026-12-30)

### Added

- `$inflector`, PocketBase v0.44's string helpers: `ucFirst`, `sentenize`, `snakecase`, `camelize`, `singularize` and `slugify(str, delimiter)`.

## 0.3.1 (2026-12-29)

### Added

- In Go, `jsvm.Settings.CheckSyntax` parses the hook and migration files an app loads at start, without running them, and reports the ones with a syntax error. `pocketone check` uses it.
- In Go, an extension that hides fields from JS can let JS set one to `null` and nothing else (`js.Nuller` in `ext/extkit/js`).
- In Go, an extension that hides a method from JS can give JS a narrower one in its place (`js.Replacer` in `ext/extkit/js`).

## 0.3.0 (2026-12-27)

### Upgrading

- Hook files (`*.pb.js`, `*.pb.cjs`, `*.pb.cts`) run in strict mode. If one fails with `ReferenceError: 'name' is not defined`, declare that variable with `let` or `const`, or turn strict mode off with `quickjs: { strict: false }`.
- `require("events")` and `import "events"` now give Node's module, as in Node, also when an npm package of that name is
  installed. For the package, write `require("events/")`.
- On Windows, `process.platform` is `win32`, as in Node; it was `windows`.
- `FormData` is now the web standard's class. `keys()` lists a name once for each of its values, and `get()` gives a
  `File` for a file. `$http.send` takes it as before.

### Added

- `quickjs: { strict: false }` in `pocketone.yaml` runs an app's hook files without strict mode, except a file or handler that starts with `"use strict"` ([Hook files run in strict mode](docs/goja.md#hook-files-run-in-strict-mode)). In Go, `jsvm.Config.QuickJS`.
- `fetch`, with `Headers`, `Request`, `Response`, `FormData`, `Blob`, `File`, `AbortController` and `AbortSignal`, and
  `WebSocket`.
- Workers: `new Worker("lib/work.mjs")` runs a script on its own thread, for work that computes for longer than a request
  should. It gets what you send with `postMessage`, and has no `$app`. With `MessageChannel` and `MessagePort`
  ([Workers](docs/workers.md)).
- `WebAssembly`, and Node's `node:wasi` with a `WASI.run` of PocketOne's own ([WebAssembly](docs/webassembly/index.md)). They
  replace the WASM extension.
- `import` and `require()` of a `.wasm` file: a WASI program gives `run` and `runJSON`, which run it with an input and return
  what it prints; any other file gives its own functions, as in Node.
- The web file system, `navigator.storage.getDirectory()`. Its files are in `pb_data/opfs`.
- `localStorage`, kept in the app's key-value store, and `sessionStorage`, kept in memory until the app stops or its hooks
  reload. Every visitor shares them ([Storage](docs/storage.md)).
- Web streams, with `CompressionStream` and `DecompressionStream`.
- `crypto.subtle`: keys, signatures, encryption and hashes.
- More web standard globals: `URL`, `URLSearchParams`, `TextEncoder`, `TextDecoder`, `atob`, `btoa`, `structuredClone`,
  `crypto.getRandomValues`, `crypto.randomUUID`, `performance`, `Event`, `EventTarget`, `CustomEvent`, `DOMException`,
  `self` and `navigator.userAgent`.
- Node's built-in modules, by `import` or `require()`, as `fs` or `node:fs`: `fs`, `fs/promises`, `path`, `crypto`,
  `http` and `https` (requests, no servers), `stream`, `zlib`, `util`, `events`, `url`, `assert`, `os`, `querystring`,
  `string_decoder`, `punycode`, `timers` and more
  ([what each one has](docs/node-modules.md)). npm packages such as `axios`, `openai`, `jose`,
  `jsonwebtoken`, `pdfkit`, `csv-parse`, `joi`, `uuid`, `markdown-it` and `sql.js` run unchanged. Node's other modules
  load, and throw an error with their name when they're used.
- `Buffer` has all of Node's methods, and `process` has `cwd()`, `nextTick`, `hrtime`, `memoryUsage()` and more.
- `require.resolve` and `import.meta.resolve`.
- npm packages' `exports` paths (`some-package/sub`), with patterns and conditions, and their own `#name` imports.
- `js.FileSystemer` in `ext/extkit/js`: an extension can provide the files Node's `fs` reaches.
- Go functions that take `[]byte` accept an `ArrayBuffer`, typed array or `Buffer`.
- A Go function that takes a `context.Context` gets the transaction its caller runs in with it: `extkit.AppFor(ctx, app)` is the app to read and write with.
- [QuickJS and goja](docs/goja.md): how the engines differ, for hook files written for PocketBase.
- `jsvm.NoLimit` and `VMConfig.OrNoLimits()` turn limits off, for an app that is alone in its process.

### Changed

- Hook files run in strict mode, as handlers do on PocketBase: assigning a variable that was never declared throws, and `this` is `undefined` in a plain function call. Before, the variable became a global that every request shared. ES modules and `.ts` hooks were strict already, and a `require()`d file is strict only if it says so.
- `$app.save()`, `$app.delete()`, `$app.runInTransaction()` and the collection and view writes throw when called through an app outside the transaction the code runs in. Before, they waited forever and held up every other write. Use the transaction's app. The `.async` forms aren't checked.
- An error thrown inside `runInTransaction`, or any Go call that runs a JS function, is caught as the value that was thrown, with its own message, class and properties. Before, it was a new `Error` with the file and line added to its message.
- An error from a Go call is a `GoError`, as in PocketBase: `String(err)` is `GoError: ...`. Its `message` and `value` are the same as before.
- `JSON.stringify` of bytes (`toBytes("hi")`) is an array of numbers, as in PocketBase. Before, it was base64 text. `e.json` still sends base64, as PocketBase does.
- `localeCompare` sorts in dictionary order (`a`, `B`, `é`, `z`), as in PocketBase. Before, it compared character codes.
- `Buffer.from` with bad hex or base64 returns the part before the bad character, as Node does. Before, it threw.

### Fixed

- A Go object is the same JS object each time JS gets it, so `===`, `includes`, `indexOf`, `Set` and `Map` work with records and other Go objects. Before, `list[0] === list[0]` was `false`.
- A Go list, such as what `$app.findRecordsByFilter()` returns, counts as an array in `concat`, `flat` and `flatMap`, and in `Object.prototype.toString`. Before, `[].concat(list)` had the list as its one item.
- A record read from a Go list stays that record when Go reorders the list.
- In a function Go calls back while a plain call runs (`runInTransaction`'s callback in a hook, say), `$app` is the handler's own, as in the rest of the handler. Before, it was the app's.
- A function kept in `$app.store()`, on its own or in an object, can be called when read back.
- Passing Go an object that refers to itself throws an error that says so. Before, it ran out of memory.
- `Close` stops a script that never ends after 5 seconds, whatever its time limit.
- `jsvm.Register` stops the VM it started when a hook or migration file fails to load. Before, the VM stayed in memory.
- Closing a VM frees it even when Go code still holds JS values from it. Before, all of its memory (about 0.4 MB) stayed allocated, most often after a hook file failed to load.
- An app that runs out of memory gets all of it back. Before, running out at the moment a Go value was handed to JS could leave that value counted toward the app's memory limit until the app restarted, so the app had less memory from then on.

## 0.2.2 (2026-12-24)

### Changed

- JSON is faster: `JSON.parse` 3.5 to 4.3 times, `JSON.stringify` 15 to 19 times, `JSON.stringify` of records 3.6 times,
  and passing a JS object or array to Go (`e.json`, `$app` calls) 5 to 6 times. Plain data is now read and written in
  Go; a reviver, a replacer, indentation, `toJSON`, getters and syntax errors still go through QuickJS, so results and
  errors are the same.
- QuickJS is now `modernc.org/libquickjs` v0.16.0, through the renamed copy `pocketone.dev/quickjs`: other JS runs 1.6
  to 2.3 times as fast. The copy carries the libc that release needs, so SQLite keeps the version it was tested with.
- Each running hook, route or cron job has a JS stack of its own, and other JS runs while it waits in a Go call. Before,
  calls that waited were stacked on one another, at most 16 deep, and each could finish only after the ones above it.
  Plain `e.next()` around a realtime connection, `sleep` and `$http.send` now overlap as `.async` calls do.
- Other JS runs while a hook waits for a plain `$http.send`, so a hook can also call a route of its own app with it. Before,
  `$http.send` held up all of the app's other JS, and such a call timed out.
- Other JS runs while a hook reads the body of a request that is still arriving (`e.requestInfo()`, `e.bindBody()`,
  `e.findUploadedFiles()`, `toString(e.request.body)`). Before, one client with a slow upload held up all of the app's
  other JS until it was done.
- Time in a hook event's `e.next()` and `e.next.async()` counts toward no time limit, and `e.next.async()` doesn't count
  toward the 256 `.async` calls an app may have in flight.
- An async handler that called `e.next()` or `await e.next.async()` runs to its end when the client goes away. When the
  client left before that, `e.next()` throws, as `e.next.async()` already did.
- A call waiting in Go counts 24 KiB toward the app's memory limit, more when it waits deep inside nested JS functions.
  When the limit is reached, the next call that would wait throws `too many JS calls are waiting`.
- Hooks that set each other off (a hook that saves a record of its own collection) stop with `stack overflow` after
  about 450 levels.
- Other JS also runs while a hook waits for `$filesystem` (S3 included), `$os.cmd(...).run()` or a mail client's
  `send()`.
- Short requests take less time. On amd64 and arm64 the engine no longer formats a stack trace on every call into JS to
  learn which goroutine it's on.
- For Go code: `VMConfig.PumpSyncCalls`, `MaxPumpDepth`, `Exclusive` and `MaxConcurrent` are gone, and `PBExclusive`
  with them. Remove them from your config; nothing replaces them.
- For extensions: a Go function set on the runtime that saves records, sends something or waits must be wrapped in
  `js.Blocking` (`rt.Set("x", js.Blocking{Funcs: fn})`), or it holds up the app's other JS until it returns.
- When the app closes while a call still waits in Go after 5 seconds, none of that call's JS runs any more, `catch` and
  `finally` included.

### Fixed

- When two requests need a module that is still loading (its top level runs a query or `sleep`), the second one waits for
  it. Before, it got the module half loaded, or `require()` of an ES module failed.
- A CommonJS module that throws while it loads is loaded anew by the next `require()`. Before, that got what the module
  had exported up to the error.
- When requests await the same promise and the client of the one that started the work leaves, the others still get the
  result. Before, the promise never settled, and they failed after `AwaitLimit`. The code after a shared promise also
  runs as part of its own request, so another request's end no longer stops its timers and `.async` calls.
- `$app` in a hook that runs in a transaction is still the transaction's after an `await`, in `then()` callbacks and in
  timers, until the hook is done. Before, it was the app's, so a write there waited for the transaction's own lock.
- Waiting for an async callback inside a Go call no longer adds that time to the hook's `TaskBudget`.
- An `onRecordEnrich` hook no longer locks up an app whose create hook calls `e.next()` while realtime clients are
  subscribed (`asyncvm: timed out waiting for JS`, with logins stuck too).
- A JS number passed where Go takes a string now reads as JS writes it (`88212083`), not as Go's `fmt` does
  (`8.8212083e+07`). PocketBase's form parsing turns an all-digit form value into a number, so an all-digit password
  or one-time code sent from a form failed to sign in through `ctx.session`.
- An app's JS works again after a call runs out of memory. When the call had filled the memory with objects that refer to
  each other, every later hook and route failed with `out of memory` until the app restarted. The engine now frees those
  objects when a call runs out of memory or leaves the JS memory over three quarters full.
- `e.requestEvent` works in request hooks, as on PocketBase's own engine. A hook that called
  `e.requestEvent.response.header().set(...)` failed with `cannot read property 'response' of undefined`, and a file
  download with such an `onFileDownloadRequest` hook returned 400. The same goes for every struct embedded in another
  (`e.recordEvent` in the `...Error` hooks, `e.mailerEvent`); `e.response` and `e.request` work as before.
  `types.d.ts` declares the embedded events.

## 0.2.1 (2026-12-20)

### Fixed

- A migration that carries a lot of data inline no longer stops the app with `InternalError: out of memory`. Migration files are now evaluated only when they run: one already applied is never parsed again at start, and one that runs gets `Config.MigrationMemoryLimit` (default 512 MiB) instead of the 64 MiB `VM.MemoryLimit`, then is freed. A 14 MB data import needed 83 MiB to parse and failed on every start. A file with no `migrate()` call, and an ES module migration, is still evaluated at start.
- Concurrent requests that call the sync `$app.runInTransaction` no longer lock up the app until `asyncvm: timed out waiting for JS`. A transaction's callback now runs without serving other requests in the middle of it, so none can stack on top of it and wait for its write lock. Other requests wait for the callback to finish. New `VMConfig.Exclusive` (default `PBExclusive`) marks such calls.
- `require()` of a package whose `exports` names only an ES module takes the package's CommonJS `main` when it has one, as PocketBase's goja `require()` did. Bundled CommonJS that does `new (require(pkg)).default()` through an interop helper works again, such as the PocketPages 0.x `js-sdk` and `auth` plugins with `pocketbase-js-sdk-jsvm` (they failed with "not a constructor"). `import` still gets the ES module.
- A panic on one of its background goroutines is logged (`background panic recovered`) instead of stopping the process.
- A pb_hooks change saved just before the app stops no longer restarts the app after it has begun shutting down, and the hooks watcher's restart timer no longer races between the watcher and shutdown.
- Two `Close` calls on one VM at the same time no longer panic with "close of closed channel" (which took down the whole process); every caller returns once the VM has stopped.
- A call that times out waiting for the JS engine stops only its own task. Before, the timeout set the engine's single interrupt flag, which stopped whatever task was running then: one slow queue failed healthy hooks and requests with "interrupted".
- `RunString`, `Stats` and `Interrupts` that time out no longer read the value the VM writes afterwards: `RunString` returns no value with its error, `Stats` leaves `JSBytes` at 0, and `Interrupts` returns 0.

## 0.2.0 (2026-12-03)

### Upgrading

- `AbortController`, `AbortSignal`, `DOMException`, `fn.asyncWith` and `jsvm.ErrAborted` are gone: cancel with Go contexts, as in PocketBase. `await fn.asyncWith({ signal: AbortSignal.timeout(60_000) }, ...args)` becomes `const ctx = new TimeoutContext(60)` and `await fn.async(ctx, ...args)` (then `ctx.cancel()`). An `AbortController` becomes a `CancelContext` (`stop.cancel(reason)`), and `AbortSignal.any` becomes a parent: `new TimeoutContext(60, stop)`. App methods take a context through `$app.withContext(ctx)`. A cancelled call rejects with the context's cause (`context deadline exceeded`, `context canceled: <reason>`) instead of a `DOMException`.

### Added

- `new TimeoutContext(seconds, [parentCtx])`, PocketBase v0.43's Go context that times out, for `$app.withContext(ctx)`; call `ctx.cancel()` when done.
- `new CancelContext([parentCtx])`: a Go context you end with `ctx.cancel([reason])`, for stopping work for any reason other than time (a user pressed stop). Pass it where a context goes, like `TimeoutContext`.
- `fn.async(ctx, ...args)` with a context of your own rejects as soon as `ctx` ends, with its cause, without waiting for the Go function to return.

### Fixed

- A call into the VM that times out while the VM closes (a request arriving as the app shuts down) no longer panics with a nil pointer, and no longer reads the engine teardown is freeing.

## 0.1.4 (2026-11-27)

### Fixed

- A call into the VM from another goroutine while the VM closes (a request still running when the app shuts down) no longer races the VM's teardown, which could read freed memory.

## 0.1.3 (2026-11-24)

### Added

- Cancellable Go calls: `AbortController`, `AbortSignal` (`timeout`, `abort`, `any`, `throwIfAborted`, `onabort` and `abort` listeners) and `DOMException`, as in browsers, and `fn.asyncWith({ signal }, ...args)`, an `.async` call that rejects with the signal's reason when it aborts (`TimeoutError` for `AbortSignal.timeout`, `AbortError` for `controller.abort()`). A Go function whose first parameter is a `context.Context` now gets one from the engine (JS passes the other arguments), cancelled when its request or hook is given up, when the VM closes, and when the call's signal aborts. `AbortSignal.timeout` keeps working after the request was answered, where `setTimeout` is refused, so background work can bound a call that hangs. Bindings take `{ signal }` by passing it to `asyncWith`; see the README's "Cancelling Go calls".

- Timers: `setTimeout`, `setInterval`, `clearTimeout`, `clearInterval` and `queueMicrotask`, as in browsers and Node.js. Each callback runs as its own task with its own time limits; a thrown error is logged. A timer set while serving a request is cleared once the request is answered or its client goes away; one set at the top of a hook file runs until cleared. At most 1024 are pending at once (`VMConfig.MaxTimers`).

### Changed

- An async handler (a route, a hook, a cron job) may now await for up to 15 minutes in all (`VMConfig.AwaitLimit`, `await_time` in `pocketone.yaml`'s `app: js_limits:`). Before, a request whose handler awaited `.async` calls (`sleep.async`, provider calls) for more than 30 seconds failed with a timeout while the VM sat idle. `TaskBudget` (JS time) and `TaskWall` (wall time) now bound each stretch of JS between awaits, as they already did; `WaitTimeout` bounds only the synchronous part.

### Fixed

- A superuser UI extension registered from `pb_hooks` the documented way (`$app.onServe().bindFunc((e) => { e.uiExtensions.push({ name, fs: $os.dirFS(dir) }); e.next() })`) works: `$os.dirFS` now stays a Go file system in JS instead of turning into a string, and a JS object holding Go values becomes a Go struct field by field, so `fs` keeps its value. Before, the app stopped at startup with `cannot unmarshal string into Go struct field UIExtension.fs`.

- A handler stops when its call is given up: past `AwaitLimit`, or when the request it serves ends because the client went away. Before, a request that timed out failed but its handler kept running with no one waiting. Now async calls it started are dropped when they finish (the code after its `await` never runs) and new ones throw. A detached promise still runs on after its handler returns.

## 0.1.2 (2026-11-21)

### Fixed

- An app no longer crashes with `fatal error: concurrent map iteration and map write` when a JS hook gets a value (a record, a collection list, ...) that another goroutine is writing. The JS memory limit measured each Go call's result by walking every map it could reach, including maps other goroutines own; now types with their own sizer are measured under their own locks, structs holding a mutex are charged their size, and maps behind a pointer are charged from their length. This crashed the PocketHost mothership on 2026-11-21.

## 0.1.1 (2026-11-20)

### Fixed

- Go constructors (`FormData`, `Record`, `Collection`, `DateTime`, the field types, ...) work with `instanceof`, as in
  goja: each has a `prototype` (with `constructor` pointing back), and `new X()` is an instance of `X`. Before,
  `value instanceof FormData` threw `TypeError: operand 'prototype' property is not an object`, which broke every
  `ctx.pb()` create and update in PocketPages (the JS SDK makes that check on every request with a body).

## 0.1.0 (2026-11-18)

### Upgrading

- `types.d.ts` moved from `pb_data/` to the project root, the folder holding `pb_hooks` (next to `pb_data` and `pocketone.yaml`), so a fresh checkout is typed before the app first runs. Delete the old `pb_data/types.d.ts`. Hook and migration files with `/// <reference path="../pb_data/types.d.ts" />` still point at the old place: change them to `../types.d.ts`, or drop the line if a `tsconfig.json` includes `types.d.ts`. Migrations that `migrate` and automigrate write still carry the old line (PocketBase's templates). If you kept your own `tsconfig.json`, change its `pb_data/types.d.ts` to `types.d.ts`. Commit `types.d.ts` and `tsconfig.json`. `Config.TypesDir` still overrides the folder.

### Added

- The app writes a `tsconfig.json` beside `types.d.ts` when there's none (it never overwrites one), including `types.d.ts`, `pb_hooks`, `pb_migrations` and `pb_pages` (JSX checked, `"jsx": "preserve"`), so editors and `tsc --noEmit` work without setup. With hooks embedded in the binary (ext/bundle) and no `TypesDir`, neither file is written.
- Extensions can change the app's finished `types.d.ts` with `FilterTypes(decl string) string` (`js.TypesFilter` in
  `ext/extkit/js`), run after every extension's `TypeScript()`. `ext/sandbox` uses it to declare what it hides `never`.

### Fixed

- A busy app no longer runs its JS VM out of memory. The VM's loop ran about one queued free (a JS value Go had dropped) per request, so under steady concurrent load the frees backed up, Go's finalizers stalled, and after about 25,000 pages at 50 concurrent requests every page and hook failed with `InternalError: out of memory` until the app restarted. The loop now runs the frees a request leaves before it takes the next one; a pages site served 150,000 requests in 30 seconds at a steady 130 MB.

## 0.0.2 (2026-11-17)

### Added

- Go API: `js.Release(v)` (`ext/extkit/js`) frees a JS value now instead of when Go collects its wrapper, for values a Go closure held by the VM can reach (otherwise a cycle neither GC frees). `(*jsvm.VM).GC()` runs a Go collection, the frees it posts and QuickJS's cycle collector, for tests and diagnostics.

### Fixed

- A `$app` database call at a hook file's top level, which fails because hook files load before the database opens (as in PocketBase), now says so and points to `onBootstrap`, instead of a bare nil pointer error.
- The README no longer says a call that waits lets other requests run as well without `.async`; under load a plain `sleep(100)` served 19 requests a second against 481 with `await sleep.async(100)`.

## PocketOne v0.0.1-alpha.6 (2026-11-16)

### Upgrading

- PocketBase's `plugins/jsvm` is upstream's again: `Config.Extensions`, `jsvm.Run` and `jsvm.ScriptPath` are gone from it. Use `ext/jsvm` (its extension methods and `js.Run`) instead. `ext/jserrors` is removed; `ext/jsvm` reports real file positions.
- Go code that binds JS takes `js.Runtime` (`github.com/pockethost/pocketone/ext/extkit/js`) instead of `*goja.Runtime`: `extkit.JSBinder.BindJS(app, rt)`, `extkit.BindJS(app, rt, ...)`, `extkit.AppSet.BindJS`, Pocker's `InitJS(inst, app, rt)`, `mcp.BindJS(app, rt)`, `tokens.BindJS(app, rt)`, `bulkmail.BindJS(app, rt)`. `extkit.JSContracts(app)` no longer takes a runner. `standard.Set.Register` takes an `ext/jsvm` config.

### Added

- `pb_data/types.d.ts` now covers PocketOne: generated from PocketOne's core (its extra hooks, e.g. `onFilesystemCreate`), with typed `.async` on every Go function, `require`, `process`, `Buffer`, `import.meta`, and the API of each extension on in the app (`$mcp`, `$tokens`, `$bulkmail`, `onContracts`). Extensions add theirs with a `TypeScript()` method.
- TypeScript: `.ts`, `.mts` and `.cts` hooks (`*.pb.ts`, `*.pb.mts`, `*.pb.cts`), migrations and modules run directly, with types stripped by esbuild and error positions in the `.ts` source. `.ts` and `.mts` are ES modules, `.cts` is CommonJS; `import "./x.js"` finds `x.ts`. No runtime type checking: use `tsc --noEmit` with `pb_data/types.d.ts`.
- ES modules: `pb_hooks/*.pb.mjs` hook files, `pb_migrations/*.mjs` migrations and `.mjs` modules use `import`/`export` with top-level `await` and `import.meta`. `*.pb.js` and the new `*.pb.cjs` stay CommonJS scripts with `require()`. `import` and `require()` share one resolver (relative paths, `node_modules`, `package.json` `exports` conditions) and one instance per module; `require()` of an ES module without top-level `await` returns its namespace, as in Node 22.
- `jsvm: goja` under `app:` in `pocketone.yaml`, or `--jsvm goja`, runs a single app on PocketBase's own JS engine for pure PocketBase compatibility (pages, `$mcp`, `$tokens`, `$bulkmail` and JS contracts are off; the startup lines say so). The default is `quickjs`.
- New `ext/jsvm` extension, PocketOne's JS engine: one QuickJS VM per app with real globals, async handlers and `.async` Go calls, and hard per-app memory and time limits. It runs PocketBase's JS API unchanged, and is pure Go (no cgo), so `CGO_ENABLED=0` builds and cross-compiles work as with stock PocketBase.

### Changed

- The `pocketone` binary and every Pocker instance run JS on `ext/jsvm` (QuickJS, one VM per app) instead of goja. Hooks, routes and migrations run as before; hook files now share one global scope, handlers can be `async`, and errors name `pb_hooks/<file>:<line>:<col>` on their own (`ext/jserrors` is no longer used). `--hooksPool` is accepted and ignored.

### Fixed

- A hook can no longer pin a CPU with an Array method on a huge sparse array or array-like (`new Array(1e9).join("x")`, `[].indexOf.call({ length: 2 ** 53 - 1 }, 1)`), which QuickJS ran without checking the time limit. Array methods that walk every index, and passing an array to a Go function, now throw a `RangeError` past `MemoryLimit / 16` elements (4,194,304 at the default 64 MiB), a length no dense array fits in that memory.
