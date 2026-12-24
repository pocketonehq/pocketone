// Settings → Extensions → LLM for the PocketBase dashboard (PocketOne ext/llm): the providers $llm calls name as provider/model,
// their models with prices, the limits every call passes first, and what the calls used, a tab each. Each provider and limit is edited in a dialog that saves
// by itself. Loaded as a UI extension (/_/extensions/llm/main.js). A view over llm's settings/v1 section.
(() => {
    // window.pocketone.llm: models and their prices for any dashboard screen (this one's model browser, an app's own
    // settings screen). Prices come in the llm contracts' units; each is shown in its kind's own unit (text per million
    // tokens, audio per minute, pictures per picture or megapixel) with where it comes from: listed by the provider,
    // measured from this app's billed calls, or unknown.
    const llm = {};
    const cache = {}; // kind → promise of its models, for this page load
    llm.KINDS = ["text", "image", "speech", "transcribe", "align", "music", "video", "embed"];
    llm.KIND_LABELS = { text: "Text", image: "Pictures", speech: "Speech", transcribe: "Transcription", align: "Word timing",
        music: "Music", video: "Video", embed: "Embeddings" };

    // list is every model of kind across the providers in Settings → Extensions → LLM, and failed, the providers that
    // couldn't be asked: { models, failed: [{ provider, error }] }. Cached for the page unless one failed (fresh: ask again).
    llm.list = (kind, fresh) => {
        if (fresh || !cache[kind]) {
            cache[kind] = app.pb.send(`/api/_c/llm.${kind}/v1/models`, { requestKey: null })
                .then((r) => { if (r.failed) delete cache[kind]; return { models: r.models, failed: r.failed || [] }; })
                .catch((err) => { delete cache[kind]; throw err; });
        }
        return cache[kind];
    };

    // models is list's models alone: a screen that says why some are missing uses list
    llm.models = (kind, fresh) => llm.list(kind, fresh).then((r) => r.models);

    // failures says which providers couldn't be asked, a line each
    llm.failures = (failed) => failed.map((f) => t.div(null, t.strong(null, f.provider), " didn't list its models: ", f.error));

    // forget drops the cached models: the providers changed.
    llm.forget = () => { for (const k of Object.keys(cache)) delete cache[k]; };

    // usd formats dollars with as many digits as a small price needs.
    llm.usd = (n) => {
        if (!n) return "$0";
        if (n >= 1) return "$" + n.toFixed(2);
        if (n >= 0.01) return "$" + n.toFixed(3);
        return "$" + Number(n.toPrecision(2)).toString();
    };

    const listed = (m, unit) => (m.prices || []).find((p) => p.unit === unit && p.source !== "measured");
    const measured = (m) => (m.prices || []).find((p) => p.source === "measured");
    const per = { second: [60, "min"], megapixel: [1, "megapixel"], image: [1, "picture"], "1K characters": [1, "1K characters"],
        request: [1, "call"], "1M tokens": [1, "1M tokens"], "1M input tokens": [1, "1M input tokens"],
        "1M output tokens": [1, "1M output tokens"], "1M cached input tokens": [1, "1M cached input tokens"] };
    const one = (p) => { const [k, u] = per[p.unit] || [1, p.unit]; return `${llm.usd(p.usd * k)}/${u}`; };

    // prices is a model's prices as short lines: { text, source, calls }. Text models put input and output on one line.
    llm.prices = (m) => {
        const out = [];
        const inP = listed(m, "1M input tokens"), outP = listed(m, "1M output tokens");
        if (inP || outP) {
            out.push({ source: "listed", text: [inP ? `${llm.usd(inP.usd)} in` : null, outP ? `${llm.usd(outP.usd)} out` : null]
                .filter(Boolean).join(" · ") + " per 1M tokens" });
        }
        for (const p of m.prices || []) {
            if (p.source === "measured" || ["1M input tokens", "1M output tokens", "1M cached input tokens"].includes(p.unit)) continue;
            out.push({ source: "listed", text: one(p) });
        }
        const mp = measured(m);
        if (mp) out.push({ source: "measured", calls: mp.calls, text: `${one(mp)} measured over ${mp.calls} call${mp.calls === 1 ? "" : "s"}` });
        return out;
    };

    // priceText is a model's prices on one line, or "price unknown".
    llm.priceText = (m) => llm.prices(m).map((p) => p.text).join("; ") || "price unknown";

    // rank is a number to sort a kind's models by price (cheapest first; unknown is Infinity): what its main meter costs,
    // listed if the provider lists it, else measured. Tokens are mixed three in to one out, as a typical call reads more
    // than it writes.
    llm.rank = (m) => {
        const mp = measured(m);
        const pick = (...units) => { for (const u of units) { const p = listed(m, u); if (p) return p.usd; } return null; };
        const inP = listed(m, "1M input tokens"), outP = listed(m, "1M output tokens");
        if (inP && outP) return (3 * inP.usd + outP.usd) / 4;
        let v = pick("1M output tokens", "1M input tokens", "second", "image", "megapixel", "1K characters", "request");
        if (v == null && mp) v = mp.usd;
        return v == null ? Infinity : v;
    };

    // costFor is what a model charges for a job, in dollars: job is how much of each meter the work uses, in the llm
    // contracts' price units ({ "1M input tokens": 0.006, "1M output tokens": 0.002 } is 6,000 tokens in and 2,000 out;
    // { second: 60 } is a minute of audio). Listed prices first; a model with none for the job's meters is priced at its
    // measured rate when that meter is in the job. null: the model's prices don't cover this job (or it lists none).
    llm.costFor = (m, job) => {
        if (!job) return null;
        const prices = m.prices || [];
        const pick = (source) => {
            let usd = 0, any = false;
            for (const p of prices) {
                if ((source === "measured") !== (p.source === "measured")) continue;
                const n = job[p.unit];
                if (n == null) continue;
                usd += p.usd * n;
                any = true;
            }
            return any ? usd : null;
        };
        return pick("listed") ?? pick("measured");
    };

    // partialFor is true when a model's listed prices cover only part of a text job: it lists an input price or an
    // output price but not both, so costFor leaves the other side out and the cost is at least what it says.
    llm.partialFor = (m, job) => {
        if (!job || job["1M input tokens"] == null || job["1M output tokens"] == null) return false;
        const has = (u) => (m.prices || []).some((p) => p.unit === u && p.source !== "measured");
        return has("1M input tokens") !== has("1M output tokens") && !has("1M tokens");
    };

    // label is what a model is called: its name, else its id.
    llm.label = (m) => m.name || m.id.slice(m.id.indexOf("/") + 1);

    // select is a searchable dropdown of kind's models, each with its prices and a line of its description; value() is
    // the chosen provider/model and onchange(id) gets a new one. A value no provider lists (a provider not reachable
    // now) stays as it is. job() (optional) is the work the model is picked for, as costFor takes it, and per names it
    // ("a story"): each model then also shows what that work costs on it ("≈ $0.0012 a story"), and the list is sorted
    // by that, cheapest first; a model that lists only one side of a text job's tokens shows "≥" and comes after the
    // fully priced ones, and models whose prices don't cover the job come last.
    llm.select = ({ kind, value, onchange, required = true, job = null, per = "a call" }) => {
        const state = store({ models: null, failed: [], error: "", value: value() });
        llm.list(kind).then((r) => { state.failed = r.failed; state.models = r.models.slice().sort((a, b) => llm.rank(a) - llm.rank(b) || a.id.localeCompare(b.id)); })
            .catch((err) => { state.error = err?.response?.message || err?.message || String(err); state.models = []; });
        return t.div({ className: "llm-model-select" }, () => {
            const current = state.value;
            const work = job ? job() : null;
            const cost = new Map((state.models || []).map((m) => [m.id, llm.costFor(m, work)]));
            const partial = new Map((state.models || []).map((m) => [m.id, llm.partialFor(m, work)]));
            // fully priced models first, cheapest first; then those priced on one side only; then unknown
            const key = (m) => (cost.get(m.id) == null ? 2 : partial.get(m.id) ? 1 : 0);
            const ms = work ? (state.models || []).slice().sort((a, b) => key(a) - key(b)
                || (cost.get(a.id) ?? Infinity) - (cost.get(b.id) ?? Infinity) || llm.rank(a) - llm.rank(b) || a.id.localeCompare(b.id))
                : state.models || [];
            const options = ms.map((m) => ({
                value: m.id,
                selected: m.id,
                label: () => t.div({ className: "llm-model-option" },
                    t.div(null, t.strong(null, llm.label(m)), " ", t.span({ className: "txt-hint" }, m.id)),
                    t.div({ className: "txt-sm" }, work ? t.strong(null, cost.get(m.id) == null ? `cost ${per} unknown · `
                        : `${partial.get(m.id) ? "≥" : "≈"} ${llm.usd(cost.get(m.id))} ${per} · `) : null, llm.priceText(m), m.size ? ` · ${m.size}` : ""),
                    m.description ? t.div({ className: "txt-sm txt-hint llm-model-desc" }, m.description) : null),
            }));
            if (current && !ms.some((m) => m.id === current)) options.unshift({ value: current, label: current });
            return app.components.select({
                required, searchThreshold: 0, placeholder: state.models ? "- Select a model -" : "Loading models…",
                options: () => options, value: () => state.value,
                onchange: (sel) => { if (sel?.[0] && sel[0].value !== state.value) { state.value = sel[0].value; onchange(sel[0].value); } },
            });
        }, () => (state.error ? t.div({ className: "field-help txt-danger" }, state.error)
            : state.failed.length ? t.div({ className: "field-help" }, ...llm.failures(state.failed)) : null));
    };

    // browser is every model across the providers, by kind: search, sort by price or name, with each one's size,
    // features, prices and description.
    llm.browser = ({ kinds = llm.KINDS, kind = kinds[0] } = {}) => {
        const state = store({ kind, models: null, failed: [], error: "", search: "", sort: "price", limit: 100 });
        // load takes the kind rather than reading state.kind: a page that draws the browser in a reactive function would
        // otherwise draw it anew, back at its first kind, when another is picked
        const load = (k) => {
            state.models = null;
            state.failed = [];
            state.error = "";
            llm.list(k).then((r) => { state.failed = r.failed; state.models = r.models; })
                .catch((err) => { state.error = err?.response?.message || err?.message || String(err); state.models = []; });
        };
        load(kind);
        const rows = () => {
            const q = state.search.trim().toLowerCase();
            let ms = (state.models || []).filter((m) => !q || [m.id, m.name, m.description, m.size, ...(m.features || [])]
                .some((x) => x && String(x).toLowerCase().includes(q)));
            ms = ms.slice().sort(state.sort === "price" ? (a, b) => llm.rank(a) - llm.rank(b) || a.id.localeCompare(b.id)
                : (a, b) => llm.label(a).localeCompare(llm.label(b)));
            return ms;
        };
        return t.div({ className: "llm-model-browser" },
            t.div({ className: "grid m-b-sm" },
                t.div({ className: "col-md-4" }, t.div({ className: "field" }, t.label(null, "Kind"),
                    app.components.select({ required: true, options: () => kinds.map((k) => ({ value: k, label: llm.KIND_LABELS[k] || k })),
                        value: () => state.kind, onchange: (sel) => { if (sel?.[0] && sel[0].value !== state.kind) { state.kind = sel[0].value; state.limit = 100; load(state.kind); } } }))),
                t.div({ className: "col-md-5" }, t.div({ className: "field" }, t.label(null, "Search"),
                    t.input({ type: "search", placeholder: "name, feature, size…", value: () => state.search,
                        oninput: (e) => { state.search = e.target.value; state.limit = 100; } }))),
                t.div({ className: "col-md-3" }, t.div({ className: "field" }, t.label(null, "Sort"),
                    app.components.select({ required: true, options: () => [{ value: "price", label: "Cheapest first" }, { value: "name", label: "By name" }],
                        value: () => state.sort, onchange: (sel) => sel?.[0] && (state.sort = sel[0].value) }))),
            ),
            () => (state.failed.length ? t.div({ className: "alert warning m-b-sm" }, t.div({ className: "content" }, ...llm.failures(state.failed))) : null),
            () => {
                if (state.error) return t.div({ className: "alert danger" }, t.div({ className: "content" }, state.error));
                if (!state.models) return t.div({ className: "block txt-center" }, t.span({ className: "loader" }));
                const ms = rows();
                if (!ms.length) return t.div({ className: "block txt-center txt-hint p-base" }, "No models.");
                return t.div(null,
                    t.p({ className: "txt-hint txt-sm m-t-0" }, `${ms.length} model${ms.length === 1 ? "" : "s"}. `,
                        "Listed prices are the provider's own; measured ones are what this app's calls were billed. A price can vary with options (quality, size)."),
                    t.table({ className: "table llm-models" },
                        t.thead(null, t.tr(null, t.th(null, "Model"), t.th(null, "Price"), t.th(null, "About"))),
                        t.tbody(null, ...ms.slice(0, state.limit).map((m) => t.tr(null,
                            t.td({ style: "min-width: 14em; max-width: 22em" }, t.div(null, t.strong(null, llm.label(m))), t.div({ className: "txt-hint txt-sm" }, t.code(null, m.id)),
                                m.size ? t.div({ className: "txt-sm" }, m.size) : null),
                            t.td({ style: "min-width: 15em" }, ...(llm.prices(m).length
                                ? llm.prices(m).map((p) => t.div({ className: "txt-sm" }, p.text, " ",
                                    t.span({ className: `label sm ${p.source === "measured" ? "success" : ""}` }, p.source)))
                                : [t.span({ className: "txt-hint txt-sm" }, "unknown")])),
                            t.td(null,
                                (m.features?.length || m.reasoning || m.languages?.length || m.contextTokens)
                                    ? t.div({ className: "flex gap-5 m-b-5", style: "flex-wrap: wrap" },
                                        m.reasoning ? t.span({ className: "label sm" }, "reasoning") : null,
                                        ...(m.features || []).map((f) => t.span({ className: "label sm" }, f)),
                                        m.contextTokens ? t.span({ className: "label sm" }, `${Math.round(m.contextTokens / 1024)}K context`) : null,
                                        m.languages?.length ? t.span({ className: "label sm", title: m.languages.join(", ") }, `${m.languages.length} languages`) : null)
                                    : null,
                                m.description ? t.div({ className: "txt-sm" }, m.description) : null),
                        ))),
                    ),
                    ms.length > state.limit
                        ? t.div({ className: "txt-center m-t-sm" }, t.button({ type: "button", className: "btn sm secondary",
                            onclick: () => (state.limit += 100) }, t.span({ className: "txt" }, `Show more (${ms.length - state.limit} left)`)))
                        : null,
                );
            },
        );
    };

    window.pocketone = window.pocketone || {};
    window.pocketone.llm = llm;
})();

