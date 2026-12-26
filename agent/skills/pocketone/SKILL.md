---
name: pocketone
description: >-
  Build and run an app with PocketOne, a community fork of PocketBase with extensions. Use when a project has a
  pocketone.yaml, runs the pocketone binary (serve, deploy, dev, clone, link, login, logs, upgrade), has a pb_pages/
  folder (.ets or .tsx templates, +layout, +config, +middleware; formerly PocketPages), or calls an API under
  /api/_c/. Also use when a PocketBase app wants something PocketOne adds: AI models for text, images, speech, music
  or video, chat, RAG and search ($llm), key-value settings ($kv), caching, subscriptions and payments (Stripe,
  Paddle, Creem), bulk mail, bounces, a dev mail inbox, point-in-time restore, API tokens, OAuth, an MCP endpoint,
  server-rendered pages, robots.txt, sitemap.xml, llms.txt, automatic TLS, signed S3 downloads, desktop builds, or many
  apps on one server. For writing an extension in ext/, use pocketone-extensions.
---

# PocketOne

PocketOne is a community fork of PocketBase, maintained by Ben Allfree and contributors
(Ben also created PocketHost, which runs it in production). It is not affiliated with or endorsed by the PocketBase
project. Its changes to PocketBase's own code ("core") are kept to hooks and a few
bug fixes; every feature is an **extension** in `ext/<name>/`, each its own Go module. The stock binary is
`pocketone` (built from `examples/pocketone`).

Words: everything in `ext/` is an **extension**, never a "plugin". **Standard extensions** ship in every `pocketone`
binary; the rest are **community extensions**. "Plugin" means only upstream's `plugins/` (jsvm, migratecmd, ghupdate)
and Pages' own plugin system (`+config.js` `plugins`).

This skill covers using PocketOne in an app, its pages included: for anything in `pb_pages/` (routes, ETS templates,
layouts, `ctx`, Pages plugins), read [pages.md](pages.md). Writing an extension and contributing it as a pull request
to `ext/<name>/` is the **`pocketone-extensions`** skill. Pages in the
dashboard at `/_/` (`pb_pages/_superdash/`) are the **`pocketone-superdash`** skill.

## Install

```bash
brew install pocketonehq/tap/pocketone     # macOS or Linux (formula in pocketonehq/homebrew-tap)
# or, macOS or Linux without Homebrew (on Linux: the .deb/.rpm/.apk package with a systemd service,
# https://pocketone.dev/docs/guides/linux-server; run it again to upgrade):
#   curl -fsSL https://pocketone.dev/install.sh | sh
# Windows (PowerShell, Scoop manifest in pocketonehq/scoop-bucket):
#   scoop bucket add pocketonehq https://github.com/pocketonehq/scoop-bucket
#   scoop install pocketone
# or: the zip for your platform from https://github.com/pocketonehq/pocketone/releases, on your PATH
# or from source:
git clone https://github.com/pocketonehq/pocketone.git
cd pocketone/examples/pocketone
go build -o pocketone .
```

`pocketone --version` (or `-v`) prints the PocketOne version and the PocketBase version under it, e.g. `0.0.2 (PocketBase 0.41.1)`. It reads no config, so it works even where `pocketone.yaml` or its `.env` wouldn't load.

## First run

Create the superuser before the first `serve` of a fresh data dir; otherwise `serve` opens the superuser install page
in a browser:

```bash
pocketone superuser upsert admin@example.com password --dir ./pb_data
pocketone serve --dir ./pb_data          # http://127.0.0.1:8090, dashboard at /_/
pocketone serve --dev --dir ./pb_data    # dev mode
# a server-rendered site from a starter kit:
pocketone pages starters                 # auth, daisyui, daisyui-docs, datastar, htmx, minimal (default), mvp
pocketone pages create myapp --starter htmx
cd myapp && pocketone serve --dev --dir ./pb_data
```

