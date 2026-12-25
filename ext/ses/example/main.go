// Command example runs one PocketOne app that takes Amazon SES's bounce and complaint notifications and logs each
// mail.feedback/v1 event.
//
//	go run ./example serve
//
// Then, in the dashboard (admin@example.com / password): Settings → Extensions → Amazon SES shows the SNS endpoint to
// subscribe (it has to be reachable from AWS: a tunnel, say, with its address as the Application URL). Add Bulk Mail (ext/bulkmail) to turn the
// events into suppressions.
//
// Logins (ext/devusers, local testing only): dashboard admin@example.com / password, app user user@example.com / password.
package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	feedbackv1 "pocketone.dev/ext/contracts/mail/feedback/v1"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
	"pocketone.dev/ext/ses"
	"pocketone.dev/ext/settings"
)

func main() {
	app := pocketbase.New()
	devusers.Register(app) // local testing: superuser admin@example.com and user user@example.com, password "password"
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), settings.New(), ses.New(ses.Config{})}, nil, nil); err != nil {
		log.Fatal(err)
	}
	feedbackv1.OnEvent(app).BindFunc(func(e *feedbackv1.Event) error {
		app.Logger().Info("mail feedback", "kind", e.Kind, "permanent", e.Permanent, "email", e.Email, "messageId", e.MessageID)
		return e.Next()
	})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