(() => {
    const llm = window.pocketone.llm;
    const settingsAPI = (path, body) =>
        app.pb.send("/api/_c/settings/v1" + path, body ? { method: "POST", body, requestKey: null } : { requestKey: null });

    const icons = { vultr: "ri-server-line", cloudflare: "ri-cloud-line", openrouter: "ri-route-line", openai: "ri-plug-line" };
    const errText = (err) => err?.response?.message || err?.message || String(err);

    // field is a stock form field: the box (label and input), with its help text under it.
    function field(label, input, hint) {
        return t.div(null, t.div({ className: "field" }, t.label({}, label), input), hint ? t.div({ className: "field-help" }, hint) : null);
    }

    // pick is a dropdown of { value, label } options with one always chosen.
    const pick = (options, value, onpick) => app.components.select({
        required: true, options, value, onchange: (sel) => sel?.[0] && sel[0].value !== value() && onpick(sel[0].value),
    });

    // modal opens a dialog with a form, and takes it off the page once it's closed. It stays open while state is saving, so
    // what the server says is always seen.
    function modal({ title, body, footer, onsubmit, state }) {
        const head = t.header({ className: "modal-header" }, t.h5({ className: "m-auto" }, title));
        const el = t.div({ className: "modal popup", onbeforeclose: (_, forced) => forced || !state.saving, onafterclose: (m) => m?.remove() }, head,
            t.form({ id: "llm-dialog", className: "modal-content", onsubmit: (e) => { e.preventDefault(); onsubmit(); } }, body),
            t.footer({ className: "modal-footer" }, ...footer(() => app.modals.close(el))));
        document.body.appendChild(el);
        app.modals.open(el);
    }

    const cancelButton = (state, close, className = "") => t.button({ type: "button", className: `btn transparent secondary ${className}`, disabled: () => state.saving, onclick: close },
        t.span({ className: "txt" }, "Cancel"));
    const saveButton = (state) => t.button({ type: "submit", "html-form": "llm-dialog", className: () => `btn expanded ${state.saving ? "loading" : ""}`, disabled: () => state.saving },
        t.span({ className: "txt" }, "Save"));
    const alertBox = (message) => t.div({ className: `alert ${message.kind} m-t-base m-b-0` }, t.div({ className: "content" }, message.text));

    // Limits: scope × window × metric ≤ amount, optionally one kind or one model.
    const METRICS = [
        { value: "cost", label: "US dollars" },
        { value: "output", label: "Output tokens" },
        { value: "input", label: "Input tokens" },
        { value: "calls", label: "Calls" },
    ];
    const WINDOWS = [{ value: "day", label: "a day (UTC)" }, { value: "month", label: "a month (UTC)" }];
    const money = (usd) => "$" + usd.toFixed(usd && usd < 0.01 ? 4 : 2);
    // exact is a limit's own amount, with every digit it has: $0.015, not $0.02.
    const exact = (usd) => "$" + usd.toLocaleString("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 20 });
    const kindLabel = (k) => llm.KIND_LABELS[k] || k;

    // amountText writes n in a limit's metric: "$0.10", "200,000 output tokens", "1 call".
    function amountText(l, n) {
        if (l.metric === "cost") return money(n);
        const what = { output: "output token", input: "input token", calls: "call" }[l.metric];
        return `${n.toLocaleString("en-US")} ${what}${n === 1 ? "" : "s"}`;
    }

    // limitText is a limit as a sentence: "$0.10 a day", "20 calls a month, only Video".
    const limitText = (l) => `${l.metric === "cost" ? exact(l.amount) : amountText(l, l.amount)} ${l.window === "day" ? "a day" : "a month"}`
        + (l.model ? `, only ${l.model}` : "") + (l.kind ? `, only ${kindLabel(l.kind)}` : "");

    // GROUPS are who a limit can be for, as the page lists them; scopes are the limits each group holds, with how the
    // page and the dialog name them.
    const GROUPS = [
        { title: "The whole app", icon: "ri-apps-2-line", none: "No limit: the app can spend any amount.",
            scopes: [{ value: "app", label: "The whole app", prefix: "" }] },
        { title: "Signed-in users", icon: "ri-user-line", none: "No limit of their own. Only the whole app's limits count their calls.",
            scopes: [{ value: "user", label: "Each signed-in user", prefix: "Each user: " }] },
        { title: "Guests", icon: "ri-user-unfollow-line", none: "",
            scopes: [{ value: "guests", label: "All guests together", prefix: "All guests together: " },
                { value: "guest", label: "Each guest", prefix: "Each guest: " }] },
    ];

    function draw() {
        const data = store({
            loading: true,
            view: null, // the section's settings/v1 values: { providers, limits, types, kinds }
            tests: {}, // provider name → { testing } or { kind, text }, for this visit
        });

        const typeOf = (type) => data.view.types.find((x) => x.type === type) || { type, title: type };

        async function load() {
            try {
                data.view = (await settingsAPI("/get?extension=llm")).values;
            } catch (err) {
                app.checkApiError(err);
            }
        }

        // sent is a provider or limit as /save takes it, without what only the page shows. A provider sent without a key
        // keeps its saved one.
        const sentProvider = (p) => ({ name: p.name.trim(), type: p.type, endpoint: (p.endpoint || "").trim(), account: (p.account || "").trim(), key: p.key || "" });
        const sentLimit = (l) => ({ scope: l.scope, window: l.window, metric: l.metric, amount: Number(l.amount) || 0, kind: l.kind || "", model: (l.model || "").trim() });

        // save makes one change to the settings as they are now, not as they were when the page loaded, so what another tab
        // or admin saved meanwhile stays. list is "providers" or "limits"; old is the entry to change (null adds next), and
        // next what replaces it (null removes it). It throws what the server refuses.
        async function save(list, old, next) {
            const now = (await settingsAPI("/get?extension=llm")).values;
            const sent = list === "providers" ? sentProvider : sentLimit;
            const i = old ? now[list].findIndex((x) => JSON.stringify(sent(x)) === JSON.stringify(sent(old))) : now[list].length;
            if (i < 0) {
                data.view = now;
                throw new Error("This was changed or removed somewhere else since the page loaded. Close this and look at it again.");
            }
            now[list].splice(i, 1, ...(next ? [next] : []));
            const { providers, limits } = now;
            data.view = (await settingsAPI("/save", { extension: "llm",
                values: { providers: providers.map(sentProvider), limits: limits.map(sentLimit) } })).values;
            llm.forget();
            // a changed provider's test no longer says anything about it
            if (list === "providers") data.tests = Object.fromEntries(Object.entries(data.tests).filter(([name]) => name !== old?.name && name !== next?.name));
            app.toasts.success("Saved.");
        }

        // check asks a provider whether its key works: the saved one, or what a dialog has typed.
        async function check(p) {
            try {
                const r = await settingsAPI("/test", { extension: "llm", values: { providers: [sentProvider(p)] } });
                return r.ok ? { kind: "success", text: "The provider answered with this key." } : { kind: "danger", text: r.message };
            } catch (err) {
                return { kind: "danger", text: errText(err) };
            }
        }

        // run saves from a dialog: it closes on success, and shows what was refused otherwise.
        async function run(state, close, ...change) {
            state.saving = true;
            state.message = null;
            try {
                await save(...change);
                state.saving = false;
                close();
            } catch (err) {
                state.saving = false;
                state.message = { kind: "danger", text: errText(err) };
            }
        }

        // ---- Providers

        function providerDialog(i) {
            const old = i < 0 ? null : data.view.providers[i];
            // freeName is the type's suggested name, numbered when another provider has it.
            const freeName = (type) => {
                const base = typeOf(type).name || type;
                let name = base;
                for (let n = 2; data.view.providers.some((p, j) => j !== i && p.name === name); n++) name = base + n;
                return name;
            };
            const first = data.view.types[0].type;
            const state = store({
                type: old?.type || first, name: old?.name || freeName(first), endpoint: old?.endpoint || "", account: old?.account || "", key: "",
                saving: false, testing: false, message: null,
            });
            // the server keeps a saved key only while the provider is the same one at the same place
            const keepsKey = () => old?.keySet && ["name", "type", "endpoint", "account"].every((k) => state[k].trim() === (old[k] || ""));
            const edit = (key) => (e) => { state[key] = e.target.value; state.message = null; };
            let close = null;

            // setType switches the type: its endpoint and account go, and a name still at the old type's suggestion follows.
            function setType(type) {
                const base = typeOf(state.type).name || state.type;
                if (!state.name || state.name === base || (state.name.startsWith(base) && /^\d+$/.test(state.name.slice(base.length)))) state.name = freeName(type);
                Object.assign(state, { type, endpoint: "", account: "", key: "", message: null });
            }

            modal({
                state,
                title: old ? `Edit ${old.name}` : "Add provider",
                onsubmit: async () => {
                    const next = { name: state.name, type: state.type, endpoint: state.endpoint, account: state.account, key: state.key };
                    await run(state, close, "providers", old, next);
                },
                body: t.div({ className: "grid" },
                    t.div({ className: "col-md-6" }, field("Type",
                        pick(() => data.view.types.map((x) => ({ value: x.type, label: x.title })), () => state.type, setType))),
                    t.div({ className: "col-md-6" }, field("Name",
                        t.input({ type: "text", required: true, value: () => state.name, oninput: edit("name") }),
                        t.span(null, "Models are named ", t.code(null, () => `${state.name || "name"}/…`)))),
                    t.div({ className: "col-lg-12 txt-hint" }, () => typeOf(state.type).about || ""),
                    () => typeOf(state.type).account
                        ? t.div({ className: "col-lg-12" }, field("Account ID",
                            t.input({ type: "text", value: () => state.account, autocomplete: "off", oninput: edit("account") }),
                            "In your Cloudflare dashboard's URL, or under Account home."))
                        : t.div({ className: "col-lg-12" }, field("Endpoint",
                            t.input({ type: "url", value: () => state.endpoint, placeholder: typeOf(state.type).endpoint || "https://…/v1", oninput: edit("endpoint") }),
                            typeOf(state.type).endpoint ? `Leave empty for ${typeOf(state.type).endpoint}` : "Include the version path, like /v1.")),
                    t.div({ className: "col-lg-12" },
                        t.div({ className: "field" }, t.label({}, () => (typeOf(state.type).account ? "API token" : "API key")),
                            t.input({ type: "password", autocomplete: "new-password", value: () => state.key,
                                placeholder: () => (keepsKey() ? `${old.keyHint || "Saved"} (leave empty to keep it)` : ""), oninput: edit("key") })),
                        t.div({ className: "field-help", hidden: () => !typeOf(state.type).account && !(old?.keySet && !keepsKey()) },
                            () => (old?.keySet && !keepsKey() ? "Enter the key again: it's kept only for the same name, type, endpoint and account."
                                : "A token with Workers AI permission."))),
                    () => state.message ? t.div({ className: "col-lg-12" }, alertBox(state.message)) : null),
                footer: (shut) => {
                    close = shut;
                    return [
                        t.button({ type: "button", className: () => `btn secondary m-r-auto ${state.testing ? "loading" : ""}`, disabled: () => state.testing || state.saving,
                            onclick: async () => {
                                state.testing = true;
                                state.message = null;
                                state.message = await check(state);
                                state.testing = false;
                            } }, t.span({ className: "txt" }, "Test")),
                        cancelButton(state, close), saveButton(state)];
                },
            });
        }

        async function testSaved(p) {
            const id = app.utils.randomString();
            data.tests = { ...data.tests, [p.name]: { testing: true, id } };
            const result = await check(p);
            // the provider may have been saved again meanwhile
            if (data.tests[p.name]?.id === id) data.tests = { ...data.tests, [p.name]: result };
        }

        function removeProvider(p) {
            app.modals.confirm(`Remove "${p.name}"? Calls to ${p.name}/… models stop working, and its key is deleted.`, async () => {
                try {
                    await save("providers", p, null);
                } catch (err) {
                    app.checkApiError(err);
                }
            });
        }

        const iconButton = (icon, label, onclick, danger) => t.button({ type: "button", className: `btn sm circle transparent ${danger ? "danger" : "secondary"}`,
            ariaLabel: app.attrs.tooltip(label), onclick }, t.i({ className: icon, ariaHidden: true }));

        function providerRow(p, i) {
            const result = () => data.tests[p.name];
            const status = () => {
                const r = result();
                if (r?.kind === "success") return t.span({ className: "label success" }, p.keySet ? "Key works" : "Works");
                if (r?.kind === "danger") return t.span({ className: "label danger" }, "Failed");
                return t.span({ className: "label" }, p.keySet ? "Not tested" : "No key");
            };
            return t.div({ className: "list-item" },
                t.i({ className: icons[p.type] || "ri-plug-line", ariaHidden: true }),
                t.div({ style: "flex:1;min-width:0" },
                    t.strong(null, typeOf(p.type).title),
                    t.div({ className: "txt-hint" }, "Models are named ", t.code(null, `${p.name}/…`)),
                    () => (result()?.kind === "danger" ? t.div({ className: "txt-danger" }, result().text) : null)),
                status,
                t.button({ type: "button", className: () => `btn sm secondary ${result()?.testing ? "loading" : ""}`, disabled: () => !!result()?.testing, onclick: () => testSaved(p) },
                    t.span({ className: "txt" }, "Test")),
                iconButton("ri-pencil-line", `Edit ${p.name}`, () => providerDialog(i)),
                iconButton("ri-delete-bin-7-line", `Remove ${p.name}`, () => removeProvider(p), true));
        }

        // ---- Limits

        // limitDialog edits the i-th limit, or adds one (-1) for a group's scope.
        function limitDialog(group, i, scope = group.scopes[0].value) {
            const old = i < 0 ? { scope, window: "day", metric: "cost", amount: 1 } : data.view.limits[i];
            const state = store({ scope: old.scope, window: old.window, metric: old.metric, amount: String(old.amount), kind: old.kind || "", model: old.model || "",
                saving: false, message: null });
            const edit = (key) => (v) => { state[key] = v; state.message = null; };
            let close = null;
            modal({
                state,
                title: `${i < 0 ? "Add limit" : "Edit limit"}: ${group.title}`,
                onsubmit: () => run(state, close, "limits", i < 0 ? null : old, { ...sentLimit(state) }),
                body: t.div({ className: "grid" },
                    group.scopes.length > 1
                        ? t.div({ className: "col-lg-12" }, field("Who", pick(() => group.scopes, () => state.scope, edit("scope")),
                            "Guests can start over by clearing their cookies, so only a limit for all of them together caps what they spend."))
                        : null,
                    t.div({ className: "col-md-4" }, t.div({ className: "field" }, t.label({}, () => (state.metric === "cost" ? "At most ($)" : "At most")),
                        t.input({ type: "number", min: 0, step: () => (state.metric === "cost" ? "any" : "1"), required: true, value: () => state.amount,
                            oninput: (e) => edit("amount")(e.target.value) }))),
                    t.div({ className: "col-md-4" }, field("Of", pick(() => METRICS, () => state.metric, edit("metric")))),
                    t.div({ className: "col-md-4" }, field("Per", pick(() => WINDOWS, () => state.window, edit("window")))),
                    t.div({ className: "col-lg-12" }, t.details({ className: "accordion", open: !!(old.kind || old.model) },
                        t.summary(null, t.span({ className: "txt" }, "More options")),
                        t.div({ className: "grid" },
                            t.div({ className: "col-md-6" }, field("Count only this kind",
                                pick(() => [{ value: "", label: "Every kind" }, ...data.view.kinds.map((k) => ({ value: k, label: kindLabel(k) }))], () => state.kind, edit("kind")))),
                            t.div({ className: "col-md-6" }, field("Count only this model",
                                t.input({ type: "text", placeholder: "Every model", value: () => state.model, oninput: (e) => edit("model")(e.target.value) }),
                                t.span(null, "As ", t.code(null, "provider/model"))))))),
                    () => state.message ? t.div({ className: "col-lg-12" }, alertBox(state.message)) : null),
                footer: (shut) => { close = shut; return [cancelButton(state, close, "m-r-auto"), saveButton(state)]; },
            });
        }

        function removeLimit(l, text) {
            app.modals.confirm(`Remove the limit "${text}"?`, async () => {
                try {
                    await save("limits", l, null);
                } catch (err) {
                    app.checkApiError(err);
                }
            });
        }

        function limitLine(group, l, i) {
            const text = group.scopes.find((s) => s.value === l.scope).prefix + limitText(l);
            // used: only limits many callers share have one number to show
            const full = l.used != null && l.used >= l.amount;
            const share = l.used == null ? 0 : Math.min(l.used / l.amount, 1);
            return t.div({ className: "flex", style: "align-items:center;gap:5px;width:100%" },
                t.div({ style: "flex:1;min-width:0" },
                    t.div(null, text),
                    l.amount === 0 ? t.div({ className: "txt-danger txt-sm" }, "Refuses every call it counts.")
                        : l.used == null ? null : t.div({ className: full ? "txt-danger txt-sm" : "txt-hint txt-sm" },
                        `${amountText(l, l.used)} used ${l.window === "day" ? "today" : "this month"}`
                        + (full ? `. Calls are refused until ${l.window === "day" ? "00:00 UTC" : "the 1st (UTC)"}.` : "")),
                    l.used == null || l.amount === 0 ? null : t.div({ ariaHidden: true, style: "height:4px;border-radius:2px;margin:5px 0;max-width:300px;overflow:hidden;background:var(--surfaceAlt3Color)" },
                        t.div({ style: `height:100%;width:${share * 100}%;background:var(${full ? "--dangerColor" : "--infoColor"})` }))),
                iconButton("ri-pencil-line", `Edit limit: ${text}`, () => limitDialog(group, i)),
                iconButton("ri-delete-bin-7-line", `Remove limit: ${text}`, () => removeLimit(l, text), true));
        }

        function groupRow(group) {
            const lines = data.view.limits.map((l, i) => ({ l, i })).filter(({ l }) => group.scopes.some((s) => s.value === l.scope));
            // guest calls are refused unless a limit for all guests together counts them
            const guests = group.scopes.some((s) => s.value === "guests");
            const caps = lines.filter(({ l }) => l.scope === "guests").map(({ l }) => l);
            const off = guests && !caps.length;
            const some = guests && !off && !caps.some((l) => !l.kind && !l.model);
            return t.div({ className: "list-item", style: "align-items:flex-start" },
                t.i({ className: group.icon, ariaHidden: true, style: "margin-top:3px" }),
                t.div({ style: "flex:1;min-width:0;display:flex;flex-direction:column;gap:5px" },
                    t.div(null, t.strong(null, group.title), off ? t.span({ className: "label warning m-l-10" }, "Off") : null),
                    off ? t.div({ className: "txt-hint" }, "Guest calls are refused until you set a limit for all guests together, unless the app's own code caps them.") : null,
                    some ? t.div({ className: "txt-hint" }, "The limits for all guests together count only some kinds or models. Other guest calls are refused, unless the app's own code caps them.") : null,
                    ...lines.map(({ l, i }) => limitLine(group, l, i)),
                    !lines.length && group.none ? t.div({ className: "txt-hint" }, group.none) : null),
                t.button({ type: "button", className: "btn sm secondary", onclick: () => limitDialog(group, -1, guests && !off ? "guest" : undefined) },
                    t.span({ className: "txt" }, off ? "Allow guests" : "Add limit")));
        }

        // ---- The page

        const stat = (label, value) => t.div({ className: "col-md-4" },
            t.div({ style: "height:100%;padding:12px 15px;border-radius:var(--borderRadius);background:var(--surfaceAlt1Color);border:1px solid var(--surfaceAlt3Color)" },
                t.div({ className: "txt-hint txt-sm" }, label), t.div({ style: "font-size:1.5em;line-height:1.5" }, value)));

        // ---- Usage: what the calls in the ledger used, from llm.ledger/v1

        // PERIODS are the ranges to report on; since gives a range's first UTC day. Months make a year readable.
        const utcDay = (y, m, d) => new Date(Date.UTC(y, m, d));
        const dayKey = (d) => d.toISOString().slice(0, 10);
        const PERIODS = [
            { value: "today", label: "Today", since: (y, m, d) => utcDay(y, m, d) },
            { value: "7d", label: "Last 7 days", since: (y, m, d) => utcDay(y, m, d - 6) },
            { value: "30d", label: "Last 30 days", since: (y, m, d) => utcDay(y, m, d - 29) },
            { value: "month", label: "This month", since: (y, m) => utcDay(y, m, 1) },
            { value: "12m", label: "Last 12 months", since: (y, m) => utcDay(y, m - 11, 1), months: true },
        ];
        const SHOWN = [{ value: "cost", label: "Dollars" }, { value: "calls", label: "Calls" }, { value: "tokens", label: "Tokens" }];
        const BY = [{ value: "model", label: "Model" }, { value: "kind", label: "Kind" }, { value: "subject", label: "Person" }, { value: "day", label: "Day" }];
        const TOP = 100, PAGE = 20;

        const number = (n) => n.toLocaleString("en-US");
        const dollars = (row) => row.costMicroUSD / 1e6;
        const amountOf = (row, shown) => (shown === "cost" ? dollars(row) : shown === "calls" ? row.calls : row.input + row.output);
        const usage = store({ period: "30d", shown: "cost", by: "model", status: "",
            totals: null, days: [], rows: [], calls: [], more: false, names: {}, loading: false, error: "" });
        const periodOf = () => PERIODS.find((p) => p.value === usage.period);
        const sinceDate = () => { const n = new Date(); return periodOf().since(n.getUTCFullYear(), n.getUTCMonth(), n.getUTCDate()); };
        const ledger = (op, query) => app.pb.send(`/api/_c/llm.ledger/v1/${op}`, { query, requestKey: null });
        const callsQuery = (offset) => ({ since: dayKey(sinceDate()), status: usage.status, limit: PAGE, offset });

        // person is a subject's kind and id: "user:users/abc" is a record, "guest:…" a visitor, "" nobody in particular.
        const userOf = (subject) => { const m = /^user:([^/]+)\/(.+)$/.exec(subject); return m && { collection: m[1], id: m[2] }; };

        // loadNames finds what to call the users in subjects: their email or name. One who's gone keeps their id.
        async function loadNames(subjects) {
            const wanted = {};
            for (const s of new Set(subjects)) {
                const u = userOf(s);
                if (u && !usage.names[s]) (wanted[u.collection] ||= []).push(u.id);
            }
            for (const [collection, ids] of Object.entries(wanted)) {
                if (!app.store.collections.some((c) => c.name === collection)) continue; // a deleted collection
                const found = await app.pb.collection(collection).getFullList({ requestKey: null,
                    filter: ids.map((id) => app.pb.filter("id = {:id}", { id })).join(" || ") });
                usage.names = { ...usage.names, ...Object.fromEntries(found.map((r) => [`user:${collection}/${r.id}`, r.email || r.name || r.id])) };
            }
        }

        // loadUsage asks for the chosen period. A choice made while an older one is still on its way wins.
        let asking = 0;
        async function loadUsage() {
            const id = ++asking;
            usage.loading = true;
            usage.error = "";
            try {
                const since = dayKey(sinceDate());
                const [totals, days, rows, list] = await Promise.all([ledger("spent", { since }), ledger("summary", { since, by: "day", limit: 1000 }),
                    ledger("summary", { since, by: usage.by, limit: TOP }), ledger("calls", callsQuery(0))]);
                if (id !== asking) return;
                Object.assign(usage, { totals, days: days.rows, rows: rows.rows, calls: list.calls, more: list.more });
                await loadNames([...(usage.by === "subject" ? rows.rows.map((r) => r.key) : []), ...list.calls.map((c) => c.subject)]);
            } catch (err) {
                if (id === asking) usage.error = errText(err);
            }
            if (id === asking) usage.loading = false;
        }

        async function moreCalls() {
            const id = asking;
            try {
                const list = await ledger("calls", callsQuery(usage.calls.length));
                if (id !== asking) return;
                // a call made meanwhile moves the pages along by one
                const have = new Set(usage.calls.map((c) => c.id));
                usage.calls = [...usage.calls, ...list.calls.filter((c) => !have.has(c.id))];
                usage.more = list.more;
                await loadNames(list.calls.map((c) => c.subject));
            } catch (err) {
                app.checkApiError(err);
            }
        }

        const choose = (key) => (v) => { usage[key] = v; loadUsage(); };

        function person(subject) {
            const u = userOf(subject);
            if (u) {
                return t.a({ href: `#/collections?collection=${encodeURIComponent(u.collection)}&record=${encodeURIComponent(u.id)}`, title: subject },
                    () => usage.names[subject] || u.id);
            }
            if (!subject) return t.span({ className: "txt-hint", title: "Calls made with plain $llm" }, "The app itself");
            if (subject.startsWith("guest:ip:")) return t.span(null, `Guest at ${subject.slice(9)}`);
            if (subject.startsWith("guest:")) return t.span({ title: subject }, `Guest ${subject.slice(6, 14)}`);
            return t.span(null, subject); // a name an onCall handler gave it
        }

        const dateText = (key, months) => new Date(`${key}${months ? "-01" : ""}T00:00:00Z`)
            .toLocaleDateString("en-US", { timeZone: "UTC", month: "short", ...(months ? { year: "numeric" } : { day: "numeric" }) });

        // bars is the period's days (or months), those without calls included, oldest first.
        function bars() {
            const { months } = periodOf();
            const width = months ? 7 : 10;
            const sums = {};
            for (const row of usage.days) sums[row.key.slice(0, width)] = (sums[row.key.slice(0, width)] || 0) + amountOf(row, usage.shown);
            const out = [];
            for (const d = sinceDate(); d <= new Date(); months ? d.setUTCMonth(d.getUTCMonth() + 1) : d.setUTCDate(d.getUTCDate() + 1)) {
                const key = dayKey(d).slice(0, width);
                out.push({ label: dateText(key, months), n: sums[key] || 0 });
            }
            return out;
        }

        function chart() {
            const list = bars();
            const most = Math.max(...list.map((b) => b.n));
            const text = (n) => (usage.shown === "cost" ? money(n) : `${number(n)} ${usage.shown === "calls" ? "call" : "token"}${n === 1 ? "" : "s"}`);
            if (!most) return t.p({ className: "txt-hint" }, usage.shown === "cost" ? "Nothing spent in this period." : "Nothing in this period.");
            // the axis ends at a round number: 1, 2 or 5 times a power of ten
            const unit = 10 ** Math.floor(Math.log10(most));
            const top = [1, 2, 5, 10].map((k) => k * unit).find((n) => n >= most * 0.9999);
            const short = (n) => (usage.shown === "cost" ? "$" + Number(n.toPrecision(3)) : n.toLocaleString("en-US", { notation: n >= 10000 ? "compact" : "standard" }));
            const line = (at, n) => t.div({ ariaHidden: true, style: `position:absolute;left:0;right:0;bottom:${at}%;border-top:1px solid var(--surfaceAlt3Color)` },
                t.span({ className: "txt-hint txt-sm", style: "position:absolute;right:100%;margin-right:8px;transform:translateY(-50%);white-space:nowrap" }, short(n)));
            const marks = [...new Set([0, Math.floor((list.length - 1) / 2), list.length - 1])];
            return t.div({ style: "padding:10px 0 0 60px" },
                t.div({ style: "position:relative;height:160px;display:flex;gap:2px" }, line(0, 0), line(50, top / 2), line(100, top),
                    ...list.map((b) => t.div({ tabIndex: 0, role: "img", className: "llm-usage-bar", ariaLabel: app.attrs.tooltip(`${b.label}: ${text(b.n)}`),
                        style: "position:relative;flex:1;min-width:0;height:100%;display:flex;align-items:flex-end;justify-content:center" },
                        b.n ? t.div({ style: `width:100%;max-width:24px;height:${(b.n / top) * 100}%;min-height:2px;border-radius:4px 4px 0 0;background:var(--infoColor)` }) : null))),
                t.div({ ariaHidden: true, className: "txt-hint txt-sm", style: "display:flex;justify-content:space-between;margin-top:5px" },
                    ...marks.map((i) => t.span(null, list[i].label))));
        }

        const right = { style: "text-align:right;white-space:nowrap" };
        const tokens = (row) => (row.input || row.output ? `${number(row.input)} in, ${number(row.output)} out` : row.seconds ? `${number(Math.round(row.seconds))} seconds` : "–");
        const nameOf = (key) => ({ model: () => t.code(null, key), kind: () => kindLabel(key), subject: () => person(key), day: () => dateText(key) }[usage.by]());

        const breakdown = () => t.div({ style: "overflow-x:auto" }, t.table({ className: "table" },
            t.thead(null, t.tr(null, t.th(null, BY.find((b) => b.value === usage.by).label), t.th(right, "Spent"), t.th(right, "Calls"), t.th(right, "Used"), t.th(right, "Refused"))),
            t.tbody(null, ...usage.rows.map((row) => t.tr(null, t.td(null, nameOf(row.key)), t.td(right, money(dollars(row))), t.td(right, number(row.calls)),
                t.td(right, tokens(row)), t.td(right, row.refused ? number(row.refused) : "–"))))));

        const callTable = () => t.div({ style: "overflow-x:auto" }, t.table({ className: "table" },
            t.thead(null, t.tr(null, t.th(null, "When (UTC)"), t.th(null, "Model"), t.th(null, "Person"), t.th(right, "Used"), t.th(right, "Cost"))),
            t.tbody(null, ...usage.calls.map((c) => t.tr(null,
                t.td({ style: "white-space:nowrap", title: c.created }, new Date(c.created).toLocaleString("en-US", { timeZone: "UTC", month: "short", day: "numeric", hour: "numeric", minute: "2-digit" })),
                t.td(null, t.code(null, c.model), t.div({ className: "txt-hint txt-sm" }, kindLabel(c.kind)),
                    c.refused ? t.div({ className: "txt-danger txt-sm" }, c.refused) : null),
                t.td(null, person(c.subject)), t.td(right, c.refused ? "–" : tokens(c)),
                t.td(right, c.refused ? t.span({ className: "label danger" }, "Refused")
                    : t.span({ title: c.estimated ? "Worked out from the model's listed price" : null }, `${c.estimated ? "≈ " : ""}${money(dollars(c))}`)))))));

        const section = (title, ...controls) => t.div({ className: "flex m-b-sm m-t-base", style: "align-items:center;gap:10px" },
            t.h6({ style: "margin:0 auto 0 0" }, title), ...controls);
        const small = (label, options, key, onpick) => t.div({ className: "field", style: "width:170px;margin:0" }, t.label({}, label), pick(() => options, () => usage[key], onpick));

        const usageTab = () => t.div(null,
            t.div({ className: "flex m-b-base", style: "align-items:center;gap:10px" },
                t.p({ className: "m-0 txt-hint", style: "flex:1" }, "What your app's calls used and cost. Days and months are in UTC."),
                () => (usage.loading ? t.span({ className: "loader sm" }) : null),
                small("Period", PERIODS, "period", choose("period"))),
            () => {
                if (usage.error) return alertBox({ kind: "danger", text: usage.error });
                if (!usage.totals) return null;
                const s = usage.totals;
                return t.div({ className: "grid m-b-base" },
                    stat("Spent", money(dollars(s))), stat("Calls", number(s.calls)), stat("Refused", number(s.refused)));
            },
            () => (!usage.totals || usage.totals.calls + usage.totals.refused ? null : t.p({ className: "txt-hint" }, "No calls in this period.")),
            () => (usage.totals && usage.totals.calls + usage.totals.refused
                ? t.div(null,
                    () => (usage.period === "today" ? null : t.div(null, section(periodOf().months ? "By month" : "By day", small("Show", SHOWN, "shown", (v) => (usage.shown = v))), chart)),
                    section("Where it goes", small("Group by", BY, "by", choose("by"))),
                    breakdown,
                    () => (usage.rows.length === TOP ? t.p({ className: "txt-hint txt-sm" }, `Only the first ${TOP} are listed.`) : null),
                    section("Latest calls", small("Show", [{ value: "", label: "All calls" }, { value: "ok", label: "Answered" }, { value: "refused", label: "Refused" }], "status", choose("status"))),
                    () => (usage.calls.length ? callTable() : t.p({ className: "txt-hint" }, "None in this period.")),
                    () => (usage.more ? t.div({ className: "txt-center m-t-sm" }, t.button({ type: "button", className: "btn sm secondary", onclick: moreCalls },
                        t.span({ className: "txt" }, "Show more"))) : null))
                : null));

        const hint = (...text) => t.p({ className: "m-t-0 m-b-base txt-hint" }, ...text);

        const TABS = {
            usage: { label: "Usage", draw: usageTab },
            providers: { label: "Providers", draw: () => t.div(null,
                t.div({ className: "flex m-b-base", style: "align-items:center;gap:15px" },
                    t.p({ className: "m-0 txt-hint", style: "flex:1" }, "The companies whose AI models your pages can call with ", t.code(null, "$llm"), ", on your own keys."),
                    t.button({ type: "button", className: "btn sm secondary", onclick: () => providerDialog(-1) },
                        t.i({ className: "ri-add-line", ariaHidden: true }), t.span({ className: "txt" }, "Add provider"))),
                t.div({ className: "list" }, ...(data.view.providers.length ? data.view.providers.map(providerRow)
                    : [t.div({ className: "list-item txt-hint" }, "No providers yet. Add one to call its models.")]))) },
            models: { label: "Models", draw: () => (data.view.providers.length
                ? t.div(null,
                    hint("Every model your providers offer, named as calls name it. ",
                        "Prices are in each kind's own unit: text per million tokens, audio per minute, pictures per picture or megapixel."),
                    llm.browser())
                : hint("Add a provider to see its models.")) },
            limits: { label: "Limits", draw: () => t.div(null,
                hint("Who can use the models, and how much."),
                t.div({ className: "list" }, ...GROUPS.map(groupRow)),
                t.p({ className: "txt-hint" }, "Page code says whom a call is for with ", t.code(null, "$llm.for(e)"), "; plain ", t.code(null, "$llm"),
                    " counts only toward the whole app. Limits are checked before a call and counted after it, so the last one can go over by its own cost.")) },
        };

        // the open tab is in the address (?tab=limits), so a reload or a link opens it
        const asked = app.utils.getHashQueryParams().tab;
        const ui = store({ tab: "providers" });
        function openTab(key) {
            ui.tab = key;
            if (key === "usage") loadUsage();
            app.utils.replaceHashQueryParams({ tab: key });
        }

        load().then(() => {
            // an app without providers starts by adding one
            const key = TABS[asked] ? asked : data.view?.providers.length ? "usage" : "providers";
            ui.tab = key;
            if (key === "usage") loadUsage();
            data.loading = false;
        });

        return t.div({}, () => {
            if (data.loading) return t.div({ className: "block txt-center" }, t.span({ className: "loader lg" }));
            if (!data.view) return null; // the error is in a toast
            return t.div(null,
                t.nav({ className: "tabs-header m-b-base" }, ...Object.entries(TABS).map(([key, tab]) =>
                    t.button({ type: "button", className: () => `tab-item ${ui.tab === key ? "active" : ""}`, onclick: () => openTab(key) },
                        t.span({ className: "txt" }, tab.label)))),
                () => TABS[ui.tab].draw());
        });
    }

    window.pocketone.settingsPages ||= {};
    window.pocketone.settingsPages.llm = { title: "LLM", draw };
})();
