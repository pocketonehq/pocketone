// Command example runs one PocketOne app with point-in-time restore: Litestream copies data.db continuously into
// pb_data/litestream/, and the commands below work on it. The dashboard page needs ext/settings and ext/superdash.
//
//	go run ./example serve
//	go run ./example litestream status
//	go run ./example litestream restore --at 2026-11-11T14:05:00Z --to /tmp/then.db
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password, app user user@example.com / password.
package main

import (
	"log"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/litestream"
)

func main() {
	app := pocketbase.NewWithConfig(pocketbase.Config{DBConnect: litestream.DBConnect}) // transactions take the write lock at BEGIN
	devusers.Register(app)                                                              // local testing: superuser admin@example.com and user user@example.com, password "password"

	litestream.MustRegister(app, litestream.Config{
		Retention: 72 * time.Hour, // on by default; Enabled: false turns it off
		// Bucket: &litestream.Bucket{Endpoint: "...", Bucket: "...", Region: "auto", AccessKey: "...", Secret: "...", Label: "EU"},
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
