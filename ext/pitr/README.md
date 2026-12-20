---
owners: ["@benallfree"]
version: 0.0.2
title: "PITR"
group: binary
summary: "Point-in-time restore of your database with Litestream. On by default."
---

# PITR

> Walkthrough for app owners: [Point-in-time restore](docs/index.md). This page is the technical reference.

Point-in-time restore: your database as it was at any moment in the last few days, restored from the dashboard.
History is recorded with [Litestream](https://litestream.io), next to your data or in an S3-compatible bucket.

## Install

PITR is built into `pocketone` and **on by default**. Every app it serves starts recording history the first time it
serves; there's nothing to install.

To run without it:

```bash
pocketone serve --pitr=false
```

In your own Go build, open the app with `pitr.DBConnect` and register it before the app starts:

```go
app := pocketbase.NewWithConfig(pocketbase.Config{DBConnect: pitr.DBConnect})
pitr.MustRegister(app, pitr.Config{})
app.Start()
```

`pitr.DBConnect` is PocketBase's own connection settings plus `_txlock=immediate`. Litestream writes to `data.db` on its
own connection, and with PocketBase's default (deferred) transactions, a transaction that reads and then writes fails
with `database is locked (517)` after a ~7.4 s stall whenever Litestream commits in between. With `BEGIN IMMEDIATE`
a transaction takes the write lock first and waits for Litestream instead. Apps built with `ext/standard` and Pocker
instances already open their databases this way.

## Configure

### On, off and how far back

Set it in `pocketone.yaml`:

```yaml
pitr:
  enabled: true          # false turns it off
  retention: 72h         # how far back a restore can go
  snapshot_interval: 24h # how often a full copy is taken
```

Or with flags, which win over the file:

| Flag | Default | What it does |
|---|---|---|
| `--pitr` | `true` | Record history while serving. `--pitr=false` turns it off. |
| `--pitrRetention` | `72h` | How far back a restore can go. |

A shorter `snapshot_interval` makes restores faster and uses more storage.

### Where the history is stored

By default the history is kept next to your database, in `pb_data/litestream/`. That protects you from mistakes in
your data, but not from losing the disk. To keep it somewhere else, use your own S3-compatible bucket:

1. Open **Settings → Backups** in the dashboard and find **Point-in-time restore**.
2. Tick **Store the history in my own S3 bucket** and fill in the endpoint, bucket, region, access key and secret.
   Tick **Force path-style addressing** for MinIO and similar servers. The prefix defaults to `litestream`.
3. Click **Test connection** to check that the bucket accepts a write, then **Save**.

From then on the history is recorded in the bucket, starting with a fresh copy, so restores go back to the moment you
saved. The secret is never shown again after saving. If the app runs with an encryption key (`--encryptionEnv`), the secret
is stored encrypted.

## Use

### What's covered

Your database: records, collections, settings and superusers. **Not** uploaded files, `pb_hooks`, `pb_public` or the
logs database. Use PocketBase's backups for those.

History starts with the first change after PITR is turned on, and goes back as far as the retention allows (72 hours
by default).

### Restore from the dashboard

1. Open **Settings → Backups**. **Restore to a moment** (the [restore/v1](../contracts/restore/v1/README.md)
   contract's section) shows how far back you can go; **Point-in-time restore** shows how big the history is and where
   it's stored.
2. Under **Restore to**, pick a date and time, then click **Restore**.
3. The app keeps serving while the old database is rebuilt, then restarts with it.

Only superusers see this section.

### Undo a restore

The database you replaced is kept in `pb_data/litestream/before-restore.db`, and history keeps recording, so a restore
can be undone. After a restore, the section shows when you restored and to what time, with an **Undo this restore**
button.

### From the command line

```bash
pocketone pitr status
pocketone pitr restore --at 2026-11-11T14:05:00Z --to /tmp/then.db   # a copy, any time
pocketone pitr restore --at 2026-11-11T14:05:00Z                     # in place
```

`--at` takes an RFC 3339 time. With `--to`, you get a copy of the database as it was, to inspect or pull records
from; the app keeps running. Without `--to`, run it while the server is stopped (it refuses while a server has the
data folder open): the restore is swapped in when the server next starts. Only the process that opened the data
folder first swaps a restore in (it holds `pb_data/litestream/owner.lock`), so other commands run beside a server
leave the database alone. A staged restore is dropped, not swapped in, if the database was written more than five minutes after it
was staged (the section's last restore says so): applying it then would lose those writes.

### What it costs

About 176 KiB of memory per serving app, and the storage for your history. Replication runs only while the app is
serving, never during CLI commands.

## Integrations

### Works with

| Extension | How they fit |
|---|---|
| [Multisite](../multisite/README.md) | PITR is in the standard set, so every instance that runs PocketOne has it, and a restore restarts only that instance. With an isolate runtime ([Pocker](../pocker/README.md)), the `pitr` section sets the defaults for all of them, each instance can override `enabled` and `retention` (below), and sleeping instances cost nothing. |
| [S3 Fallback](../s3-fallback/README.md) | Mount `litestream` on a backend and every app without its own bucket keeps its history there, under its own prefix. An app's own bucket (Settings → Backups) still wins. |
| [Multitenant](../tenants/README.md) (planned) | Sets each instance's `enabled` and `retention` from its plan, for example a plan without PITR. |
| PocketBase backups | `pb_data/litestream/` is left out of backup zips, and restoring a zip doesn't wipe it. |

### Per-instance settings (pocker)

Each instance can override `enabled` and `retention` in its `extensions.pitr` settings, from `instances.yaml` or a
provider:

```yaml
instances:
  - id: abc
    extensions: { pitr: { retention: 168h } }
  - id: free-plan-app
    extensions: { pitr: { enabled: false } }
```

Each instance's history goes to `instances/<id>/litestream/` in the shared bucket, or its own `pb_data/litestream/`.
A bucket in an instance's settings is refused, so credentials never sit in instance data.

### Building on PITR

- **Store history somewhere else.** PITR asks PocketBase for a filesystem of kind `litestream` (`pitr.Kind`) through
  `OnFilesystemCreate`. Answer it and the history goes to your filesystem; S3 Fallback works this way.
- **Set it per instance.** Write `extensions.pitr.enabled` and `extensions.pitr.retention` into an instance's settings;
  PITR reads them when the instance starts. Multitenant will work this way.
- **Go API.** `(*pitr.Extension).Status(ctx, app)` returns the restorable window, size, destination and last restore;
  `Restore(ctx, app, at)` restores an app to a time.
- **restore/v1.** PITR provides the [restore/v1](../contracts/restore/v1/README.md) contract (superusers):
  `GET /api/_c/restore/v1` for the window, size, destination and last restore, `POST /api/_c/restore/v1/restore`
  with `{"at": "<RFC 3339 time>"}` to restore. Without PITR the same calls restore the latest backup before the
  moment ([Backups](../backups/README.md)), so clients and agents don't care which is on.

## Example

[`example/main.go`](example/main.go) runs one app with point-in-time restore on, keeping three days. Run it with `go run ./example serve` from this folder.

```go
// Command example runs one PocketOne app with point-in-time restore: Litestream copies data.db continuously into
// pb_data/litestream/, and Settings → Backups gets a "Point-in-time restore" section.
//
//	go run ./example serve
//	go run ./example pitr status
//	go run ./example pitr restore --at 2026-11-11T14:05:00Z --to /tmp/then.db
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password, app user user@example.com / password.
package main

import (
	"log"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/pitr"
)

func main() {
	app := pocketbase.NewWithConfig(pocketbase.Config{DBConnect: pitr.DBConnect}) // transactions take the write lock at BEGIN
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"

	pitr.MustRegister(app, pitr.Config{
		Retention: 72 * time.Hour, // on by default; Enabled: false turns it off
		// Bucket: &pitr.Bucket{Endpoint: "...", Bucket: "...", Region: "auto", AccessKey: "...", Secret: "...", Label: "EU"},
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## How it works

- Go module `pocketone.dev/ext/pitr`, Litestream v0.5.18 (pinned).
  [`example/main.go`](example/main.go) runs one app with local history.
- Litestream continuously copies `data.db` to its destination: the app's own bucket (its PITR settings), else a
  filesystem of kind `litestream` (an `OnFilesystemCreate` handler, such as S3 Fallback), else `pb_data/litestream/`.
  Buckets go through PocketBase's own S3 client, not the AWS SDK. Each LTX file's timestamp is kept in object
  metadata, so restoring to a time doesn't depend on upload times.
- Replication runs only while the app serves (`OnServe`), never for CLI commands. On terminate it's flushed and
  detached, so under pocker a sleeping instance costs nothing.
- A restore is built into a side file while the app keeps serving, then swapped in by `app.Restart()`. The replaced
  database is kept as `pb_data/litestream/before-restore.db`. The swap is marked in `pending.json` before its first
  rename, so a crash mid-swap is finished on the next start without deleting that copy.
- Apps with different retention get separate Litestream stores, since Litestream applies retention per store.
- Cost per serving app: about 176 KiB of memory, 4 goroutines, 5 file descriptors. Binary: about +4 MiB.

## License

MIT
