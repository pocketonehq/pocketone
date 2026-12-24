---
title: JavaScript Runtime
description: Where page code runs, what it can reach, and using npm packages from pb_pages/node_modules.
---

# JavaScript Runtime

Middleware, handlers, templates and plugins run in PocketBase's JavaScript runtime. It isn't Node.js, but it has many of Node's modules (`fs`, `path`, `crypto`, `http`, `stream`, `zlib`) and web standards such as `fetch`, `URL`, `WebSocket` and streams. The JSVM extension's page has [the full list](/docs/extensions/jsvm#web-standards-and-nodes-modules), and [Web and Node APIs](/docs/quickjs/guides/web-and-node) has examples.

Each request runs as one unit under the app's usual JS limits (execution time, memory). Under a multitenant host, that's the instance's sandbox.

## Talking to the app

Use [`ctx.app`](ctx/app.md), which is `$app`. PocketBase's [JS docs](https://pocketbase.io/docs/js-overview/) cover [database operations](https://pocketbase.io/docs/js-database/) and [record operations](https://pocketbase.io/docs/js-records/):

```ts
const records = ctx.app.findRecordsByFilter(
  'articles',
  'status = {:status} && author = {:author}',
  '-created',
  20,
  0,
  { status: 'pending', author: ctx.auth.id }
)
```

## Can I use my favorite npm package?

Maybe. Page code can `require()` modules by name from `_private/` folders (nearest first), then from `pb_pages/node_modules`, then `pb_hooks/node_modules` and the app folder's `node_modules`, then from the app's usual module paths. A `_private/` file with the same name as a package wins. A `_private/` file or package named like one of Node's modules (`util`, `events`) wins over it too; write `node:util` for Node's. Packages that start a server, open raw network connections, contain native code or need a browser page won't work.

Install packages in the app folder (next to `pb_pages`), not inside `pb_pages`. Every file in `pb_pages` that isn't
private is served, so a `package.json` there would be public:

```bash
cd myapp
npm install some-package
```

```ts
const somePackage = require('some-package')
```

Your own modules go in `_private/` and load with [`ctx.resolve()`](ctx/resolve.md).
