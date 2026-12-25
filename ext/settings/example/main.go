// Command example is a PocketOne app with one extension that has admin settings, signupalert: Settings → Extensions →
// Signup alert in the dashboard, and `curl -H "Authorization: <superuser token>" http://127.0.0.1:8090/api/_c/settings/v1`.
// With a `signup-alert: {url: ...}` section in pocketone.yaml, the same page is read-only.
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password.
package main

import (
	"log"
	"os"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/config"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/settings/example/signupalert"
)

func main() {
	if _, err := config.Load(config.FromArgs(os.Args[1:])); err != nil { // pocketone.yaml, if there is one
		log.Fatal(err)
	}
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), signupalert.New()}, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
