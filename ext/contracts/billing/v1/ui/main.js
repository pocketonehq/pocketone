// The Billing page for the billing/v1 contract (PocketOne ext/contracts/billing/v1), served at
// /_/extensions/billing/main.js on every app that provides billing/v1. A thin view: actions call billing/v1, lists
// read the provider's collections through the records API, and its settings are a settings/v1 section,
// rendered by window.pocketone.settings. Each payment processor has a settings page of its own, linked from here.
(() => {
    const API = "/api/_c/billing/v1/";
    const ITEMS = "_billing_items";
    const SKUS = "_billing_skus";
    const EVENTS = "_billing_events";

    const call = (op, body) => app.pb.send(API + op, body === undefined
        ? { requestKey: null }
        : { method: "POST", body, requestKey: null });
    const get = (op, query) => app.pb.send(API + op, { query, requestKey: null });
    const fail = (err) => app.checkApiError(err);

    app.store.headerLinks.splice(Math.max(app.store.headerLinks.length - 1, 0), 0, {
        href: "#/billing",
        icon: "ri-bank-card-line",
        label: "Billing",
    });

    const statusClass = {
        active: "success", trialing: "info", past_due: "warning", unpaid: "danger", paused: "warning",
        cancelling: "warning", ended: "", paid: "success", partially_refunded: "warning", refunded: "", disputed: "danger",
    };
    const statusLabel = (s) => t.span({ className: `label ${statusClass[s] || ""}`, style: "white-space:nowrap" }, (s || "").replace("_", " "));
    // billing/v1 returns RFC 3339 times, the records API "2006-01-02 15:04:05.000Z"; formattedDate takes the latter
    const date = (v) => (v ? app.components.formattedDate({ value: String(v).replace("T", " "), short: true }) : t.span({ className: "txt-hint" }, "N/A"));
    // ask runs fn after the dashboard's own confirmation dialog
    const ask = (text, fn) => app.modals.confirm(text, fn);
    const ownerHref = (coll, id) => `#/billing/owners/${encodeURIComponent(coll)}/${encodeURIComponent(id)}`;

    function sidebar() {
        const links = [
            ["#/billing", "ri-dashboard-line", "Overview"],
            ["#/billing/customers", "ri-group-line", "Customers"],
            ["#/billing/skus", "ri-price-tag-3-line", "SKUs"],
            ["#/billing/events", "ri-pulse-line", "Events"],
            ["#/billing/settings", "ri-settings-3-line", "Settings"],
        ];
        return app.components.pageSidebar({ className: "billing-sidebar" },
            t.nav({ className: "sidebar-content scrollable" },
                t.details({ className: "nav-group", open: true },
                    t.summary({ tabIndex: -1, onfocusout: () => false, onclick: () => false, onkeyup: () => false }, "Billing"),
                    ...links.map(([href, icon, label]) => t.a({
                        href,
                        className: () => {
                            const h = window.location.hash;
                            const on = href === "#/billing" ? h === "#/billing" : h.startsWith(href) || (href.endsWith("customers") && h.startsWith("#/billing/owners"));
                            return `nav-item ${on ? "active" : ""}`;
                        },
                    }, t.i({ className: icon, ariaHidden: true }), t.span({ className: "txt" }, label))))));
    }

    function layout({ crumbs, secondary = [], primary = [], wide = false }, ...content) {
        return t.div({ className: "page page-billing" },
            sidebar(),
            t.div({ className: "page-content full-height" },
                t.header({ className: "page-header flex-nowrap" },
                    t.nav({ className: "breadcrumbs" }, ...crumbs.map((c) => t.div({ className: "breadcrumb-item" }, c))),
                    secondary.length ? t.div({ className: "page-header-secondary-btns" }, ...secondary) : null,
                    primary.length ? t.div({ className: "page-header-primary-btns" }, ...primary) : null),
                wide ? content : t.div({ className: "wrapper m-b-base" }, ...content),
                t.footer({ className: "page-footer" }, app.components.credits())));
    }

    const loaderRow = () => t.tr(null, t.td({ colSpan: 99, style: "height:59px" }, t.span({ className: "skeleton-loader" })));
    const emptyRow = (text) => t.tr(null, t.td({ colSpan: 99, style: "height:59px" },
        t.div({ className: "txt-center txt-hint" }, text)));

    // itemsTable lists item records (from the records API: snake_case fields)
    function itemsTable(data) {
        return t.table({ className: "responsive-table" },
            t.thead({ className: "sticky" }, t.tr(null,
                t.th(null, "Owner"), t.th(null, "SKU"), t.th(null, "Kind"), t.th(null, "Status"),
                t.th(null, "Qty"), t.th(null, "Processor"), t.th(null, "Renews / ends"), t.th(null, "Updated"))),
            t.tbody(null, () => {
                if (!data.items.length) return data.loading ? loaderRow() : emptyRow("No items.");
                return data.items.map((it) => {
                    const open = () => (window.location.hash = ownerHref(it.owner_collection, it.owner));
                    return t.tr({ tabIndex: 0, className: "handle", onclick: open,
                        onkeypress: (e) => { if (e.key == "Enter" || e.key == " ") { e.preventDefault(); open(); } } },
                        t.td({ className: "txt-bold" }, it.email || it.owner),
                        t.td(null, it.sku),
                        t.td(null, it.kind),
                        t.td(null, statusLabel(it.status)),
                        t.td(null, String(it.quantity || 1)),
                        t.td(null, it.processor || t.span({ className: "txt-hint" }, "manual")),
                        t.td(null, date(it.ends_at || it.renews_at)),
                        t.td(null, date(it.updated)));
                });
            }));
    }

    // ---------------------------------------------------------------------------------------------------------
    // overview

    app.routes.superuserOnly("#/billing", () => {
        app.store.title = "Billing";
        const data = store({ loading: true, procs: null, items: [], counts: {}, events: [] });
        async function load() {
            data.loading = true;
            try {
                const [procs, items, events] = await Promise.all([
                    call("processors"),
                    app.pb.collection(ITEMS).getList(1, 10, { sort: "-updated", requestKey: null }),
                    app.pb.collection(EVENTS).getList(1, 10, { sort: "-created", filter: "error != ''", requestKey: null }),
                ]);
                data.procs = procs;
                data.items = items.items;
                data.events = events.items;
                const counts = {};
                for (const s of ["active", "trialing", "past_due", "cancelling", "paid"]) {
                    counts[s] = (await app.pb.collection(ITEMS).getList(1, 1, { filter: `status = '${s}'`, requestKey: null })).totalItems;
                }
                data.counts = counts;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }
        load();
        const stat = (label, key) => t.div({ className: "col-lg-2" }, t.div({ className: "panel" },
            t.div({ className: "txt-hint" }, label), t.div({ className: "txt-xl txt-bold" }, () => String(data.counts[key] ?? "…"))));
        return layout({ crumbs: ["Billing", "Overview"], secondary: [app.components.refreshButton({ onclick: load })] },
            () => {
                const p = data.procs;
                if (!p) return null;
                if (!p.processors.length) {
                    return t.div({ className: "alert warning m-b-base" }, "No payment processor is installed. Manual grants work; add a processor extension (Stripe, Paddle, Creem) to sell.");
                }
                return t.div({ className: "flex gap-10 m-b-base" }, ...p.processors.map((x) => t.span({ className: `label ${x.configured ? "success" : "warning"}` },
                    x.title || x.name, x.name === p.checkout ? " · takes checkouts" : "", x.sandbox ? " · sandbox" : "", x.configured ? "" : " · not set up")));
            },
            t.div({ className: "grid m-b-base" },
                stat("Active", "active"), stat("Trialing", "trialing"), stat("Past due", "past_due"), stat("Cancelling", "cancelling"), stat("Paid orders", "paid")),
            t.h6({ className: "m-b-xs" }, "Latest changes"),
            t.div({ className: "m-b-base" }, itemsTable(data)),
            t.h6({ className: "m-b-xs" }, "Webhook errors"),
            () => !data.events.length
                ? t.p({ className: "txt-hint" }, "None lately.")
                : t.table({ className: "responsive-table" },
                    t.thead(null, t.tr(null, t.th(null, "When"), t.th(null, "Processor"), t.th(null, "Event"), t.th(null, "Error"))),
                    t.tbody(null, ...data.events.map((e) => t.tr(null, t.td(null, date(e.created)), t.td(null, e.processor),
                        t.td(null, e.type || e.kind), t.td({ className: "txt-danger" }, e.error))))));
    });

    // ---------------------------------------------------------------------------------------------------------
    // customers

    app.routes.superuserOnly("#/billing/customers", () => {
        app.store.title = "Billing customers";
        const data = store({ loading: true, items: [], q: "", status: "" });
        async function load() {
            data.loading = true;
            const parts = [];
            if (data.q.trim()) parts.push(app.pb.filter("(email ~ {:q} || owner = {:q} || external_id = {:q} || customer = {:q})", { q: data.q.trim() }));
            if (data.status) parts.push(app.pb.filter("status = {:s}", { s: data.status }));
            try {
                data.items = (await app.pb.collection(ITEMS).getList(1, 200, { sort: "-updated", filter: parts.join(" && "), requestKey: null })).items;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }
        load();
        return layout({ crumbs: ["Billing", "Customers"], wide: true, secondary: [app.components.refreshButton({ onclick: load })] },
            t.form({ className: "flex gap-10 m-b-sm", style: "padding: 0 var(--baseSpacing)", onsubmit: (e) => { e.preventDefault(); load(); } },
                t.input({ type: "search", placeholder: "Email, owner id, subscription or customer id", value: () => data.q, oninput: (e) => (data.q = e.target.value) }),
                t.select({ onchange: (e) => { data.status = e.target.value; load(); } },
                    ...["", "active", "trialing", "past_due", "unpaid", "cancelling", "ended", "paid", "refunded", "disputed"]
                        .map((s) => t.option({ value: s }, s || "Any status"))),
                t.button({ type: "submit", className: "btn" }, t.span({ className: "txt" }, "Search"))),
            t.div({ className: "page-table-wrapper" }, itemsTable(data)));
    });

    // ---------------------------------------------------------------------------------------------------------
    // one owner: items, entitlements, actions, manual grants

    app.routes.superuserOnly("#/billing/owners/{coll}/{id}", (route) => {
        const coll = decodeURIComponent(route.params.coll);
        const id = decodeURIComponent(route.params.id);
        app.store.title = "Billing customer";
        const data = store({ loading: true, owner: null, items: [], ent: null, skus: [], busy: false, qty: {}, grant: { sku: "", quantity: 1, note: "" } });

        async function load() {
            data.loading = true;
            try {
                const [owner, items, ent, skus] = await Promise.all([
                    app.pb.collection(coll).getOne(id, { requestKey: null }).catch(() => null),
                    get("items", { collection: coll, owner: id }),
                    get("entitlements", { collection: coll, owner: id }),
                    app.pb.collection(SKUS).getFullList({ sort: "sort,key", requestKey: null }),
                ]);
                data.owner = owner;
                data.items = items.items || [];
                data.ent = ent;
                data.skus = skus;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }
        function act(op, body, confirmText) {
            if (confirmText) return ask(confirmText, () => run(op, body));
            return run(op, body);
        }
        async function run(op, body) {
            data.busy = true;
            try {
                const r = await call(op, body);
                app.toasts.success(op === "refund" ? `Refund ${r.status}.` : "Done.");
                if (op === "grant") data.grant = { sku: "", quantity: 1, note: "" };
                if (op === "quantity") data.qty = {};
                await load();
            } catch (err) {
                fail(err);
            }
            data.busy = false;
        }
        load();

        // actions for one billing/v1 Item (camelCase fields)
        function actions(it) {
            const b = (label, fn, cls = "secondary") => t.button({ type: "button", className: `btn sm ${cls}`, disabled: () => data.busy, onclick: fn }, label);
            const out = [];
            if (it.kind === "subscription" && it.status !== "ended") {
                if (it.status === "cancelling") out.push(b("Resume", () => act("resume", { item: it.id })));
                else out.push(b("Cancel at period end", () => act("cancel", { item: it.id, atPeriodEnd: true }, "Cancel at the end of the paid period?")));
                out.push(b("Cancel now", () => act("cancel", { item: it.id, atPeriodEnd: false }, "Cancel now? Access ends immediately."), "danger"));
                out.push(t.form({ className: "flex gap-5", onsubmit: (e) => {
                    e.preventDefault();
                    const n = parseInt(data.qty[it.id] ?? "", 10);
                    if (n > 0 && n !== it.quantity) act("quantity", { item: it.id, quantity: n });
                } },
                    t.input({ type: "number", min: 1, required: true, ariaLabel: "Quantity",
                        style: "width:5rem;height:28px;padding:0 8px;border-radius:var(--borderRadius);background:var(--surfaceAlt2Color);color:var(--surfaceTxtColor);border:0",
                        value: () => data.qty[it.id] ?? it.quantity, oninput: (e) => (data.qty = { ...data.qty, [it.id]: e.target.value }) }),
                    t.button({ type: "submit", className: "btn sm secondary", disabled: () => data.busy }, "Set quantity")));
            }
            if (it.kind !== "manual") {
                out.push(b("Sync", () => act("sync", { item: it.id })));
                out.push(b("Refund", () => act("refund", { item: it.id }, "Ask the processor to refund this in full?"), "warning"));
            } else if (it.active) {
                out.push(b("Revoke", () => act("revoke", { item: it.id }, "End this grant now?"), "danger"));
            }
            return t.div({ className: "flex flex-wrap gap-5" }, ...out);
        }

        return layout({
            crumbs: [t.a({ href: "#/billing/customers" }, "Customers"), () => data.owner?.email || id],
            secondary: [app.components.refreshButton({ onclick: load })],
            primary: [t.a({ className: "btn secondary", href: `#/collections?collection=${encodeURIComponent(coll)}&record=${encodeURIComponent(id)}` },
                t.span({ className: "txt" }, "Open record"))],
        },
            () => {
                if (data.loading && !data.ent) return t.div({ className: "block txt-center" }, t.span({ className: "loader" }));
                const totals = Object.entries(data.ent?.totals || {});
                return t.div(null,
                    t.h6({ className: "m-b-xs" }, "Entitlements"),
                    totals.length
                        ? t.div({ className: "flex gap-10 m-b-base" }, ...totals.map(([k, v]) => t.span({ className: "label info" }, `${k}: ${v}`)))
                        : t.p({ className: "txt-hint m-b-base" }, "Nothing active."),
                    t.h6({ className: "m-b-xs" }, "Items"),
                    t.table({ className: "responsive-table m-b-base" },
                        t.thead(null, t.tr(null, t.th(null, "SKU"), t.th(null, "Status"), t.th(null, "Qty"), t.th(null, "Processor"),
                            t.th(null, "Renews / ends"), t.th(null, "Note"))),
                        t.tbody(null, ...(data.items.length ? data.items.flatMap((it) => [t.tr(null,
                            t.td({ className: "txt-bold" }, it.sku, it.active ? "" : t.span({ className: "txt-hint" }, " (inactive)")),
                            t.td(null, statusLabel(it.status)),
                            t.td(null, String(it.quantity)),
                            t.td(null, it.processor ? t.div(null, it.processor, t.div({ className: "txt-hint txt-sm" }, it.externalId)) : t.span({ className: "txt-hint" }, "manual")),
                            t.td(null, date(it.endsAt || it.renewsAt)),
                            t.td({ className: "txt-hint" }, it.note || "")),
                            t.tr(null, t.td({ colSpan: 6, style: "border-top:0;padding-top:0" }, actions(it)))]) : [emptyRow("No items.")]))),
                    t.h6({ className: "m-b-xs" }, "Grant"),
                    t.form({ className: "grid", onsubmit: (e) => {
                        e.preventDefault();
                        if (data.grant.sku) act("grant", { ownerCollection: coll, owner: id, sku: data.grant.sku, quantity: Number(data.grant.quantity) || 1, note: data.grant.note });
                    } },
                        t.div({ className: "col-lg-4" }, t.div({ className: "field" }, t.label({}, "SKU"),
                            t.select({ required: true, onchange: (e) => (data.grant.sku = e.target.value) },
                                t.option({ value: "", selected: () => !data.grant.sku }, "Choose…"),
                                ...data.skus.map((p) => t.option({ value: p.key, selected: () => data.grant.sku === p.key }, p.name || p.key))))),
                        t.div({ className: "col-lg-2" }, t.div({ className: "field" }, t.label({}, "Quantity"),
                            t.input({ type: "number", min: 1, value: () => data.grant.quantity, oninput: (e) => (data.grant.quantity = e.target.value) }))),
                        t.div({ className: "col-lg-6" }, t.div({ className: "field" }, t.label({}, "Note"),
                            t.input({ type: "text", placeholder: "Why (shown on the item)", value: () => data.grant.note, oninput: (e) => (data.grant.note = e.target.value) }))),
                        t.div({ className: "col-lg-12 flex" }, t.div({ className: "m-r-auto" }),
                            t.button({ type: "submit", className: "btn", disabled: () => data.busy }, t.span({ className: "txt" }, "Grant")))));
            });
    });

    // ---------------------------------------------------------------------------------------------------------
    // SKUs

    app.routes.superuserOnly("#/billing/skus", () => {
        app.store.title = "Billing SKUs";
        const data = store({ loading: true, items: [], procs: [], checks: {} });
        // each SKU's prices at every processor, checked there
        async function check(p) {
            try {
                const r = await call("check", { sku: p.key });
                data.checks = { ...data.checks, [p.key]: r.prices };
            } catch (err) {
                fail(err);
            }
        }
        async function load() {
            data.loading = true;
            try {
                const [items, procs] = await Promise.all([
                    app.pb.collection(SKUS).getFullList({ sort: "sort,key", requestKey: null }),
                    call("processors"),
                ]);
                data.items = items;
                data.procs = procs.processors;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
            data.checks = {};
            data.items.forEach(check);
        }
        load();
        const edit = (coll, id) => `#/collections?collection=${coll}${id ? "&record=" + encodeURIComponent(id) : ""}`;
        const money = (c) => (c.amount ? ` ${(c.amount / 100).toFixed(2)} ${(c.currency || "").toUpperCase()}` : "");
        const priceLinks = () => data.procs.filter((p) => p.skuCollection).map((p) =>
            t.a({ className: "btn sm secondary", href: edit(p.skuCollection, "") }, t.span({ className: "txt" }, `${p.title || p.name} prices`)));
        return layout({
            crumbs: ["Billing", "SKUs"], wide: true,
            secondary: [app.components.refreshButton({ onclick: load })],
            primary: [() => t.div({ className: "flex gap-5" }, ...priceLinks(),
                t.a({ className: "btn", href: edit(SKUS, "") }, t.i({ className: "ri-add-line", ariaHidden: true }), t.span({ className: "txt" }, "New SKU")))],
        },
            t.div({ className: "page-table-wrapper" }, t.table({ className: "responsive-table" },
                t.thead({ className: "sticky" }, t.tr(null, t.th(null, "SKU"), t.th(null, "Name"), t.th(null, "Kind"), t.th(null, "Grants"),
                    t.th(null, "Prices"), t.th(null, "On sale"), t.th(null, ""))),
                t.tbody(null, () => {
                    if (!data.items.length) return data.loading ? loaderRow() : emptyRow("No SKUs yet. Add one with what it grants, then its price at each processor.");
                    return data.items.map((p) => t.tr(null,
                        t.td({ className: "txt-bold" }, p.key),
                        t.td(null, p.name),
                        t.td(null, p.kind),
                        t.td(null, Object.entries(p.grants || {}).map(([k, v]) => `${k} ${v}`).join(", ")),
                        t.td(null, () => {
                            const checks = data.checks[p.key];
                            if (!checks) return t.span({ className: "txt-hint" }, "…");
                            if (!checks.length) return t.span({ className: "txt-hint" }, "no price at any processor");
                            return t.div(null, ...checks.map((c) => t.div(null,
                                t.span({ className: "txt-hint" }, c.processor + " "), c.price,
                                c.sells ? null : t.span({ className: "txt-hint" }, " (renewals only)"),
                                t.span({ className: c.ok ? "txt-success" : "txt-danger" }, c.ok ? ` ✓ ${c.name || ""}${money(c)}` : ` ✗ ${c.message}`))));
                        }),
                        t.td(null, p.active ? t.span({ className: "label success" }, "yes") : t.span({ className: "label" }, "no")),
                        t.td(null, t.div({ className: "flex gap-5" },
                            t.button({ type: "button", className: "btn sm secondary", onclick: () => check(p) }, "Check prices"),
                            t.a({ className: "btn sm secondary", href: edit(SKUS, p.id) }, "Edit")))));
                }))));
    });

    // ---------------------------------------------------------------------------------------------------------
    // events

    app.routes.superuserOnly("#/billing/events", () => {
        app.store.title = "Billing events";
        const data = store({ loading: true, items: [], errorsOnly: false });
        async function load() {
            data.loading = true;
            try {
                data.items = (await app.pb.collection(EVENTS).getList(1, 200, { sort: "-created", filter: data.errorsOnly ? "error != ''" : "", requestKey: null })).items;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }
        async function openItem(id) {
            try {
                const it = await app.pb.collection(ITEMS).getOne(id, { requestKey: null });
                window.location.hash = ownerHref(it.owner_collection, it.owner);
            } catch (err) {
                fail(err);
            }
        }
        load();
        return layout({ crumbs: ["Billing", "Events"], wide: true, secondary: [app.components.refreshButton({ onclick: load })] },
            t.label({ className: "flex gap-10 m-b-sm", style: "padding: 0 var(--baseSpacing)" },
                t.input({ type: "checkbox", checked: () => data.errorsOnly, onchange: (e) => { data.errorsOnly = e.target.checked; load(); } }),
                t.span(null, "Errors only")),
            t.div({ className: "page-table-wrapper" }, t.table({ className: "responsive-table" },
                t.thead({ className: "sticky" }, t.tr(null, t.th(null, "When"), t.th(null, "Processor"), t.th(null, "Type"), t.th(null, "About"),
                    t.th(null, "Result"), t.th(null, ""))),
                t.tbody(null, () => {
                    if (!data.items.length) return data.loading ? loaderRow() : emptyRow("No webhook events yet.");
                    return data.items.map((e) => t.tr(null,
                        t.td(null, date(e.created)), t.td(null, e.processor), t.td(null, e.type || e.kind), t.td({ className: "txt-hint" }, e.about),
                        t.td({ className: e.error ? "txt-danger" : "" }, e.error || e.result),
                        t.td(null, e.item ? t.button({ type: "button", className: "btn sm secondary", onclick: () => openItem(e.item) }, "Open") : null)));
                }))));
    });

    // ---------------------------------------------------------------------------------------------------------
    // settings: which processors are installed, reconcile, then billing's settings/v1 section

    // Settings → Extensions links to these settings
    ((window.pocketone ||= {}).settingsPages ||= {}).billing = { title: "Billing", href: "#/billing/settings" };
    app.routes.superuserOnly("#/billing/settings", () => {
        app.store.title = "Billing settings";
        const data = store({ procs: null, reconcile: null, busy: false });
        call("processors").then((p) => (data.procs = p)).catch(fail);
        async function reconcile(dryRun) {
            data.busy = true;
            try {
                data.reconcile = { dryRun, ...(await call("reconcile", { dryRun })) };
            } catch (err) {
                fail(err);
            }
            data.busy = false;
        }
        const copy = (v) => { navigator.clipboard?.writeText(v); app.toasts.success("Copied."); };
        return layout({ crumbs: ["Billing", "Settings"] },
            t.h6({ className: "m-b-sm" }, "Payment processors"),
            () => {
                const p = data.procs;
                if (!p) return t.div({ className: "block txt-center" }, t.span({ className: "loader" }));
                if (!p.processors.length) return t.p({ className: "txt-hint m-b-base" }, "None installed. Add a processor extension (Stripe, Paddle, Creem) to this app's build.");
                const label = (color, text) => t.span({ className: `label ${color}` }, text);
                return t.div({ className: "m-b-base" }, ...p.processors.map((x) => t.div({ className: "flex gap-10 m-b-sm" },
                    t.strong({}, x.title || x.name),
                    x.configured ? label("success", "Ready") : label("warning", "Needs keys"),
                    x.sandbox ? label("info", "Test mode") : null,
                    x.name === p.checkout ? label("", "Takes checkouts") : null,
                    x.merchantOfRecord ? label("", "Merchant of record") : null,
                    ...(x.setupUrl
                        ? [t.a({ href: x.setupUrl }, x.configured ? "Settings" : "Set up")]
                        // no page of its own to show it on
                        : [t.span({ className: "txt-hint" }, "Webhook URL: ", t.code({}, x.webhookUrl)),
                            t.button({ type: "button", className: "btn sm secondary", title: "Copy", ariaLabel: "Copy", onclick: () => copy(x.webhookUrl) },
                                t.i({ className: "ri-file-copy-line", ariaHidden: true }))]))));
            },
            t.h6({ className: "m-b-xs" }, "Reconcile"),
            t.p({ className: "txt-hint" }, "Re-read every item that hasn't ended from its processor and fix what drifted."),
            t.div({ className: "flex gap-10 m-b-sm" },
                t.button({ type: "button", className: "btn secondary", disabled: () => data.busy, onclick: () => reconcile(true) }, "Dry run"),
                t.button({ type: "button", className: "btn warning", disabled: () => data.busy, onclick: () => ask("Reconcile now and write what changed?", () => reconcile(false)) }, "Reconcile")),
            () => {
                const r = data.reconcile;
                if (!r) return null;
                return t.div({ className: "alert info m-b-base" },
                    t.div(null, `${r.dryRun ? "Would change" : "Changed"} ${r.changed.length} of ${r.checked} checked${(r.errors || []).length ? `; ${r.errors.length} couldn't be read` : ""}.`),
                    ...r.changed.slice(0, 20).map((c) => t.div({ className: "txt-hint" }, `${c.item}: ${c.before} → ${c.after}`)),
                    ...(r.errors || []).slice(0, 20).map((e) => t.div({ className: "txt-danger" }, `${e.item}: ${e.error}`)));
            },
            t.hr(),
            window.pocketone?.settings
                ? window.pocketone.settings.mount("billing")
                : t.p({ className: "txt-hint" }, "Settings need the settings/v1 provider (ext/settings)."));
    });
})();
