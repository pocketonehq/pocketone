# Pages changelog

Changes to `ext/pages`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).
Sections named after a PocketOne release are from before extensions had versions of their own.

## Unreleased

## 0.4.1 (2026-12-29)

### Fixed

- [PocketPress](starters/pocketpress/README.md): a link to a page, the home page included, has the page's first picture in its preview on X, Discord and Slack.
- PocketPress's public demo sends pictures as they were uploaded, connects only MCP clients at known addresses, and forgets at each reset which dashboard a login chose.

## 0.4.0 (2026-12-27)

### Upgrading

- In Go, `pages.RegisterCommand` is gone. Register `pages.New` with `extkit.Setup`, then call `clicmdv1.Mount(app, app.RootCmd)` for the `pages` commands.

### Added

- A starter kit, [PocketPress](starters/pocketpress/README.md): a blog and CMS whose admins, editors and authors write in PocketBase's dashboard or [Superdash](../superdash/README.md), and whose readers can comment. Agents can write, edit and publish its posts and pages over [MCP](../mcp/README.md), in Markdown, and other sites can read the published ones as Markdown or HTML. `pocketone pages create myblog --starter pocketpress` makes one.
- Page code can `require()` a `.wasm` file: `require('markdown.wasm').run(text)` runs a WASI program ([WebAssembly](../jsvm/docs/webassembly/index.md)).
- `ctx.pb()` sends uploaded files: `ctx.pb().collection('posts').create({ title, photo: ctx.req.files('photo') })`. A list can have the names of saved files and new files together.
- For extensions: [`pages/v1`](../contracts/pages/v1/README.md) serves another site made of Pages files, joined from folders built into extensions and one in `pb_pages`. [Superdash](../superdash/README.md) uses it.

### Changed

- The `pages` commands are there only while Pages is on.

### Fixed

- `ctx.pb()` calls come from the visitor's IP address whichever proxy header the app trusts. With one such as
  `Fly-Client-IP`, rate limits and the superuser IP list saw the proxy's address.
- Other pages and hooks run while a page waits for `ctx.pb()`. A slow call, such as a long query, held them up.

## 0.3.0 (2026-12-24)

### Upgrading

- `ctx.session` sign-in now goes through PocketBase's own auth API, so its errors are PocketBase's: a wrong password
  throws "Failed to authenticate." (was "Invalid login credentials."). Code that matched on the old messages should
  check `e.status` or `e.response` instead.
- `ctx.session.register` creates the account through PocketBase's create-record API as a guest, so the collection's
  create rule applies. A collection whose create rule is locked (superusers only) now refuses `register` with a 403;
  open the rule to who may sign up, or create the record in your own code and call `ctx.session.signIn(record)`.
