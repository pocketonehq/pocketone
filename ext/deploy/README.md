---
owners: ["@benallfree"]
version: 0.2.3
title: "Deploy"
group: binary
summary: "pocketone deploy, dev, pull and logs, and the deploy API."
---

# Deploy

> Walkthrough for app owners: [Deploy and live sync](docs/index.md). This page is the technical reference.

Send your project's code to a running app from your own machine: `pb_hooks`, `pb_migrations`, `pb_pages`,
`pb_public`, packages and the production `node_modules` tree. Only changed files are uploaded and the app swaps them
in; `restart` applies new migrations and packages. `pocketone dev` keeps your folder and the app in step both ways and
streams the app's logs; `pull` and `logs` work the other way. `clone` starts a local project from a running app.

```bash
pocketone link https://myapp.example.com   # add the remote and sign in (Remotes)
pocketone deploy                           # upload what changed
pocketone logs
```

## Install

Deploy is built into `pocketone` and **on** in both directions: every app it serves accepts deploys from its
superusers, and the `deploy`, `dev`, `pull`, `logs` and `restart` commands are there to deploy to other apps. There's
nothing to install.

In your own Go build, register it before the app starts. [Remotes](../remotes/README.md) gives the commands their
remotes and logins, and [Tokens](../api-tokens/README.md) lets you deploy with API tokens:

```go
app := pocketbase.New()
extkit.Setup(app, []extkit.Extension{
	apitokens.New(apitokens.Config{}),   // optional: API tokens with the deploy scope
	remotes.New(remotes.Config{}), // remote/v1 (whoami, restart, logs), login
	deploy.NewExtension(deploy.Config{}), // deploy/v1 + deploy/dev/pull/logs/restart commands
}, nil, nil)
app.Start()
```

The [standard set](../standard/README.md) does this for you.

The module is `pocketone.dev/ext/deploy`. `deploy.Config{DisableServer: true}` keeps only the
commands, for a binary that deploys elsewhere but must not accept deploys.

## Configure

There is no `pocketone.yaml` section, flag or settings screen. Defaults on the receiving app:

- **Who may deploy:** superusers. You sign in with `pocketone login` (see [Remotes](../remotes/README.md)) or use an
  API token. A token needs the `deploy` scope (or no scopes); `deploy:read` allows reading files and logs only.
- **Where files land:** next to `pb_data`, PocketBase's usual layout (`pb_hooks/`, `pb_migrations/`,
  `pb_public/`, `node_modules/` beside it).
