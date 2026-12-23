// Settings → Extensions → Litestream (PocketOne ext/litestream): how far back the database can be restored, and
// restoring it (litestream/v1). It goes above the section's form (where the history is kept), which settings/v1 renders.
// Served at /_/extensions/litestream/main.js. Plain DOM plus the dashboard's app.pb client.
(() => {
    const API = "/api/_c/litestream/v1";
    const el = (tag, props = {}, ...children) => {
        const node = document.createElement(tag);
        for (const [k, v] of Object.entries(props)) {
            if (v == null || v === false) continue;
            if (k === "className") node.className = v;
            else if (k.startsWith("on")) node.addEventListener(k.slice(2), v);
            else node.setAttribute(k, v === true ? "" : v);
        }
        node.append(...children.filter((c) => c != null && c !== false));
        return node;
    };
    const when = (t) => new Date(t).toLocaleString();
    const localInput = (d) => {
        const p = (n) => String(n).padStart(2, "0");
        return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
    };
    const status = () => app.pb.send(API, { requestKey: null });

    // the app restarts to apply the restore; poll until it answers again and the restore is done
    async function waitUntilBack() {
        for (let i = 0; i < 180; i++) {
            await new Promise((r) => setTimeout(r, 1000));
            try {
                if (!(await status()).restoring) return;
            } catch (_) {} // still restarting
        }
    }

    function restore(at, part) {
        app.modals.confirm(
            `Restore the database to ${when(at)}? The app restarts, and changes made after that are replaced. Uploaded files stay as they are.`,
            async () => {
                try {
                    await app.pb.send(API + "/restore", { method: "POST", body: { at: at.toISOString() }, requestKey: null });
                } catch (err) {
                    app.checkApiError(err);
                    return;
                }
                part.replaceChildren(el("div", { className: "alert info" }, "Restoring. The app restarts; this page reloads when it's back."));
                waitUntilBack().then(() => window.location.reload());
            },
            null,
            { yesButton: "Restore", noButton: "Cancel" },
        );
    }

    // The last restore, with a button that puts the last whole second before it in the form, while the history has it.
    function lastRestore(last, input, earliest) {
        if (!last) return null;
        if (last.error) return el("div", { className: "alert danger m-b-sm" }, `The last restore, on ${when(last.done)}, failed: ${last.error}`);
        const before = new Date(Math.ceil(Date.parse(last.done) / 1000) * 1000 - 1000);
        return el("div", { className: "alert info m-b-sm" },
            `Last restore: to ${when(last.at)}, on ${when(last.done)}. `,
            before >= earliest && el("button", { type: "button", className: "btn sm secondary",
                onclick: () => { input.value = localInput(before); input.focus(); } }, "Use the time just before it"));
    }

    async function render(part) {
        let st;
        try {
            st = await status();
        } catch (err) {
            app.checkApiError(err);
            return;
        }
        const where = { s3: "in your S3 bucket", storage: "in the server's storage", local: "on the server's disk" }[st.destination];
        const title = el("h6", { className: "m-b-xs" }, "Restore the database");
        if (!st.window) {
            part.replaceChildren(title, el("p", { className: "txt-hint" }, "No history yet. It starts with the first change to the database."));
            return;
        }
        const earliest = new Date(Date.parse(st.window.earliest) + 1000); // the input has whole seconds
        const input = el("input", { type: "datetime-local", step: "1", id: "litestream-restore-at", required: true,
            min: localInput(earliest), max: localInput(new Date()), value: localInput(new Date(Math.max(earliest, Date.now() - 5 * 60 * 1000))) });
        part.replaceChildren(
            title,
            el("p", { className: "txt-hint" },
                `To any second from ${when(st.window.earliest)} to ${when(st.window.latest)}. The history is kept ${where}. It covers records, collections and settings, not uploaded files.`),
            lastRestore(st.last, input, earliest) || "",
            el("form", { className: "flex gap-10", onsubmit: (e) => { e.preventDefault(); restore(new Date(input.value), part); } },
                el("div", { className: "field" }, el("label", { for: input.id }, "Restore to"), input),
                el("button", { type: "submit", className: "btn warning", disabled: st.restoring }, "Restore")),
        );
    }

    document.addEventListener("mount:settingsSection:litestream", (e) => {
        const part = el("div", { className: "litestream-restore m-b-base" });
        e.detail.prepend(part);
        e.detail.addEventListener("saved", () => render(part)); // the history may have moved
        render(part);
    });
})();