- Accounts that need MFA no longer get "pages doesn't support yet": the first sign-in step now throws with
  `e.response.mfaId`, and the page has to offer a second method (see [MFA](docs/plugins/auth.md#mfa)). The auth
  starter does password, then an emailed code.

### Added

- MFA in `ctx.session`, as in PocketBase: the first method throws with `e.response.mfaId` and signs no one in, and a
  second, different method finishes. Pages keeps the pending `mfaId` in a `pb_mfa` cookie, so the second call needs
  nothing extra; `{ mfaId }` overrides it. The auth starter's login asks for an emailed code when the password step
  needs MFA.
- A refused sign-in's error carries PocketBase's answer like the JS SDK's `ClientResponseError`: `e.status`,
  `e.response` and `e.data`.
- `signInWithPassword` takes `identityField`.

### Changed

- Docs: the Overview of Pages (`/docs/pages/overview`) is now part of the Pages page (`/docs/pages`), the Pages group's Overview in the docs sidebar; the minimal starter kit links there.
- `signInWithPassword`, `signInWithOTP`, `register`'s sign-in and `signInWithOAuth2` call PocketBase's own
  `auth-with-*` endpoints in-process instead of checking credentials in pages. PocketBase's auth rate limits,
  new-device alerts and `onRecordAuthWithPasswordRequest` / `onRecordAuthWithOTPRequest` / `onRecordAuthRequest`
  hooks now apply to pages sign-in. Before, a password or OTP sign-in in pages skipped all of them.

## 0.2.2 (2026-12-20)

### Added

- Pages feeds the app's [sitemap.xml](../sitemap-xml/README.md) and [llms.txt](../llms-txt/README.md): every page is
  in `/sitemap.xml` and in a `## Pages` section of `/llms.txt`, with its title. A page opts out with front matter
  `sitemap: false` / `llms: false` or the same `.ts` exports; a `[param]` route lists its URLs with a `sitemap`
  export ([SPEC 7.1](SPEC.md#71-search-engines-and-agents)).
- `+config` takes `private: ['/account']`: path prefixes kept out of the sitemap and llms.txt, closed in
  `/robots.txt` and sent with `X-Robots-Tag: noindex`; and `llmsTxt: false`, which drops the `## Pages` section.
- [Moving from PocketPages 0.x](docs/moving-from-0x.md) covers every npm version, 0.0 to 0.22: how to tell which
  one an app runs, what changes for each, the PocketBase 0.22 hook changes for 0.9 and older, and a check to run before
  going live.

### Fixed

- A panic on one of its background goroutines is logged (`background panic recovered`) instead of stopping the process.
- Editing a module in `pb_pages` (a `_private/*.ts` file a page loads with `require()`) reaches every page without a
  restart. Pages and modules that had already required it kept its old exports until the server restarted; now any
  change in `pb_pages` drops each VM's module cache.

## 0.2.1 (2026-11-27)

### Fixed

- `ctx.realtime.send(topic, data, { filter })` (and Datastar's realtime helpers) no longer fail with a 500 when
  nobody is subscribed to the topic; it sends nothing.
- An array read back with `ctx.store(name)` is a JS array again, so `push` works on it after the first request (it
  failed with `cannot set index 1 on []interface {}`). The Datastar starter's chat broke on a room's second message.

## 0.2.0 (2026-11-24)

### Added

- `ctx.realtime.subscribe(topic, { filter, expand, fields }?)` in the `realtime` plugin: an `async` route listens to
  record changes with `for await` and streams them over `ctx.res.sse()` or as Datastar patches, with no polling. It
  listens as the visitor, so the collection's rules apply as on `/api/realtime`, and ends with the request
  ([Realtime plugin](docs/plugins/realtime.md#listening-to-record-changes)).
- `ctx.res.sse({ keepAlive: 30 })` writes a keep-alive comment every 30 seconds while the handler runs, so proxies
  that close quiet connections keep a waiting stream open ([Server-sent events](docs/ctx/res.md#server-sent-events)).
- Datastar add-on: `ctx.datastar.open()` starts the stream before the first patch, for a route that waits for
  changes, and the add-on's stream sends a keep-alive comment every 30 seconds (`open({ keepAlive: 0 })` turns it
  off). Copy `addons/datastar.js` into `pb_pages/_private/` again to get them.

### Changed

- Routes go by file extension, like PHP: a `.ts` file on a route path runs. `about.ts` beside `about.ets` is that
  page's code (`load` and method handlers); a `.ts` with no template of the same name is an endpoint at its own URL
  (`admin/sample.ts` serves `/admin/sample`). `.js` files and every other file are static, so browser scripts can sit
  anywhere in `pb_pages`; `.d.ts` files are neither served nor run. `+page` and `+api` are gone: `+` now marks only
  framework files (`+middleware`, `+layout`, `+config`, `+error`, `+404`). Two files claiming one URL (`feed.ts` and
  `feed/index.ets`) is a startup error.
- An endpoint's errors are JSON unless the request's `Accept` puts `text/html` first (a browser opening the URL),
  when they're your `+error` page. A page's errors are always pages.

### Upgrading

- Rename each `+page.ts` (or `+page.js`) to the name of the page it serves, as `.ts`: `products/[id]/+page.ts` beside
  `index.ets` becomes `products/[id]/index.ts`. A `+page.ts` that served several pages in its folder is split into one
  `.ts` per page; move code they share into a `_private/` module (`ctx.route.name` checks go away).
- Rename each `+api.ts` (or `+api.js`) to `<folder>.ts` beside its folder (`feeds/rss/+api.ts` becomes
  `feeds/rss.ts`), or to `<folder>/index.ts` when the folder has a `+middleware` that must keep applying to it. Do the
  same for a `+page.ts` in a folder with no template.
- Route code must be `.ts`; plain JavaScript is valid in it. A `.js` file left on a route path is served as source.

### Added

- The `ask` starter kit (`pocketone pages create mydocs --starter ask`): ask your docs a question and get a short
  answer citing the pages it came from, from a folder of Markdown kept in an LLM Search bucket, with the visitor's
  calls under the LLM limits.

### Changed

- An `async` page or route keeps the app free while it waits: other requests are served meanwhile, it may wait up to the app's await time (15 minutes by default) instead of 30 seconds, and it stops when its client goes away. So a `ctx.res.sse()` stream can stay open, fed by a timer or an `.async` call ([Server-sent events](docs/ctx/res.md#server-sent-events)).

### Fixed

- `ctx.realtime.send()` messages reach each subscriber in the order the page sent them.

## 0.1.2 (2026-11-20)

### Fixed

- `ctx.pb()` writes work: `create`, `update` and the other calls with a body threw a `TypeError` from the SDK's
  `FormData` check (fixed in ext/jsvm). Validation and rule failures come back as `ClientResponseError`.
- `require()` inside a handler or any function that runs at request time works on every request, not just the
  first. A module's `require()` used the request that first loaded the module, so from the next request on it
  failed with `require("x"): not found`. It now resolves and loads files on its own.

## 0.1.1 (2026-11-18)

### Added

- TypeScript types for page code, in the app's `types.d.ts`: `pages.Context` (`ctx`), `pages.Handlers`
  (`+page`/`+api`), `pages.Middleware`, `pages.Config`, `pages.PluginFactory` and `pages.Props` for TSX, plus JSX
  element types. Use them with `satisfies` or as annotations and check with `tsc` or your editor; add your own
  `ctx.data` keys by extending `pages.Data`. See the new TypeScript docs page.
- Page code can be async. PocketPages awaits promises from `load`, the method handlers, `+api` handlers and
  `+middleware` (`await next()` included), and allows `await` in EJS templates (`<%- await include(...) %>` for an
  async partial) and in JSX/TSX components, async ones anywhere in the tree. Use the `.async` twin of a Go function
  (`await ctx.app.countRecords.async('orders')`) to wait outside the VM. Sync pages run exactly as before.
- `.ets` templates: EJS whose tags hold TypeScript. Types are stripped by the esbuild built into the binary, never
  checked, and a TypeScript syntax error names the template line. `.ets` works everywhere `.ejs` does (pages,
  layouts, error pages, partials), and an `include` name without an extension tries `.ets` first.
- A `tsx` starter kit, for apps written as TSX components.

### Changed

- The docs, starter kits and example app use TypeScript throughout: `.ts` code and `.ets` templates, with TSX
  as the component alternative (one style per app). A new File types page lists both styles and the plain-JavaScript
  twins (`.js`, `.ejs`, `.jsx`), which keep working unchanged.

### Fixed

- In a `.jsx`/`.tsx` template, an empty slot is now falsy, so `slot('title') || 'fallback'` falls back (it always
  printed the empty slot).
- `ctx.pb()`'s `getFullList` returns the records. It returned them nested in an array (`[[...]]`, or one list per
  batch), so lists rendered blank. Every SDK response is now plain JS data.

## 0.1.0 (2026-11-17)

### Fixed

- A long-running app no longer runs out of JS memory serving pages. Each page request stayed in the VM (its `rt` object and about 55 handles), so after a few thousand renders every page failed with `InternalError: out of memory` until the app restarted. Requests now free what they leave behind when they end.

### Changed

- The PocketPages docs and blog moved from pocketpages.dev into this folder (`site/`, `blog/`) and are now on
  pocketone.dev under [/docs/pages](https://pocketone.dev/docs/pages); the minimal starter links
  there.
- Compiled templates and modules are kept in the `pages.compiled` cache bucket (cache/v1) instead of a map that only grew: memory is capped (32 MiB per app) and old versions are evicted, and on a multisite host instances serving the same files share one compiled copy. Set its caps under `cache.buckets.pages.compiled` in `pocketone.yaml`.

### Upgrading

- Go API: `Pages.RenderTemplate` is gone. Its one user, the OAuth pages, moved to Go templates in ext/templates (templates/v1).

## PocketOne v0.0.1-alpha.6 (2026-11-16)

### Changed

- Runs on `ext/jsvm`. Templates can include each other at most 32 deep (was 64). A page that runs away now fails with the engine's "interrupted" or "out of memory" error.

## PocketOne v0.0.1-alpha.3 (2026-11-16)

### Upgrading

- A `+config.js` must export an object (`module.exports = { ... }`); the 0.x function form is now an error instead of being ignored.
- JS plugins that still use 0.x hooks (`onExtendContextApi`, `onRender`, `onResponse`, `handles`) are now an error that names the v1 hook to use (`extendContext`, `transform`).
- Move any `*.pb.js` / `*.pb.ts` file out of `pb_pages` into `pb_hooks`; in `pb_pages` it's now a startup error and isn't served.

### Changed

- A plugin name in `+config.js` is required first (a `_private/` file or package, such as the Datastar add-on as `'datastar'`), then a built-in.
- A bare `require('pkg')` looks in `_private/` folders first, then `node_modules` in `pb_pages`, then `pb_hooks/node_modules` and the app folder's `node_modules`; a miss lists the folders searched.
- A page renders for any HTTP method, as in 0.x.
- An `Authorization` header login wins over the `pb_auth` cookie, as in 0.x.
- Sign-in refuses accounts that need MFA.
- `pocketone pages create` and every starter README show the `superuser upsert` step before the first `serve`.
- The daisyui starters' Tailwind input is `-app.tailwind.css`, so it isn't served.
- The Datastar add-on follows the Datastar 1.0.5 SDK spec (`viewTransitionSelector`, `namespace`, signals from the query for DELETE) and has 0.x's helpers back.

### Fixed

- A circular `require` no longer crashes the process; it gets the exports built so far, as in Node.
- A new page is served after a build that still has errors, instead of 404 until restart.
- `__dirname` and `__filename` are absolute paths.
- `/.well-known/` is served again (ACME challenges, `security.txt`, app links).
- `include('nav.main')` finds `nav.main.ejs`, and 0.x's `include('/blog/_private/x')` form works.
- A layout that prints `<%- slot %>` shows the page instead of the slot function's source.
- A `+page.js` with no page beside it serves its folder's URL.
- `ctx.res.redirect(location, status)` takes a number and `ctx.res.cookie` takes `expires`.
- EJS templates get `locals`, as in EJS and 0.x.