- **Upload store:** uploaded files and the last deploys' file lists are kept in `pb_cache/deploy/` next to
  `pb_data`. It's only a cache: it's never backed up, deployed or reachable through the file API, and deleting it
  is safe (files already in the app's folder count as uploaded, so deploys still send only what changed).

On your machine, the commands use the project's remotes and saved logins from [Remotes](../remotes/README.md). In CI,
set `P1_TOKEN` instead of signing in.

## Use

All commands take an optional remote name or URL; without one they use the project's default remote. Run them from
your project folder (or any folder below it).

### `deploy`

```bash
pocketone deploy                      # to the default remote
pocketone deploy prod                 # to the remote "prod"
pocketone deploy --restart            # and restart if migrations or packages changed (CI)
pocketone deploy --dry-run            # list what would be sent, send nothing
pocketone deploy --out /tmp/set       # write the files to a folder instead
```

You'll see how many files are deployed and how many are uploaded, then a line like
`Deployed: 3 changed, 0 deleted, 41 unchanged.` With nothing changed it says `Up to date: no changes.`

| Flag | What it does |
|---|---|
| `--restart` | Restart the app after the files are in, when migrations or packages changed. |
| `--dry-run` | List what would be deployed; deploy nothing. |
| `--force` | Deploy even when files changed on the remote since your last deploy, pull or dev, overwriting them. |
| `--out <dir>` | Write the deploy set to a local folder instead of deploying. |
| `-i`, `--include` | Add include patterns to the default set. |
| `-e`, `--exclude` | Exclude patterns (`pb_data` is always excluded). |
| `--node-modules` | Ship the production `node_modules` tree (the default when there's a `package.json`). |
| `--no-node-modules` | Don't ship `node_modules`; leave the remote's alone. |
| `-v`, `--verbose` | List every file. |

**What's sent:** files matching `pb_*` and `pb_*/**/*` except `pb_data`, plus `package.json`, `bun.lock(b)` and
`patches/**`. Dotfiles are included (`pb_public/.well-known`); `.git*` files and symlinks are skipped.

**Packages:** with a `package.json`, the production `node_modules` tree is collected the way Node resolves it (hoisted
npm and bun, pnpm's store, workspace links; never devDependencies) and shipped as plain files, so plain JS hooks can
`require` npm packages. The remote then owns its root `node_modules`: packages you no longer ship are removed there.

**Restarts:** files are swapped in while the app runs, each rename atomic, and deploy never restarts the app on its
own. `pb_pages` and `pb_public` are read from disk on each request, and hooks reload by themselves (PocketBase's
`--hooksWatch`, or the runtime's watcher on a multisite host). Migrations and packages apply only when the app starts, so a deploy that changes
them says `Migrations or packages changed` and leaves the restart to you: pass `--restart` (the app restarts once,
after the whole batch is in, and you hear if it fails to start), run `pocketone restart`, or type `r` in `dev`. So
does the first deploy that creates `pb_hooks`, since a watcher only sees folders that existed when the app started.

**Changes made on the remote:** `deploy`, `pull` and `dev` record each file's hash as of the last time the project and
the remote agreed on it, in `.pocketone/sync.json`. Before it sends anything, `deploy` compares the remote's files with
that record. If a file changed there since (an edit made on the server, a migration the dashboard wrote, someone
else's deploy) and the deploy would overwrite or delete it, it lists those files and deploys nothing: bring them down
with `pull` or `dev`, or pass `--force` to overwrite them. A change the local copy already has doesn't count. A project
with no record of the remote (a fresh checkout, CI) deploys without the check.

### `restart`

```bash
pocketone restart prod
```

Restarts the app so it applies new migrations and packages, and tells you if it fails to start. An app that isn't
running (a sleeping instance on a multisite host) is left alone; it applies them when it starts.

### `dev`

```bash
pocketone dev
pocketone dev prod --prefer local   # first sync: upload yours where both sides differ
```

Keeps the project folder and the remote in step, both ways, and streams the remote's logs. Stop it with Ctrl+C.

| What | Direction |
|---|---|
| `pb_hooks`, `pb_migrations`, `pb_pages`, `pb_public` and other `pb_*` folders | both ways |
| `package.json`, `bun.lock(b)`, `patches/` | both ways |
| `node_modules` | uploaded only, when `package.json` or the lockfile changes |
| `pb_data` | never (it's the app's live data) |

- **Your edits** go up half a second after you save.
- **Changes on the remote**, such as the migrations the dashboard writes when you edit a collection, come down within
  a few seconds (`--poll`, default 5s). `dev` asks the remote for one hash and only looks further when it changed, so
  a large `pb_public` costs nothing while it's quiet.
- **Restarts:** `dev` never restarts the app by itself. Hooks reload by themselves, pages and public files are live on
  the next request. After you upload a migration or new packages, `dev` says so: type `r` and Enter to restart the app
  and apply them. Migrations that come down are already applied on the remote.
- **Deletes** go both ways too.
- **Changed on both sides:** your copy wins and is uploaded; the remote's is saved in `.pocketone/conflicts/` and
  `dev` says so.
- **First run:** files that exist on only one side are copied to the other. If a file differs on both sides, `dev`
  lists them and asks whether to keep yours or take the remote's; `--prefer local|remote` answers in advance.

`dev` keeps what it last synced in `.pocketone/sync.json` (add `.pocketone/` to `.gitignore`). List files to leave
out, such as ones your hooks generate, in `.pocketoneignore`, one gitignore-style pattern per line.

| Flag | What it does |
|---|---|
| `--prefer local\|remote` | First sync: who wins where both sides differ (default: ask). |
| `--poll <duration>` | How often to check the remote (default 5s). |
| `--push-only` | Only upload; never bring the remote's changes back. Also used by itself for remotes without two-way sync. |
| `--no-logs` | Don't stream the remote's logs. |

It takes the same file flags as `deploy`.

### `clone`

```bash
pocketone clone https://myapp.example.com            # into ./myapp
pocketone clone https://myapp.pockethost.io site --token ph_pat_...
```

Starts a local project from a running app, with nothing local to begin with: makes the folder (refusing one that isn't
empty; default: the host's first label, or `app` for localhost), adds the app as the project's default remote, signs
in like `link` (the same `--token`, `--token-stdin`, `--device` and `--no-browser` flags), and pulls the app's code as
`pull` does. A folder `clone` made is removed again if it fails before any file came down. Then `cd` in, run `bun install` (or npm)
if there's a `package.json`, and `pocketone dev`.

### `pull`

```bash
pocketone pull prod                              # pb_hooks, pb_migrations, pb_pages, pb_public, pb_templates, package.json, the lockfile, patches/
pocketone pull prod pb_hooks pb_public/index.html
pocketone pull prod --dry-run
```

Downloads files from a remote into the project: its code, never `pb_data` (the deploy API doesn't reach it; data goes
through the PocketBase API and backups). It reads the remote's tree once and downloads the files that differ from your
copy in bundles, so a pull is a few requests whatever the app's size, and files already the same stay as they are.
`clone` and `dev` download the same way. A remote that rate-limits (429) is asked again after the wait it gives.

### `logs`

```bash
pocketone logs prod
pocketone logs prod -n 20
```

Replays the last 100 lines (`-n`, `--lines`, 0 to 1000), then follows. Requests show as `GET /url → 200 (1.2 ms)` and
errors are marked `ERR`. PocketBase writes its logs in batches, so lines show up a few seconds late. The stream
reconnects by itself if it drops.

## Integrations

### Works with

| Extension | How they fit |
|---|---|
| [Remotes](../remotes/README.md) | Gives the commands their remotes, saved logins and CI tokens. The commands find deploy/v1 in the remote's whoami, and `restart` and `logs` use its remote/v1 (deploy requires it). |
| [OAuth Server](../oauth-server/README.md) | `pocketone login` signs in through the browser when the remote runs it. |
| [Tokens](../api-tokens/README.md) | Deploy registers the `deploy` and `deploy:read` scopes, so you can make API tokens for CI that can only deploy or only read. Add `remote` for `--restart` and `remote:read` for `dev`'s logs. |
| [Multisite](../multisite/README.md) | A multisite host can serve the same API for all its instances with its own backend: build it with `deploy.New` (below). PocketHost does this. |

### Building on Deploy

- **Go client.** `deploy.NewClient(ctx, rc)` takes a remote/v1 client (`remoteclient.Open`, from
  [ext/contracts/remote/v1/remoteclient](../contracts/remote/v1/remoteclient)) and finds its deploy API.
  `Deploy`, `Pull`, `Collect`, `Watch` and `NewSyncer` (two-way sync: `Sync`, `RemoteChanged`) are the commands'
  building blocks.
- **Your own host.** `deploy.New(deploy.Options{Prefix, Backend, Files, PlatformPaths})` builds the API.
  `Backend` decides which instance a request is for (`Lookup(r)`) and who it acts as (`Authenticate(r, inst)` →
  `Auth{UserID, Scopes, Via, TokenLabel}`, an `*AuthError`, or `ErrNoAccess` for a 404). `Files` returns the host's
  [instance.fs/v1](../contracts/instance/fs/v1/README.md) (Pocker and Docker provide it on the host scope:
  `fsv1.Contract.In(h.Scope)`), which gives each instance's folder, its `pb_cache/deploy` and its restarts. Serve it as
  deploy/v1 for the host's instances (`deployv1.Contract.ProvideForInstances`, `extkit.HostRoutes` in
  `multisite.Host.InstanceRoutes`); restart and logs are the host's remote/v1.
- **Restarts.** Your runtime should reload an instance by itself when its `pb_hooks` change (pocker's Manager
  does); deploy only restarts it (instance.fs/v1's `Restart`) when a client asks (`Client.Restart`, or `DeployOptions.Restart`).
- **Discovery.** Deploy provides the [deploy/v1](../contracts/deploy/v1/deploy.go) contract, which whoami lists, so
  clients find it at `/api/_c/deploy/v1`. A multisite host can provide it for its instances instead.

## Example

[`example/main.go`](example/main.go) is an app that both accepts deploys and makes them: the deploy API, API tokens, remotes and the deploy commands. Its comment walks through a first deploy against itself.

```go
// Command example is a PocketOne app that accepts deploys and can deploy: deploy/v1 (/api/_c/deploy/v1), remote/v1
// (restart, logs), API tokens, and the deploy/dev/pull/logs/restart commands.
//
//	go run ./example serve --http=127.0.0.1:8090                  # the remote
//	cd myproject && mkdir pb_hooks && echo 'routerAdd("GET", "/hi", (e) => e.string(200, "hi"))' > pb_hooks/main.pb.js
//	go run ./example link http://127.0.0.1:8090   # sign in in the browser as admin@example.com / password
//	go run ./example deploy
//	curl http://127.0.0.1:8090/hi
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password, app user user@example.com / password.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/api-tokens"
	"pocketone.dev/ext/deploy"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
	oauthserver "pocketone.dev/ext/oauth-server"
	"pocketone.dev/ext/remotes"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"

	// registered through their contracts (the standard set does this for you); deploys land next to pb_data
	exts := []extkit.Extension{kv.New(), apitokens.New(apitokens.Config{}), oauthserver.New(oauthserver.Config{}), remotes.New(remotes.Config{}),
		deploy.NewExtension(deploy.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		log.Fatal(err)
	}
	jsvm.MustRegister(app, jsvm.Config{}) // deployed pb_hooks and pb_migrations

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## Deploy API

deploy/v1, at `/api/_c/deploy/v1` (superusers, see Configure): the files only, on an app or a host. Whoami, restart
and logs are remote/v1's (`/api/_c/remote/v1`), which deploy requires.

| Route | What it does |
|---|---|
| `POST /check` | Takes a manifest, returns the hashes the server is missing. |
| `POST /blobs` | Gzipped `PHB1` bundles: `[sha256][uint32 length][bytes]`…, every hash verified, 64 MB per request. |
| `POST /commit` | Stage, swap in, record. `"restartNeeded": true` in the answer when migrations or packages wait for a restart; `"restart": true` in the request restarts after the swap. With `"partial": true` only the listed files (and `"delete"`) change; `"base"` (`{ path: hash, or "" for absent }`, what the client last saw for each) makes it refuse files changed on the server since, with 409 `{"changed": [paths]}`. |
| `GET`/`DELETE /files` | List or delete files (the code set, `node_modules`, `patches/`; never `pb_data` or `.git*`). |
| `GET`/`PUT /files/raw` | Download or upload one file (same reach). |
| `POST /files/bundle` | Download many files at once: `{"paths": [...]}` answers their contents as one gzipped bundle (the upload's format, each entry its sha256; at most 256 MB together). Paths it can't send are left out. |
| `GET /tree` | One folder of the code set (`?path=`, default the root) with a hash over everything below it; `hashOnly=1` for just the hash, `deep=1` to add every folder below it (`folders`). |

The protocol is the pockethost npm CLI's, so the same client deploys to PocketOne apps and PocketHost.

The instance's folder, the lock that keeps commits and file writes apart, and its restart come from
[instance.fs/v1](../contracts/instance/fs/v1/README.md), which deploy requires. On a single app deploy provides it as
the default (the app's own folder); a host that provides it for its instances replaces that.

## How it works

- Go module `pocketone.dev/ext/deploy`. [`example/main.go`](example/main.go) is an app that accepts
  deploys and can deploy (logins from [devusers](../devusers/devusers.go): admin@example.com / password).
- A deploy is a hash diff: the client sends a manifest, uploads only the missing files in bundles, then commits.
- On a single app the files are swapped in while it runs; a restart (when a client asks) is `app.Restart()`, which
  re-executes the process (`Config.Restart` overrides it; not on Windows).
- `Config.Dir` and `Config.StoreDir` move the deploy folder and the upload store; `Config.Prefix` moves the API.
- Logs on a single app come from its own `_logs` table; entries at error level and above are marked as stderr.
- The `node_modules` collector is [`nodemodules`](nodemodules/nodemodules.go), a port of the npm CLI's.

## License

MIT
