// API tokens screen for the PocketBase dashboard (Settings → Extensions → API tokens). Loaded as a UI
// extension (/_/extensions/api-tokens/main.js); settings/v1's script puts the page around it. A thin view over the
// extension's token API (/api/_c/api-tokens/v1).
(() => {
    function api(path, method = "GET", body) {
        return app.pb.send("/api/_c/api-tokens/v1" + path, { method, body });
    }

    function date(v) {
        return v ? v.slice(0, 16) : "";
    }

    // covers: whether full reaches every request read does. An app can register "notes" for POST only beside a
    // "notes:read". Scopes matched by a function carry no paths, so they never count as covered.
    const covers = (full, read) => !!read.paths?.length
        && read.paths.every((p) => full.paths?.some((q) => p.startsWith(q)))
        && (!full.methods?.length || (!!read.methods?.length && read.methods.every((m) => full.methods.includes(m))));

    // reads: whether a scope only reads, by its name or its methods
    const reads = (s) => s.name.endsWith(":read") || (!!s.methods?.length && s.methods.every((m) => m === "GET" || m === "HEAD"));

    // rowsOf groups the scopes into one row per thing they reach, each with the scopes its R and W buttons give: "notes"
    // and "notes:read" are one row with both, when the first covers the second. Otherwise, or when
    // either takes values ("notes:read" for all beside "notes=abc"), each has its own row and both can be chosen. A
    // pair that reaches the same with the same explanation only reads. Only scopes the owner's collection may hold.
    // Sorted by title.
    function rowsOf(scopes, collection) {
        const held = scopes.filter((s) => !s.collections?.length || s.collections.includes(collection));
        const byName = Object.fromEntries(held.map((s) => [s.name, s]));
        const paired = (full, read) => full && read && !full.values && !read.values && covers(full, read);
        const same = (full, read) => read.description === full.description && covers(read, full);
        const rows = [];
        for (const s of held) {
            if (s.name.endsWith(":read") && paired(byName[s.name.slice(0, -5)], s)) continue; // listed with its partner
            const read = byName[s.name + ":read"];
            const row = { name: s.name, title: s.title || s.name };
            if (!paired(s, read)) row[reads(s) ? "R" : "W"] = s;
            else if (same(s, read)) row.R = read;
            else Object.assign(row, { R: read, W: s });
            rows.push(row);
        }
        return rows.sort((a, b) => a.title.localeCompare(b.title) || a.name.localeCompare(b.name));
    }

    function draw() {
        const data = store({
            loading: true,
            items: [],
            scopes: [],
            collections: [],
            created: null, // { token, record } right after create
            creating: false, // the form is open
            saving: false,
            form: emptyForm(),
        });

        function emptyForm() {
            return {
                name: "", ttlDays: "", ownerCollection: "_superusers", owner: "",
                full: false, // everything the owner can do, instead of the levels chosen
                levels: {}, // row name → "R" or "W" (missing or "": no access)
                values: {}, // scope that takes values → the "only these" text (empty: every value)
            };
        }

        // chosen: the scopes chosen, of those the owner's collection may hold
        const chosen = () => rowsOf(data.scopes, data.form.ownerCollection)
            .flatMap((r) => r[data.form.levels[r.name]] || []);

        // tokenScopes: the chosen scopes, each either bare (every value) or one "name=value" per value typed
        function tokenScopes() {
            return chosen().flatMap((s) => {
                const vals = s.values ? (data.form.values[s.name] || "").split(/[\s,]+/).filter(Boolean) : [];
                return vals.length ? vals.map((v) => s.name + "=" + v) : [s.name];
            });
        }

        async function load() {
            try {
                const [list, sc] = await Promise.all([api(""), api("/scopes")]);
                data.items = list.items;
                data.scopes = sc.scopes;
                data.collections = sc.collections;
            } catch (err) {
                app.checkApiError(err);
            }
            data.loading = false;
        }

        async function create(e) {
            e.preventDefault();
            const f = data.form;
            const owner = f.owner.trim();
            if (!owner && f.ownerCollection !== "_superusers") {
                app.toasts.error("Enter the owner's email or id.");
                return;
            }
            const scopes = f.full ? [] : tokenScopes();
            if (!f.full && !scopes.length) {
                app.toasts.error("Choose what the token can do, or give it full rights.");
                return;
            }
            data.saving = true;
            try {
                data.created = await api("", "POST", {
                    name: f.name,
                    scopes,
                    ttl: f.ttlDays ? Math.round(Number(f.ttlDays) * 86400) : 0,
                    ownerCollection: owner ? f.ownerCollection : "",
                    owner,
                });
                data.form = emptyForm();
                data.creating = false;
                load();
            } catch (err) {
                app.checkApiError(err);
            }
            data.saving = false;
        }

        // named: a token's scope by its title, with the letter its button has: "settings:read" is "Extension settings · R"
        function named(held) {
            const [name, value] = held.split(/=(.*)/);
            const s = data.scopes.find((x) => x.name === name);
            return s?.title ? `${s.title} · ${reads(s) ? "R" : "W"}${value ? ` (only ${value})` : ""}` : held;
        }

        function revoke(tok) {
            app.modals.confirm(`Revoke "${tok.name || tok.prefix}"? Anything using it stops working.`, async () => {
                try {
                    await api("/" + tok.id, "DELETE");
                    app.toasts.success("Token revoked.");
                    load();
                } catch (err) {
                    app.checkApiError(err);
                }
            });
        }

        function open() {
            data.created = null;
            data.form = emptyForm();
            if (!data.collections.includes("_superusers")) data.form.ownerCollection = data.collections[0];
            data.creating = true;
        }

        const field = (label, input, help) => t.div({},
            t.div({ className: "field" }, t.label({}, label), input),
            help ? t.div({ className: "field-help" }, help) : null);

        const pick = (options, value, onpick) => app.components.select({
            required: true, options: () => options, value, onchange: (sel) => sel?.[0] && sel[0].value !== value() && onpick(sel[0].value),
        });

        const LEVELS = [
            { key: "", text: "–", label: "No access" },
            { key: "R", text: "R", label: "Read", none: "Can't be limited to reading" },
            { key: "W", text: "W", label: "Read and change", none: "There's nothing to change, only to read" },
        ];

        function scopeRow(row) {
            const level = () => data.form.levels[row.name] || "";
            const scope = () => row[level()];
            const label = (l) => l.key && !row[l.key] ? l.none : l.key === "W" && !row.R ? "Change" : l.label;
            const button = (l) => t.button({
                type: "button",
                className: () => `btn sm ${l.key && level() === l.key ? "" : "secondary"}`,
                // no access is the resting state: marked in gray, so the rows with access stand out
                style: () => `min-width:44px;padding:0 12px;${!l.key && !level() ? "background:var(--surfaceAlt5Color)" : ""}`,
                disabled: !!l.key && !row[l.key],
                ariaLabel: `${label(l)}: ${row.title}`,
                ariaPressed: () => String(level() === l.key),
                title: label(l),
                onclick: () => (data.form.levels = { ...data.form.levels, [row.name]: l.key }),
            }, t.span({ className: "txt" }, l.text));
            return t.div({ className: () => `list-item ${level() ? "active" : ""}` },
                t.div({ style: "flex:1;min-width:0" },
                    t.strong({}, row.title),
                    row.title === row.name ? null : t.span({ className: "txt-hint txt-mono txt-sm m-l-5" }, row.name),
                    t.div({ className: "txt-hint" }, () => (scope() || row.W || row.R).description),
                    // a scope that takes values: optionally limit it to some
                    () => scope()?.values ? t.div({ className: "field m-t-10" },
                        t.label({}, `Only these (${scope().values.description || "values"})`),
                        t.input({ type: "text", placeholder: "Every one. Or list some, separated by commas",
                            value: () => data.form.values[scope()?.name] || "",
                            oninput: (e) => (data.form.values = { ...data.form.values, [scope().name]: e.target.value }) })) : null),
                t.div({ className: "btns", style: "flex-shrink:0", role: "group", ariaLabel: `Access to ${row.title}` }, ...LEVELS.map(button)));
        }

        function form() {
            return t.form({ className: "grid", inert: () => data.saving, onsubmit: create },
                t.div({ className: "col-lg-12" }, t.h6({ className: "m-0" }, "New token")),
                t.div({ className: "col-lg-6" }, field("Name",
                    t.input({ type: "text", required: true, placeholder: "ci", value: () => data.form.name, oninput: (e) => (data.form.name = e.target.value) }))),
                t.div({ className: "col-lg-6" }, field("Expires in days",
                    t.input({ type: "number", min: 0, placeholder: "Never", value: () => data.form.ttlDays, oninput: (e) => (data.form.ttlDays = e.target.value) }))),
                t.div({ className: "col-lg-6" }, field("Owner's collection",
                    pick(data.collections.map((c) => ({ value: c, label: c })), () => data.form.ownerCollection, (v) => (data.form.ownerCollection = v)))),
                t.div({ className: "col-lg-6" }, field("Owner",
                    t.input({ type: "text", required: () => data.form.ownerCollection !== "_superusers",
                        placeholder: () => (data.form.ownerCollection === "_superusers" ? "You" : "Email or id"),
                        value: () => data.form.owner, oninput: (e) => (data.form.owner = e.target.value) }),
                    "The account the token acts as: its email or id.")),
                t.div({ className: "col-lg-12" },
                    t.div({ className: "field" },
                        t.input({ id: "pocketone-token-full", type: "checkbox", className: "switch", checked: () => data.form.full, onchange: (e) => (data.form.full = e.target.checked) }),
                        t.label({ htmlFor: "pocketone-token-full" }, t.span({ className: "txt" }, "Full rights: everything its owner can do")))),
                t.div({ className: "col-lg-12", hidden: () => data.form.full },
                    t.p({ className: "m-t-0 m-b-sm" }, t.strong({}, "What can it do?"), " ",
                        t.span({ className: "txt-hint" }, () => `${chosen().length || "Nothing"} chosen. – is no access, R is read, W is read and change.`)),
                    () => t.div({ className: "list" }, ...rowsOf(data.scopes, data.form.ownerCollection).map(scopeRow))),
                t.div({ className: "col-lg-12 flex" },
                    t.div({ className: "m-r-auto" }),
                    t.button({ type: "button", className: "btn transparent secondary", onclick: () => (data.creating = false) },
                        t.span({ className: "txt" }, "Cancel")),
                    t.button({ type: "submit", className: () => `btn expanded ${data.saving ? "loading" : ""}`, disabled: () => data.saving },
                        t.span({ className: "txt" }, "Create token"))));
        }

        load();

        return t.div({},
            t.p({ className: "txt-hint m-t-0 m-b-base" },
                "Long-lived bearer tokens (pbt_…) for CI, deploys and scripts. A token acts as its owner, limited to its scopes if it has any. ",
                "Send it as ", t.code({}, "Authorization: Bearer pbt_…"), "."),
            () => data.created ? t.div({ className: "alert success m-b-base" },
                t.div({ className: "content" },
                    t.p({}, t.strong({}, "Copy the new token now. "), "It won't be shown again."),
                    t.div({ className: "flex gap-sm" },
                        t.code({ className: "txt-mono", style: "word-break:break-all" }, data.created.token),
                        app.components.copyButton ? app.components.copyButton(data.created.token) : null),
                ),
                t.button({ type: "button", className: "close", onclick: () => (data.created = null) }, t.i({ className: "ri-close-line" })),
            ) : null,
            () => data.loading || data.creating ? null : t.div({ className: "m-b-base" },
                t.button({ type: "button", className: "btn", onclick: open },
                    t.i({ className: "ri-add-line", ariaHidden: true }), t.span({ className: "txt" }, "New token"))),
            () => data.creating ? form() : null,
            () => data.creating ? null : data.loading
                ? t.div({ className: "block txt-center" }, t.span({ className: "loader lg" }))
                : !data.items.length
                    ? t.p({ className: "txt-hint" }, "No API tokens yet.")
                    : t.table({},
                        t.thead({}, t.tr({},
                            t.th({}, "Name"), t.th({}, "Token"), t.th({}, "Owner"), t.th({}, "Scopes"),
                            t.th({}, "Expires"), t.th({}, "Last used"), t.th({}, ""))),
                        t.tbody({}, ...data.items.map((tok) => t.tr({},
                            t.td({ style: "white-space:nowrap" }, tok.name, tok.clientId ? t.span({ className: "label m-l-5" }, "oauth: " + tok.clientId) : null),
                            t.td({ className: "txt-mono txt-hint" }, tok.prefix + "…"),
                            t.td({}, tok.ownerEmail || tok.owner, t.span({ className: "txt-hint" }, " · " + tok.ownerCollection)),
                            t.td({}, tok.scopes.length ? tok.scopes.map((s) => t.span({ className: "label m-r-5", style: "white-space:nowrap", title: s }, named(s))) : t.span({ className: "txt-hint" }, "all")),
                            t.td({ className: "txt-hint" }, date(tok.expires) || "never"),
                            t.td({ className: "txt-hint" }, tok.lastUsed ? `${date(tok.lastUsed)} · ${tok.lastIp}` : "never"),
                            t.td({ className: "txt-right" }, t.button({ type: "button", className: "btn transparent danger sm", onclick: () => revoke(tok) }, "Revoke")),
                        ))),
                    ),
        );
    }

    ((window.pocketone ||= {}).settingsPages ||= {})["api-tokens"] = { title: "API tokens", draw };
})();
