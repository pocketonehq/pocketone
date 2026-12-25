// Command example is a PocketBase app whose policy gives billing admins refunds. Run `go run . serve`, then open
// Settings → Extensions → Access in the dashboard.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"

	"pocketone.dev/ext/access"
	accessv1 "pocketone.dev/ext/contracts/access/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
)

func main() {
	app := pocketbase.New()
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), access.New()}, nil, nil); err != nil {
		log.Fatal(err)
	}
	accessv1.AddDefault(app, "example", accessv1.Default{
		Name:        "refunds",
		Who:         "users",
		Where:       "role = 'billing_admin'",
		Grant:       []string{"billing:refunds"},
		Description: "Billing admins may refund.",
	})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
