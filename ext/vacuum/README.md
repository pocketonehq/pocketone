---
owners: ["@benallfree"]
version: 0.0.4
title: "Vacuum"
group: binary
summary: "Compact your app's SQLite databases on a schedule, so space freed by deleted records goes back to the disk."
---

# Vacuum

> Walkthrough for app owners: [Vacuum](docs/index.md). This page is the technical reference.

SQLite doesn't give space back to the disk when records are deleted; the file stays as big as it ever was. Vacuum
compacts your app's databases on a schedule (SQLite's `VACUUM`), so the space comes back. It only compacts a database
when enough of it is free space (10%, or 64 MB), so a busy, tidy app is left alone.

## Install

Vacuum is built into `pocketone`. In your own Go build:

```go
extkit.Setup(app, []extkit.Extension{vacuum.New()}, nil, nil)
```

## Configure

The app's superusers turn it on and set how often in the dashboard, under **System → Database size** (a settings/v1
section, so the CLI and agents can change it too). `pocketone.yaml` sets the defaults until
they do:

```yaml
vacuum:
  enabled: true
  every: 168h   # weekly; at least 1h
```

Without either, it's off.

## Use

Once on, every `every` while the app serves, Vacuum checks `data.db` and `auxiliary.db` and compacts the ones with
enough free space (PocketBase's own online `VACUUM`; writes wait while it runs). `VACUUM` needs free disk space about the
size of the database it compacts.

**System → Database size** shows each database's size and the free space in it, the next run, and what the last run gave
back and skipped. **Compact now** runs it at once, with or without a schedule, and skips a database with too little free
space like a scheduled run does.

The status is [vacuum/v1](../contracts/vacuum/v1/README.md), also on the command line:

```sh
pocketone remote vacuum status
```

## Integrations

| Extension | How they fit |
|---|---|
| [Superdash](../superdash/README.md) | The dashboard with the **System → Database size** page. |
| [Settings](../settings/README.md) | Its on/off and schedule are a settings/v1 section, in the dashboard, the CLI and for agents. The dashboard page needs it. |
| [Multisite](../multisite/README.md) | A host may compact its instances itself: when it provides [vacuum/v1](../contracts/vacuum/v1/README.md) for them, Vacuum steps aside in each instance: the page shows the host's schedule and last run, with nothing to change. |
| [Litestream](../litestream/README.md) | A compacted database is a new file to Litestream, so the next replication starts a fresh generation. |

### Building on Vacuum

`vacuum.App(app)` compacts a running app now and returns what it did. `LoadSettings`/`SaveSettings` read and change the
app's settings.

## Example

A PocketBase app that compacts its databases once when it starts serving.

```go
// Command example is a PocketBase app that compacts its databases once when it starts serving (vacuum.App), the work
// the extension does on its admins' schedule. Run `go run . serve` and watch the log for "vacuum: once".
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/vacuum"
)

func main() {
	app := pocketbase.New()
	if _, err := extkit.Setup(app, []extkit.Extension{vacuum.New()}, nil, nil); err != nil {
		log.Fatal(err)
	}
	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		go func() {
			defer extkit.Recover(nil, "example: main")
			run := vacuum.App(app)
			app.Logger().Info("vacuum: once", "saved_bytes", run.Saved, "skipped", run.Skipped, "error", run.Error)
		}()
		return e.Next()
	})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## License

MIT