PocketOne reads the same `pb_data`, `pb_hooks`, `pb_migrations` and `pb_public` folders as PocketBase. To move an
existing app, back up `pb_data`, then point `--dir` at it. It adds `pb_cache` next to them: extensions' files they can
rebuild, never backed up or deployed, safe to delete (`pocketone cache clear`); gitignore it.

## How it differs from stock PocketBase

Same dashboard, collections, rules, REST and realtime APIs, JS hooks and migrations; PocketBase's docs still apply to
those, and they're here: [reference/pocketbase/](reference/pocketbase/README.md) is PocketBase's own documentation
(pocketbase.io/docs) as Markdown, one file per page, each starting with its pocketbase.io URL (all of it in
[llms-full.txt](reference/pocketbase/llms-full.txt)), and [reference/pocketbase/jsvm/](reference/pocketbase/jsvm/README.md)
is its JSVM reference (pocketbase.io/jsvm: every function and type pb_hooks see, with descriptions and examples). Read
them for collections, rules and filters, the Web API, auth, files, and hooks; read PocketOne's docs ([reference/docs/](reference/docs/)) for what PocketOne adds or changes. Where the
two differ for a PocketOne app, PocketOne's docs win. What changes:

- **Litestream is on by default.** The database is replicated with Litestream into `pb_data/litestream/`; restore from
  System → Point-in-time restore, `pocketone litestream restore`, or `pocketone remote litestream restore --at -2h`. `--litestream=false` turns it off.
- **Dev mode catches mail.** With `serve --dev` and no SMTP, mail goes to an inbox at http://127.0.0.1:8025 instead
  of `sendmail` (Mail Trap).
- **`pb_pages` is served** when the folder exists next to `pb_data` (`--pagesDir` picks another).
- **A config file**, `pocketone.yaml`, with secrets in a `.env` beside it. Without it, nothing changes.
- **Remote commands**: `login`, `link`, `remote`, `deploy`, `dev`, `pull`, `logs`, `restart`.
- **Agents and tokens**: an MCP endpoint at `/mcp`, long-lived API tokens (`pbt_…`) with scopes, and an OAuth server
  used by `pocketone login` and MCP sign-in.
- **`pocketone upgrade`** replaces the executable and keeps the old one as `pocketone-<version>`.
- **More globals in `pb_hooks` and page code**: `$llm`, `$kv`, `$bulkmail` and others
  ([JavaScript API](reference/docs/reference/javascript.md)).
- **Extension APIs are contracts** under `/api/_c/<id>/` (see [how they fit together](reference/docs/contracts/index.md)). `/mcp` and `/.well-known/*`
  are the only extension paths at the root. Responses carry `X-Powered-By: PocketOne <version>`.
- **Many instances**: a `multisite` section in `pocketone.yaml` makes `pocketone serve` a host for many instances
  (as isolates with Pocker, in containers with Docker, or both).

## Commands

The `pocketone` binary has PocketBase's commands (`serve`, `superuser`, `migrate`) and flags, plus these. Each flag is
on the commands that read it, so put it after the command name; only `--config` and `--env-file` are on every command.
`pocketone <command> --help` or [the CLI reference](reference/docs/reference/cli.md) has the rest.

