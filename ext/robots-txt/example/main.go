// Command example is a PocketBase app with a generated /robots.txt: the dashboard closed, plus a rule and a private
// path the app adds itself. Run `go run . serve` and open http://127.0.0.1:8090/robots.txt.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"

	robotstxtv1 "pocketone.dev/ext/contracts/robotstxt/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	robotstxt "pocketone.dev/ext/robots-txt"
)

func main() {
	app := pocketbase.New()
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), robotstxt.New()}, nil, nil); err != nil {
		log.Fatal(err)
	}
	robotstxtv1.Add(app, robotstxtv1.Rule{Disallow: "/search", Source: "example"})
	robotstxtv1.Private(app, "/account", "example")
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
