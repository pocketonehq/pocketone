// Command example is a PocketBase app with Superdash at /_/. Run `go run . serve` and open http://127.0.0.1:8090/_/.
//
// Logins (ext/devusers, local testing only): superuser admin@example.com / password, and user user@example.com /
// password (account type "users").
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/superdash"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	if _, err := extkit.Setup(app, []extkit.Extension{superdash.New(superdash.Config{})}, nil, nil); err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
