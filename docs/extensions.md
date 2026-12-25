# Adding an extension

A PocketOne extension is Go code compiled into your build. There are two kinds, by where they run:

- **App extensions** add to an app: Go routes, PocketBase hooks, collections, admin dashboard screens, a JS API for
  `pb_hooks`, contracts other extensions use. They run on every app: a standalone app, or each instance of a
  multisite host. Almost every extension is one.
- **Host extensions** add to a multisite host, the process that serves many instances: request gates (firewall, rate
  limits), TLS, middleware around every instance, instance sources, background jobs.

How a multisite host runs its instances (as isolates in its own process with [pocker](../ext/pocker/README.md), in containers with
[docker](../ext/docker/README.md), or both) is the host's `runtime/v1` contract. App extensions don't depend on it.

## App extensions: `extkit`

Write an extension once, against [`extkit`](../ext/extkit/extkit.go) (its own module,
`pocketone.dev/ext/extkit`; core has no part in it), and the same value runs on every app:

```go
type Extension struct{ cfg Config }

func New(cfg Config) *Extension { return &Extension{cfg: cfg} }

func (p *Extension) Name() string { return "hello" } // config key, `_hello_<table>` collections, pb_cache/hello, logs

func (p *Extension) Register(app core.App, cfg extkit.Config) error {
    c := p.cfg
    if err := cfg.Decode(&c); err != nil { // this app's settings over the defaults (json tags)
        return err
    }
    app.OnServe().BindFunc(func(se *core.ServeEvent) error { /* routes, UI extensions */ return se.Next() })
    return nil
}

// optional: a $hello global in the app's JS hooks
func (p *Extension) BindJS(app core.App, rt js.Runtime) { /* rt.Set("$hello", ...) */ }

// (a Go function there that takes a ctx first uses extkit.AppFor(ctx, app), so it's part of its caller's transaction)

// optional: its TypeScript declarations, added to each app's types.d.ts
func (p *Extension) TypeScript() string { return `declare var $hello: { greet(name: string): string };` }
```

- **Every app has the [standard set](../ext/standard/README.md)** (tokens, mcp, litestream, deploy and the rest). Add yours
  to it: `set.Add(myextension.New(...))`. On a standalone app, build the app with `set.NewApp(...)`, or build it
  yourself and call `set.Register(app, jsvm.Config{...})`. The stock binary does the second: `pocketbase.NewWithConfig`,
  then `set.Register` ([`examples/pocketone`](../examples/pocketone/binary/binary.go)). Without the set:
  `extkit.MustRegister(app, extensions...)`, and `extkit.BindJS(app, vm, extensions...)` in jsvm's `OnInit`.
