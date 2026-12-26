# LLM changelog

Changes to `ext/llm`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Added

- AI pages in [Superdash](../superdash/README.md): **AI → Usage**, and **Providers**, **Models** and **Limits** in **Settings → AI**. They replace **Settings → Extensions → LLM** in PocketBase's dashboard, which is gone. **Limits** shows what's left of a limit as well as what's used.
- **AI → Usage** draws what was spent, the calls or the tokens for each day or month, and opens any call to show everything the ledger has on it.
- Each model in **Settings → AI → Models** has a page with the name to use in calls, its prices, context and languages.

### Removed

- `window.pocketone.llm`, the model drop-down and browser for screens of PocketBase's dashboard.

## 0.2.0 (2026-12-24)

### Upgrading

- LLM's settings moved in the dashboard, from **Settings → System** to **Settings → Extensions → LLM**. Update bookmarks: the old address, `#/settings/llm`, is gone.
- `$llm.<kind>.modelsAsync()` and the `models` operations no longer fail when no provider can be reached. They return an empty list, with each provider and its error in `failed`. If your code caught that error, check `failed` instead. On dashboard screens, `window.pocketone.llm.models()` returns an empty list too; `llm.list()` returns `{ models, failed }`.
- The cron job `__llmLedgerPrune__` is now `__p1_ext_llm_ledger_prune__`. If a script of yours runs it by name, use the new name.

### Added