| Command | What it does |
|---|---|
| `serve [domains]` | Starts the server. `--http`, `--https`, `--origins`, `--publicDir`, `--pagesDir`, `--litestream`, `--autotls`, and the app flags (`--dir`, `--dev`, `--hooksDir`, `--migrationsDir`, `--jsvm`). |
| `superuser create\|upsert\|update\|delete\|otp\|ips` | Manage superusers. |
| `pages create <name> [--starter kit]`, `pages starters` | A new `pb_pages` folder from a starter kit. |
| `config [--json]`, `config check` | List every `pocketone.yaml` section with defaults; check a file and its `$VAR`s. |
| `clone <url>` | Start a local project from a running app: make the folder, link, sign in and pull its code. |
| `check` | List what in an app folder won't work on PocketOne and the newest PocketBase. |
| `desktop build` | Build the app as a native desktop app (`--all` for every platform). |
| `cache`, `cache clear` | Show or empty `pb_cache`. |
| `extensions migrations`, `extensions migrate` | List, apply or revert the extensions' own migrations. |
| `link <url> [token]` | Add a remote (default name `default`, `--name`) and sign in. |
| `login [remote]`, `logout [remote]` | Sign in as a superuser (browser OAuth, opening the superuser form; `--device`; a superuser's email and password when the remote has no OAuth server; `--token`, `--token-stdin`); forget the login. |
| `remote add <name> <url> [--default]`, `list`, `default`, `rm`, `whoami`, `status`, `logs`, `restart` | Manage remotes; inspect an app. |
| `remote <contract> <op>` | Every contract operation an app offers, e.g. `remote litestream status`, `remote litestream restore --at -2h`, `remote settings`, `remote bulkmail`, `remote mail suppression`. |
| `deploy [remote]` | Upload changed `pb_*` files (not `pb_data`), `package.json`, `bun.lock(b)`, `patches/` and production `node_modules`. `--restart`, `--dry-run`, `--out <dir>`, `-i`/`-e`, `--no-node-modules`. Stops and lists files that changed on the remote since the last deploy, pull or dev; `--force` overwrites them. |
| `dev [remote]` | Two-way sync with a remote and stream its logs. `--prefer local\|remote`, `--push-only`, `--poll`, `--no-logs`. Type `r` and Enter to restart. |
| `pull [remote] [paths...]` | Download files from a remote (`--dry-run`). |
| `logs [remote] [-n lines]` | Stream a remote's app logs. |
| `restart [remote]` | Restart a remote so new migrations and packages apply. |
| `litestream status`, `litestream restore --at <time> [--to file]` | Local point-in-time restore (in place runs on the next start). |
| `token create\|list\|revoke\|scopes` | API tokens (`pbt_…`). |
| `oauth clients` | OAuth server clients. |
| `template list`, `template eject [set] [--force]` | Extensions' page templates (`oauth`: the sign-in screens): list them, or copy them to `pb_templates/<set>/` to edit; eject asks before overwriting your changes. |
| `upgrade [-y] [--backup]` | Move to the latest release (prereleases included; asks before stable → prerelease). |
| `docker seed\|update` | Release binaries for the Docker runtime (host mode only). |

Root flags `--config <path>` and `--env-file <path>` pick the config file and its `.env`.

## Deploy workflow

```bash
pocketone clone https://myapp.example.com     # no local copy yet: make ./myapp, link, sign in, pull its code
pocketone link https://myapp.example.com      # add remote "default" and sign in
pocketone deploy                              # changed files only; hooks, pages, public go live at once
pocketone deploy --restart                    # restart if migrations or packages changed (use in CI)
pocketone dev                                 # live two-way sync while you work
pocketone logs -n 200
```

- A command with no remote uses the default remote, else the only one, else the one called `default`. Any command
  also takes a URL instead of a name.
- Deploy never restarts on its own. Migrations and packages apply when the app starts: `--restart`,
  `pocketone restart`, or `r` in `dev`.
- `dev` keeps state in `.pocketone/` and puts the remote's side of a conflict in `.pocketone/conflicts/`; list files
  to leave out in `.pocketoneignore`.
- Login is the browser OAuth grant (`--device` on headless machines), a superuser's email and password when the remote has no OAuth server (stock PocketBase, or `oauth-server` off), an API token, or a superuser's own token (dashboard → `_superusers` → the superuser → Impersonate). With MFA on, the password login also asks for a one-time code the app emails; an agent that can't read that email needs a token.

## pocketone.yaml

- Found in the working directory, then next to the executable; `--config` picks another. The `.env` is found beside
  it; `--env-file` picks another. Relative paths are relative to the file's folder.
- Each top-level key is a section owned by one extension. An unknown key, a duplicate section, a wrong type or an
  unset `$VAR` stops startup. An empty section means all defaults.
- **Flags win** over the file; the file only changes defaults.
- `$VAR` / `${VAR}` reads the `.env` first, then the environment (`$$` is a literal `$`). The `.env` is never put in
  the process environment, so JS hooks (`$os.getenv`) don't see it unless the name is in `app.env_allow`.

```yaml
server:                          # what serve reads
  http: 127.0.0.1:8090
  origins: ["*"]
  public_dir: ./pb_public
app:                             # what every command that opens the app reads
  dir: ./pb_data
  hooks_dir: ./pb_hooks
  env_allow: [STRIPE_KEY]
litestream:
  retention: 168h
autotls:
  auto: true
  email: ops@example.com
  dns:
    provider: cloudflare
    api_token: $CF_API_TOKEN      # from the .env
providers:                        # pick a provider when several extensions provide a contract
  vacuum/v1: my-vacuum
```

Most extensions have a section with their name. `app` and `server` are PocketBase's own settings, and `quickjs` the JS
engine's. A host also has `multisite`, `instances`, `pocker` or `docker`. Run `pocketone config` to see every section
with its defaults, and read [reference/docs/config-reference.md](reference/docs/config-reference.md) for every key.

## Extensions

In `pocketone`: **yes** = on in the stock binary (a few wait for a flag, a setting or dev mode); **host** = used when
`pocketone.yaml` has a `multisite` section; **Go build** = add it to your own `main.go`; **planned** = no code yet.
Each one's page is `reference/docs/extensions/<name>/index.md`, with the name in brackets. For Pages, start with
[pages.md](pages.md).

<!-- skill:extensions (generated by site/sync from each extension's README; don't edit) -->

| Extension | In `pocketone` | What it's for |
|---|---|---|
| **Standard extensions** |  |  |
| Access (`access`) | yes | The app's policy: which auth collections, and which of their records, hold which contract scopes. Extensions ship defaults; a superuser switches them off and adds permissions in the dashboard. |
| Amazon SES (`ses`) | yes | Amazon SES bounces and complaints, received through SNS and raised as mail feedback events. |
| API Tokens (`api-tokens`) | yes | Long-lived API tokens with scopes. |
| API URL (`api-url`) | yes | One setting for the address this app is reached at, for links and webhook addresses, when the Application URL is a separate site. |
| Auto TLS (`autotls`) | yes | Certificates on demand and wildcards through ACME. |
| Bulk Mail (`bulkmail`) | yes | Campaigns to your app's own users, with audiences from a collection, a view or SQL. |
| Cache (`cache`) | yes | Cache buckets for every app in the process from one shared store: bytes or Go values, a budget per bucket, LRU/MRU/FIFO/LIFO eviction, TTLs, a cold disk tier that keeps identical values once. |
| Check (`check`) | yes | pocketone check lists what to change before an app runs on PocketOne and the newest PocketBase. |
| Config (`config`) | yes | The pocketone.yaml config file, with secrets in a .env beside it. |
| Deploy (`deploy`) | yes | pocketone deploy, dev, pull and logs, and the deploy API. |
| Desktop (`desktop`) | yes | Build your PocketOne app into a native desktop app for macOS, Windows and Linux, one executable each, from any machine. |
| JSVM (`jsvm`) | yes | PocketOne's JS engine: one QuickJS VM per app, real globals, async handlers, hard limits. |
| Key-Value Store (`kv`) | yes | Named JSON values for an app's settings and state, with no collection or migration. On by default. |
| Litestream (`litestream`) | yes | Point-in-time restore of your database, to any second of the last 72 hours. On by default. |
| LLM (`llm`) | yes | Cloud models for your app: text, pictures, speech, transcription, alignment, music, video and embeddings from Vultr, Cloudflare, OpenRouter or any OpenAI-compatible API. |
| LLM Chat (`llm-chat`) | yes | Stored conversations with a language model: $llm.chat.open(id).sendAsync(text), with history and summaries. |
| LLM Search (`llm-search`) | yes | RAG and hybrid search: knowledge bases (buckets) of files, folders, zips, web pages, Git repositories and collections; $llm.search, and enrich to ground $llm calls in them. |
| llms.txt (`llms-txt`) | yes | A generated /llms.txt that tells AI agents what your app is and how to reach it: your preamble plus sections extensions and pb_hooks add. |
| MCP (`mcp`) | yes | An MCP endpoint at /mcp so agents can manage your app and call its tools. |
| OAuth Server (`oauth-server`) | yes | An OAuth 2.1 authorization server, so the CLI and MCP clients can sign in and get API tokens. |
| Pages (`pages`) | yes | Server-rendered pages from a pb_pages folder. |
| Remotes (`remotes`) | yes | Named remotes and saved logins for the pocketone command. |
| robots.txt (`robots-txt`) | yes | A generated /robots.txt that keeps crawlers out of the admin, private paths and staging apps, with rules from Settings, extensions and pb_hooks. |
| S3 Fallback (`s3-fallback`) | yes | A default bucket for uploads and backups when an instance has no S3 of its own. |
| S3 Redirect (`s3redirect`) | yes | File downloads as short-lived signed S3 redirects. |
| Settings (`settings`) | yes | One API for the settings an app's admins change for its extensions. On by default. |
| sitemap.xml (`sitemap-xml`) | yes | A generated /sitemap.xml listing your app's pages for search engines: Pages' pages, pb_public's HTML files and URLs from Settings, extensions and pb_hooks. |
| Templates (`templates`) | yes | Theme an extension's own pages (the OAuth sign-in screens): eject its templates to pb_templates and edit them. |
| UI Cache (`uicache`) | yes | Dashboard cache headers that let updates through browsers and CDNs. On by default. |
| Upgrade (`upgrade`) | yes | pocketone upgrade to the latest release, keeping the old executable. |
| Vacuum (`vacuum`) | yes | Compact your app's SQLite databases on a schedule, so space freed by deleted records goes back to the disk. |
| **Run many instances** |  |  |
| Docker (`docker`) | host | A host provider that runs each instance in its own container. |
| Edge (`edge`) | host | Forwards each request to the edge that owns the instance. |
| Firewall (`firewall`) | host | Peer allow-lists, trusted proxies and rate limits for a host. |
| Mothership (`mothership`) | host | A control plane and its edges, across regions. |
| Multisite (`multisite`) | host | Many instances behind one listener, routed by hostname, run by one provider. |
| Pocker (`pocker`) | host | Hundreds of PocketBase instances in one Go process, routed by hostname. |
| Sandbox (`sandbox`) | host | Limits what one tenant can reach on a shared host: other tenants, the host's network and files, memory and CPU time. |
| Schedules (`schedules`) | planned | Planned. Scheduled webhooks that wake sleeping instances. |
| Stats (`stats`) | host | Measures disk use and last request for each instance a host serves. |
| **Services for your instances** |  |  |
| Mail Relay (`mailrelay`) | Go build | Outgoing mail for instances without SMTP, through your relay, with limits. |
| Server Timing (`servertiming`) | host | Server-Timing headers for each step of a request. |
| **Sell it as a service** |  |  |
| Billing (`billing`) | Go build | Sell subscriptions and one-time purchases through any payment processor: SKUs, checkout, webhooks, entitlements and a Billing page in the dashboard. |
| Creem (`creem`) | Go build | Sell through Creem with Billing, with Creem as merchant of record. |
| Lemon Squeezy Adapter (`tenant-billing-ls`) | planned | Planned. Lemon Squeezy as the billing provider. |
| Multitenant (`tenants`) | planned | Planned. Accounts that own instances: quotas, owner logins, tokens and an API. |
| Multitenant Billing (`tenant-billing`) | planned | Planned. Plans, quotas and the billing provider hook for Multitenant. |
| Paddle (`paddle`) | Go build | Sell through Paddle Billing with Billing. Paddle is the merchant of record: it collects and files sales tax and VAT and handles disputes. |
| Stripe (`stripe`) | Go build | Sell through Stripe Checkout with Billing, with Stripe Managed Payments (Stripe as merchant of record) on by default. |
| **For extension authors** |  |  |
| Bundle (`bundle`) | Go build | An app's hooks, migrations and public files embedded in the binary. |
| Dev Users (`devusers`) | Go library | Local testing only: a superuser and a user with password "password". |
| Extension Kit (`extkit`) | Go library | The extension contract: one extension works on every app, standalone or hosted. |
| Mail Trap (`mailtrap`) | yes | Dev mode: mail from an app without SMTP lands in a built-in inbox. |
| Standard Set (`standard`) | yes | The extensions every PocketOne app has, as one set a host configures. |
| Superdash (`superdash`) | yes | A dashboard at /_/ that superusers and your app's own users sign in to. Extensions and your app can add pages. An early version. |

<!-- /skill:extensions -->

To turn a standard extension off, set `enabled: false` in its `pocketone.yaml` section; extensions that require it
turn off too, and the startup lines say why.

## Reference index

Plain-Markdown copies of pocketone.dev, regenerated by `site/sync`.

- Start: [overview and what PocketOne adds](reference/docs/overview.md), [installation](reference/docs/installation.md),
  [PocketBase docs pointer](reference/docs/pocketbase.md)
- Config: [pocketone.yaml reference](reference/docs/config-reference.md)
- Extensions: [index](reference/docs/extensions/index.md), each at `reference/docs/extensions/<name>/index.md`;
  guide: [Pocker](reference/docs/extensions/pocker/pocker.md)
- Commands: [every command and flag](reference/docs/reference/cli.md)
- JavaScript: [the globals and hooks PocketOne adds](reference/docs/reference/javascript.md)
- MCP: [every tool](reference/docs/reference/mcp.md)
- Contracts: [how they work, and what each promises](reference/docs/contracts/index.md). Each one's page is
  `reference/docs/contracts/<id>/index.md`; the ids are below.
- Building `pb_pages` pages: [pages.md](pages.md). Writing an extension: the `pocketone-extensions` skill.

### Contract ids

<!-- skill:contracts (generated by site/sync from ext/contracts; don't edit) -->

- **Wire** (HTTP, `pocketone remote`, MCP): `api-tokens.verify/v1`, `api-tokens/v1`, `billing/v1`, `bulkmail/v1`, `cache.clear/v1`, `deploy/v1`, `instance.watch/v1`, `litestream/v1`, `llm.align/v1`, `llm.chat/v1`, `llm.embed/v1`, `llm.image/v1`, `llm.ledger/v1`, `llm.music/v1`, `llm.search/v1`, `llm.speech/v1`, `llm.text/v1`, `llm.transcribe/v1`, `llm.video/v1`, `mail.feedback.ses/v1`, `mail.feedback/v1`, `mail.suppression/v1`, `oauth/v1`, `remote/v1`, `settings/v1`, `vacuum/v1`
- **Internal** (only code in the app): `access/v1`, `api-tokens.issue/v1`, `api-url/v1`, `cache/v1`, `cli.commands/v1`, `gate/v1`, `http.wrap/v1`, `instance.fs/v1`, `instance.lookup/v1`, `instance.resolve/v1`, `instance.source/v1`, `instance.status/v1`, `instance.tokens/v1`, `kv/v1`, `llmstxt/v1`, `mail.fallback/v1`, `mcp/v1`, `pages/v1`, `payments/v1`, `robotstxt/v1`, `runtime/v1`, `sitemapxml/v1`, `superdash.pages/v1`, `templates/v1`, `tls/v1`

<!-- /skill:contracts -->
