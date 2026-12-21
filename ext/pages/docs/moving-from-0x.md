---
title: Moving from PocketPages 0.x
description: Move an app from any version of the PocketPages npm package (0.0 to 0.22) to Pages in PocketOne, step by step.
---

# Moving from PocketPages 0.x

Pages is part of PocketOne (the `pages` extension). It keeps the ideas of the npm package (a folder of files that
become routes, EJS, layouts, middleware, private partials) and changes the shapes. The npm package is retired and gets
no more fixes.

| Version | Runs on | On PocketOne |
|---|---|---|
| 0.0 to 0.9 | PocketBase 0.22 only | Doesn't start: PocketBase 0.23 removed the hooks it boots from. |
| 0.10 to 0.22 | PocketBase 0.23 and later | Runs from `pb_hooks` as it is. Move it to Pages when you can. |

There is no migration tool. This guide is written so that you, or a coding agent working on your project, can follow
it from any 0.x version. Each step ends with a test that says when it's done.

## How to use this guide

1. Back up the whole project folder, `pb_data` included, or commit it to git.
2. [Find your version](#find-your-version).
3. Do your version's section. Each table maps the old form straight to Pages.
4. Do [Every version](#every-version): the folder move, then the changes all 0.x versions share.
5. Run the [done check](#done-check).

An agent should work through the tables in order, make each change across the whole app (search for the old name in
every `.ejs`, `.md` and `.js` file under the pages folder), and run the step's test before moving on.

## Find your version

Run these from the project root. The installed package's version, if there is one, decides:

```bash
find . -path '*node_modules/pocketpages/package.json' -not -path '*/node_modules/*/node_modules/*' -exec grep '"version"' {} \;
```

| Version | Section | What sets it apart |
|---|---|---|
| 0.0 to 0.9 | [0.0 to 0.10](#0-0-to-0-10) | Written for PocketBase 0.22. Boots with `onAfterBootstrap`. |
| 0.10 | [0.0 to 0.10](#0-0-to-0-10) | The 0.9 page API (`ctx`, `requirePrivate`) on PocketBase 0.23. |
| 0.11 to 0.14 | [0.11 to 0.14](#0-11-to-0-14) | The `api` object. Auth, database helpers and `pb()` are built in. 0.14 loads the package from npm instead of a copied bundle. |
| 0.15 to 0.22 | [0.15 to 0.22](#0-15-to-0-22) | Plugin packages (`pocketpages-plugin-*`). Needs PocketBase 0.25.5 or later. |

With no `node_modules`, take the first row of this table that matches:

| Test | Version |
|---|---|
| A `package.json` lists `pocketpages-plugin-*` packages, or `pb_hooks/pages/+config.js` has a `plugins` list | 0.15 to 0.22 |
| A `pb_hooks/*.pb.js` file is the one line `require('pocketpages')` | 0.14 (or 0.13 loaded from npm) |
| `pb_hooks/pocketpages.pb.js` is a framework bundle of 250 KB or more starting with `if (typeof module === 'undefined')`, and `grep -c v23MiddlewareWrapper pb_hooks/pocketpages.pb.js` is above 0 | 0.11 to 0.13 |
| The same bundle, and `grep -c requirePrivate pb_hooks/pocketpages.pb.js` is above 0 | 0.10 |
| `grep -l 'onAfterBootstrap\|pocketpages/dist/hooks.pb' pb_hooks/*.pb.js` prints a file | 0.5 to 0.9 |
| A file named `+pocketpages.pb.js` or `+boot.pb.js` requires `./lib`, and the pages sit in the hooks folder itself (no `pages/` folder) | 0.0 to 0.4 |

## 0.0 to 0.10

These versions pass each template a `context` object: `ctx` (PocketBase's request), `params`, `data`, `requirePrivate`,
`log`, `asset`, `url`, `stringify`, `meta`, `slot` and `slots`. In 0.0 to 0.4 only `ctx`, `params`, `dbg`,
`requirePrivate` and `stringify` exist.

### Your own hooks (0.0 to 0.9 only)

0.0 to 0.9 ran on PocketBase 0.22. PocketOne is PocketBase 0.23 and later, whose hook API is different, so your other
`pb_hooks/*.pb.js` files and your `pb_migrations` have to move to the new API too. The full list is PocketBase's
[JSVM upgrade guide](https://pocketbase.io/v023upgrade/jsvm/). The changes most apps hit:

| PocketBase 0.22 | PocketBase 0.23 and later |
|---|---|
| `onAfterBootstrap((e) => { ... })` | `onBootstrap((e) => { e.next(); ... })` |
| `onBeforeBootstrap((e) => { ... })` | `onBootstrap((e) => { ...; e.next() })` |
| `routerAdd('GET', '/x/:id', (c) => { ... })` | `routerAdd('GET', '/x/{id}', (e) => { ... })` |
| `c.pathParam('id')` | `e.request.pathValue('id')` |
| `c.queryParam('q')` | `e.request.url.query().get('q')` |
| `c.json(200, x)`, `c.html(...)`, `c.redirect(...)` | `e.json(200, x)`, `e.html(...)`, `e.redirect(...)` |
| `c.get('authRecord')`, `c.get('admin')` | `e.auth` (a superuser passes `e.hasSuperuserAuth()`) |
| `$apis.requestInfo(c).data` | `e.requestInfo().body` |
| `routerUse((next) => (c) => next(c))` | `routerUse((e) => { ...; return e.next() })` |
| `$app.dao().findRecordById(...)` and the other `$app.dao().x` | `$app.findRecordById(...)`, `$app.x` |
| `$app.dao().saveRecord(r)`, `deleteRecord(r)` | `$app.save(r)`, `$app.delete(r)` |
| `$app.dao().findRecordsByExpr(c, ...)` | `$app.findAllRecords(c, ...)` |
| `onRecordBeforeCreateRequest`, `onRecordAfterCreateRequest` (and Update, Delete) | `onRecordCreateRequest` (and Update, Delete) |
| `onModelBeforeCreate`, `onModelAfterCreate` | `onRecordCreate`, `onRecordAfterCreateSuccess`; `e.model` becomes `e.record` |
| `$apis.requireAdminAuth()`, `$apis.requireRecordAuth()` | `$apis.requireSuperuserAuth()`, `$apis.requireAuth()` |
| `migrate((db) => { const dao = new Dao(db); ... })` | `migrate((app) => { ... })` |
| `new SchemaField({ type: 'text', ... })` | `new TextField({ ... })` (and `NumberField`, `BoolField`, ...) |
| `$http.send` sent `Content-Type: application/json` by default | Set the header yourself. |

Every hook handler must now call `e.next()`. A missing one stops the request or the event with no error.

`pb_data` upgrades itself the first time PocketOne opens it, and that can't be undone: keep the backup from step 1. If
`pb_migrations` holds only migrations the admin UI wrote, delete them and write one snapshot of the current collections
with `pocketone migrate collections --dir=<data dir>`. Rewrite migrations you wrote by hand with the table above.

Test: `grep -rlnE 'onAfterBootstrap|\$app\.dao\(\)|c\.get\(|new Dao\(|Before[A-Za-z]*Request' pb_hooks pb_migrations`
prints nothing.

### Pages

| 0.0 to 0.10 | Pages |
|---|---|
| `ctx` in a template: PocketBase's request (`ctx.request()` in 0.9, `ctx.request` in 0.10) | `ctx` is now Pages' context; the request is `ctx.req`. Rename every use: a missed one fails only when that line runs. |
| `ctx.queryParam('q')`, `ctx.request.url.query().get('q')` | `ctx.req.query('q')` |
| `ctx.get('authRecord')` (0.9), `ctx.auth` (0.10) | `ctx.auth` |
| `ctx.formValue('x')`, `ctx.requestInfo().body` | `ctx.req.body()` |
| `ctx.redirect(302, path)` | `ctx.res.redirect(path)` |
| `requirePrivate('x')` (from `pages/_private/`) | `ctx.resolve('x')` (from the nearest `_private/`) |
| `dbg(...)` (0.0 to 0.4), `log.dbg(...)`, `log.info(...)` | `ctx.log.debug(...)`, `ctx.log.info(...)` |
| `url(path)` | `new URL(path, 'http://x')`, or `ctx.req.url` for the current request |
| `stringify(x)` | `JSON.stringify(x)` |
| `context` (the whole object) | `ctx` |
| `+load.js` exporting `(context) => ({ ... })`, run for every page in its folder | A `.ts` file beside each page that needs it, exporting `load(ctx)` (see [Loaders](#loaders)). Pages that shared a `+load.js` each get their own, or the shared part moves to `+middleware.js`. |
| `+middleware.js` exporting `(context) => ({ ... })`, its result deep-merged into `data` | `module.exports = (ctx, next) => { ctx.data.x = ...; return next() }` (see [Middleware](#middleware)) |
| `+config.js` with `preprocessorExts` | Delete the key. `.ejs`, `.ets`, `.md`, `.jsx` and `.tsx` are always pages. |
| A folder's `index` page redirected `/docs` to `/docs/` | No redirect. Both URLs serve the page. |
| `asset()` added `?_r=<time>` in dev mode | A fingerprinted URL in every mode. |

Then do [Every version](#every-version). Its rows for `api` members (`request`, `response`, `resolve`, `body()`) are
0.11 and later; skip them.

Test: `grep -rnE 'requirePrivate|ctx\.request|ctx\.get\(|ctx\.queryParam|ctx\.formValue|context\.' pb_pages` prints
nothing.

## 0.11 to 0.14

0.11 replaced `context` with an `api` object. Its members (`request`, `response`, `params`, `data`, `resolve`,
`redirect`, `auth`, `slot`, `slots`, `meta`, `asset`, `echo`) and the global helpers below are spread into each
template, so templates use them as bare names. Do this table, then [Every version](#every-version).

| 0.11 to 0.14 | Pages |
|---|---|
| `require('x')` in a template (0.11.0 to 0.11.2) | `ctx.resolve('x')` |
| `findRecordByFilter(c, { filter, filterParams })` | `ctx.app.findFirstRecordByFilter(c, filter, filterParams)` |
| `findRecordsByFilter(c, { filter, sort, limit, offset, filterParams })` | `ctx.app.findRecordsByFilter(c, filter, sort, limit, offset, filterParams)` |
| `forEach`, `keys`, `values`, `merge`, `shuffle`, `pick` (micro-dash) | Plain JavaScript: `Object.keys`, `Object.values`, spread, `for...of` |
| `formData` (0.11) | `ctx.req.body()` |
| `signInWithPassword`, `signInAnonymously`, `signInWithOTP`, `signOut` | The same names on `ctx.session`, with the [auth plugin](plugins/auth.md) on |
| `registerWithPassword`, `createUser`, `createPaswordlessUser` | `ctx.session.register(email, password, { data, verify, signIn })` |
| `requestVerification`, `confirmVerification`, `requestOTP` | The same names on `ctx.session` |
| `signInWithToken(token)` | Find the record yourself, then `ctx.session.signIn(record)` |
| `pb()` | `ctx.pb()` |
| `send(topic, data)` (realtime, 0.13.2 and later) | `ctx.realtime.send(topic, data)`, with the [realtime plugin](plugins/realtime.md) on |
| `+config.js` with `boot(globalApi)`, `host`, `preprocessorExts` | Delete them. Put startup code in a `pb_hooks/*.pb.js` file (`onBootstrap`). `ctx.pb()` needs no host. |
| `+load.js`, `+get.js`, `+post.js`, `+put.js`, `+delete.js` in a folder, run for every page in it | One `.ts` beside each page, exporting `load`, `get`, `post`, `put`, `delete` (see [Loaders](#loaders)) |

To use `ctx.session` or `ctx.realtime`, turn the plugin on in `pb_pages/+config.js`:

```js
module.exports = { plugins: ['auth', 'realtime'] }
```

Test: `grep -rnwE 'findRecordByFilter|findRecordsByFilter|signInWithPassword|registerWithPassword|createUser|shuffle|globalApi' pb_pages`
prints only `ctx.app.` and `ctx.session.` calls.

## 0.15 to 0.22

0.15 moved features into plugin packages listed in `+config.js`. [Every version](#every-version) covers this era. The
plugin packages map like this:

| Package | Pages |
|---|---|
| `pocketpages-plugin-ejs` | Built in. Delete it. |
| `pocketpages-plugin-marked` | Built in. Delete it. |
| `pocketpages-plugin-auth` | `'auth'` in `plugins`; calls move to `ctx.session.*` (see [Authentication](plugins/auth.md)) |
| `pocketpages-plugin-realtime`, `pocketpages-plugin-sse` | `'realtime'` in `plugins`; calls move to `ctx.realtime.*` (see [Realtime](plugins/realtime.md)) |
| `pocketpages-plugin-js-sdk` | Built in as `ctx.pb()`. Delete it. |
| `pocketpages-plugin-micro-dash` | Plain JavaScript. Delete it. |
| `pocketpages-plugin-datastar` | The Datastar [add-on](plugins/datastar.md), copied into `pb_pages/_private/` and listed as `'datastar'` |
| Your own plugin (`onExtendContextApi`, `onRender`, `onResponse`, `handles`) | Rewrite with `extendContext(ctx)`, `onRequest(ctx)` and `transform` (see [Writing plugins](plugins/authoring.md)). A 0.x hook name is an error. |

Test: `grep -rn 'pocketpages-plugin' pb_pages package.json` prints nothing.

## Every version

### Folder and boot

| 0.x | Pages |
|---|---|
| `pb_hooks/pages/` (the hooks folder itself in 0.0 to 0.4) | `pb_pages/` next to `pb_data`. No boot file, no npm install. |
| A boot file in `pb_hooks`: `pocketpages.pb.js`, `+pocketpages.pb.js`, `+boot.pb.js` | Delete it. |
| `pocketpages` and `pocketpages-plugin-*` in `package.json`, and their `node_modules` | Delete them. Keep other packages your code requires. |
| `create-pocketpages`, the `pocketpages` CLI | `pocketone pages create <name> [--starter <kit>]` |

Move the contents of `pb_hooks/pages/` to `pb_pages/`. Your other `pb_hooks/*.pb.js` files stay in `pb_hooks`.

Test: `ls pb_hooks/pages` fails, `grep -rln pocketpages pb_hooks package.json` prints nothing, and `pb_pages` holds
your pages.

### JavaScript or TypeScript

Your `.ejs` templates, `+middleware.js`, `+config.js` and `_private/` modules stay as they are. Pages also runs
TypeScript (`.ts` code and `.ets` templates, types stripped, never checked), and the rest of these docs use it.
Renaming a file from `.js` to `.ts` or `.ejs` to `.ets` changes nothing else, so you can switch a file at a time or not
at all. A route's own code (a page's loaders and handlers, an endpoint) is always `.ts`, since a `.js` file on a route
path is served to the browser as-is; plain JavaScript is valid there. This guide shows the rest of Pages' code as `.js`
to match yours. See [File types](file-types.md).

### The context object

0.11 and later passed an `api` object and spread its members into each template. Pages passes one `ctx` object with
`req`, `res`, `data`, `params`, `route` and helpers. See the [ctx reference](ctx/index.md).

| 0.x | Pages |
|---|---|
| `request`, `response` | `ctx.req`, `ctx.res` |
| `body()`, `formData` | `ctx.req.body()` |
| `redirect(path)` | `ctx.res.redirect(path)` |
| `response.redirect(path, status)` | `ctx.res.redirect(path, status)` (unchanged) |
| `response.json(status, data)`, `response.html(status, text)` | `ctx.res.json(status, data)`, `ctx.res.html(status, text)` (unchanged) |
| `request.method` (`'get'` in 0.11, `'GET'` from 0.12) | `ctx.req.method` (`'GET'`) |
| `request.url.query`, `request.header(name)`, `request.cookies(name)` | `ctx.req.query(name)`, `ctx.req.header(name)`, `ctx.req.cookie(name)` |
| `env()`, `store()`, `dbg()`, `info()`, `warn()`, `error()` | `ctx.env()`, `ctx.store()`, `ctx.log.debug()` / `info()` / `warn()` / `error()` |
| `auth`, `request.auth` | `ctx.auth` |
| `resolve(name)` | `ctx.resolve(name)` |

Inside templates, `data`, `params`, `asset` and `meta` are still available without the `ctx.` prefix. The other
0.x template globals are gone, including `resolve`, `redirect` and `env`: use `ctx.resolve()`, `ctx.res.redirect()` and
`ctx.env()`.

Test: `grep -rnwE 'request|response|redirect|env|resolve|dbg|echo' pb_pages --include='*.ejs' --include='*.md'`
prints only `ctx.` uses.

### Parameters, query strings and cookies

- Query parameters are no longer mixed into `params`, and nothing is JSON-parsed for you. `ctx.params` holds route
  parameters only; read the query string with `ctx.req.query(name)`, which returns strings.
- Cookies are strings. Pass `{ json: true }` to parse one: `ctx.req.cookie('prefs', { json: true })`.

### Middleware

0.x middleware either returned a value or called `next(extra)`, depending on how many arguments it declared. Pages has
one signature:

```js
module.exports = (ctx, next) => {
  ctx.data.user = ctx.auth
  return next()
}
```

Put shared data on `ctx.data`. 0.x deep-merged each middleware's result into `data`; Pages merges nothing, so set the
keys you need. See [Middleware](middleware.md).

Test: every `+middleware.js` takes `(ctx, next)` and returns `next()` or a response.

### Loaders

`+load.js`, `+get.js`, `+post.js` and friends are replaced by one `.ts` file beside each page (`products.ts` beside
`products.ejs`) that exports `load`, `get`, `post`, `put`, `patch` and `delete`. Returned objects are shallow-assigned
into `ctx.data` (no deep merge). A 0.x loader ran for every page in its folder; a Pages `.ts` belongs to one page. As in
0.x, every handler is optional and a page renders for any method, so templates that check the request method keep
working (`request.method` becomes `ctx.req.method`).

```js
// 0.x: +load.js
module.exports = (api) => ({ products: $app.findAllRecords('products') })

// Pages: products.ts, beside products.ejs
module.exports = {
  load(ctx) {
    return { products: ctx.app.findAllRecords('products') }
  },
}
```

See [Loading Data](loading-data.md).

Test: `find pb_pages -name '+load.js' -o -name '+get.js' -o -name '+post.js' -o -name '+put.js' -o -name '+patch.js' -o -name '+delete.js'`
prints nothing. A `+` name other than `+config`, `+layout`, `+middleware`, `+error` and `+404` is a startup error.

### JSON

0.x sent template output as JSON if it parsed as JSON. Pages never does. Send JSON with `ctx.res.json()`, usually from
an endpoint: a `.ts` file with no template, such as `feeds/latest.ts`. See [Endpoints and JSON](api-routes.md).

### Layouts and slots

| 0.x | Pages |
|---|---|
| `<!-- slot:name -->` comments in the page | `slot('name', () => { %>...<%% })` |
| `slot` and `slots.name` in layouts | `slot()` and `slot('name')` |

See [Layouts and Slots](layouts.md).

Test: `grep -rnE 'slot:|slots\.' pb_pages` prints nothing.

### Output

`echo()` is gone. A template returns its text; anything you want in the output goes through a tag. For streaming, use
`ctx.res.sse()`.

### Flash messages

0.x put the message in a `?__flash=` query parameter with `redirect(path, { message })`. Pages uses a one-time cookie:

```js
return ctx.res.redirect('/account', { flash: 'Saved' })
```

Read it on the next request with `ctx.flash()`. See [flash](ctx/flash.md).

### Assets

`asset()` URLs now carry the first 12 hex characters of the file's SHA-256, not the full hash.

### Configuration and plugins

- `+config.js` still takes plugin package names, which are loaded with `require` as before, but the packages must be
  Pages plugins: the 0.x `pocketpages-plugin-*` packages don't run on Pages. `auth` and `realtime` are built in, EJS and
  Markdown are always on, and Datastar is an [add-on](plugins/datastar.md) you copy into `pb_pages/_private/` and list
  as `'datastar'`. Its API is 0.x's, with `signals()` added alongside `readSignals`. npm plugin package names and EJS
  options are gone.
- `+config.js` must export an object (`module.exports = { ... }`). 0.x's function form, `module.exports = (api) => ({ ... })`, is an error.
- A `package.json` at the app's root still works: bare `require('pkg')` looks in the app folder's `node_modules` after `pb_pages`.
- The auth plugin no longer goes through the JS SDK over HTTP (`api.pb()`). Use `ctx.session.*`, which calls
  PocketBase's auth API in-process. Errors look as they did with the SDK (`e.status`, `e.response`), and MFA code from
  `pocketpages-plugin-auth` 0.3 carries over: the first sign-in throws with `e.response.mfaId`, and the second one
  finishes it. Pages also keeps the `mfaId` in a cookie, so passing `{ mfaId }` to the second call is optional. See
  [MFA](plugins/auth.md#mfa).

See [+config.js](config.md) and [Plugins](plugins/index.md).

### Removed globals

| 0.x | Pages |
|---|---|
| `url()` | `ctx.req.url` |
| `stringify()` | `JSON.stringify` |
| micro-dash | plain JavaScript |
| `pb()` (JS SDK plugin) | `ctx.pb()`, built in: same SDK, no host setting, runs in-process as the signed-in user |

### Routing

A route with fewer segments no longer matches a longer URL. Segment counts must match: `products/[id].ejs` serves
`/products/123` but not `/products/123/reviews`.

### Behavior that changes quietly

These don't fail with an error, so check for them when porting:

- **Cookies are `HttpOnly` by default.** Pass `{ httpOnly: false }` to `ctx.res.cookie` for a cookie your page's JS
  reads. The `pb_auth` cookie stays `HttpOnly`, so `pb.authStore.loadFromCookie(document.cookie)` in the browser no
  longer works.
- **Realtime messages are JSON-encoded.** `ctx.realtime.send(topic, data)` sends `JSON.stringify(data)`, so a string
  (such as an HTML fragment) arrives in quotes: `JSON.parse` it on the client. A `filter` now gets one argument, the
  client, and only narrows clients already subscribed to the topic.
- **`.md`, `.jsx` and `.tsx` files are always pages**, never served as static files.
- **Front matter is plain YAML.** EJS tags inside it aren't run.
- **`require` never leaves `pb_pages`.** To load code from `pb_hooks`, use `require(__hooks + '/lib/x')`.
- **Hook files (`*.pb.js`) go in `pb_hooks`.** In `pb_pages` they're an error and aren't served.

## Done check

1. Delete what 0.x left behind: the boot file in `pb_hooks`, the `pocketpages` and `pocketpages-plugin-*` entries in
   `package.json`, and `node_modules` (reinstall it if other packages remain).

   Test: `grep -rln pocketpages pb_hooks package.json` prints nothing.

2. Run the app locally on a copy of its data. Create a superuser first, or PocketBase opens its installer in your
   browser:

   ```bash
   cp -R pb_data /tmp/pb_data_check
   pocketone superuser upsert admin@example.com password --dir=/tmp/pb_data_check
   pocketone serve --dir=/tmp/pb_data_check --pagesDir=./pb_pages --hooksDir=./pb_hooks --migrationsDir=./pb_migrations --publicDir=./pb_public --dev
   ```

   Test: the log shows no startup errors from Pages (a bad name, a route conflict, a `+config.js` error) or from your
   hooks.

3. Check each of these at `http://127.0.0.1:8090`, and fix any page that answers 404 or 500 or shows an error:

   | Check | How |
   |---|---|
   | Home page | `/` renders inside its layout. |
   | Every page | One request per page file: `find pb_pages \( -name '*.ejs' -o -name '*.ets' -o -name '*.md' \) -not -path '*/_private/*' -not -name '+*'`. |
   | A `[param]` route | Open one with a real id. |
   | Static files and `asset()` URLs | View a page's source and open a CSS file and an image from it. |
   | A form post | Submit one form, then check the record changed in the admin UI at `/_/`. |
   | Sign in and sign out | If the app has accounts: both work, and a signed-in page shows the user. |
   | MFA | If the users collection has MFA on: the first sign-in asks for a second step, and the second method signs in. |
   | Flash messages | A redirect that sets one shows it once. |
   | JSON endpoints | Each answers with `Content-Type: application/json`. |
   | Realtime | If the app sends realtime messages: an open page receives one. |
   | Your own hooks | A route or cron from `pb_hooks` still answers or runs. |

4. Deploy the moved app (`pocketone deploy`, or your host's usual way). On a host that copies an app into a new
   instance, such as PocketHost's Duplicate, make the copy first and run step 3 against it before you send traffic to
   it.
