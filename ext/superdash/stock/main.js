// In PocketBase's own dashboard: the way to Superdash, in the bar at the top and under the sign-in form, and straight on
// to it for a superuser who chose it (../switch.go).
{
    // what was asked for, before the dashboard goes to its own first page
    const asked = location.hash.startsWith("#/login") ? "" : location.hash;
    const isSuperuser = () => app.pb.authStore.isValid && app.pb.authStore.record?.collectionName == "_superusers";

    // Sends a choice, or without one asks for the saved one. The answer is whether Superdash is to open, signed in.
    const opensSuperdash = async (to) => {
        const res = await fetch(app.pb.buildURL("/_/switch"), {
            method: "POST",
            headers: { Authorization: app.pb.authStore.token },
            body: new URLSearchParams(to ? { to } : {}),
        });
        return res.ok && (await res.json()).superdash;
    };
    const open = (hash) => {
        history.replaceState(null, "", location.pathname + hash);
        location.reload();
    };

    const followChoice = async () => {
        // ?classic is this dashboard on purpose. The mark stops a second try when the browser refuses the session's cookie;
        // Superdash removes it.
        if (!isSuperuser() || new URLSearchParams(location.search).has("classic") || sessionStorage.getItem("superdash")) return;
        if (await opensSuperdash().catch(() => false)) {
            sessionStorage.setItem("superdash", "sent");
            open(asked);
        }
    };
    followChoice();
    let signedIn = isSuperuser();
    app.pb.authStore.onChange(() => {
        const now = isSuperuser();
        if (now && !signedIn) followChoice();
        if (!now && signedIn) fetch(app.pb.buildURL("/_/logout"), { method: "POST", redirect: "manual" }).catch(() => {}); // out of both
        signedIn = now;
    });

    const tryIt = (className) => {
        const link = document.createElement("a");
        link.href = app.pb.buildURL("/_/login");
        link.className = className;
        link.textContent = "Try the new Superdash!";
        link.addEventListener("click", async (e) => {
            if (!isSuperuser()) return; // to its sign-in page
            e.preventDefault();
            if (await opensSuperdash("superdash").catch(() => false)) open("");
            else location.href = link.href;
        });
        return link;
    };

    document.addEventListener("mount:appHeader", (e) => {
        e.detail.querySelector(".app-header-separator").after(tryIt("header-link"));
    });
    document.addEventListener("mount:pageSuperuserLogin", (e) => {
        const link = tryIt("link-hint"), row = document.createElement("div");
        row.style.cssText = "margin-top: 20px; text-align: center";
        row.append(link);
        e.detail.append(row);
    });
}