- A **Usage** tab in **Settings → Extensions → LLM**: dollars spent, calls and refused calls over a period from today to the last 12 months, a bar for each day or month, totals by model, kind, person or day, and the latest calls ([Spend and the ledger](docs/guides/spend.md#in-the-dashboard)).
- Every `models` operation, and `$llm.<kind>.modelsAsync()`, also returns `setupUrl`: the dashboard page where providers are added, to link to when the list is empty. `failed` names the providers that couldn't be asked, and why. Before, a provider that failed while others worked was left out with no sign of it. The **Models** tab and the dashboard's model drop-down show it too.

### Changed

- **Settings → Extensions → LLM** has a new layout, with a tab each for **Usage**, **Providers**, **Models** and **Limits**. Limits are grouped by who they're for (the whole app, signed-in users, guests). Each limit reads as a sentence, and one on the whole app or all guests together shows how much of it is used. Providers and limits are added and edited in a dialog that saves by itself, so there's no **Save changes** button.
- The Guests row says when guest calls are off, and **Allow guests** adds the limit that turns them on.

### Fixed

- `$llm.fromRecord` no longer holds up the app's other JS while it reads the file, from S3 for example.

## 0.1.1 (2026-12-20)

### Added

- A default Access row: every account holds `llm:usage`, so it can read its own usage and what's left of its limits. A superuser may switch it off in Settings → Access.

### Fixed

- A provider that panics during a `$llm` stream ends that stream with an error instead of stopping the process.
- `llm.ledger/v1` `remaining` and `spent` need the `llm:usage` scope and answer a caller about anyone else only with `llm:usage@all`. Before, over MCP, a superuser token scoped to anything else could read any subject's usage.
- A text call that ends early still counts against limits: a stream whose reader stops, or whose caller goes away mid-answer, gets a ledger row with its tokens estimated from the request and the text streamed (about four characters a token), since the provider reports usage last. Before, a stopped stream was recorded as 0 tokens and a disconnected one not at all, so a client that cut every answer short was never counted.
- A music or video job fetched by several requests at once when it finishes gets its cost recorded once, and `OnCallDone` (`$llm.onCallDone`) fires once for it. Before, each request that read the ledger row before another saved it fired it again, so a credits handler could debit the job more than once.

## 0.1.0 (2026-12-03)

### Upgrading

- `signal` is gone: stop calls early with a Go context through `$llm.withContext(ctx)`. Replace `$llm.text.completeAsync({ ..., signal: AbortSignal.timeout(30_000) })` with `const deadline = new TimeoutContext(30)` and `$llm.withContext(deadline).text.completeAsync({ ... })` (call `deadline.cancel()` when done), and an `AbortController` with a `CancelContext` (`$llm.withContext(stop)`, then `stop.cancel()`). `.context()` returns the context. `withContext` and `$llm.for(ctx)` combine in either order, and a chat opened from the copy uses its context too. A cancelled call rejects with `context deadline exceeded` or `context canceled` instead of a `DOMException` ([Time limits](docs/index.md#time-limits)).

## 0.0.1 (2026-11-24)

### Upgrading

- Agent is gone, with its built-in model, `pocketone.yaml`'s `agent:` section and a multisite host's shared model. Replace `$agent.complete(opts)` with `await $llm.text.completeAsync({ model: "<provider>/<model>", ...opts })` (in an async handler) after adding a provider in Settings → LLM; `$agent.stream` is `await $llm.text.streamAsync`. There are no blocking versions. `thread`, `wait`, `warm`, `forget`, `threads` and `status` have no replacement (they were the built-in model's).

### Added

- New standard extension, replacing Agent: cloud models for your app, one contract per kind (`llm.text/v1`, `llm.image/v1`, `llm.speech/v1`, `llm.transcribe/v1`, `llm.align/v1`, `llm.music/v1`, `llm.video/v1`, `llm.embed/v1`) and `$llm.<kind>` in page code, where every call that reaches a provider is async and named so (`await $llm.text.completeAsync({...})`, `generateAsync`, `speakAsync`...): it runs off the app's JS VM, so the app keeps serving other requests while a model works. Providers are added in Settings → LLM with your own keys: Vultr, Cloudflare Workers AI, OpenRouter, or any OpenAI-compatible API. Every call names its model as `provider/model`. Music and video are jobs (`createAsync`, `getAsync`, `contentAsync`, or `wait`); `$llm.file()` turns a generated file into a PocketBase file. Every result's `usage.costMicroUSD` is what the call cost, in millionths of a US dollar (a whole number, `0` when free or not known): the provider's figure when it reports one, else estimated from the model's listed prices (`usage.costEstimated`).
- Time limits: text calls (`completeAsync` too, with or without `schema`) always stream from the provider and end after 10 s with nothing from Vultr or OpenRouter (30 s from Cloudflare, 2 minutes from other OpenAI-compatible APIs), and every call has an overall limit by kind (10 minutes for text, 3 for a picture, 1 for embeddings...). Either cancels the request and throws with code `timeout` (504), naming the model and what ran out (`llm.ErrTimeout`) ([Time limits](docs/index.md#time-limits)).
- `signal` on every `$llm` call that reaches a provider (`completeAsync`, `streamAsync`, `generateAsync`, `chat.sendAsync`...): pass an `AbortSignal` (`AbortSignal.timeout(30_000)`, or an `AbortController`'s) and the call rejects with its reason when it fires, cancelling the provider's request ([Time limits](docs/index.md#time-limits)).
- Reference images: `$llm.image.generateAsync({ ..., references: [file] })` draws from the pictures given, to change one or to keep a story's characters and style across its pictures. On Vultr (`qwen-image-2.1`, and `minimax-h3`, now listed as an image model too) and OpenRouter. Models that take them list the feature `reference images` (`llm.FeatureReferenceImages`), so an app offers references only then.
- The dashboard's model dropdown (`window.pocketone.llm.select`) takes the work a model is picked for (`job`, in price units, and `per`) and shows what that work costs on each model, cheapest first; `llm.costFor(model, job)` works it out.
- Limits in Settings → LLM, checked before every call: the whole app, each signed-in user, each guest, or all guests together, at most so many US dollars, output tokens, input tokens or calls a UTC day or month, optionally for one kind or one model. A used-up limit refuses the call with code `limit` (429), naming the limit and when it resets ([Limits](docs/guides/limits.md)).
- `$llm.for(e)`: the same API as `$llm`, with every call counted for the request's signed-in user, or else its guest (a signed cookie, by IP until the browser sends it back), so per-user and per-guest limits apply. Pass a page's `ctx` or a route's `e`.
- Every call is recorded in the `_llm_calls` collection (kind, model, whom it was for, tokens, seconds, cost, and which limit refused it); Settings → LLM shows today's and this month's spend. Rows are kept 13 months; a music or video job's cost is filled in once the job is done ([Spend and the ledger](docs/guides/spend.md)).
- `$llm.search`: buckets of the app's content (files, folders, zips, web pages, Git repositories, collections) with hybrid search (meaning and keywords), through llm.search/v1 (the new LLM Search extension); `await $llm.search.searchAsync({ query, buckets })` ([Search and RAG](docs/guides/search.md)).
- `enrich` on `$llm.text.completeAsync` and `streamAsync` (llm.text/v1), retrieval-augmented generation (RAG) in one option: name buckets (`enrich: ["help"]`, or `{ buckets, limit, query, viewer }`) and the best passages are searched with the prompt and sent after it; the answer's `passages` lists them.
- `$llm.ledger` and the `llm.ledger/v1` contract read the ledger without SQL: `remaining()` (what's left of each limit for a user or guest, tightest first), `spent()` (one subject's totals for a UTC day, month or range), `summary()` (totals by model, kind, subject or day) and `calls()` (the rows, filtered and paged). Over HTTP, `remaining` and `spent` answer a signed-in user about themselves ([Spend and the ledger](docs/guides/spend.md)).
- Custom limits in code: `$llm.onCall` runs before every call that reaches a provider and may change its model, input or subject, or refuse it (`throw e.refuse("...")`, code `limit`); `$llm.onCallDone` runs after with what it used and cost. The limits in Settings → LLM are the built-in handler, run after yours. In Go: `llm.OnCall(app)` and `llm.OnCallDone(app)` in the shared contract package ([Custom limits](docs/guides/custom-limits.md)).
- Voice cloning: `$llm.speech.speakAsync({ ..., reference: { audio, text } })` reads in the voice of a clip (Vultr and OpenRouter; Cloudflare and other OpenAI-compatible APIs answer `not_supported`). `voicesAsync` now says each voice's `mode` (`builtin`, `design`, `clone`) and description, so an app can tell which models clone. `llm.speech/v1` gains `SpeakInput.Reference` and `Voice.Mode`.
- `$llm.search.sample(...)`: random chunks from a bucket (LLM Search's new `sample`), bound with the rest of `$llm.search`.
- `$llm.fromRecord(record, field)`: a record's stored file as a file with its bytes, to send to a model (a voice clip, audio to transcribe or align).
- Models: each model in a `models` answer now carries `size`, `features` and `languages` where its provider says, and Vultr's models their context size. Prices carry `source`: `listed` by the provider, or `measured` from what this app's calls to the model were billed (from the ledger, with `calls`, how many) ([Models and prices](README.md)).
- Settings → LLM lists every model of each kind across your providers under **Models**: searchable, cheapest first, with each one's size, features, description and prices. Other dashboard screens reuse it through `window.pocketone.llm` (`select`, a searchable model dropdown with prices; `browser`; `models`).
- An `$llm` call that fails throws an `Error` with the failure's `code` (`limit`, `provider`, `unknown_model`, ...) in `err.code` and the message alone in `err.message`.
- Guest calls (`$llm.for(e)` for a visitor who isn't signed in) are refused until Settings → LLM has a limit for all guests together. An app that answers visitors who aren't signed in adds one there (say $1 a day) after upgrading. Plain `$llm` calls aren't guest calls and aren't affected.

