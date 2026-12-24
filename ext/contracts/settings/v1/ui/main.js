// Settings forms for the settings/v1 contract (PocketOne ext/contracts/settings/v1), served at
// /_/extensions/settings/main.js. A section whose Info has Fields needs no JS of its own: this renders it, with Save
// and Test, on the page of its Group (another extension's page calls window.pocketone.settings.mount(group)) or,
// with no group, on its own page in the sidebar's Extensions group (#/settings/extensions/<extension>). An extension that wants more on its section than fields listens
// for "mount:settingsSection:<extension>" and appends to the element (e.detail), which fires "saved" after each save.
// An extension whose page isn't a form draws it itself, from its own script (in any load order):
//   ((window.pocketone ||= {}).settingsPages ||= {})["my-extension"] = { title: "My extension", draw: () => t.div(...) };
// This lists it under Extensions and puts the sidebar, breadcrumbs and footer around what draw returns.
// A feature with screens of its own keeps its settings there, and has { title, href } here: the list links to them.
// A section's notices show as lines under the form of the page they name, PocketBase's or another extension's.
// Plain dashboard components (t, store, app.pb).
(() => {
    const API = "/api/_c/settings/v1";
    const send = (path, body) =>
        app.pb.send(API + path, body ? { method: "POST", body, requestKey: null } : { requestKey: null });

    // the values a form saves: what Get returned, with the fields' edits, minus readonly fields and "<key>Set" flags
    function payload(info, values, edits) {
        const out = { ...values };
        for (const f of info.fields || []) {
            delete out[f.key + "Set"];
            if (f.type === "readonly") {
                delete out[f.key];
                continue;
            }
            if (f.key in edits) out[f.key] = edits[f.key];
            if (f.type === "secret" && !(f.key in edits)) out[f.key] = ""; // empty keeps the saved one, null removes it
        }
        return out;
    }

    // whether the switch a showIf or testIf names is on
    const isOn = (key, data) => !key || !!(key in data.edits ? data.edits[key] : data.values?.[key]);

    // a saved secret has Remove under it, which waits for Save like any other change
    const saved = (f, data) => f.type === "secret" && !!data.values?.[f.key + "Set"];
    const removing = (f, data) => saved(f, data) && data.edits[f.key] === null;
    function remover(f, data) {
        const undo = () => {
            const { [f.key]: _, ...edits } = data.edits;
            data.edits = edits;
        };
        return t.div({ className: "field-help", hidden: () => !saved(f, data) || !!data.edits[f.key] },
            () => (removing(f, data) && f.onRemove ? t.span({ className: "txt-danger" }, f.onRemove, " ") : null),
            t.button({ type: "button", className: "link-hint", style: "text-decoration: underline", ariaLabel: () => `${removing(f, data) ? "Keep" : "Remove"} ${f.label}`,
                onclick: () => (removing(f, data) ? undo() : (data.edits = { ...data.edits, [f.key]: null })) },
                () => (removing(f, data) ? "Undo" : "Remove")));
    }

    function input(f, data) {
        const required = () => !!f.required && isOn(f.showIf, data); // a hidden field can't hold up Save
        const v = () => (f.key in data.edits ? data.edits[f.key] : data.values?.[f.key]);
        const set = (x) => (data.edits = { ...data.edits, [f.key]: x });
        switch (f.type) {
            case "bool": {
                const id = `pocketone-setting-${data.uid}-${f.key}`;
                return t.div({ className: "field" },
                    t.input({ id, type: "checkbox", className: "switch", checked: () => !!v(), onchange: (e) => set(e.target.checked) }),
                    t.label({ htmlFor: id }, t.span({ className: "txt" }, f.label)));
            }
            case "textarea":
                return t.textarea({ rows: 8, required, placeholder: f.placeholder || "",
                    value: () => v() ?? "", oninput: (e) => set(e.target.value) });
            case "select": {
                // a value set outside the form (pocketone.yaml, the API) stays selectable, so saving keeps it
                const cur = data.values?.[f.key];
                const options = f.options || [];
                const all = cur && !options.some((o) => o.value === cur) ? [...options, { value: cur }] : options;
                return t.select({ required, onchange: (e) => set(e.target.value) },
                    ...all.map((o) => t.option({ value: o.value, selected: () => (v() ?? "") === o.value }, o.label || o.value)));
            }
            case "number":
                return t.input({ type: "number", required, placeholder: f.placeholder || "",
                    value: () => v() ?? "", oninput: (e) => set(e.target.value === "" ? 0 : Number(e.target.value)) });
            case "secret":
                return t.input({ type: "password", autocomplete: "new-password",
                    placeholder: () => (removing(f, data) ? "Will be removed when you save" : data.values?.[f.key + "Set"] ? "•••••• (set; type to replace)" : f.placeholder || "Not set"),
                    value: () => data.edits[f.key] ?? "", oninput: (e) => set(e.target.value) });
            case "readonly":
                return t.div({ className: "flex gap-5" },
                    t.input({ type: "text", readOnly: true, value: () => v() ?? "" }),
                    t.button({ type: "button", className: "btn sm secondary", title: "Copy",
                        onclick: () => { navigator.clipboard?.writeText(v() ?? ""); app.toasts.success("Copied."); } },
                        t.i({ className: "ri-file-copy-line", ariaHidden: true })));
            default:
                return t.input({ type: f.type === "url" ? "url" : "text", required, placeholder: f.placeholder || "",
                    value: () => v() ?? "", oninput: (e) => set(e.target.value) });
        }
    }

    let uid = 0;

    // form renders one section (its Info, from settings/v1's list) as a form
    function form(info) {
        const data = store({ uid: ++uid, loading: true, saving: false, testing: false, values: null, edits: {}, result: null });

        async function load() {
            try {
                data.values = (await send("/get?extension=" + encodeURIComponent(info.extension))).values || {};
                data.edits = {};
            } catch (err) {
                app.checkApiError(err);
            }
            data.loading = false;
        }
        async function save(e) {
            e.preventDefault();
            data.saving = true;
            try {
                data.values = (await send("/save", { extension: info.extension, values: payload(info, data.values, data.edits) })).values || {};
                data.edits = {};
                data.result = null;
                app.toasts.success(`Saved ${info.title} settings.`);
                root.dispatchEvent(new CustomEvent("saved"));
            } catch (err) {
                app.checkApiError(err);
            }
            data.saving = false;
        }
        async function test() {
            data.testing = true;
            try {
                data.result = await send("/test", { extension: info.extension, values: payload(info, data.values, data.edits) });
            } catch (err) {
                data.result = { ok: false, message: err?.message || String(err) };
            }
            data.testing = false;
        }
        load();

        // hidden in place: a field rebuilt when edits change would lose focus while you type
        const field = (f) => t.div({ className: f.type === "bool" ? "col-lg-12" : "col-lg-6", hidden: () => !isOn(f.showIf, data) && (info.readOnly || !saved(f, data)) },
            f.type === "bool" ? input(f, data) : t.div({ className: "field" }, t.label({}, f.label), input(f, data)),
            f.type === "secret" && !info.readOnly ? remover(f, data) : null,
            f.help ? t.div({ className: "field-help" }, f.help) : null);
        const changed = () => Object.keys(data.edits).length > 0;
        const root = t.div({ pbEvent: `settingsSection:${info.extension}`, className: "pocketone-settings-section m-b-base" }, () => {
            if (data.loading) return t.div({ className: "block txt-center" }, t.span({ className: "loader" }));
            return t.form({ className: "grid", inert: () => data.saving || info.readOnly, onsubmit: save },
                t.div({ className: "col-lg-12" },
                    t.h6({ className: "m-b-xs" }, info.title),
                    info.description ? t.p({ className: "txt-hint" }, info.description) : null,
                    info.readOnly ? t.p({ className: "txt-hint" }, "Only the host can change these.") : null),
                ...(info.fields || []).map(field),
                () => data.result && isOn(info.testIf, data) ? t.div({ className: "col-lg-12" },
                    t.div({ className: `alert ${data.result.ok ? "success" : "danger"}` }, data.result.message || (data.result.ok ? "It works." : "It doesn't work."))) : null,
                info.readOnly ? null : t.div({ className: "col-lg-12 flex" },
                    t.div({ className: "m-r-auto" }),
                    () => info.testable && isOn(info.testIf, data) ? t.button({ type: "button", className: "btn secondary", disabled: () => data.testing, onclick: test },
                        t.span({ className: "txt" }, () => (data.testing ? "Testing…" : "Test"))) : null,
                    t.button({ type: "submit", className: "btn expanded", disabled: () => !changed() },
                        t.span({ className: "txt" }, "Save"))),
            );
        }, notices("extensions/" + info.extension));
        return root;
    }

    // inGroup are a group's sections with a form, in list order. "mail" used to mean under the form on Settings → Mail
    // settings; those sections get a page of their own.
    const groupOf = (s) => (s.group === "mail" ? "" : s.group || "");
    const inGroup = (sections, group) => sections.filter((s) => groupOf(s) === (group || "") && s.fields?.length);

    // mount renders every section of a group (in list order) into an element the caller places on its page
    function mount(group) {
        const data = store({ loading: true, sections: [] });
        send("")
            .then((l) => (data.sections = inGroup(l.sections, group)))
            .catch((err) => app.checkApiError(err))
            .finally(() => (data.loading = false));
        return t.div({ className: "pocketone-settings-group" }, () => {
            if (data.loading) return t.div({ className: "block txt-center" }, t.span({ className: "loader" }));
            if (!data.sections.length) return null;
            return data.sections.flatMap((s, i) => (i ? [t.hr(), form(s)] : [form(s)]));
        });
    }

    window.pocketone = window.pocketone || {};
    window.pocketone.settings = { mount, form, notices };

    // Settings → Extensions: a sidebar group with a page for each section that has fields and no group, and for each
    // page an extension draws itself or keeps with its feature (href). Read when used: the scripts that add pages may load after this one.
    const EXTENSIONS = "Extensions";
    const drawnPages = () => window.pocketone.settingsPages || {};
    const hrefOf = (s) => drawnPages()[s.extension]?.href || "#/settings/extensions/" + s.extension;
    const hasPage = (s) => s.extension in drawnPages() || inGroup([s], "").length > 0;

    // pagesOf are the group's pages, { extension, title }, by title
    const pagesOf = (sections) => [
        ...inGroup(sections, "").filter((s) => !(s.extension in drawnPages())),
        ...Object.entries(drawnPages()).map(([extension, p]) => ({ extension, title: p.title })),
    ].sort((a, b) => a.title.localeCompare(b.title));

    // notices are the lines extensions show on a settings page, read again when the app's settings are saved. page is
    // PocketBase's (application, mail) or extensions/<name>: a page an extension draws itself places its own.
    function notices(page) {
        const data = store({ lines: [] });
        const load = () =>
            send("")
                .then((l) => (data.lines = l.sections.flatMap((s) =>
                    (s.notices || []).filter((n) => n.page === page).map((n) => ({ title: s.title, href: hasPage(s) ? hrefOf(s) : "", text: n.text })))))
                .catch((err) => app.checkApiError(err));
        let watcher;
        return t.div({
            className: "pocketone-notices",
            onmount: () => (watcher = watch(() => app.store.settings, load)),
            onunmount: () => watcher?.unwatch(),
        }, () => data.lines.map((n) =>
            t.p({ className: "txt-hint m-t-base m-b-0" },
                t.i({ className: "ri-puzzle-line", ariaHidden: true }), " ",
                t.strong({}, n.title), " · ", n.text,
                ...(n.href ? [" ", t.a({ href: n.href }, `${n.title} settings`)] : []))));
    }

    // the PocketBase pages with notices, by their form: Settings → Application and Settings → Mail settings
    for (const [form, page] of [["applicationSettingsForm", "application"], ["mailSettingsForm", "mail"]]) {
        document.addEventListener("mount:" + form, (e) => {
            e.detail.parentElement?.querySelector(":scope > .pocketone-notices")?.remove();
            e.detail.after(notices(page));
        });
    }

    // extensionLinks puts the group after System. The list is for superusers, so it waits for the sign-in.
    async function extensionLinks() {
        const { sections } = await send("");
        const links = pagesOf(sections).map((s) => ({ href: hrefOf(s), icon: "ri-puzzle-line", label: s.title }));
        const { System, [EXTENSIONS]: _, ...rest } = app.store.settingsNavGroups;
        app.store.settingsNavGroups = { System, ...(links.length ? { [EXTENSIONS]: links } : {}), ...rest };
    }
    if (app.pb.authStore.isValid) extensionLinks().catch((err) => app.checkApiError(err));
    app.pb.authStore.onChange((_, record) => {
        if (record?.id) extensionLinks().catch((err) => app.checkApiError(err));
    });

    // extensionPage shows the page of the extension in the address: the one it draws, or its section's form. Without an
    // extension (or with one that has no page), it goes to the first page.
    function extensionPage(route) {
        const extension = route.params?.extension;
        const drawn = drawnPages()[extension];
        if (drawn?.href) {
            window.location.replace(drawn.href);
            return;
        }
        if (drawn) {
            app.store.title = drawn.title;
            return frame(() => drawn.title, drawn.draw());
        }
        const data = store({ loading: true, section: null });
        app.store.title = EXTENSIONS;
        send("")
            .then((l) => {
                const section = inGroup(l.sections, "").find((s) => s.extension === extension);
                const [first] = pagesOf(l.sections);
                if (!section && first) {
                    window.location.replace(hrefOf(first));
                    return;
                }
                data.section = section;
                if (section) app.store.title = section.title;
            })
            .catch((err) => app.checkApiError(err))
            .finally(() => (data.loading = false));
        return frame(() => data.section?.title, () => {
            if (data.loading) return t.div({ className: "block txt-center" }, t.span({ className: "loader" }));
            return data.section ? form(data.section) : null;
        });
    }

    // frame is a page under Extensions: the Settings sidebar, breadcrumbs ending in title(), content and footer
    function frame(title, content) {
        return t.div({ className: "page page-extensions-settings" },
            app.components.pageSidebar({ className: "settings-sidebar" },
                t.nav({ className: "sidebar-content scrollable" }, () => {
                    const out = [];
                    for (const group in app.store.settingsNavGroups) {
                        out.push(t.details({ className: "nav-group", open: true },
                            t.summary({ tabIndex: -1, onfocusout: () => false, onclick: () => false, onkeyup: () => false }, group),
                            ...app.store.settingsNavGroups[group].map((link) => t.a(
                                { href: link.href, className: () => `nav-item ${app.utils.isActivePath(link.href, false) ? "active" : ""}` },
                                link.icon ? t.i({ className: link.icon, ariaHidden: true }) : null,
                                t.span({ className: "txt" }, link.label)))));
                    }
                    return out;
                })),
            t.div({ className: "page-content full-height" },
                t.header({ className: "page-header" },
                    t.nav({ className: "breadcrumbs" },
                        t.div({ className: "breadcrumb-item" }, "Settings"),
                        t.div({ className: "breadcrumb-item" }, EXTENSIONS),
                        () => (title() ? t.div({ className: "breadcrumb-item" }, title()) : null))),
                t.div({ className: "wrapper m-b-base" }, content),
                t.footer({ className: "page-footer" }, app.components.credits())));
    }
    app.routes.superuserOnly("#/settings/extensions", extensionPage);
    app.routes.superuserOnly("#/settings/extensions/{extension}", extensionPage);
})();
