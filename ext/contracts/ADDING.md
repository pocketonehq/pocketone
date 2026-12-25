# Adding a contract

A contract is a promise every provider keeps and every caller relies on, so add one only when none fits. New to the
idea? Read [How contracts work](../../docs/contracts.md) first.

## Before you add one

In this order of preference:

1. **Use an existing contract.** Search the [catalogue](README.md). If a contract already promises what your extension
   needs, require it or work with it. If one already promises what your extension offers, provide that one: your
   extension then stands in for the current provider (a default steps aside; otherwise `providers:` in
   `pocketone.yaml` picks).
2. **Extend an existing contract.** These leave its promise unchanged: provide it alongside others, for contracts that
   take a chain (`mail.fallback/v1`); decorate whatever provides it (`Contract.Wrap`); add or replace `pocketone`
   commands through [`cli.commands/v1`](cli/commands/v1/README.md); give it a dashboard screen (`Contract.UI`). If the
   promise itself has to change, add `vN+1` beside `vN`, reviewed with the contract's owners. A published `vN` never
   changes what it promises.
3. **Add a new contract only when none fits.** Keep it small and name it for what it does (`mail.fallback/v1`), not
   for your extension. When only one technology does the job and its name is what people call it
   (`litestream/v1`, `vacuum/v1`), that name is the contract's. If a second provider is plausible,
   name the job. A new optional ability next to an existing contract is a small companion contract
   (`mail.suppression/v1` beside `bulkmail/v1`), not a second copy of the contract with changes. In the commit message,
   name the contracts you checked and say why none fits.

Whoever first creates a contract owns it; an extension author who adds one owns both the contract and the extension
that provides it. Ids are unique across PocketOne. Contracts are reviewed like PocketOne's core.

## The folder

A contract is a folder `ext/contracts/<id path>/vN/` (`mail.fallback/v1` → `mail/fallback/v1/`) with:

- the Go package: the interface, and for a wire contract its `//contract:` directives and the generated
  `zz_contract.go` (an internal one can declare itself: `var Contract = extkit.NewContract[Store]("kv/v1", extkit.One)`);
- a `README.md`, its page on pocketone.dev, with front matter and four sections in this order:

  ```markdown
  ---
  owners: ["@your-github-handle"]
  summary: "One line: what the contract promises."
  ---

  # mail.fallback/v1

  ## Use        how to call it: Go and pb_hooks, and for a wire contract HTTP, MCP and CLI
  ## Provide    how to implement it
  ## Extensions (generated: who provides, requires and works with it)
  ## License    MIT
  ```

A contract's package imports no other contract's package. A contract's own types stay in its
package; once a second contract needs one, it moves to a types package in `ext/contracts/types/<name>/vN/`, named for
what it is, so dependencies between features are only the ones extensions declare (`Requires`, `WorksWith`).
[How types work](../../docs/types.md) has the rules, and [Adding a type](types/ADDING.md) the steps.

