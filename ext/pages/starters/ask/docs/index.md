---
title: "Ask starter"
description: "Ask your docs a question and get a short answer with links to the pages it came from."
path: /docs/starters/ask
section: Kits
nav: "Ask"
---

# Ask starter

Its files are in [`ext/pages/starters/ask`](https://github.com/pocketonehq/pocketone/tree/main/ext/pages/starters/ask). See every [starter kit](../../docs/index.md).

![The ask kit: a question box over the docs](/docs/screenshots/starter-ask.webp)

![A sample docs page in the ask kit](/docs/screenshots/starter-ask-docs.webp)

Ask your docs a question and get a short answer with links to the pages it came from. The docs are Markdown files in
`pb_pages/docs/`, served as pages and kept in an [LLM Search](https://pocketone.dev/docs/extensions/llm/guides/search)
bucket that's read again whenever they change. Each answer is one model call, counted for the visitor, so the limits in
Settings → AI → Limits keep a public copy from running up a bill.

```bash
pocketone pages create mydocs --starter ask
cd mydocs
pocketone superuser upsert you@example.com <password> --dir ./pb_data
pocketone serve --dir ./pb_data
```

Then, in the dashboard (http://127.0.0.1:8090/_/):

1. **Settings → AI → Providers:** add a provider with chat and embedding models (Vultr has both).
2. **Settings → AI → Limits:** press **Allow guests** and set a limit for all guests together, such as $1 a day. Answers to
   visitors who aren't signed in are refused until there is one.
3. Open http://127.0.0.1:8090 and ask something. The first question after a start waits a moment while the docs are
   embedded; **AI → Search** in the dashboard shows the `docs` bucket and its progress.

Make it yours:

- Replace the pages in `pb_pages/docs/` with your own. Every `.md` file there is a page and part of what answers draw on.
- `pb_pages/_private/ask.ts` holds the model (`ASK_MODEL` overrides it), the instructions the model gets, and how many
  passages it reads.
- To answer from another site instead of local files, swap `addFolder` for `addURL` with that site's pages.

## Files

```
pb_pages/
  +layout.ets                    the page shell (MVP.css), with links to Ask and Docs
  index.ets                      the question form and the answer, written on the server (/?q=...)
  _private/ask.ts                the docs bucket, the search and the model call
  docs/                          your docs as Markdown pages: what answers draw on
```
