// Command example runs one PocketOne app with API tokens: Settings → Access → API tokens in the dashboard, the token API (/api/_c/api-tokens/v1)
// and the `token` command.
//
//	go run ./example serve
//	go run ./example token create --superuser admin@example.com --name ci
//	curl -H "Authorization: Bearer pbt_..." http://127.0.0.1:8090/api/collections
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password, app user user@example.com / password.
package main

import (
	"log"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/api-tokens"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/jsvm"
	"pocketone.dev/ext/pages"
	"pocketone.dev/ext/superdash"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"

	tk := apitokens.MustRegister(app, apitokens.Config{
		Collections: []string{"_superusers", "users"}, // who may own tokens
	})
	// an extension's scope: a token limited to "hello" only authenticates under /api/hello; a JWT or unscoped token
	// holds it too, and every request that holds it carries X-Token-Scope-Hello: 1 for rules and hooks
	tk.MustRegisterScope(apitokens.Scope{Name: "hello", Description: "Say hello", Paths: []string{"/api/hello"}, Methods: []string{"GET"}})
	jsvm.MustRegister(app, jsvm.Config{}) // runs the dashboard's pages
	// Superdash is the dashboard, with the API tokens page. Setup closes registration, so it comes last.
	exts := []extkit.Extension{pages.New(pages.Config{}), superdash.New(superdash.Config{})}
	if _, err := extkit.Setup(app, exts, nil, nil); err != nil {
		log.Fatal(err)
	}

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/api/hello", func(e *core.RequestEvent) error {
			return e.JSON(http.StatusOK, map[string]any{"hello": e.Auth.Email()})
		}).Bind(apis.RequireAuth(), apitokens.RequireScope("hello"))
		return se.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
