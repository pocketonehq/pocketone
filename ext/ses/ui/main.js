// Settings → Extensions → Amazon SES (PocketOne ext/ses): under the section's form, which settings/v1 renders, a
// checklist that says, step by step, whether this app gets bounces and complaints from SES, ending with a test bounce through SES's mailbox simulator. Steps the app
// can see tick themselves; the ones in the AWS console are ticked by hand.
// Served at /_/extensions/ses/main.js. Plain DOM plus the dashboard's app.pb client.

(() => {
    const base = "/api/_ext/ses/";
    const el = (tag, props = {}, ...children) => {
        const node = document.createElement(tag);
        for (const [k, v] of Object.entries(props)) {
            if (k === "className") node.className = v;
            else if (k.startsWith("on")) node.addEventListener(k.slice(2), v);
            else if (k === "checked") node.checked = !!v;
            else node.setAttribute(k, v);
        }
        for (const c of children.flat()) {
            if (c == null || c === false) continue;
            node.append(c instanceof Node ? c : document.createTextNode(String(c)));
        }
        return node;
    };
    const icons = {
        done: ["ri-checkbox-circle-fill", "txt-success"],
        todo: ["ri-checkbox-blank-circle-line", "txt-hint"],
        waiting: ["ri-loader-4-line", "txt-warning"],
        failed: ["ri-close-circle-fill", "txt-danger"],
    };
    const message = (err) => err?.response?.message || err?.message || String(err);
    let timer = 0;

    async function render(section) {
        clearTimeout(timer);
        let setup;
        try {
            setup = await app.pb.send(base + "setup", { requestKey: null });
        } catch (err) {
            app.checkApiError(err);
            return;
        }
        if (!section.isConnected) return;
        const msg = el("div");
        const fail = (err) => msg.replaceChildren(el("div", { className: "alert danger m-t-sm" }, message(err)));
        const steps = setup.steps.map((s, i) => {
            const [icon, cls] = icons[s.state] || icons.todo;
            const tick = s.manual
                ? el("label", { className: "flex gap-5 m-t-5" },
                    el("input", {
                        type: "checkbox", checked: s.state === "done", onchange: async (e) => {
                            try {
                                await app.pb.send(base + "tick", { method: "POST", requestKey: null, body: { step: s.id, done: e.target.checked } });
                                render(section);
                            } catch (err) { fail(err); }
                        },
                    }),
                    el("span", { className: "txt-sm" }, "Done"))
                : null;
            const action = s.action
                ? el("button", {
                    type: "button", className: "btn sm m-t-5", onclick: async (e) => {
                        e.target.disabled = true;
                        try {
                            await app.pb.send(base + "test", { method: "POST", requestKey: null });
                            render(section);
                        } catch (err) { e.target.disabled = false; fail(err); }
                    },
                }, s.state === "failed" || s.state === "done" ? "Send another test bounce" : s.action)
                : null;
            return el("div", { className: "flex gap-10 m-b-sm", style: "align-items:flex-start" },
                el("i", { className: `${icon} ${cls}`, style: "font-size:1.2rem;line-height:1.4" }),
                el("div", { style: "flex:1" },
                    el("div", { className: "txt-bold" }, `${i + 1}. ${s.title}`),
                    ...(s.body || []).map((p) => el("p", { className: "txt-hint txt-sm m-0" }, p)),
                    s.detail ? el("div", { className: `txt-sm m-t-5 ${s.state === "failed" ? "txt-danger" : ""}` }, s.detail) : null,
                    tick, action));
        });
        section.replaceChildren(
            el("hr"),
            el("div", { className: "txt-lg m-b-5" }, "Amazon SES bounce reporting"),
            el("p", { className: "txt-hint m-b-sm" }, setup.verified
                ? `Bounces and complaints reach this app (verified ${new Date(setup.verified).toLocaleString()}).`
                : "Bulk mail waits until a bounce has come back from SES. Work through these steps, then send a test bounce."),
            ...steps, msg);
        if (setup.steps.some((s) => s.state === "waiting")) timer = setTimeout(() => render(section), 4000);
    }

    document.addEventListener("mount:settingsSection:ses", (e) => {
        const section = el("div", { className: "m-t-base" });
        e.detail.append(section);
        e.detail.addEventListener("saved", () => render(section)); // the endpoint may have changed
        render(section);
    });
})();
