// In PocketBase's own dashboard: the way to Superdash, in the bar at the top and under the sign-in form (../switch.go).
const tryIt = (className) => {
    const form = document.createElement("form"), button = document.createElement("button");
    form.method = "post";
    form.action = app.pb.buildURL("/_/switch");
    button.name = "to";
    button.value = "superdash";
    button.className = className;
    button.textContent = "Try the new Superdash!";
    form.append(button);
    return form;
};

document.addEventListener("mount:appHeader", (e) => {
    e.detail.querySelector(".app-header-separator").after(tryIt("header-link"));
});
document.addEventListener("mount:pageSuperuserLogin", (e) => {
    const form = tryIt("link-hint");
    form.style.cssText = "margin-top: 20px; text-align: center";
    e.detail.append(form);
});
