// Bulk mail screens for the PocketBase dashboard. Loaded by the dashboard as a UI extension
// (/_/extensions/bulkmail/main.js). A thin view: every action calls the extension's Go routes or the records API.
(() => {
    const C = "_bulkmail_campaigns";
    const R = "_bulkmail_runs";
    const S = "_bulkmail_sends";
    const X = "_bulkmail_suppressions";
    const T = "_bulkmail_topics";
    const U = "_bulkmail_unsubscribes";
    const TP = "_bulkmail_templates";
    const TS = "_bulkmail_template_sends";
    // the Topic dropdown's two choices that aren't topics
    const TRANSACTIONAL = "__transactional";
    const NEW_TOPIC = "__new";

    const statusClass = {
        draft: "",
        scheduled: "info",
        sending: "warning",
        paused: "warning",
        done: "success",
        canceled: "danger",
    };

    app.store.headerLinks.splice(Math.max(app.store.headerLinks.length - 1, 0), 0, {
        href: "#/bulkmail",
        icon: "ri-mail-send-line",
        label: "Mail",
    });

    // bulk mail's API is contracts: bulkmail/v1 for campaigns, settings/v1 for its settings; its own screens also call
    // its unpublished routes (/api/_ext/bulkmail/...)
    function api(op, body) {
        return app.pb.send("/api/_c/bulkmail/v1/" + op, { method: "POST", body });
    }
    function ext(path, body) {
        return app.pb.send("/api/_ext/bulkmail/" + path, { method: "POST", body });
    }
    async function getSettings() {
        return (await app.pb.send("/api/_c/settings/v1/get", { query: { extension: "bulkmail" } })).values;
    }
    async function saveSettings(values) {
        return (await app.pb.send("/api/_c/settings/v1/save", { method: "POST", body: { extension: "bulkmail", values } })).values;
    }

    function fail(err) {
        app.checkApiError(err);
    }

    function sidebar() {
        const links = [
            ["#/bulkmail", "ri-mail-send-line", "Campaigns"],
            ["#/bulkmail/templates", "ri-file-copy-2-line", "Templates"],
            ["#/bulkmail/topics", "ri-price-tag-3-line", "Topics"],
            ["#/bulkmail/suppressions", "ri-mail-forbid-line", "Suppressions"],
            ["#/bulkmail/settings", "ri-settings-3-line", "Settings"],
        ];
        return app.components.pageSidebar(
            { className: "bulkmail-sidebar" },
            t.nav(
                { className: "sidebar-content scrollable" },
                t.details(
                    { className: "nav-group", open: true },
                    t.summary({ tabIndex: -1, onfocusout: () => false, onclick: () => false, onkeyup: () => false }, "Bulk mail"),
                    ...links.map(([href, icon, label]) =>
                        t.a(
                            {
                                href,
                                className: () => {
                                    const h = window.location.hash;
                                    const active = href === "#/bulkmail"
                                        ? (h === "#/bulkmail" || h.startsWith("#/bulkmail/campaigns"))
                                        : h.startsWith(href);
                                    return `nav-item ${active ? "active" : ""}`;
                                },
                            },
                            t.i({ className: icon, ariaHidden: true }),
                            t.span({ className: "txt" }, label),
                        )
                    ),
                ),
            ),
        );
    }

    // layout mirrors the stock pages: breadcrumbs with secondary (icon) and primary buttons in the header, a
    // full-width body for lists (like Collections) or a centered wrapper for forms (like Settings), and the
    // footer with an optional total and the credits.
    function layout({ crumbs, secondary = [], primary = [], wide = false, total = null }, ...content) {
        return t.div(
            { className: "page page-bulkmail" },
            sidebar(),
            t.div(
                { className: "page-content full-height" },
                t.header(
                    { className: "page-header flex-nowrap" },
                    t.nav({ className: "breadcrumbs" }, ...crumbs.map((c) => t.div({ className: "breadcrumb-item" }, c))),
                    secondary.length ? t.div({ className: "page-header-secondary-btns" }, ...secondary) : null,
                    primary.length ? t.div({ className: "page-header-primary-btns" }, ...primary) : null,
                ),
                wide ? content : t.div({ className: "wrapper m-b-base" }, ...content),
                t.footer({ className: "page-footer" },
                    total ? t.span({ className: "total-count" }, "Total: ", total) : null,
                    app.components.credits(),
                ),
            ),
        );
    }

    function emptyRow(text, ...children) {
        return t.tr(null, t.td({ colSpan: 99, style: "height:59px" },
            t.div({ className: "sticky-content txt-center txt-hint" }, t.div({ className: "txt-bold" }, text), ...children)));
    }

    function date(value) {
        return value ? app.components.formattedDate({ value, short: true }) : t.span({ className: "txt-hint" }, "N/A");
    }

    function statusLabel(c) {
        return t.span({ className: `label ${statusClass[c.status] || ""}` }, c.status || "draft");
    }

    function topicLabel(c) {
        if (c.transactional) return t.span({ className: "txt-hint" }, "Transactional");
        return c.expand?.topic ? c.expand.topic.name : t.span({ className: "txt-hint" }, "N/A");
    }

    function field(label, input, hint) {
        // like the stock forms: the help text goes under the field box, not inside it
        return t.div(null, t.div({ className: "field" }, t.label({}, label), input), hint ? t.div({ className: "field-help" }, hint) : null);
    }

    // topicPicker is the Topic dropdown campaigns and mail templates share: Transactional, the topics in their order,
    // and "+ New topic", which shows a name box. data.c is the record being edited (transactional, topic); data
    // gets topics, addingTopic and newTopic.
    function topicPicker(data, { editable, onpick = () => {} }) {
        async function load() {
            data.topics = await app.pb.collection(T).getFullList({ sort: "sort,created" });
        }
        function value() {
            return data.c.transactional ? TRANSACTIONAL : (data.c.topic || "");
        }
        function pick(v) {
            onpick();
            if (v === NEW_TOPIC) {
                data.newTopic = "";
                data.addingTopic = true;
                return;
            }
            data.addingTopic = false;
            data.c.transactional = v === TRANSACTIONAL;
            data.c.topic = v === TRANSACTIONAL ? "" : v;
        }
        async function create() {
            const name = (data.newTopic || "").trim();
            if (!name) return;
            try {
                const tp = await app.pb.collection(T).create({ name });
                await load();
                pick(tp.id);
            } catch (err) {
                fail(err);
            }
        }
        function check() {
            if (!data.c.transactional && !data.c.topic) throw new Error("Choose a topic, or Transactional.");
        }
        const fields = () => [
            t.div({ className: "col-lg-6" }, field("Topic",
                app.components.select({
                    required: true,
                    disabled: () => !editable(),
                    options: () => [
                        { value: TRANSACTIONAL, label: "Transactional (account notice)" },
                        ...data.topics.map((tp) => ({ value: tp.id, label: tp.name })),
                        { value: NEW_TOPIC, label: "+ New topic" },
                    ],
                    value: () => data.addingTopic ? NEW_TOPIC : value(),
                    onchange: (sel) => pick(sel?.[0]?.value || ""),
                }),
                () => data.c.transactional
                    ? "Only for notices about someone's account or subscription, such as a billing change; offers and announcements need a topic. Sends with no unsubscribe footer or List-Unsubscribe headers, and to unsubscribed addresses too; bounced, complained and manually suppressed addresses are still skipped."
                    : "Readers can unsubscribe from this topic alone; the footer also links to all their topics.",
            )),
            !data.addingTopic ? t.div({ className: "col-lg-6" }) : t.div({ className: "col-lg-6" }, field("New topic",
                t.div({ className: "flex gap-sm" },
                    t.input({ type: "text", placeholder: "New sponsors", value: "", autofocus: true, // starts empty: reading data.newTopic here would redraw the box on every key
                        oninput: (e) => (data.newTopic = e.target.value),
                        onkeydown: (e) => { if (e.key === "Enter") { e.preventDefault(); create(); } } }),
                    t.button({ type: "button", className: "btn sm", onclick: create }, "Create"),
                    t.button({ type: "button", className: "btn sm transparent", onclick: () => (data.addingTopic = false) }, "Cancel"),
                ),
            )),
        ];
        return { load, check, fields };
    }

    // preview shows a rendered message: subject, recipient and sender, and the HTML in a sandboxed frame
    function previewBox(p) {
        return t.div({ className: "col-lg-12" },
            t.p({}, t.strong({}, p.subject), t.span({ className: "txt-hint" }, ` · to ${p.to} · from ${p.from}`)),
            t.iframe({ className: "bulkmail-preview", sandbox: "", srcdoc: p.html || "<pre>" + p.text + "</pre>", style: "width:100%;height:420px;border:1px solid var(--surfaceAlt2Color);border-radius:var(--borderRadius);background:#fff" }),
        );
    }

    // how a campaign sends: once (at a time, or when started) or every N days, with its next run's time while one waits
    function scheduleText(c) {
        const days = c.repeat_days || 0;
        const every = days ? (repeatOptions(days).find((o) => o.value === String(days))?.label || `Every ${days} days`) : "Once";
        return t.span(null, every, c.status === "scheduled" && c.scheduled_at
            ? t.span({ className: "txt-hint" }, ` · next ${c.scheduled_at.slice(0, 16)} UTC`)
            : null);
    }

    function progress(c) {
        const total = (c.queued || 0) + (c.sent || 0) + (c.skipped || 0) + (c.failed || 0);
        const pct = total ? Math.round(((c.sent + c.skipped + c.failed) / total) * 100) : 0;
        return t.span({ className: "txt-hint" }, `${c.sent || 0} sent · ${c.queued || 0} queued · ${c.skipped || 0} skipped · ${c.failed || 0} failed${total ? ` (${pct}%)` : ""}`);
    }

    // ---------------------------------------------------------------------------------------------------------
    // campaigns list

    app.routes.superuserOnly("#/bulkmail", () => {
        app.store.title = "Mail";
        const data = store({ loading: true, items: [], runs: {} });

        async function load() {
            data.loading = true;
            try {
                const [items, runs] = await Promise.all([
                    app.pb.collection(C).getFullList({ sort: "-created", expand: "topic" }),
                    app.pb.collection(R).getFullList({ fields: "campaign" }),
                ]);
                const counts = {};
                for (const r of runs) counts[r.campaign] = (counts[r.campaign] || 0) + 1;
                data.runs = counts;
                data.items = items;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }

        const remove = (c) => app.modals.confirm(`Delete the campaign "${c.name}"? Its runs and their recipient lists go with it.`, async () => {
            try {
                await app.pb.collection(C).delete(c.id);
                app.toasts.success("Deleted.");
            } catch (err) {
                fail(err);
            }
            await load();
        });

        async function create() {
            try {
                const c = await app.pb.collection(C).create({
                    name: "Untitled campaign",
                    status: "draft",
                    audience: { collection: "users", filter: "verified = true", email_field: "email" },
                    vars: {},
                });
                window.location.hash = "#/bulkmail/campaigns/" + c.id;
            } catch (err) {
                fail(err);
            }
        }

        load();

        const newButton = (cls) => t.button({ type: "button", className: cls, onclick: create },
            t.i({ className: "ri-add-line", ariaHidden: true }), t.span({ className: "txt" }, "New campaign"));

        return layout({
            crumbs: ["Mail", "Campaigns"],
            secondary: [app.components.refreshButton({ onclick: load })],
            primary: [newButton("btn")],
            wide: true,
            total: () => data.items.length,
        },
            t.div({ className: "page-table-wrapper m-t-sm" },
                t.table({ className: "responsive-table" },
                    t.thead({ className: "sticky" }, t.tr(null,
                        t.th(null, "Name"), t.th(null, "Topic"), t.th(null, "Status"), t.th(null, "Schedule"), t.th(null, "Runs"),
                        t.th(null, "Sent so far"), t.th(null, "Updated"), t.th({ className: "col-type-action min-width" }))),
                    t.tbody(null, () => {
                        if (!data.items.length) {
                            return data.loading
                                ? t.tr(null, t.td({ colSpan: 99, style: "height:59px" }, t.span({ className: "skeleton-loader" })))
                                : emptyRow("No campaigns yet.", newButton("btn secondary expanded-lg m-t-10"));
                        }
                        return data.items.map((c) => {
                            const open = () => (window.location.hash = "#/bulkmail/campaigns/" + c.id);
                            return t.tr({ tabIndex: 0, className: "handle", onclick: open,
                                onkeypress: (e) => { if (e.key == "Enter" || e.key == " ") { e.preventDefault(); open(); } } },
                                t.td({ className: "txt-bold" }, c.name),
                                t.td(null, topicLabel(c)),
                                t.td(null, statusLabel(c)),
                                t.td(null, scheduleText(c)),
                                t.td(null, String(data.runs[c.id] || 0)),
                                t.td(null, progress(c)),
                                t.td(null, date(c.updated)),
                                t.td({ className: "col-type-action min-width" }, t.button({
                                    type: "button", className: "btn sm circle transparent danger",
                                    disabled: c.status === "sending",
                                    title: c.status === "sending" ? "Pause or cancel it to delete it" : "Delete",
                                    onclick: (e) => { e.stopPropagation(); remove(c); },
                                    onkeypress: (e) => e.stopPropagation(),
                                }, t.i({ className: "ri-delete-bin-line", ariaHidden: true }))),
                            );
                        });
                    }),
                ),
            ),
        );
    });

    // ---------------------------------------------------------------------------------------------------------
    // campaign editor and progress

    // the Repeat choices; a period set some other way (the API) is listed too, so it shows as it is
    function repeatOptions(current) {
        const presets = [[0, "Don't repeat"], [1, "Every day"], [3, "Every 3 days"], [7, "Every week"],
            [14, "Every 2 weeks"], [21, "Every 3 weeks"], [30, "Every 30 days"]];
        if (current > 0 && !presets.some(([d]) => d === current)) {
            presets.push([current, `Every ${current} days`]);
            presets.sort((a, b) => a[0] - b[0]);
        }
        return presets.map(([d, label]) => ({ value: String(d), label }));
    }

    const TABS = [["general", "General"], ["content", "Content"], ["audience", "Audience"], ["vars", "Variables"],
        ["schedule", "Schedule"], ["test", "Test"], ["runs", "Runs"]];

    app.routes.superuserOnly("#/bulkmail/campaigns/{id}", (route) => {
        const id = route.params.id;
        app.store.title = "Campaign";
        const data = store({
            tab: TABS.some(([k]) => k === route.query.tab?.[0]) ? route.query.tab[0] : "general", // query values are lists
            loading: true,
            busy: false,
            c: null,
            useSQL: false,
            audienceJSON: "",
            vars: [], // [{ name, type: "text" | "number" | "sql" | "json", value }]
            count: null,
            preview: null,
            runs: [],
            collections: [],
            topics: [],
            addingTopic: false, // "+ New topic" picked: show the name box
            newTopic: "", // the name being typed
        });
        let unsubscribe, unsubscribeRuns;

        // the tab is in the address (?tab=), so a reload or a link back from a run opens it; replaceState keeps edits
        function pickTab(key) {
            data.tab = key;
            history.replaceState(null, "", `#/bulkmail/campaigns/${id}${key === "general" ? "" : "?tab=" + key}`);
        }

        function editable() {
            return data.c && ["draft", "paused", "done", "scheduled"].includes(data.c.status);
        }
        const topics = topicPicker(data, { editable, onpick: () => (data.count = null) });

        function init(c) {
            data.c = c;
            const a = c.audience || {};
            data.useSQL = !!a.sql;
            data.audienceJSON = JSON.stringify(a);
            data.vars = Object.entries(c.vars || {}).map(([name, v]) => varRow(name, v));
            app.store.title = c.name;
        }

        async function load() {
            try {
                init(await app.pb.collection(C).getOne(id));
                await topics.load();
                // collections and views: a view can shape exactly the audience and template data a campaign needs
                data.collections = (await app.pb.collections.getFullList({ sort: "name" }))
                    .filter((c) => !c.name.startsWith("_"));
                unsubscribe = await app.pb.collection(C).subscribe(id, (e) => {
                    if (e.action === "update") {
                        Object.assign(data.c, {
                            status: e.record.status, status_reason: e.record.status_reason, scheduled_at: e.record.scheduled_at,
                            queued: e.record.queued, sent: e.record.sent, skipped: e.record.skipped, failed: e.record.failed,
                        });
                    }
                });
                unsubscribeRuns = await app.pb.collection(R).subscribe("*", (e) => {
                    const i = data.runs.findIndex((r) => r.id === e.record.id);
                    if (e.action === "delete") {
                        if (i >= 0) data.runs.splice(i, 1);
                    } else if (i >= 0) {
                        data.runs[i] = e.record;
                    } else {
                        data.runs.push(e.record);
                        data.runs.sort((a, b) => a.n - b.n);
                    }
                }, { filter: app.pb.filter("campaign = {:id}", { id }) });
                loadRuns();
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }

        async function loadRuns() {
            try {
                data.runs = await app.pb.collection(R).getFullList({ filter: app.pb.filter("campaign = {:id}", { id }), sort: "n" });
            } catch (err) {
                fail(err);
            }
        }

        function audience() {
            try {
                return JSON.parse(data.audienceJSON || "{}");
            } catch (_) {
                return {};
            }
        }
        // fields that can hold the address (same rule as the Go side): email and text, plus json on views
        function emailFields(name) {
            const col = data.collections.find((c) => c.name === name);
            if (!col) return [];
            return col.fields
                .filter((f) => f.name !== "id" && f.name !== "tokenKey" &&
                    (f.type === "email" || f.type === "text" || (f.type === "json" && col.type === "view")))
                .sort((a, b) => (a.type === "email" ? 0 : 1) - (b.type === "email" ? 0 : 1));
        }
        function pickCollection(name) {
            const fields = emailFields(name);
            const cur = audience().email_field;
            const keep = fields.find((f) => f.name === cur) || fields.find((f) => f.name === "email") || fields[0];
            const filter = name === audience().collection ? audience().filter : ""; // a filter is per collection
            setAudience({ collection: name, email_field: keep?.name || "", filter });
        }
        function setAudience(patch) {
            data.audienceJSON = JSON.stringify({ ...audience(), ...patch });
            data.count = null;
        }

        // vars: what's stored is {name: value}, or {name: {sql: "..."}} for a value a query computes when sending starts
        const varTypes = [
            { value: "text", label: "Text" },
            { value: "number", label: "Number" },
            { value: "sql", label: "SQL" },
            { value: "json", label: "JSON" },
        ];
        function varRow(name, v) {
            if (v && typeof v === "object" && !Array.isArray(v) && typeof v.sql === "string") return { name, type: "sql", value: v.sql };
            if (typeof v === "string") return { name, type: "text", value: v };
            if (typeof v === "number") return { name, type: "number", value: String(v) };
            return { name, type: "json", value: JSON.stringify(v) };
        }
        function varsValue() {
            const out = {};
            for (const v of data.vars) {
                const name = v.name.trim();
                if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(name)) throw new Error(`"${name}" isn't a var name: use letters, digits and _, starting with a letter.`);
                if (name in out || name === "record" || name === "campaign" || name === "email") throw new Error(`The var name "${name}" is taken.`);
                switch (v.type) {
                    case "text": out[name] = v.value; break;
                    case "number":
                        if (v.value.trim() === "" || !Number.isFinite(Number(v.value))) throw new Error(`The var "${name}" needs a number.`);
                        out[name] = Number(v.value);
                        break;
                    case "sql":
                        if (!v.value.trim()) throw new Error(`The var "${name}" needs a query.`);
                        out[name] = { sql: v.value };
                        break;
                    default:
                        try { out[name] = JSON.parse(v.value); } catch (_) { throw new Error(`The var "${name}" isn't valid JSON.`); }
                }
            }
            return out;
        }

        async function save() {
            let vars;
            try {
                vars = varsValue();
                topics.check();
            } catch (err) {
                app.toasts.error(err.message);
                return false;
            }
            const a = audience();
            if (data.useSQL) {
                delete a.collection; delete a.filter;
            } else {
                delete a.sql;
            }
            try {
                init(await app.pb.collection(C).update(id, {
                    name: data.c.name, subject: data.c.subject, html: data.c.html, text: data.c.text,
                    test_to: data.c.test_to, rate_per_sec: data.c.rate_per_sec || 0,
                    scheduled_at: data.c.scheduled_at || "",
                    repeat_days: data.c.repeat_days || 0, repeat_until: data.c.repeat_days ? data.c.repeat_until || "" : "",
                    transactional: !!data.c.transactional, topic: data.c.transactional ? "" : data.c.topic || "",
                    audience: a, vars,
                }));
                return true;
            } catch (err) {
                fail(err);
                return false;
            }
        }

        async function run(label, fn) {
            if (data.busy) return;
            data.busy = true;
            try {
                await fn();
            } catch (err) {
                fail(err);
            }
            data.busy = false;
        }

        const doSave = () => run("save", async () => { if (await save()) app.toasts.success("Saved."); });
        const doCount = () => run("count", async () => {
            data.count = await api("count", { audience: audience(), transactional: !!data.c.transactional, topic: data.c.transactional ? "" : data.c.topic || "" });
        });
        const doPreview = () => run("preview", async () => {
            if (await save()) data.preview = await api("preview", { campaign: id });
        });
        const doTest = () => run("test", async () => {
            if (await save()) {
                await api("test", { campaign: id });
                app.toasts.success("Test sent to " + (data.c.test_to || app.store.superuser?.email || "the test address") + ".");
            }
        });
        const action = (name, confirmText) => () => {
            const go = () => run(name, async () => {
                if (name === "start" && !(await save())) return;
                init((await api(name, { campaign: id })).campaign);
                loadRuns();
            });
            if (confirmText) {
                app.modals.confirm(confirmText, go);
            } else {
                go();
            }
        };

        function text(key, attrs = {}) {
            return t.input({
                type: "text", ...attrs,
                disabled: () => !editable(),
                value: () => data.c[key] ?? "",
                oninput: (e) => (data.c[key] = e.target.value),
            });
        }

        load();

        return t.div({ className: "page-bulkmail-campaign", onunmount: () => { unsubscribe?.(); unsubscribeRuns?.(); } },
            layout({
                crumbs: [t.a({ href: "#/bulkmail" }, "Mail"), () => app.store.title],
                secondary: [
                    t.button({ type: "button", className: "btn sm circle transparent danger",
                        disabled: () => data.c?.status === "sending",
                        title: () => data.c?.status === "sending" ? "Pause or cancel it to delete it" : "Delete",
                        onclick: () => app.modals.confirm("Delete this campaign? Its runs and their recipient lists go with it.", () => run("delete", async () => {
                            await app.pb.collection(C).delete(id);
                            window.location.hash = "#/bulkmail";
                        })) },
                        t.i({ className: "ri-delete-bin-line", ariaHidden: true })),
                ],
                primary: [
                    () => !data.c ? null : (["draft", "done"].includes(data.c.status)
                                ? t.button({ type: "button", className: "btn success", onclick: action("start", data.c.status === "done"
                                    ? "Send to new matches? Its last run mails only addresses it hasn't mailed yet."
                                    : "Start sending this campaign to its audience?") },
                                t.i({ className: "ri-send-plane-line" }), t.span({ className: "txt" }, data.c.scheduled_at ? "Schedule" : "Send"))
                                : null),
                    () => !data.c ? null : (["sending", "scheduled"].includes(data.c.status)
                                ? t.button({ type: "button", className: "btn warning", onclick: action("pause") }, t.span({ className: "txt" }, "Pause"))
                                : null),
                    () => !data.c ? null : (data.c.status === "paused"
                                ? t.button({ type: "button", className: "btn success", onclick: action("resume") }, t.span({ className: "txt" }, "Resume"))
                                : null),
                    () => !data.c ? null : (["sending", "scheduled", "paused"].includes(data.c.status)
                                ? t.button({ type: "button", className: "btn danger transparent", onclick: action("cancel", "Cancel this campaign? Queued recipients won't be mailed, and no more runs are scheduled.") }, t.span({ className: "txt" }, "Cancel"))
                                : null),
                ],
            },
                () => {
                    if (data.loading || !data.c) {
                        return t.div({ className: "block txt-center" }, t.span({ className: "loader lg" }));
                    }
                    const c = data.c;
                    return t.div(
                        { className: "grid", inert: () => data.busy },

                        // status bar
                        t.div(
                            { className: "col-lg-12 flex flex-wrap gap-sm" },
                            () => statusLabel(data.c),
                            () => progress(data.c),
                            () => data.c.status_reason ? t.span({ className: "txt-hint" }, "· " + data.c.status_reason) : null,
                            () => t.span({ className: "txt-hint" }, "·"),
                            () => scheduleText(data.c),
                        ),

                        t.div({ className: "col-lg-12" }, t.nav({ className: "tabs-header" },
                            ...TABS.map(([key, label]) => t.button({
                                type: "button",
                                className: () => `tab-item ${data.tab === key ? "active" : ""}`,
                                onclick: () => pickTab(key),
                            }, t.span({ className: "txt" }, key === "runs" ? () => `${label} (${data.runs.length})` : label))),
                        )),

                        () => data.tab !== "general" ? null : t.div({ className: "col-lg-12" }, t.div({ className: "grid" },
                            t.div({ className: "col-lg-12" }, field("Name", text("name", { required: true }))),
                            topics.fields,
                            t.div({ className: "col-lg-6" }, field("Max per second", t.input({
                                type: "number", min: 0, step: "any", disabled: () => !editable(),
                                value: () => data.c.rate_per_sec || "",
                                oninput: (e) => (data.c.rate_per_sec = parseFloat(e.target.value) || 0),
                            }), "Can only lower the app's limit.")),
                        )),

                        () => data.tab !== "content" ? null : t.div({ className: "col-lg-12" }, t.div({ className: "grid" },
                            t.div({ className: "col-lg-12" }, field("Subject", text("subject"), "Placeholders: {{record.field}}, {{campaign.name}}, vars.")),
                            t.div({ className: "col-lg-12" }, field("Body",
                                app.components.tinymce({
                                    value: () => c.html || "",
                                    disabled: () => !editable(),
                                    onchange: (v) => (data.c.html = v),
                                }),
                                "{{record.name}} per recipient, {{if record.field}}…{{else}}…{{end}} blocks, {{topic}}, {{unsubscribe_url}}, {{settings_url}}. An unsubscribe footer is added unless it's transactional.",
                            )),
                            t.div({ className: "col-lg-12 flex gap-sm" },
                                t.button({ type: "button", className: "btn outline", onclick: doPreview },
                                    t.i({ className: "ri-eye-line", ariaHidden: true }), t.span({ className: "txt" }, () => data.preview ? "Refresh preview" : "Preview")),
                                t.span({ className: "txt-hint" }, "Saves, then renders it for the first recipient."),
                            ),
                            () => data.preview ? previewBox(data.preview) : null,
                        )),

                        () => data.tab !== "audience" ? null : t.div({ className: "col-lg-12" }, t.div({ className: "grid" },
                            t.div({ className: "col-lg-12" },
                                t.div({ className: "flex gap-sm" },
                                    t.h6({}, "Audience"),
                                    t.div({ className: "flex-fill" }),
                                    t.button({ type: "button", className: () => `btn sm ${data.useSQL ? "transparent" : "secondary"}`, onclick: () => (data.useSQL = false) }, "Filter"),
                                    t.button({ type: "button", className: () => `btn sm ${data.useSQL ? "secondary" : "transparent"}`, onclick: () => (data.useSQL = true) }, "SQL"),
                                ),
                            ),
                            () => data.useSQL
                                ? t.div({ className: "col-lg-12" }, field("Read-only SELECT",
                                    t.textarea({
                                        rows: 4, className: "txt-mono", disabled: () => !editable(),
                                        value: () => audience().sql || "",
                                        oninput: (e) => setAudience({ sql: e.target.value }),
                                    }),
                                    "Must return an email column; id and any other columns are available as {{record.column}}.",
                                ))
                                : [
                                    t.div({ className: "col-lg-4" }, field("Collection",
                                        app.components.select({
                                            disabled: () => !editable(),
                                            options: () => data.collections.map((col) => ({ value: col.name, label: col.type === "view" ? `${col.name} (view)` : col.name })),
                                            value: () => audience().collection || "",
                                            onchange: (sel) => pickCollection(sel?.[0]?.value || ""),
                                        }),
                                        "A collection or a view. A view can join and compute exactly the data a campaign needs; its columns are {{record.column}}.",
                                    )),
                                    t.div({ className: "col-lg-5" }, field("Filter",
                                        t.input({
                                            type: "text", disabled: () => !editable(),
                                            placeholder: () => emailFields(audience().collection).length && data.collections.find((c) => c.name === audience().collection)?.type === "auth" ? "verified = true" : "Optional",
                                            value: () => audience().filter || "",
                                            oninput: (e) => setAudience({ filter: e.target.value }),
                                        }),
                                        "Same syntax as API rules.",
                                    )),
                                    t.div({ className: "col-lg-3" }, field("Email field",
                                        app.components.select({
                                            disabled: () => !editable(),
                                            options: () => emailFields(audience().collection).map((f) => ({ value: f.name, label: `${f.name} (${f.type})` })),
                                            value: () => audience().email_field || "email",
                                            noItemsFoundText: "No email or text fields",
                                            onchange: (sel) => setAudience({ email_field: sel?.[0]?.value || "" }),
                                        }),
                                    )),
                                ],
                            t.div({ className: "col-lg-12 flex gap-sm" },
                                t.button({ type: "button", className: "btn secondary sm", onclick: doCount }, "Count recipients"),
                                () => data.count
                                    ? t.span({ className: "txt-hint" }, `${data.count.count} recipients (${data.count.suppressed} suppressed)${data.count.sample?.length ? ": " + data.count.sample.join(", ") + "…" : ""}`)
                                    : null,
                            ),
                        )),

                        () => data.tab !== "vars" ? null : t.div({ className: "col-lg-12" }, t.div({ className: "grid" },
                            t.div({ className: "col-lg-12" }, t.p({ className: "txt-hint" },
                                "Values every message can use as {{name}}. An SQL var is a read-only SELECT whose first row's value column is computed once, when sending starts.")),
                            () => data.vars.map((v, i) => t.div({ className: "col-lg-12" }, t.div({ className: "grid" },
                                t.div({ className: "col-lg-3" }, field("Name", t.input({
                                    type: "text", placeholder: "promo", disabled: () => !editable(),
                                    value: () => v.name, oninput: (e) => (v.name = e.target.value),
                                }))),
                                t.div({ className: "col-lg-2" }, field("Type", app.components.select({
                                    required: true,
                                    disabled: () => !editable(),
                                    options: varTypes,
                                    value: () => v.type,
                                    onchange: (sel) => (v.type = sel?.[0]?.value || "text"),
                                }))),
                                t.div({ className: "col-lg-6" }, () => v.type === "sql"
                                    ? field("Query", t.textarea({
                                        rows: 2, className: "txt-mono", disabled: () => !editable(),
                                        placeholder: "SELECT COUNT(*) AS value FROM users",
                                        value: () => v.value, oninput: (e) => (v.value = e.target.value),
                                    }))
                                    : field("Value", t.input({
                                        type: "text", className: () => v.type === "json" ? "txt-mono" : "", disabled: () => !editable(),
                                        placeholder: v.type === "number" ? "10" : v.type === "json" ? '["a", "b"]' : "",
                                        value: () => v.value, oninput: (e) => (v.value = e.target.value),
                                    }))),
                                t.div({ className: "col-lg-1 flex" }, t.button({
                                    type: "button", className: "btn sm circle transparent danger m-t-sm", title: "Remove",
                                    disabled: () => !editable(), onclick: () => data.vars.splice(i, 1),
                                }, t.i({ className: "ri-delete-bin-line", ariaHidden: true }))),
                            ))),
                            t.div({ className: "col-lg-12" }, t.button({
                                type: "button", className: "btn sm secondary", disabled: () => !editable(),
                                onclick: () => data.vars.push({ name: "", type: "text", value: "" }),
                            }, t.i({ className: "ri-add-line", ariaHidden: true }), t.span({ className: "txt" }, "New var"))),
                        )),

                        () => data.tab !== "schedule" ? null : t.div({ className: "col-lg-12" }, t.div({ className: "grid" },
                            t.div({ className: "col-lg-4" }, field("Schedule (UTC)", t.input({
                                type: "datetime-local", disabled: () => !editable(),
                                value: () => (data.c.scheduled_at || "").replace(" ", "T").slice(0, 16),
                                onchange: (e) => (data.c.scheduled_at = e.target.value ? e.target.value.replace("T", " ") + ":00.000Z" : ""),
                            }), "Empty sends right away.")),
                            t.div({ className: "col-lg-4" }, field("Repeat", app.components.select({
                                required: true,
                                disabled: () => !editable(),
                                options: repeatOptions(data.c.repeat_days || 0),
                                value: () => String(data.c.repeat_days || 0),
                                onchange: (sel) => (data.c.repeat_days = parseInt(sel?.[0]?.value, 10) || 0),
                            }), "The next run is scheduled when one starts. Each run checks the audience again when it starts.")),
                            () => data.c.repeat_days
                                ? t.div({ className: "col-lg-4" }, field("Repeat until (UTC)", t.input({
                                    type: "datetime-local", disabled: () => !editable(),
                                    value: () => (data.c.repeat_until || "").replace(" ", "T").slice(0, 16),
                                    onchange: (e) => (data.c.repeat_until = e.target.value ? e.target.value.replace("T", " ") + ":00.000Z" : ""),
                                }), "Empty repeats until you cancel the campaign."))
                                : t.div({ className: "col-lg-4" }),
                        )),

                        () => data.tab !== "test" ? null : t.div({ className: "col-lg-12" }, t.div({ className: "grid" },
                            t.div({ className: "col-lg-6" }, field("Test address", text("test_to", { placeholder: app.store.superuser?.email || "you@example.com" }), "Empty sends tests to you.")),
                            t.div({ className: "col-lg-12 flex gap-sm" },
                                t.button({ type: "button", className: "btn outline", onclick: doTest },
                                    t.i({ className: "ri-mail-send-line", ariaHidden: true }), t.span({ className: "txt" }, "Send test")),
                                t.span({ className: "txt-hint" }, "Saves, then sends one message as the first recipient would get it."),
                            ),
                        )),

                        () => data.tab !== "runs" ? null : t.div({ className: "col-lg-12" }, t.div({ className: "grid" },
                            t.div({ className: "col-lg-12" }, t.table({ className: "responsive-table" },
                                t.thead(null, t.tr(null, t.th(null, "Run"), t.th(null, "Status"), t.th(null, "Scheduled"),
                                    t.th(null, "Started"), t.th(null, "Finished"), t.th(null, "Progress"))),
                                t.tbody(null, () => !data.runs.length
                                    ? emptyRow("Not sent yet.")
                                    : data.runs.map((r) => {
                                        const open = () => (window.location.hash = `#/bulkmail/campaigns/${id}/runs/${r.id}`);
                                        return t.tr({ tabIndex: 0, className: "handle", onclick: open,
                                            onkeypress: (e) => { if (e.key == "Enter" || e.key == " ") { e.preventDefault(); open(); } } },
                                            t.td({ className: "txt-bold" }, "#" + r.n),
                                            t.td(null, statusLabel(r), r.status_reason ? t.div({ className: "txt-hint txt-sm" }, r.status_reason) : null),
                                            t.td(null, date(r.scheduled_at)),
                                            t.td(null, date(r.started_at)),
                                            t.td(null, date(r.finished_at)),
                                            t.td(null, progress(r)),
                                        );
                                    })),
                            )),
                        )),

                        () => data.tab === "runs" ? null : [
                            t.div({ className: "col-lg-12" }, t.hr()),
                            t.div({ className: "col-lg-12 flex gap-sm" },
                                t.div({ className: "m-r-auto" }),
                                t.button({ type: "button", className: "btn expanded", disabled: () => !editable(), onclick: doSave },
                                    t.span({ className: "txt" }, "Save changes")),
                            ),
                        ],
                    );
                },
            ),
        );
    });

    // ---------------------------------------------------------------------------------------------------------
    // a run: one send of a campaign, and who it went to

    app.routes.superuserOnly("#/bulkmail/campaigns/{id}/runs/{run}", (route) => {
        const { id, run: runId } = route.params;
        app.store.title = "Run";
        const data = store({ loading: true, c: null, r: null, ledger: [], total: 0, ledgerFilter: "" });
        let unsubscribe;

        async function load() {
            try {
                const [c, r] = await Promise.all([app.pb.collection(C).getOne(id), app.pb.collection(R).getOne(runId)]);
                data.c = c;
                data.r = r;
                app.store.title = `${c.name} · run #${r.n}`;
                unsubscribe = await app.pb.collection(R).subscribe(runId, (e) => {
                    if (e.action === "update") data.r = e.record;
                });
                loadLedger();
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }

        async function loadLedger() {
            try {
                const res = await app.pb.collection(S).getList(1, 100, {
                    filter: app.pb.filter("run = {:run}" + (data.ledgerFilter ? " && status = {:st}" : ""), { run: runId, st: data.ledgerFilter }),
                    sort: "-updated",
                });
                data.ledger = res.items;
                data.total = res.totalItems;
            } catch (err) {
                fail(err);
            }
        }

        load();

        return t.div({ className: "page-bulkmail-run", onunmount: () => unsubscribe?.() },
            layout({
                crumbs: [t.a({ href: "#/bulkmail" }, "Mail"), () => data.c ? t.a({ href: `#/bulkmail/campaigns/${id}?tab=runs` }, data.c.name) : "Campaign",
                    () => data.r ? `Run #${data.r.n}` : "Run"],
            },
                () => {
                    if (data.loading || !data.r) {
                        return t.div({ className: "block txt-center" }, t.span({ className: "loader lg" }));
                    }
                    return t.div({ className: "grid" },
                        t.div({ className: "col-lg-12 flex flex-wrap gap-sm" },
                            () => statusLabel(data.r),
                            () => progress(data.r),
                            () => data.r.status_reason ? t.span({ className: "txt-hint" }, "· " + data.r.status_reason) : null,
                        ),
                        t.div({ className: "col-lg-4" }, field("Scheduled", t.div({ className: "txt-bold" }, () => date(data.r.scheduled_at)))),
                        t.div({ className: "col-lg-4" }, field("Started", t.div({ className: "txt-bold" }, () => date(data.r.started_at)))),
                        t.div({ className: "col-lg-4" }, field("Finished", t.div({ className: "txt-bold" }, () => date(data.r.finished_at)))),

                        t.div({ className: "col-lg-12 flex gap-sm m-t-base" },
                            t.h6({}, "Recipients"),
                            t.span({ className: "txt-hint" }, () => data.total > data.ledger.length ? `latest ${data.ledger.length} of ${data.total}` : ""),
                            t.div({ className: "flex-fill" }),
                            app.components.refreshButton({ className: "btn sm transparent secondary circle rotate-btn", onclick: loadLedger }),
                            t.div({ style: "width:160px" }, app.components.select({
                                options: ["", "queued", "sent", "skipped", "failed"].map((v) => ({ value: v, label: v || "All statuses" })),
                                value: () => data.ledgerFilter,
                                onchange: (sel) => { data.ledgerFilter = sel?.[0]?.value || ""; loadLedger(); },
                            })),
                        ),
                        t.div({ className: "col-lg-12" }, t.table({ className: "responsive-table" },
                            t.thead(null, t.tr(null, t.th(null, "Email"), t.th(null, "Status"), t.th(null, "Reason"), t.th(null, "Sent"))),
                            t.tbody(null, () => !data.ledger.length
                                ? emptyRow(data.ledgerFilter ? `No ${data.ledgerFilter} recipients.`
                                    : data.r.status === "scheduled" || (data.r.status === "paused" && !data.r.started_at)
                                        ? "Nobody yet: the audience is looked up when the run starts."
                                        : "Nobody queued.")
                                : data.ledger.map((s) => t.tr(null,
                                    t.td(null, s.email),
                                    t.td(null, t.span({ className: `label ${s.status === "sent" ? "success" : s.status === "failed" ? "danger" : ""}` }, s.status)),
                                    t.td({ className: "txt-hint" }, s.reason || ""),
                                    t.td(null, date(s.sent_at)),
                                ))),
                        )),
                    );
                },
            ),
        );
    });

    // ---------------------------------------------------------------------------------------------------------
    // mail templates: mail that code sends to whoever it names ($bulkmail.send), with no audience or schedule

    function sendLabel(s) {
        const cls = { sent: "success", failed: "danger", held: "info", queued: "warning", canceled: "" }[s.status] || "";
        return t.span({ className: `label ${cls}` }, s.status);
    }

    // sends7d counts each template's sends (any status) in the last 7 days
    async function sends7d() {
        const since = new Date(Date.now() - 7 * 864e5).toISOString().replace("T", " ");
        const rows = await app.pb.collection(TS).getFullList({ fields: "template", filter: app.pb.filter("created >= {:since}", { since }) });
        return rows.reduce((m, r) => ((m[r.template] = (m[r.template] || 0) + 1), m), {});
    }

    app.routes.superuserOnly("#/bulkmail/templates", () => {
        app.store.title = "Templates";
        const data = store({ loading: true, items: [], counts: {} });

        async function load() {
            data.loading = true;
            try {
                const [items, counts] = await Promise.all([
                    app.pb.collection(TP).getFullList({ sort: "name", expand: "topic" }),
                    sends7d(),
                ]);
                data.items = items;
                data.counts = counts;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }

        async function create() {
            try {
                let name = "new-template";
                for (let n = 2; data.items.some((x) => x.name === name); n++) name = "new-template-" + n;
                const tp = await app.pb.collection(TP).create({ name, transactional: true, vars: {} });
                window.location.hash = "#/bulkmail/templates/" + tp.id;
            } catch (err) {
                fail(err);
            }
        }

        load();

        const newButton = (cls) => t.button({ type: "button", className: cls, onclick: create },
            t.i({ className: "ri-add-line", ariaHidden: true }), t.span({ className: "txt" }, "New template"));

        return layout({
            crumbs: ["Mail", "Templates"],
            secondary: [app.components.refreshButton({ onclick: load })],
            primary: [newButton("btn")],
            wide: true,
            total: () => data.items.length,
        },
            t.p({ className: "txt-hint m-b-sm" }, "Mail templates are mail your code sends to whoever it names, when it names them: a welcome when an account is verified, a notice when a talk is accepted. They have no audience or schedule; campaigns do."),
            t.div({ className: "page-table-wrapper" },
                t.table({ className: "responsive-table" },
                    t.thead({ className: "sticky" }, t.tr(null,
                        t.th(null, "Name"), t.th(null, "Topic"), t.th(null, "Sends (7 days)"), t.th(null, "Status"), t.th(null, "Updated"))),
                    t.tbody(null, () => {
                        if (!data.items.length) {
                            return data.loading
                                ? t.tr(null, t.td({ colSpan: 99, style: "height:59px" }, t.span({ className: "skeleton-loader" })))
                                : emptyRow("No mail templates yet.", newButton("btn secondary expanded-lg m-t-10"));
                        }
                        return data.items.map((tp) => {
                            const open = () => (window.location.hash = "#/bulkmail/templates/" + tp.id);
                            return t.tr({ tabIndex: 0, className: "handle", onclick: open,
                                onkeypress: (e) => { if (e.key == "Enter" || e.key == " ") { e.preventDefault(); open(); } } },
                                t.td({ className: "txt-bold txt-mono" }, tp.name),
                                t.td(null, topicLabel(tp)),
                                t.td(null, String(data.counts[tp.id] || 0)),
                                t.td(null, tp.paused ? t.span({ className: "label warning" }, "paused") : t.span({ className: "label success" }, "active")),
                                t.td(null, date(tp.updated)),
                            );
                        });
                    }),
                ),
            ),
        );
    });

    app.routes.superuserOnly("#/bulkmail/templates/{id}", (route) => {
        const id = route.params.id;
        app.store.title = "Template";
        const data = store({
            loading: true,
            busy: false,
            c: null,
            varsJSON: "{}",
            topics: [],
            addingTopic: false,
            newTopic: "",
            collections: [],
            aboutCollection: "", // "" : an address
            aboutId: "",
            aboutEmail: "",
            testTo: app.store.superuser?.email || "",
            preview: null,
            sends: [],
            sendsFilter: "",
        });
        let unsubscribe;
        const editable = () => !!data.c;
        const topics = topicPicker(data, { editable });

        function init(c) {
            data.c = c;
            data.varsJSON = JSON.stringify(c.vars || {}, null, 2);
            app.store.title = c.name;
        }

        async function load() {
            try {
                init(await app.pb.collection(TP).getOne(id));
                await topics.load();
                data.collections = (await app.pb.collections.getFullList({ sort: "name" }))
                    .filter((c) => !c.name.startsWith("_") && c.type !== "view");
                const users = data.collections.find((c) => c.name === "users");
                data.aboutCollection = users ? "users" : "";
                unsubscribe = await app.pb.collection(TS).subscribe("*", (e) => {
                    if (e.record.template === id) loadSends();
                });
                loadSends();
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }

        async function loadSends() {
            try {
                data.sends = (await app.pb.collection(TS).getList(1, 50, {
                    filter: app.pb.filter("template = {:id}" + (data.sendsFilter ? " && status = {:st}" : ""), { id, st: data.sendsFilter }),
                    sort: "-created",
                })).items;
            } catch (err) {
                fail(err);
            }
        }

        function varsValue() {
            let v;
            try {
                v = JSON.parse(data.varsJSON || "{}");
            } catch (_) {
                throw new Error("Default vars aren't valid JSON.");
            }
            if (!v || typeof v !== "object" || Array.isArray(v)) throw new Error('Default vars must be an object, such as {"name": "value"}.');
            return v;
        }

        async function save() {
            let vars;
            try {
                vars = varsValue();
                topics.check();
                if (!/^[A-Za-z0-9][A-Za-z0-9_.-]*$/.test(data.c.name || "")) throw new Error("Name it with letters, digits, - _ and . (code sends it by this name).");
            } catch (err) {
                app.toasts.error(err.message);
                return false;
            }
            try {
                init(await app.pb.collection(TP).update(id, {
                    name: data.c.name, subject: data.c.subject, html: data.c.html,
                    transactional: !!data.c.transactional, topic: data.c.transactional ? "" : data.c.topic || "", vars,
                }));
                return true;
            } catch (err) {
                fail(err);
                return false;
            }
        }

        async function run(fn) {
            if (data.busy) return;
            data.busy = true;
            try {
                await fn();
            } catch (err) {
                fail(err);
            }
            data.busy = false;
        }

        // who Preview and Send test render for: a record, an address, or (neither) a stand-in
        function about() {
            if (data.aboutCollection) return data.aboutId ? { collection: data.aboutCollection, id: data.aboutId } : null;
            return data.aboutEmail.trim() || null;
        }
        const pickRecord = () => app.modals.openRecordsPicker({
            collection: data.aboutCollection,
            selectedIds: data.aboutId ? [data.aboutId] : [],
            maxSelect: 1,
            onselect: (records) => (data.aboutId = records[0]?.id || ""),
        });

        const doSave = () => run(async () => { if (await save()) app.toasts.success("Saved."); });
        const doPreview = () => run(async () => {
            if (await save()) data.preview = await ext("templates/preview", { template: id, about: about() });
        });
        const doTest = () => run(async () => {
            if (await save()) {
                await ext("templates/test", { template: id, about: about(), to: data.testTo });
                app.toasts.success("Test sent to " + data.testTo + ".");
            }
        });
        const doPause = (paused) => () => run(async () => {
            init(await app.pb.collection(TP).update(id, { paused, paused_reason: "" }));
            app.toasts.success(paused ? "Paused: sends queue and wait." : "Unpaused: queued sends go out.");
        });
        const cancelSend = (s) => app.modals.confirm(`Cancel the send to ${s.email}?`, () => run(async () => {
            await ext("templates/cancel", { send: s.id });
            loadSends();
        }));
        const remove = () => app.modals.confirm("Delete this mail template? Code that sends it will fail, and its sends go with it.", () => run(async () => {
            await app.pb.collection(TP).delete(id);
            window.location.hash = "#/bulkmail/templates";
        }));

        function text(key, attrs = {}) {
            return t.input({
                type: "text", ...attrs,
                value: () => data.c[key] ?? "",
                oninput: (e) => (data.c[key] = e.target.value),
            });
        }

        load();

        return t.div({ className: "page-bulkmail-template", onunmount: () => unsubscribe?.() },
            layout({
                crumbs: [t.a({ href: "#/bulkmail" }, "Mail"), t.a({ href: "#/bulkmail/templates" }, "Templates"), () => app.store.title],
                secondary: [
                    t.button({ type: "button", className: "btn sm circle transparent danger", title: "Delete", onclick: remove },
                        t.i({ className: "ri-delete-bin-line", ariaHidden: true })),
                ],
                primary: [
                    // one button whose look follows the state: rebuilding it on every change of data.c (an edit's blur
                    // as you click) would swallow the click
                    t.button({
                        type: "button",
                        hidden: () => !data.c,
                        className: () => `btn ${data.c?.paused ? "success" : "warning"}`,
                        title: () => data.c?.paused ? "Send what's queued, and new sends as they come." : "Sends queue and wait until you unpause.",
                        onclick: () => doPause(!data.c.paused)(),
                    },
                        t.i({ className: () => data.c?.paused ? "ri-play-line" : "ri-pause-line", ariaHidden: true }),
                        t.span({ className: "txt" }, () => data.c?.paused ? "Unpause" : "Pause")),
                ],
            },
                () => {
                    if (data.loading || !data.c) {
                        return t.div({ className: "block txt-center" }, t.span({ className: "loader lg" }));
                    }
                    const c = data.c;
                    return t.div(
                        { className: "grid", inert: () => data.busy },

                        () => data.c.paused
                            ? t.div({ className: "col-lg-12" }, t.div({ className: "alert warning" },
                                t.p({}, "Paused: sends queue and wait. Unpause to send them.", data.c.paused_reason ? " " + data.c.paused_reason : "")))
                            : null,

                        // how it's fired
                        t.div({ className: "col-lg-12" }, t.div({ className: "alert info" },
                            t.p({}, "Code sends it, usually from a hook in pb_hooks. `to` is a record, an address, a filter or a list; a key sends it once per address:"),
                            t.pre({ className: "txt-mono m-t-xs" }, () =>
                                `$bulkmail.send(${JSON.stringify(data.c.name)}, {\n  to: e.record,           // or "ann@example.com", or { collection: "users", filter: "team = {:t}", params: { t } }\n  key: e.record.id,       // once per key and address\n  vars: { name: "..." },  // {{name}} in the subject and body\n  hold: "10m",            // optional: time to cancel a mistake\n})`),
                        )),

                        // content
                        t.div({ className: "col-lg-6" }, field("Name", text("name", { required: true, className: "txt-mono" }), "What code sends it by.")),
                        t.div({ className: "col-lg-6" }, field("Subject", text("subject"), "Placeholders: {{record.field}}, {{email}}, vars.")),
                        topics.fields,
                        t.div({ className: "col-lg-12" }, field("Body",
                            app.components.tinymce({
                                value: () => c.html || "",
                                onchange: (v) => (data.c.html = v),
                            }),
                            "{{record.name}} for a record recipient, {{if record.field}}…{{else}}…{{end}} blocks, {{topic}}, {{unsubscribe_url}}, {{settings_url}}. An unsubscribe footer is added unless it's transactional.",
                        )),
                        t.div({ className: "col-lg-12" }, field("Default vars (JSON)",
                            t.textarea({ rows: 3, className: "txt-mono", value: () => data.varsJSON, oninput: (e) => (data.varsJSON = e.target.value) }),
                            "{{name}} values; each send's vars override them.",
                        )),
                        t.div({ className: "col-lg-12 flex gap-sm" },
                            t.div({ className: "m-r-auto" }),
                            t.button({ type: "button", className: "btn expanded", onclick: doSave }, t.span({ className: "txt" }, "Save changes")),
                        ),

                        // preview and test
                        t.div({ className: "col-lg-12" }, t.hr(), t.h6({}, "Preview and test")),
                        t.div({ className: "col-lg-3" }, field("Render for",
                            app.components.select({
                                required: true,
                                options: () => [{ value: "", label: "An email address" },
                                    ...data.collections.map((col) => ({ value: col.name, label: `A ${col.name} record` }))],
                                value: () => data.aboutCollection,
                                onchange: (sel) => { data.aboutCollection = sel?.[0]?.value || ""; data.aboutId = ""; },
                            }))),
                        () => data.aboutCollection
                            ? t.div({ className: "col-lg-5" }, field("Record",
                                t.div({ className: "flex gap-sm" },
                                    t.input({ type: "text", className: "txt-mono", placeholder: "Record id (empty: a stand-in)", value: () => data.aboutId,
                                        oninput: (e) => (data.aboutId = e.target.value.trim()) }),
                                    t.button({ type: "button", className: "btn sm secondary", onclick: pickRecord }, "Pick"),
                                )))
                            : t.div({ className: "col-lg-5" }, field("Email",
                                t.input({ type: "email", placeholder: "someone@example.com", value: () => data.aboutEmail,
                                    oninput: (e) => (data.aboutEmail = e.target.value) }))),
                        t.div({ className: "col-lg-4" }, field("Send test to",
                            t.input({ type: "email", value: () => data.testTo, oninput: (e) => (data.testTo = e.target.value) }))),
                        t.div({ className: "col-lg-12 flex gap-sm" },
                            t.button({ type: "button", className: "btn outline", onclick: doPreview },
                                t.i({ className: "ri-eye-line", ariaHidden: true }), t.span({ className: "txt" }, "Preview")),
                            t.button({ type: "button", className: "btn outline", onclick: doTest },
                                t.i({ className: "ri-mail-send-line", ariaHidden: true }), t.span({ className: "txt" }, "Send test")),
                        ),
                        () => data.preview ? previewBox(data.preview) : null,

                        // sends
                        t.div({ className: "col-lg-12 flex gap-sm m-t-base" },
                            t.h6({}, "Sends"),
                            t.div({ className: "flex-fill" }),
                            app.components.refreshButton({ className: "btn sm transparent secondary circle rotate-btn", onclick: loadSends }),
                            t.div({ style: "width:160px" }, app.components.select({
                                options: ["", "held", "queued", "sent", "skipped", "failed", "canceled"].map((v) => ({ value: v, label: v || "All statuses" })),
                                value: () => data.sendsFilter,
                                onchange: (sel) => { data.sendsFilter = sel?.[0]?.value || ""; loadSends(); },
                            })),
                        ),
                        t.div({ className: "col-lg-12" }, t.table({ className: "responsive-table" },
                            t.thead(null, t.tr(null, t.th(null, "Email"), t.th(null, "Key"), t.th(null, "Status"), t.th(null, "Reason"),
                                t.th(null, "When"), t.th({ style: "width:90px" }, ""))),
                            t.tbody(null, () => !data.sends.length
                                ? emptyRow(data.sendsFilter ? `No ${data.sendsFilter} sends.` : "Nothing sent yet.")
                                : data.sends.map((s) => t.tr(null,
                                    t.td(null, s.email),
                                    t.td({ className: "txt-mono txt-hint" }, s.key || ""),
                                    t.td(null, sendLabel(s)),
                                    t.td({ className: "txt-hint" }, s.reason || s.error || ""),
                                    t.td(null, date(s.sent_at || (s.status === "held" || s.status === "queued" ? s.due : s.updated))),
                                    t.td(null, s.status === "held" || s.status === "queued"
                                        ? t.button({ type: "button", className: "btn sm transparent danger", onclick: () => cancelSend(s) }, "Cancel")
                                        : null),
                                ))),
                        )),
                    );
                },
            ),
        );
    });

    // ---------------------------------------------------------------------------------------------------------
    // topics: what campaigns are about. Readers unsubscribe per topic; this order is the one their preferences page
    // shows.

    app.routes.superuserOnly("#/bulkmail/topics", () => {
        app.store.title = "Topics";
        const data = store({ loading: true, items: [], used: {}, unsubscribed: {}, busy: false });

        async function load() {
            data.loading = true;
            try {
                const [items, campaigns, templates, unsubs] = await Promise.all([
                    app.pb.collection(T).getFullList({ sort: "sort,created" }),
                    app.pb.collection(C).getFullList({ fields: "topic", filter: "topic != ''" }),
                    app.pb.collection(TP).getFullList({ fields: "topic", filter: "topic != ''" }),
                    app.pb.collection(U).getFullList({ fields: "topic" }),
                ]);
                const tally = (rows) => rows.reduce((m, r) => ((m[r.topic] = (m[r.topic] || 0) + 1), m), {});
                data.used = tally([...campaigns, ...templates]);
                data.unsubscribed = tally(unsubs);
                data.items = items;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }
        async function busy(fn) {
            if (data.busy) return;
            data.busy = true;
            try {
                await fn();
            } catch (err) {
                fail(err);
            }
            data.busy = false;
        }
        const create = () => busy(async () => {
            await app.pb.collection(T).create({ name: "New topic" });
            await load();
        });
        const update = (tp, patch) => busy(async () => {
            Object.assign(tp, await app.pb.collection(T).update(tp.id, patch));
        });
        // moving a topic renumbers the list, so the order stays exact
        const move = (i, by) => busy(async () => {
            const items = [...data.items];
            const j = i + by;
            if (j < 0 || j >= items.length) return;
            [items[i], items[j]] = [items[j], items[i]];
            for (let k = 0; k < items.length; k++) {
                if (items[k].sort !== k + 1) {
                    items[k] = await app.pb.collection(T).update(items[k].id, { sort: k + 1 });
                }
            }
            data.items = items;
        });
        const remove = (tp) => app.modals.confirm(`Delete the topic "${tp.name}"? Its unsubscribes go with it.`, () => busy(async () => {
            await app.pb.collection(T).delete(tp.id);
            await load();
        }));

        load();

        const newButton = (cls) => t.button({ type: "button", className: cls, onclick: create },
            t.i({ className: "ri-add-line", ariaHidden: true }), t.span({ className: "txt" }, "New topic"));

        return layout({
            crumbs: ["Mail", "Topics"],
            secondary: [app.components.refreshButton({ onclick: load })],
            primary: [newButton("btn")],
            wide: true,
            total: () => data.items.length,
        },
            t.p({ className: "txt-hint m-b-sm" }, "Each campaign and mail template that isn't transactional has a topic. Its unsubscribe link removes the reader from that topic only; the footer's Settings link shows them every topic, in this order. Renaming a topic keeps its campaigns, mail templates and unsubscribes. Click a count to see who unsubscribed; Suppressions lists them under By topic."),
            t.div({ className: "page-table-wrapper", inert: () => data.busy },
                t.table({ className: "responsive-table" },
                    t.thead({ className: "sticky" }, t.tr(null,
                        t.th({ style: "width:80px" }, "Order"), t.th(null, "Name"), t.th(null, "Description"),
                        t.th(null, "Used by"), t.th(null, "Unsubscribed"), t.th({ style: "width:60px" }, ""))),
                    t.tbody(null, () => {
                        if (!data.items.length) {
                            return data.loading
                                ? t.tr(null, t.td({ colSpan: 99, style: "height:59px" }, t.span({ className: "skeleton-loader" })))
                                : emptyRow("No topics yet.", newButton("btn secondary expanded-lg m-t-10"));
                        }
                        return data.items.map((tp, i) => t.tr(null,
                            t.td(null, t.div({ className: "flex gap-0" },
                                t.button({ type: "button", className: "btn sm circle transparent", title: "Move up", disabled: i === 0, onclick: () => move(i, -1) },
                                    t.i({ className: "ri-arrow-up-line", ariaHidden: true })),
                                t.button({ type: "button", className: "btn sm circle transparent", title: "Move down", disabled: i === data.items.length - 1, onclick: () => move(i, 1) },
                                    t.i({ className: "ri-arrow-down-line", ariaHidden: true })),
                            )),
                            t.td(null, t.div({ className: "field" }, t.input({ type: "text", value: tp.name, required: true,
                                onchange: (e) => e.target.value.trim() && update(tp, { name: e.target.value }) }))),
                            t.td(null, t.div({ className: "field" }, t.input({ type: "text", value: tp.description || "", placeholder: "Shown on the preferences page",
                                onchange: (e) => update(tp, { description: e.target.value }) }))),
                            t.td(null, String(data.used[tp.id] || 0)),
                            t.td(null, data.unsubscribed[tp.id]
                                ? t.a({ href: "#/bulkmail/suppressions?tab=topics&topic=" + tp.id, title: "See who unsubscribed", className: "inline-flex gap-5", style: "padding:4px 8px;margin:-4px -8px" },
                                    String(data.unsubscribed[tp.id]), t.i({ className: "ri-arrow-right-line", ariaHidden: true }))
                                : "0"),
                            t.td(null, t.button({
                                type: "button", className: "btn sm circle transparent danger",
                                title: data.used[tp.id] ? "Campaigns or mail templates use this topic" : "Delete",
                                disabled: !!data.used[tp.id], onclick: () => remove(tp),
                            }, t.i({ className: "ri-delete-bin-line", ariaHidden: true }))),
                        ));
                    }),
                ),
            ),
        );
    });

    // ---------------------------------------------------------------------------------------------------------
    // suppressions: two levels. All mail (_bulkmail_suppressions) stops every campaign; By topic (_bulkmail_unsubscribes)
    // stops one topic's mail. The tab, reason, topic and search are in the address, so the Topics page can link here.

    const REASONS = [
        ["unsubscribed", "Unsubscribed", ""],
        ["bounced", "Bounced", "warning"],
        ["complained", "Complained", "danger"],
        ["manual", "Added by hand", "info"],
    ];
    const reasonLabel = (r) => {
        const found = REASONS.find(([k]) => k === r);
        return t.span({ className: `label ${found?.[2] || ""}` }, found?.[1] || r || "N/A");
    };
    const SOURCES = {
        link: "Unsubscribe link",
        "one-click": "One-click (mail app)",
        manage: "Preferences page",
        js: "Code ($bulkmail)",
        ses: "Provider feedback",
        api: "API",
    };
    const sourceText = (s) => {
        if (!s) return t.span({ className: "txt-hint" }, "N/A");
        if (s.startsWith("complaint:")) return "Spam complaint";
        return SOURCES[s] || s;
    };

    // campaignNames turns the ids in a page of rows into names and links. A row's campaign is a campaign, one of its
    // runs (mail sent since runs), or a mail template.
    async function campaignNames(all) {
        all = [...new Set(all.filter(Boolean))];
        const names = {};
        // in chunks, so a big export doesn't make one huge filter
        for (let i = 0; i < all.length; i += 40) Object.assign(names, await campaignNamesChunk(all.slice(i, i + 40)));
        return names;
    }
    async function campaignNamesChunk(ids) {
        if (!ids.length) return {};
        const byId = (field) => ids.map((_, i) => `${field} = {:i${i}}`).join(" || ");
        const params = Object.fromEntries(ids.map((id, i) => ["i" + i, id]));
        const [campaigns, runs, templates] = await Promise.all([
            app.pb.collection(C).getFullList({ fields: "id,name", filter: app.pb.filter(byId("id"), params), requestKey: null }),
            app.pb.collection(R).getFullList({ fields: "id,n,campaign,expand.campaign.name", expand: "campaign", filter: app.pb.filter(byId("id"), params), requestKey: null }),
            app.pb.collection(TP).getFullList({ fields: "id,name", filter: app.pb.filter(byId("id"), params), requestKey: null }),
        ]);
        const names = {};
        for (const c of campaigns) names[c.id] = { name: c.name, href: "#/bulkmail/campaigns/" + c.id };
        for (const r of runs) {
            names[r.id] = { name: `${r.expand?.campaign?.name || "Campaign"} · run #${r.n}`, href: `#/bulkmail/campaigns/${r.campaign}/runs/${r.id}` };
        }
        for (const tp of templates) names[tp.id] = { name: tp.name, href: "#/bulkmail/templates/" + tp.id, template: true };
        return names;
    }

    function suppressionsScreen(route) {
        app.store.title = "Suppressions";
        const q = (k) => route.query?.[k]?.[0] || "";
        const data = store({
            tab: q("tab") === "topics" ? "topics" : "all",
            reason: q("reason"),
            topic: q("topic"),
            search: q("q"),
            items: [],
            names: {},
            topics: [],
            page: 0,
            more: false,
            loading: true,
            totals: { all: 0, topics: 0 },
            shown: 0,
            collections: {},
        });
        const col = () => (data.tab === "topics" ? U : X);

        // the address keeps the view, so a reload or a link from Topics opens it
        function remember() {
            const p = new URLSearchParams();
            if (data.tab === "topics") p.set("tab", "topics");
            if (data.tab === "all" && data.reason) p.set("reason", data.reason);
            if (data.tab === "topics" && data.topic) p.set("topic", data.topic);
            if (data.search) p.set("q", data.search);
            const qs = p.toString();
            history.replaceState(null, "", "#/bulkmail/suppressions" + (qs ? "?" + qs : ""));
        }

        function filter() {
            const parts = [];
            const params = {};
            if (data.search.trim()) {
                parts.push("email ~ {:q}");
                params.q = data.search.trim();
            }
            if (data.tab === "all" && data.reason) {
                parts.push("reason = {:reason}");
                params.reason = data.reason;
            }
            if (data.tab === "topics" && data.topic) {
                parts.push("topic = {:topic}");
                params.topic = data.topic;
            }
            return parts.length ? app.pb.filter(parts.join(" && "), params) : "";
        }

        async function loadTotals() {
            const [all, topics] = await Promise.all([
                app.pb.collection(X).getList(1, 1, { fields: "id", requestKey: null }),
                app.pb.collection(U).getList(1, 1, { fields: "id", requestKey: null }),
            ]);
            data.totals = { all: all.totalItems, topics: topics.totalItems };
        }

        async function loadPage(page) {
            const res = await app.pb.collection(col()).getList(page, 50, {
                filter: filter(),
                sort: "-created",
                expand: data.tab === "topics" ? "topic" : "",
                requestKey: "bulkmail-suppressions",
            });
            const names = await campaignNames(res.items.map((r) => r.campaign));
            data.names = page === 1 ? names : { ...data.names, ...names };
            data.items = page === 1 ? res.items : [...data.items, ...res.items];
            data.page = page;
            data.more = page < res.totalPages;
            data.shown = res.totalItems;
        }

        async function load() {
            data.loading = true;
            remember();
            try {
                await Promise.all([
                    loadPage(1),
                    loadTotals(),
                    app.pb.collection(T).getFullList({ sort: "sort,created", fields: "id,name", requestKey: null }).then((v) => (data.topics = v)),
                ]);
            } catch (err) {
                if (!err.isAbort) fail(err);
            }
            data.loading = false;
        }
        async function loadMore() {
            data.loading = true;
            try {
                await loadPage(data.page + 1);
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }

        async function collection(name) {
            if (!data.collections[name]) data.collections[name] = await app.pb.collections.getOne(name);
            return data.collections[name];
        }
        async function edit(record = null) {
            try {
                app.modals.openRecordUpsert(await collection(col()), record, { onsave: load, ondelete: load });
            } catch (err) {
                fail(err);
            }
        }
        const remove = (r) => app.modals.confirm(
            data.tab === "topics"
                ? `Subscribe ${r.email} to "${r.expand?.topic?.name || "this topic"}" again?`
                : `Remove ${r.email} from the list? Campaigns can mail this address again.`,
            async () => {
                try {
                    await app.pb.collection(col()).delete(r.id);
                    app.toasts.success("Removed.");
                } catch (err) {
                    fail(err);
                }
                await load();
            });

        async function exportCSV() {
            try {
                const items = await app.pb.collection(col()).getFullList({ sort: "-created", filter: filter(), expand: data.tab === "topics" ? "topic" : "" });
                const names = await campaignNames(items.map((r) => r.campaign));
                const head = data.tab === "topics" ? "topic" : "reason";
                const rows = [["email", head, "source", "campaign", "campaign_id", "created"], ...items.map((r) => [
                    r.email,
                    data.tab === "topics" ? (r.expand?.topic?.name || r.topic) : r.reason,
                    r.source,
                    names[r.campaign]?.name || "",
                    r.campaign,
                    r.created,
                ])];
                const blob = new Blob([rows.map((row) => row.map((v) => `"${String(v ?? "").replaceAll('"', '""')}"`).join(",")).join("\n")], { type: "text/csv" });
                const a = document.createElement("a");
                a.href = URL.createObjectURL(blob);
                a.download = data.tab === "topics" ? "topic-unsubscribes.csv" : "suppressions.csv";
                a.click();
            } catch (err) {
                fail(err);
            }
        }

        const pickTab = (tab) => {
            if (data.tab === tab) return;
            data.tab = tab;
            data.items = [];
            load();
        };

        let searchTimer;
        const onSearch = (e) => {
            data.search = e.target.value;
            clearTimeout(searchTimer);
            searchTimer = setTimeout(load, 300);
        };

        const campaignCell = (r) => {
            if (!r.campaign) return t.span({ className: "txt-hint" }, "N/A");
            const n = data.names[r.campaign];
            if (!n) return t.span({ className: "txt-hint", title: r.campaign }, "Deleted");
            return t.a({ href: n.href, onclick: (e) => e.stopPropagation() },
                n.template ? t.i({ className: "ri-file-copy-2-line m-r-5", ariaHidden: true, title: "Mail template" }) : null,
                n.name);
        };

        load();

        const TABS = [
            ["all", "All mail", "ri-mail-forbid-line"],
            ["topics", "By topic", "ri-price-tag-3-line"],
        ];

        return layout({
            crumbs: ["Mail", "Suppressions"],
            secondary: [app.components.refreshButton({ onclick: load })],
            primary: [
                t.button({ type: "button", className: "btn outline", onclick: exportCSV },
                    t.i({ className: "ri-download-line", ariaHidden: true }), t.span({ className: "txt" }, "Export CSV")),
                t.button({ type: "button", className: "btn", onclick: () => edit() },
                    t.i({ className: "ri-add-line", ariaHidden: true }),
                    t.span({ className: "txt" }, () => (data.tab === "topics" ? "Unsubscribe from a topic" : "Add address"))),
            ],
            wide: true,
            total: () => data.shown,
        },
            t.nav({ className: "tabs-header m-b-sm" },
                ...TABS.map(([key, label, icon]) => t.button({
                    type: "button",
                    className: () => `tab-item ${data.tab === key ? "active" : ""}`,
                    onclick: () => pickTab(key),
                },
                    t.i({ className: icon + " m-r-5", ariaHidden: true }),
                    t.span({ className: "txt" }, () => `${label} (${data.totals[key]})`))),
            ),
            t.p({ className: "txt-hint m-b-sm" }, () => data.tab === "topics"
                ? "These addresses unsubscribed from one topic, by its unsubscribe link or on their preferences page. They still get the other topics' mail, and transactional mail."
                : "These addresses get no campaign mail at all, whatever the audience says. Bounced, complained and hand-added addresses don't get transactional mail either; addresses that unsubscribed still do. Bounces, complaints and unsubscribes from everything are added automatically."),
            t.div({ className: "flex flex-wrap gap-sm m-b-sm" },
                t.div({ className: "field", style: "flex:1 1 260px;margin:0" },
                    t.input({ type: "search", placeholder: "Search by email", value: () => data.search, oninput: onSearch })),
                () => data.tab === "all"
                    ? t.div({ style: "flex:0 0 220px" }, app.components.select({
                        options: [{ value: "", label: "Every reason" }, ...REASONS.map(([value, label]) => ({ value, label }))],
                        value: () => data.reason,
                        onchange: (sel) => { data.reason = sel?.[0]?.value || ""; load(); },
                    }))
                    // drawn once the topics are in, so a topic from the address shows as picked
                    : t.div({ style: "flex:0 0 260px" }, () => !data.topics.length ? null : app.components.select({
                        options: [{ value: "", label: "Every topic" }, ...data.topics.map((tp) => ({ value: tp.id, label: tp.name }))],
                        value: data.topic,
                        onchange: (sel) => { data.topic = sel?.[0]?.value || ""; load(); },
                    })),
            ),
            t.div({ className: "page-table-wrapper" },
                t.table({ className: "responsive-table" },
                    t.thead({ className: "sticky" }, t.tr(null,
                        t.th(null, "Email"),
                        t.th(null, () => (data.tab === "topics" ? "Topic" : "Reason")),
                        t.th(null, "How"),
                        t.th(null, "From campaign"),
                        t.th(null, "When"),
                        t.th({ className: "col-type-action min-width" }))),
                    t.tbody(null, () => {
                        if (!data.items.length) {
                            return data.loading
                                ? t.tr(null, t.td({ colSpan: 99, style: "height:59px" }, t.span({ className: "skeleton-loader" })))
                                : emptyRow(data.search || data.reason || data.topic ? "Nothing matches." : "Nobody here yet.");
                        }
                        return data.items.map((r) => t.tr({ tabIndex: 0, className: "handle", onclick: () => edit(r),
                            onkeypress: (e) => { if (e.key == "Enter" || e.key == " ") { e.preventDefault(); edit(r); } } },
                            t.td({ className: "txt-bold" }, r.email),
                            t.td(null, data.tab === "topics"
                                ? (r.expand?.topic?.name || t.span({ className: "txt-hint" }, "N/A"))
                                : reasonLabel(r.reason)),
                            t.td(null, sourceText(r.source)),
                            t.td(null, campaignCell(r)),
                            t.td(null, date(r.created)),
                            t.td({ className: "col-type-action min-width" }, t.button({
                                type: "button", className: "btn sm circle transparent danger",
                                title: data.tab === "topics" ? "Subscribe again" : "Remove from the list",
                                onclick: (e) => { e.stopPropagation(); remove(r); },
                            }, t.i({ className: "ri-delete-bin-line", ariaHidden: true }))),
                        ));
                    }),
                ),
            ),
            () => data.more
                ? t.div({ className: "block txt-center m-t-sm" }, t.button({ type: "button", className: "btn secondary", disabled: () => data.loading, onclick: loadMore }, "Load more"))
                : null,
        );
    }

    app.routes.superuserOnly("#/bulkmail/suppressions", suppressionsScreen);

    // ---------------------------------------------------------------------------------------------------------
    // settings: Bulk mail's own page in its sidebar (the sender and SMTP stay the app's, on Settings → Mail settings)

    // Settings → Extensions links to these settings
    ((window.pocketone ||= {}).settingsPages ||= {}).bulkmail = { title: "Mail", href: "#/bulkmail/settings" };
    app.routes.superuserOnly("#/bulkmail/settings", () => {
        app.store.title = "Bulk mail settings";
        return layout({ crumbs: ["Mail", "Settings"] }, bulkmailSettings());
    });

    // reportingLine says whether bounces and complaints reach the app, from mail.feedback/v1's sources
    function reportingLine(r) {
        const [icon, cls, lead] = r.ok
            ? ["ri-checkbox-circle-fill", "txt-success", "Bounce reporting works."]
            : r.exempt
                ? ["ri-information-line", "txt-hint", "Bounce reporting isn't set up; dev mode with SMTP off sends to the mail trap, so campaigns don't wait for it."]
                : ["ri-error-warning-fill", "txt-warning", "Bounce reporting isn't verified, so campaigns wait."];
        return t.div({ className: "flex gap-10", style: "align-items:flex-start" },
            t.i({ className: `${icon} ${cls}`, style: "font-size:1.2rem;line-height:1.4", ariaHidden: true }),
            t.div({},
                t.div({}, lead, " A permanent bounce always stops bulk mail to the address."),
                t.div({ className: "txt-hint txt-sm" }, r.summary || "",
                    ...(r.setupUrl ? [". ", t.a({ href: r.setupUrl }, r.ok ? "See its setup" : "Set it up")] : []))));
    }

    function bulkmailSettings() {
        const data = store({ loading: true, saving: false, s: null, initSerialized: "" });
        // the footer preview lives apart from the form's data, so a new preview doesn't redraw the form
        const pv = store({ html: "", text: "", error: "" });

        // the Footer box always holds a footer: the saved one, else the default, which is edited like any other
        function loaded(values) {
            values.footer = values.footer || values.defaultFooter || "";
            return values;
        }
        // whether bounce reporting works: status, not a setting, so it comes from Bulk Mail's own route
        async function withReporting(values) {
            values.reporting = await app.pb.send("/api/_ext/bulkmail/reporting", { requestKey: null });
            return values;
        }
        function isDefault(s) {
            return s.footer.trim() === (s.defaultFooter || "").trim();
        }
        function snapshot() {
            return JSON.stringify(data.s);
        }
        let previewTimer;
        function preview(delay = 250) {
            clearTimeout(previewTimer);
            previewTimer = setTimeout(async () => {
                try {
                    const r = await app.pb.send("/api/_ext/bulkmail/preview-footer", { method: "POST", body: { footer: data.s.footer, postalAddress: data.s.postalAddress || "" } });
                    pv.html = r.html;
                    pv.text = r.text;
                    pv.error = r.error || "";
                } catch (err) {
                    fail(err);
                }
            }, delay);
        }
        async function load() {
            try {
                data.s = loaded(await withReporting(await getSettings()));
                data.initSerialized = snapshot();
                preview(0);
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }
        async function save(e) {
            e.preventDefault();
            data.saving = true;
            try {
                data.s = loaded(await withReporting(await saveSettings({
                    postalAddress: data.s.postalAddress,
                    apiUrl: data.s.apiUrl,
                    footer: isDefault(data.s) ? "" : data.s.footer, // the default is saved as none, so it follows pocketone.yaml
                    unverifyOnBounce: !!data.s.unverifyOnBounce,
                    complaintUnsubscribesAll: !!data.s.complaintUnsubscribesAll,
                    sendWithoutReporting: !!data.s.sendWithoutReporting,
                })));
                data.initSerialized = snapshot();
                app.toasts.success("Saved bulk mail settings.");
            } catch (err) {
                fail(err);
            }
            data.saving = false;
        }

        load();

        return t.div({ className: "bulkmail-settings" }, () => {
            if (data.loading || !data.s) {
                return t.div({ className: "block txt-center" }, t.span({ className: "loader" }));
            }
            const s = data.s;
            return t.form({ className: "grid", inert: () => data.saving, onsubmit: save },
                t.div({ className: "col-lg-12" },
                    s.allowed
                        ? t.p({ className: "txt-hint" }, "Campaigns send through the app's mail server and sender, set on ",
                            t.a({ href: "#/settings/mail" }, "Settings → Mail settings"),
                            `. This app may send ${s.rate} messages per second and ${s.daily} per day (${s.sentToday} sent today, UTC).`)
                        : t.p({ className: "txt-danger" }, "Bulk mail isn't available for this app."),
                ),
                t.div({ className: "col-lg-12" }, t.div({ className: "field" }, t.label({}, "Postal address"),
                    t.textarea({ rows: 3, value: () => s.postalAddress || "", oninput: (e) => { s.postalAddress = e.target.value; preview(); } })),
                    t.div({ className: "field-help" }, "Shown in every campaign footer (anti-spam laws require one).")),
                t.div({ className: "col-lg-12" },
                    t.div({ className: "field" },
                        t.label({ className: "flex" },
                            t.span({ className: "txt" }, "Footer"),
                            t.span({ className: () => `label m-l-5 ${isDefault(s) ? "" : "hidden"}` }, "default"),
                            t.button({
                                type: "button",
                                className: () => `link-hint txt-sm m-l-auto ${isDefault(s) ? "hidden" : ""}`,
                                style: "background:none;border:0;padding:0;cursor:pointer",
                                onclick: () => { s.footer = s.defaultFooter || ""; preview(0); },
                            }, t.i({ className: "ri-arrow-go-back-line", ariaHidden: true }), t.span({ className: "txt" }, "Reset to default")),
                        ),
                        t.textarea({ rows: 3, className: "txt-mono", value: () => s.footer, oninput: (e) => { s.footer = e.target.value; preview(); } })),
                    t.div({ className: "field-help" }, "Ends every campaign that isn't transactional. HTML with {{unsubscribe_url}} and {{postal_address}} (both required), {{settings_url}}, {{topic}} and {{app_name}}. The default comes from pocketone.yaml (bulkmail.footer) or is built in."),
                ),
                t.div({ className: "col-lg-12" },
                    t.div({ className: "field" },
                        t.label({}, "Preview"),
                        t.iframe({
                            className: "bulkmail-footer-preview",
                            sandbox: "",
                            title: "Footer preview",
                            style: "display:block;width:100%;height:110px;border:1px solid var(--baseAlt2Color);border-radius:var(--baseRadius);background:#fff",
                            srcdoc: () => `<body style="margin:0 12px;font-family:-apple-system,Segoe UI,Helvetica,Arial,sans-serif">${pv.html}</body>`,
                        }),
                    ),
                    t.div({ className: () => `txt-danger m-t-5 ${pv.error ? "" : "hidden"}` }, () => pv.error),
                    t.details({ className: "m-t-5" },
                        t.summary({ className: "txt-hint" }, "Text version"),
                        t.pre({ className: "txt-mono txt-sm", style: "white-space:pre-wrap" }, () => pv.text.trim())),
                ),
                t.div({ className: "col-lg-12" }, t.div({ className: "field" }, t.label({}, "API URL"),
                    t.input({ type: "url", placeholder: s.defaultApiUrl || "Same as the Application URL", value: () => s.apiUrl || "", oninput: (e) => (s.apiUrl = e.target.value) })),
                    t.div({ className: "field-help" }, "Optional. Unsubscribe and email settings links point here, so they have to reach this app's API. Leave it empty when the Application URL does (the address shown). Set it when your site is a separate frontend: with the Application URL at https://example.com and this app's API at https://api.example.com, enter https://api.example.com, or those links open the frontend and fail.")),
                t.div({ className: "col-lg-12" }, reportingLine(s.reporting || {})),
                t.div({ className: "col-lg-12" }, t.label({ className: "flex gap-10" },
                    t.input({ type: "checkbox", checked: () => !!s.sendWithoutReporting, onchange: (e) => (s.sendWithoutReporting = e.target.checked) }),
                    t.span({}, "Send without bounce reporting")),
                    t.div({ className: () => `field-help ${s.sendWithoutReporting ? "txt-warning" : ""}` }, "Campaigns wait until bounces and spam complaints are known to reach this app. Tick this to send anyway, for a mail server that doesn't report them: addresses that bounce or complain keep getting mail, which can get your mail blocked.")),
                t.div({ className: "col-lg-12" }, t.label({ className: "flex gap-10" },
                    t.input({ type: "checkbox", checked: () => !!s.unverifyOnBounce, onchange: (e) => (s.unverifyOnBounce = e.target.checked) }),
                    t.span({}, "Unverify accounts on a bounce")),
                    t.div({ className: "field-help" }, "The address no longer works, so its accounts are marked unverified: mail that checks verified stops until the owner confirms an address again.")),
                t.div({ className: "col-lg-12" }, t.label({ className: "flex gap-10" },
                    t.input({ type: "checkbox", checked: () => !!s.complaintUnsubscribesAll, onchange: (e) => (s.complaintUnsubscribesAll = e.target.checked) }),
                    t.span({}, "Unsubscribe from everything on a spam complaint")),
                    t.div({ className: "field-help" }, "Off: a complaint unsubscribes the address only from the topic of the campaign they complained about (from everything when that isn't known, or the campaign was transactional).")),
                t.div({ className: "col-lg-12 flex" },
                    t.div({ className: "m-r-auto" }),
                    t.button({ type: "submit", className: "btn expanded", disabled: () => data.initSerialized == snapshot() },
                        t.span({ className: "txt" }, "Save changes"))),
            );
        });
    }
})();
