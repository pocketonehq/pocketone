// Command example runs one PocketOne app with the API URL setting and an endpoint that shows the address in use.
//
//	go run ./example serve
//	curl http://127.0.0.1:8090/address
//
// Set another one in the dashboard, Settings → Extensions → API URL, and run curl again.
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password.
package main

import (
	"log"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	apiurl "pocketone.dev/ext/api-url"
	apiurlv1 "pocketone.dev/ext/contracts/api-url/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/settings"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), apiurl.New()}, nil, nil); err != nil {
		log.Fatal(err)
	}
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/address", func(e *core.RequestEvent) error {
			base, err := apiurlv1.Base(e.App)
			if err != nil {
				return err
			}
			return e.String(http.StatusOK, base+"\n")
		})
		return se.Next()
	})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
