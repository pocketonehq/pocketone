# Pages specification

The contract for `ext/pages`, PocketOne's server-rendered multi-page app extension. The test fixtures
([`fixtures/`](fixtures)), the starter kits and pocketone.dev are written against this document. Where the
implementation and this document disagree, one of them is a bug.

v1 is a clean API. It keeps Pages' ideas (a folder of files that become routes, EJS, layouts, middleware,
private partials) and changes the shapes. Apps written for the npm package (0.x) don't run unchanged; "Changes from
0.x" (section 12) lists every difference.

Code files and templates come in TypeScript (`.ts`, `.ets`, `.tsx`) and plain JavaScript (`.js`, `.ejs`, `.jsx`),
which behave the same apart from types. Samples here use whichever is shortest; the user docs use `.ts` and `.ets`.

## 1. The `pb_pages` folder

Pages live in their own folder next to PocketBase's others:

```
myapp/
  pb_data/  pb_hooks/  pb_migrations/  pb_public/
  pb_pages/
```

- A single app finds it at `pb_pages` next to `pb_data`, or at `--pagesDir` (a relative path resolves against the
  working directory, like `--hooksDir`).
- Serving is automatic: the standard PocketOne binary includes pages, and an app serves its `pb_pages` whenever the folder
  exists (it starts serving if the folder appears later). There is no on/off switch; no folder, no pages.
- Under the multitenant host every instance has its own `pb_pages`.
- If the folder doesn't exist, the extension does nothing for that app.
- Page code can `require()` modules from `pb_pages` (`_private/` folders, then `node_modules`), then from the app's
  usual module paths. The same `require` works in modules, JSX/TSX components and EJS templates:
  - `./x` and `../x` are files in `pb_pages`, relative to the requiring file, never above `pb_pages`. Without an
    extension, `.js`, `.ts`, `.tsx`, `.jsx`, `.json` and `.cjs` are tried, then a folder's `package.json` or `index`.
  - A bare name (`pkg`, `pkg/sub`, `@scope/pkg`) is looked up first in `_private/` folders, from the requiring file's
    folder up to the top of `pb_pages`, the same lookup as `include` (4.2; the extensions above are tried). Then it's
    looked up in the nearest `node_modules` folder, the same way up. A package resolves through its `package.json`: `exports` (a string,
    or conditions, where `require`, then `node`, then `default` are used), else `main`, else `index.js`. With
    `exports`, only what it lists can be required, and no entry may point outside the package.
  - Then `pb_hooks/node_modules`, then the app folder's `node_modules` (the folder that holds `pb_pages`, where 0.x
    sites keep `package.json`).
  - Anything not found that way goes to the app's own module loader. If that fails too, the error lists the folders
    searched.
  - A require cycle (`a` requires `b`, which requires `a`) gets the exports as they are so far, as in Node.
  - `node_modules` is never routed or served, and isn't watched: after changing files in it, change any file in
    `pb_pages` (or restart) to reload.
- Page code runs in the app's JS VM, so PocketBase's JSVM globals (`$app`, `Record`, `$dbx`, `$security`, ...) are
  available, as far as the sandbox allows for untrusted apps.
- Deploying: `pb_pages` is part of an app's code, next to `pb_hooks` and `pb_migrations` (the `deploy` extension
  uploads it the same way).
- Pages' own file access (routes, static files, includes, assets) never leaves `pb_pages`.

### 1.1 Special names

A path segment (file or folder name) starting with one of these characters is never a URL:

| Prefix | Meaning |
|---|---|
| `+` | Framework file: `+config`, `+middleware` (`.js` or `.ts`); `+layout`, `+error`, `+404` (`.ets`, `.ejs`, `.jsx` or `.tsx`). `+middleware` and `+layout`: one of each per folder. `+config`, `+error` and `+404`: only at the top of `pb_pages` (in a subfolder they're an error at startup). Any other `+` name is an error at startup. |
| `_` | Private. `_private/` folders hold partials and modules for `include()` and `ctx.resolve()`. Other `_` names are ignored. |
| `-` | Ignored (drafts, notes). |
| `.` | Ignored (dotfiles), except a top-level `.well-known/`, which is served as static files (ACME challenges, `security.txt`, app links). |

`node_modules/` is never routed. Hook files (`*.pb.js`, `*.pb.ts`) belong in `pb_hooks`: in `pb_pages` they're a
startup error and never served.

### 1.2 Groups

A folder named `(name)` groups files without adding a URL segment: `(marketing)/about.ejs` serves `/about`. Groups can
carry their own `+layout.ejs`, `+middleware.js` and `_private/`.

## 2. Routes

### 2.1 Pages

A **page** is a template file: `.ets`, `.ejs`, `.md`, `.jsx` or `.tsx` (4.1, 4.5).

| File | URL |
|---|---|
| `index.ejs` | `/` |
| `about.ejs` | `/about` |
| `docs/index.md` | `/docs` (and `/docs/`) |
| `docs/routing.md` | `/docs/routing` |
| `products/[id].ejs` | `/products/123`, with `ctx.params.id = "123"` |
| `[org]/[repo]/index.ejs` | `/acme/web`, with `ctx.params = { org: "acme", repo: "web" }` |

- The extension is dropped. `index` maps to its folder.
- `[name]` matches exactly one non-empty segment. A segment may mix text and a parameter only as the whole segment;
  `post-[id].ejs` is an error at startup.
- A URL with a trailing slash matches the same route as without it. Pages never redirect to add or remove one.
- Matching is case-sensitive.

### 2.2 Route code: `.ts` files

A `.ts` file on a route path is that route's code; its extension says it runs, as in PHP.

| File | What it is |
|---|---|
| `about.ts` beside `about.ets` | the page's code (3.2) |
| `feeds/rss.ts` (no template of that name) | an **endpoint** at `/feeds/rss`: its handlers send the whole response (3.3) |
| `index.ts`, `[id].ts` | the folder's URL, a `[param]` route, as for pages |

- Only `.ts` runs. `.js` and every other file is static (2.3), so browser scripts sit anywhere in `pb_pages`.
  `.d.ts` files are neither served nor run.
- An endpoint and a page or static file claiming the same URL is a startup error (`feed.ts` and `feed/index.ets`).
  A `.ts` beside a template of the same name is a pair, not a conflict.

### 2.3 Static files

Every other file is served as-is at its path (groups removed): `assets/app.css` serves `/assets/app.css`. Files that
mustn't be served (build inputs such as a Tailwind source) take a `-` prefix: `assets/-app.tailwind.css`.

- Content type from the extension.
- `ETag` from the content hash; `If-None-Match` answers `304`.
- Fingerprinted URLs (see `ctx.asset`, 6.5) are served with `Cache-Control: public, max-age=31536000, immutable`.

### 2.4 Precedence

1. `/api/...` and `/_/...` are PocketBase's. Pages never see them, and a `pb_pages/api/` folder is an error at
   startup.
2. Among matching routes the most specific wins: compare segment by segment from the left; a literal segment beats a
   `[param]`. So `products/new.ejs` beats `products/[id].ejs` for `/products/new`.
3. A static file and a page can't claim the same URL (startup error).
4. A URL nothing in `pb_pages` matches goes on to `pb_public`, then to PocketBase.
5. If `pb_pages/+404.ejs` exists, a `GET`/`HEAD` that nothing (pages, `pb_public`, PocketBase) answers renders it
   inside the root layout with status `404` (never for `/api/` or `/_/`). The root `+middleware.js` runs first;
   page code can still change the status.

The route table is built when the app starts and rebuilt when anything in `pb_pages` changes. A rebuild never
restarts the app or reloads `pb_hooks`. Startup errors (bad names, conflicts) are logged with the file path; the
previous table keeps serving if there was one.

## 3. Request flow

For a URL that matches a page or an endpoint, one JS call does all of this, in order:

1. **Plugins:** every plugin's `extendContext`, then every plugin's `onRequest` (built-in and custom plugins, in config
   order), so an `onRequest` can use what any plugin added to `ctx`.
2. **Middleware**, root first: every `+middleware.js` from `pb_pages/` down to the route's folder (groups included).
3. **Handlers**: the route's `.ts` (the page's code, or the endpoint): `load`, then the handler for the request method.
4. **Template** (pages only), then **layouts**, innermost first.
5. **Response.**

The call runs under the app's usual JS limits (execution time, memory), as one unit. If any step sends a response
(`ctx.res.redirect`, `json`, `html`, `text`, `file`, `sse`), the later steps are skipped.

**Async.** Middleware, `load`, method handlers, templates and components may be `async` (or return a promise). Each
step waits for the one before it to settle, while the app's event loop runs, so `await` works on the `.async` twin of
any Go function (`await ctx.app.countRecords.async('orders')`) and on any other promise. A rejected promise fails the
request like a thrown error. Sync code never makes a promise, so it runs exactly as it would without this.

### 3.1 Middleware

```js
// pb_pages/admin/+middleware.js
module.exports = (ctx, next) => {
  if (!ctx.auth) return ctx.res.redirect('/login')
  ctx.data.section = 'admin'
  return next()
}
```

- One signature: `(ctx, next)`. Call `next()` to continue; return its result.
- Returning without calling `next()` ends the request. If no response was sent, that's an error (500, and in dev
  the error page names the middleware file).
- Middleware may be async: `await next()` returns once the rest of the request (later middleware, handlers,
  template, layouts) has finished, and throws what it threw, so code after it can act on the outcome. A sync
  middleware that calls `next()` without returning it still has the rest of the request awaited after it.
- Share data through `ctx.data`.

### 3.2 Page code: `<page>.ts`

```js
// pb_pages/products/[id].ts, beside products/[id].ets
module.exports = {
  load(ctx) {
    ctx.data.product = ctx.app.findRecordById('products', ctx.params.id)
  },
  post(ctx) {
    const { qty } = ctx.req.body()
    // ...
    return ctx.res.redirect(`/products/${ctx.params.id}`, { flash: 'Added to cart' })
  },
}
```

- Exports any of `load`, `get`, `post`, `put`, `patch`, `delete`. All are optional: a page renders for any method.
- `load` runs for every method; then the method's handler, if there is one. `HEAD` runs `load` and `get` like
  `GET` (only the body is dropped), so keep side effects in `post`/`put`/`patch`/`delete`.
- A handler may set `ctx.data` fields, or return a plain object, which is shallow-assigned into `ctx.data`
  (`Object.assign`). There is no deep merge.
- Handlers may be async. A returned promise is awaited, and what it settles to is treated as a returned value.
- Each page has its own code file. Code several pages share goes in a `_private/` module or a `+middleware`.
- A method with no handler still renders the page, for every method (like PHP): a template can handle a form itself
  by checking `ctx.req.method`, with no `.ts`.

### 3.3 Endpoints: `<name>.ts`

