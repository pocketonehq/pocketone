// Bulk mail screens for the PocketBase dashboard. Loaded by the dashboard as a UI extension
// (/_/extensions/bulkmail/main.js). A thin view: every action calls the extension's Go routes or the records API.
//
// Lists are pages: Campaigns, Templates, Topics, Suppressions and Settings. What a list holds opens in a modal, and
// the address keeps the open one (#/bulkmail?campaign=ID), so a reload or a link opens it again.
//
// Sections: names, API, small parts, modals, topics in a form, previews, rows in pages, sending, campaigns, runs,
// templates, topics, suppressions, settings.
(() => {
    const C = "_bulkmail_campaigns";
    const R = "_bulkmail_runs";
    const S = "_bulkmail_sends";
    const X = "_bulkmail_suppressions";
    const T = "_bulkmail_topics";
    const U = "_bulkmail_unsubscribes";
    const TP = "_bulkmail_templates";
    const TS = "_bulkmail_template_sends";
    // the Topic field's two choices that aren't topics
    const NOTICE = "__notice";
    const NEW_TOPIC = "__new";

    // ---------------------------------------------------------------------------------------------------------
    // names

    // status -> [label, label class]
    const STATUSES = {
        draft: ["Draft", ""],
        scheduled: ["Scheduled", "info"],
        sending: ["Sending", "warning"],
        paused: ["Paused", "warning"],
        done: ["Sent", "success"],
        canceled: ["Canceled", "danger"],
    };
    const SEND_STATUSES = {
        held: ["Held", "info"],
        queued: ["Queued", "warning"],
        sent: ["Sent", "success"],
        skipped: ["Skipped", ""],
        failed: ["Failed", "danger"],
        canceled: ["Canceled", ""],
    };
    const REASONS = {
        unsubscribed: ["Unsubscribed", ""],
        bounced: ["Mail bounces", "warning"],
        complained: ["Reported as spam", "danger"],
        manual: ["Added by hand", "info"],
    };
    const SOURCES = {
        link: "With the unsubscribe link",
        "one-click": "With their mail app's button",
        manage: "On their preferences page",
        js: "By your code ($bulkmail)",
        ses: "Reported by the mail provider",
        api: "By the API",
        dashboard: "In the dashboard",
    };

    const label = (names, key) => t.span({ className: `label ${names[key]?.[1] || ""}` }, names[key]?.[0] || key || "N/A");
    const statusName = (c) => (STATUSES[c.status]?.[0] || "Draft").toLowerCase();
    const sourceName = (s) => (s?.startsWith("complaint:") ? SOURCES.ses : SOURCES[s] || s);
    const num = (n) => (n || 0).toLocaleString("en-US");
    const plural = (n, one, many = one + "s") => `${num(n)} ${n === 1 ? one : many}`;
    const people = (n) => plural(n, "person", "people");
    const utc = (v) => (v ? String(v).slice(0, 16).replace("T", " ") + " UTC" : "");
    const past = (v) => new Date(String(v).replace(" ", "T")) <= new Date();
    const clone = (v) => JSON.parse(JSON.stringify(v));

    // the Repeat choices; a period set some other way (the API) is listed too, so it shows as it is
    function repeatOptions(current) {
        const presets = [[0, "Don't repeat"], [1, "Every day"], [3, "Every 3 days"], [7, "Every week"],
            [14, "Every 2 weeks"], [21, "Every 3 weeks"], [30, "Every 30 days"]];
        if (current > 0 && !presets.some(([d]) => d === current)) {
            presets.push([current, `Every ${current} days`]);
            presets.sort((a, b) => a[0] - b[0]);
        }
        return presets.map(([d, text]) => ({ value: String(d), label: text }));
    }
    const everyText = (days) => repeatOptions(days).find((o) => o.value === String(days)).label;

    // ---------------------------------------------------------------------------------------------------------
    // API: bulk mail's is contracts (bulkmail/v1 for campaigns, settings/v1 for its settings); its own screens also
    // call its unpublished routes (/api/_ext/bulkmail/...)

    const api = (op, body) => app.pb.send("/api/_c/bulkmail/v1/" + op, { method: "POST", body, requestKey: null });
    const ext = (path, body) => app.pb.send("/api/_ext/bulkmail/" + path, { method: "POST", body, requestKey: null });
    const reachOf = (id) => app.pb.send("/api/_ext/bulkmail/reach", { query: { campaign: id }, requestKey: null });
    const getReporting = () => app.pb.send("/api/_ext/bulkmail/reporting", { requestKey: null });
    const getSettings = async () =>
        (await app.pb.send("/api/_c/settings/v1/get", { query: { extension: "bulkmail" }, requestKey: null })).values;
    const saveSettings = async (values) =>
        (await app.pb.send("/api/_c/settings/v1/save", { method: "POST", body: { extension: "bulkmail", values }, requestKey: null })).values;

    const one = (col, id, options = {}) => app.pb.collection(col).getOne(id, { requestKey: null, ...options });
    const all = (col, options = {}) => app.pb.collection(col).getFullList({ requestKey: null, ...options });
    const countOf = async (col, filter = "") =>
        (await app.pb.collection(col).getList(1, 1, { fields: "id", filter, requestKey: null })).totalItems;
    const allTopics = () => all(T, { sort: "sort,created" });

    function fail(err) {
        if (!err?.isAbort) app.checkApiError(err);
    }
    // subscribe listens to a collection's changes; what it returns stops it, also while it's still connecting
    function subscribe(col, topic, fn, options) {
        let off, stopped = false;
        app.pb.collection(col).subscribe(topic, fn, options).then((v) => {
            off = v;
            if (stopped) off();
        }).catch((err) => console.warn("bulkmail: no live updates:", err));
        return () => {
            stopped = true;
            off?.();
        };
    }
    // the collections and views an audience can come from
    async function ensureCollections() {
        if (!app.store.collections.length) await app.store.loadCollections();
    }
    const appCollections = () => app.store.collections.filter((c) => !c.name.startsWith("_"));

    // setErrors shows messages under the fields with those names, as an API error does
    const setErrors = (errors) =>
        (app.store.errors = Object.fromEntries(Object.entries(errors).map(([k, message]) => [k, { message }])));

    // ---------------------------------------------------------------------------------------------------------
    // small parts

    const icon = (name) => t.i({ className: name, ariaHidden: true });
    const txt = (...children) => t.span({ className: "txt" }, ...children);
    const hint = (...children) => t.span({ className: "txt-hint" }, ...children);
    const none = () => hint("N/A");
    const date = (value) => (value ? app.components.formattedDate({ value, short: true }) : none());
    const loader = () => t.div({ className: "block txt-center p-base" }, t.span({ className: "loader lg" }));

    // field is a stock form field: a label tied to its input, with the help text under the box
    function field(text, input, help) {
        const id = "bulkmail_" + app.utils.randomString();
        return [
            t.div({ className: "field" }, t.label({ htmlFor: id }, text), input(id)),
            help ? t.div({ className: "field-help" }, help) : null,
        ];
    }
    function toggle(text, attrs, help) {
        const id = "bulkmail_" + app.utils.randomString();
        return [
            t.div({ className: "field" }, t.input({ id, type: "checkbox", className: "switch", ...attrs }), t.label({ htmlFor: id }, txt(text))),
            help ? t.div({ className: "field-help" }, help) : null,
        ];
    }
    // a date and time in UTC, as the server keeps it. A minute left as it was keeps its seconds.
    function utcInput(id, name, get, set, attrs = {}) {
        const shown = (v) => (v || "").replace(" ", "T").slice(0, 16);
        const stored = (v) => (shown(get()) === v ? get() : v.replace("T", " ") + ":00.000Z");
        return t.input({
            id, name, type: "datetime-local", ...attrs,
            value: () => shown(get()),
            // half a date is empty: it counts as cleared only once the field is left
            onchange: (e) => e.target.value && set(stored(e.target.value)),
            onblur: (e) => set(e.target.value ? stored(e.target.value) : ""),
        });
    }

    function newButton(text, onclick, secondary) {
        return t.button({ type: "button", className: secondary ? "btn secondary expanded-lg m-t-10" : "btn", onclick },
            icon("ri-add-line"), txt(text));
    }

    // table is a stock list. rows() gives its rows; with none, empty() gives the text and what goes under it.
    function table({ heads, loading, rows, empty, sticky = true }) {
        return t.div({ className: sticky ? "page-table-wrapper" : "block", style: "overflow-x:auto" },
            t.table({ className: "responsive-table" },
                t.thead({ className: sticky ? "sticky" : "" }, t.tr(null, ...heads.map((h) => (h instanceof Element ? h : t.th(null, h))))),
                t.tbody(null, () => {
                    const list = rows();
                    if (list.length) return list;
                    if (loading()) {
                        return t.tr(null, t.td({ colSpan: 99, style: "height:59px" }, t.span({ className: "skeleton-loader" })));
                    }
                    const [text, ...more] = empty();
                    return t.tr(null, t.td({ colSpan: 99, style: "height:59px" },
                        t.div({ className: "sticky-content txt-center txt-hint" }, t.div({ className: "txt-bold" }, text), ...more)));
                })));
    }
    const actionHead = () => t.th({ className: "col-type-action min-width" });
    // a row that opens something, with the mouse or the keyboard
    function openRow(open, ...cells) {
        return t.tr({
            tabIndex: 0, className: "handle", onclick: open,
            onkeydown: (e) => {
                if (e.target === e.currentTarget && (e.key === "Enter" || e.key === " ")) {
                    e.preventDefault();
                    open();
                }
            },
        }, ...cells);
    }
    const arrowCell = () => t.td({ className: "col-type-action min-width" }, icon("ri-arrow-right-line"));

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
            t.nav({ className: "sidebar-content scrollable" },
                t.details({ className: "nav-group", open: true },
                    t.summary({ tabIndex: -1, onfocusout: () => false, onclick: () => false, onkeyup: () => false }, "Bulk mail"),
                    ...links.map(([href, iconName, text]) =>
                        t.a({ href, className: () => `nav-item ${app.utils.isActivePath(href, false) ? "active" : ""}` }, icon(iconName), txt(text))),
                )),
        );
    }

    // layout mirrors the stock pages: breadcrumbs with secondary (icon) and primary buttons in the header, a
    // full-width body for lists (like Collections) or a centered wrapper for forms (like Settings), and the
    // footer with an optional total and the credits.
    function layout({ title, secondary = [], primary = [], wide = false, total = null, onunmount }, ...content) {
        app.store.title = title;
        return t.div({ className: "page page-bulkmail", onunmount },
            sidebar(),
            t.div({ className: "page-content full-height" },
                t.header({ className: "page-header flex-nowrap" },
                    t.nav({ className: "breadcrumbs" }, t.div(null, "Mail"), t.div(null, title)),
                    t.div({ className: "page-header-secondary-btns", hidden: !secondary.length }, ...secondary),
                    t.div({ className: "page-header-primary-btns", hidden: !primary.length }, ...primary)),
                wide ? content : t.div({ className: "wrapper m-b-base" }, ...content),
                t.footer({ className: "page-footer" },
                    total ? t.span({ className: "total-count" }, "Total: ", total) : null,
                    app.components.credits())));
    }

    app.store.headerLinks.splice(Math.max(app.store.headerLinks.length - 1, 0), 0, {
        href: "#/bulkmail",
        icon: "ri-mail-send-line",
        label: "Mail",
    });

    // ---------------------------------------------------------------------------------------------------------
    // modals

    // The open modal is in the address. Closing one clears its part, unless the address moved on to another.
    const setAddress = (params) => app.utils.replaceHashQueryParams(params);
    function clearAddress(key, id, ...more) {
        const query = new URLSearchParams(window.location.hash.split("?")[1] || "");
        if (query.get(key) !== id) return;
        setAddress(Object.fromEntries([key, ...more].map((k) => [k, null])));
    }

    // openModal opens a panel like the stock ones: a title with a menu and tabs, the content, and a footer that starts
    // with Close. menu is [{ icon, text, onclick, danger, hidden }], tabs is { get, set, items: { name: label } } and
    // the content one element for each tab. dirty() asks before unsaved changes are lost; submit() runs on Save and Ctrl+S.
    function openModal(o, ...content) {
        const id = "bulkmail_" + app.utils.randomString();
        app.store.errors = null;
        const modal = t.div({
            pbEvent: o.pbEvent,
            className: `modal ${o.className || ""}`,
            onbeforeclose: (_, forced) => {
                if (forced || !o.dirty?.()) return true;
                return new Promise((resolve) =>
                    app.modals.confirm("You have unsaved changes. Do you really want to discard them?",
                        () => resolve(true), () => resolve(false), { yesButton: "Yes, discard" }));
            },
            onafterclose: (el) => {
                el.remove();
                o.onclose?.();
            },
            onunmount: () => o.onunmount?.(),
            onkeydown: (e) => {
                if (o.submit && (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") {
                    e.preventDefault();
                    e.stopPropagation();
                    o.submit();
                }
            },
        },
            t.header({ className: "modal-header isolated" }, t.div({ className: "grid sm" },
                t.div({ className: "col-12 flex" },
                    t.h6({ className: "modal-title" }, o.title),
                    o.badge || null,
                    t.div({ className: "flex-fill" }),
                    o.menu ? [
                        t.button({ type: "button", className: "btn sm circle transparent", title: "More options", "html-popovertarget": id + "_menu" }, icon("ri-more-line")),
                        t.div({ id: id + "_menu", className: "dropdown nowrap modal-header-dropdown", popover: "auto" },
                            ...o.menu.map((item) => t.button({
                                type: "button",
                                className: `dropdown-item ${item.danger ? "txt-danger" : ""}`,
                                hidden: item.hidden || false,
                                onclick: (e) => {
                                    e.target.closest(".dropdown").hidePopover();
                                    item.onclick();
                                },
                            }, icon(item.icon), txt(item.text)))),
                    ] : null),
                o.tabs ? t.div({ className: "col-12" }, t.nav({ className: "tabs-header equal-width" },
                    ...Object.entries(o.tabs.items).map(([name, text]) => t.button({
                        type: "button",
                        "html-data-tab": name,
                        className: () => `tab-item ${o.tabs.get() === name ? "active" : ""}`,
                        "html-aria-pressed": () => String(o.tabs.get() === name),
                        onclick: () => o.tabs.set(name),
                    }, txt(text))))) : null)),
            t.form({
                id, className: "modal-content", noValidate: true,
                onsubmit: (e) => {
                    e.preventDefault();
                    o.submit?.();
                },
            },
                ...(o.before || []),
                ...(o.tabs
                    ? Object.keys(o.tabs.items).map((name, i) => t.div({
                        "html-data-tab": name, className: "tab-content-wrapper block", hidden: () => o.tabs.get() !== name,
                    }, content[i]))
                    : content)),
            t.footer({ className: "modal-footer" },
                t.button({ type: "button", className: "btn transparent m-r-auto", onclick: () => app.modals.close(modal) }, txt("Close")),
                ...(o.footer || []),
                o.submit ? t.button({
                    type: "submit", "html-form": id,
                    className: () => `btn expanded-lg ${o.saving?.() ? "loading" : ""}`,
                    hidden: () => !!o.locked?.(),
                    disabled: () => !!o.saving?.() || (o.dirty ? !o.dirty() : false),
                }, txt(o.submitText || "Save changes")) : null));
        document.body.appendChild(modal);
        app.modals.open(modal);
        return modal;
    }

    // tell shows a message with nothing to confirm
    function tell(title, ...lines) {
        openModal({ className: "popup sm", title }, ...lines.map((line) => t.p(null, line)));
    }
    // ask is app.modals.confirm with a question and the facts to weigh, one a line
    function ask(question, lines, yes, options) {
        lines = lines.filter(Boolean);
        const content = !lines.length ? question : () => t.div(null,
            t.h6({ className: "block txt-center" }, question),
            t.ul({ className: "m-t-sm" }, ...lines.map((line) => t.li(null, line))));
        app.modals.confirm(content, yes, null, options);
    }

    // editor keeps the form of one record. data: { live, form, base, saving }; formOf(record) is the form it starts as,
    // base its JSON. The server's copy replaces an untouched form; a touched one is never overwritten or saved over
    // someone else's change.
    function editor(col, record, formOf, more = {}) {
        const data = store({ live: record, form: formOf(record), base: JSON.stringify(formOf(record)), saving: false, busy: false, ...more });
        const dirty = () => JSON.stringify(data.form) !== data.base;
        function reset(rec) {
            data.live = rec;
            data.form = formOf(rec);
            data.base = JSON.stringify(formOf(rec));
        }
        function update(rec) {
            if (!dirty() && JSON.stringify(formOf(rec)) !== data.base) reset(rec);
            else data.live = rec;
        }
        // save runs prepare(fresh), which gives the fields to write or nothing after showing what's wrong
        async function save(prepare) {
            if (!dirty()) return true;
            if (data.saving) return false;
            data.saving = true;
            app.store.errors = null;
            try {
                const fresh = await one(col, data.live.id);
                if (JSON.stringify(formOf(fresh)) !== data.base) {
                    app.modals.confirm("Someone changed this since you opened it. Load their version? What you changed here is lost.",
                        () => reset(fresh), null, { yesButton: "Load their version", noButton: "Keep editing" });
                    return false;
                }
                const values = await prepare(fresh);
                if (!values) return false;
                const sent = JSON.stringify(data.form);
                const saved = await app.pb.collection(col).update(fresh.id, values, { requestKey: null });
                if (JSON.stringify(data.form) === sent) {
                    reset(saved);
                } else { // typed on while it was saving
                    data.live = saved;
                    data.base = JSON.stringify(formOf(saved));
                }
                return true;
            } catch (err) {
                fail(err);
                return false;
            } finally {
                data.saving = false;
            }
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
        return { data, dirty, reset, update, save, busy };
    }

    // ---------------------------------------------------------------------------------------------------------
    // the topic of a campaign or a mail template: form.topic is a topic's id, NOTICE or NEW_TOPIC (form.newTopic names it)

    const topicOf = (r) => (r.transactional ? NOTICE : r.topic || "");
    const topicText = (r, topics) =>
        r.transactional ? "Account notice" : topics.find((tp) => tp.id === r.topic)?.name || "No topic";

    // data has form and topics
    function topicField(data, locked = () => false) {
        return [
            // drawn again when the topics change: a select looks its value up in the options it has
            () => {
                const options = [
                    ...data.topics.map((tp) => ({ value: tp.id, label: tp.name })),
                    { value: NEW_TOPIC, label: "A new topic…" },
                    { value: NOTICE, label: "None: a notice about their account" },
                ];
                return t.div(null, field("Topic",
                    (id) => app.components.select({
                        id, name: "topic", required: true, options,
                        disabled: locked,
                        value: () => data.form.topic,
                        onchange: (sel) => (data.form.topic = sel?.[0]?.value || ""),
                    }),
                    () => data.form.topic === NOTICE
                        ? "Only for notices about someone's account, such as a billing change. It has no unsubscribe link, and people who unsubscribed get it too."
                        : "People can unsubscribe from this topic and keep the others."));
            },
            t.div({ className: "m-t-sm", hidden: () => data.form.topic !== NEW_TOPIC }, field("New topic",
                (id) => t.input({
                    id, name: "newTopic", type: "text", placeholder: "Product news", disabled: locked,
                    value: () => data.form.newTopic, oninput: (e) => (data.form.newTopic = e.target.value),
                }))),
        ];
    }
    // topicValues gives the topic fields to save, after making a new topic; nothing when there's something to fill in
    async function topicValues(data) {
        const { topic, newTopic } = data.form;
        if (!topic) {
            setErrors({ topic: "Choose a topic, or that it's a notice about their account." });
            return null;
        }
        if (topic !== NEW_TOPIC) return { transactional: topic === NOTICE, topic: topic === NOTICE ? "" : topic };
        if (!newTopic.trim()) {
            setErrors({ newTopic: "Name the new topic." });
            return null;
        }
        try {
            const made = await app.pb.collection(T).create({ name: newTopic.trim() }, { requestKey: null });
            data.topics = await allTopics();
            data.form.topic = made.id; // so saving again after an error doesn't make it twice
            data.form.newTopic = "";
            return { transactional: false, topic: made.id };
        } catch (err) {
            setErrors({ newTopic: err.response?.data?.name?.message || err.message });
            return null;
        }
    }

    // ---------------------------------------------------------------------------------------------------------
    // previews and test sends

    // mail is written for a white page, so its frames are white in dark mode too
    const frameStyle = "display:block;width:100%;border:1px solid var(--surfaceAlt3Color);border-radius:var(--borderRadius);background:#fff";
    const remoteImage = /<img[^>]+src\s*=\s*["']?https?:/i;

    // openPreview shows a rendered message and sends a test of it. render() gives { to, from, subject, html, text };
    // send(to) sends the test; controls go above the message and call refresh.
    function openPreview({ title, render, send, to = "", controls = () => null }) {
        const data = store({ message: null, error: "", loading: true, sending: false, to });
        async function refresh() {
            data.loading = true;
            data.error = "";
            try {
                data.message = await render();
            } catch (err) {
                data.message = null;
                data.error = err.response?.message || err.message;
            }
            data.loading = false;
        }
        async function test() {
            if (data.sending) return;
            data.sending = true;
            try {
                const address = data.to.trim() || app.store.superuser?.email;
                await send(address, data.to.trim());
                app.toasts.success("Test sent to " + address + ".");
            } catch (err) {
                fail(err);
            }
            data.sending = false;
        }
        refresh();
        openModal({ className: "lg", title: ["Preview ", t.strong(null, title)] },
            controls(refresh),
            () => {
                if (data.error) return t.div({ className: "alert danger" }, data.error);
                const m = data.message;
                if (!m) return loader();
                return t.div({ className: "block" },
                    t.p(null, hint("Subject: "), t.strong(null, m.subject)),
                    t.p(null, hint("From: "), m.from),
                    t.p(null, hint("To: "), m.to),
                    m.html ? t.iframe({ className: "m-t-sm", title: "Message", sandbox: "", srcdoc: m.html, style: frameStyle + ";height:420px" }) : null,
                    remoteImage.test(m.html || "")
                        ? t.div({ className: "field-help" }, "Pictures from the web don't show here. Send yourself a test to see them.") : null,
                    t.details({ className: "m-t-sm", open: !m.html },
                        t.summary({ className: "txt-hint" }, "Text version"),
                        t.pre({ className: "txt-mono txt-sm", style: "white-space:pre-wrap" }, m.text)));
            },
            t.hr(),
            t.div({ className: "grid sm" },
                t.div({ className: "col-lg-9" }, field("Send a test to",
                    (id) => t.input({
                        id, type: "text", placeholder: app.store.superuser?.email || "",
                        value: () => data.to, oninput: (e) => (data.to = e.target.value),
                        onkeydown: (e) => {
                            if (e.key === "Enter") {
                                e.preventDefault();
                                test();
                            }
                        },
                    }),
                    "Leave it empty to send it to yourself. Separate several addresses with commas.")),
                t.div({ className: "col-lg-3" }, t.button({
                    type: "button", className: () => `btn block outline ${data.sending ? "loading" : ""}`,
                    disabled: () => data.sending || !data.message, onclick: test,
                }, icon("ri-mail-send-line"), txt("Send test")))));
    }

    // ---------------------------------------------------------------------------------------------------------
    // rows in pages: recipients, template sends and suppressions load the next page with a button

    function pages({ col, query, per = 50, onpage = async () => {} }) {
        const key = "bulkmail_" + app.utils.randomString();
        const data = store({ items: [], total: 0, page: 0, more: false, loading: true });
        async function load(page = 1) {
            data.loading = true;
            try {
                const res = await app.pb.collection(col()).getList(page, per, { ...query(), requestKey: key });
                await onpage(res.items, page);
                data.items = page === 1 ? res.items : [...data.items, ...res.items];
                data.total = res.totalItems;
                data.page = page;
                data.more = page < res.totalPages;
            } catch (err) {
                if (err.isAbort) return; // a newer load took over
                fail(err);
            }
            data.loading = false;
        }
        const more = () => t.div({ className: "block txt-center m-t-sm", hidden: () => !data.more },
            t.button({ type: "button", className: () => `btn secondary ${data.loading ? "loading" : ""}`, disabled: () => data.loading,
                onclick: () => load(data.page + 1) }, txt("Load more")));
        return { data, load, more };
    }

    // a search box and a status choice over a list; data has search and status
    function searchRow(data, placeholder, names, load) {
        let timer;
        return t.div({ className: "grid sm m-b-sm" },
            t.div({ className: "col-lg-8" }, t.div({ className: "field" }, t.input({
                type: "search", placeholder, ariaLabel: placeholder,
                value: () => data.search,
                oninput: (e) => {
                    data.search = e.target.value;
                    clearTimeout(timer);
                    timer = setTimeout(() => load(), 300);
                },
                onkeydown: (e) => e.key === "Enter" && e.preventDefault(),
            }))),
            t.div({ className: "col-lg-4" }, t.div({ className: "field" }, app.components.select({
                required: true,
                options: [{ value: "", label: "Every status" }, ...Object.entries(names).map(([value, [text]]) => ({ value, label: text }))],
                value: () => data.status,
                onchange: (sel) => {
                    data.status = sel?.[0]?.value || "";
                    load();
                },
            }))));
    }

    // ---------------------------------------------------------------------------------------------------------
    // starting, resuming and canceling a campaign. Real mail goes out from here: each step reads the campaign again
    // and asks first, with how many people it's about.

    const suppressedText = (n) => `${num(n)} more ${n === 1 ? "address matches, but is" : "addresses match, but are"} suppressed.`;

    // confirmSend asks, then starts the campaign: now, or at the time it's set to. started(record) runs after.
    async function confirmSend(id, started) {
        const [c, r] = await Promise.all([one(C, id), reachOf(id)]);
        if (!["draft", "done", "paused"].includes(c.status)) {
            app.toasts.error(`A ${statusName(c)} campaign can't be started.`);
            return;
        }
        if (r.problem) return tell(`"${c.name}" can't be sent yet`, r.problem[0].toUpperCase() + r.problem.slice(1) + ".");
        const at = r.at ? utc(r.at) : "";
        const lines = [
            r.mailed && `${people(r.mailed)} who match were in the last run, and don't get it again.`,
            r.suppressed && suppressedText(r.suppressed),
            c.repeat_days && `${everyText(c.repeat_days)} it goes to everyone who matches then, until ${c.repeat_until ? utc(c.repeat_until) : "you cancel it"}.`,
        ];
        if (!r.count && !at && !c.repeat_days) return tell(`"${c.name}" reaches 0 people now`, ...lines.filter(Boolean));
        const question = at
            ? `Send "${c.name}" at ${at}? It reaches ${people(r.count)} as of now. The audience is looked up again when it starts.`
            : `Send "${c.name}" to ${people(r.count)} now?`;
        ask(question, lines, async () => {
            try {
                const now = await one(C, id);
                if (now.updated !== c.updated) {
                    app.toasts.error("The campaign changed since you were asked. Nothing was sent. Check it and try again.");
                    return;
                }
                if (r.at && past(r.at)) {
                    app.toasts.error("The time it was set to has passed. Nothing was sent. Set another time, or clear it to send now.");
                    return;
                }
                const { campaign } = await api("start", { campaign: id });
                app.toasts.success(campaign.status === "scheduled" ? `Scheduled for ${utc(campaign.scheduled_at)}.` : `Sending to ${people(r.count)}.`);
                await started(campaign);
            } catch (err) {
                fail(err);
            }
        }, { yesButton: at ? "Schedule" : `Send to ${people(r.count)}`, noButton: "Don't send" });
    }

    const lastRun = (runs) => runs.reduce((m, r) => (!m || r.n > m.n ? r : m), null);
    const openRunOf = (runs) => lastRun(runs.filter((r) => !["done", "canceled"].includes(r.status)));
    const runsOf = (id) => all(R, { filter: app.pb.filter("campaign = {:id}", { id }), sort: "-n" });

    // resume carries on a run that was paused while sending. One paused before it started would start sending, so
    // that asks as a new send does.
    async function resume(id, resumed) {
        const run = openRunOf(await runsOf(id));
        if (run?.status !== "paused" || !run.started_at) return confirmSend(id, resumed);
        const { campaign } = await api("resume", { campaign: id });
        app.toasts.success("Sending again.");
        await resumed(campaign);
    }

    async function confirmCancel(id, canceled) {
        const [c, runs] = await Promise.all([one(C, id), runsOf(id)]);
        if (!["scheduled", "sending", "paused"].includes(c.status)) {
            app.toasts.error(`A ${statusName(c)} campaign can't be canceled.`);
            return;
        }
        const run = openRunOf(runs);
        const lines = [];
        if (run?.started_at) {
            lines.push(`${people(run.sent)} had it already.`, `${people(run.queued)} in the queue won't get it.`);
        } else {
            const r = await reachOf(id);
            const time = run?.scheduled_at || c.scheduled_at;
            lines.push(`The run ${time ? "planned for " + utc(time) : "that was waiting"} won't be sent. It reaches ${people(r.count)} as of now.`);
        }
        if (c.repeat_days) lines.push("No more runs are scheduled.");
        ask(`Cancel "${c.name}"? This can't be undone.`, lines, async () => {
            try {
                const { campaign } = await api("cancel", { campaign: id });
                app.toasts.success("Canceled.");
                await canceled(campaign);
            } catch (err) {
                fail(err);
            }
        }, { yesButton: "Cancel the campaign", noButton: "Keep it" });
    }

    async function confirmDeleteCampaign(id, deleted) {
        const filter = app.pb.filter("campaign = {:id}", { id });
        const [c, runs, sends] = await Promise.all([one(C, id), countOf(R, filter), countOf(S, filter)]);
        if (c.status === "sending") {
            app.toasts.error("It's sending. Pause or cancel it to delete it.");
            return;
        }
        ask(`Delete "${c.name}"${runs ? `, its ${plural(runs, "run")} and the list of the ${plural(sends, "recipient")} they went to` : ""}? This can't be undone.`,
            [c.status === "scheduled" && `It's scheduled for ${utc(c.scheduled_at)}, and won't be sent.`],
            async () => {
                try {
                    await app.pb.collection(C).delete(id, { requestKey: null });
                    app.toasts.success("Deleted.");
                    await deleted();
                } catch (err) {
                    fail(err);
                }
            }, { yesButton: "Delete" });
    }

    async function duplicateCampaign(id) {
        const c = await one(C, id);
        const copy = { status: "draft", name: ("Copy of " + c.name).slice(0, 200) };
        for (const k of ["subject", "html", "text", "from_name", "from_address", "audience", "vars", "rate_per_sec", "test_to",
            "repeat_days", "repeat_until", "transactional", "topic"]) copy[k] = c[k];
        return await app.pb.collection(C).create(copy, { requestKey: null });
    }

    // ---------------------------------------------------------------------------------------------------------
    // campaigns: the list, with how many are in each state

    const totalOf = (c) => (c.queued || 0) + (c.sent || 0) + (c.skipped || 0) + (c.failed || 0);
    function sentCell(c) {
        const total = totalOf(c);
        if (!total) return none();
        const rest = [c.skipped && `${num(c.skipped)} skipped`, c.failed && `${num(c.failed)} failed`].filter(Boolean).join(", ");
        const done = total - (c.queued || 0);
        return t.div(null,
            t.div(null, num(c.sent), c.sent !== total ? hint(` of ${num(total)}`) : null),
            c.status === "sending"
                ? t.div({
                    role: "progressbar", ariaLabel: "Sent", ariaValueNow: String(Math.round((done / total) * 100)),
                    style: "height:4px;margin:4px 0;border-radius:2px;background:var(--surfaceAlt3Color)",
                }, t.div({ style: `height:100%;border-radius:inherit;background:var(--successColor);width:${(done / total) * 100}%` })) : null,
            rest ? t.div({ className: "txt-hint txt-sm" }, rest) : null);
    }
    function whenCell(c, runs = 0) {
        const [text, at] = c.status === "scheduled" ? ["Goes out", c.scheduled_at]
            : c.finished_at && ["done", "canceled"].includes(c.status) ? ["Finished", c.finished_at]
                : c.started_at && c.status !== "draft" ? ["Started", c.started_at] : ["Edited", c.updated];
        const more = [c.repeat_days && everyText(c.repeat_days), runs > 1 && `sent ${num(runs)} times`].filter(Boolean).join(", ");
        return t.div(null, t.div(null, hint(text + " "), utc(at)), more ? t.div({ className: "txt-hint txt-sm" }, more) : null);
    }

    app.routes.superuserOnly("#/bulkmail", (route) => {
        const q = (k) => route.query?.[k]?.[0] || "";
        const data = store({ loading: true, items: [], runs: {}, topics: [], status: q("status"), settings: null });

        async function load() {
            data.loading = true;
            try {
                const [items, runs, topics, settings] = await Promise.all([
                    all(C, { sort: "-created" }),
                    all(R, { fields: "campaign,started_at" }),
                    allTopics(),
                    getSettings(),
                ]);
                const counts = {};
                for (const r of runs) if (r.started_at) counts[r.campaign] = (counts[r.campaign] || 0) + 1;
                data.runs = counts;
                data.topics = topics;
                data.settings = settings;
                data.items = items;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }
        // a campaign that's sending changes often: its row is replaced, and the rest is read again after a pause
        let timer;
        const stop = subscribe(C, "*", (e) => {
            const i = data.items.findIndex((c) => c.id === e.record.id);
            if (e.action === "update" && i >= 0) data.items[i] = e.record;
            clearTimeout(timer);
            timer = setTimeout(load, 1500);
        });

        const pickStatus = (status) => {
            data.status = status;
            setAddress({ status: status || null });
        };
        const statusButton = (status, text) => t.button({
            type: "button",
            className: () => `btn sm ${data.status === status ? "secondary" : "transparent"}`,
            "html-aria-pressed": () => String(data.status === status),
            hidden: () => !!status && data.status !== status && !data.items.some((c) => c.status === status),
            onclick: () => pickStatus(status),
        }, txt(() => `${text} (${num(status ? data.items.filter((c) => c.status === status).length : data.items.length)})`));

        load();
        if (q("campaign")) openCampaign(q("campaign"), { tab: q("tab"), run: q("run") });

        return layout({
            title: "Campaigns",
            secondary: [app.components.refreshButton({ onclick: load })],
            primary: [newButton("New campaign", newCampaign)],
            wide: true,
            total: () => data.items.length,
            onunmount: () => {
                clearTimeout(timer);
                stop();
            },
        },
            t.div({ className: "flex flex-wrap gap-5 m-b-sm" },
                statusButton("", "All"),
                ...Object.entries(STATUSES).map(([k, [text]]) => statusButton(k, text)),
                t.div({ className: "flex-fill" }),
                () => {
                    const s = data.settings;
                    if (!s) return null;
                    return s.allowed
                        ? hint(`Sent today: ${num(s.sentToday)}${s.daily ? ` of ${num(s.daily)}` : ""}`)
                        : t.span({ className: "txt-danger" }, "Bulk mail isn't available for this app.");
                }),
            table({
                heads: ["Campaign", "Status", "Sent", "When", actionHead()],
                loading: () => data.loading,
                empty: () => data.status
                    ? ["No campaigns with this status."]
                    : ["No campaigns yet", t.div(null, "A campaign is one message to many people, such as a newsletter."), newButton("New campaign", newCampaign, true)],
                rows: () => data.items.filter((c) => !data.status || c.status === data.status).map((c) => openRow(() => openCampaign(c.id),
                    t.td(null, t.div({ className: "txt-bold" }, c.name), t.div({ className: "txt-hint txt-sm" }, topicText(c, data.topics))),
                    t.td(null, label(STATUSES, c.status || "draft")),
                    t.td(null, sentCell(c)),
                    t.td(null, whenCell(c, data.runs[c.id])),
                    arrowCell())),
            }));
    });

    async function newCampaign() {
        let topics;
        try {
            topics = await allTopics();
        } catch (err) {
            return fail(err);
        }
        const data = store({ form: { name: "", topic: "", newTopic: "" }, topics, saving: false });
        const modal = openModal({
            pbEvent: "bulkmailNewCampaign", title: "New campaign", submitText: "Create",
            saving: () => data.saving,
            dirty: () => !!(data.form.name || data.form.topic),
            submit: async () => {
                if (data.saving) return;
                app.store.errors = null;
                const name = data.form.name.trim();
                if (!name) return setErrors({ name: "Name the campaign." });
                data.saving = true;
                try {
                    const topic = await topicValues(data);
                    if (topic) {
                        const c = await app.pb.collection(C).create({
                            name, ...topic, status: "draft", vars: {},
                            audience: { collection: "users", filter: "verified = true", email_field: "email" },
                        }, { requestKey: null });
                        app.modals.close(modal, true);
                        openCampaign(c.id);
                    }
                } catch (err) {
                    fail(err);
                }
                data.saving = false;
            },
        },
            field("Name", (id) => t.input({
                id, name: "name", type: "text", required: true, maxLength: 200, autofocus: true, placeholder: "July news",
                value: () => data.form.name, oninput: (e) => (data.form.name = e.target.value),
            }), "Only you see it."),
            t.div({ className: "m-t-base" }, topicField(data)));
    }

    // ---------------------------------------------------------------------------------------------------------
    // variables: what's stored is {name: value}, or {name: {sql: "..."}} for a value a query computes when sending starts

    const VAR_TYPES = [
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
    function varsValue(rows) {
        const out = {};
        for (const v of rows) {
            const name = v.name.trim();
            if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(name)) throw new Error(`"${name}" isn't a variable name: use letters, digits and _, starting with a letter.`);
            if (Object.hasOwn(out, name) || ["record", "campaign", "email"].includes(name)) throw new Error(`The variable name "${name}" is taken.`);
            if (v.type === "text") {
                out[name] = v.value;
            } else if (v.type === "number") {
                if (v.value.trim() === "" || !Number.isFinite(Number(v.value))) throw new Error(`The variable "${name}" needs a number.`);
                out[name] = Number(v.value);
            } else if (v.type === "sql") {
                if (!v.value.trim()) throw new Error(`The variable "${name}" needs a query.`);
                out[name] = { sql: v.value };
            } else {
                try {
                    out[name] = JSON.parse(v.value);
                } catch (_) {
                    throw new Error(`The variable "${name}" isn't valid JSON.`);
                }
            }
        }
        return out;
    }
    function varsField(data, locked) {
        const set = (rows) => (data.form.vars = clone(rows));
        return t.details({ className: "accordion" },
            t.summary(null, icon("ri-braces-line"), txt("Variables"), t.div({ className: "flex-fill" }),
                t.span({ className: "label" }, () => String(data.form.vars.length))),
            t.p({ className: "txt-hint" }, "Values the message can use as {{name}}. A SQL variable is a read-only SELECT: the value column of its first row, read once when sending starts."),
            // drawn again when a variable is added, removed or changes type, never while one is typed
            () => t.div(null, ...data.form.vars.map((v, i) => t.div({ className: "grid sm m-b-sm" },
                t.div({ className: "col-lg-3" }, field("Name", (id) => t.input({
                    id, type: "text", placeholder: "promo", disabled: locked,
                    value: () => v.name, oninput: (e) => (v.name = e.target.value),
                }))),
                t.div({ className: "col-lg-3" }, field("Type", (id) => app.components.select({
                    id, required: true, disabled: locked, options: VAR_TYPES,
                    value: () => v.type, onchange: (sel) => (v.type = sel?.[0]?.value || "text"),
                }))),
                t.div({ className: "col-lg-5" }, field(v.type === "sql" ? "Query" : "Value", (id) => t.input({
                    id, type: "text", className: ["sql", "json"].includes(v.type) ? "txt-mono" : "", disabled: locked,
                    placeholder: { number: "10", json: '["a", "b"]', sql: "SELECT COUNT(*) AS value FROM users" }[v.type] || "",
                    value: () => v.value, oninput: (e) => (v.value = e.target.value),
                }))),
                t.div({ className: "col-lg-1" }, t.button({
                    type: "button", className: "btn sm circle transparent danger", ariaLabel: app.attrs.tooltip("Remove"),
                    disabled: locked, onclick: () => set(data.form.vars.filter((_, j) => j !== i)),
                }, icon("ri-delete-bin-line")))))),
            t.button({
                type: "button", className: "btn sm secondary", disabled: locked,
                onclick: () => set([...data.form.vars, { name: "", type: "text", value: "" }]),
            }, icon("ri-add-line"), txt("Add variable")));
    }

    // ---------------------------------------------------------------------------------------------------------
    // a campaign: Message, Audience, Send and Results

    // the fields that can hold the address (the same rule as the Go side): email and text, plus json on views
    function emailFields(name) {
        const col = app.store.collections.find((c) => c.name === name);
        if (!col) return [];
        return col.fields
            .filter((f) => f.name !== "id" && f.name !== "tokenKey" &&
                (f.type === "email" || f.type === "text" || (f.type === "json" && col.type === "view")))
            .sort((a, b) => (a.type === "email" ? 0 : 1) - (b.type === "email" ? 0 : 1));
    }

    function campaignForm(c) {
        const a = c.audience || {};
        return {
            name: c.name || "", subject: c.subject || "", html: c.html || "", topic: topicOf(c), newTopic: "",
            useSQL: !!a.sql, sql: a.sql || "", collection: a.collection || "", filter: a.filter || "", emailField: a.email_field || "",
            vars: Object.entries(c.vars || {}).map(([name, v]) => varRow(name, v)),
            scheduledAt: c.scheduled_at || "", repeatDays: c.repeat_days || 0, repeatUntil: c.repeat_until || "", rate: c.rate_per_sec || 0,
        };
    }
    const audienceOf = (f) => (f.useSQL ? { sql: f.sql } : { collection: f.collection, filter: f.filter, email_field: f.emailField });
    const lockedWhy = (c) => c.status === "sending"
        ? "It's sending. Pause it to change it."
        : c.status === "canceled" ? "It was canceled, so it stays as it is. Duplicate it to send it again." : "";

    async function openCampaign(id, { tab = "", run = "" } = {}) {
        let record, runs, topics;
        try {
            [record, runs, topics] = await Promise.all([one(C, id), runsOf(id), allTopics(), ensureCollections()]);
        } catch (err) {
            clearAddress("campaign", id, "tab", "run");
            return fail(err);
        }
        const TABS = { message: "Message", audience: "Audience", send: "Send", results: "Results" };
        const { data, dirty, reset, update, save, busy } = editor(C, record, campaignForm, {
            tab: TABS[tab] ? tab : run || record.status !== "draft" ? "results" : "message",
            topics, runs, count: null, checks: null,
        });
        const locked = () => !!lockedWhy(data.live);

        function pickTab(name) {
            data.tab = name;
            setAddress({ campaign: id, tab: name === "message" ? null : name, run: null });
            if (name === "send") check();
        }
        // the tab that has the field an error is about
        const TAB_OF = { filter: "audience", sql: "audience",
            scheduled_at: "send", repeat_until: "send", rate_per_sec: "send" };
        function showErrors(errors) {
            data.tab = TAB_OF[Object.keys(errors)[0]] || "message";
            setErrors(errors);
            return null;
        }

        async function saveCampaign() {
            const was = dirty();
            const ok = await save(async (fresh) => {
                if (lockedWhy(fresh)) {
                    data.live = fresh;
                    app.toasts.error(lockedWhy(fresh));
                    return null;
                }
                const f = data.form;
                if (!f.name.trim()) return showErrors({ name: "Name the campaign." });
                // a scheduled campaign whose time is cleared or in the past goes out at once, so that has to be asked
                if (fresh.status === "scheduled" && f.scheduledAt !== (fresh.scheduled_at || "") && (!f.scheduledAt || past(f.scheduledAt))) {
                    return showErrors({ scheduled_at: "That would send it now. To send it now, pause it, save this again and press Resume, which asks first." });
                }
                let vars;
                try {
                    vars = varsValue(f.vars);
                } catch (err) {
                    data.tab = "message";
                    app.toasts.error(err.message);
                    return null;
                }
                const topic = await topicValues(data);
                if (!topic) {
                    data.tab = "message";
                    return null;
                }
                return {
                    name: f.name.trim(), subject: f.subject, html: f.html, ...topic, audience: audienceOf(f), vars,
                    scheduled_at: f.scheduledAt, repeat_days: f.repeatDays, repeat_until: f.repeatDays ? f.repeatUntil : "", rate_per_sec: f.rate,
                };
            });
            if (ok && was && data.tab === "send") check();
            const refused = Object.entries(app.store.errors || {})[0];
            if (!ok && refused) { // the audience is one field on the server, and several here
                if (refused[0] === "audience") showErrors({ [data.form.useSQL ? "sql" : "filter"]: refused[1].message });
                else data.tab = TAB_OF[refused[0]] || "message";
            }
            return ok;
        }
        const submit = async () => {
            if (dirty() && await saveCampaign()) app.toasts.success("Saved.");
        };

        // what's missing before it can be sent, as saved; the server says the same when it's started
        let checking = 0;
        async function check() {
            const turn = ++checking;
            data.checks = null;
            if (!["draft", "done", "paused"].includes(data.live.status)) return;
            try {
                const c = data.live, a = c.audience || {};
                const [s, app_, reporting, r] = await Promise.all([
                    getSettings(), app.pb.settings.getAll({ requestKey: null }), getReporting(), reachOf(id)]);
                if (turn !== checking) return;
                const go = (tab) => ({ onclick: () => pickTab(tab) });
                const items = [];
                if (!s.allowed) {
                    items.push({ text: "Bulk mail isn't available for this app." });
                } else {
                    if (!c.subject?.trim()) items.push({ text: "Write a subject.", ...go("message") });
                    if (!c.html?.trim() && !c.text?.trim()) items.push({ text: "Write the message.", ...go("message") });
                    if (!c.transactional && !c.topic) items.push({ text: "Choose a topic.", ...go("message") });
                    if (!a.sql && !a.collection) items.push({ text: "Choose who gets it.", ...go("audience") });
                    if (!app_.meta?.senderAddress && !c.from_address) items.push({ text: "Set the app's sender address.", href: "#/settings/mail" });
                    if (!c.transactional) {
                        if (!s.postalAddress?.trim()) items.push({ text: "Add your postal address, which the footer shows.", href: "#/bulkmail/settings" });
                        if (!reporting.ok && !reporting.exempt && !s.sendWithoutReporting) {
                            items.push({
                                text: "Set up bounce reporting, so addresses that no longer work get no more mail.",
                                href: reporting.setupUrl || "#/bulkmail/settings",
                            });
                        }
                    }
                    if (!items.length && r.problem) items.push({ text: r.problem[0].toUpperCase() + r.problem.slice(1) + "." });
                    if (!items.length && !r.count && !r.at && !c.repeat_days) {
                        items.push({ text: r.mailed ? "Everyone who matches the audience was in the last run already."
                            : r.suppressed ? "Everyone who matches the audience is suppressed." : "Nobody matches the audience now.", ...go("audience") });
                    }
                }
                data.checks = { items, ready: `Ready to send to ${people(r.count)}.` + (r.suppressed ? " " + suppressedText(r.suppressed) : "") };
            } catch (err) {
                fail(err);
                if (turn === checking) data.checks = { items: [{ text: "This couldn't be checked. Open the tab again." }] };
            }
        }

        // after an action: what the server says now, and the runs it made
        async function changed(rec) {
            reset(rec);
            data.runs = await runsOf(id);
            if (data.tab === "send") check();
        }
        const act = (fn, tabAfter) => () => busy(async () => {
            if (!locked() && !(await saveCampaign())) return;
            await fn(id, async (rec) => {
                await changed(rec);
                if (tabAfter) pickTab(tabAfter);
            });
        });
        // pausing and canceling stop mail, so they never wait for unsaved changes; what was typed stays in the form
        async function stopped(rec) {
            update(rec);
            data.runs = await runsOf(id);
        }
        const pause = () => busy(async () => {
            await stopped((await api("pause", { campaign: id })).campaign);
            app.toasts.success("Paused.");
        });
        const cancel = () => busy(() => confirmCancel(id, async (rec) => changed(rec)));

        const preview = () => busy(async () => {
            if (!locked() && !(await saveCampaign())) return;
            openPreview({
                title: data.live.name,
                to: data.live.test_to || "",
                render: () => api("preview", { campaign: id }),
                send: async (address, typed) => {
                    if (!locked() && typed !== (data.live.test_to || "")) {
                        update(await app.pb.collection(C).update(id, { test_to: typed }, { requestKey: null }));
                    }
                    await api("test", { campaign: id, to: address });
                },
            });
        });
        const count = () => busy(async () => {
            const f = data.form;
            const topic = f.topic === NOTICE || f.topic === NEW_TOPIC ? "" : f.topic;
            data.count = await api("count", { audience: audienceOf(f), transactional: f.topic === NOTICE, topic });
        });
        const setAudience = (patch) => {
            Object.assign(data.form, patch);
            data.count = null;
        };

        // {{placeholders}} to suggest while typing in the subject and the message
        function placeholders(word) {
            const f = data.form;
            const fields = f.useSQL ? [] : app.store.collections.find((c) => c.name === f.collection)?.fields.filter((x) => !x.hidden) || [];
            return [...fields.map((x) => `{{record.${x.name}}}`), "{{email}}", "{{campaign.name}}", "{{topic}}", "{{unsubscribe_url}}", "{{settings_url}}",
                ...f.vars.filter((v) => v.name).map((v) => `{{${v.name}}}`)].filter((p) => p !== word && p.toLowerCase().includes(word.toLowerCase()));
        }

        const stops = [
            subscribe(C, id, (e) => {
                if (e.action !== "update") return;
                const was = data.live.status;
                update(e.record);
                if (data.tab === "send" && was !== e.record.status) check();
            }),
            subscribe(R, "*", (e) => {
                const rest = clone(data.runs).filter((r) => r.id !== e.record.id);
                data.runs = e.action === "delete" ? rest : [e.record, ...rest].sort((a, b) => b.n - a.n);
            }, { filter: app.pb.filter("campaign = {:id}", { id }) }),
        ];

        const messageTab = [
            t.div({ className: "grid" },
                t.div({ className: "col-lg-6" }, field("Name", (fid) => t.input({
                    id: fid, name: "name", type: "text", required: true, maxLength: 200, disabled: locked,
                    value: () => data.form.name, oninput: (e) => (data.form.name = e.target.value),
                }), "Only you see it.")),
                t.div({ className: "col-lg-6" }, topicField(data, locked)),
                t.div({ className: "col-12" }, field("Subject", (fid) => app.components.codeEditor({
                    id: fid, name: "subject", singleLine: true, language: "text", autocomplete: placeholders, disabled: locked,
                    value: () => data.form.subject, oninput: (v) => (data.form.subject = v),
                }))),
                t.div({ className: "col-12" }, field("Message (HTML)", (fid) => app.components.codeEditor({
                    id: fid, name: "html", language: "html", className: "pre-wrap", autocomplete: placeholders, disabled: locked,
                    value: () => data.form.html, oninput: (v) => (data.form.html = v),
                }), "{{record.name}} is a field of each person's record, {{email}} their address, and {{if record.field}}…{{else}}…{{end}} shows a part only to some. An unsubscribe footer is added, except to a notice about their account.")),
                t.div({ className: "col-12" }, varsField(data, locked))),
        ];

        const audienceTab = [
            t.div({ className: "flex gap-5 m-b-sm" }, ...[[false, "A collection or view"], [true, "A SQL query"]].map(([sql, text]) => t.button({
                type: "button", disabled: locked,
                className: () => `btn sm ${data.form.useSQL === sql ? "secondary" : "transparent"}`,
                "html-aria-pressed": () => String(data.form.useSQL === sql),
                onclick: () => setAudience({ useSQL: sql }),
            }, txt(text)))),
            t.div({ hidden: () => !data.form.useSQL }, field("Read-only SELECT", (fid) => app.components.codeEditor({
                id: fid, name: "sql", language: "sql", className: "pre-wrap", disabled: locked, placeholder: "SELECT email, name FROM users WHERE verified = true",
                value: () => data.form.sql, oninput: (v) => setAudience({ sql: v }),
            }), "It returns an email column. The message can use the other columns as {{record.column}}.")),
            t.div({ className: "grid", hidden: () => data.form.useSQL },
                t.div({ className: "col-lg-6" }, field("Collection", (fid) => app.components.select({
                    id: fid, name: "collection", required: true, disabled: locked,
                    options: appCollections().map((c) => ({ value: c.name, label: c.type === "view" ? `${c.name} (view)` : c.name })),
                    value: () => data.form.collection,
                    onchange: (sel) => {
                        const name = sel?.[0]?.value || "";
                        if (name === data.form.collection) return;
                        const fields = emailFields(name); // the filter and the email field are per collection
                        setAudience({ collection: name, filter: "", emailField: (fields.find((f) => f.name === "email") || fields[0])?.name || "" });
                    },
                }), "A view can join and compute what the message needs.")),
                t.div({ className: "col-lg-6" }, () => { // drawn again for another collection, which has other fields
                    const options = emailFields(data.form.collection).map((f) => ({ value: f.name, label: f.name }));
                    return t.div(null, field("Email field", (fid) => app.components.select({
                        id: fid, name: "emailField", required: true, disabled: locked, options, noItemsFoundText: "No email or text fields",
                        value: () => data.form.emailField, onchange: (sel) => setAudience({ emailField: sel?.[0]?.value || "" }),
                    })));
                }),
                t.div({ className: "col-12" }, field("Filter", (fid) => app.components.codeEditor({
                    id: fid, name: "filter", singleLine: true, language: "pbrule", disabled: locked, placeholder: "verified = true",
                    autocomplete: (word) => app.utils.collectionAutocompleteKeys(
                        app.store.collections.find((c) => c.name === data.form.collection), word, { requestKeys: false, collectionJoinKeys: false }),
                    value: () => data.form.filter, oninput: (v) => setAudience({ filter: v }),
                }), "The same syntax as API rules. Empty is everyone in the collection."))),
            t.div({ className: "flex gap-10 m-t-base" },
                t.button({ type: "button", className: () => `btn sm secondary ${data.busy ? "loading" : ""}`, onclick: count }, txt("Count recipients")),
                () => {
                    const r = data.count;
                    if (!r) return null;
                    return t.span({ ariaLive: "polite" }, t.strong(null, people(r.count)),
                        hint(r.suppressed ? `, ${num(r.suppressed)} more suppressed` : "", r.sample?.length ? `: ${r.sample.join(", ")}${r.count > r.sample.length ? "…" : ""}` : ""));
                }),
        ];

        const sendTab = [
            () => {
                if (!["draft", "done", "paused"].includes(data.live.status)) return null;
                if (dirty()) return t.div({ className: "alert info m-b-base" }, "Save your changes to see whether it can be sent.");
                const checks = data.checks;
                if (!checks) return loader();
                if (!checks.items.length) return t.div({ className: "alert success m-b-base" }, checks.ready);
                return t.div({ className: "alert warning m-b-base" },
                    t.p({ className: "txt-bold" }, "Before it can be sent"),
                    t.ul(null, ...checks.items.map((item) => t.li(null,
                        item.href ? t.a({ href: item.href }, item.text)
                            : item.onclick ? t.button({ type: "button", className: "link-primary", onclick: item.onclick }, item.text) : item.text))));
            },
            t.div({ className: "grid" },
                t.div({ className: "col-lg-6" }, field("Send at (UTC)",
                    (fid) => utcInput(fid, "scheduled_at", () => data.form.scheduledAt, (v) => (data.form.scheduledAt = v), { disabled: locked }),
                    "Empty sends it when you press Send.")),
                t.div({ className: "col-lg-6" }, field("Most messages a second", (fid) => t.input({
                    id: fid, name: "rate_per_sec", type: "number", min: 0, step: "any", disabled: locked, placeholder: "The app's limit",
                    value: () => data.form.rate || "", onchange: (e) => (data.form.rate = parseFloat(e.target.value) || 0),
                }), "It can only be lower than the app's limit.")),
                t.div({ className: "col-lg-6" }, field("Repeat", (fid) => app.components.select({
                    id: fid, required: true, disabled: locked, options: repeatOptions(data.form.repeatDays),
                    value: () => String(data.form.repeatDays), onchange: (sel) => (data.form.repeatDays = parseInt(sel?.[0]?.value, 10) || 0),
                }), "Each run looks the audience up again when it starts.")),
                t.div({ className: "col-lg-6", hidden: () => !data.form.repeatDays }, field("Repeat until (UTC)",
                    (fid) => utcInput(fid, "repeat_until", () => data.form.repeatUntil, (v) => (data.form.repeatUntil = v), { disabled: locked }),
                    "Empty repeats until you cancel it."))),
        ];

        // one run of a campaign that doesn't repeat is the campaign's result; more are a list
        const derived = store({
            get only() {
                return data.runs.length === 1 && !data.live.repeat_days ? data.runs[0].id : "";
            },
        });
        const resultsTab = [
            () => derived.only
                ? runDetails(derived.only, () => data.runs[0])
                : table({
                    heads: ["Run", "Status", "Sent", "When", actionHead()], sticky: false,
                    loading: () => false,
                    empty: () => ["Not sent yet."],
                    rows: () => data.runs.map((r) => openRow(() => openRun(data.live.name, r, id),
                        t.td({ className: "txt-bold" }, "#" + r.n),
                        t.td(null, label(STATUSES, r.status), r.status_reason ? t.div({ className: "txt-hint txt-sm" }, r.status_reason) : null),
                        t.td(null, sentCell(r)),
                        t.td(null, whenCell(r)),
                        arrowCell())),
                }),
        ];

        const can = (...statuses) => () => !statuses.includes(data.live.status);
        const action = (text, iconName, className, hidden, onclick) => t.button({
            type: "button", className: `btn ${className}`, hidden, disabled: () => data.busy || data.saving, onclick,
        }, icon(iconName), txt(text));

        setAddress({ campaign: id, tab: tab && data.tab !== "message" ? data.tab : null });
        const modal = openModal({
            pbEvent: "bulkmailCampaign", className: "lg",
            title: ["Campaign ", t.strong({ className: "txt-ellipsis" }, () => data.live.name)],
            badge: () => label(STATUSES, data.live.status || "draft"),
            menu: [
                { icon: "ri-file-copy-line", text: "Duplicate", onclick: () => busy(async () => {
                    const copy = await duplicateCampaign(id);
                    await app.modals.close(modal);
                    openCampaign(copy.id, { tab: "message" });
                }) },
                { icon: "ri-close-circle-line", text: "Cancel campaign", danger: true, hidden: can("scheduled", "sending", "paused"), onclick: cancel },
                { icon: "ri-delete-bin-line", text: "Delete", danger: true, hidden: () => data.live.status === "sending",
                    onclick: () => busy(() => confirmDeleteCampaign(id, () => app.modals.close(modal, true))) },
            ],
            tabs: { get: () => data.tab, set: pickTab, items: TABS },
            dirty: () => !locked() && dirty(),
            locked, submit, saving: () => data.saving,
            onclose: () => clearAddress("campaign", id, "tab", "run"),
            onunmount: () => stops.forEach((stop) => stop()),
            before: [
                () => {
                    const c = data.live;
                    const lines = [c.status_reason, lockedWhy(c)].filter(Boolean);
                    if (!lines.length) return null;
                    return t.div({ className: `alert ${c.status_reason && c.status === "paused" ? "warning" : "info"} m-b-base` }, ...lines.map((line) => t.p(null, line)));
                },
            ],
            footer: [
                t.button({ type: "button", className: "btn transparent", disabled: () => data.busy || data.saving, onclick: preview }, icon("ri-eye-line"), txt("Preview and test")),
                action("Send…", "ri-send-plane-line", "success", can("draft"), act(confirmSend, "results")),
                action("Send to new matches…", "ri-send-plane-line", "success", can("done"), act(confirmSend, "results")),
                action("Resume", "ri-play-line", "success", can("paused"), act(resume, "results")),
                action("Pause", "ri-pause-line", "warning", can("sending", "scheduled"), pause),
            ],
        }, messageTab, audienceTab, sendTab, resultsTab);
        if (data.tab === "send") check();
        if (run && runs.length > 1 && runs.some((r) => r.id === run)) openRun(record.name, runs.find((r) => r.id === run), id);
    }

    // ---------------------------------------------------------------------------------------------------------
    // a run: one send of a campaign, and who it went to

    // getRun gives the run as it is now; it's read only where that's shown, so a live update redraws nothing else
    function runDetails(id, getRun) {
        const search = store({ search: "", status: "" });
        const list = pages({
            col: () => S, per: 100,
            query: () => ({
                sort: "-updated,id",
                filter: app.pb.filter("run = {:run}" + (search.status ? " && status = {:status}" : "") + (search.search.trim() ? " && email ~ {:q}" : ""),
                    { run: id, status: search.status, q: search.search.trim() }),
            }),
        });
        // while it sends, the first page follows along
        let watcher, timer;
        return t.div({
            className: "block",
            onmount: () => {
                list.load();
                watcher = watch(() => getRun()?.updated, (now, before) => {
                    if (!before || now === before) return;
                    clearTimeout(timer);
                    timer = setTimeout(() => list.data.page <= 1 && list.load(), 1000);
                });
            },
            onunmount: () => {
                clearTimeout(timer);
                watcher?.unwatch();
            },
        },
            () => {
                const r = getRun();
                if (!r) return null;
                const cell = (name, ...value) => t.div({ className: "col-sm-6 col-lg-3" }, t.div({ className: "txt-hint txt-sm" }, name), t.div(null, ...value));
                return t.div({ className: "grid sm m-b-base" },
                    cell("Status", label(STATUSES, r.status)),
                    cell("Sent", sentCell(r)),
                    cell(r.started_at ? "Started" : "Planned for", date(r.started_at || r.scheduled_at)),
                    cell("Finished", date(r.finished_at)));
            },
            searchRow(search, "Search by email", Object.fromEntries(["queued", "sent", "skipped", "failed"].map((k) => [k, SEND_STATUSES[k]])), list.load),
            table({
                heads: ["Email", "Status", "Reason", "Sent"], sticky: false,
                loading: () => list.data.loading,
                empty: () => [search.status || search.search ? "Nothing matches."
                    : getRun()?.started_at ? "It reached nobody." : "The audience is looked up when it starts."],
                rows: () => list.data.items.map((s) => t.tr(null,
                    t.td(null, s.email),
                    t.td(null, label(SEND_STATUSES, s.status)),
                    t.td({ className: "txt-hint" }, s.reason || ""),
                    t.td(null, date(s.sent_at)))),
            }),
            t.p({ className: "txt-hint txt-sm m-t-sm" }, () => (list.data.total ? plural(list.data.total, "recipient") : "")),
            list.more());
    }

    function openRun(name, run, campaign) {
        const data = store({ run });
        setAddress({ campaign, tab: "results", run: run.id });
        const stop = subscribe(R, run.id, (e) => e.action === "update" && (data.run = e.record));
        openModal({
            pbEvent: "bulkmailRun", className: "lg",
            title: [t.strong(null, name), ` run #${run.n}`],
            onunmount: stop,
            onclose: () => clearAddress("run", run.id),
            before: [() => (data.run.status_reason ? t.div({ className: "alert info m-b-base" }, data.run.status_reason) : null)],
        }, runDetails(run.id, () => data.run));
    }

    // ---------------------------------------------------------------------------------------------------------
    // mail templates: mail that code sends to whoever it names ($bulkmail.send), with no audience or schedule

    // sends7d counts each template's sends (any status) in the last 7 days
    async function sends7d() {
        const since = new Date(Date.now() - 7 * 864e5).toISOString().replace("T", " ");
        const rows = await all(TS, { fields: "template", filter: app.pb.filter("created >= {:since}", { since }) });
        return rows.reduce((m, r) => ((m[r.template] = (m[r.template] || 0) + 1), m), {});
    }
    const templateName = /^[A-Za-z0-9][A-Za-z0-9_.-]*$/;
    const templateNameHelp = "Name it with letters, digits, - _ and . (code sends it by this name).";

    app.routes.superuserOnly("#/bulkmail/templates", (route) => {
        const data = store({ loading: true, items: [], counts: {}, topics: [] });
        async function load() {
            data.loading = true;
            try {
                const [items, counts, topics] = await Promise.all([all(TP, { sort: "name" }), sends7d(), allTopics()]);
                data.counts = counts;
                data.topics = topics;
                data.items = items;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }
        const open = (id, options) => openTemplate(id, { ...options, onchange: load });
        const create = () => newTemplate((id) => {
            load();
            open(id);
        });
        load();
        const wanted = route.query?.template?.[0];
        if (wanted) open(wanted, { tab: route.query.tab?.[0] });

        return layout({
            title: "Templates",
            secondary: [app.components.refreshButton({ onclick: load })],
            primary: [newButton("New template", create)],
            wide: true,
            total: () => data.items.length,
        },
            t.p({ className: "txt-hint m-b-sm" }, "Mail your code sends to one person when something happens, such as a welcome when they verify their account."),
            table({
                heads: ["Template", "Status", "Sends (7 days)", "Edited", actionHead()],
                loading: () => data.loading,
                empty: () => ["No mail templates yet", newButton("New template", create, true)],
                rows: () => data.items.map((tp) => openRow(() => open(tp.id),
                    t.td(null, t.div({ className: "txt-bold txt-mono" }, tp.name), t.div({ className: "txt-hint txt-sm" }, topicText(tp, data.topics))),
                    t.td(null, t.span({ className: `label ${tp.paused ? "warning" : "success"}` }, tp.paused ? "Paused" : "Active")),
                    t.td(null, num(data.counts[tp.id])),
                    t.td(null, date(tp.updated)),
                    arrowCell())),
            }));
    });

    async function newTemplate(created) {
        let topics;
        try {
            topics = await allTopics();
        } catch (err) {
            return fail(err);
        }
        const data = store({ form: { name: "", topic: "", newTopic: "" }, topics, saving: false });
        const modal = openModal({
            pbEvent: "bulkmailNewTemplate", title: "New mail template", submitText: "Create",
            saving: () => data.saving,
            dirty: () => !!(data.form.name || data.form.topic),
            submit: async () => {
                if (data.saving) return;
                app.store.errors = null;
                const name = data.form.name.trim();
                if (!templateName.test(name)) return setErrors({ name: templateNameHelp });
                data.saving = true;
                try {
                    const topic = await topicValues(data);
                    if (topic) {
                        const tp = await app.pb.collection(TP).create({ name, ...topic, vars: {} }, { requestKey: null });
                        app.modals.close(modal, true);
                        created(tp.id);
                    }
                } catch (err) {
                    fail(err);
                }
                data.saving = false;
            },
        },
            field("Name", (id) => t.input({
                id, name: "name", type: "text", required: true, autofocus: true, className: "txt-mono", placeholder: "welcome",
                value: () => data.form.name, oninput: (e) => (data.form.name = e.target.value),
            }), "What your code sends it by."),
            t.div({ className: "m-t-base" }, topicField(data)));
    }

    const templateForm = (tp) => ({
        name: tp.name || "", subject: tp.subject || "", html: tp.html || "", topic: topicOf(tp), newTopic: "",
        vars: JSON.stringify(tp.vars || {}, null, 2),
    });

    async function openTemplate(id, { tab = "", onchange = () => {} } = {}) {
        let record, topics;
        try {
            [record, topics] = await Promise.all([one(TP, id), allTopics(), ensureCollections()]);
        } catch (err) {
            clearAddress("template", id, "tab");
            return fail(err);
        }
        const TABS = { message: "Message", sends: "Sends" };
        const { data, dirty, reset, update, save, busy } = editor(TP, record, templateForm, { tab: TABS[tab] ? tab : "message", topics });

        const saveTemplate = async () => {
            const was = dirty();
            const ok = await save(async () => {
                const f = data.form;
                const errors = {};
                if (!templateName.test(f.name.trim())) errors.name = templateNameHelp;
                let vars;
                try {
                    vars = JSON.parse(f.vars.trim() || "{}");
                    if (!vars || typeof vars !== "object" || Array.isArray(vars)) errors.vars = 'It has to be an object, such as {"app": "My app"}.';
                } catch (_) {
                    errors.vars = "This isn't valid JSON.";
                }
                const topic = Object.keys(errors).length ? null : await topicValues(data);
                if (Object.keys(errors).length) setErrors(errors);
                return topic && { name: f.name.trim(), subject: f.subject, html: f.html, ...topic, vars };
            });
            if (!ok && was) data.tab = "message";
            if (ok && was) onchange();
            return ok;
        };
        const pickTab = (name) => {
            data.tab = name;
            setAddress({ template: id, tab: name === "message" ? null : name });
        };
        const pause = (paused) => busy(async () => {
            update(await app.pb.collection(TP).update(id, { paused, paused_reason: "" }, { requestKey: null }));
            app.toasts.success(paused ? "Paused. Sends queue and wait." : "Unpaused. Queued sends go out.");
            onchange();
        });
        const remove = () => busy(async () => {
            const filter = app.pb.filter("template = {:id}", { id });
            const [sends, waiting] = await Promise.all([countOf(TS, filter), countOf(TS, `${filter} && (status = 'held' || status = 'queued')`)]);
            ask(`Delete the mail template "${data.live.name}"${sends ? ` and the record of its ${plural(sends, "send")}` : ""}? Code that sends it will fail. This can't be undone.`,
                [waiting && `${plural(waiting, "send")} still waiting won't go out.`],
                async () => {
                    try {
                        await app.pb.collection(TP).delete(id, { requestKey: null });
                        app.toasts.success("Deleted.");
                        app.modals.close(modal, true);
                        onchange();
                    } catch (err) {
                        fail(err);
                    }
                }, { yesButton: "Delete" });
        });

        // who a preview and a test are made for: a record, an address or, with neither, a stand-in
        const preview = () => busy(async () => {
            if (!(await saveTemplate())) return;
            const collections = appCollections().filter((c) => c.type !== "view");
            const who = store({ collection: collections.some((c) => c.name === "users") ? "users" : "", id: "", email: "" });
            const about = () => (who.collection ? (who.id ? { collection: who.collection, id: who.id } : null) : who.email.trim() || null);
            openPreview({
                title: data.live.name,
                render: () => ext("templates/preview", { template: id, about: about() }),
                send: (address) => ext("templates/test", { template: id, about: about(), to: address }),
                controls: (refresh) => {
                    const refreshOnEnter = (e) => {
                        if (e.key === "Enter") {
                            e.preventDefault();
                            refresh();
                        }
                    };
                    return [t.div({ className: "grid sm" },
                        t.div({ className: "col-lg-4" }, field("Show it for", (fid) => app.components.select({
                            id: fid, required: true,
                            options: [...collections.map((c) => ({ value: c.name, label: `A record in ${c.name}` })), { value: "", label: "An email address" }],
                            value: () => who.collection,
                            onchange: (sel) => {
                                who.collection = sel?.[0]?.value || "";
                                who.id = "";
                            },
                        }))),
                        t.div({ className: "col-lg-5", hidden: () => !who.collection }, field("Record ID", (fid) => t.input({
                            id: fid, type: "text", className: "txt-mono", placeholder: "Empty shows a made-up one",
                            value: () => who.id, oninput: (e) => (who.id = e.target.value.trim()), onkeydown: refreshOnEnter,
                        }))),
                        t.div({ className: "col-lg-5", hidden: () => !!who.collection }, field("Email", (fid) => t.input({
                            id: fid, type: "email", placeholder: "someone@example.com",
                            value: () => who.email, oninput: (e) => (who.email = e.target.value), onkeydown: refreshOnEnter,
                        }))),
                        t.div({ className: "col-lg-3 flex gap-5" },
                            t.button({
                                type: "button", className: "btn transparent", hidden: () => !who.collection,
                                onclick: () => app.modals.openRecordsPicker({
                                    collection: who.collection, selectedIds: who.id ? [who.id] : [], maxSelect: 1,
                                    onselect: (records) => {
                                        who.id = records[0]?.id || "";
                                        refresh();
                                    },
                                }),
                            }, txt("Pick")),
                            t.button({ type: "button", className: "btn secondary", onclick: refresh }, txt("Show")))),
                    t.hr()];
                },
            });
        });

        setAddress({ template: id, tab: data.tab === "message" ? null : data.tab });
        const modal = openModal({
            pbEvent: "bulkmailTemplate", className: "lg",
            title: ["Mail template ", t.strong({ className: "txt-ellipsis" }, () => data.live.name)],
            badge: () => t.span({ className: `label ${data.live.paused ? "warning" : "success"}` }, data.live.paused ? "Paused" : "Active"),
            menu: [
                { icon: "ri-pause-line", text: "Pause", hidden: () => data.live.paused, onclick: () => pause(true) },
                { icon: "ri-play-line", text: "Unpause", hidden: () => !data.live.paused, onclick: () => pause(false) },
                { icon: "ri-delete-bin-line", text: "Delete", danger: true, onclick: remove },
            ],
            tabs: { get: () => data.tab, set: pickTab, items: TABS },
            dirty, saving: () => data.saving,
            submit: async () => {
                if (dirty() && await saveTemplate()) app.toasts.success("Saved.");
            },
            onclose: () => clearAddress("template", id, "tab"),
            before: [() => data.live.paused
                ? t.div({ className: "alert warning m-b-base" }, t.p(null, "Sends queue and wait until you unpause it."), data.live.paused_reason ? t.p(null, data.live.paused_reason) : null)
                : null],
            footer: [t.button({ type: "button", className: "btn transparent", disabled: () => data.busy || data.saving, onclick: preview },
                icon("ri-eye-line"), txt("Preview and test"))],
        },
            t.div({ className: "grid" },
                t.div({ className: "col-lg-6" }, field("Name", (fid) => t.input({
                    id: fid, name: "name", type: "text", required: true, className: "txt-mono",
                    value: () => data.form.name, oninput: (e) => (data.form.name = e.target.value),
                }), "What your code sends it by. After a rename, change the code too.")),
                t.div({ className: "col-lg-6" }, topicField(data)),
                t.div({ className: "col-12" }, field("Subject", (fid) => app.components.codeEditor({
                    id: fid, name: "subject", singleLine: true, language: "text",
                    value: () => data.form.subject, oninput: (v) => (data.form.subject = v),
                }))),
                t.div({ className: "col-12" }, field("Message (HTML)", (fid) => app.components.codeEditor({
                    id: fid, name: "html", language: "html", className: "pre-wrap",
                    value: () => data.form.html, oninput: (v) => (data.form.html = v),
                }), "{{record.name}} is a field of the recipient's record, {{email}} their address, and {{name}} a value your code passes. An unsubscribe footer is added, except to a notice about their account.")),
                t.div({ className: "col-12" }, field("Default values (JSON)", (fid) => app.components.codeEditor({
                    id: fid, name: "vars", language: "json", className: "pre-wrap",
                    value: () => data.form.vars, oninput: (v) => (data.form.vars = v),
                }), "Used when the code that sends it doesn't pass them.")),
                t.div({ className: "col-12" },
                    t.p({ className: "txt-bold" }, "Send it from your code"),
                    app.components.codeBlock({
                        language: "js",
                        value: () => `$bulkmail.send(${JSON.stringify(data.live.name)}, {\n  to: e.record,      // or an address, a filter or a list\n  key: e.record.id,  // once for each key and address\n  vars: { app: "My app" },\n  hold: "10m",       // optional: time to cancel a mistake\n})`,
                    }))),
            templateSends(id, () => data.live.name));
    }

    function templateSends(id, getName) {
        const search = store({ search: "", status: "" });
        const list = pages({
            col: () => TS,
            query: () => ({
                sort: "-created",
                filter: app.pb.filter("template = {:id}" + (search.status ? " && status = {:status}" : "") + (search.search.trim() ? " && (email ~ {:q} || key ~ {:q})" : ""),
                    { id, status: search.status, q: search.search.trim() }),
            }),
        });
        const cancel = (s) => ask(`Cancel "${getName()}" to ${s.email}${s.due ? `, due ${utc(s.due)}` : ""}? They won't get it.`, [], async () => {
            try {
                await ext("templates/cancel", { send: s.id });
                app.toasts.success("Canceled.");
            } catch (err) {
                fail(err);
            }
            list.load();
        }, { yesButton: "Cancel the send", noButton: "Keep it" });
        let stop, timer;
        return t.div({
            className: "block",
            onmount: () => {
                list.load();
                stop = subscribe(TS, "*", () => {
                    clearTimeout(timer);
                    timer = setTimeout(() => list.data.page <= 1 && list.load(), 1000);
                }, { filter: app.pb.filter("template = {:id}", { id }) });
            },
            onunmount: () => {
                clearTimeout(timer);
                stop?.();
            },
        },
            searchRow(search, "Search by email or key", SEND_STATUSES, list.load),
            table({
                heads: ["Email", "Key", "Status", "When", actionHead()], sticky: false,
                loading: () => list.data.loading,
                empty: () => [search.status || search.search ? "Nothing matches." : "Nothing sent yet."],
                rows: () => list.data.items.map((s) => {
                    const waiting = s.status === "held" || s.status === "queued";
                    return t.tr(null,
                        t.td(null, s.email),
                        t.td({ className: "txt-mono txt-hint" }, s.key || ""),
                        t.td(null, label(SEND_STATUSES, s.status), s.reason || s.error ? t.div({ className: "txt-hint txt-sm" }, s.reason || s.error) : null),
                        t.td(null, date(s.sent_at || (waiting ? s.due : s.updated))),
                        t.td({ className: "col-type-action min-width" }, waiting
                            ? t.button({ type: "button", className: "btn sm transparent danger", onclick: () => cancel(s) }, txt("Cancel")) : null));
                }),
            }),
            t.p({ className: "txt-hint txt-sm m-t-sm" }, () => (list.data.total ? plural(list.data.total, "send") : "")),
            list.more());
    }

    // ---------------------------------------------------------------------------------------------------------
    // topics: what campaigns are about. Readers unsubscribe per topic; this order is the one their preferences page
    // shows.

    app.routes.superuserOnly("#/bulkmail/topics", () => {
        const data = store({ loading: true, items: [], campaigns: {}, templates: {}, unsubscribed: {}, busy: false });

        async function load() {
            data.loading = true;
            try {
                const [items, campaigns, templates, unsubs] = await Promise.all([
                    allTopics(),
                    all(C, { fields: "topic", filter: "topic != ''" }),
                    all(TP, { fields: "topic", filter: "topic != ''" }),
                    all(U, { fields: "topic" }),
                ]);
                const tally = (rows) => rows.reduce((m, r) => ((m[r.topic] = (m[r.topic] || 0) + 1), m), {});
                data.campaigns = tally(campaigns);
                data.templates = tally(templates);
                data.unsubscribed = tally(unsubs);
                data.items = items;
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }
        // moving a topic renumbers the list, so the order stays exact
        async function move(i, by) {
            if (data.busy) return;
            data.busy = true;
            const items = clone(data.items);
            [items[i], items[i + by]] = [items[i + by], items[i]];
            try {
                for (let k = 0; k < items.length; k++) {
                    if (items[k].sort !== k + 1) await app.pb.collection(T).update(items[k].id, { sort: k + 1 }, { requestKey: null });
                }
            } catch (err) {
                fail(err);
            }
            await load();
            data.busy = false;
        }
        const usedBy = (id) => [
            data.campaigns[id] && plural(data.campaigns[id], "campaign"),
            data.templates[id] && plural(data.templates[id], "mail template"),
        ].filter(Boolean).join(" and ");
        const moveButton = (text, iconName, i, by, end) => t.button({
            type: "button", className: "btn sm circle transparent secondary", ariaLabel: app.attrs.tooltip(text),
            disabled: () => data.busy || end,
            onclick: (e) => {
                e.stopPropagation();
                move(i, by);
            },
        }, icon(iconName));

        const open = (topic) => openTopic(topic, topic ? usedBy(topic.id) : "", load);
        load();

        return layout({
            title: "Topics",
            secondary: [app.components.refreshButton({ onclick: load })],
            primary: [newButton("New topic", () => open())],
            wide: true,
            total: () => data.items.length,
        },
            t.p({ className: "txt-hint m-b-sm" }, "What your mail is about. People can unsubscribe from one topic and keep the others; their preferences page shows them in this order."),
            table({
                heads: ["Topic", "Used by", "Unsubscribed", actionHead()],
                loading: () => data.loading,
                empty: () => ["No topics yet", newButton("New topic", () => open(), true)],
                rows: () => data.items.map((tp, i) => openRow(() => open(clone(tp)),
                    t.td(null, t.div({ className: "txt-bold" }, tp.name), tp.description ? t.div({ className: "txt-hint txt-sm" }, tp.description) : null),
                    t.td(null, usedBy(tp.id) || none()),
                    t.td(null, data.unsubscribed[tp.id]
                        ? t.a({ href: "#/bulkmail/suppressions?tab=topics&topic=" + tp.id, onclick: (e) => e.stopPropagation() }, people(data.unsubscribed[tp.id]))
                        : "0"),
                    t.td({ className: "col-type-action min-width" }, t.div({ className: "flex gap-0 flex-nowrap" },
                        moveButton("Move up", "ri-arrow-up-line", i, -1, i === 0),
                        moveButton("Move down", "ri-arrow-down-line", i, 1, i === data.items.length - 1),
                        icon("ri-arrow-right-line m-l-10"))))),
            }));
    });

    function openTopic(topic, usedBy, changed) {
        const base = { name: topic?.name || "", description: topic?.description || "" };
        const data = store({ form: { ...base }, saving: false });
        async function remove() {
            if (usedBy) return tell(`"${topic.name}" can't be deleted yet`, `It's the topic of ${usedBy}. Give them another one to delete it.`);
            try {
                const n = await countOf(U, app.pb.filter("topic = {:id}", { id: topic.id }));
                ask(`Delete the topic "${topic.name}"${n ? ` and the ${plural(n, "unsubscribe")} from it` : ""}? This can't be undone.`, [], async () => {
                    try {
                        await app.pb.collection(T).delete(topic.id, { requestKey: null });
                        app.toasts.success("Deleted.");
                        app.modals.close(modal, true);
                    } catch (err) {
                        fail(err);
                    }
                    changed();
                }, { yesButton: "Delete" });
            } catch (err) {
                fail(err);
            }
        }
        const modal = openModal({
            pbEvent: "bulkmailTopic",
            title: topic ? ["Topic ", t.strong({ className: "txt-ellipsis" }, topic.name)] : "New topic",
            submitText: topic ? "Save changes" : "Create",
            menu: topic && [{ icon: "ri-delete-bin-line", text: "Delete", danger: true, onclick: remove }],
            saving: () => data.saving,
            dirty: () => JSON.stringify(data.form) !== JSON.stringify(base),
            submit: async () => {
                if (data.saving) return;
                app.store.errors = null;
                const values = { name: data.form.name.trim(), description: data.form.description.trim() };
                if (!values.name) return setErrors({ name: "Name the topic." });
                data.saving = true;
                try {
                    if (topic) await app.pb.collection(T).update(topic.id, values, { requestKey: null });
                    else await app.pb.collection(T).create(values, { requestKey: null });
                    app.modals.close(modal, true);
                    app.toasts.success(topic ? "Saved." : "Created.");
                    changed();
                } catch (err) {
                    fail(err);
                }
                data.saving = false;
            },
        },
            field("Name", (id) => t.input({
                id, name: "name", type: "text", required: true, autofocus: true, placeholder: "Product news",
                value: () => data.form.name, oninput: (e) => (data.form.name = e.target.value),
            }), topic ? "Renaming it keeps its campaigns and unsubscribes." : ""),
            t.div({ className: "m-t-base" }, field("Description", (id) => t.input({
                id, name: "description", type: "text",
                value: () => data.form.description, oninput: (e) => (data.form.description = e.target.value),
            }), "Readers see it where they choose their topics.")));
    }

    // ---------------------------------------------------------------------------------------------------------
    // suppressions: two lists. All campaigns (_bulkmail_suppressions) stops every campaign; One topic
    // (_bulkmail_unsubscribes) stops one topic's mail. The tab, reason, topic and search are in the address, so the
    // Topics page can link here.

    // campaignNames turns the ids in a page of rows into names and links. A row's campaign is a campaign, one of its
    // runs (mail sent since runs), or a mail template.
    async function campaignNames(ids) {
        ids = [...new Set(ids.filter(Boolean))];
        const names = {};
        // in chunks, so a big export doesn't make one huge filter
        for (let i = 0; i < ids.length; i += 40) {
            const chunk = ids.slice(i, i + 40);
            const filter = app.pb.filter(chunk.map((_, k) => `id = {:i${k}}`).join(" || "), Object.fromEntries(chunk.map((id, k) => ["i" + k, id])));
            const [campaigns, runs, templates] = await Promise.all([
                all(C, { fields: "id,name", filter }),
                all(R, { fields: "id,n,campaign,expand.campaign.name", expand: "campaign", filter }),
                all(TP, { fields: "id,name", filter }),
            ]);
            for (const c of campaigns) names[c.id] = { name: c.name, href: "#/bulkmail?campaign=" + c.id };
            for (const r of runs) {
                names[r.id] = { name: `${r.expand?.campaign?.name || "Campaign"}, run #${r.n}`, href: `#/bulkmail?campaign=${r.campaign}&tab=results&run=${r.id}` };
            }
            for (const tp of templates) names[tp.id] = { name: tp.name, href: "#/bulkmail/templates?template=" + tp.id };
        }
        return names;
    }

    app.routes.superuserOnly("#/bulkmail/suppressions", (route) => {
        const q = (k) => route.query?.[k]?.[0] || "";
        const data = store({
            tab: q("tab") === "topics" ? "topics" : "all",
            reason: q("reason"), topic: q("topic"), search: q("q"),
            names: {}, topics: [], totals: { all: 0, topics: 0 }, verdict: "", exporting: false,
        });
        const byTopic = () => data.tab === "topics";
        const col = () => (byTopic() ? U : X);
        const topicName = (id) => data.topics.find((tp) => tp.id === id)?.name || "this topic";

        function filter() {
            const parts = [], params = {};
            const add = (part, name, value) => {
                if (!value) return;
                parts.push(part);
                params[name] = value;
            };
            add("email ~ {:q}", "q", data.search.trim());
            if (byTopic()) add("topic = {:topic}", "topic", data.topic);
            else add("reason = {:reason}", "reason", data.reason);
            return parts.length ? app.pb.filter(parts.join(" && "), params) : "";
        }
        const list = pages({
            col, query: () => ({ filter: filter(), sort: "-created" }),
            onpage: async (items, page) => {
                const names = await campaignNames(items.map((r) => r.campaign));
                data.names = page === 1 ? names : { ...clone(data.names), ...names };
            },
        });

        // a whole address in the search says what that address gets
        let checking = 0;
        async function check() {
            const turn = ++checking;
            const email = data.search.trim();
            data.verdict = "";
            if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) return;
            const r = await app.pb.send("/api/_c/mail.suppression/v1/check", { query: { email }, requestKey: null });
            if (turn !== checking) return;
            const topics = (r.topics || []).map(topicName);
            data.verdict = r.suppressed
                ? `${r.email} gets no campaigns: ${(REASONS[r.reason]?.[0] || r.reason || "suppressed").toLowerCase()}.`
                : topics.length
                    ? `${r.email} gets no mail about ${topics.join(", ")}, and gets the rest.`
                    : `${r.email} isn't suppressed, and gets every topic.`;
        }

        async function load() {
            setAddress({
                tab: byTopic() ? "topics" : null, reason: byTopic() ? null : data.reason || null,
                topic: byTopic() ? data.topic || null : null, q: data.search || null,
            });
            try {
                const [topics, everything, unsubscribes] = await Promise.all([allTopics(), countOf(X), countOf(U)]);
                if (JSON.stringify(topics) !== JSON.stringify(data.topics)) data.topics = topics;
                data.totals = { all: everything, topics: unsubscribes };
                await Promise.all([list.load(), check()]);
            } catch (err) {
                fail(err);
            }
        }

        async function exportCSV() {
            if (data.exporting) return;
            data.exporting = true;
            try {
                const topics = byTopic();
                const items = await all(col(), { sort: "-created", filter: filter() });
                const names = await campaignNames(items.map((r) => r.campaign));
                app.utils.downloadCSV([["email", topics ? "topic" : "reason", "source", "campaign", "campaign_id", "created"], ...items.map((r) => [
                    r.email, topics ? topicName(r.topic) : r.reason, r.source || "", names[r.campaign]?.name || "", r.campaign || "", r.created,
                ])], topics ? "topic-unsubscribes.csv" : "suppressions.csv");
            } catch (err) {
                fail(err);
            }
            data.exporting = false;
        }

        const pickTab = (tab) => {
            if (data.tab === tab) return;
            data.tab = tab;
            list.data.items = [];
            list.data.more = false;
            load();
        };
        const open = (record) => {
            if (byTopic() && !data.topics.length) return tell("There are no topics yet", "Add one under Topics first.");
            openSuppression(col(), record, clone(data.topics), load);
        };
        let timer;
        load();

        return layout({
            title: "Suppressions",
            secondary: [app.components.refreshButton({ onclick: load })],
            primary: [
                t.button({ type: "button", className: () => `btn outline ${data.exporting ? "loading" : ""}`, onclick: exportCSV },
                    icon("ri-download-line"), txt("Export as CSV")),
                newButton("Add address", () => open(null)),
            ],
            wide: true,
            total: () => list.data.total,
            onunmount: () => clearTimeout(timer),
        },
            t.nav({ className: "tabs-header m-b-sm" }, ...[["all", "All campaigns"], ["topics", "One topic"]].map(([key, text]) => t.button({
                type: "button", className: () => `tab-item ${data.tab === key ? "active" : ""}`,
                "html-aria-pressed": () => String(data.tab === key), onclick: () => pickTab(key),
            }, txt(() => `${text} (${num(data.totals[key])})`)))),
            t.p({ className: "txt-hint m-b-sm" }, () => byTopic()
                ? "These people unsubscribed from one topic. They still get the others, and notices about their account."
                : "These addresses get no campaigns, whatever the audience says. Those who unsubscribed still get notices about their account; the others get no bulk mail at all."),
            t.div({ className: "grid sm m-b-sm" },
                t.div({ className: "col-lg-8" }, t.div({ className: "field" }, t.input({
                    type: "search", placeholder: "Search by email", ariaLabel: "Search by email",
                    value: () => data.search,
                    oninput: (e) => {
                        data.search = e.target.value;
                        clearTimeout(timer);
                        timer = setTimeout(load, 300);
                    },
                }))),
                // drawn again when the topics come in, so one from the address shows as picked
                () => t.div({ className: "col-lg-4" }, t.div({ className: "field" }, byTopic()
                    ? app.components.select({
                        required: true, options: [{ value: "", label: "Every topic" }, ...data.topics.map((tp) => ({ value: tp.id, label: tp.name }))],
                        value: () => data.topic,
                        onchange: (sel) => {
                            data.topic = sel?.[0]?.value || "";
                            load();
                        },
                    })
                    : app.components.select({
                        required: true, options: [{ value: "", label: "Every reason" }, ...Object.entries(REASONS).map(([value, [text]]) => ({ value, label: text }))],
                        value: () => data.reason,
                        onchange: (sel) => {
                            data.reason = sel?.[0]?.value || "";
                            load();
                        },
                    })))),
            t.div({ className: "alert info m-b-sm", ariaLive: "polite", hidden: () => !data.verdict }, () => data.verdict),
            table({
                heads: ["Email", t.th(null, () => (byTopic() ? "Topic" : "Reason")), "How", "Campaign", "When", actionHead()],
                loading: () => list.data.loading,
                empty: () => [filter() ? "Nothing matches." : "Nobody here yet."],
                rows: () => list.data.items.map((r) => {
                    const from = data.names[r.campaign];
                    return openRow(() => open(clone(r)),
                        t.td({ className: "txt-bold" }, r.email),
                        // a row is of the list it came from, also while the other one loads
                        t.td(null, r.topic ? topicName(r.topic) : label(REASONS, r.reason)),
                        t.td(null, sourceName(r.source) || none()),
                        t.td(null, from ? t.a({ href: from.href, onclick: (e) => e.stopPropagation() }, from.name) : r.campaign ? hint("Deleted") : none()),
                        t.td(null, date(r.created)),
                        arrowCell());
                }),
            }),
            list.more());
    });

    function openSuppression(col, record, topics, changed) {
        const byTopic = col === U;
        const base = { email: record?.email || "", reason: record?.reason || "manual", topic: record?.topic || "" };
        const data = store({ form: { ...base }, saving: false });
        const topicName = (id) => topics.find((tp) => tp.id === id)?.name || "this topic";
        const why = { unsubscribed: "they unsubscribed", bounced: "mail to it bounced", complained: "they reported mail as spam" }[record?.reason];

        const remove = () => ask(
            byTopic ? `Subscribe ${record.email} to "${topicName(record.topic)}" again?` : `Remove ${record.email} from the list? Campaigns can mail it again.`,
            [why && `It's here because ${why}.`],
            async () => {
                try {
                    await app.pb.collection(col).delete(record.id, { requestKey: null });
                    app.toasts.success(byTopic ? "Subscribed again." : "Removed.");
                    app.modals.close(modal, true);
                } catch (err) {
                    fail(err);
                }
                changed();
            }, { yesButton: byTopic ? "Subscribe again" : "Remove" });

        const modal = openModal({
            pbEvent: "bulkmailSuppression",
            title: record ? ["Suppressed ", t.strong({ className: "txt-ellipsis" }, record.email)] : byTopic ? "Unsubscribe an address from a topic" : "Add an address",
            submitText: record ? "Save changes" : "Add",
            menu: record && [{ icon: byTopic ? "ri-mail-check-line" : "ri-delete-bin-line", text: byTopic ? "Subscribe again" : "Remove", danger: !byTopic, onclick: remove }],
            saving: () => data.saving,
            dirty: () => JSON.stringify(data.form) !== JSON.stringify(base),
            submit: async () => {
                if (data.saving) return;
                app.store.errors = null;
                const email = data.form.email.trim();
                if (!email) return setErrors({ email: "Write an address." });
                if (byTopic && !data.form.topic) return setErrors({ topic: "Choose a topic." });
                const values = { email, ...(byTopic ? { topic: data.form.topic } : { reason: data.form.reason }) };
                data.saving = true;
                try {
                    if (record) await app.pb.collection(col).update(record.id, values, { requestKey: null });
                    else await app.pb.collection(col).create({ ...values, source: "dashboard" }, { requestKey: null });
                    app.modals.close(modal, true);
                    app.toasts.success(record ? "Saved." : "Added.");
                    changed();
                } catch (err) {
                    fail(err);
                }
                data.saving = false;
            },
        },
            field("Email", (id) => t.input({
                id, name: "email", type: "email", required: true, autofocus: !record,
                value: () => data.form.email, oninput: (e) => (data.form.email = e.target.value),
            })),
            t.div({ className: "m-t-base" }, byTopic
                ? field("Topic", (id) => app.components.select({
                    id, name: "topic", required: true, options: topics.map((tp) => ({ value: tp.id, label: tp.name })),
                    value: () => data.form.topic, onchange: (sel) => (data.form.topic = sel?.[0]?.value || ""),
                }), "They get no mail about it, and still get the other topics.")
                : field("Reason", (id) => app.components.select({
                    id, name: "reason", required: true, options: Object.entries(REASONS).map(([value, [text]]) => ({ value, label: text })),
                    value: () => data.form.reason, onchange: (sel) => (data.form.reason = sel?.[0]?.value || ""),
                }), "Someone who unsubscribed still gets notices about their account. With the other reasons they get no bulk mail at all.")));
    }

    // ---------------------------------------------------------------------------------------------------------
    // settings: Bulk mail's own page in its sidebar (the sender and SMTP stay the app's, on Settings → Mail settings)

    // Settings → Extensions links to these settings
    ((window.pocketone ||= {}).settingsPages ||= {}).bulkmail = { title: "Mail", href: "#/bulkmail/settings" };

    // reportingLine says whether bounces and complaints reach the app, from mail.feedback/v1's sources
    function reportingLine(r, override) {
        const [kind, lead] = r.ok
            ? ["success", "Bounce reporting works."]
            : r.exempt
                ? ["info", "Bounce reporting isn't set up. In dev mode with SMTP off, mail goes to the mail trap, so campaigns don't wait for it."]
                : ["warning", override ? "Bounce reporting isn't verified. Campaigns send anyway." : "Bounce reporting isn't verified, so campaigns wait."];
        return t.div({ className: "alert " + kind },
            t.p({ className: "txt-bold" }, lead),
            t.p(null, r.summary || "", r.summary && r.setupUrl ? ". " : "", r.setupUrl ? t.a({ href: r.setupUrl }, r.ok ? "See its setup" : "Set it up") : null));
    }

    app.routes.superuserOnly("#/bulkmail/settings", () => {
        const data = store({ loading: true, saving: false, info: null, reporting: null, form: null, base: "" });
        // the footer preview lives apart from the form's data, so a new preview doesn't redraw the form
        const pv = store({ html: "", text: "", error: "" });
        const isDefault = () => data.form.footer.trim() === (data.info.defaultFooter || "").trim();
        const dirty = () => JSON.stringify(data.form) !== data.base;

        // the Footer box always holds a footer: the saved one, else the default, which is edited like any other
        function loaded(s) {
            data.info = s;
            data.form = {
                postalAddress: s.postalAddress || "", footer: s.footer || s.defaultFooter || "",
                sendWithoutReporting: !!s.sendWithoutReporting, unverifyOnBounce: !!s.unverifyOnBounce, complaintUnsubscribesAll: !!s.complaintUnsubscribesAll,
            };
            data.base = JSON.stringify(data.form);
        }
        let timer, turn = 0;
        function preview(delay = 250) {
            clearTimeout(timer);
            timer = setTimeout(async () => {
                const mine = ++turn;
                try {
                    const r = await ext("preview-footer", { footer: data.form.footer, postalAddress: data.form.postalAddress });
                    if (mine === turn) Object.assign(pv, { html: r.html, text: r.text, error: r.error || "" });
                } catch (err) {
                    fail(err);
                }
            }, delay);
        }
        async function load() {
            try {
                const [settings, reporting] = await Promise.all([getSettings(), getReporting()]);
                data.reporting = reporting;
                loaded(settings);
                preview(0);
            } catch (err) {
                fail(err);
            }
            data.loading = false;
        }
        async function save(e) {
            e.preventDefault();
            if (data.saving || !dirty()) return;
            data.saving = true;
            app.store.errors = null;
            try {
                // the default is saved as none, so it follows pocketone.yaml
                loaded(await saveSettings({ ...clone(data.form), footer: isDefault() ? "" : data.form.footer }));
                data.reporting = await getReporting();
                preview(0);
                app.toasts.success("Saved bulk mail settings.");
            } catch (err) {
                fail(err);
            }
            data.saving = false;
        }
        const checkbox = (text, key, help) => t.div({ className: "col-12" },
            toggle(text, { checked: () => data.form[key], onchange: (e) => (data.form[key] = e.target.checked) }, help));
        load();

        return layout({ title: "Settings", onunmount: () => clearTimeout(timer) },
            () => {
                if (!data.info) return data.loading ? loader() : null;
                const s = data.info;
                return t.form({ className: "grid", noValidate: true, inert: () => data.saving, onsubmit: save },
                    t.div({ className: "col-12" }, s.allowed
                        ? t.p({ className: "txt-hint" }, "Campaigns send through the app's mail server and sender, on ", t.a({ href: "#/settings/mail" }, "Mail settings"),
                            `. This app may send ${num(s.rate)} messages a second${s.daily ? ` and ${num(s.daily)} a day (UTC)` : ", with no daily limit"}. Sent today: ${num(s.sentToday)}.`)
                        : t.div({ className: "alert danger" }, "Bulk mail isn't available for this app.")),
                    t.div({ className: "col-12" }, () => (data.reporting ? reportingLine(data.reporting, data.form.sendWithoutReporting) : null)),
                    t.div({ className: "col-12" }, field("Postal address", (id) => t.textarea({
                        id, name: "postalAddress", rows: 3, value: () => data.form.postalAddress,
                        oninput: (e) => {
                            data.form.postalAddress = e.target.value;
                            preview();
                        },
                    }), "Shown in the footer. Anti-spam laws require one, and campaigns wait for it.")),
                    t.div({ className: "col-12" },
                        field("Footer", (id) => app.components.codeEditor({
                            id, name: "footer", language: "html", className: "pre-wrap", value: () => data.form.footer,
                            oninput: (v) => {
                                data.form.footer = v;
                                preview();
                            },
                        }), "It ends every campaign except notices about someone's account. {{unsubscribe_url}} and {{postal_address}} are required; {{settings_url}}, {{topic}} and {{app_name}} work too."),
                        t.button({
                            type: "button", className: "btn sm secondary m-t-sm", hidden: isDefault,
                            onclick: () => {
                                data.form.footer = data.info.defaultFooter || "";
                                preview(0);
                            },
                        }, icon("ri-arrow-go-back-line"), txt("Reset to default"))),
                    t.div({ className: "col-12" },
                        t.p({ className: "txt-bold" }, "Preview"),
                        t.iframe({
                            sandbox: "", title: "Footer preview", style: frameStyle + ";height:110px",
                            srcdoc: () => `<body style="margin:12px;font-family:-apple-system,Segoe UI,Helvetica,Arial,sans-serif">${pv.html}</body>`,
                        }),
                        t.div({ className: "field-help error", hidden: () => !pv.error }, () => pv.error),
                        t.details({ className: "m-t-5" },
                            t.summary({ className: "txt-hint" }, "Text version"),
                            t.pre({ className: "txt-mono txt-sm", style: "white-space:pre-wrap" }, () => pv.text.trim()))),
                    checkbox("Send without bounce reporting", "sendWithoutReporting",
                        "For a mail server that doesn't report bounces and spam complaints. Addresses that bounce or complain keep getting mail, which can get your mail blocked."),
                    checkbox("Unverify accounts on a bounce", "unverifyOnBounce",
                        "The address no longer works, so its accounts are marked unverified until their owner confirms an address again."),
                    checkbox("Unsubscribe from everything on a spam complaint", "complaintUnsubscribesAll",
                        "Off, a complaint unsubscribes the address only from the topic of the mail they complained about, or from everything when that isn't known."),
                    t.div({ className: "col-12 flex" },
                        t.div({ className: "flex-fill" }),
                        t.button({ type: "submit", className: () => `btn expanded-lg ${data.saving ? "loading" : ""}`, disabled: () => data.saving || !dirty() },
                            txt("Save changes"))));
            },
            // the same notices this extension has on Settings → Extensions
            window.pocketone?.settings?.notices("extensions/bulkmail"));
    });
})();
