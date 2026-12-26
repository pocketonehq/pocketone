# How extensions work

PocketOne is PocketBase plus extensions. An extension is a Go module in [`ext/`](../ext) that adds one feature to an
app: point-in-time restore, deploys, API tokens, MCP, bulk mail, AI models, server-rendered pages. Each is compiled into
the binary, registers itself on every app, and is configured in `pocketone.yaml`. PocketBase's own code ("core")
changes only where an extension needs a place to hook in.

This page covers how extensions work in an app you build. To write one, see [Adding an extension](extensions.md); for the
idea behind contracts, [How contracts work](contracts.md).

## Kinds

| Kind | What it is | Where |
|---|---|---|
| **Standard** | ships in every `pocketone` binary and runs on every app unless turned off | the [standard set](../ext/standard/README.md) |
| **Community** | in `ext/`, added to a custom Go build | the [catalogue](/docs/extensions) |
| **Host** | runs many apps on one server (isolates, docker, edges) | in the standard set, on only in that mode |

Every extension has its own README (its page in the catalogue), a version, a changelog and owners.

## Turning one on and off

- **Standard extensions** are on. Turn one off on a single app with `enabled: false` in its `pocketone.yaml` section:

  ```yaml
  bulkmail:
    enabled: false
  ```

  Extensions that require it turn off too, and the startup lines say why.
- **Community extensions** are added to a custom build in Go: `set.Add(myextension.New(...))` on the standard set.
- **On a multisite host**, each instance's `extensions.<name>` settings sit over the defaults, and `enabled: false`
  keeps an extension from running for that instance.

## What an extension is made of

| Part | What it does | Where it shows |
|---|---|---|
| `Name()` | its config key, table prefix and log name | `pocketone.yaml` section `<name>:`, collections `_<name>_*` |
| `Register(app, cfg)` | binds it to an app: its hooks, its contracts | every app it runs on |
| `Contracts()` | the contracts it implements, requires, wraps and works with | the startup lines, the contract catalogue |
| Settings | its `pocketone.yaml` section, read on start | `pocketone config`, the [pocketone.yaml reference](/docs/config-reference) |
| Admin settings | what the app's superusers change while it runs ([how to add them](extensions.md#admin-settings)) | the settings API and MCP tools |
| Migrations | its own tables, tracked apart from the app's `pb_migrations` | `_<name>_*` collections |
| `BindJS`, `TypeScript()` | a global for hooks and page code (`$llm`, `$kv`) and its types | the [JavaScript API](/docs/reference/javascript) |
| Dashboard pages | a [folder of pages](extensions.md#dashboard-pages) through `superdash.pages/v1` | the dashboard's sidebar and tabs |
| Disposable files | caches it can rebuild | `pb_cache/<name>/` |

Everything a client can call is a contract. The only other routes an extension serves are for its own dashboard
screens, under `/api/_ext/<name>/`, for superusers and with no promise to keep them.

## Contracts

Extensions meet only through contracts: named, versioned promises such as `deploy/v1`, `kv/v1` or `llm.text/v1`. Any
extension that provides a contract can stand in for another, and everything else (the dashboard, the CLI, agents,
your `pb_hooks`) calls the contract, never the extension. Some contracts are **internal**: only code in the app calls
them. The others are **wire contracts**, which clients can call too. [How contracts work](contracts.md) explains the idea; the
[contract catalogue](../ext/contracts/README.md) lists every one.

When two extensions provide the same contract, `providers:` in `pocketone.yaml` picks one:

```yaml
providers:
  vacuum/v1: my-vacuum
```

At startup, PocketOne resolves every contract and prints who provides it:

```
standard: litestream/v1 ← litestream
standard: bulkmail off: needs mail.fallback/v1, which nothing provides
```

## Extension APIs

A **wire contract** has operations, and every operation is, from one definition:

| Surface | Where |
|---|---|
| An HTTP endpoint | `/api/_c/<contract>/<operation>`: the [Extension APIs](/docs/extensions/apis) reference |
| A `pocketone` command | `pocketone remote <contract> <operation>`: the [CLI reference](/docs/reference/cli) |
| An MCP tool | at `/mcp`: the [MCP tools](/docs/reference/mcp) reference |
| A hook in Go and JS | `deployv1.OnUpload`, `onDeployUpload`: change the input or refuse the call |

Every caller passes the same check: a superuser's auth token, or an [API token](/docs/tokens) with the
operation's scope. Only paths a standard fixes stay outside `/api/_c/`: `/.well-known/*`, `/mcp`, and
the fallback `/llms.txt`, `/robots.txt` and `/sitemap.xml` (extensions llms-txt, robots-txt and sitemap-xml),
which an app's own files replace.

## From JavaScript

An app's own JS takes part in contracts too:

- Extensions with a JS API add a global (`$llm`, `$kv`, `$bulkmail`) whose types land in the app's `types.d.ts`.
- Each operation has a hook, `on<Contract><Operation>`, that sees the call's input and may change or refuse it.
- `onContracts` in `pb_hooks` provides contracts from JS, and declares the ones the app requires:

  ```ts
  // pb_hooks/contracts.pb.ts
  onContracts((e) => {
    e.provide("mail.fallback/v1", { send(m) { /* deliver it some other way */ } }) // a contract open to JS
    e.require("deploy/v1")        // the start fails (dev mode: warns) when nothing provides it
    e.worksWith("api-tokens/v1")  // shown in the startup lines
    e.next()
  })
  ```

  It runs once after `pb_hooks` load, before bootstrap, and the startup lines show it (`pb_hooks: provides
  mail.fallback/v1; requires deploy/v1`). Methods run on pooled runtimes like any hook handler, so they can't use the
  file's local variables. A Go extension that requires a contract only JS provides is resolved before the JS runs:
  name `pb_hooks` under `providers:` for it in `pocketone.yaml`. `types.d.ts` checks the object `e.provide` gets
  against the contract (`contracts.Providers`).

The [Contracts JavaScript API](/docs/reference/javascript/contracts) lists every hook and type.

## Find your way

- [Extension catalogue](/docs/extensions#all-extensions): every extension, by group, each with its reference page.
- [Contracts](/docs/contracts): every contract, internal or wire, who provides it and who uses it.
- [Extension APIs](/docs/extensions/apis): every endpoint under `/api/_c/`.
- [Adding an extension](extensions.md): build one, step by step.
- [How contracts work](contracts.md): why everything is a contract.