- **On a multisite host** every instance gets the set, with that instance's `extensions.<name>` settings over your
  constructor's defaults. `enabled: false` there means `Register` and `BindJS` are never called for that instance.
  What runs inside an instance depends on its runtime: pocker registers the set in each isolate; a docker instance runs
  the `pocketone` binary in its container, so it has the stock set (your own extras need your own image); an instance
  on a stock PocketBase image runs none, and gets only the contracts the host provides for it
  ([Working together](#working-together-contracts)).
- **Routes:** an extension has none of its own. Its API is contracts, mounted for you under `/api/_c/<id>/`; design
  the contract in `ext/contracts` first ([Working together](#working-together-contracts)). Settings that
  superusers change go through `settings/v1` ([Admin settings](#admin-settings)). Only paths a standard fixes stay at the root (`/.well-known/*`, `/mcp`, and the
  fallback `/llms.txt`, `/robots.txt` and `/sitemap.xml` (extensions llms-txt, robots-txt and sitemap-xml), which an
  app's own files replace). The
  conformance test fails any other route unless `conformance.Options.AllowRoutes` lists it with a reason.
- **Scheduled work** is a cron job added with `extkit.Cron(app, Name, "ledger_prune", "41 3 * * *", fn)`, in `Register` or
  when the app serves. It's named `__p1_ext_<name>_<job>__`, with your extension's name as it is, hyphens included
  (`__p1_ext_llm-search_refresh__`), so **Settings → Crons** shows whose job it is. The conformance test fails any other
  name.
- **Process-wide settings** come from a `pocketone.yaml` section your extension owns (`extkit.NewSection`).
- **State per app:** keep it in `app.Store()`. Something shared across apps (a pool, a client) closes through
  `extkit.Closer`. Data that must survive a restart goes in your own collections
  ([Your schema](#your-schema-migrations-and-table-names)); files you can rebuild go in `pb_cache`
  ([Disposable files](#disposable-files-pb_cache)). Never write into `pb_data` yourself, and never into the app's
  `pb_migrations`.
- **Name the command with `extkit.Command`:** when a message tells people what to run ("run 'pocketone login
  prod'"), build it from `extkit.Command` (default `pocketone`), never a literal. A build shipped under another name
  (PocketHost's, say) sets it once in `main`, or with `-ldflags "-X pocketone.dev/ext/extkit.Command=pockethost"`.
- [bulkmail](../ext/bulkmail/extension.go) is the reference implementation, and
  [`ext/standard/example`](../ext/standard/example/main.go) a complete program.

## Your schema: migrations and table names

An extension that stores records owns its collections and creates them with its own migrations, in Go, shipped in
its module. Never copy its schema into an app's `pb_migrations`.

```go
func (p *Extension) Migrations() []extkit.Migration {
    return []extkit.Migration{
        {Name: "0001_chats", Up: createChats, Down: dropChats},
        {Name: "0002_chats_title_index", Up: addTitleIndex, Down: dropTitleIndex},
    }
}

func createChats(txApp core.App) error {
    c := core.NewBaseCollection("_hello_chats")
    c.Fields.Add(&core.TextField{Name: "title"})
    return txApp.Save(c)
}
```

- **An extension with a `Migrations()` method is an `extkit.Migrator`.** extkit applies its pending migrations on every
  app it runs on (each isolate has its own database): at bootstrap, right after PocketBase's own system migrations,
  so its collections exist for every command, before the app's `pb_migrations` run at serve, and an app migration may
  refer to them.
- **Order:** within an extension, by `Name` (zero-pad the numbers: `0001_chats`); across extensions, in the order they
  register, which puts a contract's provider before the extensions that require it.
- **Each migration runs in a transaction**, like PocketBase's: one that fails leaves nothing behind and stops the ones
  after it, and the app doesn't start.
- **History** is in `_extension_migrations` (extension, name, applied), apart from the app's `_migrations`, so the
  app's `migrate down` and `migrate history-sync` never touch your tables, and turning your extension off keeps its
  history. `pocketone extensions migrations` lists every extension's migrations; `pocketone extensions migrate down
  <extension> [n]` reverts the last n (`0`: all). A migration with no `Down` can't be reverted.
- **Never edit a migration that has shipped.** Change the schema with a new one. To rename a collection, use
  `extkit.RenameCollection(name, id, from, to)`: it renames by id (keep the id, so code that finds it by id keeps
  working), works on system collections, and reverts.
- **They build into the binary**, so there are no files to copy into the app. A migration that needs a file (a SQL
  script, a JSON schema) embeds it with `//go:embed` and reads it in `Up`.

**Table names:** every collection your extension creates is named **`_<name>_<table>`**: your extension's name with
hyphens as underscores, then the table: `_bulkmail_campaigns`, `_oauth_server_clients`, `_llm_chat_messages` (for
llm-chat). The leading underscore keeps them apart from the app's own collections, and the name says which extension
owns a table. The conformance test fails any other name unless `conformance.Options.AllowCollections` lists it with a
reason (a collection the app's users are meant to see and edit, say). When one extension's prefix starts with
another's (`llm`'s `_llm_` and `llm-chat`'s `_llm_chat_`), the shorter one never names a table under the longer
one's prefix; `go run ./.github/extensions check` refuses it.

The conformance test checks a Migrator's migrations too: they apply at bootstrap, applying again does nothing,
reverting all of them changes the schema, and applying them again brings back exactly what they made.

## Disposable files: `pb_cache`

Files your extension can rebuild (a download, a computed index, a model's saved state) go in **`pb_cache/<name>/`**,
next to `pb_data`. Get the folder from extkit, never build the path:

```go
dir, err := extkit.CacheDir(app, p.Name())       // this app's pb_cache/hello, created
shared, err := extkit.HostCacheDir(app, p.Name()) // one folder for every app of the process (a shared store)
```

- **Anything in it may be deleted at any time** (`pocketone cache clear`, an admin, a cleanup), and your extension
  carries on: it rebuilds, re-downloads or re-reads what it needs. If losing a file loses data, it doesn't belong
  here: put it in a collection.
- **Never backed up, deployed or synced:** it's outside `pb_data`, so backups skip it, and `deploy` and `dev` leave it
  out like `pb_data`. Apps add `pb_cache/` to their `.gitignore`.
- **Per app:** each app has its own, and one instance never sees another's. On a multisite host an instance's
  `pb_cache` is outside its folder, in the host's `pb_cache/instances/<instance id>/` (`CacheDir` returns it), so
  copies, archives and moves of the instance folder never carry it. `HostCacheDir` is for caches that serve every
  instance at once; it is the host's own `pb_cache/<name>/` (a single app is its own host). Never put one instance's
  data there.
- **Keep it bounded.** Give your cache a size budget (a setting with a sensible default) and evict past it; on a host,
  every instance's cache shares the host's disk.
- `pocketone cache` shows each folder and its size; say in your README what yours holds and whether it may grow large.

## Working together: contracts

> [How contracts work](contracts.md) is the idea: every API an extension offers is a named, versioned contract, any
> extension can provide one, and everything else calls the contract, never the extension. This section is how to do
> it in code.

When you design an extension:

1. **Find the contracts you need** in the [catalogue](../ext/contracts/README.md). Use them; don't reach into another
   extension.
2. **Decide what you offer.** Anything a client calls is a contract. If one already promises it, provide that one
   (your extension then stands in for the current provider). If not, design the contract first:
   [Adding a contract](../ext/contracts/ADDING.md).
3. **Declare it** in `Contracts()` and **provide it** in `Register`. The startup lines, whoami and the catalogue show
   it from then on.

An extension declares what it implements, requires and works with:

```go
func (e *Extension) Contracts() extkit.Contracts {
    return extkit.Contracts{
        Implements: extkit.IDs("deploy/v1"),
        Defaults:   extkit.IDs("deploy/v1"), // steps aside if another extension provides it
        WorksWith:  extkit.IDs("api-tokens/v1"), // used when present
    }
}

func (e *Extension) Register(app core.App, cfg extkit.Config) error {
    deployv1.Contract.ProvideDefault(app, myDeployer{})
    return nil
}
```

At startup PocketOne resolves every contract and prints who provides it:

```
standard: deploy/v1 ← fastdeploy (default deploy stepped aside)
standard: bulkmail off: needs mail.fallback/v1, which nothing provides
```

- **Look contracts up after registration** (in hooks, at serve time): `deployv1.Contract.Must(app)`. A lookup inside
  `Register` panics.
- **Defaults, conflicts, choices.** A default steps aside for any other provider. Two other providers of a contract that
  allows one fail the start until `pocketone.yaml` picks one (`providers: { mail.fallback/v1: mailrelay }`).
- **Wrappers** decorate whatever provides a contract (`Contract.Wrap`), in registration order.
- **Internal or wire:** only code in the app calls an internal contract (`kv/v1`); clients can call a wire contract too
  ([the two kinds](contracts.md#internal-and-wire-contracts)). Its operations make it one.
- **Operations:** a contract method marked `//op:` has an HTTP API at `/api/_c/<id>/<op>`, action hooks in Go
  (`deployv1.OnUpload`) and JS (`onDeployUpload`), an MCP tool and a client method; unmarked methods stay in Go.
  Every caller passes the same scope check and hooks. On a contract with many providers, an operation answers one
  entry per provider.
- **From pb_hooks:** an app's own JS can provide and require contracts too (`onContracts`), so your extension may
  find its contract provided by JS: [From JavaScript](extensions-overview.md#from-javascript).
- **CLI:** every contract operation is a `pocketone remote ...` command with no code (`remote
  litestream restore --at -2h`), flags from its input. Provide [cli.commands/v1](../ext/contracts/cli/commands/v1/README.md) to replace
  one with your own, or to add one (`remote rehash`).
- **No imports between extensions.** An extension imports `extkit` and contract packages, never another extension's
  module (tests and examples may). What it needs from another goes in the contract package: api-tokens/v1 has
  `RegisterScope`, `FromRequest` and `WithScopes`; remote/v1 has its CLI client (`remoteclient`), which deploy's
  commands use.

## Compiled in, not loaded at run time

Extensions are Go packages linked into the binary, the way Caddy modules work. Go's `plugin` package (`.so` files)
isn't used:
- it needs identical toolchain and dependency versions;
- it can't unload;
- it rules out static `CGO_ENABLED=0` builds.

A build is a small `main.go`: the standard set with your extensions added, as a standalone app or a multisite host.

## Your module

PocketOne keeps PocketBase's module path, so upstream merges stay clean. Point it at PocketOne in your `go.mod`:

```
require ganigeorgiev.com/pocketbase/pocketbase v0.41.1

replace ganigeorgiev.com/pocketbase/pocketbase => pocketone.dev <commit or version>
```

Go only honors `replace` in the main module, so the final binary's `go.mod` needs this line, not only your
extension's.

## Admin settings

Settings an app's superusers change in the dashboard go through the [settings/v1](../ext/contracts/settings/v1/README.md)
contract. You register a section with its fields, and the dashboard makes the page: listed by its title under
**Extensions** in the Settings sidebar, with the form, **Save** and **Test**. The CLI, MCP and the HTTP API read and
change the same settings. You write no route and no JavaScript.

![An extension's settings page: a switch, a webhook URL and a token, with Test and Save](/docs/screenshots/dashboard-extension-settings.webp)

This is the whole extension behind that page, `signupalert.go`. It posts to a webhook when someone signs up:

```go
// Package signupalert is an example extension with admin settings: it posts to a webhook when someone signs up.
package signupalert

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	settingsv1 "pocketone.dev/ext/contracts/settings/v1"
	"pocketone.dev/ext/extkit"
)

// Name is the extension's name.
const Name = "signup-alert"

// settingsName is where the settings live in the app's key-value store.
const settingsName = "signup-alert/settings"

// Settings are what the app's superusers change, or what pocketone.yaml or a multisite host sets for them.
type Settings struct {
	On    bool   `json:"on" yaml:"on" doc:"Post to the webhook when someone signs up."`
	URL   string `json:"url" yaml:"url" doc:"The webhook. When it's set here, the dashboard shows the settings read-only."`
	Token string `json:"token" yaml:"token" doc:"Sent as a bearer token."`
}

// Section is `signup-alert:` in pocketone.yaml.
var Section = extkit.NewSection(Name, Settings{}, "Posts to a webhook when someone signs up.")

//go:embed ui
var uiFiles embed.FS

// Extension posts to a webhook when someone signs up.
type Extension struct{}

// New returns the extension.
func New() *Extension { return &Extension{} }

// Name implements extkit.Extension.
func (*Extension) Name() string { return Name }

// Contracts implements extkit.Declarer.
func (*Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{Requires: extkit.IDs("kv/v1"), WorksWith: extkit.IDs("settings/v1")}
}

// Register implements extkit.Extension.
func (*Extension) Register(app core.App, cfg extkit.Config) error {
	fixed, _ := Section.Get()                  // pocketone.yaml
	if err := cfg.Decode(&fixed); err != nil { // an instance's own settings on a multisite host
		return err
	}
	s := section{app: app, fixed: fixed}
	if fixed.URL != "" {
		settingsv1.Add(app, s) // no Save, so it's read-only
	} else {
		settingsv1.Add(app, editable{s})
	}

	app.OnRecordAfterCreateSuccess("users").BindFunc(func(e *core.RecordEvent) error {
		id := e.Record.Id
		extkit.Go(app, Name, func(ctx context.Context) {
			cur, err := s.load()
			if err == nil && cur.On {
				err = post(ctx, cur, id)
			}
			if err != nil && ctx.Err() == nil {
				app.Logger().Warn("signup-alert: not sent", "error", err)
			}
		})
		return e.Next()
	})
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		ui, _ := fs.Sub(uiFiles, "ui")
		se.UIExtensions = append(se.UIExtensions, core.UIExtension{Name: Name, FS: ui})
		return se.Next()
	})
	return nil
}

// section is the settings page. On its own it's read-only.
type section struct {
	app   core.App
	fixed Settings
}

func (section) Info() settingsv1.Info {
	return settingsv1.Info{
		Extension:   Name,
		Title:       "Signup alert",
		Description: "Post to a webhook when someone signs up.",
		Fields: []settingsv1.Field{
			{Key: "on", Label: "Send an alert for each signup", Type: settingsv1.FieldBool},
			{Key: "url", Label: "Webhook URL", Type: settingsv1.FieldURL, Placeholder: "https://hooks.example.com/signups"},
			{Key: "token", Label: "Token", Type: settingsv1.FieldSecret,
				Help: "Sent as a bearer token. Changing the URL clears it."},
		},
	}
}

// load returns the settings in use.
func (s section) load() (Settings, error) {
	if s.fixed.URL != "" {
		return s.fixed, nil
	}
	cur := s.fixed // the defaults, until someone saves
	_, err := kvv1.GetObject(s.app, settingsName, &cur)
	return cur, err
}

func (s section) Get(context.Context) (json.RawMessage, error) {
	cur, err := s.load()
	if err != nil {
		return nil, err
	}
	return view(cur)
}

// view is the settings as the API returns them: whether there is a token, never the token.
func view(s Settings) (json.RawMessage, error) {
	return json.Marshal(map[string]any{"on": s.On, "url": s.URL, "token": "", "tokenSet": s.Token != ""})
}

// editable is the section with Save and Test.
type editable struct{ section }

func (s editable) Save(_ context.Context, values json.RawMessage) (json.RawMessage, error) {
	saved, err := s.load()
	if err != nil {
		return nil, err
	}
	next, err := parse(values, saved)
	if err != nil {
		return nil, &extkit.Error{Code: "bad_request", Message: err.Error(), Status: http.StatusBadRequest}
	}
	if err := kvv1.SetObject(s.app, settingsName, next); err != nil {
		return nil, err
	}
	return view(next)
}

func (s editable) Test(ctx context.Context, values json.RawMessage) error {
	saved, err := s.load()
	if err != nil {
		return err
	}
	next, err := parse(values, saved)
	if err != nil {
		return err
	}
	if next.URL == "" {
		return errors.New("enter a webhook URL first")
	}
	return post(ctx, next, "test")
}

// parse checks submitted settings. An empty token keeps the saved one and null removes it, unless the URL changed: the
// saved token was meant for the old address.
func parse(values json.RawMessage, saved Settings) (Settings, error) {
	var next Settings
	if err := json.Unmarshal(values, &next); err != nil {
		return next, errors.New(`expected {"on": true, "url": "https://...", "token": ""}`)
	}
	next.URL = strings.TrimSpace(next.URL)
	if u, err := url.Parse(next.URL); next.URL != "" && (err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "") {
		return next, errors.New("the webhook URL must be an http(s) address, such as https://hooks.example.com/signups")
	}
	if next.On && next.URL == "" {
		return next, errors.New("enter a webhook URL to send alerts to")
	}
	if next.URL == saved.URL {
		next.Token = settingsv1.Secret(values, "token", next.Token, saved.Token)
	}
	return next, nil
}

// post sends one alert.
func post(ctx context.Context, s Settings, user string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	body, err := json.Marshal(map[string]string{"event": "signup", "user": user})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.Token != "" {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("the webhook answered %s", res.Status)
	}
	return nil
}
```

To run it, from a checkout of the repository:

```bash
cd ext/settings
go run ./example serve --dir=/tmp/signup-alert
```

Sign in at `http://127.0.0.1:8090/_/` as `admin@example.com` / `password` and open **Settings → Extensions → Signup
alert**. The program around it is [`ext/settings/example`](../ext/settings/example/main.go).

What each part does:

- **`Info`** describes the page. Each field's `Key` is a key of the JSON that `Get` returns and `Save` receives. The
  field types, and what each does, are in [the contract's README](../ext/contracts/settings/v1/README.md#provide) and
  [settings.go](../ext/contracts/settings/v1/settings.go). A field that only matters while a switch is on names that
  switch in `ShowIf` (Litestream's S3 fields do). `Info` is called when you register, before the database is
  open, and again each time the settings are listed, so fields may depend on the app's data once
  `app.IsBootstrapped()`.
- **Storage** is yours. The app's key-value store ([kv/v1](../ext/contracts/kv/v1/README.md)) needs no collection or
  migration: declare it in `Requires`, and read and write with `kvv1.GetObject` and `kvv1.SetObject`. Start the name
  with your extension's. Only code in the app reaches the store, but all of it does, so page code can read your
  secrets.
- **Secrets** never leave the server. `Get` returns the field empty with `<key>Set: true` beside it, and an empty value
  in `Save` or `Test` means the saved one, and `null` (the form's **Remove**) means none: `settingsv1.Secret` works out
  which. A field's `OnRemove` tells the admin what stops working without it. Keep the saved secret only while the address it's sent to is the same, as
  `parse` does; otherwise someone could change the URL, press **Test** and receive it.
- **Errors:** the form checks little, and the API and CLI skip it, so check every value in `Save`. Return an
  `*extkit.Error` with status 400 and a message that says what to fix; the dashboard shows the message. From `Test`,
  return a plain error: its text is shown as it is, while an `*extkit.Error` shows its code in front.
- **Applying a change:** the example reads its settings each time it uses them. If yours feed something that keeps
  running (a schedule, a connection), restart it at the end of `Save`, as [vacuum](../ext/vacuum/vacuum.go) does.

### Settings from `pocketone.yaml` or the host

`Section` and `cfg` hold what the operator set: `pocketone.yaml`, then the instance's own `extensions.<name>` on a
multisite host. Decide which of the two they are:

- **Fixed:** the operator's value wins, and the page is read-only. A section without a `Save` method is read-only, so
  the example registers `section` when the operator set the URL and `editable` when they didn't.
- **Defaults:** the operator's value applies until a superuser saves another. Start from it and read the saved settings
  over it, as `load` does.

To fix one value and leave the others editable, give that field the type `FieldReadOnly` and ignore it in `Save`.

### An extension for another one's feature

An extension that plugs into another's feature, such as a payment processor for Billing, still has a page of its own.
The two meet in a contract: a processor gives its page's address in `payments/v1`'s `SetupURL`, and Billing links to it.
A feature with screens of its own draws its form there with `window.pocketone.settings.mount("<extension>")`.

### A line on a PocketBase page

Keep forms and setup steps on your own page. When your extension changes what **Settings → Application** or **Settings → Mail settings** does, or
needs setting up because of what's set there, it can show one line under that page's form, with a link to your page
if the section has one. Give the section a `Notices` method:

```go
// Notices implements settingsv1.Noticer.
func (s section) Notices(ctx context.Context) ([]settingsv1.Notice, error) {
	if s.app.Settings().SMTP.Enabled {
		return nil, nil // nothing to say
	}
	return []settingsv1.Notice{{Page: settingsv1.PageMail, Text: "While SMTP is off, this app's mail is sent by the host."}}, nil
}
```

`settingsv1.PageOf("billing")` puts the line on another extension's settings instead, for something they depend on. `Copy` adds a
value with a copy button: Billing gives each processor its webhook URL that way.

The text is plain, a sentence or two. The dashboard adds the puzzle icon, your section's title and the link, and asks
again after the page is saved. [Amazon SES](../ext/ses/settings.go) and [Mail Relay](../ext/mailrelay/settings.go) do this.

When only the host can change what your extension does, as with Mail Relay, leave out `Fields`: the section gets no page
in the instance's dashboard, and the line has no link.

### More than fields

To add to the form, such as a status line, listen for `mount:settingsSection:<extension>` in a dashboard script and
append to its element. This is the example's `ui/main.js`, which `Register` adds to `se.UIExtensions`:

```js
// Shows what the webhook receives, under the Signup alert form.
document.addEventListener("mount:settingsSection:signup-alert", (e) => {
    e.detail.append(
        t.p({ className: "txt-hint m-t-sm" }, "Each alert is a POST with this body:"),
        t.pre({}, t.code({}, '{"event": "signup", "user": "<the new user\'s id>"}')),
    );
});
```

The element fires `saved` after each save, so a status line can refresh itself
([vacuum's](../ext/vacuum/ui/main.js) shows its last and next run).

### A page you draw yourself

When a form can't hold it (LLM's list of providers, each with its own key; the list of API tokens), draw the page in a
dashboard script and register it under your extension's name:

```js
((window.pocketone ||= {}).settingsPages ||= {})["hello"] = {
    title: "Hello",
    draw: () => t.p({}, "Everything between the breadcrumbs and the footer."),
};
```

It's listed by its title under **Settings → Extensions**, at `#/settings/extensions/hello`. `draw` runs each time the page
opens and returns one element; the sidebar, breadcrumbs and footer are drawn for you. Declare
`WorksWith: extkit.IDs("settings/v1")`: without a provider of it, the page isn't shown.

Settings on a page like this still go through `settings/v1`: register the section without `Fields` and call its API from
your page, as [llm](../ext/llm/ui/main.js) does. A page with no settings, such as
[API tokens](../ext/api-tokens/ui/main.js), needs no section.

A feature with [screens of its own](#adding-a-page) keeps its settings with them, so everything about it is in one place.
Register an `href` in place of `draw`, and **Settings → Extensions** links to them:

```js
((window.pocketone ||= {}).settingsPages ||= {})["hello"] = { title: "Hello", href: "#/hello/settings" };
```

## Admin screens: `UIExtensions`

### Where it goes

Take the first that fits:

1. **A setting, or something an admin does rarely:** your extension's page under **Settings → Extensions**
   ([Admin settings](#admin-settings)). Most need no JavaScript. An extension that plugs into another's feature, such as
   a payment processor for Billing, has its page here too
   ([how the two meet](#an-extension-for-another-ones-feature)). That includes a tool for the app's own pages, however
   much there is to set up: LLM and Search each have one page with tabs.
2. **A place people work and come back to** (campaigns, invoices): a page of its own with a link in the header, as
   below. Its settings are one of its screens, and Settings → Extensions
   [links to them](#a-page-you-draw-yourself).
3. Otherwise, leave it out of the dashboard.

As well as any of these, an extension that changes what **Settings → Application** or **Settings → Mail settings** does, or needs
setting up because of what's set there, can show [one line on it](#a-line-on-a-pocketbase-page).

Don't add anything else to a PocketBase page: no forms, setup steps or lists, and no changes to its controls or styles.
Admins then know which screens are PocketBase's and where to find an extension's. `go run ./.github/extensions check`
fails when a script in `ext/` names a PocketBase screen's `mount:` or `unmount:` event, or selects one by its `data-pb`
attribute.

### Adding a page

The dashboard loads extensions before it starts its router:
- Each extension is a named file system served at `/_/extensions/<name>/`.
- Every extension's `main.js` is bundled into `/_/extensions.js`.

Add yours in the same `OnServe` hook:

```go
//go:embed ui
var uiFiles embed.FS

ui, _ := fs.Sub(uiFiles, "ui")
se.UIExtensions = append(se.UIExtensions, core.UIExtension{Name: "hello", FS: ui})
```

`ui/main.js` runs in the dashboard with its UI kit (`t.*`) and globals (`app.routes`, `app.store`, `app.pb`):

```js
// a new page, with a link in the header
app.routes.superuserOnly("#/hello", async () => {
    const res = await app.pb.send("/api/hello");
    return t.div({ className: "page" },
        t.div({ className: "page-content" }, t.h1({}, "Hello"), t.p({}, `Instance ${res.instance}`)),
    );
});
app.store.headerLinks.push({ href: "#/hello", icon: "ri-emotion-happy-line", label: "Hello" });
```

- **No build step:** plain JS works. Bundle with Vite if you prefer.
- **Experimental upstream:** this UI extension API is undocumented and can change between PocketBase releases
  (`ui/README.md`). Keep `main.js` small, and test it after each upstream update.

## Host extensions

A multisite host is one process serving many instances. A host extension works on that process, for every instance.
Like app extensions, host extensions work together through contracts, on the host's own scope:

| Concern | Contract | Providers |
|---|---|---|
| What runs the instances (one or several, in preference order) | [runtime/v1](../ext/contracts/runtime/v1/README.md) | [pocker](../ext/pocker), [docker](../ext/docker) |
| Which instances exist (the instance record) | [instance.source/v1](../ext/contracts/instance/source/v1/README.md) | `instances.yaml` (default), [mothership](../ext/mothership) |
| Admit requests (firewall, rate limits) | [gate/v1](../ext/contracts/gate/v1/README.md) | [firewall](../ext/firewall) |
| TLS for the host's listener | [tls/v1](../ext/contracts/tls/v1/README.md) | [autotls](../ext/autotls) |
| Middleware around everything | [http.wrap/v1](../ext/contracts/http/wrap/v1/README.md) | [servertiming](../ext/servertiming) |

A host extension is a `multisite.Extension`: `Name()` and `RegisterHost(h)`, which provides its contracts on
`h.Scope` and provides nothing when it isn't configured (no section). Pass it in `multisite.Options.Extensions` (in
preference order), or `multisite.Link` it from an `init` so linking its package is enough. The host seals its scope
once, with `providers:` choices for host contracts, and logs who provides what:

```go
h, err := multisite.FromConfig(multisite.Options{Choices: providers, Extensions: []multisite.Extension{
	servertiming.New(),         // http.wrap/v1, outermost
	autotls.New(),              // tls/v1 from the `autotls` section
	&pocker.Provider{},         // runtime/v1
	&docker.Provider{},         // runtime/v1 too, when there's a `docker` section
}})
```

```
multisite: runtime/v1 ← pocker, docker
multisite: tls/v1 ← autotls
```

Background work goes on `h.Background`, and an extension with `Close(ctx) error` is closed once every app has
stopped.

Some contracts are provided by the host for its instances (host-provided contracts), because the instance can't
answer them itself: docker runs stock PocketBase images, so the host answers remote/v1 for them. The host serves them
in `h.InstanceRoutes`, which run after the peer check, the blocked answer and the gates (firewall, rate limits) and
before the runtime, with the resolved instance in `multisite.InstanceOf(r)`:

```go
remotev1.Contract.ProvideForInstances(h.Scope, myRemote)
h.InstanceRoutes = append(h.InstanceRoutes, func(next http.Handler) http.Handler {
	return remotev1.W.HostHandler(h.Scope, multisite.InstanceID, myAuth, next)
})
```

Other servers in the fleet are [edge](../ext/edge) (`edge.EdgeSource`, the host's `Forward`), and
runtime-only hooks are pocker's `Starter`, `SetupApp`, `OnStart`, `OnEvent` and `Manager`
([POCKER.md](../ext/pocker/POCKER.md#extensions)).

App extensions that only need settings shared by every instance (mailrelay, s3-fallback, litestream) read their own
`pocketone.yaml` section on first use and stay app extensions: they work on any host and on a single app.

## Rules on a multisite host

On a multisite host, instances can belong to people who don't trust each other, and your Go code runs with the host's
full power, outside the JS sandbox:
- **Act only for the app you were called for.** Keep per-app state in `app.Store()`, and use `extkit.AppID(app)` for
  anything shared that must differ per instance (a bucket prefix, a rate-limit key); never build a path from request
  input.
- **Instance data needs instance auth.** Protect routes that read or change it with PocketBase's auth middlewares
  (`apis.RequireSuperuserAuth()`, record auth).
- **Exposing something to JS is a sandbox decision.** Expose a function to an instance's JS only if it's safe for a
  hostile tenant to call. See [How is this safe?](../ext/sandbox/README.md#how-is-this-safe).
- **Outbound calls follow the egress policy.** Go's default HTTP client already refuses private addresses. If your
  extension must reach a private service, give it its own `http.Client` and transport, and never let instance input pick
  the address.
- **Start every goroutine guarded.** Every instance shares the host's process, and Go stops the process on a panic
  that nothing recovers on its own goroutine; nothing above the goroutine can catch it. Per-app background work starts
  with `extkit.Go(app, name, fn)`: it recovers and logs the panic with the instance id, ends `fn`'s context when the
  app stops or restarts, and waits (up to `extkit.StopWait`) for `fn` to return before the app's databases close, so
  check `ctx.Err()` before each database call. Other goroutines use `routine.FireAndForget(fn)`, or make
  `defer extkit.Recover(app, name)` their first statement. extkit's `TestNoBareGoroutines` fails on any other `go`
  statement in `ext/`.

## Contributing an extension

Extensions are welcome, from us and from you. Open a pull request that adds `ext/<your-extension>/`.

### Change PocketBase's core as little as possible

PocketOne stays close to upstream so every PocketBase release merges cleanly. If your extension needs something the
core doesn't offer yet:
- **Add the smallest hook that makes it possible:** an extension point or an override, not your extension's logic. A
  nil-checked function field, a list callers can append to, or an event, with upstream behavior unchanged when nothing
  is registered.
- **Make it generic.** Name it for what it allows ("storage backend for an app"), not for your extension. Assume someone
  else's extension will use it too, and that we'll offer it to upstream PocketBase.
- **Mark every changed line** in PocketBase's own files with `// PocketOne:` and a few words on why, so the next upstream
  merge knows what to keep.
- **Keep it separate:** the core change goes in its own commit, with a test, ahead of the extension.
- **Prefer what exists:** jsvm `OnInit`, `OnServe`, the record and request hooks, `BaseAppConfig.DBConnect`,
  `UIExtensions`. Many extensions need no core change at all.

### What an extension folder contains

```
ext/<name>/
  go.mod            module pocketone.dev/ext/<name>
  README.md         the extension's docs, and its page on pocketone.dev (below)
  CHANGELOG.md      its changes, newest first (see Changelogs)
  TODO.md           optional: work that waits for something else to exist first (see Blocked work)
  <name>.go         the extension
  <name>_test.go
  conformance_test.go  the shared extension test (below)
  modes_test.go     the feature on the real binary, in every mode it runs in (below)
  example/main.go   a minimal program that builds cleanly and shows the feature
  ui/               optional: admin screens (embedded main.js)
  docs/             optional: end-user docs (tutorials, guides), as pages (below)
  blog/             optional: posts for the pocketone.dev blog
```

- **`example/main.go` is required.** Keep it as small as possible: just enough to build a binary that shows the
  feature working, with no extra harness. `go build ./example` and `go vet ./...` must pass with no warnings.
  [`ext/standard/example`](../ext/standard/example) and [`ext/sandbox/example`](../ext/sandbox/example) are the size to aim for.
- **Examples come with two logins:** superuser `admin@example.com` and user `user@example.com` (verified, in
  `users`), both with password `password`. Every `example/main.go` calls
  `devusers.Register(app)` right after the app is created (on a multisite host, `devusers.Ensure(app)` in the
  host's per-instance setup), from [`ext/devusers`](../ext/devusers/devusers.go). A fresh data dir is then ready to log
  in to, with no installer page and no CLI step. Never register it in a production build.
- **`conformance_test.go` is required.** It runs the shared extension test from
  [`ext/extkit/conformance`](../ext/extkit/conformance/conformance.go) once:

  ```go
  func TestConformance(t *testing.T) {
  	conformance.Run(t, func() extkit.Extension { return myextension.New(myextension.Config{}) })
  }
  ```

  It checks that the extension registers, migrates, serves and shuts down on a fresh app with no goroutines left
  behind; that its only routes are contracts' (`/api/_c/<id>/`); that PocketBase's own collections are unchanged and every collection it adds is named `_<name>_<table>`; that its cron jobs are named `__p1_ext_<name>_<job>__`; and
  that one extension value serves several apps at once (as on a multisite host) without registering on one app
  touching another's hooks. An extension that requires another (`Contracts().Requires`) lists it in
  `conformance.Options{Deps: ...}`. An extension that adds MCP tools ([`ext/mcp`](../ext/mcp/README.md#tools-from-an-extension)) also passes
  `conformance.Options{Setup: ...}` that registers MCP on the test apps; the test then checks each tool is named
  `<name>_<verb>_<noun>`, is described, and has an object input schema (`pb_` is reserved). Run it with `go test -race`. It's the minimum every extension passes; your own tests cover the
  feature.
- **`modes_test.go` tests the feature in every mode it runs in**, on the real `pocketone` binary, with
  [`ext/extkit/modetest`](../ext/extkit/modetest/modetest.go). Declare the instances the test needs, each configured
  in full (files, extension settings, secrets), and the harness lays them out once per mode: `Single` (each its own
  `pocketone serve`), `Host` (one multisite host serving them all) and `Fleet` (several hosts that forward to each
  other). An app extension runs `modetest.AllApp` (Single and Host); a host extension picks Host and/or Fleet.

  ```go
  func TestModes(t *testing.T) {
  	top := modetest.Topology{Instances: []modetest.Inst{{ID: "app", Extensions: map[string]any{"myextension": map[string]any{"limit": 5}}}}}
  	modetest.Run(t, top, modetest.AllApp, func(t *testing.T, w *modetest.World) {
  		s := w.Instance("app")
  		s.MustJSON(http.MethodGet, "/api/_c/myextension/v1", s.Token(), nil, 200, nil)
  	})
  }
  ```

  The same test body runs in every mode: each instance has the URL `http://<id>.localhost:<port>` in all of them, and
  `World.Update`, `World.Add`, `World.Restart` and `Site.WaitRestarted` do what each mode does (a host reloads its
  instances file; a single app restarts its process). Where a mode really behaves differently, check `w.Mode` and say
  why in a comment. `-short` skips mode tests.
- **The README starts with front matter**: who owns the extension and its version (see [Ownership](#ownership)), and
  its entry in the [catalogue on pocketone.dev](https://pocketone.dev/docs/extensions): its `title`, its `group` (one
  of the ids in [`site/extensions.json`](../site/extensions.json): `binary`, `many`, `services`, `saas`, `authors`) and
  a one-line `summary`. Nothing outside your folder lists your extension: the site finds it there.

  ```markdown
  ---
  owners: ["@your-github-handle"]
  version: 0.1.0
  title: "My Extension"
  group: services
  summary: "One line: what it does for someone running an app."
  ---
  ```

- **The README has five required sections**, in this order. It is also your extension's page on pocketone.dev.
  - `## Install`: how to get it (built into `pocketone`, or the lines to add to a Go build).
  - `## Configure`: the `pocketone.yaml` section, flags and settings screens. The site adds a table of your section's
    keys, generated from your `extkit.NewSection` defaults; describe each key with a `doc:"…"` struct tag.
  - `## Use`: day to day: the admin screens and what to click, the commands.
  - `## Integrations`: the extensions yours works with and how (multisite hosting goes here, not in the sections
    above), and how other extensions can build on yours (hooks, filesystem kinds, per-instance settings, Go
    and REST APIs). Hosting is a [Multisite](../ext/multisite/README.md) row: what an instance gets and its
    `extensions.<name>` settings. Pocker and Docker are two `runtime/v1` providers, not the host: name one only for
    what differs by runtime (isolates, which share the host's process; sleeping instances; and today per-instance settings and the
    host's extras, which only Pocker applies), never as the stand-in for "a multisite host".
  - `## Example`: the code that uses it. A sentence on what your `example/main.go` runs, then the whole file in a
    ```` ```go ```` block, exactly as it is. It is a generated copy: edit `example/main.go`, never the README's copy.
    `go run ./.github/extensions examples` copies it in; `.github/regenerate.sh` runs it, so on `main` the pre-commit
    hook refuses a commit that leaves the two apart and the regenerate job copies it in after a push. Without an example (an extension built into `pocketone`), say where to see it used.

  Write the first three for someone running one PocketOne app, not for a Go developer. Anything else (how it works,
  limits) goes in sections after these, and extra guides can sit next to the README as other `.md` files.
- **Your README is your extension's reference; end-user docs go in `docs/`.** The README is your extension's
  technical reference, its page in the Extensions reference (`/docs/extensions/<name>`). Walkthroughs, tutorials,
  guides and recipes, written for someone learning to use it, go in an optional `docs/` folder of [Pages](/docs/pages)
  pages beside it. pocketone.dev stands alone: sync copies your `docs/` folder into the site's own docs, at the place
  its `index.md` names, so your pages are /docs pages like the rest. Never write a page about your extension in
  `site/`. [`ext/pages/docs`](../ext/pages/docs) (Pages' docs), [`ext/jsvm/docs`](../ext/jsvm/docs) (QuickJS) and
  [`ext/bulkmail/docs`](../ext/bulkmail/docs) (a single walkthrough) are the examples. It's the same `docs/` folder
  every page on pocketone.dev that comes from the repo uses, the starter kits and example apps included
  ([site/README.md](../site/README.md)).
  - `docs/index.md` is required: the docs' landing page. Its front matter says where the folder goes and where the main
    docs nav links it:

    ```yaml
    ---
    title: Bulk mail
    description: Send a newsletter or announcement to your app's own users ...
    path: /docs/bulk-mail
    section: Email
    nav: Bulk mail
    ---
    ```

    - `path:` is where the whole folder goes: `index.md` is `/docs/bulk-mail`, and `docs/guides/x.md` is
      `/docs/bulk-mail/guides/x`. Name it for what the reader does (`/docs/restore`, not `/docs/litestream`), in lowercase
      words and dashes. It can't take a page the site already has, another extension's pages, or the parts of `/docs`
      the site keeps for itself (`/docs/extensions`, `/docs/contracts`, `/docs/reference`, `/docs/rest`,
      `/docs/features`, `/docs/guides`). It may sit inside another extension's path when it belongs there
      (`/docs/billing/stripe`). Changing it moves every page; old URLs aren't redirected.
    - `section:` is the nav heading that links it. At the top, one of the `# Section` headings of the main docs nav:
      the subject your extension is about (`Database`, `Users and sign-in`, `Server code`, `Websites`, `Email`,
      `Billing`, `AI`, `Deploy and run`). Inside another extension's path, a heading of that extension's nav (Stripe's
      `section: Processors` is in Billing's nav, which needs a `# Processors` heading). A heading that isn't there fails
      the build.
    - `nav:` is the link's text, when it isn't the `title`.
  - Every page shows one sidebar, and that sidebar lists it. So when your docs have a nav of their own, the main nav
    links only your landing page: a link to a page partway down your nav fails the build. In docs without a nav, any
    other page can be listed in the main nav too, the same way (`section:`, `nav:`). A guide that gets something done
    across features, not just with your extension, belongs in the site's own How-to guides (`/docs/guides`), not in
    your docs.

  - `docs/_private/toc.md` is optional: your own nav, with `# Section` headings and `- [Title](page.md)` links. It
    becomes a group in the docs sidebar, folded under your landing page's link and opened with the arrow beside it
    (or by opening one of your pages); the headings are small labels and the links small ones under them.
    Without one (a single walkthrough), your pages show the main nav; a nav that links no pages fails the build. Docs
    inside your path are linked in it, under their `section:`, so you need one if any are. The README and the guides beside it aren't in it: they're in the
    Extensions reference.
  - Your README links its walkthrough relatively too: `> Walkthrough for app owners: [Bulk mail](docs/index.md). This
    page is the technical reference.`
  - Pages are templates: EJS runs in `.md` files as in any PocketOne app, so a code sample writes `<%%` for a
    literal `<%`. Partials go in `docs/_private/`; the site's own (`browser`, for one) are found too.
  - Link the way GitHub does, relative to the file (`ctx/req.md`, `../routing.md`, `../README.md`, another extension's
    `../../litestream/docs/index.md`, `shot.png` beside the page); the site turns them into site URLs, so they follow a
    changed `path:`, and a link to a file that doesn't exist fails the build. Link the site's own pages by URL
    (`/docs/hooks`).
  - Content only: no `+` files (layouts, `+config.js`, middleware, API routes).
  - `blog/*.md` files are posts on the pocketone.dev blog at `/blog/<file name>`, with the same front matter as the
    blog's own (title, description, date, author, tags) and links relative to the file.
- **Examples are TypeScript page code and Go.** Show server code as [Pages](/docs/pages) page code in
  TypeScript (endpoints and page code in `.ts` files, modules in `_private/`, and an `.ets` template when the example needs a page), and the
  same thing in Go when an app's Go code can do it. Not `pb_hooks`, and not JavaScript: pages give routes a file
  structure people can read, and TypeScript carries the types.
  - **In `docs/`**, put the versions of one example in consecutive fenced blocks (```` ```ts ````, ```` ```go ````, and
    ```` ```ets ```` when it needs a template), nothing between. pocketone.dev shows them as tabs (TS | Go | ETS), one at
    a time. TS and ETS are the same choice, TypeScript, against Go: a group has one or the other, never both (a
    page's `.ts` next to the `.ets` template it feeds shows both blocks), and picking any tab switches every group on every
    page to that side and remembers it. On GitHub they're just consecutive blocks.
  - **In the README**, keep samples inline: when you show the Go version too, put a line of text before it ("In Go:")
    so the two don't become tabs and the README reads as plain Markdown.
- **Extensions here are MIT.** The README ends with `## License` and the single line `MIT`. An extension under another
  license lives in its author's own repository, not here.
  [`ext/litestream/README.md`](../ext/litestream/README.md) is the example to follow.
- **Your pull request touches only your folder** (and, for a new contract, its folder in `ext/contracts`). Don't commit
  generated files: the site pages, nav, search index, `llms.txt` and contract indexes are rebuilt on `main` after your
  change merges ([`.github/regenerate.sh`](../.github/regenerate.sh)). To preview your page, run
  `cd site/sync && go run .` and don't commit what it writes outside your folder.
- **CI enforces all of this.** [`.github/workflows/extensions.yml`](../.github/workflows/extensions.yml) fails when an extension
  README is missing its owners, version, title, group or summary, one of the five sections or its MIT `## License`, or its Example doesn't match `example/main.go`, when it has no
  `CHANGELOG.md`, or when a module that implements `extkit.Extension` has no conformance
  test, then builds, vets and runs `go test -race` on every module the
  change affects: the modules it touches, every module that reaches one of them through a `replace`, or all of them
  for a core change. [`.github/workflows/site.yml`](../.github/workflows/site.yml) checks that the site builds from
  your README. Run everything CI runs on your pull request, locally, from the repository root:

  ```bash
  go run ./.github/extensions test            # what you changed since origin/main, committed or not
  go run ./.github/extensions test ext/<name> # or name the modules
  ```

  When it ends with `ok`, CI passes too.

  Tests that need an external tool (MinIO, Docker) skip themselves when it isn't installed, so they don't block CI.
- **Dependencies stay in your module.** Heavy libraries go in your extension's `go.mod`, never in core's.
- **Standalone first.** Where it makes sense, an extension works on one standalone app, and adds more on a multisite
  host.
- **MIT**, like PocketBase and the rest of this repo.

### Changelogs

Each extension keeps its changelog in its own folder, `ext/<name>/CHANGELOG.md`, so a change to it touches nothing
else. The root [CHANGELOG.md](../CHANGELOG.md) is for the rest: core, the `pocketone` binary, the site.

- **A user-visible change adds its line under `## Unreleased`** in the same commit, grouped under `### Upgrading`
  (steps for anything breaking), `### Added`, `### Changed` or `### Fixed`. One line per change, written for someone
  running an app, with the command, flag or config key.
- **Don't raise `version:` yourself.** Each PocketOne release raises the version of every extension with lines under
  its `## Unreleased`: minor when it has `### Upgrading` lines, otherwise patch. It renames that section to the new
  version and lists the extension in the release's notes, linked to its changes
  (`go run ./.github/extensions release vX.Y.Z`).

```markdown
# My Extension changelog

## Unreleased

### Added

- `myext.retries` in `pocketone.yaml`: how many times to retry a failed delivery (default 3).
```

### Blocked work

An extension may keep a `TODO.md` in its folder: the work on it that waits for something else to exist first (a
contract, another extension's change, a host feature). Each item says what it waits on, under a `**Waits on:**` line,
and what to do once that lands; delete the item when it's done. Work that isn't blocked doesn't go here: do it, or
leave it out. So a look across `ext/*/TODO.md` shows what each missing piece would unblock. The file isn't published:
pocketone.dev skips it.

### Ownership

Every extension and every contract has owners, listed in its README's front matter (GitHub handles); an extension
also has a version there. Whoever submits an extension or first creates a contract owns it, so an author who adds a
contract with their extension owns both.

Who approves an outside pull request:

| What it changes | Who approves |
|---|---|
| PocketBase's own code, the standard extensions, the site, docs, examples, CI | a maintainer |
| A community extension | one of its owners, or a maintainer |
| A contract | one of its owners, or a maintainer |
| A new extension or a new contract | a maintainer |

Owners are read from the base branch, never from the pull request, so a pull request can't make its author an owner
and approve itself. Nothing merges unless the checks pass. An extension's version goes up when PocketOne releases
with changes to it ([Changelogs](#changelogs)), and its Go module tag (`ext/<name>/vX.Y.Z`) follows that version. A
planned extension (a README and no code yet) stays at `0.0.0`.

```bash
go run ./.github/extensions approvers origin/main HEAD   # who may approve each area a change touches
```

## Planned extensions

Our own extensions live in this repo under [`ext/`](../ext), each as its own Go module (`pocketone.dev/ext/<name>`). See [ext/README.md](../ext/README.md).
