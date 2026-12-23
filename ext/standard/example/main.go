// A PocketOne app with the standard set and one extra extension: run it with `go run . serve`.
package main

import (
	"log"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/litestream"
	"pocketone.dev/ext/mailtrap"
	"pocketone.dev/ext/standard"
)

func main() {
	set := standard.New()
	set.Litestream = litestream.New(litestream.Config{Retention: 7 * 24 * time.Hour}) // reconfigure a member
	set.Add(mailtrap.New())                                                           // add your own

	app := set.NewApp(pocketbase.Config{}, jsvm.Config{HooksDir: "pb_hooks"})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
