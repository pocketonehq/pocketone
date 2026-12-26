---
name: pocketone-superdash
description: >-
  Add or change pages in Superdash, PocketOne's dashboard at /_/: an app's or an extension's own pages in the
  dashboard, with an item in its sidebar and tabs. Use when a project has a pb_pages/_superdash/ folder or an
  ext/<name>/superdash/ folder, a +superdash.ts file, or code that calls require('ui') or uses the superdash types, when
  someone wants an admin page, back office, staff screen, report, settings page or custom dashboard page in a PocketOne
  app, or wants to replace one of the dashboard's pages. Covers +superdash.ts, who may open a page, lists, forms, pages
  that ask before deleting, the ui components and icons, scripts and styles, and testing. For the app's public pages in
  pb_pages/ and the Pages API itself, use the pocketone skill; for the rest of an extension, pocketone-extensions.
---

# Adding pages to Superdash

Superdash is the dashboard at `/_/`. What you add to it is a folder of [Pages](https://pocketone.dev/docs/pages) files: `.ts`
code, `.ets` templates, no build step. Superdash draws the sidebar, heading and tabs around your page. Your page
draws what's inside, from the dashboard's own components.

| The pages are for | Its folder | Its address |
|---|---|---|
| one app | `pb_pages/_superdash/<name>/` | `/_/<name>/` |
| an extension | `ext/<name>/superdash/`, embedded ([below](#in-an-extension)) | `/_/<name>/` |

Before you start:

- **The app needs Superdash.** The `pocketone` binary has it, unless `pocketone.yaml` says `superdash: {enabled: false}`. A
  Go build without the standard set adds it ([install](reference/docs/extensions/superdash/index.md#install)).
- **Sign in at `/_/login`.** `/_/` is PocketBase's dashboard until the superuser chooses Superdash, and signing in there
  chooses it. Only superusers may sign in until `superdash: {collections: [staff]}` in `pocketone.yaml` names other auth
  collections.
- **Read the Pages guide** if you don't know Pages: `pages.md` in the `pocketone` skill, or
  [pocketone.dev/docs/pages](https://pocketone.dev/docs/pages). Page code runs in the app's JS engine, not Node, and
  `ctx.pb()` and `ctx.app` return results directly, without `await`.
- **Open `/_/kit`** in the running app as a superuser. It shows every component with its code, and `/_/kit/icons` finds
  icons.

## The rules

1. **Build pages from `require('ui')`.** Don't write your own buttons, inputs, tables or tabs, and don't use the
   dashboard's class names: they change.
2. **Read and write with `ctx.pb()`.** It acts as the signed-in account, so API rules, validation and hooks all apply.
   `ctx.app` skips the rules: use it only for what the API can't do, and check yourself that the account may do it.
3. **Only superusers get in unless you say otherwise.** `allow` in `+superdash.ts` opens the pages to others.
4. **No inline scripts, no `style="..."`, nothing from another server.** The page's security policy blocks them.
   Scripts and styles are files in your folder.
5. **A page works without JavaScript.** Changes are plain forms that post. Scripts only add to that.
6. **A page has one row of tabs.** Don't call `ui.tabs` under the ones the dashboard draws ([Tabs](#titles-links-back-and-tabs)).
7. **One subject per page.** A list, a form or a chart, with one primary button at most. Adding, editing and asking open in a
   panel from the list ([Panels](#panels)); less usual actions go in `ui.menu`, and longer explanations in `ui.details`.
8. **What can't be undone gets a page that asks first** and says what will be lost.
9. **Escape.** `<%= %>` escapes. `<%- %>` is for components and `include()` only.

## A whole example

It lists an app's `orders` collection (`customer` text, `total` number, `state` select of `new` and `sent`), edits an
order and deletes one.

```
pb_pages/_superdash/orders/
  +superdash.ts        the sidebar item, and who may open it
  _private/orders.ts   shared code, never served
  index.ts, index.ets  /_/orders
  [id]/index.ts, .ets  /_/orders/<id>
  [id]/delete.ts, .ets /_/orders/<id>/delete
```

```ts
// +superdash.ts
export default {
  menu: [{ heading: 'Shop', icon: 'shopping-bag', tabs: [{ label: 'Orders' }] }],
} satisfies superdash.Options
```

```ts
// _private/orders.ts
import type { Input } from 'inputs'

export const home = '/_/orders'
export const crumb = { label: 'Orders', href: home }
export const states = ['new', 'sent']
export const fields: Input[] = [
  { key: 'customer', label: 'Customer', type: 'text', required: true },
  { key: 'total', label: 'Total', type: 'number', min: 0, help: 'In US dollars.' },
  { key: 'state', label: 'State', type: 'select', options: states.map((value) => ({ value })) },
]

/** The order in the address, or a 404. */
export function order(ctx: pages.Context) {
  try {
    return ctx.pb().collection('orders').getOne(ctx.params.id)
  } catch (e: any) {
    throw e.status === 404 ? ctx.httpError(404) : e
  }
}
```

```ts
// index.ts
export const load = (ctx: pages.Context) => {
  const q = ctx.req.query('q') || '', state = ctx.req.query('state') || '', page = Number(ctx.req.query('page')) || 1
  const sort = ctx.req.query('sort') === 'total' ? 'total' : '-total' // never the query as it is: it goes to the API
  const pb = ctx.pb(), filter = [q && pb.filter('customer ~ {:q}', { q }), state && pb.filter('state = {:state}', { state })]
  const found = pb.collection('orders').getList(page, 50, { sort, filter: filter.filter(Boolean).join(' && ') })
  return { q, state, sort, page, last: found.totalPages, total: found.totalItems, orders: found.items }
}
```

```html
<!-- index.ets -->
<% const ui = require('ui'), { count, link } = require('api'), { home, states } = require('./_private/orders'), { q, state, sort, orders } = data -%>
<%- ui.toolbar(ui.search({ value: q, label: 'Search customers', clear: home, fields: { sort: ctx.req.query('sort') } }, // fields are sent along
  ui.select({ name: 'state', 'aria-label': 'State', value: state, options: [{ value: '', label: 'Every state' }, ...states] }))) %>
<% if (orders.length) { %><p><small><%= count(data.total, 'order') %></small></p><% } -%>
<%- ui.table({
  columns: ['Customer', { label: 'Total', numeric: true, sort: sort === 'total' ? 'ascending' : 'descending', href: link(ctx, { sort: sort === 'total' ? '' : 'total', page: '' }) }, 'State'],
  rows: orders.map((o) => [ui.link(o.customer, `${home}/${o.id}`, { 'data-panel': true }), '$' + o.total.toFixed(2), ui.badge(o.state, o.state === 'sent' ? 'ok' : 'info')]),
  empty: ui.empty({ title: q || state ? 'No orders match.' : 'No orders yet.', icon: 'shopping-bag' }),
}) %>
<%- include('pager', { page: data.page, last: data.last }) %>
```

```ts
// [id]/index.ts
import { meanwhile, print, refused } from 'api'
import { read } from 'inputs'
import { crumb, fields, home, order } from '../_private/orders'

export default {
  load(ctx) {
    const o = order(ctx), values = { customer: o.customer, total: o.total, state: o.state }
    ctx.meta('title', o.customer)
    return { o, fields, values, was: print(values), errors: {}, parents: [crumb] }
  },
  post(ctx) {
    const { values, errors } = read(ctx, fields, ctx.data.values)
    const again = (more: any) => (ctx.res.status(400), { values, errors, ...more }) // the page again, with what was typed
    if (Object.keys(errors).length) return again({ problem: "This wasn't saved. Check the fields below." })
    if (ctx.req.event.request!.postFormValue('was') !== ctx.data.was) return again({ problem: meanwhile })
    try {
      ctx.pb().collection('orders').update(ctx.data.o.id, values)
    } catch (e) {
      return again(refused(e))
    }
    return ctx.res.redirect(home, { status: 303, flash: 'Saved.' })
  },
} satisfies pages.Handlers
```

```html
<!-- [id]/index.ets -->
<% const ui = require('ui'), { home } = require('../_private/orders') -%>
<% slot('actions', () => { %><%- ui.button({ label: 'Delete', icon: 'trash-2', href: `${home}/${data.o.id}/delete` }) %><% }) -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Cancel', href: home })) %>
</form>
```

```ts
// [id]/delete.ts
import { refused } from 'api'
import { crumb, home, order } from '../_private/orders'

export default {
  load(ctx) {
    const o = order(ctx)
    ctx.meta('title', 'Delete order')
    return { o, parents: [crumb, { label: o.customer, href: `${home}/${o.id}` }] }
  },
  post(ctx) {
    try {
      ctx.pb().collection('orders').delete(ctx.data.o.id)
    } catch (e) {
      ctx.res.status(400)
      return refused(e)
    }
    return ctx.res.redirect(home, { status: 303, flash: 'Deleted.' })
  },
} satisfies pages.Handlers
```

```html
<!-- [id]/delete.ets -->
<%- include('problem') %>
<p>Delete the order of <strong><%= data.o.customer %></strong>? This can't be undone.</p>
<%- require('ui').confirm({ label: 'Delete order', icon: 'trash-2', danger: true, cancel: '/_/orders/' + data.o.id }) %>
```

## +superdash.ts

- **`heading`** is the sidebar item. `Collections`, `Database`, `Mail`, `AI`, `Billing`, `Logs`, `Backups`,
  `Scheduled jobs` and `Settings` have a place and an icon already: use one when your page belongs in it, and it becomes a
  tab beside the others. Any other name is a new item under Features, and wants an `icon`.
- **What's set up once goes in Settings**, not beside the daily work: `heading: 'Settings'` with a `group`, such as
  `group: 'Mail'`. The groups are `App` (the default), `Access`, `Mail`, `AI`, `Billing`, `Search engines` and `Server`, or one
  of your own. An item with a group of the same name gets a link to it beside its tabs.
- **`tabs`** are pages of your folder: `path: 'refunds'` is `refunds.ets`, and no `path` is `index.ets`. An item with one tab
  shows no tabs, and that tab's label is the page's title.
- **`order`** places your tabs in a shared item: lower first, 100 without it.
- **`home: (ctx) => ({ title, path, content })`** puts a card on the home page, for the accounts `allow` lets in. `content` is
  made of components, `path` is the page its title opens, and returning nothing leaves it out. With `todo: true` it's a line
  in the To do list instead: `title` is what to do, and `content` says why. Return it only while it needs doing. Keep the queries small.
- **`menu` can be a function of `ctx`**, for tabs that depend on the account or the app's settings.
- **`allow: (ctx) => boolean`** says who may open the pages and see the item. `ctx.auth` is the signed-in record.
  `allow: (ctx) => ctx.auth.isSuperuser() || ctx.auth.collection().name === 'staff'` lets superusers and staff in. Written
  without the first part, it would keep superusers out. Anyone else gets a 404. It covers the folder's pages. Static files
  (images, `.css`, `.js`) are for everyone signed in, so keep nothing private in them.
- What an allowed account sees still depends on each collection's API rules. A rule that's superusers only makes
  `ctx.pb()` throw for staff, and the page fails; a filter leaves records out. Fix the rules rather than switching to
  `ctx.app`. Leave out the buttons an account can't use, and still rely on the rule: hiding a button protects nothing.
- Without a `menu`, the pages only have their addresses.

A mistake in `+superdash.ts` leaves the folder out of the sidebar. The reason is in the app's logs (Logs).

## Titles, links back and tabs

The dashboard draws the heading, so a page never writes its own `<h1>`.

- **A page that's a tab** needs no title.
- **Any other page** sets `ctx.meta('title', ...)` in `load`, and returns `parents`: `[{ label, href }]`, the pages above it.
- **Buttons beside the title** go in the `actions` slot: `<% slot('actions', () => { %> ... <% }) %>`.
- **A thing with several pages**, such as an order with Items and History, returns `tabs`: `[{ label, href, current }]`.
  They take the place of the area's tabs, and a link to the area's first page is added above the title. Leave that page out
  of `parents`, or it's there twice.
- **Ways to look at one tab** are also `tabs`, with the tab's own address as one of them. They're drawn as one joined
  control under the tabs, each with an `icon` if you give it one. Keep it to a few. In the middle of a page, `ui.views(label, list)` draws the same.

## Panels

`'data-panel': true` on a link or a button with `href` opens that page in a panel over the current one:
`ui.link(o.customer, ..., { 'data-panel': true })`. It's the same page, so it also works in a new tab, on a phone and without
scripts.

- **When the page is done, redirect to the list** with a `flash`. The panel closes, and the list is drawn again with the message.
  A redirect to the page's own address keeps the panel open.
- `'wide'` is for more than a form, and `'small'` for a page that asks first.
- **The first cell of a table's row is its link.** A click anywhere on the row opens it, so rows need no Edit button.

## Forms

- **`include('inputs')` and `read()`** draw and read a form from one list of fields. Types: `text`, `textarea`, `code`,
  `lines`, `number`, `bool`, `select`, `url`, `email`, `date`, `color`, `secret`, `readonly`, `heading`. `showIf: '<key of a bool>'`
  shows a field while that one is on. A `date` input wants `2027-02-06`, so give it the saved value's first ten characters:
  `o.due.slice(0, 10)`.
- **`read()` only refuses a number that isn't one.** PocketBase checks the rest when you save, so put the limits in the
  collection. Two things get past it: a number field that isn't required takes 0 or empty whatever its `min`, and a relation
  takes any record that exists, not just the ones your select offered. Check those yourself.
- **A select of another collection's records:** `options: ctx.pb().collection('bikes').getFullList({ sort: 'name' }).map((b) => ({ value: b.id, label: b.name }))`.
  To show the name in a list, ask with `expand: 'bike'` and read `o.expand?.bike?.name`. A filter can use `bike.name`.
- **For a layout of your own**, use `ui.input`, `ui.select` and the others in a `<form method="post">`, and read them with
  `ctx.req.event.request.postFormValue('name')`, which is always text. `ctx.req.body()` turns `"007"` into 7.
- **Success** redirects with status 303 and a `flash`, which the next page shows. **A refusal** sets status 400 and returns
  what was typed, with `problem` and `errors`. `refused(e)` makes those from PocketBase's answer, and throws anything that
  isn't a refusal.
- **Two people editing:** send back `print(values)` as a hidden `was`, as above.
- **Never send a saved password or key back to the page.** `ui.secret({ saved: true })` says there is one.
- **Several buttons in one form:** give each a `name` and `value`. With `'data-stay': true`, a button posts without leaving the
  page and shows the answer's `<%- include('result') %>`, from `data.result`: `{ ok, message }`. Use it for Test buttons.
- **A button that does one thing**, such as Mark sent, is a form of its own in the `actions` slot:
  `ui.form({ method: 'post' }, ui.button({ label: 'Mark sent', name: 'action', value: 'sent' }))`. In `post`, look at
  `postFormValue('action')` first.
- **`data-unsaved`** on a form asks before leaving with changes.

## Shared code

Import these by bare name. A file with the same name in your `_private/` hides them, so don't call yours `ui`, `api`, `inputs`
or `settings`.

| Import | What's in it |
|---|---|
| `ui` | The components: [every one, with an example](reference/docs/extensions/superdash/index.md#components) |
| `api` | `refused(e)`, `print(value)`, `meanwhile`, `num(1234)`, `count(2, 'order')`, `size(bytes)`, `date(value)` (UTC), `cut(text, max)`, `link(ctx, { page: 2 })` (this address with its query changed; an empty value drops that part) |
| `inputs` | `read(ctx, fields, values)`, and the type `Input` |
| `settings` | An extension's [settings page](#in-an-extension) |

Partials for `include()`: `inputs`, `problem`, `pager`, `result`, `code`, `settings`.

- **Text given to a component is escaped,** and what a component returns isn't, so they nest. In a list of content, use
  `ui.link`, `ui.muted` and `ui.mono`. `ui.html(text)` marks HTML of your own: never give it data.
- **Other options become attributes:** `ui.button({ label: 'Test', name: 'action', value: 'test' })`.
- **An icon is a [Lucide](https://lucide.dev/icons/) name.** A wrong name is an error, so look it up at `/_/kit/icons`.
- **`ui.chart` names only its first and last bar**, which suits days. For bars with names, put a table beside it.
- **Long lists:** `ui.table` handles many rows. In a loop of your own, call a `.tsx` component, since `include()` in a loop is
  slow.
- **Types:** the app's `types.d.ts` has `superdash.Options`, `superdash.UI` (`const ui: superdash.UI = require('ui')`) and the
  modules above. Nothing checks them when the app runs.

## Scripts and styles

```html
<link rel="stylesheet" href="<%= asset('/orders/orders.css') %>">
<script src="<%= asset('/orders/live.js') %>" defer></script>
```

- `asset()` paths start at the dashboard's root, so they have the folder's name in them.
- **Wrap a script in `{ ... }`.** All the page's scripts share one scope with the dashboard's, and a second `const` of the
  same name is an error.
- **Colors** come from the dashboard's CSS variables, such as `var(--card)`, `var(--line)`, `var(--muted)` and `var(--accent)`, or
  `light-dark(...)`. Don't use `prefers-color-scheme`: people can pick Light or Dark in their account's menu.
- An icon a script adds is named on the page with `<%- ui.icons('pin') %>`, and the script calls `uiIcon('pin')`.
- **Code with colors:** `ui.code(text, { lang: 'json' })` or `ui.textarea({ code: 'sql' })`, with
  `<%- include('code') %>` after the page's scripts.

## Replace one of the dashboard's pages

A file in `pb_pages/_superdash/` wins over the dashboard's file at the same path:
`pb_pages/_superdash/robots-txt/index.ets` replaces that page, and `+layout.ets` the layout around every page. A replaced
page misses later changes to the original, so add a page of your own when that does the job. If a broken file locks you
out, set `app_pages: false` under `superdash:` in `pocketone.yaml`.

## In an extension

The folder is the same, in `ext/<name>/superdash/`. In its own file, `superdash.go`:

```go
//go:embed all:superdash
var superdashFiles embed.FS

func provideSuperdash(app core.App) { // call it in Register
	superdashv1.Contract.Provide(app, superdashv1.Folder("reports", superdashFiles, "superdash"))
}
```

- `superdashv1` is `pocketone.dev/ext/contracts/superdash/pages/v1`. Declare `Implements: extkit.IDs("superdash.pages/v1")`.
  `all:` matters: without it Go leaves out `_private/`.
- **Keep the work in Go.** Pages call your contract's operations: `ctx.pb().send('/api/_c/<id>/<op>', { method: 'POST', body })`. For what
  only these pages need, add an unpublished route under `/api/_ext/<name>/` with `extkit.ExtRoutes`. API rules don't
  cover either: `ExtRoutes` is for superusers only, and an operation has the access its contract gives it.
- **Settings** kept in `settings/v1` get their page, with Save, Test and secrets, from two lines: `index.ts` is
  `export default require('settings')('<name>')`, and `index.ets` is `<%- include('settings') %>`.
- The files are compiled in, so rebuild to see a change.

## Check it

**In a browser:** sign in at `/_/` as a superuser. An app's folders are picked up as you save; there's nothing to restart. Look at each page in Light
and Dark, at phone width, and with no records. Send each form with something wrong in it. If you set `allow`, sign in as
someone it lets in and as someone it doesn't. The browser's console says when the security policy blocked something.

**When a page fails,** the reason is in Logs, not in what the server prints: `GET /api/logs?filter=level>0` with a
superuser's token. It names the page's template, even when the error is in the `.ts` beside it.

**In a Go test**, `pocketone.dev/ext/superdash/superdashtest` signs in, opens pages and sends their forms:

```go
s := superdashtest.New(t, nil, reports.New(reports.Config{})) // nil: no pocketone.yaml settings
super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
s.Page("/_/reports/week", super, 200, []string{"Orders"}, []string{"undefined"}) // what it has, and what it hasn't
s.Page("/_/reports/week", user, 404, nil, nil)
s.Saved(s.Do("POST", "/_/reports/", s.Form("/_/reports/", super).With("title", "Weekly"), super))
s.Refused(s.Do("POST", "/_/reports/", s.Form("/_/reports/", super).With("title", ""), super), "required")
```

`s.Write("orders/index.ets", text)` adds a file as an app would, and `s.App` is the app, to check what was saved.

## Reference

- [Superdash](reference/docs/extensions/superdash/index.md): what the dashboard has, every component, icons
- [superdash.pages/v1](reference/docs/contracts/superdash.pages/v1/index.md): how an extension provides its pages
- Pages (routing, `ctx`, layouts, slots): the `pocketone` skill, or [pocketone.dev/docs/pages](https://pocketone.dev/docs/pages)
- The rest of an extension: the `pocketone-extensions` skill
