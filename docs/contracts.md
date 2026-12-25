# How contracts work

PocketOne is PocketBase plus extensions. What keeps those extensions from turning into a pile of plugins that know
too much about each other is how they meet: through **contracts**.

## The idea

A contract is a promise with a name and a version. `remote/v1` promises one thing: *control this app from
afar*. It says what you can ask and what you get back. It says nothing about how.

An extension that keeps the promise **provides** the contract. Everything else talks to the contract, never to the
extension behind it: other extensions, your `pb_hooks` and, for a [wire contract](#internal-and-wire-contracts), the
dashboard, the `pocketone` command and an AI agent over MCP.

That's the whole rule: **every API an extension offers is a contract.** Extensions never import each other. The one
exception is an extension's own dashboard screens, which may call its unpublished routes under
`/api/_ext/<extension>/`: superusers only, with no promise to anyone else, changing whenever the screens do.

## An example: remote/v1

Every PocketOne app can be checked on and restarted from afar. Who does the work depends on where the app runs:

| Provider | How it does it |
|---|---|
| [Remotes](../ext/remotes/README.md), the default | The app answers for itself. |
| [Docker](../ext/docker/README.md), on a multisite host | The host answers for the instance and restarts its container, so it works for a stock PocketBase image with no PocketOne extensions in it. |

Asking looks the same whoever answers:

```bash
pocketone remote restart                                               # the command line
curl -X POST https://app.example.com/api/_c/remote/v1/restart \
  -H "Authorization: $TOKEN"                                           # HTTP
```

An agent asked to "restart my app" calls the same operation as an MCP tool.

If something better comes along tomorrow, it provides `remote/v1`, and nothing that restarts apps has to change.

Some contracts have one provider and will likely keep it. [litestream/v1](../ext/contracts/litestream/v1/README.md) is
what Litestream does, so it has Litestream's name. It's a contract for the other reasons below: one surface, the same
checks on every path, and hooks.

## Internal and wire contracts

Who can call a contract depends on which of two kinds it is:

| | Who calls it | Examples |
|---|---|---|
| **Wire contract** | Clients, over HTTP, the `pocketone` command or MCP, and code in the app | `remote/v1`, `deploy/v1`, `billing/v1` |
| **Internal contract** | Only code in the app: extensions, and your own JS where the contract or an extension offers it (`$kv`) | `kv/v1`, `cache/v1`, `payments/v1` |

Both are Go interfaces with a name and a version, provided, required and replaced the same way. A wire contract also
marks methods as **operations**, and each operation is an endpoint, a command, a tool and a hook. An internal contract
has none, so there's no address for it under `/api/_c/` and no token scope to grant.

- **Why one is internal:** it's what features are built on (`kv/v1` holds every extension's settings, keys included), or
  it deals in things that can't be sent to a client, such as middleware (`http.wrap/v1`) or TLS settings (`tls/v1`).
- **What people see of one** comes from the extension that provides or uses it. `robotstxt/v1` is internal, and its
  provider serves `/robots.txt`; `mcp/v1` is internal, and its provider serves `/mcp`.
- **A wire contract can keep methods to code.** `mail.feedback/v1`'s providers raise their reports as Go events, and its
  `status` operation tells any client whether bounces come back.
- **Many providers:** when several extensions provide a wire contract, an operation asks each one and answers with one
  entry per provider.
- **Routed:** a wire contract whose API its provider writes by hand, because a protocol fixes its shape (`oauth/v1`) or it
  carries files (`deploy/v1`). It's served under `/api/_c/<id>/` too, and provided, chosen and listed like any other.

The [catalogue](../ext/contracts/README.md) says which kind each contract is.

## Why it matters

- **Swap anything.** Any extension that provides a contract can stand in for another. One line in `pocketone.yaml`
  chooses when several could.
- **Build on anything.** Extensions depend on contracts, not on each other: Deploy requires `remote/v1`, not "the
  Remotes extension". Replace Remotes and Deploy keeps working.
