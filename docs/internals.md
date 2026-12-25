# How PocketOne is built

PocketOne is PocketBase plus extensions. Everything PocketOne adds to PocketBase is one of three kinds of package:

| Piece | Its job | Where | More |
|---|---|---|---|
| **Extension** | Does the work: one feature, such as restore, deploys, API tokens or AI models | `ext/<name>/` | [Extensions](extensions-overview.md) |
| **Contract** | Says what can be asked and what comes back, with a name and a version, such as `remote/v1` | `ext/contracts/<id>/vN/` | [How contracts work](contracts.md) |
| **Types package** | Holds the data several contracts pass around, such as an instance record or what an API token grants | `ext/contracts/types/<name>/vN/` | [How types work](types.md) |

Extensions provide and call contracts. A contract imports types packages for the data it shares with other
contracts. A types package imports no contract. The rules below keep these three apart.

## Rules

### PocketBase's own code

PocketBase's own code changes only to add a hook that an extension needs. Each change is marked `// PocketOne:` and
reviewed by someone who didn't write it. Features live in extensions, so PocketOne can take new PocketBase releases
without porting its features into them.

### One extension per feature

Each feature is one extension: a Go module in `ext/<name>/` with its own README, changelog, docs, `pocketone.yaml`
section and tables (`_<name>_*`). `enabled: false` in `pocketone.yaml` turns an extension off for one app. When an
extension is off or left out of a build, the extensions that require it turn off too, and the app's startup lines say
why.

### How extensions depend on each other

Extensions don't import each other. Each one declares, by contract id, the contracts it provides, requires and works
with, and PocketOne matches those declarations when an app starts. Deploy requires `remote/v1`, not the Remotes
extension, so Remotes can be replaced without changing Deploy.

### Providers

A contract defines the operations, inputs and results, not how they're carried out. The Remotes extension and a
multisite host can each provide `remote/v1`, and the dashboard, the CLI, MCP agents and `pb_hooks` call `remote/v1`
the same way whichever one provides it. A default provider steps aside when another extension provides the contract.
When two extensions could provide it, `providers:` in `pocketone.yaml` picks one.

### Imports between contracts

A contract's package doesn't import another contract's package. When two contracts need the same data, the data moves
to a types package. So dependencies between features come only from extensions' declarations, and releasing
`instance.source/v2` doesn't force a `gate/v2`.

### Types packages

A types package is named for what its data is, not for the contract that used it first, and it holds only fields that
mean the same thing to every user. A search hit has what was searched, the item that matched, where to read it and the
matched text. It has no bucket field, because LLM Search uses buckets and a full-text search over records doesn't. A
provider's own contract can return more fields and convert its results to the shared type.

### Generated APIs

Contracts are **internal** (only code in the app calls them) or **wire** (clients can too;
[the two kinds](contracts.md#internal-and-wire-contracts)). A wire contract's Go interface generates its HTTP endpoint under `/api/_c/<id>/`, its `pocketone remote` command, its
MCP tool, its Go and JavaScript hooks, a typed Go client and its reference page. Every one of those paths checks the
same token scopes and runs the same hooks.

### Startup output and the check

Each app prints at startup which extension provides each contract, and why any extension turned off. The
[contract catalogue](../ext/contracts/README.md) lists who provides, requires and works with each contract, and each
types package's page lists what imports it. `go run ./.github/extensions check` fails when a contract imports another
contract, when a types package is misplaced or misnamed, and when an extension declares a contract that doesn't exist.

### Versions

Contracts and types packages carry their major version in their path: `remote/v1`, `types/grant/v1`. After the
first stable release, a change to what a contract promises is a new `v2` beside `v1`, so code written against `v1`
keeps working. During alpha, `v1` still changes in place, with an upgrading note in the changelog.

## Example: API tokens

- The api-tokens extension stores tokens, issues them and checks them. It provides `api-tokens/v1` (an app's token
  API) and `api-tokens.verify/v1` (another server checks one of the app's tokens).
- The pocker extension, which runs many apps on one server, provides `instance.tokens/v1`: the host checks a token
  one of its apps issued, so it can accept it on routes the host answers itself.
- All three contracts answer with the same data, `types/grant/v1`: who a token acts as, which scopes it holds,
  and the rules for reading a scope list. None of the three contracts imports another.
- Deploy, MCP and Remotes work with `api-tokens/v1`. They don't import api-tokens; they read the grant through the
  contract, and they'd work the same with any other provider of it.

## Where to go next

- [Extensions](extensions-overview.md): kinds of extension, turning them on and off, and what each is made of.
- [Contracts](contracts.md): how contracts work, with `remote/v1` as the example.
- [How types work](types.md): where shared data lives, how it's named, and how it changes.
- [Adding an extension](extensions.md), [Adding a contract](../ext/contracts/ADDING.md) and
  [Adding a type](../ext/contracts/types/ADDING.md): building your own.
