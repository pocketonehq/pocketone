# PocketOne changelog

PocketOne's own changes, newest first: core, the `pocketone` binary, the site, and anything that isn't one
extension's. Each extension keeps its own changelog in its folder (`ext/<name>/CHANGELOG.md`); a release here lists
every extension that got a new version, with a link to its changes. Upstream PocketBase's changes are in
[CHANGELOG.pocketbase.md](CHANGELOG.pocketbase.md); each release here says which PocketBase version it's built on.

## How this file is kept

- **Every commit to `main` with a user-visible change adds its line under `## Unreleased` in the same commit:** a
  feature, a fix, a changed behavior or default, a removal, or a new upstream PocketBase version. Docs-only and
  internal changes don't need one. **A change to one extension goes in that extension's `CHANGELOG.md` instead**, under
  its own `## Unreleased`, with the same headings ([Changelogs](docs/extensions.md#changelogs)).
- **Group lines under these headings, in this order, and leave out empty ones:**
  - **Highlights:** written when the release is cut, never per commit: the two to four changes a reader should hear
    about first (a new feature or extension, a big change), each a bold lead and a sentence or two with a link. Every
    release that adds something has one, so nothing new hides in the Extensions list.
  - **Upgrading:** what someone on the previous release must do, as steps. Required for anything breaking.
  - **Added**
  - **Changed**
  - **Fixed**
  - **Extensions:** written by the release step, never by hand: each extension's new version, linked to its changes.
  - **PocketBase:** the upstream version this is built on, when it changes.
- **Write for someone running the binary:** what changed and what to do, with the command, flag or config key.
- **One line per change.** GitHub shows every newline as a line break, so don't hard-wrap lines.
- **Cutting a release:** the next one is always being made. On every push to `main`, `.github/workflows/next-release.yml`
  stamps the changelogs on a side branch, runs the whole release check on it, builds every target and uploads them to a
  draft release. Releasing publishes the newest one that passed.
  1. When the release adds something, write its **Highlights** under `## Unreleased` here. A release with a user-facing
     new feature also gets a blog post written from them: `site/pb_pages/(main)/blog/pocketone-vX-Y-Z.md` (front matter
     `title`, `description`, `date` (with its time: `2026-12-27T21:33:54-08:00`), `author`, `tags: release`, and `image`, a picture of its subject: see Link previews in [site/README.md](site/README.md#layout)), what's new and why it matters, the upgrade steps if any,
     and links to the docs and the release. A maintenance release (fixes only) gets no post. Push both to `main` and wait
     for the candidate that has them; the post goes live with that push.
  2. `examples/pocketone/release.sh --status` shows the candidate that is ready, the commits on `main` it leaves out, and
     what is still running or failed.
  3. `examples/pocketone/release.sh vX.Y.Z` releases it: it checks everything again, pushes the tag, publishes the draft
     (which starts its announcement in GitHub Discussions, under Announcements), then updates Homebrew and Scoop. If it
     stops part way, run it again.

  The version is the number after the last release; for another one, put it in `.github/next-version` (`v0.1.0`). Never
  stamp a version by hand. Stamping (`go run ./.github/extensions prepare-release`) raises the version of every extension
  with lines under its `## Unreleased` (minor when it has upgrade steps, else patch), stamps that section with it, and
  renames this file's `## Unreleased` to `## vX.Y.Z (YYYY-MM-DD)` with an Extensions list. Once the tag is pushed,
  `.github/workflows/after-release.yml` brings those sections back to `main`; lines added since stay under
  `## Unreleased`. Release notes are this file's section for the version, with its links pointing at the release on
  GitHub, below a link to the blog post (when there is one) and the install and upgrade steps
  (`examples/pocketone/release-header.md`).

## Unreleased

## v0.0.1-alpha.21 (2026-12-30)

### Extensions

- [Superdash](ext/superdash/CHANGELOG.md#003-2026-12-30) 0.0.2 → 0.0.3

## v0.0.1-alpha.20 (2026-12-30)

### Extensions

- [JSVM](ext/jsvm/CHANGELOG.md#032-2026-12-30) 0.3.1 → 0.3.2

### PocketBase

- Built on PocketBase v0.44.0 ([CHANGELOG.pocketbase.md](CHANGELOG.pocketbase.md)):
  - Saving an auth record with a new token key returns `tokenKeyChanged: true`, so a client knows its earlier tokens no longer work. Auth collections can't have a field with that name.
  - Providers that have no username, such as Google and Microsoft, now give one made from the person's display name (`johndoe`) to a collection that maps the OAuth2 username field.
  - An all-in-one OAuth2 sign-in asks for confirmation when the browser says it was started from another site.
  - Hooks have the string helpers in `$inflector`, and Go has `inflector.Slugify`.

## v0.0.1-alpha.19 (2026-12-29)

### Fixed

- Concurrent requests to refresh a token or request an email change no longer race when the route first handles authenticated requests. Thanks to @xhmax1018 ([pull request 22](https://github.com/pocketonehq/pocketone/pull/22)).
- The same race is fixed for custom routes that use `$apis.requireSuperuserOrOwnerAuth()` (`apis.RequireSuperuserOrOwnerAuth("")` in Go) with the default path parameter.

### Extensions

- [Billing](ext/billing/CHANGELOG.md#022-2026-12-29) 0.2.1 → 0.2.2
- [Check](ext/check/CHANGELOG.md#010-2026-12-29) 0.0.3 → 0.1.0 (has upgrade steps)
- [JSVM](ext/jsvm/CHANGELOG.md#031-2026-12-29) 0.3.0 → 0.3.1
- [LLM Search](ext/llm-search/CHANGELOG.md#022-2026-12-29) 0.2.1 → 0.2.2
- [OAuth Server](ext/oauth-server/CHANGELOG.md#030-2026-12-29) 0.2.0 → 0.3.0 (has upgrade steps)
- [Pages](ext/pages/CHANGELOG.md#041-2026-12-29) 0.4.0 → 0.4.1
- [Sandbox](ext/sandbox/CHANGELOG.md#008-2026-12-29) 0.0.7 → 0.0.8
- [Superdash](ext/superdash/CHANGELOG.md#002-2026-12-29) 0.0.1 → 0.0.2

## v0.0.1-alpha.18 (2026-12-27)

### Highlights

- **Node and web APIs in hooks.** Hooks and page code have `fetch`, streams, `crypto.subtle`, workers, `WebAssembly` and many of Node's built-in modules, so npm packages such as `pdfkit`, `axios` and `jsonwebtoken` run in them ([JS engine](ext/jsvm/CHANGELOG.md), [examples](https://pocketone.dev/blog/web-and-node-apis-in-your-hooks)).
- **Files page (new).** Superusers can read the app's code and logs on the server and download them, from either dashboard, the command line or MCP ([Files](https://pocketone.dev/docs/files)).
- **`--remote` in place of `pocketone remote`.** Commands run on the app in your folder, and `--remote` runs them on an app you linked. Each one prints which app it uses, and one that deletes data on a linked app asks first ([Remote CLI](https://pocketone.dev/docs/remote)).
- **Superdash and roles (new).** Every app has a second dashboard, Superdash. PocketBase's dashboard stays the default, and the extensions' settings pages are in both. Your app's own users can sign in to either one if you let them, and roles such as Editor decide what they can do there ([Superdash](https://pocketone.dev/docs/superdash), [roles](https://pocketone.dev/docs/superdash/roles)).
- **PocketPress (new).** A starter kit for a blog and CMS, with authors, editors, admins and comments. `pocketone pages create myblog --starter pocketpress` makes one ([PocketPress](https://pocketone.dev/docs/starters/pocketpress)).

### Upgrading

- **Commands run on the app in your folder, and `pocketone remote` is gone.** `pocketone remote settings list` is `pocketone settings list --remote`, and `-r prod` is `--remote=prod`. `pocketone logs` and `pocketone restart` need `--remote` to reach the linked app. The steps are in the changelogs of [Remotes](ext/remotes/CHANGELOG.md) and [Deploy](ext/deploy/CHANGELOG.md).
- **Access is now Scopes:** rename `access:` to `scopes:` in `pocketone.yaml`. The app doesn't start until you do. What you saved in the dashboard is kept. [Its upgrade steps](ext/scopes/CHANGELOG.md) have the Go names.
- **`$apiTokens` is now `$scopes`:** if your hooks or API rules use token scopes, follow [API Tokens' upgrade steps](ext/api-tokens/CHANGELOG.md).
- **Key-Value Store:** only code in the app reaches it: its HTTP API, `pocketone remote kv`, MCP tools and token scopes are gone. Follow [its upgrade steps](ext/kv/CHANGELOG.md).
- **Turning the Key-Value Store off** (`kv: {enabled: false}`) now turns off the extensions that keep their settings in it: Scopes, API URL, Billing, Bulk Mail, Creem, LLM, LLM Search, llms.txt, OAuth Server, Paddle, robots.txt, Amazon SES, sitemap.xml, Stripe and Superdash. Remove the switch if you use any of them. Go builds that register one of these add `kv.New()`.
- The WASM extension (`ext/wasm`, `$wasm`) is gone. PocketOne's JS engine now has the standard `WebAssembly` API and Node's `node:wasi`, which run the same `.pb.wasm` files. Before upgrading an app that uses `$wasm`:
  1. Load each program from its file, `const markdown = require(__hooks + "/markdown.pb.wasm")` or `import * as markdown from "./markdown.pb.wasm"`, and replace `await $wasm.run.async("markdown", input)` with `markdown.runJSON(input)` when the input and the output are JSON, or `markdown.run(text)` when they're text; `$wasm.call.async("markdown", "fn", input)` becomes `markdown.runJSON(input, "fn")`. A failed call throws an `Error` with the program's stderr in its message; there's no `WasmError`. See [WebAssembly](ext/jsvm/wasm/docs/index.md).
  2. A program now runs on the app's JS thread, with the app's time and memory limits. Move one that takes long into a `Worker`.
  3. Remove a `wasm` section from `pocketone.yaml`; the app doesn't start with it.
  4. In Go, `set.WASM` is gone. The MCP tool `wasm_list_modules` is gone too.
- **Commands go with their extension:** an extension turned off in `pocketone.yaml` no longer has its commands. `pages` and `litestream` used to stay, and the commands for linked apps now need [Remotes](ext/remotes/README.md) on. If a command you use is gone, turn its extension back on.
- `pocketone docker seed` and `docker update` are there only when `pocketone.yaml` has a `docker` section, which they need anyway. Run them in the folder that has the file, or pass `--config`.
- In Go, an extension provides its commands through [`cli.commands/v1`](ext/contracts/cli/commands/v1/README.md) instead of `app.RootCmd`: `clicmdv1.Provide(app, cmd)` in `Register`. An app that registers extensions without the standard set calls `clicmdv1.Mount(app, app.RootCmd)` after `extkit.Setup` to get their commands.
- In Go, an extension that replaces a command another extension provides, such as `deploy` or `settings list`, now needs the choice in `pocketone.yaml`: `providers: {cli.commands/v1: {"settings list": myextension}}`. The app doesn't start without it.
- **Commands that delete data or can't be taken back ask first when you run them with `--remote`:** `litestream restore`, `bulkmail start` and `cancel`, `billing cancel`, `refund` and `revoke`, `llm search delete`, `remove` and `prune`, and `llm chat forget` and `forget-where`. Add `--yes` in scripts and CI, where they stop without it.
- In Go, a `cli.commands/v1` command that calls an app sets `Remote: true` to get the `--remote` flag. One that deletes data or can't be taken back also sets `Destructive: true`, so it asks first.
- `vacuum: {enabled: false}` turns [Vacuum](ext/vacuum/README.md) off, **Compact now** included. It used to mean no schedule; remove the line to keep that.

### Added

- **Files.** Superusers can look at the app's folder on the server from both dashboards: list folders, read code and logs as text, and download files, or folders as a ZIP. It's read-only, and `pb_data` shows names and sizes. `pocketone files` and the MCP tools do the same ([Files](ext/files/README.md)). `files: {enabled: false}` turns it off.
- **Commands that download a file save it.** It goes to the current folder under the name the app gives it, or where `--output` (`-o`) says; `-o -` writes it to standard output.
- **Go: `extkit.RawOut` has `Name` and `Size`,** for a contract operation that answers with a file to download.
- Say what your app's code can do for people with `$scopes.declare`, and check it with `$scopes.can` and `@request.auth.scopes` in API rules ([Scopes](ext/scopes/README.md)). [Roles](ext/roles/README.md) put scopes together under a name, such as Editor, for a superuser to give to people. Both are in every app.
- [Superdash](ext/superdash/README.md), a second dashboard, is in every app. PocketBase's dashboard stays the default at `/_/`; **Try the new Superdash!** at its top switches, and each superuser's choice is saved with their account. It has the pages for PocketBase's features and for the extensions, and the extensions' screens stay in PocketBase's dashboard too. To let your app's own users sign in to it at `/_/login`, turn on **Superdash** on their collection's Sign-in tab. `superdash: {enabled: false}` turns it off.
- Agent Skills: a third skill, `pocketone-superdash`, teaches coding agents to add pages to [Superdash](ext/superdash/README.md). Update with `/plugin marketplace update pocketone` or `npx skills add pocketonehq/pocketone`.
- The Desktop and Mail Trap extensions can be turned off: `desktop: {enabled: false}`, `mailtrap: {enabled: false}`.
- pocketone.dev has a dark theme. It follows your system's setting, and the button in the header picks light or dark.

### Changed

- **`serve`, `superuser` and the other commands that open your app also work in a folder inside it, such as `pb_hooks`.** Before, they made a new `pb_data` there. To make a new app in a folder inside another one, run `pocketone serve --dir=pb_data` there the first time.
- MCP tools that delete data or can't be taken back, such as `litestream_restore` and `billing_refund`, now tell the client so. It can ask you before it calls one.
- **No JS limits on your own app.** An app run by the `pocketone` binary has no limit on its hooks' memory, running time, `sleep()` or recursion below 40,000 calls, as with PocketBase. Before, JS stopped at 64 MiB, 5 seconds of computing or 30 seconds in all, and `sleep()` returned after 10 seconds. To keep the old limits, set `app: js_limits: {memory: 64MiB, task_time: 5s, task_wall: 30s, await_time: 15m}` in `pocketone.yaml`. Apps on an isolates host keep their limits.
- Hooks written for PocketBase get the same sort order, error messages, `Buffer`, `require("util")` and bytes in JSON here. See [the JS engine's changes](ext/jsvm/CHANGELOG.md).
- `enabled: false` in an extension's `pocketone.yaml` section now always means it isn't loaded. S3 Fallback, S3 Redirect and Litestream used to load and do nothing. `--litestream` and `--s3Redirect` still win over the file.

### Fixed

- An app that has stopped is freed from memory. Before, any contract call an app made kept it in memory until the process ended, so on a multisite host every stopped or restarted instance added to it.
- The `pocketone` Agent Skill lists every extension and contract. It was missing 32 contracts, among them `billing/v1`, `cache/v1`, `kv/v1` and all the AI ones, and its description now names those features. Update with `/plugin marketplace update pocketone` or `npx skills update pocketone`.
- `bulkmail: {enabled: false}`, `cache: {enabled: false}` and `llm: {enabled: false}` turn the extension off. They were accepted and ignored.
- **Security:** saves that replace the same record's file at the same time no longer leave the replaced files in storage. Anyone allowed to update a file field could fill the disk this way. Files already left behind stay there. Saving a new file to a record that was deleted during the upload now returns an error; it used to succeed and leave the file behind.

### Extensions

- [API Tokens](ext/api-tokens/CHANGELOG.md#050-2026-12-27) 0.4.0 → 0.5.0 (has upgrade steps)
- [API URL](ext/api-url/CHANGELOG.md#002-2026-12-27) 0.0.1 → 0.0.2
- [Billing](ext/billing/CHANGELOG.md#021-2026-12-27) 0.2.0 → 0.2.1
- [Bulk Mail](ext/bulkmail/CHANGELOG.md#030-2026-12-27) 0.2.0 → 0.3.0 (has upgrade steps)
- [Cache](ext/cache/CHANGELOG.md#012-2026-12-27) 0.1.1 → 0.1.2
- [Check](ext/check/CHANGELOG.md#003-2026-12-27) 0.0.2 → 0.0.3
- [Config](ext/config/CHANGELOG.md#012-2026-12-27) 0.1.1 → 0.1.2
- [Creem](ext/creem/CHANGELOG.md#004-2026-12-27) 0.0.3 → 0.0.4
- [Deploy](ext/deploy/CHANGELOG.md#030-2026-12-27) 0.2.3 → 0.3.0 (has upgrade steps)
- [Desktop](ext/desktop/CHANGELOG.md#004-2026-12-27) 0.0.3 → 0.0.4
- [Edge](ext/edge/CHANGELOG.md#004-2026-12-27) 0.0.3 → 0.0.4
- [Files](ext/files/CHANGELOG.md#001-2026-12-27) 0.0.1 (new)
- [Fleet Map](ext/fleet-map/CHANGELOG.md#001-2026-12-27) 0.0.1 (new)
- [JSVM](ext/jsvm/CHANGELOG.md#030-2026-12-27) 0.2.2 → 0.3.0 (has upgrade steps)
- [Key-Value Store](ext/kv/CHANGELOG.md#010-2026-12-27) 0.0.1 → 0.1.0 (has upgrade steps)
- [Litestream](ext/litestream/CHANGELOG.md#020-2026-12-27) 0.1.0 → 0.2.0 (has upgrade steps)
- [LLM](ext/llm/CHANGELOG.md#021-2026-12-27) 0.2.0 → 0.2.1
- [LLM Search](ext/llm-search/CHANGELOG.md#021-2026-12-27) 0.2.0 → 0.2.1
- [llms.txt](ext/llms-txt/CHANGELOG.md#003-2026-12-27) 0.0.2 → 0.0.3
- [Mail Relay](ext/mailrelay/CHANGELOG.md#002-2026-12-27) 0.0.1 → 0.0.2
- [Mail Trap](ext/mailtrap/CHANGELOG.md#002-2026-12-27) 0.0.1 → 0.0.2
- [MCP](ext/mcp/CHANGELOG.md#010-2026-12-27) 0.0.3 → 0.1.0 (has upgrade steps)
- [Mothership](ext/mothership/CHANGELOG.md#003-2026-12-27) 0.0.2 → 0.0.3
- [OAuth Server](ext/oauth-server/CHANGELOG.md#020-2026-12-27) 0.1.0 → 0.2.0 (has upgrade steps)
- [Paddle](ext/paddle/CHANGELOG.md#004-2026-12-27) 0.0.3 → 0.0.4
- [Pages](ext/pages/CHANGELOG.md#040-2026-12-27) 0.3.0 → 0.4.0 (has upgrade steps)
- [Pocker](ext/pocker/CHANGELOG.md#017-2026-12-27) 0.1.6 → 0.1.7
- [Remotes](ext/remotes/CHANGELOG.md#020-2026-12-27) 0.1.2 → 0.2.0 (has upgrade steps)
- [robots.txt](ext/robots-txt/CHANGELOG.md#011-2026-12-27) 0.1.0 → 0.1.1
- [Roles](ext/roles/CHANGELOG.md#001-2026-12-27) 0.0.1 (new)
- [Sandbox](ext/sandbox/CHANGELOG.md#007-2026-12-27) 0.0.6 → 0.0.7
- [Scopes](ext/scopes/CHANGELOG.md#010-2026-12-27) 0.0.1 → 0.1.0 (has upgrade steps)
- [Amazon SES](ext/ses/CHANGELOG.md#011-2026-12-27) 0.1.0 → 0.1.1
- [sitemap.xml](ext/sitemap-xml/CHANGELOG.md#003-2026-12-27) 0.0.2 → 0.0.3
- [Standard Set](ext/standard/CHANGELOG.md#020-2026-12-27) 0.1.5 → 0.2.0 (has upgrade steps)
- [Stripe](ext/stripe/CHANGELOG.md#004-2026-12-27) 0.0.3 → 0.0.4
- [Superdash](ext/superdash/CHANGELOG.md#001-2026-12-27) 0.0.1 (new)
- [Templates](ext/templates/CHANGELOG.md#010-2026-12-27) 0.0.2 → 0.1.0 (has upgrade steps)
- [Vacuum](ext/vacuum/CHANGELOG.md#010-2026-12-27) 0.0.4 → 0.1.0 (has upgrade steps)

## v0.0.1-alpha.17 (2026-12-24)

### Highlights

- **Faster JavaScript, and hooks that don't block each other.** `JSON.stringify` in a hook runs 15 to 19 times as fast and `JSON.parse` about 4 times, and other JS runs while a hook waits for a query, a request or a file ([JS engine](ext/jsvm/CHANGELOG.md), [how](https://pocketone.dev/blog/faster-json-and-javascript-in-your-hooks)).
- **Faster WASM modules.** A module stays loaded after its first call: a later call to one written in Go starts in about 2.4 ms instead of 45 ms ([WASM](ext/wasm/CHANGELOG.md), [how](https://pocketone.dev/blog/faster-wasm-modules)).
- **Multi-factor sign-in, on the CLI and in Pages.** `pocketone login`, `link` and `clone` ask for the one-time code PocketBase emails, and `ctx.session` signs in accounts that need a second factor ([Remotes](ext/remotes/CHANGELOG.md), [Pages](ext/pages/CHANGELOG.md)).
- **Every extension has its own settings page.** They're listed by name under Settings → Extensions. LLM has a Usage tab with spending by model and person, and creating an API token shows what each permission allows ([Settings](ext/settings/CHANGELOG.md), [LLM](ext/llm/CHANGELOG.md), [API Tokens](ext/api-tokens/CHANGELOG.md)).

### Upgrading

- Go code that imports contract packages for their shared types moves to the new types packages (no aliases are kept): `sourcev1.Instance`, `Access`, `Superuser`, `Blocked`, `Limits`, `ByteSize`, `ParseByteSize`, `Change`, `ChangeKind`, `Upsert` and `Delete` are now in `pocketone.dev/ext/contracts/types/instance/v1` (`instancetypesv1`); `watchv1.Edge` in `types/edge/v1`; `apitokensv1.Grant` and the scope helpers (`SplitScope`, `JoinScope`, `HoldsScope`, `CoversScope`, `ValuesOf`, `IntersectScopes`, `ScopeValueSep`) in `types/grant/v1`, with `verifyv1.Result` renamed `granttypesv1.Verification` (and `Invalid`, `Expired`); `mcpv1.ToolName` is `extkit.ToolName`; the types in `pocketone.dev/ext/contracts/llm` (`Usage`, `Price`, `File`, `Job`, `ModelInfo`, `Enrich`, the `Kind*`, `Unit*`, `Feature*` and `Job*` constants, `SplitModel`, `MicroUSD` and the `Err*` errors) and `textv1.CompleteResult` are in `types/llm/call/v1` (`llmcalltypesv1`), `Viewer` (with `searchv1.Viewer`) is in `types/search/v1`, and `Passage` is now `Hit` there; `llm.OnCall`, `OnCallDone` and the subject helpers stay in `ext/contracts/llm`. Change the import and the qualifier; the types themselves are unchanged.
- An answer's `passages` (from `enrich` on `$llm.text` and LLM Chat calls) are search hits with neutral fields: `index` (the bucket), `id` (the document), `title` (source and document), `heading`, `text`, `url`, `record` and `score`, instead of `bucket`, `source` and `document`. In Go they're `searchtypesv1.Hit`, and `searchv1.RecordRef` is `searchtypesv1.RecordRef`.
- PITR is now [Litestream](ext/litestream/README.md), with its own page, contract and names: rename the `pitr` section in `pocketone.yaml` and follow the steps in [its changelog](ext/litestream/CHANGELOG.md).
- The Backups extension (`ext/backups`) and its contract, restore/v1, are gone, and with them restoring to a moment from PocketBase's backups. Restore a backup on Settings → Backups. Remove a `backups` section and a `restore/v1` line under `providers` from `pocketone.yaml`; the app doesn't start with either. In Go, `set.Backups` is gone.
- Go code with contracts of its own: `contractgen` now needs a `//contract:title <name>` and a `//contract:allows <text>` line for each token scope a contract's operations have, naming it and saying what it allows ([What it allows](ext/contracts/ADDING.md#access-and-scopes)). Its error names the lines to add. Contracts already generated keep working.
- Go code with an extension of its own that adds cron jobs: add them with `extkit.Cron(app, Name, "job", schedule, fn)`, which names them `__p1_ext_<name>_<job>__`. The shared conformance test now fails any other name.

### Changed

- The OAuth server is its own extension, [OAuth Server](ext/oauth-server/README.md) (`oauth-server`), split out of API
  Tokens, with its own `pocketone.yaml` switch (`oauth-server: {enabled: false}`) and Pocker switch
  (`extensions.oauth-server.enabled: false`). It issues its access tokens through a new contract,
  [api-tokens.issue/v1](ext/contracts/api-tokens/issue/v1/README.md), which API Tokens provides. Docs: the
  "API tokens and OAuth" page is now [API tokens](ext/api-tokens/docs/index.md) and
  [Sign in with OAuth](ext/oauth-server/docs/index.md). Go builds: see the **Upgrading** step in
  [oauth-server's changelog](ext/oauth-server/CHANGELOG.md).
- A contract stands alone: its package imports no other contract's package, and types two contracts share live in `ext/contracts/types/<name>/vN/`, named for what they are ([Adding a contract](ext/contracts/ADDING.md#the-folder)). `go run ./.github/extensions check` fails a contract that imports another.
- pocketone.dev: Extensions, Contracts and Types are each a group under Internals in the docs nav, after an Overview page on how they fit together. Every sidebar group's first item is now Overview, its landing page, and the group heading opens it; a group has no other page of its own. Extensions, Contracts and Types each have one Overview that explains how they work and then lists every one (`/docs/extensions`, `/docs/contracts`, `/docs/types`), plus Adding an extension, Adding a contract and Adding a type: `/docs/how-pocketone-fits-together` and `/docs/extensions/all` are gone (their pages are those Overviews). Each types package has a page at `/docs/types/<name>/vN` (from its README: what it holds, how to import it, what uses it). site/sync fails when the sidebar links one page twice. Each contract's and types package's page ends with its Go API (every exported name, with its doc comment), so the Go API reference no longer has a page per contract; it lists PocketBase's packages and the helpers under `ext/contracts` (`llm`, `sourcetest`, `remoteclient`). The `/docs/reference/go/<contract>` and `/docs/reference/go/types/...` pages are gone. Extension APIs (every `/api/_c/` endpoint) is under REST API.
- pocketone.dev: the JavaScript API reference shows JavaScript. The globals, hooks, classes and main types (`core.Record`, `core.RequestEvent`, `dbx.SelectQuery` and others) have examples, each run in a real app before it was added (`ext/jsvm/reference-examples.md`). Descriptions use the JS names (`findRecordById()`, not `FindRecordById`), methods only Go uses (`postScan()`, `tableName()`, JSON marshaling) are left out, and the nav lists pages by task (records, hook events, queries, routing, mail, files) with the Go library types last.

### Extensions

- [API Tokens](ext/api-tokens/CHANGELOG.md#040-2026-12-24) 0.3.1 → 0.4.0 (has upgrade steps)
- [API URL](ext/api-url/CHANGELOG.md#001-2026-12-24) 0.0.1 (new)
- [Billing](ext/billing/CHANGELOG.md#020-2026-12-24) 0.1.0 → 0.2.0 (has upgrade steps)
- [Bulk Mail](ext/bulkmail/CHANGELOG.md#020-2026-12-24) 0.1.0 → 0.2.0 (has upgrade steps)
- [Check](ext/check/CHANGELOG.md#002-2026-12-24) 0.0.1 → 0.0.2
- [Creem](ext/creem/CHANGELOG.md#003-2026-12-24) 0.0.2 → 0.0.3
- [Deploy](ext/deploy/CHANGELOG.md#023-2026-12-24) 0.2.2 → 0.2.3
- [JSVM](ext/jsvm/CHANGELOG.md#022-2026-12-24) 0.2.1 → 0.2.2
- [Litestream](ext/litestream/CHANGELOG.md#010-2026-12-24) 0.0.2 → 0.1.0 (has upgrade steps)
- [LLM](ext/llm/CHANGELOG.md#020-2026-12-24) 0.1.1 → 0.2.0 (has upgrade steps)
- [LLM Search](ext/llm-search/CHANGELOG.md#020-2026-12-24) 0.1.1 → 0.2.0 (has upgrade steps)
- [llms.txt](ext/llms-txt/CHANGELOG.md#002-2026-12-24) 0.0.1 → 0.0.2
- [Mail Relay](ext/mailrelay/CHANGELOG.md#001-2026-12-24) 0.0.1 (new)
- [OAuth Server](ext/oauth-server/CHANGELOG.md#010-2026-12-24) 0.1.0 (new)
- [Paddle](ext/paddle/CHANGELOG.md#003-2026-12-24) 0.0.2 → 0.0.3
- [Pages](ext/pages/CHANGELOG.md#030-2026-12-24) 0.2.2 → 0.3.0 (has upgrade steps)
- [Pocker](ext/pocker/CHANGELOG.md#016-2026-12-24) 0.1.5 → 0.1.6
- [Remotes](ext/remotes/CHANGELOG.md#012-2026-12-24) 0.1.1 → 0.1.2
- [robots.txt](ext/robots-txt/CHANGELOG.md#010-2026-12-24) 0.0.1 → 0.1.0 (has upgrade steps)
- [Sandbox](ext/sandbox/CHANGELOG.md#006-2026-12-24) 0.0.5 → 0.0.6
- [Amazon SES](ext/ses/CHANGELOG.md#010-2026-12-24) 0.0.1 → 0.1.0 (has upgrade steps)
- [Settings](ext/settings/CHANGELOG.md#010-2026-12-24) 0.0.2 → 0.1.0 (has upgrade steps)
- [sitemap.xml](ext/sitemap-xml/CHANGELOG.md#002-2026-12-24) 0.0.1 → 0.0.2
- [Standard Set](ext/standard/CHANGELOG.md#015-2026-12-24) 0.1.4 → 0.1.5
- [Stripe](ext/stripe/CHANGELOG.md#003-2026-12-24) 0.0.2 → 0.0.3
- [Vacuum](ext/vacuum/CHANGELOG.md#004-2026-12-24) 0.0.3 → 0.0.4
- [WASM](ext/wasm/CHANGELOG.md#005-2026-12-24) 0.0.4 → 0.0.5

## v0.0.1-alpha.16 (2026-12-20)

### Highlights

- **Mail templates.** Emails your code sends when something happens, such as a welcome email: write them under Mail → Templates and send with `$bulkmail.send("welcome", { to: user, key: user.id })`. The `key` sends it once per user, and each template previews, tests, pauses and lists its sends. ([Bulk mail](https://pocketone.dev/docs/bulk-mail)).
- **Fix: MCP tool calls could exceed the auth token's scopes.** Every operation is now checked against the token's scopes before its extension runs.
- **`//op:` operations.** Any contract method marked `//op:` is served over HTTP, as an MCP tool, on the CLI and in hooks, and the rest of the contract stays Go-only. GET and DELETE ops take path parameters (`//op: GET /{id}`) ([Adding a contract](https://pocketone.dev/docs/contracts/adding)).
- **`pocketone check` (new).** Run `pocketone check [folder]` before moving an app to PocketOne or the newest PocketBase. It lists what to change (PocketBase 0.22 hooks, PocketPages 0.x, calls a shared host refuses, JSON values over 1 MB), each with a fix and a link to its section of the [move checks guide](https://pocketone.dev/docs/move-checks). `--json` for tools.
- **Crawler files and Amazon SES (new).** Every app now generates its own `/robots.txt`, `/sitemap.xml` and `/llms.txt` from its pages and settings (your own files still win), and Amazon SES bounces and complaints reach Bulk Mail through SNS, with a setup checklist in Settings → Mail settings.

### Upgrading

- Billing sells **SKUs**: `_billing_skus` replaces `_billing_products`, billing/v1 says `sku` where it said `product`,
  and each processor keeps its own price ids. Follow Billing's upgrade steps ([Billing](ext/billing/CHANGELOG.md)).
- A payments/v1 processor of your own implements `PriceFor`, `SKUFor`, `SKUs` and `SetSKU`: embed
  `paymentsv1.SKUTable` and create its collection with `paymentsv1.CreateSKUTable` in a migration
  ([payments/v1](ext/contracts/payments/v1/README.md#provide)).
- **Bulk Mail campaigns have runs.** Migration `0002_runs` runs on start: each repeat series (one campaign per send, linked by `repeat_next`) becomes one campaign with a run per send, and `repeat_next` is dropped. Code that read `repeat_next`, or a campaign's ledger as one send, reads `_bulkmail_runs` instead ([Bulk Mail](ext/bulkmail/CHANGELOG.md)).
- **Bulk Mail campaigns and mail templates that aren't transactional need a topic to send.** Give each one a topic, or
  mark it transactional, before upgrading: one without either is refused, and a repeating campaign without one pauses
  at its next run until you do ([Bulk Mail](ext/bulkmail/CHANGELOG.md)).
- **Contract token scopes are named for their contract.** Re-create API tokens that hold `chat`, `search`, `cache`, `suppression` or `fleet` (or their `:read` halves) with `llm_chat`, `llm_search`, `cache_clear`, `mail_suppression` or `instance_watch`. Unchanged: `remote`, `kv`, `bulkmail`, `restore`, `settings`, `vacuum`, `billing`, `llm`, `api_tokens_verify` ([Access and scopes](ext/contracts/ADDING.md#access-and-scopes)).
- A contract of your own: `//contract:scope` and `//op: ... scope=` are gone. Write `perm=<group>`, `read`, `owner=<field>` or `owned=<field>`, or `public proof=...` on the `//op:` line, then `go generate ./...` ([Access and scopes](ext/contracts/ADDING.md#access-and-scopes)).
- **Who may call a contract operation is the app's policy, in Settings → Access.** Superusers hold everything, as before. Anyone else holds what the policy's rows grant: Billing's default lets the owners collection manage their own billing, LLM's lets every account read its own usage. Billing's admin operations need `billing:admin` (refund: `billing:refunds`), LLM usage `llm:usage`; give them to a role with a row such as `users where role = 'billing_admin' => billing:refunds` ([Access](ext/scopes/README.md)).
- A contract of your own: delete `//contract:kind`, give each method clients may call an `//op:` line (a bare `//op:` is `POST <op name>`), then `go generate ./...` ([Operations](ext/contracts/ADDING.md#operations)).
- A `pb_hooks` file binding `onLlmSearchAddURL` or `onLlmSearchDetectURL`: they're now `onLlmSearchAddUrl` and `onLlmSearchDetectUrl`.
- A custom Go build passing its own fetch function to `app.ExpandRecord` / `app.ExpandRecords`: it now takes the relation field, `func(relField *core.RelationField, relIds []string) ([]*core.Record, error)`; the related collection is `relField.CollectionId` (PocketBase v0.43.1).

### Added

- **Mail templates** in [Bulk Mail](ext/bulkmail/CHANGELOG.md): emails your code sends when something happens, such as a welcome email, with `$bulkmail.send("welcome", { to: user, key: user.id })`, `Send` in Go and bulkmail/v1 `send`. Mail → Templates writes, previews, tests, pauses them and lists their sends.
- **Campaign runs** in [Bulk Mail](ext/bulkmail/CHANGELOG.md): each send of a campaign is a run with its own recipients and progress, so a repeating campaign stays one campaign. The campaign page has tabs, and a campaign can be deleted.
- [Check](ext/check/README.md), a standard extension: `pocketone check [folder]` lists what to change before an app runs on PocketOne and the newest PocketBase ([move checks](https://pocketone.dev/docs/move-checks)).
- [Access](ext/scopes/README.md), a standard extension: the app's policy of who holds which contract scopes. Rows name an auth collection, an optional filter on the caller's record and the grants; extensions ship defaults, `pocketone.yaml` adds rows under `access: rows:`, and a superuser switches defaults off and adds rows in Settings → Access. The superusers row is fixed.
- Any contract method marked `//op:` is an operation (HTTP, MCP tool, CLI, hooks); the rest stay in Go, so one contract can have both. Operations on a contract with many providers answer one entry per provider. `//contract:kind` is gone ([Operations](ext/contracts/ADDING.md#operations)).
- mail.feedback/v1 `status` (`GET /api/_c/mail.feedback/v1/status`, MCP `mail_feedback_status`): whether each mail provider's bounces and complaints reach the app.
- **Path parameters in contract operations:** a `{name}` segment in a GET or DELETE op's path (`//op: GET /{id}`) fills the input field of that name; the Go client, the CLI and MCP fill it from the input as before ([Adding a contract](ext/contracts/ADDING.md#operations)). A contract a host answers for its instances matches paths as an app does, so a GET op there also answers HEAD, and a wrong method gets 405.
- An extension's own dashboard screens can call its unpublished routes under `/api/_ext/<name>/` (`extkit.ExtRoutes`, superusers only): no contract, MCP tool or hooks, and no promise to other callers. Everything else stays a contract ([How contracts work](docs/contracts.md)).
- Extension settings forms (settings/v1) have a `textarea` field type for several lines of text, such as the [llms.txt](ext/llms-txt/README.md) preamble.

### Changed

- A contract scope covers its reads: a token with `bulkmail` (or `kv`, `settings`, `remote`, ...) may also call the operations its `:read` half allows, such as `bulkmail_count`. Before, it needed both.
- Contract operations declare only scopes and owners, and the app's policy says who holds which scope ([Access](ext/scopes/README.md)): an operation on one owner's data needs a grant reaching every owner (`billing@all`) to act on someone else's. MCP lists each caller only the contract tools its grants allow, and an OAuth consent screen offers only the scopes the account holds.
- MCP tool names: `cache_clear_clear` is `cache_clear`, `api-tokens_verify_verify` is `api_tokens_verify`, `llm_search_add_u_r_l` and `llm_search_detect_u_r_l` are `llm_search_add_url` and `llm_search_detect_url`.
- **pocketone.dev docs moved.** Each extension's end-user docs now sit where its `docs/index.md` says (`path:`), as ordinary /docs pages: [Pages](https://pocketone.dev/docs/pages), [Billing](https://pocketone.dev/docs/billing), [AI in your app](https://pocketone.dev/docs/ai), [Bulk mail](https://pocketone.dev/docs/bulk-mail), [Point-in-time restore](https://pocketone.dev/docs/restore) and the rest. The Features walkthroughs are now their extensions' docs, the starter kits' pages come from `ext/pages/starters/<kit>/docs`, and Stripe, Paddle and Creem are listed in Billing's nav. Extension READMEs stay at `/docs/extensions/<name>`. Old `/docs/extensions/<name>/...` docs URLs and `/docs/features/<name>` aren't redirected. For extension authors: `docs/index.md` needs `path:`, and `docs/_private/toc.md` is now optional ([Writing an extension](https://pocketone.dev/docs/writing-an-extension)). The docs nav's Hooks and routes section is now **Server code** (Hooks, Custom routes, QuickJS, WASM modules), and the extension docs split into **Extensions** (using them) and **Build an extension**: How contracts work, Writing an extension and a new [Adding a contract](https://pocketone.dev/docs/contracts/adding) page, with each contract topic on one page. Every docs page now shows one sidebar, the one that lists it: the main nav links other sidebars only at their landing page, Writing an extension and How contracts work stay in the Extensions sidebar, Key-Value Store keeps the main one, and the custom domain, Google sign-in, Amazon SES and Google Workspace mail guides move from `/docs/pages/speedruns/` to `/docs/guides/` (old URLs aren't redirected). The docs sidebar no longer switches to a section's own sidebar: Pages, Billing, AI, WASM, the API references, Extensions and Contracts are groups in the one sidebar, opened with the arrow beside them, with their pages as smaller links under small headings. Docs links change only the page, so the sidebar keeps its place, Back included, and the groups you open are remembered.

### Fixed

- A panic in an extension's background work (an embedding worker, a schedule, a restore) no longer stops the process, which on a multisite host stopped every instance: it's logged as `background panic recovered` with the instance id. Stopping or restarting an app now waits (up to 10 s) for its background work to return before closing its databases. Every goroutine in `ext/` now starts with a deferred recover, and a test (`TestNoBareGoroutines` in extkit) fails on a new one that doesn't. Extension authors: start per-app background work with `extkit.Go(app, name, fn)`, other goroutines with `routine.FireAndForget` or `defer extkit.Recover(app, name)` as their first statement.
- Bulk Mail: a campaign with an SQL audience now renders every column (`{{record.<column>}}`, `{{if record.<column>}}`) in real sends, as Preview and Send test already did; sends used to get only `email` and `id`. Campaigns queued before upgrading keep the old blank columns.
- Docker hosts: powering off (or suspending) an instance stops its container at once, open connections included. It used to keep running until its last connection closed and the idle timeout passed.
- With point-in-time restore on (the default), a transaction that reads and then writes, such as `$app.runInTransaction` saving a record, no longer fails with `database is locked (517)` after a 7.4 s stall when Litestream writes to the database in between. Standard apps, Pocker instances and desktop apps now start transactions with `BEGIN IMMEDIATE`; a custom build that opens its app with `pocketbase.NewWithConfig` or `core.NewBaseApp` and registers `ext/pitr` should pass `DBConnect: standard.DBConnect` (or `pitr.DBConnect`).

### Extensions

- [Access](ext/scopes/CHANGELOG.md#001-2026-12-20) 0.0.1 (new)
- [API Tokens](ext/api-tokens/CHANGELOG.md#031-2026-12-20) 0.3.0 → 0.3.1
- Backups 0.0.1
- [Billing](ext/billing/CHANGELOG.md#010-2026-12-20) 0.0.1 → 0.1.0 (has upgrade steps)
- [Bulk Mail](ext/bulkmail/CHANGELOG.md#010-2026-12-20) 0.0.2 → 0.1.0 (has upgrade steps)
- [Cache](ext/cache/CHANGELOG.md#011-2026-12-20) 0.1.0 → 0.1.1
- [Check](ext/check/CHANGELOG.md#001-2026-12-20) 0.0.1 (new)
- [Creem](ext/creem/CHANGELOG.md#002-2026-12-20) 0.0.1 → 0.0.2
- [Deploy](ext/deploy/CHANGELOG.md#022-2026-12-20) 0.2.1 → 0.2.2
- [Desktop](ext/desktop/CHANGELOG.md#003-2026-12-20) 0.0.2 → 0.0.3
- [Docker](ext/docker/CHANGELOG.md#006-2026-12-20) 0.0.5 → 0.0.6
- [Edge](ext/edge/CHANGELOG.md#003-2026-12-20) 0.0.2 → 0.0.3
- [JSVM](ext/jsvm/CHANGELOG.md#021-2026-12-20) 0.2.0 → 0.2.1
- [LLM](ext/llm/CHANGELOG.md#011-2026-12-20) 0.1.0 → 0.1.1
- [LLM Chat](ext/llm-chat/CHANGELOG.md#011-2026-12-20) 0.1.0 → 0.1.1
- [LLM Search](ext/llm-search/CHANGELOG.md#011-2026-12-20) 0.1.0 → 0.1.1
- [llms.txt](ext/llms-txt/CHANGELOG.md#001-2026-12-20) 0.0.1 (new)
- [Mail Trap](ext/mailtrap/CHANGELOG.md#001-2026-12-20) 0.0.1
- [MCP](ext/mcp/CHANGELOG.md#003-2026-12-20) 0.0.2 → 0.0.3
- [Mothership](ext/mothership/CHANGELOG.md#002-2026-12-20) 0.0.1 → 0.0.2
- [Multisite](ext/multisite/CHANGELOG.md#013-2026-12-20) 0.1.2 → 0.1.3
- [Paddle](ext/paddle/CHANGELOG.md#002-2026-12-20) 0.0.1 → 0.0.2
- [Pages](ext/pages/CHANGELOG.md#022-2026-12-20) 0.2.1 → 0.2.2
- [PITR](ext/litestream/CHANGELOG.md#002-2026-12-20) 0.0.1 → 0.0.2
- [Pocker](ext/pocker/CHANGELOG.md#015-2026-12-20) 0.1.4 → 0.1.5
- [Remotes](ext/remotes/CHANGELOG.md#011-2026-12-20) 0.1.0 → 0.1.1
- [robots.txt](ext/robots-txt/CHANGELOG.md#001-2026-12-20) 0.0.1 (new)
- [Sandbox](ext/sandbox/CHANGELOG.md#005-2026-12-20) 0.0.4 → 0.0.5
- [Amazon SES](ext/ses/CHANGELOG.md#001-2026-12-20) 0.0.1 (new)
- [Settings](ext/settings/CHANGELOG.md#002-2026-12-20) 0.0.1 → 0.0.2
- [sitemap.xml](ext/sitemap-xml/CHANGELOG.md#001-2026-12-20) 0.0.1 (new)
- [Standard Set](ext/standard/CHANGELOG.md#014-2026-12-20) 0.1.3 → 0.1.4
- [Stats](ext/stats/CHANGELOG.md#001-2026-12-20) 0.0.1
- [Stripe](ext/stripe/CHANGELOG.md#002-2026-12-20) 0.0.1 → 0.0.2
- [Vacuum](ext/vacuum/CHANGELOG.md#003-2026-12-20) 0.0.2 → 0.0.3

### PocketBase

- Built on PocketBase v0.43.3: a security fix for file handling on new records (#8384), the `__pbDBOptimize__` cron runs twice a day and analyzes every table (main and auxiliary DB), a superuser's realtime subscription filter may use hidden fields (PocketOne already allowed it; that fix of ours is now upstream's), `record.GetUnsavedFiles()` always returns a list, and `golang.org/x/*` updates ([CHANGELOG.pocketbase.md](CHANGELOG.pocketbase.md)). Earlier in this release: v0.43.1, where the API no longer expands a hidden `relation` field for anyone but superusers, the dashboard's logs "Load more" no longer overlaps under heavy logging, and `modernc.org/sqlite` 1.64.0.

## v0.0.1-alpha.15 (2026-12-03)

### Highlights

- **Billing (new).** Sell subscriptions and one-time purchases from your app through Stripe, Paddle or Creem: products, checkout (signed in or pay first), webhooks, entitlements, manual grants, a Billing page in the dashboard and `$billing` in page code. Billing and its processors are community extensions, added in a custom build ([Add Billing to your app](https://pocketone.dev/docs/billing/install)).
- **Built on PocketBase v0.43.0.** Apps pass Go contexts with `app.WithContext(ctx)`, and an OAuth2 sign-in that finishes from a different IP gets a confirmation page instead of an error. Custom Go builds have a few renames (Upgrading, below).
- **Go contexts in JS.** `new TimeoutContext(seconds)` and `new CancelContext()` stop work early in `$app.withContext(ctx)`, `fn.async(ctx, ...)`, `$llm.withContext(ctx)` and `$wasm.withContext(ctx)`. They replace `AbortController`, `AbortSignal` and `asyncWith`, which are gone ([JSVM](ext/jsvm/CHANGELOG.md), [LLM](ext/llm/CHANGELOG.md)).
- **Bulk Mail checks recipients at send time.** A recipient deleted or no longer in the audience since the campaign was queued is skipped, and new **Links URL** and **Unverify accounts on a bounce or complaint** settings ([Bulk Mail](ext/bulkmail/CHANGELOG.md)).

### Upgrading

- Custom Go builds on PocketOne: PocketBase v0.43.0 passes contexts through `app.WithContext(ctx)`. Rewrite `app.SaveWithContext(ctx, m)` as `app.WithContext(ctx).Save(m)` (likewise `Delete`, `Validate`, the `Aux*` and `*NoValidate` variants), `app.CreateBackup(ctx, name)` / `app.RestoreBackup(ctx, name)` as `app.WithContext(ctx).CreateBackup(name)` / `.RestoreBackup(name)`, and read `e.App.Context()` where a model, record, collection or backup hook used `e.Context`. Field, validator and interceptor methods lose their `ctx` argument. The full list is in [CHANGELOG.pocketbase.md](CHANGELOG.pocketbase.md#v0430).

### Fixed

- `pocketone --version` and `-v` print the version without reading `pocketone.yaml` or its `.env`, so a config that doesn't load (a `$VAR` that isn't set, an unknown section) no longer stops them. This also fixes builds on `binary.Main`, such as `pockethost --version`.

### Extensions

- [Billing](ext/billing/CHANGELOG.md#001-2026-12-03) 0.0.1 (new)
- [Bulk Mail](ext/bulkmail/CHANGELOG.md#002-2026-12-03) 0.0.1 → 0.0.2
- [Creem](ext/creem/CHANGELOG.md#001-2026-12-03) 0.0.1 (new)
- [Firewall](ext/firewall/CHANGELOG.md#002-2026-12-03) 0.0.1 → 0.0.2
- [JSVM](ext/jsvm/CHANGELOG.md#020-2026-12-03) 0.1.4 → 0.2.0 (has upgrade steps)
- [LLM](ext/llm/CHANGELOG.md#010-2026-12-03) 0.0.1 → 0.1.0 (has upgrade steps)
- [Mothership](ext/mothership/CHANGELOG.md#001-2026-12-03) 0.0.1
- [Paddle](ext/paddle/CHANGELOG.md#001-2026-12-03) 0.0.1 (new)
- [Settings](ext/settings/CHANGELOG.md#001-2026-12-03) 0.0.1
- [Stripe](ext/stripe/CHANGELOG.md#001-2026-12-03) 0.0.1 (new)
- [WASM](ext/wasm/CHANGELOG.md#004-2026-12-03) 0.0.3 → 0.0.4

### PocketBase

- Built on PocketBase v0.43.0: `app.Context()` and `app.WithContext(ctx)`, a confirmation page instead of an error when an all-in-one OAuth2 sign-in finishes from a different IP, and a JOIN alias delimiter that can't collide with collection or field names.

## v0.0.1-alpha.14 (2026-11-27)

### Highlights

- **WASM modules stay compiled on servers without `$HOME`.** Compiled modules are now cached in the app's `pb_cache/wasm`, so a server run as a systemd service no longer compiles a module on every call (about a second for a Go module). `pocketone cache clear` empties it ([WASM](ext/wasm/CHANGELOG.md)).
- **Two Pages fixes.** A filtered `ctx.realtime.send` with nobody subscribed sends nothing instead of failing with a 500, and an array read back with `ctx.store(name)` is a JS array again, so `push` works after the first request. Together they fix the Datastar starter's chat ([Pages](ext/pages/CHANGELOG.md)).
- **Multisite hosts know how each instance is doing.** The host provides [instance.status/v1](ext/contracts/instance/status/v1/README.md): each instance is `starting` until `/api/health` answers, then `running`, and `idle` or `failed` when it ends, with every change sent to subscribers ([Multisite](ext/multisite/CHANGELOG.md)).

### Extensions

- [Docker](ext/docker/CHANGELOG.md#005-2026-11-27) 0.0.4 → 0.0.5
- [JSVM](ext/jsvm/CHANGELOG.md#014-2026-11-27) 0.1.3 → 0.1.4
- [Multisite](ext/multisite/CHANGELOG.md#012-2026-11-27) 0.1.1 → 0.1.2
- [Pages](ext/pages/CHANGELOG.md#021-2026-11-27) 0.2.0 → 0.2.1
- [Pocker](ext/pocker/CHANGELOG.md#014-2026-11-27) 0.1.3 → 0.1.4
- [WASM](ext/wasm/CHANGELOG.md#003-2026-11-27) 0.0.2 → 0.0.3

## v0.0.1-alpha.13 (2026-11-24)

### Highlights

- **LLM replaces Agent.** Your app calls cloud models on your own keys: text, pictures, speech, transcription, music, video and embeddings, from Vultr, Cloudflare Workers AI, OpenRouter or any OpenAI-compatible API. Add providers in Settings → LLM, then `await $llm.text.completeAsync({ model: "vultr/glm-5.3", prompt })` in page code. Every result says what it cost, every call is recorded, and limits in Settings → LLM (whole app, each user, each guest) stop a bill before it happens. Voice cloning and reference images are in too ([AI in your app](https://pocketone.dev/docs/ai)). Agent and its built-in model are gone (see Upgrading).
- **New: LLM Search.** Named buckets of your app's content (files, folders, zips, web pages, Git repositories, collections) searched by meaning and keywords, and `enrich: ["help"]` on a completion or chat sends the best passages with the question. The new `ask` starter kit builds on it: `pocketone pages create mydocs --starter ask` ([LLM Search](ext/llm-search/README.md)).
- **Pages routes go by file extension, like PHP.** `about.ts` beside `about.ets` is that page's code, and a `.ts` with no template is an endpoint; `+page.ts` and `+api.ts` are gone (see Upgrading). Async routes can wait up to 15 minutes, `setTimeout` and friends work, and `ctx.realtime.subscribe()` streams record changes to the visitor with the collection's rules applied ([Pages](ext/pages/CHANGELOG.md)).
- **New: Key-Value Store.** `$kv.get/set/delete/list` keeps named JSON values without a collection or a migration, on by default ([Key-Value Store](ext/kv/README.md)).

### Upgrading

- Pages, API Tokens, LLM Chat and Remotes have upgrade steps of their own: see each one's changelog under Extensions below. In Pages, rename each `+page.ts` to the name of the page it serves (`products/[id]/+page.ts` beside `index.ets` becomes `products/[id]/index.ts`) and each `+api.ts` to `<folder>.ts` beside its folder.
- Agent is replaced by [LLM](ext/llm/README.md): add your providers (Vultr, Cloudflare Workers AI, OpenRouter, or any OpenAI-compatible API) in Settings → LLM, then change `$agent.complete(opts)` to `await $llm.text.completeAsync({ model: "<provider>/<model>", ...opts })` in an async handler (every `$llm` call that reaches a provider is async). The built-in model, `pocketone.yaml`'s `agent:` section and a multisite host's shared model are gone. Agent Chat is now [LLM Chat](ext/llm-chat/CHANGELOG.md) (`$llm.chat`).

### Added

- [LLM](ext/llm/README.md), a standard extension: text, pictures, speech, transcription, music, video and embeddings from cloud providers on your own keys, as `$llm.<kind>` in page code and the `llm.*` contracts. Every call names its model as `provider/model`.

### Changed

- PocketPages is now just Pages, a feature of every PocketOne app: the docs, starter kits and `pocketone pages create` say "PocketOne app" (a new app's title and heading read PocketOne). The `pocketpages` Agent Skill is folded into the `pocketone` skill (`pages.md`); reinstall the plugin to drop the old skill.

### Fixed

- Realtime messages reach each subscriber in the order they were sent: two quick changes to the same record could arrive swapped, so a client could end on the stale one.
- A realtime client that disconnects no longer races the messages still being sent to it.

### Extensions

- [API Tokens](ext/api-tokens/CHANGELOG.md#030-2026-11-24) 0.2.1 → 0.3.0 (has upgrade steps)
- [Bulk Mail](ext/bulkmail/CHANGELOG.md#001-2026-11-24) 0.0.1
- [Config](ext/config/CHANGELOG.md#011-2026-11-24) 0.1.0 → 0.1.1
- [Deploy](ext/deploy/CHANGELOG.md#021-2026-11-24) 0.2.0 → 0.2.1
- [Firewall](ext/firewall/CHANGELOG.md#001-2026-11-24) 0.0.1
- [JSVM](ext/jsvm/CHANGELOG.md#013-2026-11-24) 0.1.2 → 0.1.3
- [Key-Value Store](ext/kv/CHANGELOG.md#001-2026-11-24) 0.0.1 (new)
- [LLM](ext/llm/CHANGELOG.md#001-2026-11-24) 0.0.1 (new)
- [LLM Chat](ext/llm-chat/CHANGELOG.md#010-2026-11-24) 0.0.2 → 0.1.0 (has upgrade steps)
- [LLM Search](ext/llm-search/CHANGELOG.md#010-2026-11-24) 0.1.0 (new)
- [Multisite](ext/multisite/CHANGELOG.md#011-2026-11-24) 0.1.0 → 0.1.1
- [Pages](ext/pages/CHANGELOG.md#020-2026-11-24) 0.1.2 → 0.2.0 (has upgrade steps)
- [Pocker](ext/pocker/CHANGELOG.md#013-2026-11-24) 0.1.2 → 0.1.3
- [Remotes](ext/remotes/CHANGELOG.md#010-2026-11-24) 0.0.2 → 0.1.0 (has upgrade steps)
- [Sandbox](ext/sandbox/CHANGELOG.md#004-2026-11-24) 0.0.3 → 0.0.4
- [Standard Set](ext/standard/CHANGELOG.md#013-2026-11-24) 0.1.2 → 0.1.3
- [Upgrade](ext/upgrade/CHANGELOG.md#004-2026-11-24) 0.0.3 → 0.0.4

## v0.0.1-alpha.12 (2026-11-21)

### Highlights

- **JS hooks no longer crash the app on shared maps.** A hook that got a record or other value another goroutine was writing could abort the whole process with `concurrent map iteration and map write`. Fixed in [JSVM](ext/jsvm/CHANGELOG.md#012-2026-11-21). Upgrade if you run JS hooks under load.
- **PocketOne branding in every dashboard.** Instances on a multisite host and other builds on the standard set now show PocketOne's logo and version, with Docs pointing at pocketone.dev.

### Extensions

- [Agent](ext/agent/CHANGELOG.md#003-2026-11-21) 0.0.2 → 0.0.3
- [JSVM](ext/jsvm/CHANGELOG.md#012-2026-11-21) 0.1.1 → 0.1.2
- [Standard Set](ext/standard/CHANGELOG.md#012-2026-11-21) 0.1.1 → 0.1.2

## v0.0.1-alpha.11 (2026-11-21)

### Highlights

- **New installation tools.** Windows installs with Scoop, macOS and Linux with `curl -fsSL https://pocketone.dev/install.sh | sh`, and every release has `.deb`, `.rpm` and `.apk` packages that set PocketOne up as a systemd service ([Installation](https://pocketone.dev/docs/installation)). The Homebrew formula moved to `pocketonehq/tap` (see Upgrading).
- **`pocketone clone`.** Start a local project from a running app: `pocketone clone <url>` signs you in as a superuser, pulls its code, and you're ready for `pocketone dev` ([Deploy](ext/deploy/CHANGELOG.md)).

### Upgrading

1. A multisite host runs one runtime: docker when `pocketone.yaml` has a `docker` section, else pocker. A host that had a `docker` section and served most instances on pocker now serves them all on docker; remove the `docker` section to stay on pocker.
2. Remove `runtime:` from instance records (instances file or mothership): it's no longer read, and every instance runs on the host's runtime.
3. `providers: { runtime/v1: ... }` takes one name (`runtime/v1: docker`), not a list.
4. Installed with Homebrew? The formula moved to the `pocketonehq/tap` tap: `brew uninstall pocketone`, then `brew install pocketonehq/tap/pocketone`. The `pockethost/tap` formula no longer gets new releases.

### Added

- Builds on top of PocketOne can be the whole `pocketone` binary plus their own commands: `pocketone.dev/examples/pocketone/binary.Main` takes the build's `--version` text, where `upgrade` gets releases, and extra commands (one with a PocketOne command's name replaces it). PocketHost's `pockethost` uses it.
- Install on Windows with [Scoop](https://scoop.sh): `scoop bucket add pocketonehq https://github.com/pocketonehq/scoop-bucket`, then `scoop install pocketone`. Every release updates the manifest; manual steps are in [Windows without Scoop](https://pocketone.dev/docs/guides/advanced-installation#windows-without-scoop).
- Install script for macOS and Linux: `curl -fsSL https://pocketone.dev/install.sh | sh` installs the newest release, checking its checksum; run it again to upgrade ([Installation](https://pocketone.dev/docs/installation)).
- Linux packages: every release has `.deb`, `.rpm` and `.apk` packages; the `.deb` and `.rpm` add a `pocketone` systemd service running as its own user, configured in `/etc/pocketone`, with data in `/var/lib/pocketone` ([Run PocketOne on a Linux server](https://pocketone.dev/docs/guides/linux-server)).

### Changed

- On a multisite host, an instance's `pb_cache` is hoisted out of its folder to the host's `pb_cache/instances/<instance id>/` (`extkit.CacheDir` and `extkit.CacheRoot` return it; hosts use `extkit.InstanceCacheRoot`). `instances` is reserved in a host's `pb_cache`.
- runtime/v1 has one provider per host: `pocketone serve` with a `multisite` section registers only the runtime it runs (docker with a `docker` section, else pocker), and the instance record's `runtime` field is gone.
- The `pocketone` commands that talk to a remote wait and try again when it answers 429 (rate limited), after its `Retry-After` (up to 4 times; a wait over a minute is reported instead).
- `pocketone login`, `link` and `clone` sign in as a superuser in the browser: the app's sign-in page opens on the superuser form, even when the browser is signed in there as an app user (whose token the deploy API refuses).

### Fixed

- `pocketone deploy` no longer overwrites files changed on the remote since your last deploy, pull or dev: it stops and lists them, and `--force` overwrites ([Deploy](ext/deploy/CHANGELOG.md)).
- Contract streams (`instance.watch/v1`'s stream, `remote/v1` logs and the rest) no longer end after 5 minutes: they clear the server's write timeout, as PocketBase's realtime does. Edges following the mothership reconnected (and refetched every hostname) every 5 minutes.

### Extensions

- [API Tokens](ext/api-tokens/CHANGELOG.md#021-2026-11-21) 0.2.0 → 0.2.1
- [Deploy](ext/deploy/CHANGELOG.md#020-2026-11-21) 0.1.0 → 0.2.0 (has upgrade steps)
- [Docker](ext/docker/CHANGELOG.md#004-2026-11-21) 0.0.3 → 0.0.4
- [Edge](ext/edge/CHANGELOG.md#002-2026-11-21) 0.0.1 → 0.0.2
- [MCP](ext/mcp/CHANGELOG.md#002-2026-11-21) 0.0.1 → 0.0.2
- [Multisite](ext/multisite/CHANGELOG.md#010-2026-11-21) 0.0.2 → 0.1.0 (has upgrade steps)
- [Pocker](ext/pocker/CHANGELOG.md#012-2026-11-21) 0.1.1 → 0.1.2
- [Remotes](ext/remotes/CHANGELOG.md#002-2026-11-21) 0.0.1 → 0.0.2
- [Standard Set](ext/standard/CHANGELOG.md#011-2026-11-21) 0.1.0 → 0.1.1
- [Upgrade](ext/upgrade/CHANGELOG.md#003-2026-11-21) 0.0.2 → 0.0.3

## v0.0.1-alpha.10 (2026-11-20)

### Highlights

- **`ctx.pb()` writes work in PocketPages.** `create`, `update` and every other call with a body threw `TypeError: operand 'prototype' property is not an object`, because `instanceof` failed on Go constructors such as `FormData`. They work now, and validation and rule failures come back as `ClientResponseError` ([JSVM](ext/jsvm/CHANGELOG.md), [Pages](ext/pages/CHANGELOG.md)).
- **`require()` works on every request.** A `require()` inside a handler or any function that runs at request time failed with `require("x"): not found` from the second request on. It now resolves and loads files on its own ([Pages](ext/pages/CHANGELOG.md)).

### Extensions

- [JSVM](ext/jsvm/CHANGELOG.md#011-2026-11-20) 0.1.0 → 0.1.1
- [Pages](ext/pages/CHANGELOG.md#012-2026-11-20) 0.1.1 → 0.1.2

## v0.0.1-alpha.9 (2026-11-19)

### Highlights

- **A fix for multisite hosts running Pocker.** On alpha.8, every Pocker instance that had API tokens failed to start: the API Tokens rename hit a bug in the sandbox's database driver, which also broke renaming any collection on a Pocker instance. Both work again. A single app (`pocketone serve`) never had the bug ([Sandbox](ext/sandbox/CHANGELOG.md)).

### Extensions

- [Sandbox](ext/sandbox/CHANGELOG.md#003-2026-11-19) 0.0.2 → 0.0.3

## v0.0.1-alpha.8 (2026-11-18)

### Highlights

- **A language model in every app.** `$agent.complete()` and `$agent.stream()` in `pb_hooks` answer from your own API or from a small model PocketOne runs itself, in the same binary: answers that match a JSON schema, threads, prompt caching, and stored conversations with [Agent Chat](ext/agent-chat/README.md). Pick the model in the dashboard under Settings → LLM ([Agent](ext/agent/README.md)).
- **WASM modules.** Put a `<name>.pb.wasm` built from Go, TinyGo, Rust, Zig or C in `pb_hooks` and call it from your hooks with `await $wasm.run.async(name, input)`; each call runs in its own box with memory and time limits. Thanks to @octavonu ([WASM](ext/wasm/README.md)).
- **Desktop apps.** `pocketone desktop build` turns the app folder you run with `pocketone serve` into a native desktop app for macOS, Windows and Linux, one executable each, from any machine ([Desktop](ext/desktop/README.md)).

### Upgrading

1. The tokens extension is now `api-tokens`: rename `tokens:` to `api-tokens:` in `pocketone.yaml`, use `$apiTokens` in JS hooks (was `$tokens`), and upgrade the `pocketone` CLI with your apps (the token API moved to `/api/_c/api-tokens/v1`). Its collections are renamed on the first start ([ext/api-tokens changelog](ext/api-tokens/CHANGELOG.md)).
2. Go import paths moved from `github.com/pockethost/pocketone/...` to `pocketone.dev/...` (the code is still on GitHub; pocketone.dev points Go at it). In your own Go code, replace `github.com/pockethost/pocketone/` with `pocketone.dev/` in imports and `go.mod` (for example `pocketone.dev/ext/multisite`), change `replace ganigeorgiev.com/pocketbase/pocketbase => github.com/pockethost/pocketone <version>` to `=> pocketone.dev <version>`, then run `go mod tidy`.

### Added

- `pocketone` runs WASM modules: put a `<name>.pb.wasm` in `pb_hooks` and call it from your hooks with `await $wasm.run.async(name, input)` ([ext/wasm](ext/wasm/README.md)).
- Contract streams can push: a stream operation (`extkit.Stream`) may be a POST with a JSON body, and its provider can send entries as they happen with `Run` instead of being polled every 500 ms; a `Run` error ends the stream with `event: error`. `pocketone remote <contract> <op>` and the generated clients follow ([Contracts](ext/contracts/README.md)).
- Extensions can own their schema: an extension that has `Migrations()` gets them applied at startup, after PocketBase's own migrations and before the app's `pb_migrations`, recorded in `_extension_migrations` apart from the app's history. `pocketone extensions migrations` lists them; `pocketone extensions migrate down <extension> [n]` reverts them ([Writing an extension](docs/extensions.md#your-schema-migrations-and-table-names)).
- `types.d.ts` types every contract `pb_hooks` can touch, generated from its Go interface: action hooks take their operation's input (`onAgentComplete((e) => e.input.maxTokens ...)`), and `e.provide("mail.fallback/v1", ...)` checks the object's methods and arguments; unknown ids stay untyped ([Adding a contract](ext/contracts/ADDING.md#write-the-interface)).
- `pb_cache/`, next to `pb_data`, is where extensions keep files they can rebuild, one folder each (`pb_cache/<extension>/`). It's never backed up, deployed or synced; `pocketone cache` shows what's in it and `pocketone cache clear [extension...]` empties it ([Folders](https://pocketone.dev/docs/folders)). Add `pb_cache/` to your app's `.gitignore`.

### Changed

- Extension collections are named `_<extension>_<table>`, with hyphens in the extension's name as underscores (`_agent_chat_messages` for agent-chat); the conformance test no longer accepts a bare `_<extension>`, and CI refuses a table that falls under another extension's longer prefix ([Writing an extension](docs/extensions.md#your-schema-migrations-and-table-names)).
- Extensions keep their end-user docs in `ext/<name>/docs/` (was `site/`). `docs/index.md` is required and names the main docs nav section that links it (`section: Reference`); the README is the extension's page in the Extensions reference, at `/docs/extensions/<name>/extension`, and no longer appears in the docs' sidebar ([Writing an extension](docs/extensions.md)).
- PocketOne's Go modules are now `pocketone.dev/ext/<name>`, `pocketone.dev/examples/pocketone` and `pocketone.dev` (core, for the `replace`), so the import path no longer names where the repo lives.
- The repo moved to [github.com/pocketonehq/pocketone](https://github.com/pocketonehq/pocketone) (old `pockethost/pocketone` links redirect), and its PocketBase mirror to `github.com/pocketonehq/pocketbase`. In an existing clone: `git remote set-url origin https://github.com/pocketonehq/pocketone.git`.

### Extensions

- [Agent](ext/agent/CHANGELOG.md#002-2026-11-18) 0.0.2 (new)
- [Agent Chat](ext/agent-chat/CHANGELOG.md#002-2026-11-18) 0.0.2 (new)
- [API Tokens](ext/api-tokens/CHANGELOG.md#020-2026-11-18) 0.1.0 → 0.2.0 (has upgrade steps)
- [Cache](ext/cache/CHANGELOG.md#010-2026-11-18) 0.0.2 → 0.1.0 (has upgrade steps)
- [Deploy](ext/deploy/CHANGELOG.md#010-2026-11-18) 0.0.2 → 0.1.0 (has upgrade steps)
- [Desktop](ext/desktop/CHANGELOG.md#002-2026-11-18) 0.0.2 (new)
- [Docker](ext/docker/CHANGELOG.md#003-2026-11-18) 0.0.2 → 0.0.3
- [JSVM](ext/jsvm/CHANGELOG.md#010-2026-11-18) 0.0.2 → 0.1.0 (has upgrade steps)
- [Pages](ext/pages/CHANGELOG.md#011-2026-11-18) 0.1.0 → 0.1.1
- [Pocker](ext/pocker/CHANGELOG.md#011-2026-11-18) 0.1.0 → 0.1.1
- [S3 Fallback](ext/s3-fallback/CHANGELOG.md#002-2026-11-18) 0.0.1 → 0.0.2
- [S3 Redirect](ext/s3redirect/CHANGELOG.md#002-2026-11-18) 0.0.1 → 0.0.2
- [Sandbox](ext/sandbox/CHANGELOG.md#002-2026-11-18) 0.0.1 → 0.0.2
- [Standard Set](ext/standard/CHANGELOG.md#010-2026-11-18) 0.0.2 → 0.1.0 (has upgrade steps)
- [UI Cache](ext/uicache/CHANGELOG.md#002-2026-11-18) 0.0.2 (new)
- [Upgrade](ext/upgrade/CHANGELOG.md#002-2026-11-18) 0.0.1 → 0.0.2
- [WASM](ext/wasm/CHANGELOG.md#002-2026-11-18) 0.0.2 (new)

### PocketBase

- Built on PocketBase v0.42.3 plus one later upstream commit (c5003ce6; was v0.42.2). Realtime subscription changes no longer need to come from the connection's IP, OAuth2 redirects also accept the subscribing IP and log failures at WARN, and S3 multipart uploads that S3 reports as failed in a 200 response now fail. See its [changelog](CHANGELOG.pocketbase.md).

## v0.0.1-alpha.7 (2026-11-17)

### Upgrading

1. Put app and serve flags after the command name: `pocketone serve --hooksDir x`, not `pocketone --hooksDir x serve`. Only `--config` and `--env-file` (and core's `--dir`, `--dev`, `--encryptionEnv`, `--queryTimeout`, still accepted anywhere) can come before it.
2. In `pocketone.yaml`, move `public_dir`, `index_fallback`, `hooks_watch` and `automigrate` from `app:` to `server:` (see the config changelog).

### Added

- Agent Skills: a third skill, `pocketone-extensions`, for writing an extension and contributing it as a pull request; the `pocketone` skill now covers only using PocketOne in an app, and no longer carries its own copy of the PocketPages docs (the `pocketpages` skill has them). Update with `/plugin marketplace update pocketone` or `npx skills add pockethost/pocketone`.
- `app: js_limits:` in `pocketone.yaml` sets the JS engine's limits for the app: `memory` (default 64MiB), `task_time` (JS time per task, default 5s) and `task_wall` (wall time per task, default 30s).
- pocketone.dev has a [Remote administration](https://pocketone.dev/docs/remote) page and [CLI](https://pocketone.dev/docs/reference/cli), [REST](https://pocketone.dev/docs/reference/rest) and [MCP](https://pocketone.dev/docs/reference/mcp) references generated from the `pocketone` binary; every contract and extension page lists its commands, endpoints and MCP tools.
- pocketone.dev has a Tutorials section: [QuickJS](https://pocketone.dev/docs/quickjs) (limits, why there's no VM pool, a benchmark against goja) and [Configure with pocketone.yaml](https://pocketone.dev/docs/pocketone-yaml).
- pocketone.dev shows the current release in its header, linked to its release notes.

### Changed

- Each flag is now on the commands that read it instead of on every command: `--dir`, `--dev`, `--encryptionEnv`, `--queryTimeout`, `--jsvm`, `--hooksDir`, `--hooksPool` and `--migrationsDir` on the commands that open the app (`serve`, `migrate`, `superuser`, `pitr`, `token`, `oauth`, `template`); `--hooksWatch`, `--automigrate`, `--publicDir`, `--indexFallback`, `--pagesDir`, `--pitr*`, `--s3Redirect*` and `--autotls*` on `serve` only. Remote commands such as `deploy` and `link` list just their own flags plus `--config` and `--env-file`, and reject the others.

### Extensions

- [Cache](ext/cache/CHANGELOG.md#002-2026-11-17) 0.0.1 → 0.0.2
- [Config](ext/config/CHANGELOG.md#010-2026-11-17) 0.0.1 → 0.1.0 (has upgrade steps)
- [Deploy](ext/deploy/CHANGELOG.md#002-2026-11-17) 0.0.1 → 0.0.2
- [Docker](ext/docker/CHANGELOG.md#002-2026-11-17) 0.0.1 → 0.0.2
- [JSVM](ext/jsvm/CHANGELOG.md#002-2026-11-17) 0.0.1 → 0.0.2
- [Multisite](ext/multisite/CHANGELOG.md#002-2026-11-17) 0.0.1 → 0.0.2
- [Pages](ext/pages/CHANGELOG.md#010-2026-11-17) 0.0.1 → 0.1.0 (has upgrade steps)
- [Pocker](ext/pocker/CHANGELOG.md#010-2026-11-17) 0.0.1 → 0.1.0 (has upgrade steps)
- [Standard Set](ext/standard/CHANGELOG.md#002-2026-11-17) 0.0.1 → 0.0.2
- [Templates](ext/templates/CHANGELOG.md#002-2026-11-17) 0.0.1 → 0.0.2
- [Tokens](ext/tokens/CHANGELOG.md#010-2026-11-17) 0.0.1 → 0.1.0 (has upgrade steps)
- [Vacuum](ext/vacuum/CHANGELOG.md#002-2026-11-17) 0.0.1 → 0.0.2

## v0.0.1-alpha.6 (2026-11-16)

### Upgrading

- Environment variables: every PocketOne variable now starts with `P1_`, in every build (`PB_` stays PocketBase's own). Rename `POCKETONE_TOKEN` → `P1_TOKEN`, `POCKETONE_TOKEN_<REMOTE>` → `P1_TOKEN_<REMOTE>`, `POCKETONE_CONFIG_DIR` → `P1_CONFIG_DIR` and `PB_MAILTRAP_HTTP`/`PB_MAILTRAP_SMTP` → `P1_MAILTRAP_HTTP`/`P1_MAILTRAP_SMTP` in CI and scripts. The `pockethost` build reads `P1_TOKEN` too, no longer `POCKETHOST_TOKEN`.

### Added

### Changed

- A request with an unknown or expired `Authorization` token now gets a 401 instead of going on as a guest (PocketBase v0.42.0). Clients that send a stale token should drop it and sign in again. `/mcp` keeps answering with its own sign-in challenge, so MCP clients still re-authenticate.
- **contracts:** contract providers and `on<Contract><Op>` handlers written in pb_hooks can use the file's top-level variables.

### Fixed

- A crash or data race when an app stops its cron scheduler (on shutdown or restart), a PocketBase v0.42 regression; fixed in core until upstream has it.

### PocketBase

- Built on PocketBase v0.42.2 (was v0.41.1). See its [changelog](CHANGELOG.pocketbase.md) for v0.42.0 to v0.42.2.

## v0.0.1-alpha.4 (2026-11-16)

### Upgrading

### Changed

## v0.0.1-alpha.3 (2026-11-16)

### Upgrading

### Added

- `pocketone --version` prints the PocketBase version it's built on: `0.0.2 (PocketBase 0.41.1)`.

### Changed

- The startup lines listing the standard extensions and contracts print when the app serves, not before every command (`--version`, `help`, `migrate`).

### Fixed

## v0.0.1-alpha.2 (2026-11-16)

Built on PocketBase v0.41.1.

### Upgrading

- If you installed the old `v0.0.1`, reinstall (`brew reinstall pockethost/tap/pocketone`, or download the zip): `v0.0.1` became `v0.0.1-alpha.1`, and later alphas won't replace it on their own.

### Added

- **Extension contracts:** every extension API is a versioned contract, so extensions depend on what they need, not on each other by name.
- **Config:** `pocketone config --json` lists every section, key, type and default. The `pitr`, `autotls` and `s3redirect` sections set a single app's defaults; flags still win.
- **Dashboard:** the PocketOne logo, favicon and version in the superuser dashboard.
- Every extension's docs are on [pocketone.dev](https://pocketone.dev), now with search.

### Changed

- **`pocketone upgrade`** keeps every old executable as `pocketone-<version>` and follows prereleases: from one alpha to the next it just upgrades; from a stable release to a prerelease it asks first.
- **Config file is `pocketone.yaml`.**
- **Hooks:** in dev mode a broken `pb_hooks` file is skipped instead of stopping the app; a bad reload keeps the last good code.

### Fixed

- The hooks watcher's goroutine is stopped before bootstrap is cleared (a race in PocketBase's notify watcher).

## v0.0.1-alpha.1 (2026-11-16)

The first alpha, first published as `v0.0.1`. Built on PocketBase v0.41.1.

### Added

- Runs your existing `pb_data`, `pb_hooks` and `pb_migrations`.
- **pages** (formerly PocketPages): server-rendered pages from `pb_pages`; start with `pocketone pages create myapp`.
- **mcp** at `/mcp`, **Bulk Mail**, **Auto TLS**, **API tokens**, an **OAuth server**, **S3 redirects**, and `pocketone deploy | dev | pull | logs`.
- A dev-mode mail trap (`serve --dev`) at http://127.0.0.1:8025.