Same exports as page code. There is no template, so a handler must send a response (`ctx.res.json`, `html`,
`redirect`, `sse`, ...); returning without one is a 500. A method with no handler answers `405`, with an `Allow`
header listing the methods that have handlers (`GET, HEAD` when there's a `get`), in the order
`GET, HEAD, POST, PUT, PATCH, DELETE`. Folder middleware runs; layouts don't. Errors are JSON
(`{ "status": 404, "message": "..." }`) unless the request's `Accept` puts `text/html` first (a browser navigating to
it), when they're pages like any other (`+error.ejs` or the HTML error page).

```js
// pb_pages/feeds/latest.ts
module.exports = {
  get(ctx) {
    const posts = ctx.app.findRecordsByFilter('posts', 'published = true', '-created', 20)
    return ctx.res.json(posts.map((p) => ({ id: p.id, title: p.getString('title') })))
  },
}
```

## 4. Templates

### 4.1 EJS and ETS

`.ets` is EJS whose tags hold TypeScript; `.ejs` is the same with plain JavaScript. An `.ets` template is compiled
like an `.ejs` one, then esbuild (built into the binary) strips the types from the whole compiled function, since one
tag's code (`if (x) {`) is rarely valid on its own. Types are stripped, not checked. A TypeScript syntax error names
the template line (from the nearest line marker before it). Everything below applies to both.

| Tag | Meaning |
|---|---|
| `<% code %>` | Run code, no output |
| `<%= expr %>` | Output, HTML-escaped |
| `<%- expr %>` | Output, raw |
| `<%# comment %>` | Nothing |
| `<%%` | A literal `<%` |
| `-%>` | Also remove the newline right after the tag |
| `<%_` / `_%>` | Also remove whitespace before / after the tag on its line |
| `<script server> code </script>` | Same as `<% code %>` |

- Escaping replaces `&` `<` `>` `"` `'` with `&amp;` `&lt;` `&gt;` `&#34;` `&#39;`. `null` and `undefined` output as an empty string.
- A template is compiled once per content hash and reused.
- **`await`.** A template whose code uses `await` (in any tag) is compiled as an async function, so
  `<% const n = await ctx.app.countRecords.async('orders') %>` works. Including an async partial returns a promise:
  print it with `<%- await include('name') %>`, which makes the including template async too. Printing a promise
  without `await` is an error, not `[object Promise]`. `await slot('name', async () => { %>...<% })` defines a slot
  whose content awaits. Templates without `await` stay plain functions.

**In scope inside a template:** `ctx`, `data` (= `ctx.data`), `params` (= `ctx.params`), `include`, `slot`, `asset`
(= `ctx.asset`), `meta` (= `ctx.meta`), `require` (the same `require` as page code, 1).

A template returns its text. There is no `echo`; anything you want in the output goes through a tag.

### 4.2 Partials: `include`

```ejs
<%- include('nav') %>
<%- include('card', { product }) %>
```

- `include(name, locals?)` renders a template from a `_private/` folder and returns its text. Use `<%-` so its HTML
  isn't escaped.
- Lookup: `_private/` in the current template's folder, then each parent folder up to `pb_pages/`. For a template
  that is itself inside a `_private/` folder, the search starts at the folder containing that `_private/` (so its
  siblings are found first). A name starting with `/` looks only in `pb_pages/_private/`, unless it names a `_private/` folder itself
  (`/_private/card`, `/blog/_private/card`, as in 0.x), which is a path from the top of `pb_pages`. `..` is not allowed.
- `name` may include its extension. The exact name is tried first; then `.ets`, `.ejs`, `.md`, `.jsx` and `.tsx` are
  added, in that order, so a dotted name such as `nav.main` finds `nav.main.ets`.
- The partial sees the same `ctx`, plus `locals` as top-level variables. As in EJS, `locals` is also the whole object,
  so an optional one can be tested without a `ReferenceError`: `<% if (locals.subtitle) { %>`. A page or layout gets an
  empty `locals`.
- Including more than 32 levels deep is an error (recursion guard).

### 4.3 Slots and layouts

`+layout.ejs` files wrap pages. A page's layouts are every `+layout.ejs` from its own folder up to `pb_pages/`,
applied innermost first. A folder may have one layout.

```ejs
<!-- pb_pages/products/[id].ejs -->
<% slot('title', () => { %><%= data.product.getString('name') %><% }) %>
<h1><%= data.product.getString('name') %></h1>
```

```ejs
<!-- pb_pages/+layout.ejs -->
<html>
  <head><title><%- slot('title') || 'My shop' %></title></head>
  <body><%- slot() %></body>
</html>
```

- `slot(name, fn)` defines a named slot: `fn`'s output is captured and nothing is output in place.
- `slot(name)` returns a slot's content (`''` if not defined). `slot()` returns the content being wrapped: the page,
  or the inner layout. `<%- slot %>` (no call, as 0.x layouts wrote it) prints the same thing.
- Named slots defined by the page or by any inner layout are visible to every outer layout. Defining the same name
  again replaces it; inside the new definition's `fn`, `slot(name)` still returns the previous content, so a layout
  can wrap it (`slot('title', () => { %>Docs: <%- slot('title') %><% })`).
- Layouts are skipped when the response isn't HTML (a handler set another `Content-Type`) or after
  `ctx.res.layout(false)`.
- A page with an inner extension gets that type: `robots.txt.ejs` serves `/robots.txt` as `text/plain` and
  `feed.xml.ejs` serves `/feed.xml` as XML, so layouts are skipped. `.html` (or no inner extension) is HTML. Page
  code can still set another `Content-Type`.

### 4.4 Markdown pages

A `.md` page is EJS first, then Markdown (CommonMark + GFM tables, strikethrough, task lists, autolinks).

- Front matter between `---` lines at the top is YAML, removed before EJS runs. Each top-level key is passed to
  `ctx.meta(key, value)`, for pages and for included `.md` partials.
