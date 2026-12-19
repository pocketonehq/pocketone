---
title: "htmx starter"
description: "A realtime demo with [htmx](https://htmx.org/) and the built-in `realtime` plugin."
path: /docs/starters/htmx
section: Kits
nav: "htmx"
---

# htmx starter

Its files are in [`ext/pages/starters/htmx`](https://github.com/pocketonehq/pocketone/tree/main/ext/pages/starters/htmx). See every [starter kit](../../docs/index.md).

![The htmx kit: one message shown on both chat connections, and a live counter](/docs/screenshots/starter-htmx.webp)

A realtime demo with [htmx](https://htmx.org/) and the built-in `realtime` plugin. The chat form posts to `/fragments/chat`, which renders the message with a private partial and broadcasts it on the `chat` topic; two connections on the page receive it over PocketBase realtime (`pocketbase-htmx-ext-sse`). The counter button swaps in the HTML fragment from `/fragments/count`. Fragment routes live in `pb_pages/fragments/`, outside the `(site)` group, so no layout wraps them (`/api/*` belongs to PocketBase).

Templates are `.ets` (EJS whose tags hold TypeScript) and code files (`+config`, `+middleware`, and the `.ts` beside a page or serving an endpoint) are `.ts`; Pages strips the types when it loads them, so there is still no build step.

```bash
pocketone pages create myapp --starter htmx
cd myapp
pocketone superuser upsert you@example.com <password> --dir ./pb_data
pocketone serve --dir ./pb_data
```

Then open http://127.0.0.1:8090.

## Files

```
pb_pages/
  +config.ts                     turns on the realtime plugin
  (site)/+layout.ets, index.ets  the page, in the site layout
  _private/                      the chat message and counter partials
  fragments/chat/                renders a message and broadcasts it
  fragments/count/               the counter fragment
```

Live demo: [pocketpages-htmx.pockethost.io](https://pocketpages-htmx.pockethost.io).
