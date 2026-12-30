---
owners: ["@benallfree"]
version: 0.1.0
title: "Check"
group: binary
summary: "pocketone check lists what to change before an app runs on PocketOne and the newest PocketBase."
---

# Check

`pocketone check` reads an app folder and lists what won't work, or might not, once the app runs on PocketOne and the
newest PocketBase: files with syntax errors, code written for PocketBase 0.22, the retired PocketPages 0.x (0.9 and older don't start), calls
and requests that a shared host refuses, JSON values that become unsavable, and the Authorization header change in 0.42.
Each finding names the file and line, says what to change, and links how to fix it: its section of the
[move checks guide](https://pocketone.dev/docs/move-checks), or for PocketPages
[Moving from PocketPages 0.x](https://pocketone.dev/docs/pages/moving-from-0x).

It only reads. Nothing is started, written or sent anywhere.

## Install

Check is built into `pocketone`: the `check` command is always there. There's nothing to turn on.

In your own Go build, add the command to the root:

```go
import (
	"pocketone.dev/ext/check"
	"pocketone.dev/ext/jsvm"
)

app.RootCmd.AddCommand(check.NewCommand("myapp 1.2.3", jsvm.Settings{}.CheckSyntax))
```

The second argument is the parser `syntax-error` uses, here the one in `pocketone.dev/ext/jsvm`. With `nil` the command
leaves that check out.

## Configure

Nothing to configure: no `pocketone.yaml` section, no environment variables, no settings screens. The command's flags:

| Flag | Default | What it does |
|---|---|---|
| `--from` | `""` | The PocketBase version the app runs on today (`0.22.10`). Checks about versions the app is already past are skipped. Empty runs every check. |
| `--db` | `false` | Also read `pb_data/data.db`, read-only. Use a copy or a stopped app. |
| `--outgoing` | `false` | Also list the services the app connects to, for a move to a server with another IP address. With `--db`, the ones in its settings too. |
| `--json` | `false` | Print the report as JSON. |

## Use

Run it on the app's folder (default: the current folder):

```
pocketone check ./myapp --from 0.22.10 --db
```

```
pb_hooks/main.pb.js:3 [blocks] hooks-0.22-api
  onAfterBootstrap is a PocketBase 0.22 hook. PocketBase 0.23 and later don't have it, so the app won't start.
  Fix: Rewrite it for the hooks API of PocketBase 0.23 and later: ...
  https://pocketone.dev/docs/move-checks#hooks-0.22-api

1 finding(s), 1 blocking.
```

It reads `pb_hooks`, `pb_migrations` and `pb_pages` (`.js`, `.ts`, `.mjs`, `.cjs`, `.ejs`, `.ets`), skipping
`node_modules` and anything commented out. It exits 1 when a finding blocks.

Two severities:

- **blocks**: the app won't start, or something that works today fails every time.
- **check**: might break. Look at it.

The checks:

| Id | Runs when the app is on | Severity | Finds |
|---|---|---|---|
| `syntax-error` | any | blocks | Hook files, migrations and the files they `import` that aren't valid JavaScript or TypeScript, and rich text (RTF) saved under a script's name. A migration that calls `migrate()` is listed only with `--db`, while the database shows it hasn't run |
| `hooks-0.22-api` | 0.22 or older | blocks | 0.22 hook names (`onAfterBootstrap`, `onBeforeServe`, `on…Before…`/`on…After…` record hooks), `$app.dao()`, `new Dao(`, `migrate((db) => …)`, echo-style route handlers (`(next) => (c) =>`, `c.json(`, `c.request()`) |
| `pocketpages-0.9` | any | blocks | `require('pocketpages/dist/hooks.pb')`, or PocketPages below 0.10 in `node_modules` |
| `pocketpages-0.x` | any | check | PocketPages 0.10 or later (retired), from `node_modules`, `package.json` or `require('pocketpages')` |
| `sandbox-api` | any | blocks | `$os.exec`, `$os.cmd`, `$os.exit`, `$filesystem.local` (turned off in isolates mode) |
| `sandbox-path` | any | check | Absolute paths such as `/pb_data/…` or `/tmp/…` |
| `root-cmd` | any | check | `$app.rootCmd.addCommand(…)` without a check that `$app.rootCmd` is there (ignored in isolates mode; stops the start on v0.0.1-alpha.18 and older) |
| `installer-func` | any | blocks, or check for `null` | `event.installerFunc = …` without a check that it's there (in isolates mode a function stops the start, and on v0.0.1-alpha.18 and older so does `null`) |
| `egress-private` | any | blocks | `$http.send` to this machine (other than the app's own API on port 8090) or to a private network address |
| `json-1mb` | below 0.28, with `--db` | blocks | JSON fields with no Max size holding values over 1 MB (since 0.28 those records can't be saved) |
| `auth-header-0.42` | below 0.42 | check | Code reading the `Authorization` header (since 0.42 an unknown or expired token gets 401) |
| `outgoing-calls` | any, with `--outgoing` | check | The services the app connects to: `$http.send` and `$filesystem.fileFromURL` in `pb_hooks` and `pb_pages`, and with `--db` its mail server, S3 storage and backups, and sign-in providers with their own addresses |

`outgoing-calls` is one finding for the whole app. It names each host and where it's called from. For a call whose
address is built at run time it gives the file and line, and the environment variable the address comes from when it can
read that. It never prints paths, query strings, user names, keys or a variable's value. The app's own address, this
machine and private networks are left out.

`syntax-error` parses the files with the app's JavaScript engine and runs none of them. The command reads `quickjs.strict`
from the checked folder's `pocketone.yaml`. It leaves the check out for an app with `app.jsvm: goja`, or one whose
`hooks_dir` or `migrations_dir` is another folder.

The other checks look for known patterns in the code as written. URLs built at run time, and code that behaves differently
on PocketOne's JS engine, show up only when you run the app, so test it too.

### JSON for tools and LLMs

`--json` prints the report: the checker, the `--from` version, and each finding's `id`, `severity`, `file`, `line`,
`what`, `fix` and `doc`. `startErrors` lists pieces of the start error the app shows when that finding is why it
won't start. Hand the report and the guide to an LLM and it has the list of edits to make.

## Integrations

Nothing integrates with it yet. Hosts can run the same checks in Go:

- **Go API.** `check.Run(ctx, dir, check.Options{From, DB, Outgoing, OwnHosts, Syntax, Checker})` returns a `check.Report`.
  `Syntax` is the parser `syntax-error` uses, and without one that check is left out. Pass `CheckSyntax` of the app's
  `jsvm.Settings` (`pocketone.dev/ext/jsvm`), so its strict mode setting counts.
  `OwnHosts` are names `outgoing-calls` leaves out, with everything under them (a host's own domain). `Report.Blocking()`
  says whether any finding blocks, and `Report.Cap(n)` keeps the first n findings (blocking first) and counts the rest
  per check in `More`.

## Example

[`example/main.go`](example/main.go) is just the `check` command. Try it with `go run ./example check <folder>`.

```go
// Command example is just the check command, without the syntax check: that takes a JavaScript parser, such as
// jsvm.Settings{}.CheckSyntax of ext/jsvm in place of nil. Point it at an app folder:
//
//	go run ./example check ../../examples/pocketone --from 0.22.10
package main

import (
	"log"

	"github.com/spf13/cobra"
	"pocketone.dev/ext/check"
)

func main() {
	root := &cobra.Command{Use: "example"}
	root.AddCommand(check.NewCommand("example", nil))
	if err := root.Execute(); err != nil {
		log.Fatal(err)
	}
}
```

## License

MIT
