// The Vacuum section on Settings → Extensions (PocketOne ext/vacuum) is a settings/v1 form; this adds the line under it:
// when the app's databases were last compacted, and when they will be next (vacuum/v1, answered by the app or its host).
// Served at /_/extensions/vacuum/main.js. Plain DOM plus the dashboard's app.pb client.
(() => {
    const size = (b) => (b < 1 << 20 ? `${Math.max(0, Math.round(b / 1024))} KiB` : `${(b / (1 << 20)).toFixed(1)} MiB`);
    const when = (t) => new Date(t).toLocaleString();

    function lastRun(last) {
        if (!last) return "Not run yet.";
        if (last.error) return `Last run ${when(last.at)} failed: ${last.error}`;
        const skipped = last.skipped?.length ? ` Skipped (not enough free space to be worth it): ${last.skipped.join(", ")}.` : "";
        return `Last run ${when(last.at)}: ${size(last.saved || 0)} given back to the disk.${skipped}`;
    }

    async function show(line) {
        try {
            const st = await app.pb.send("/api/_c/vacuum/v1", { requestKey: null });
            line.textContent = (st.enabled && st.next ? `Next run ${when(st.next)}. ` : "") + lastRun(st.last);
        } catch (_) {
            line.textContent = ""; // the form above still works
        }
    }

    document.addEventListener("mount:settingsSection:vacuum", (e) => {
        const line = document.createElement("p");
        line.className = "txt-hint m-t-sm vacuum-status";
        e.detail.append(line);
        e.detail.addEventListener("saved", () => show(line));
        show(line);
    });
})();
