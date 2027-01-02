// Command example runs Sessions with a one-login limit on each platform.
// Run go run ./example serve and sign in as user@example.com with password "password".
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/scopes"
	"pocketone.dev/ext/sessions"
	"pocketone.dev/ext/settings"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local example only
	logins := sessions.New(sessions.Config{
		Collections: []string{"users"},
		Limits:      sessions.Limits{Web: 1, Desktop: 1, Mobile: 1},
	})
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), scopes.New(), settings.New(), logins}, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