- Headings get `id`s: lowercased, characters other than `a-z 0-9 - _ space` removed, spaces to `-`; a repeated id
  gets `-1`, `-2`, ... appended.
- Fenced code blocks render as `<pre><code class="language-<lang>">`. Raw HTML passes through unchanged.
- Relative image paths go through `ctx.asset`.
- A `.md` partial is rendered (EJS, then Markdown) on its own and inserted as HTML; Markdown never runs twice on the
  same text. Leave blank lines around an `include` in Markdown so the HTML stays a block.

### 4.5 JSX and TSX

`.jsx` and `.tsx` files are templates too: pages, layouts (`+layout.tsx`), `+error`/`+404`, and partials in
`_private/`. They're compiled when first used by esbuild, which is built into the binary (no Node, no build step), and
cached by content like EJS. TypeScript types are stripped, not checked. TSX is the component style; the docs use
ETS (4.1) and treat TSX as the alternative, one style per app.

```tsx
// pb_pages/products/[id].tsx
import Price from './_private/Price'

export default function Product({ data, slot }: pages.Props) {
  slot('title', data.product.getString('name'))
  return (
    <article class="product">
      <h1>{data.product.getString('name')}</h1>
      <Price cents={data.product.getInt('price')} />
    </article>
  )
}
```

- The file's default export is a component: a function from props to markup. Props: `ctx`, `data`, `params`,
  `meta`, `asset`, `include`, `slot`, `children`, plus an `include`'s locals.
- JSX renders straight to HTML on the server. There's no virtual DOM, no hydration, no client-side React. Event
  handler props (functions) are dropped; use plain attributes (`onclick="..."`, `hx-get`, `data-on:click`).
- Text and attribute values are escaped. `dangerouslySetInnerHTML={{ __html }}` inserts raw HTML. `class` and
  `className` both work, as do `for` and `htmlFor`. `style` takes a string or an object (`{ marginTop: 4 }` →
  `margin-top:4`). `true` renders a bare attribute; `false`, `null` and `undefined` leave it out.
- `<html>` renders with `<!doctype html>` in front of it (JSX can't write a doctype).
- In a layout, `children` is the inner content. `slot(name)` reads a named slot, `slot(name, content)` sets one
  (content is JSX or a string), `slot()` is the same as `children`.
- `include(name, locals)` returns the partial's HTML, ready to put in JSX. An EJS/ETS template can `include` a
  `.jsx`/`.tsx` partial: its locals become props.
- Components are ordinary modules: `import Card from './_private/Card'` (resolved like `require`, 3.2). Partials
  are looked up with extensions in this order: `.ets`, `.ejs`, `.md`, `.jsx`, `.tsx`.
- **Async components.** Any component may be `async`, the file's default export included. The render waits for it
  wherever it sits in the tree; sibling async components run concurrently. `include()` of an async partial and
  `slot(name, content)` with async content work the same way, and a layout reads the slot once it has settled.

**TypeScript modules.** Route code (`.ts`), `+middleware.ts`, `+config.ts` and any `.ts` file reached by
`require`/`import` work like their `.js` versions. A module whose only export is `export default` behaves like
`module.exports = ...`.

**Types.** The extension adds its declarations to the app's `types.d.ts` (the JS engine's `TypeScript()` hook): a
`pages` namespace (`Context`, `Handlers`, `Middleware`, `Config`, `PluginFactory`, `Props`) and a permissive `JSX`
namespace. They add no globals. `pages.Data` and `pages.Context` are interfaces an app may extend.

## 5. Responses

| Situation | Response |
|---|---|
| A handler or middleware sent one | That one |
| Page rendered | `200 text/html; charset=utf-8` (or the status set with `ctx.res.status`) |
| `HEAD` | As `GET`, without a body |
| No handler for the method | Page: rendered as usual. Endpoint: `405` + `Allow` |
| Error thrown | `500` (see 8) |