The catalogue table and each README's Extensions section are generated from the READMEs and every extension's
`Contracts()`: run `go run ./.github/extensions contracts` (CI fails when they're stale, or when an extension names a
contract that doesn't exist).

## Internal or wire

A contract is **internal** (only code in the app calls it) until one of its methods is an operation, which makes it a
**wire contract** ([the two kinds](../../docs/contracts.md#internal-and-wire-contracts)). There's nothing to declare:
the catalogue reads it from the code. Say which it is in the README's introduction.

Make it internal when it's something features are built on, not a feature a person or an agent would use: storage
(`kv/v1`, `cache/v1`), a chain, middleware. Whoever can call an operation can do all it does, so an operation on
storage that everyone shares hands out every extension's data. A person's part of an internal contract is
usually a small wire contract beside it, as `cache.clear/v1` is beside `cache/v1`.

## Operations

Every contract is a Go interface, looked up in the same process (`fallbackv1.Contract.Of(app)`). A method with an
`//op:` line is also an **operation**: an HTTP endpoint under `/api/_c/<id>/` with its own method and path
(`//op: POST restart`; a `{name}` segment in a GET or DELETE path, `//op: GET /{id}`, fills the input field of that
name) and who may call it (see [Access and scopes](#access-and-scopes)), an MCP tool on apps with an
MCP server, a `pocketone remote` command, action hooks (`remotev1.OnRestart`, `onRemoteRestart` in `pb_hooks`) and a
client method. Inputs and results are JSON, uploads (`extkit.RawIn`), downloads (`extkit.RawOut`) or streams
(`extkit.Stream`, sent as server-sent events: a GET or a POST, pushed as they happen with `Run` or polled with `Poll`).
Every caller (HTTP, MCP, Go) passes the same scope check and hooks. Methods without `//op:` stay in-process: Go types
that can't cross the wire (middleware, `*tls.Config`, readers), or plumbing no client should reach.

Mark a method as an operation when a client, an agent or the dashboard would want to call it. One contract can mix
both: mail.feedback/v1's `Status` is an operation, its `Name` and its events are Go only.

- **Many providers:** an operation on a contract with many providers asks each one and answers one entry per provider,
  `{"providers": [{"provider": "ses", "result": {...}}, {"provider": "x", "error": "..."}]}` (`extkit.Fanout`). Such
  operations take JSON and return a value. Keyed contracts can't have operations yet.
- **Routed:** a wire contract whose provider is an `http.Handler` serving everything under `/api/_c/<id>/` as it is, for an
  API a protocol shapes (OAuth) or an existing API moved under a contract (deploy/v1). It has no generated code.

A multisite host can provide a contract with operations (one provider) or a routed one for its instances, so it works
for instances that run stock PocketBase.

## Write the interface

A contract is an interface with `//contract:` directives; [`contractgen`](cmd/contractgen/main.go) writes the rest
(`zz_contract.go`) with `go generate ./...`. A test fails when a generated file is stale.

```go
//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

// Deployer sends a project's code to an app.
//
//contract:id deploy/v1
//contract:host
//contract:js hooks
//contract:title Deploys
//contract:allows Upload code to the app
type Deployer interface {
	// Upload writes changed files to the app.
	//
	//op: POST upload
	Upload(ctx context.Context, a extkit.Auth, in UploadInput) (UploadResult, error)
}
```

Methods take `ctx`, then (operations) `extkit.Auth`, then at most one input; they return `error` or one value and
`error`. An operation's doc comment is its MCP tool's description. A bare `//op:` means `POST <op name>`.

A contract `pb_hooks` can touch (`//contract:js hooks` or `open`) also gets `zz_contract.d.ts`, its TypeScript for
`types.d.ts`: each action hook typed with its operation's input (`onExampleUpload(handler: (e:
contracts.CallEvent<contracts.example.v1.UploadInput>) => void)`), and for `open` the interface `e.provide` checks
(`contracts.Providers["mail.fallback/v1"]`). Hooks see the Go value, so fields carry Go names with the first letter
lowered (`maxTokens`); a JS provider gets JSON, so fields carry their json names, `omitempty` ones optional.

## Access and scopes

A contract speaks only **scopes** and **owners**. It never names a role, a collection or "superuser": who holds a
scope is the app's policy ([access/v1](access/v1/README.md), provided by [Access](../access/README.md)). Every
operation's `//op:` line is one of:

```
//op: METHOD [path] [perm=<group>] [read] [owner=<field> | owned=<field>]
//op: METHOD [path] public proof=signature|link|none [identity]
```

- **Its scope** is the contract's namespace: the id's name with dots and dashes as `_` (`mail.suppression/v1` →
  `mail_suppression`). `perm=<group>` gives it a group of its own (`perm=refunds` → `billing:refunds`): put admin
  operations in their own group so a default that gives owners the namespace doesn't reach them.
  `//contract:perm <namespace>` shares one namespace on purpose (the `llm.*` contracts share `llm`).
- **Its name for people.** `//contract:title <name>` names the scope in the API tokens screen, as a short noun
  ("Key-value store" for `kv`). Each scope needs one; a group has its own (`//contract:title:refunds Refunds`), and the
  `:read` half shares its scope's.
- **What it allows.** `//contract:allows <text>` says what the scope lets someone do, in words for the person granting
  it: the API tokens screen and the OAuth consent page show it. Start with a verb and name no contract or operation
  ("Restart the app, and see its status and logs"). Each scope needs one: `//contract:allows:read` for the `:read` half,
  `//contract:allows:refunds` for a group, `//contract:allows:admin:read` for a group's `:read` half. A scope whose
  operations only read needs no `:read` text. Contracts that share a
  namespace repeat its names and texts word for word (`extensions check` compares them). Name what a person would want to know
  before granting it: money spent, mail sent, things deleted, other people's data, secrets.
- **Reads.** A GET only reads; `read` marks a POST that only reads. A read operation also passes with the scope's
  `:read` half, a write operation only with the scope itself, which covers its reads too.
- **Owners.** An operation that acts on one owner's data says where the owner is: `owner=<field>` when an input field
  holds the owner's record id, `owned=<field>` when it holds the id of a thing the provider looks up
  (`OwnerOf(ctx, field, id)`, which the contract then declares). When that owner isn't the caller, the caller's grant
  must reach every owner (`billing@all`). Without either, the operation isn't about anyone's data, and the scope is
  enough.
- **Public** operations take no credential and prove the request another way, which the provider checks:
  `proof=signature` (a webhook signed by a processor or AWS), `proof=link` (a signed link from an email or page) or
  `proof=none` (only public facts, such as a checkout page by id). A scoped token that holds nothing in the contract's
  namespace calls a public operation as anonymous; `identity` lets it through as itself (whoami).

The gate in `extkit.Run` enforces all of this before the provider runs: a provider may check more (a signature, a
state), never less. Superusers hold `*@all`, fixed. A token never does more than its scopes: its principal's grants,
narrowed to the scopes the token was given.

Token services register the scopes from these declarations (`<scope>`, and `<scope>:read` when the group has reads);
MCP names the tools (`<namespace>_<op>`) and lists a caller only the ones its grants allow. Neither is declared in
the contract. An extension that wants its users to hold a scope out of the box ships a default row
(`accessv1.AddDefault`); a superuser may switch it off.

After changing a contract interface, run `go generate ./...` in `ext/contracts`, then
`go run ./.github/extensions contracts` and `go run ./.github/extensions check`.

## A dashboard screen

A contract can bring its own dashboard screen (`Contract.UI(name, fsys)`): it shows on every app that provides the
contract, whichever extension does, and calls only the contract's API. settings/v1's pages under Settings → Extensions work this
way.

## Next

- [Adding an extension](../../docs/extensions.md#working-together-contracts): declare, provide and use your contract.
- [`internal/example/v1`](internal/example/v1/example.go): a test-only contract with operations that exercises the generated code.
