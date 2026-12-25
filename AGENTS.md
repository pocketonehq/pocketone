# PocketOne

PocketOne is PocketBase plus extensions. **PocketBase's own code ("core") changes only for hooks that let `ext/`
extend or override behavior; the features themselves live in `ext/`.** Core is every path outside what PocketOne owns:
`ext/`, `site/`, `examples/pocketone/`, `docs/`, `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, `CLAUDE.md`, `CHANGELOG.md`,
`CHANGELOG.pocketbase.md`, `.github/`, `.claude/`, `.claude-plugin/`, `agent/`. Each core change is marked
`// PocketOne:` so upstream merges stay easy.

Words: everything in `ext/` is an **extension**, never a "plugin". **Standard extensions** are the set in
`ext/standard`, which every `pocketone` binary ships; the rest of `ext/` are **community extensions**. "Plugin" means only upstream's
`plugins/` (jsvm, migratecmd, ghupdate) and Pages' own plugin system in `ext/pages` (`+config.js` `plugins`).

## Core changes

Procedures: [.github/core-audit/README.md](.github/core-audit/README.md) and
[docs/maintainers/upstream-sync.md](docs/maintainers/upstream-sync.md).

- **Every core change gets an independent audit before it reaches main** by a reviewer who didn't write it (a fresh
  agent with no context from the change's session, or a human), recorded in a `Core-Audit:` commit trailer.
- **Every hook and core bug fix has its own branch** on upstream `master` (`core-hook/<name>`, `core-bugfix/<name>`,
  plus `core-changes`), rebuilt by `.github/core-audit/core-changes-branch.sh` after every upstream pull and core change
  on main, and a row in the README's "Changes we made to PocketBase". Drop a bug fix once upstream has it.
- **Upstream** is pocketonehq's mirror `github.com/pocketonehq/pocketbase`, fetched without tags; never fetch
  PocketBase's own server. A PocketBase release is merged on a side branch in its own worktree and reviewed before it
  lands, never on `main` directly.

## Writing an extension

Read [docs/contracts.md](docs/contracts.md) (the idea) and [docs/extensions.md](docs/extensions.md) (the code) first.
Extensions meet only through **contracts**: named, versioned Go interfaces in `ext/contracts/<id path>/vN/`, listed in
the catalogue [ext/contracts/README.md](ext/contracts/README.md). Design the contracts before the extension, in this
order of preference ([Adding a contract](ext/contracts/ADDING.md) has the details): **use** an existing contract;
**extend** one without changing its promise (provide it in a chain, `Contract.Wrap`, `cli.commands/v1`, `Contract.UI`;
a changed promise is a new `vN+1`, never an edit to a published `vN`); **invent** a new one only when none fits, small
and named for what it does, with the contracts you checked named in the commit message. Contracts are reviewed like
core.

Rules every extension follows:

