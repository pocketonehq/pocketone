# Check changelog

Changes to `ext/check`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

## 0.1.0 (2026-12-29)

### Upgrading

- In Go, `check.NewCommand` takes the parser for `syntax-error` as its second argument: `jsvm.Settings{}.CheckSyntax`, or `nil` to leave the check out. A host that calls `check.Run` sets `Options.Syntax` to get the check.

### Added

- `syntax-error` lists the hook files, migrations and imported files that can't be parsed, with the line and the error. An app with one doesn't start outside dev mode. It says so when the file is a rich text document saved with a script's name.
- `root-cmd` lists `$app.rootCmd.addCommand(...)`, and `installer-func` lists code that sets `event.installerFunc`: on a shared host with PocketOne v0.0.1-alpha.18 or older, both stop the app from starting. Code that first checks the value is there, such as `if ($app.rootCmd)`, isn't listed.

## 0.0.3 (2026-12-27)

### Fixed

- `auth-header-0.42` lists only code that reads the `Authorization` header. It also listed code that sends one, such as the headers of the app's own `$http.send`.
- `sandbox-path` leaves out a path added to a folder, such as `__hooks + "/data/x.json"`.

## 0.0.2 (2026-12-24)

### Added

- `outgoing-calls`, with `--outgoing`: lists the services the app connects to (hooks and Pages code, and with `--db` its mail, storage and sign-in settings), for a move to a server with another IP address. Off by default. In Go: `Options.Outgoing` and `Options.OwnHosts`.

### Fixed

- `egress-private` names only the host and port of the address it found. It printed the whole URL, query string included.

## 0.0.1 (2026-12-20)

### Added

- `pocketone check [folder]`: lists what to change before an app runs on PocketOne and the newest PocketBase (PocketBase
  0.22 hooks, PocketPages 0.9 and older, calls and requests a shared host refuses, JSON values over 1 MB, the
  Authorization header change in 0.42), with a fix and a guide link for each. `--json` for tools and LLMs.
- `pocketpages-0.x`: a site on PocketPages 0.10 or later, which still runs but is retired, gets a "check" finding that
  links Moving from PocketPages 0.x (0.9 and older still block as `pocketpages-0.9`).
- The move checks guide (pocketone.dev/docs/move-checks): a section per check with before and after code; each
  finding's `doc` links its section, and a PocketPages finding links Moving from PocketPages 0.x.

