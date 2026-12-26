// Command example is a PocketBase app with Superdash at /_/. Run `go run . serve` and open http://127.0.0.1:8090/_/.
//
// Logins (ext/devusers, local testing only): superuser admin@example.com / password, and user user@example.com /
// password.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/pages"
	"pocketone.dev/ext/superdash"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app)                // local testing: superuser admin@example.com and user user@example.com, password "password"
	jsvm.MustRegister(app, jsvm.Config{}) // runs the pages' code
	exts := []extkit.Extension{kv.New(), pages.New(pages.Config{}), superdash.New(superdash.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