JSON is only sent through `ctx.res.json` (and an endpoint's errors). Template output is never parsed as JSON.

## 6. The `ctx` object

One object per request, passed to middleware, handlers, templates and plugins.

### 6.1 `ctx.req`

| Member | |
|---|---|
| `method` | `"GET"`, `"POST"`, ... |
| `url` | `{ href, origin, pathname, search }` |
| `query(name)` | First value of a query parameter as a string, or `undefined` |
| `query(name, { all: true })` | Every value, as an array of strings |
| `query()` | `{ name: firstValue }` for every parameter |
| `header(name)` | Request header, `''` if absent |
| `cookie(name)` | Cookie value as a string, or `undefined` |
| `cookie(name, { json: true })` | Cookie parsed as JSON (`undefined` if absent or not JSON) |
| `cookies()` | `{ name: value }`, strings |
| `body()` | Parsed body: JSON object, or form fields (`application/x-www-form-urlencoded`, `multipart/form-data`) as `{ name: value }` (repeated names as arrays) |
| `files(name)` | Uploaded files for a multipart field, as PocketBase `*filesystem.File` values ready for a record field |
| `ip` | Client IP as PocketBase resolves it (trusted proxy settings apply) |
| `event` | The underlying PocketBase `RequestEvent`, for anything not covered here |

Query values and cookies are strings unless you ask for JSON. Nothing is parsed for you.

### 6.2 `ctx.res`

| Member | |
|---|---|
| `status(code)` | Status for the rendered page. Returns `ctx.res`. |
| `header(name, value)` | Set a response header; returns `ctx.res`. `header(name)` reads it back. |
| `cookie(name, value, options?)` | Set a cookie. Non-string values are `JSON.stringify`'d; the value is then percent-encoded (`encodeURIComponent`), and `ctx.req.cookie` decodes it. Defaults: `path=/`, `HttpOnly`, `SameSite=Lax`, `Secure` when the request is HTTPS. Options: `path`, `domain`, `maxAge` (seconds), `expires` (a `Date`, milliseconds since the epoch, or a date string; with `maxAge` too, browsers use `maxAge`), `httpOnly`, `secure`, `sameSite`. |
| `clearCookie(name, options?)` | Expire a cookie (same `path`/`domain` as when set). |
| `redirect(location, { status = 302, flash }?)` or `redirect(location, status)` | Send a redirect. `status` must be a 3xx code. `flash` sets a one-time message (6.4). |
| `json(data)` / `json(status, data)` | Send JSON. |
| `html(html)` / `html(status, html)` | Send HTML as-is (no layouts). |
| `text(text)` / `text(status, text)` | Send plain text. |
| `file(path)` | Send a file from `pb_pages` (path relative to `pb_pages`). |
| `sse({ keepAlive }?)` | Start a `text/event-stream` response; returns `{ send(event, data, { id, retry }?), comment(text), close() }`. With `keepAlive` (seconds), a `: keep-alive` comment is written that often until the handler is done. |
| `layout(false)` | Render this page without layouts (e.g. an HTML fragment for htmx). |
| `sent` | `true` once a response has been sent. |

### 6.3 Data and routing

| Member | |
|---|---|
| `ctx.data` | Plain object shared by middleware, handlers and templates. Starts as `{}`. |
| `ctx.params` | Route parameters, strings. Never includes query parameters. |
| `ctx.route` | `{ path, name, file }`: the URL pattern without groups (`/products/[id]`, `/docs` for `docs/index.md`), the file name without extension (`[id]`, `index`) and the file relative to `pb_pages`, groups included. |

### 6.4 Flash messages

- `ctx.res.redirect(path, { flash: 'Saved' })` stores the message as JSON in a cookie (`pp_flash`, encoded like any
  cookie, `HttpOnly`, `Max-Age=300`).
- `ctx.flash()` on the next request returns it and clears it (`Max-Age=0`). It returns `undefined` when there is
  none. Calling it again in the same request returns the same value.
- A flash can be any JSON value.

### 6.5 Helpers

| Member | |
|---|---|
| `ctx.auth` | The authenticated record, or `null`. Set by PocketBase's own auth (an `Authorization` header) or by the `auth` plugin's cookie. |
| `ctx.app` | The app (`$app`): records, collections, settings. |
| `ctx.pb()` | A PocketBase JS SDK client (the bundled synchronous build) acting as the signed-in user (`ctx.auth`), or as a guest. Its requests go to the app's own API in-process (no network), so collection API rules, `expand` and field visibility apply exactly as for a browser. API errors throw the SDK's `ClientResponseError` (`e.status`, `e.response`). A value in the body can be an uploaded file or files (`ctx.req.files('photo')`). Only `/api/` routes. |
| `ctx.env(name)` | Environment variable, `''` if unset (the app's environment; under the sandbox, the instance's). |
| `ctx.log` | `debug`, `info`, `warn`, `error`: to the app's log. `debug` only shows in dev. |
| `ctx.meta(key, value?)` | Per-request key/value store for page metadata (title, description). Set with two arguments, read with one. |
| `ctx.asset(path)` | URL for a static file in `pb_pages`, with its content hash: `asset('app.css')` → `/assets/app.3f9a1c2b7d4e.css`. Relative paths resolve from the current file's folder; `/`-paths from `pb_pages`. A path that isn't a file in `pb_pages` is returned unchanged. |
| `ctx.include(name, locals?)` | Render a `_private/` partial from JS (handlers, middleware, plugins) and get its text; same lookup as the template `include`, from the route's folder. |
| `ctx.resolve(name, { mode }?)` | Load a module from `_private/`, looked up from the route's folder up (like `ctx.include`; wherever it's called from); without an extension, the name, then `.js`, `.ts` and `.json` are tried. Modes: `require` (default, the module's exports), `raw` (file text), `script` (text wrapped in `<script>`), `style` (wrapped in `<style>`). |
| `ctx.pagesDir` | The absolute path of this app's `pb_pages` folder, e.g. for listing files with `$os.readDir`. Read-only. |
| `ctx.store(name, value?)` | The app's in-memory store (`$app.store()`): set with two arguments, read with one. |
| `ctx.dev` | `true` in dev mode. |

Fingerprinted asset names carry the first 12 hex characters of the file's SHA-256: `name.<hash>.ext`.

## 7. Configuration: `+config.js`

```js
// pb_pages/+config.js
module.exports = {
  plugins: ['auth', 'realtime', 'datastar'],
  debug: false,
}
```

| Key | Default | |
|---|---|---|
| `plugins` | `[]` | Module names, built-in names (`auth`, `realtime`), or custom plugin factories such as add-ons (9). Templates and Markdown are always on. |
| `debug` | `false` | Detailed error pages and `ctx.log.debug` output even outside dev mode. |
| `private` | `[]` | Path prefixes kept out of search (7.1): `['/account', '/admin/']`. Must be an array of strings. |
| `llmsTxt` | `true` | `false` leaves the `## Pages` section out of `/llms.txt` (7.1). Must be a boolean. |

A string in `plugins` is a module name, required from `+config.js` (1): a `_private/` file (`'datastar'` finds
`_private/datastar.js`), a package in `node_modules` (`'my-plugin'`) or a path (`'./plugins/my-plugin.js'`). Its export, or its `default` export, must be a
plugin factory (9.2). Only when no module by that name is found is the string a built-in (9.1), so a
`_private/auth.js` or a package named `auth` would replace the built-in `auth`. To skip that order and load one exact
file, list `require('./path')` instead of the name: a `./` path is never looked up in `_private/` or `node_modules`. A module that is found but fails to load is an error; it never falls back to
the built-in.

`+config.js` runs on each page request, so these aren't caught at startup: unknown keys, names that are neither a
module nor a built-in, or a plugin listed twice make every page answer with an error (a 500; dev mode shows the
reason on the page), and the reason goes to the log.

### 7.1 Search engines and agents

Pages tells the app's crawler files about its pages, read outside any request (each module loads into the same
per-VM cache a page request uses) and rebuilt when `pb_pages` changes:

- **sitemap.xml** (sitemapxml/v1). Every page route (not endpoints, not routes whose content type isn't HTML) is
  listed, with front matter `updated` as its `lastmod`. A `[param]` route is listed only through its `.ts` code's
  `sitemap` export: a function, called with `{ app, origin }` (may be `async`), returning `{ params, lastmod? }`
  objects (filled into the route's segments, URL-escaped) or plain paths.
- **llms.txt** (llmstxt/v1). A `## Pages` section: `- [Title](url)` per static page. The title is front matter
  `title`, else the first `# ` heading (Markdown) or the `<title>` or `<h1>` text when it's plain (no `<%`, no
  braces), else the path.
- **robots.txt** (robotstxt/v1). Every `private` prefix is a private path: `Disallow`, `X-Robots-Tag: noindex`, and
  left out of the sitemap and llms.txt (as are private paths from Settings and `pb_hooks`).

A page opts out with Markdown front matter `sitemap: false` / `llms: false`, or the same names exported from its `.ts`
code (`export const sitemap = false`). `llmsTxt: false` in `+config.js` drops the whole section. A `sitemap`
function that throws or returns something else leaves its URLs out and logs why.

## 8. Errors

- Anything thrown in middleware, a handler or a template becomes a `500`.
- **Dev mode or `debug: true`:** an HTML error page with the message, the file and line (template lines map to the
  `.ets`/`.ejs`/`.md` source), and the stack trimmed to `pb_pages`-relative paths.
- **Otherwise:** a plain "Something went wrong" page. The full error always goes to the app's log.
- `throw ctx.httpError(status, message)` sends that status (e.g. `404`, `403`) with a plain page showing `message`.
  From an endpoint it's JSON, unless the request asks for HTML first: `{ "status": 404, "message": "..." }`.
- A custom error page: `pb_pages/+error.ejs` renders for every `ctx.httpError` and every 500 outside dev mode, with
  `ctx.error = { status, message }`, inside the root layout.

## 9. Plugins

### 9.1 Built-in

Turned on by name in `+config.js` when no module by that name is found (7).

**`auth`:** cookie sessions on PocketBase auth. The sign-in methods (password, OTP, OAuth2, `register`'s sign-in) go
through PocketBase's own `auth-with-*` endpoints in-process, through the router `ctx.pb()` uses, so MFA, the auth
rate limits, auth alerts and `onRecordAuth*Request` hooks behave as for any PocketBase client; pages keeps the token
PocketBase returns.
- Every request: reads the `pb_auth` cookie, validates the token, sets `ctx.auth` (or clears a bad cookie).
- The cookie holds `{ token, record }` as JSON (the JS SDK's cookie format), `HttpOnly`, `SameSite=Lax`, `Secure` on
  HTTPS, lasting as long as the collection's auth token.
- `identity` arguments accept any of the collection's identity fields (email by default).
- A refused sign-in throws an Error with PocketBase's answer, as the JS SDK's `ClientResponseError`: `status`,
  `response` (the JSON body) and `data` (the same object).
- **MFA,** as PocketBase decides it (the collection has MFA on and its MFA rule matches the record): the first method
  throws with `e.response.mfaId` and signs no one in; a second, different method with that `mfaId` finishes. Pages
  keeps the pending `mfaId` in the `pb_mfa` cookie (`{ mfaId, collection }`, `HttpOnly`, for the collection's MFA
  duration; `SameSite=None` on HTTPS, like the OAuth2 state cookie) and sends it with the collection's next sign-in;
  an `mfaId` option wins. A cookie whose MFA session is gone is dropped. When PocketBase refuses the remembered
  `mfaId` (another account's, or the same method again), the cookie is dropped and a password sign-in is retried as
  a new first step; an OTP or OAuth2 sign-in, whose code works once, throws. A successful sign-in and `signOut()`
  clear the cookie. `signInAnonymously` makes a new account with no second method, so it's refused where MFA applies
  to it (and leaves no record). `ctx.session.signIn(record)` signs in a record the app authenticated itself, with
  none of PocketBase's checks.
- `ctx.session.authMethods({ collection })` → `{ password: { enabled, identityFields }, otp: { enabled }, mfa:
  { enabled }, oauth2: { enabled, providers: [{ name, displayName }] } }`, as PocketBase's auth-methods API.
- `ctx.session.register(email, password, { collection = 'users', data, verify = true, signIn = true })`: creates the
  record through PocketBase's create-record API as a guest (the create rule and record hooks apply); sends the
  verification email when `verify`; signs in with the password when `signIn` (by email, or the collection's first
  identity field when email isn't one).
- `ctx.session.signInWithPassword(identity, password, { collection, identityField, mfaId })`
- `ctx.session.requestOTP(email, { collection, create = false })` → `otpId`. Always returns an id (unknown emails
  get one that never validates, as PocketBase does); with `create: true` a missing record is created first.
- `ctx.session.signInWithOTP(otpId, code, { collection, mfaId })`
- `ctx.session.signInAnonymously({ collection })`
- `ctx.session.requestOAuth2(provider, { collection, redirectPath = '/auth/oauth/confirm', redirect = true })`:
  stores state in a cookie and returns the provider's URL; with `redirect` it also sends the redirect
  (`ctx.res.sent`). `redirectPath` must be a path on this site. PKCE is used when the provider supports it.
- `ctx.session.signInWithOAuth2(state, code, { createData, mfaId }?)`: completes it on the redirect path (the state cookie
  carries the provider, collection and PKCE verifier; it lasts 10 minutes and works once). The sign-in runs through
  PocketBase's own `auth-with-oauth2` endpoint in-process, so sign-up, account linking (to the signed-in account,
  if any), the anti-hijacking checks and `onRecordAuthWithOAuth2Request` hooks behave as in PocketBase. `createData`
  is extra data for a new record. Returns `{ token, record, meta }` (`meta` is PocketBase's OAuth2 meta, with
  `isNew`).
- Apple answers with a POST, so read `state` and `code` from `ctx.req.body()` there. On HTTPS the state cookie is
  `SameSite=None` so it survives that cross-site POST.
- `ctx.session.signIn(record)`: set the cookie for a record you authenticated yourself.
- `ctx.session.signOut()`
- Email flows, with PocketBase's own checks and mail templates: `requestVerification(email, { collection })`,
  `confirmVerification(token)`, `requestPasswordReset(email, { collection })`,
  `confirmPasswordReset(token, password, passwordConfirm)`, `requestEmailChange(newEmail)` (needs `ctx.auth`),
  `confirmEmailChange(token, password)`. Request methods never reveal whether an email exists.
- Every sign-in method sets `ctx.auth` for the rest of the request and returns `{ token, record }`.

**`realtime`:** PocketBase realtime from page code.
- `ctx.realtime.send(topic, data, { filter }?)` sends to every client subscribed to `topic` (the filter only narrows
  that set). `data` is always
  JSON-encoded (a string arrives as a JSON string, as PocketBase's own messages do).
- `filter(client)` returns `true` to include a client. `client` is PocketBase's realtime client: `id()`,
  `get(key)`, `set(key, value)`, `hasSubscription(topic)`.
- `ctx.realtime.client(id)` returns one client by id, or `null`.
- `ctx.realtime.subscribe(topic, { filter, expand, fields }?)` registers a realtime client for the request, with the
  visitor's auth, so PocketBase's realtime broadcast applies the collection's rules, filter, expand and fields as on
  `/api/realtime`. It returns an async iterator (and `close()`): record topics give `{ action, record }`, others the
  data sent. Each `next()` waits as an async Go call, off the VM's loop. The client is unregistered when the request
  ends (client gone, handler returned, await time passed) or on `close()`/`break`. Up to 64 unread messages queue;
  one more ends the subscription and the next `next()` throws.
- Sending never waits for slow clients: each message is handed to the client's queue in the background.

### 9.2 Custom plugins

A custom plugin is a factory that returns hooks:

```js
module.exports = (config) => ({
  name: 'my-plugin',
  onRequest(ctx) {},                       // before middleware
  extendContext(ctx) { ctx.hello = () => 'hi' },
  transform({ html, ctx, file }) { return html },     // after each page or layout renders (not partials)
})
```

- `config` is the plugin's entry in `+config.js` when it's an object (`{ factory, ...options }`), else `{}`.
- `name` is required and unique.
- 0.x hook names (`onExtendContextApi`, `onRender`, `onResponse`, `handles`) are an error that names the v1 hook to
  use.
- There's no hook for treating other kinds of files as pages: a page's inner extension already does that
  (`robots.txt.ejs` serves `/robots.txt` as `text/plain`, 4.5).
- Hooks run in config order. Every hook is optional.
- Custom plugins run with the same permissions as the rest of the app's code (sandboxed in a multitenant host).

### 9.3 Add-ons

Plugins for third-party libraries ship as JS files in `ext/pages/addons/`, not built into `ext/pages`. Copy one into
`pb_pages/_private/` and list it in `+config.js` by name (`'datastar'`).

**`datastar.js`** ([Datastar](https://data-star.dev)) adds `ctx.datastar`:
- `ctx.datastar.scripts({ spa: { scope, selector }, realtime }?)` returns the script tags (`spa` turns on
  client-side navigation for links under `scope`, swapping `selector`). With `realtime: true` the page subscribes to
  the `datastar` realtime topic and sets a `$clientId` signal to its realtime client id.
- `ctx.datastar.patchElements(html, { selector, mode }?)`, `ctx.datastar.patchSignals(signals, { onlyIfMissing }?)`
  (`signals` is an object), `ctx.datastar.executeScript(js)` send SSE events on the current response. The first one
  starts the stream (`ctx.res.sent` becomes `true`); later steps still run, but their output isn't sent and the
  automatic patch below doesn't happen. The stream closes when the request ends. It sends a keep-alive comment every
  30 seconds. `ctx.datastar.open({ keepAlive }?)` starts it before any patch (`keepAlive` in seconds, `0` for none).
- `ctx.datastar.signals()` returns the request's signals as an object (from the `datastar` query parameter on
  `GET`, the JSON body otherwise). `readSignals(target)` (or 0.x's `readSignals(request, target)`) merges them into
  `target` and returns it.
- Script helpers, each an `executeScript` (options `{ eventId, retryDuration, autoRemove = true, attributes }`;
  `autoRemove` adds `data-effect="el.remove()"` so the script tag removes itself, `attributes` is a list of extra
  attribute strings such as `'type="module"'`): `consoleLog(msg)`, `consoleError(err)`, `redirect(url)` (a full
  page load), `dispatchCustomEvent(name, detail, { selector, bubbles, cancelable, composed, eventId, retryDuration
  }?)` (on `document` by default), `replaceURL(url)` (`history.replaceState`) and `prefetch(urls)` (a
  `speculationrules` script that stays in the page).
- `mode` is one of `outer` (default), `inner`, `replace`, `prepend`, `append`, `before`, `after`, `remove`.
- When a request has `Datastar-Request: true`, the rendered page (without layouts) is sent as a `patchElements`
  event, into `Datastar-Selector` if given.
- `ctx.datastar.realtime.patchElements(html, options?, { filter }?)`, `.patchSignals(signals, options?, { filter }?)`
  and `.executeScript(js, { filter }?)` send the same events to `datastar` realtime subscribers (needs `realtime`).

## 10. Dev mode

On when the app runs in dev mode (`--dev`) or `+config.js` sets `debug: true`:
- detailed error pages (8);
- `ctx.log.debug` output;
- template cache keyed by content hash, so edits show on the next request (the route table is rebuilt on any file
  change in every mode).

## 11. Starter kits

`pocketone pages create <name> [--starter <kit>]` creates the folder `<name>` (it must not exist) and copies the
whole kit into it. Run it with `cd <name> && pocketone serve --dir ./pb_data` (`pocketone` keeps `pb_data` next to its
executable by default; `pb_pages` and `pb_migrations` are found next to `pb_data`). `pocketone pages starters` lists
the kits. Kits: `minimal` (default), `mvp`, `htmx`,
`daisyui`, `daisyui-docs`, `datastar`, `auth`. The command needs a build that includes `ext/pages`. It copies
`pb_pages/` plus anything beside it (`pb_migrations/`, `README.md`, a `package.json` for CSS tooling). Kits ship
inside `ext/pages` (`starters/`).

## 12. Changes from 0.x (npm PocketPages)

| 0.x | v1 |
|---|---|
| `pb_hooks/pages/`, booted by `require('pocketpages')` in a `.pb.js` | `pb_pages/`, no boot file, no npm install |
| `api` object, re-spread into each call | `ctx` with `req`, `res`, `data`, `params`, `route`, helpers |
| Query parameters mixed into `params`, JSON-parsed | `ctx.params` is route parameters only; `ctx.req.query()` returns strings |
| Cookies JSON-parsed on read | Strings; `{ json: true }` to parse |
| Middleware: return a value, or call `next(extra)`, chosen by arity | `(ctx, next)`, data on `ctx.data` |
| `+load.js`, `+get.js`, `+post.js`, ... per folder, results deep-merged | One `.ts` per page exporting `load`, `get`, `post`, ...; returned objects shallow-assigned |
| `+config.js` may export `(api) => ({...})` | It must export an object; a function is an error |
| Template output that parses as JSON is sent as JSON | Only `ctx.res.json` or an endpoint's errors |
| `<!-- slot:name -->` comments; layouts read `slot` / `slots` | `slot(name, fn)` to define, `slot(name)` / `slot()` to read |
| `echo()` writes during render | Templates return text; streaming only through `ctx.res.sse()` |
| `redirect(path, { message })` puts the flash in `?__flash=` | `ctx.res.redirect(path, { flash })`, one-time cookie, `ctx.flash()` |
| `asset()` fingerprint: full SHA-256 | First 12 hex characters |
| `+config.js` plugins: npm package names, EJS options | A name is required first (a `_private/` file or package), then a built-in; or a JS factory. EJS and Markdown always on |
| Plugin hooks `onRequest({ request, response })`, `onExtendContextApi`, `onRender`, `onResponse`, `handles` | `extendContext(ctx)`, `onRequest(ctx)`, `transform`; a 0.x hook name is an error |
| `*.pb.js` beside pages in `pb_hooks/pages/` | Hook files stay in `pb_hooks`; in `pb_pages` they're a startup error |
| `require('../lib/x')` could reach `pb_hooks` from the pages folder | `require` never leaves `pb_pages`; use `require(__hooks + '/lib/x')` |
| Cookies (and `pb_auth`) readable by browser JS | `HttpOnly` by default; pass `{ httpOnly: false }` for a cookie the page's JS reads. `pb_auth` stays `HttpOnly`, so `pb.authStore.loadFromCookie(document.cookie)` no longer works |
| Realtime `send(topic, message)` sent the message as is; `filter(clientId, client, topic, message)` replaced the subscription check | The data is JSON-encoded (a string arrives quoted: `JSON.parse` it); `filter(client)` narrows clients that are subscribed to the topic |
| `.md`, `.jsx`, `.tsx` were static files unless a plugin handled them | Always pages |
| EJS ran over the whole `.md` file, front matter included | Front matter is plain YAML, read before EJS runs |
| auth plugin through the JS SDK over HTTP (`api.pb()`) | `ctx.session.*`, direct app calls |
| `url()`, `stringify()`, micro-dash globals | Removed: use `ctx.req.url`, `JSON.stringify`, plain JS |
| `pb()` (js-sdk plugin over HTTP to `localhost:8090`) | `ctx.pb()`: same SDK, built in, in-process, as the signed-in user |
| Route with fewer segments could match a longer URL | Segment counts must match |
| `create-pocketpages` | `pocketone pages create <name> [--starter <kit>]` |
