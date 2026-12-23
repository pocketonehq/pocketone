package pocker

import (
	"context"
	"net/http"
	"net/netip"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/multisite"
)

// superusersID is the _superusers collection's id. PocketBase derives it from the collection's type and name, so it's
// the same in every app.
var superusersID = core.NewAuthCollection(core.CollectionNameSuperusers).Id

// SuperuserAuth authenticates a call at the host, inside the host's instance routes (the instance is
// multisite.InstanceOf's), as docker's SuperuserAuth does: a request whose Authorization is an auth token of one of that
// instance's superusers (a password login, an impersonate token) is a superuser; anything else is anonymous.
//
// The token is checked in-process with the instance's own database, so its signature must match that instance's secrets:
// another instance's token, or one from before a password change, doesn't. It doesn't need ext/api-tokens. The
// instance's superuser IPs setting applies, as on its own API.
//
// Checking starts an instance that's asleep, but only for an unexpired token that says it's a superuser's; other tokens
// are refused without starting anything. A blocked instance is never started.
func (m *Manager) SuperuserAuth() func(*http.Request) extkit.Auth {
	return func(r *http.Request) extkit.Auth {
		inst, ok := multisite.InstanceOf(r)
		token := authToken(r)
		if !ok || inst.Blocked != nil || !claimsSuperuser(token) {
			return extkit.Auth{}
		}
		app, release := m.enterApp(r.Context(), inst)
		if app == nil {
			return extkit.Auth{}
		}
		defer release()
		rec, err := app.FindAuthRecordByToken(token, core.TokenTypeAuth)
		if err != nil || !rec.IsSuperuser() || !superuserIPAllowed(app, r) {
			return extkit.Auth{}
		}
		return extkit.Auth{Kind: "superuser", Collection: core.CollectionNameSuperusers, RecordID: rec.Id, Email: rec.Email()}
	}
}

// enterApp returns the instance's app, starting it if needed, and counts the caller in as a request, so the app isn't
// stopped until release. It returns nil when the instance is blocked, won't start or is stopping.
func (m *Manager) enterApp(ctx context.Context, inst Instance) (app core.App, release func()) {
	if err := m.StartInstance(ctx, inst.ID); err != nil { // waits out maintenance; refuses a blocked instance
		return nil, nil
	}
	slot := m.slot(inst)
	if slot.err != nil || !slot.enter() {
		return nil, nil
	}
	return slot.app.app, slot.inflight.Done
}

// authToken is the request's token as PocketBase reads it: the "Bearer" prefix is optional.
func authToken(r *http.Request) string {
	t := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(t) > 7 && strings.EqualFold(t[:7], "Bearer ") {
		t = strings.TrimSpace(t[7:])
	}
	return t
}

// claimsSuperuser reports whether an unverified token is worth asking an instance about: an unexpired auth token for a
// _superusers record. It proves nothing about the token.
func claimsSuperuser(token string) bool {
	if token == "" {
		return false
	}
	c, err := security.ParseUnverifiedJWT(token) // checks exp
	if err != nil {
		return false
	}
	id, _ := c[core.TokenClaimId].(string)
	return id != "" && c[core.TokenClaimType] == core.TokenTypeAuth && c[core.TokenClaimCollectionId] == superusersID
}

// superuserIPAllowed applies the app's superuser IPs setting, as PocketBase's own middleware does on the app's routes.
func superuserIPAllowed(app core.App, r *http.Request) bool {
	allowed := app.Settings().SuperuserIPs
	if len(allowed) == 0 {
		return true
	}
	e := &core.RequestEvent{App: app, Event: router.Event{Request: r}}
	ip, err := netip.ParseAddr(e.RealIP())
	if err != nil {
		return false
	}
	for _, item := range allowed {
		if p, err := netip.ParsePrefix(item); err == nil {
			if p.Contains(ip) {
				return true
			}
		} else if a, err := netip.ParseAddr(item); err == nil && a == ip {
			return true
		}
	}
	return false
}
