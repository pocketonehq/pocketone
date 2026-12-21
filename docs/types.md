# How types work

A contract is behavior: a Go interface with an id, which an extension provides and others call. The data that goes in
and out of it is Go types: records, inputs, results. Most of those types belong to one contract. The ones several
contracts use live in a **types package**. This page covers why, and the rules for naming, versioning and checking
them. The [types catalogue](../ext/contracts/types/README.md) lists every types package, and
[Adding a type](../ext/contracts/types/ADDING.md) is how to make one.

## The two kinds of package

Most types belong to one contract and live in its package, next to the interface: `restore/v1`'s inputs and results
are in `ext/contracts/restore/v1`. Some types are used by more than one contract. The instance record is what
`instance.source/v1` serves, and also what `runtime/v1`, `gate/v1` and the `instance.watch`, `lookup` and `resolve`
contracts take. Shared types like that live in a **types package**, apart from every contract.

| | Contract | Types package |
|---|---|---|
| What it is | A promise: an interface with an id | Data: structs, constants and small functions on them |
| Where | `ext/contracts/<id path>/vN/` | `ext/contracts/types/<name>/vN/` |
| Provided, required, chosen | Yes | Never: there's nothing to provide |
| May import | Types packages, never another contract | Other types packages, never a contract |
| Versioned | `restore/v2` beside `restore/v1` | `types/grant/v2` beside `types/grant/v1` |
| Go package | Last part, then the version: `llm.search/v1` is `searchv1` | All parts, then `types`, then the version: `types/llm/call/v1` is `llmcalltypesv1` |

## Why they're separate

A contract imports no other contract. If `gate/v1` imported `instance.source/v1` to get the instance record, the code would say
that a gate depends on a source, and it doesn't: a gate works with or without a source provider. Which features need
which is declared in one place only, an extension's `Contracts()` (`Requires`, `WorksWith`), and never implied by an
import. Go can't tell an import for a type from an import for behavior, so the rule is that a contract imports no other
contract at all.

Keeping shared types apart also keeps versions apart. A new `instance.source/v2` doesn't force a `gate/v2`, because both use
`types/instance/v1` until one of them has its own reason to change.

Contracts import types packages, types packages import only other types packages, and
nothing imports a contract except the extensions that provide or call it.

## The rules

1. A contract package imports no other contract package. It may import types packages, `extkit` and PocketBase.
2. A types package imports no contract. It may import another types package (`types/llm/call/v1` uses
   `types/search/v1`).
3. Types packages live only in `ext/contracts/types/<name>/vN/`. There's no `types` folder anywhere else.
4. A types package is named for what its types are, never for who uses them, and written like a contract id:
   `types/llm/call/v1` reads as `llm.call/v1`.
5. Its Go package name is the name's parts run together, then `types`, then the version: `llmcalltypesv1`.
6. Only types two or more contracts use move to a types package. A type one contract uses stays in that contract.
7. Shared behavior isn't a type. Hooks that every `llm.*` provider triggers are in `ext/contracts/llm`; helpers about
   contracts themselves, such as `extkit.ToolName` (the MCP tool name of an operation), are in `extkit`.

Extensions are free to import any contract or types package they use. The rules are about contracts and types
packages, not about the extensions that provide or call them.

## Naming

A types package and a contract can have the same name. `types/search/v1` holds what searches share, and
`llm.search/v1` is one contract that searches. The Go names differ (`searchtypesv1`, `searchv1`), so a file can import
both without an alias. If a types package needs a name that's already a contract's (`search/v1` and `types/search/v1`),
that's fine; the path and Go name keep them apart.

Name by subject, from general to specific, with dots between parts: `instance`, `grant`, `llm.call`. Don't put a
contract id in a types name (`types/instance/source/v1` would tie it to one contract).

## Versions

A types package is versioned like a contract. Within `vN`, a type may gain an optional field, constant or function, as
long as code that ignores the addition keeps working and an empty field means what it meant before. Renaming or
removing anything, or changing what a field means or which values it takes, makes `vN+1` beside `vN`. Each contract
moves to the new version in its own next version, so `gate/v1` can stay on `types/instance/v1` while
`instance.source/v2` uses `types/instance/v2`.

While PocketOne is in alpha, contracts and types packages still change in place: a rename, a removed field or a
new shape lands in `v1`, with an **Upgrading** step in the changelog, and no `v2` is made. The version rules above
apply from the first stable release.

## Documentation

Contracts and types packages are written for people building extensions and custom builds, not for an app's end
users, so each has one page and no `docs/` folder. A contract's README explains the promise; a types package's README
explains the data. A types package's README is its page at `/docs/types/<name>/vN`, with a generated list of the
contracts, types packages and extensions that import it. [Adding a type](../ext/contracts/types/ADDING.md) has the
template.

## How the rules are kept

`go run ./.github/extensions check`, which CI and the nightly run, fails:

- a contract that imports another contract,
- a types package that imports a contract,
- a `types` folder anywhere but `ext/contracts/types/`,
- a types package that isn't in a `vN` folder,
- a types package whose Go name isn't `<parts>types<vN>`,
- a types package without a README, its front matter (`owners`, `summary`) or its sections in order.

The rest is review. Types packages are reviewed like contracts: a new one, or a type moved into one, needs a name that
says what it is, and a change to one is checked against the version rules above. Whether a type is shared at all
(rule 6 above) and whether something is behavior rather than data (rule 7) are review calls the check can't make.
