---
owners: ["@benallfree"]
version: 0.0.2
title: "Superdash"
group: authors
summary: "A dashboard at /_/ that superusers and your app's own users sign in to. Extensions and your app can add pages. An early version."
---

# Superdash

Superdash is a second dashboard at `/_/`, which superusers and your app's own users can both sign in to. This is an
early version. PocketBase's dashboard opens there until a superuser [chooses Superdash](#switch-dashboards). Its pages
are folders of Pages files, and an extension or your app can add its own.

[The Superdash guide](docs/index.md) shows how to use it, with pictures.

## Install

Superdash is built into `pocketone`. Every app has it, and `superdash: {enabled: false}` in `pocketone.yaml` turns it
off. In a Go build without the [standard set](../standard/README.md), add it yourself:

```go
extkit.Setup(app, []extkit.Extension{kv.New(), pages.New(pages.Config{}), superdash.New(superdash.Config{})}, nil, nil)
```

It needs the [Key-Value Store](../kv/README.md), [Pages](../pages/README.md) and a JS engine
([jsvm](../jsvm/README.md)). With Pages off, PocketBase's dashboard is the only one.

The module is `pocketone.dev/ext/superdash`.

## Configure

| Setting | Default | What it does |
|---|---|---|
| `app_pages` | `true` | Whether to use the app's own files in `pb_pages/_superdash/`. Turn it off to open the dashboard when one of them breaks it. |

In `pocketone.yaml`:

```yaml
superdash:
  app_pages: false
```

### Who may sign in