- **Every API a client can call is a contract operation** under `/api/_c/<id>/`. The exception is an extension's
  unpublished API for its own dashboard screens at `/api/_ext/<name>/` (`extkit.ExtRoutes`; superusers only, no
  contract, not in the docs or MCP, no API tokens); the conformance test allows an extension only its own prefix, and
  an operation anything else needs becomes a contract. Only paths a standard fixes stay at the root (`/.well-known/*`,
  `/mcp`, and the fallback `/llms.txt`, `/robots.txt`, `/sitemap.xml`, which an app's own files replace).
- **Never import another extension's module** (tests and examples may). Anything shared, such as helpers, scopes or a
  client, belongs in the contract package. A helper there works through the contract's provider (`Of`, `Must`); it never
  does the provider's work itself, such as reading its storage.
- **A contract stands alone:** its package imports no other contract's package. Types two contracts share live in
  `ext/contracts/types/<name>/vN/`, named for what they are (no contract id, imports no contract; Go package
  `<parts>types<vN>`, as `llmcalltypesv1`); dependencies are only what extensions declare
  ([How types work](docs/types.md), [Adding a type](ext/contracts/types/ADDING.md)).
- **Declare by contract id, never by extension name**, in `Contracts()` (`Implements`, `Defaults`, `Wraps`, `Requires`,
  `WorksWith`). Provide in `Register` (`Provide` / `ProvideDefault`); look contracts up only after registration
  (`Of`, `Must` in hooks or at serve time). A lookup inside `Register` panics.
- **After changing a contract interface**, run `go generate ./...` in `ext/contracts`. Then run
  `go run ./.github/extensions contracts` to regenerate the catalogue and each contract's Extensions section, and
  `go run ./.github/extensions check`. The catalogue and Extensions sections are generated files (see below).

## Other rules

- Extensions are their own Go modules under `ext/<name>/` with a README and a minimal `example/main.go`
  (`docs/extensions.md`). Modules that reach another `ext/` module add a `replace` for it.
- Extension CI (`.github/workflows/extensions.yml`, tool `.github/extensions/`): every `extkit.Extension` module has a
  conformance test; each affected module builds, vets and passes `go test -race` (`go run ./.github/extensions test`).
- **An extension is self-contained** in `ext/<name>/`: its README is its technical reference, with its catalogue entry
  (`title`, `group`, `summary`, `owners`, `version`) in the front matter; its end-user docs are its `docs/` folder
  (site/sync copies them to the `path:` in `docs/index.md`; never a hand-written page in `site/`); its changelog is
  `CHANGELOG.md`; work waiting on something else goes in an optional `TODO.md` under `**Waits on:**` lines
  ([docs/extensions.md](docs/extensions.md)). A change to an extension touches only its folder.
- **Generated files land on `main` with the change that produces them.** `.github/regenerate.sh` builds pocketone.dev's
  pages, nav and search index, both sites' `llms.txt` / `llms-full.txt`, the Agent Skills' `reference/` folders, the
  contract indexes and each extension README's `## Example` (copied from `example/main.go`; edit the example). Turn on
  the hooks once per clone (`git config core.hooksPath .github/hooks`): on `main` only, `pre-commit` and
  `pre-merge-commit` refuse a commit that leaves a generated file stale; run `.github/regenerate.sh`, `git add` what it
  lists, commit again. Other branches leave generated files to their merge commit into `main`. Outside pull requests
  never commit generated files (`cd site/sync && go run . --validate` checks the site builds);
  `.github/workflows/site.yml` regenerates on `main` after the merge.
- **Screenshots** are listed in `site/screenshots.json`; a change to a screen or starter kit a screenshot shows retakes it
  in the same commit, as a lossless WebP from `node site/screenshot.mjs` ([site/README.md](site/README.md#screenshots)).
- Agent Skills (`agent/`, listed in `.claude-plugin/marketplace.json`): `site/sync` writes each skill's `reference/`
  folder from the docs pages (generated, as above). The `SKILL.md` files are hand-written, apart from the lists between
  `<!-- skill:` markers: a change that makes one
  wrong (a command, a `pocketone.yaml` key, an extension, a Pages API) fixes it in the same commit.
- JS types: after a core change that touches the JS API (a hook, a type JS sees) or an edit to `ext/jsvm/pocketone.d.ts`,
  run `go generate` in `ext/jsvm` to rebuild `ext/jsvm/types.d.ts` (its `TestTypes` tests fail until you do). An
  extension with a JS API declares it in a `TypeScript()` method.
- Environment variables are named for the layer that reads them: `PB_` is PocketBase core's (leave those alone),
  `P1_` is PocketOne's in every build (`extkit.EnvVar("TOKEN")` is `P1_TOKEN`), and a build on top uses its own
  prefix for its own variables. Never name a variable after the binary.
- An extension adds a cron job with `extkit.Cron`, which names it `__p1_ext_<name>_<job>__`; the conformance test refuses
  any other name.
- **Trust contracts; guard edges.** Be defensive only where data can really be wrong: request bodies, imported files,
  settings a person typed, what a model writes back, the network. Trust what an API documents (a contract's result, a
  core type, `ctx.auth` being a record or `null`): no `typeof` checks, no `|| []` around an always-list result, no
  `try`/`catch` that turns an error into an empty answer.
- Build checks: `go build -o /dev/null ./...` (a plain `go build` in a single-main module writes a binary into the
  tree). Stage files by name; never commit built binaries.
- **Changelog:** every commit to `main` with a user-visible change adds its line under `## Unreleased` in the same
  commit: in `ext/<name>/CHANGELOG.md` for a change to one extension, otherwise in the root
  [CHANGELOG.md](CHANGELOG.md). Breaking changes need an **Upgrading** step. Extension versions go up only at a release.
  Headings, wording and cutting a release: "How this file is kept" at the top of [CHANGELOG.md](CHANGELOG.md).
  `CHANGELOG.pocketbase.md` is upstream's; never edit it by hand (`.github/upstream-changelog.sh` refreshes it).
- **Pushing to `main` waits on nothing** (alpha): merge into local `main` and `git push origin main`;
  `go run ./.github/extensions quick` (about 20 s) is an optional fast check. `.github/workflows/nightly.yml` checks
  `main` daily when it moved (rules, every module's tidy, build, vet and `-race` tests, Core-Audit trailers, generated
  files); a red nightly is a bug to fix on `main` next. Outside pull requests get the checks on the pull request.
- **Tests:** before pushing, build and vet what you touched and run the quick tests of the packages you changed; no
  full suite locally. A nightly failure you can't reproduce locally is a real bug (often Linux-only), not a re-run. The
  full suite runs on GitHub for every release candidate, which each push to `main` makes
  (`.github/workflows/next-release.yml`); `examples/pocketone/release.sh vX.Y.Z` releases only one that passed.
- **Tests that start a server** talk to it through a client with its own `http.Transport`, never
  `http.DefaultTransport` or `http.DefaultClient`: `ext/sandbox`'s egress policy patches `http.DefaultTransport`
  process-wide and refuses loopback. Readiness loops also `select` on the server's error channel, so a server that
  fails to start fails the test at once instead of waiting out a deadline.
- Plans and internal notes go in a private maintainer repo, never here.
