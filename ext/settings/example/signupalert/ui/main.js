// Shows what the webhook receives, under the Signup alert form.
document.addEventListener("mount:settingsSection:signup-alert", (e) => {
    e.detail.append(
        t.p({ className: "txt-hint m-t-sm" }, "Each alert is a POST with this body:"),
        t.pre({}, t.code({}, '{"event": "signup", "user": "<the new user\'s id>"}')),
    );
});
