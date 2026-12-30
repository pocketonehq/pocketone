# Sandbox changelog

Changes to `ext/sandbox`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).
Sections named after a PocketOne release are from before extensions had versions of their own.

## Unreleased

## 0.0.8 (2026-12-29)

### Changed

- `new Command(...)` makes a plain JS object in a sandboxed app, with the methods that describe a command. It doesn't have the ones that run it, such as `execute`, and the app's `types.d.ts` declares those `never`.

### Fixed

- `$app.cron().setTimezone(new Timezone("America/New_York"))` works in a sandboxed app, and the app's cron expressions are then read in that time zone. It stopped the app from starting. The rest of `$app.cron()` stays hidden; add and remove jobs with `cronAdd` and `cronRemove`.
- A hook file that adds a console command, `$app.rootCmd.addCommand(new Command(...))`, no longer stops a sandboxed app (every Pocker instance) from starting. The command is ignored, since a hosted app has no command line, and the app's log says so once.
- `event.installerFunc = null` in `$app.onServe().bindFunc(...)` no longer stops a sandboxed app from starting. Setting a function is still refused, because the installer is handed superuser access.

## 0.0.7 (2026-12-27)

### Added

- Node's `fs` module, `node:wasi` and the web file system, new in `ext/jsvm`, reach only the app's folder, through the same `os.Root` as `$os`.
- `fetch`, Node's `http` and `https`, and `WebSocket`, new in `ext/jsvm`, follow the same network rules as `$http.send`, and its limits on time and body size.
- Workers, new in `ext/jsvm`, are confined as the app that started them is.

### Changed

- `process.argv` is empty in a sandboxed app; it held the host's command line.
- For Go code: `Sandbox.Close()` closes the handle on the app's folder. Call it once the app has stopped; before, the handle stayed open until the process ended.

## 0.0.6 (2026-12-24)

### Removed

- `max_concurrent_js` from the limits, with [Pocker](../pocker/CHANGELOG.md).

## 0.0.5 (2026-12-20)

### Added

- `Sandbox.Self`: when set, `$http.send` to `http://localhost:8090` (or `127.0.0.1`, `[::1]`, `0.0.0.0` on port 8090), where an app in a one-app container reached its own API, is served by the app's own handler in-process instead of being dialed.

### Fixed

- Closing a database connection no longer removes the SQL guard's entry for a newer connection that got the same SQLite handle address, which denied every statement on that connection (the app's database calls failed until it restarted).

## 0.0.4 (2026-11-24)

### Fixed

- A sandboxed app (every Pocker instance) may bind its own serve hook, `$app.onServe().bindFunc(...)`: it fires once when that app starts serving, so it never reached other apps. Hook files use it to register a superuser UI extension (`e.uiExtensions.push(...)`, as in PocketHost's admin extensions guide); before, the sandbox hid it and the file failed to load with `TypeError: not a function`. The event's server and listener stay hidden, and other hooks still can't be bound from a running handler.

## 0.0.3 (2026-11-19)

### Fixed

- A sandboxed app's database (every Pocker instance's) speaks SQLite's SQL dialect again: renaming a collection, and any migration that renames one (API Tokens' `0001_rename_tokens`), failed with `near "RENAME": syntax error`, which stopped the instance from starting.

## 0.0.2 (2026-11-18)

- The app's `types.d.ts` matches what the sandbox allows: `$os.cmd`, `$os.exec`, `$os.exit`, `$filesystem.local` and
  the Go members it hides (`$app.restart`, `bootstrap`, `unsafeWithoutHooks`, a hook's `bindFunc`, `*sql.DB` handles,
  ...) are declared `never`, so `tsc` and editors refuse a call to them instead of offering it.
- `UninstallEgressPolicy()` undoes `InstallEgressPolicy`, giving Go's default HTTP transport back its own dialer and proxy (for tests that start a Pocker host in-process).

## PocketOne v0.0.1-alpha.6 (2026-11-16)

### Upgrading

- `MaxCallStackSize` and `MaxConcurrent` are gone (the engine caps call depth with `jsvm.Config.VM.StackSize`; set `jsvm.Config.VM.MaxConcurrent`). `Sandbox.Limits()` gives the execution and sleep limits for `jsvm.Config.VM`.

### Changed

- Each instance's JS has a hard memory cap (64 MiB: JS heap plus Go objects it holds); gradual growth is now limited per instance, not only one-shot allocations. Process-reaching Go methods are also hidden when an app type embeds `*core.BaseApp`.

### Fixed

- A hook can no longer pin a CPU with an Array method on a huge sparse array or array-like (`new Array(1e9).join("x")`, `[].indexOf.call({ length: 2 ** 53 - 1 }, 1)`), which QuickJS ran without checking the time limit. Array methods that walk every index, and passing an array to a Go function, now throw a `RangeError` past `MemoryLimit / 16` elements (4,194,304 at the default 64 MiB), a length no dense array fits in that memory.