- **One surface, promised.** If a client can call it, it's in a contract: named, versioned, documented and checked.
  Every extension API lives under `/api/_c/<contract id>/` (an extension's own screens may also call its unpublished
  `/api/_ext/<extension>/` routes); only paths a standard fixes stay at the root
  (`/.well-known/*`, `/mcp`, and the fallback `/llms.txt`, `/robots.txt` and `/sitemap.xml` (extensions llms-txt,
  robots-txt and sitemap-xml), which an app's own files replace).
- **Written once, reachable everywhere.** A wire contract's interface is the source for everything around it. Each
  operation is at once an HTTP endpoint, a `pocketone remote` command, an MCP tool, a hook in Go and in `pb_hooks`,
  and a typed client call. Every one of those paths passes the same checks: superusers only unless the operation is
  public, the token's scopes, and the action hooks.
- **Nothing hidden.** Each app prints who provides what when it starts; `pocketone remote whoami` lists the wire contracts
  an app offers; the [catalogue](../ext/contracts/README.md) lists every contract with the extensions that provide it, require it and
  work with it.

## What one interface gives you

Write the interface, mark its operations, run `go generate`, and a wire contract like `remote/v1` gets all of this:

| Surface | `remote/v1` |
|---|---|
| HTTP API | `GET /api/_c/remote/v1/status`, `POST /api/_c/remote/v1/restart` |
| Command line | `pocketone remote status`, `pocketone remote restart` |
| MCP tools | `remote_status`, `remote_restart` |
| Hooks | `remotev1.OnRestart(app, ...)` in Go, `onRemoteRestart(...)` in `pb_hooks` |
| Client | `remotev1.NewClient(url, token, nil).Restart(...)` |

A contract can also bring a dashboard screen that works for any provider, as `settings/v1` does.

## Who provides what

When an app starts, PocketOne settles every contract and says what it decided:

```
standard: litestream/v1 ← litestream
standard: mail.fallback/v1 ← mailtrap
standard: deploy/v1 ← deploy (default)
```

- **Defaults.** A standard extension often provides a contract as the default: it steps aside as soon as anything
  else provides it.
- **Choices.** When two extensions provide a contract that takes one, the app won't start until `pocketone.yaml`
  picks one:

  ```yaml
  providers:
    vacuum/v1: my-vacuum
  ```

- **Chains.** Some contracts take several providers in order. Mail with SMTP off goes through `mail.fallback/v1`'s
  chain: the dev inbox in dev mode, then a host's relay.
- **Your own JS.** An app's `pb_hooks` can provide contracts too, in `onContracts((e) => e.provide(...))`.
- **The host.** On a multisite host, some contracts are answered by the host for its instances. An instance running a
  stock PocketBase image in Docker has no PocketOne extensions inside it, but the host still answers `remote/v1` for
  it, so `pocketone remote logs` works there too. The host's own parts are contracts as well: what runs instances
  (`runtime/v1`, Pocker or Docker), what admits requests (`gate/v1`), its TLS (`tls/v1`).

## Versions

A contract's id carries its major version only: `remote/v1`. Within `v1` the promise doesn't change. Changing it
means a `remote/v2` beside `v1`, so whatever relies on `v1` keeps working. A new optional ability is usually a new,
small contract rather than a change to an old one.

While PocketOne is in alpha, `v1` contracts and types packages still change in place: a rename, a removed field or a
different shape lands in `v1`, with an **Upgrading** step in the changelog, and no `v2` is made. The version rules
apply from the first stable release.

## Contracts and types

A contract is behavior. The data that goes in and out of it is Go types, and most of those live in the contract's own
package. Types that two or more contracts share, such as the instance record or what an API token grants, live in
**types packages** under `ext/contracts/types/<name>/vN/`, apart from every contract. A contract imports no other
contract, so which features need which is declared only in extensions' `Contracts()`. The rules for adding, naming,
versioning and checking types packages are in [How types work](types.md).

## Where contracts live, and who owns them

Every contract, from the standard set or the community, lives in one place: `ext/contracts/<id path>/vN/`
(`mail.fallback/v1` is `ext/contracts/mail/fallback/v1/`), beside the extensions in `ext/<name>/`. One place means one
namespace, so two authors can't publish different `rehash/v1`s, and one place to look for what you can build on. Each
contract has a README with its owners, its one-line promise and a generated list of the extensions that provide it,
require it and work with it. Whoever first creates a contract owns it; [Adding a contract](../ext/contracts/ADDING.md)
covers when and how.

## Words

| Word | Meaning |
|---|---|
| **Contract** | A named, versioned promise: a Go interface that extensions provide and call. |
| **Wire contract** | A contract clients can call too: its operations are an API, commands, MCP tools and hooks (`remote/v1`). |
| **Internal contract** | A contract only code in the app can call: no API, commands, tools or token scopes (`kv/v1`, `cache/v1`). |
| **Operation** | A method of a wire contract that clients can call. |
| **Types package** | Versioned data two or more contracts share, in `ext/contracts/types/<name>/vN/`. Never provided or required. |
| **Provide** | An extension keeps the promise for an app. |
| **Require** | An extension can't work without the contract; without a provider it's turned off, and the startup lines say why. |
| **Works with** | An extension uses the contract when something provides it. |
| **Default** | A provider that steps aside when any other extension provides the contract. |
| **Host-provided** | A multisite host answers the contract for its instances. |

## Next

- [Contract catalogue](../ext/contracts/README.md): what each one promises, and who provides, requires and works with it.
- [Adding an extension](extensions.md): declare, provide and use contracts in your extension.
- [Adding a contract](../ext/contracts/ADDING.md): when to add one, its folder and README, and the generated code.