Superusers always can. So can the accounts of any number of auth collections: open each one, go to its **Sign-in** tab,
turn on **Superdash** and save. In PocketBase's dashboard the same switches are in **Settings > Extensions > Superdash**. It works at once, without a restart. Turning it off signs out everyone in the collection
who is signed in here. They see only the pages [opened to them](#add-your-own-pages), and in PocketBase's dashboard
[the collections they may list](#pocketbases-dashboard-for-your-users).

An app that creates the collection in a migration can turn it on there too. The value has the ids of all the collections
that may sign in:

```js
app.save(staff)
$kv.set("_superdash/sign-in", [staff.id])
```

This replaces the whole list. To add a collection later, keep what's there:

```js
$kv.set("_superdash/sign-in", [...($kv.get("_superdash/sign-in") ?? []), partners.id])
```

In Go: `superdash.SetSignIn(app, collection, true)`.

## Use

Open `/_/login` and sign in with your email (or username) and password. There's no account type to choose: Superdash tries
the superusers, then each auth collection that may sign in, and uses the first account the password fits. The page also
offers one-time passwords and OAuth2 providers when a collection has them on. After signing in you go to the page you
asked for.

- If the same email and password work for a superuser and a user, you're signed in as the superuser.
- Sign-in follows the collection's own rules: its auth rule, rate limits, the superuser IP allowlist and your
  `onRecordAuthWithPasswordRequest` hooks. The hooks run once for each collection tried.
- Accounts with MFA sign in in two steps, with any two methods their collection has. After the first step, a one-time
  password is emailed by itself when the collection has them.
- OAuth2 uses the redirect URL `{APP_URL}/api/oauth2-redirect`. Register it with each provider. Signing in this way creates
  an account when the collection's create rule allows it.
- **Forgotten password** emails a link to set a new one. It says the same whether or not the address has an account.
- You stay signed in for as long as the collection's auth token lasts. Changing the password signs the account out.
- When Superdash is the dashboard you chose, links to `/_/#/...` open here: password resets, email confirmations and email changes for every auth collection, the link
  to set up a new app, and bookmarks of PocketBase's dashboard. An address Superdash has no page for
  opens in PocketBase's dashboard.

### Switch dashboards

PocketBase's dashboard opens at `/_/` until you choose Superdash with **Try the new Superdash!**, at the top of
PocketBase's dashboard and under its sign-in form. **Go back to the old superadmin**, in the menu under your account's name at the bottom of the sidebar, chooses
PocketBase's again, and so does **Use the classic superadmin** on Superdash's sign-in page. Your app's own users have the same choice, with **Go to the classic dashboard** in that menu. Everyone's choice is their own, saved with their account, so it's the same in every browser.

- Choosing Superdash in PocketBase's dashboard signs you in there too. Signing in at `/_/login` also chooses it.
- When you chose Superdash and sign in to PocketBase's dashboard in another browser, Superdash opens.
- The extensions' screens are in both. PocketBase's dashboard has their settings in Settings > Extensions.
- Superdash's other addresses, such as `/_/logs/`, open Superdash whatever you chose.
- Your app's own users get the dashboard they sign in to, until they choose the other one.

### PocketBase's dashboard for your users

Accounts you let in can sign in with PocketBase's form too, by password, one-time password, MFA or OAuth2. It tries
the superusers first, then each collection, as Superdash's does. Superusers get PocketBase's dashboard as it is. Everyone
else gets this:

- **The collections they may list**, by the API rules and their [roles](../roles/README.md). A collection is left out when
  its list rule is locked, or when the part of the rule about the account (`@request.auth.*`) refuses them. A rule that
  depends on the record keeps it in the list, which then shows the records they may see.
- **Your app's own screens** instead of the collections, when Superdash's menu has any for them that are [in both dashboards](docs/your-pages.md#in-the-classic-dashboard). The folder's `+superdash.ts` decides that for both.
- **What they may do.** New record, saving and Delete are there when the create, update and delete rules don't rule them out in the same way.
  Otherwise a record opens to read. PocketBase's API checks the whole rule on every request, so what's shown gives nobody more.
- **Not** settings, logs, a collection's options, rules, indexes and hidden fields, or the extensions' screens.

### The sidebar and tabs

The sidebar has an item for each thing you work in, and an item's pages are tabs. What you set up once is in
**Settings**, at the bottom, which lists its pages by group. An item with a group there has a **Settings** link beside its
tabs. Superdash has the pages for PocketBase's features
([superdash/pages](pages)), and each extension brings the pages for its own: an app with
[Stripe](../stripe/README.md) has a Stripe page in Settings, and an app without it doesn't. Superdash finds
them by itself, so there's no list to keep.

Superdash's own, for superusers only:

| Item | Pages |
|---|---|
| Collections | A list of every collection by name. Each has the tabs [Data](#records), [Schema](#schema), [Rules](#rules) and [API](#api), and auth collections also have [Sign-in](#sign-in-options). |
| Database | Overview, Import and export, SQL console |
| Logs, Backups, Scheduled jobs | One page each |
| Settings | App: General. Access: Superusers. Mail: Sender and server. Server: Requests, File storage |

**Home** has a list of what needs doing, such as setting up mail or looking at errors, then the last day's requests, the
collections with the newest records, and a card for each area with something to show. An app adds its own with `home` in
`+superdash.ts`.

**Go to…**, at the top of the sidebar or with Cmd+K (Ctrl+K), finds any page or collection by name.

**In a panel:** a record, a log entry or a form opens in a panel over its list. Open it in a new tab, or with the button at the
panel's top, for a page of its own.

**Light, Dark and Auto**, the three buttons in the account's menu, choose the colors, for this browser. Auto follows the computer. Superusers have links
to the docs and the PocketOne version the app runs at the bottom of every page.

### Records

**Collections** lists the app's collections, with the number of records in each. Views aren't counted.

- **Find a collection** by its name, type or id. It looks in the system collections too.
- **Pin** a collection, with the button at the end of its row, to keep it at the top. Pins are kept in this browser.
- **System collections**, PocketBase's and the extensions' own, are folded below the app's.

A collection opens as a table of its records, 100 to a page, newest first. A view keeps the order of its query. The first
column is what a record goes by: its presentable field, or a usual one such as `title`, `name` or `email`, or else its id.
Click a row to open the record. Click a column's name to sort by it, and choose the columns under **Columns**.

- **Search** finds plain words in any field that isn't hidden. A search with `=`, `~`, `<` or `>` in it is a
  [filter](https://pocketone.dev/docs/api-rules), such as `price > 20 && category.name = 'Maps'`.
  Fields and macros are suggested as you type. The clock button beside the box has your recent searches.
- **Add, edit and duplicate** use a form with an input for every type of field. Saving goes through PocketBase's API, so
  its checks and your `onRecordCreateRequest` and `onRecordUpdateRequest` hooks run. Rich text has an editor, with the
  app's own pictures, and keeps HTML it has no button for. Dates are in UTC. A duplicate leaves out the files. Changes you
  haven't saved are kept in the browser, without passwords or files. Saving goes back to the list; Cmd+S (Ctrl+S) saves
  and keeps the record open. **Duplicate** is in the record's **…** menu.
- **A relation** is chosen from a list that opens under its search box, by clicking or with the arrow keys and Enter.
- **A place** (a geoPoint field) can be picked on a map: drag the pin, click the map, or search for an address. The map and
  the address search come from OpenStreetMap, which is asked only once you open the map.
- **Two people editing one record** keep each other's changes. If you both changed the same field, the second to save is
  asked first.
- **Delete** one record from its **…** menu, or tick several in the table. It asks before deleting. Both can also
  download records as JSON.
- **An account's … menu** also sends the verification and password reset emails, signs the account out everywhere, and
  makes a token to sign in as it. Its page lists the providers it signs in with. It asks before sending an email or
  signing the account out, and before you change `verified` by hand.
- Every field is shown, hidden ones included, except passwords and token keys. The table cuts long values at 120
  characters.

### Schema

A collection's Schema tab has its fields and indexes, or a view's query, which you can try before you save it. Each change
is saved through PocketBase's API, so your request hooks run and a migration is written when automigrate is on.

- **Add field** lists the types. Click a field to change it: the less common options are under **More options**, and the
  **…** menu duplicates or deletes it. Drag a field by its handle to move it, then save the order.
- **Renaming a field** also changes it in the collection's own rules, indexes and sign-in options. Before a field or
  collection is renamed, you see the rules and view queries that will still have the old name.
- **Deleting a field** deletes the indexes on it. PocketBase refuses while one of the collection's rules uses it.
- **The … menu** beside Add field renames, duplicates or deletes the collection, shows it as JSON, or deletes all its
  records. Deleting the collection or all its records asks you to type its name.
- **Hide collection controls** (Settings > General) hides New collection, the Schema, Rules and Sign-in tabs, and Import and
  Export, against accidents on a live app. Records have to be unlocked before you change them.

### Rules

The Rules tab has a line for each [API rule](https://pocketone.dev/docs/api-rules) that says who it lets in: superusers
only, anyone, or whoever a filter is true for. Click a line to change it. One Save saves them all, and on https it shows
each changed rule's old and new value first. An empty filter isn't saved, since PocketBase takes one as anyone.

### Sign-in options

An auth collection's Sign-in tab has a switch for each way to sign in (password, OAuth2, one-time password), for
multi-factor authentication, for the login alert, and for [signing in to Superdash](#who-may-sign-in). The options of each show while it's on.

- **Add provider** adds an OAuth2 provider, and the first one turns OAuth2 on. A saved client secret is never shown. Leave
  it empty to keep it. For Apple, the page can make the secret from your key. Pointing an OIDC provider at another server
  asks first when accounts are linked to it.
- **Emails** has the text of each email the collection sends, and sends you one as a test.
- **Tokens** has how long each kind of token lasts, and can end every token of a kind. It asks first: ending the sign-in
  tokens signs everyone in the collection out.

### API

The API tab shows how to call the collection's API: who can make each call, code for the JavaScript and Dart SDKs and
curl, the parameters from the collection's own fields, and example responses. Link to it with
`/_/api-preview/<collection>`.

### Database

- **Overview** shows the collections and their relations as a diagram, and every collection's API rules in a table.
- **Import and export** has two views. **Export** downloads or copies the collections you choose as JSON. **Import** takes
  such a file or its text, then shows every change and the data it would delete. Deleting data has to be ticked before you
  can import.
- **SQL console** runs a query and shows its result, which you can download as CSV. It asks before a query that may change
  something, and keeps your recent queries.

### Settings

- **Application** has the app's name, URL and accent color.
- **Requests** has rate limits, batch requests, the proxy headers the app trusts and the IP addresses superusers can use.
  It asks before limiting superusers, since you can lock yourself out.
- **Mail** has the sender and SMTP server, and sends any of a collection's emails to an address as a test.
- **File storage** keeps uploads on the app's disk or in S3, and tests the connection. Changing it doesn't move the files
  you have.
- **Superusers** adds and deletes superusers, changes their email or password, and signs them out everywhere. When you
  change your own, you stay signed in in that browser and are signed out everywhere else.

### Backups, jobs and logs

- **Backups** makes, downloads, uploads, deletes and restores backups, and says when the next automatic one is.
  **Schedule and storage**, in its More menu, sets the schedule and S3 storage. A long backup goes on after you leave
  the page. Restoring asks you to type the backup's name, replaces all data and restarts the app. An upload, here
  or on the page that sets up a new app, is sent in parts of 32 MB, so it can be larger than Cloudflare's 100 MB limit for a request. What has arrived waits in
  `pb_data/.pb_temp_to_delete` until the backup is saved. An unfinished upload is removed after 30 minutes without a new
  part, or when the app restarts.
- **Scheduled jobs** lists every job with when it runs, in UTC, and where it's from: your app, an extension or
  PocketBase. Run now starts one outside its schedule.
- **Logs** searches with words or a filter such as `data.status >= 400`, by level, or by time under Filters. Names are
  suggested as you type, and recent searches are kept. Click a bar in the chart to see only its time, or drag across
  several. Earlier and Later move to the time before and after. Requests by superusers are left out until you include
  them. Download one entry or several as JSON. Log settings says how long logs are kept. **Delete all logs** is in the
  More menu.

### Add your own pages

Your pages are a folder of [Pages](../pages/README.md) files. Put it in `pb_pages/_superdash/`, and its name is its
address:

```
pb_pages/_superdash/orders/
  +superdash.ts  its place in the sidebar, and who may open it
  index.ets      /_/orders
  refunds.ets    /_/orders/refunds
  [id].ets       /_/orders/1003
```

```ts
// +superdash.ts
export default {
  menu: [{ heading: 'Shop', icon: 'shopping-bag', tabs: [{ label: 'Orders' }, { label: 'Refunds', path: 'refunds' }] }],
  allow: (ctx) => ctx.auth.collection().name === 'staff',
} satisfies superdash.Options
```

```html
<!-- index.ets -->
<p>Orders for <%= ctx.auth.email() %> to pack.</p>
```

- **`scopes` opens the pages to accounts that hold one of them.** `{ 'orders:pack': 'Pack orders' }` also declares them, like
  [`$scopes.declare`](../scopes/README.md#declare-scopes), with the folder's first `heading` as the group. For ones that another
  folder, a hook or an extension declares, give their names: `['orders:pack']`. Superusers put them in
  [roles](../roles/README.md). Declaring a name twice shows superusers an error that says where both are.
- **They're declared when someone opens either dashboard**, and a change to the file counts at once. Use `$scopes.declare` in a hook
  for scopes that your app needs without Superdash.
- **`allow` says who may open the folder's pages** and see it in the sidebar, instead of `scopes`. With neither, only superusers. With it,
  superusers need to be allowed too: `ctx.auth.isSuperuser() || ...`. The
  folder's static files, such as images, are for everyone signed in.
- **`heading` is the sidebar item.** Folders that name the same one share it: `Collections`, `Database`, `Mail`, `AI`,
  `Site`, `Billing`, `Access` and `System` have a fixed place, and one of your own goes last under Features. `order`
  places your tabs among the item's: lower first, 100 when you leave it out.
- **`menu` can be a function of `ctx`**, for tabs that depend on who is signed in or on the app's settings.
- **`icon` is the sidebar item's icon**, by its name: see [Components](#components).
- **The header, sidebar, heading and tabs are drawn around your page.** Buttons, inputs, tables and the rest come from
  the [components](#components). Load scripts and styles from files: inline ones don't run, and neither do `style`
  attributes.
- **Code has colors** with `data-code="sql"` (or `filter`, `json`, `html`) on a `<textarea>` or `<pre>`, and
  `<%- include('code') %>` after the page's scripts.
- **Colors of your own** follow the header's Light, Dark and Auto when they're the dashboard's CSS variables, such as
  `var(--card)`, or `light-dark()`.
- **A page that isn't a tab** sets its own title with `meta('title', 'Order 1003')`, and names the pages above it in
  `data.parents`, a list of `{ label, href }`. Tabs of its own come from `data.tabs`, a list of `{ label, href, current }`.
  They take the place of the area's tabs, and the area is then a link above the title. When one of them is the area's own
  tab, they're ways to look at that tab: its tabs stay, with a small switch below.
  Buttons beside the title go in the `actions` slot: `<% slot('actions', () => { %><%- ui.button({ ... }) %><% }) %>`.
- **An extension's pages are the same folder**, embedded in its Go module
  ([superdash.pages/v1](../contracts/superdash/pages/v1/README.md)). Test it with
  [superdashtest](superdashtest), which signs in, opens pages and sends forms.

All the folders work as one, and the app's files win. `pb_pages/_superdash/robots-txt/index.ets` replaces that page,
and `pb_pages/_superdash/+layout.ets` replaces the layout around every page. The one file the app can't replace is the
top `+middleware.ts`, which checks `allow`. The layout, middleware and `+config` of `pb_pages` itself don't apply here.

### Components

Superdash has a kit of components, so pages you add look and work like its own. A page loads it once and calls a
function for each part. Text you give a function is escaped; what another function returned isn't, so they nest:

```html
<% const ui = require('ui') %>
<%- ui.input({ label: 'Name', name: 'name', value: data.name, required: true, error: data.errors.name }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Cancel', href: '/_/orders' })) %>
```

`/_/kit` shows every one with its code, for superusers. It's in no menu.

In a `.ts` or `.tsx` file, `const ui: superdash.UI = require('ui')` gives the editor the functions and their options.

| Component | Example |
|---|---|
| Button, or a link that looks like one | `ui.button({ label: 'Delete', icon: 'trash-2', danger: true })`, `ui.button({ label: 'New', primary: true, href: 'new' })`, `ui.button({ icon: 'pencil', title: 'Edit', small: true })` |
| Row of buttons | `ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Cancel', href: back }))` |
| Menu of less usual buttons | `ui.menu({ label: 'More' }, ui.button({ label: 'Duplicate', href: 'copy' }))` |
| The end of a page that asks first | `ui.confirm({ label: 'Delete order', danger: true, cancel: back, fields: { was } })` |
| Page heading | The layout draws it: `meta('title', ...)`, `data.parents`, and buttons in `<% slot('actions', () => { %> ... <% }) %>`. `ui.header({ title, parents }, ...buttons)` is a second one. |
| Tabs | From `+superdash.ts`, or `data.tabs`. `ui.tabs('Order', [{ label: 'Items', href, current: true }])` |
| Switch between ways to look at a page | `ui.views('Suppressions', [{ label: 'All campaigns', icon: 'mail', href, current: true }])` |
| Heading in a page, with buttons | `ui.heading('Refunds', ui.button({ label: 'Add refund', icon: 'plus', href: 'refunds/new' }))` |
| Text, number, date and other inputs | `ui.input({ label: 'Price', name: 'price', type: 'number', value, help, error, required: true })` |
| Several lines, or code | `ui.textarea({ label: 'Query', name: 'query', value, code: 'sql' })` |
| Select | `ui.select({ label: 'State', name: 'state', value, options: ['new', { value: 'sent', label: 'Sent' }] })` |
| Checkbox and switch | `ui.checkbox({ label: 'Gift', name: 'gift', checked })`, `ui.toggle({ label: 'Send emails', name: 'emails', checked })` |
| Radios, or checkboxes with `many: true` | `ui.radios({ label: 'Speed', name: 'speed', value, options: ['slow', 'fast'] })` |
| File | `ui.file({ label: 'Invoice', name: 'invoice', accept: '.pdf' })` |
| Secret | `ui.secret({ label: 'API key', name: 'key', saved: true })` |
| A control of your own, with a label | `ui.field({ label: 'Address', id: 'address', help }, ui.copy(address))` |
| Short fields that belong together, in one row | `ui.row(ui.input({ label: 'Server', name: 'host' }), ui.input({ label: 'Port', name: 'port', type: 'number' }))` |
| Small form, such as one button beside the title | `ui.form({ method: 'post' }, ui.button({ label: 'Mark sent', name: 'action', value: 'sent' }))` |
| Form section | `<fieldset><legend>Sender</legend> ... </fieldset>` |
| Search box | `ui.search({ value: data.q, label: 'Search orders', clear: '/_/orders' })`. Inputs after the options are filters sent with it: `ui.search({ ... }, ui.select({ label: 'State', name: 'state', options }))` |
| Toolbar | `ui.toolbar(ui.search({ ... }), ui.spacer, ui.button({ ... }))` |
| Table | `ui.table({ columns: ['Order', { label: 'Total', numeric: true, href: '?sort=total', sort: 'ascending' }], rows: orders.map((o) => [ui.link(o.id, href(o)), o.total]), empty: 'No orders.', select: { name: 'id', all: 'Select every order' } })`. A column's `nowrap` keeps its cells on one line, and `clip` also cuts a long one short with an ellipsis. |
| Pager | `<%- include('pager', { page, last }) %>` |
| Empty state | `ui.empty({ title: 'No orders yet.', icon: 'inbox' }, ui.button({ label: 'Add order', href: 'new' }))` |
| Names and values | `ui.list([['Customer', o.email], ['Total', o.total]])` |
| Badge | `ui.badge('Paid', 'ok')`: `ok`, `bad`, `warn`, `info` or none |
| Notice | `ui.notice('warn', 'The key expires tomorrow.')`, or `<div role="alert">`, `<div role="status">`, `<div role="note">` around markup. `<%- include('problem') %>` shows `data.problem`. |
| Card | `ui.card('Stripe', 'Connected.')`, or `<article>` |
| Numbers | `ui.stats(ui.stat('Orders', 12), ui.stat('Sales', '$340', 'this week'))` |
| Chart | `ui.chart({ title: 'Orders by day', points: [{ label: 'Mon', value: 3 }] })` |
| Disclosure | `ui.details('More', ...)`, or `<details><summary>` |
| Value to copy | `ui.copy(order.id)` |
| Code block | `ui.code(JSON.stringify(order, null, 2), { lang: 'json' })` |
| Icon | `ui.icon('truck')`, and `ui.icon('truck', 'Shipped')` to have it read out |
| Link, grey text and a name in code, inside a function | `ui.link('Open', href)`, `ui.muted('3 items')`, `ui.mono('idx_total')` |

- **Other options become attributes** of the element: `ui.button({ label: 'Test', name: 'action', value: 'test', 'data-stay': true })`.
- **An input's `name` is also its `id`.** Its help and error are tied to it for screen readers. An input without a
  `label` is the input alone, for a toolbar; give it an `aria-label`.
- **`ui.html(text)` marks HTML of your own**, which isn't escaped, and `ui.escape(text)` escapes text for it.
- **The forms of extension settings** stay `include('settings')`, and their inputs `include('inputs', { fields, values, errors })`.
- **Plain HTML still has the dashboard's look**, so a page can mix the two.

**Icons** are [Lucide](https://lucide.dev/icons/)'s, all of them, by name. Search them at `/_/kit/icons`. A page
carries each icon it shows once, however often it shows it. A sidebar item gets one in `+superdash.ts`:

```ts
menu: [{ heading: 'Shop', icon: 'shopping-bag', tabs: [{ label: 'Orders' }] }]
```

The items with a fixed place have theirs already, and an item without one gets a puzzle piece. For something Lucide
lacks, give the `<svg>` itself, drawn on a 24 by 24 grid: `icon: '<svg viewBox="0 0 24 24">...</svg>'`. An icon a
script adds later is named on the page with `<%- ui.icons('pin', 'pin-off') %>`, and the script calls `uiIcon('pin')`.
The icons are in [icons/](icons) with their license (ISC); `cd ext/superdash/icons && go run update.go <version>`
moves to another Lucide release.

## Integrations

| Extension | How they fit |
|---|---|
| [Templates](../templates/README.md) | The sign-in page and the other signed-out pages are the `superdash` template set: `template eject superdash` copies it to `pb_templates/superdash/` to edit. Without Templates the built-in one is served. |
| [UI Cache](../uicache/README.md) | Superdash's pages are never cached. The files PocketBase's dashboard loads keep UI Cache's headers. |
| Every extension with pages of its own | They're tabs when the app has the extension. |

## Example

A PocketBase app with Superdash.

```go
// Command example is a PocketBase app with Superdash at /_/. Run `go run . serve` and open http://127.0.0.1:8090/_/.
//
// Logins (ext/devusers, local testing only): superuser admin@example.com / password, and user user@example.com /
// password.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/pages"
	"pocketone.dev/ext/superdash"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app)                // local testing: superuser admin@example.com and user user@example.com, password "password"
	jsvm.MustRegister(app, jsvm.Config{}) // runs the pages' code
	exts := []extkit.Extension{kv.New(), pages.New(pages.Config{}), superdash.New(superdash.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

## How it works

PocketBase serves its dashboard from the wildcard route `/_/{path...}`. Superdash answers those requests in a
middleware, before the route, so no PocketBase code changes. Its pages, the extensions' and the app's are one Pages
site ([pages/v1](../contracts/pages/v1/README.md)). The sign-in forms call
PocketBase's own auth endpoints in-process and keep the token in an HttpOnly, SameSite=Lax cookie
limited to `/_/`. The API ignores that cookie. A sign-in under way is in a second one, for up to an hour.
The choice of colors is in a cookie of its own. Forms posted from another site are refused.

An account's choice of dashboard is in [kv/v1](../contracts/kv/v1/README.md) as `_superdash/prefs/<superuser id>`, or
`_superdash/prefs/<collection id>/<record id>` for your app's users, and is deleted with the account. PocketBase's dashboard keeps its token in the browser's storage, not in a cookie, so its page
asks Superdash for the choice with that token when it opens (`POST /_/switch`). For an account that isn't a superuser the
answer also has the collections to show, and the menu that Superdash draws for it, which decides the app's own screens there. [stock/main.js](stock/main.js) then replaces the few functions of PocketBase's
dashboard that read every collection and the settings, only while such an account is signed in. Its sign-in form asks the
same address which collections were let in, before anyone is signed in, so their names are public.

## License

MIT
