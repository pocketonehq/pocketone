// Package feedbackv1 is the mail.feedback/v1 contract: what mail providers report back about mail an app sent
// (bounces, complaints, unsubscribes), raised as [Event]s that any extension can act on. It names no provider: each
// provider's own extension receives its reports (ext/ses for Amazon SES) and calls [Raise]; handlers bind [OnEvent]
// (a suppression list adds the address, a CRM marks the contact).
//
// Providers implement [Source] so an app can see who reports to it and whether that works ([Source.Status]); the
// events themselves go through [OnEvent], whoever raised them.
package feedbackv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"
	"net/textproto"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"pocketone.dev/ext/extkit"
)

// Source is a mail provider whose reports reach the app.
//
//contract:id mail.feedback/v1
//contract:cardinality many
//contract:title Bounce reports
//contract:allows See whether the app's mail provider reports bounces and complaints
type Source interface {
	// Name is the provider's label, the [Event.Source] of the events it raises ("ses").
	Name(ctx context.Context) (string, error)

	// Status says whether the app's mail goes through this provider and whether its reports are known to arrive, so
	// a sender (Bulk Mail) can refuse bulk mail it would get no bounces for. Each provider answers for itself.
	//
	//op: GET status read
	Status(ctx context.Context, a extkit.Auth) (Status, error)
}

// Status is how a provider's reporting stands on this app.
type Status struct {
	// Carries is true when the app's mail goes through this provider (Amazon SES: the SMTP host is SES's).
	Carries bool `json:"carries"`
	// Verified is the last proof that its reports reach the app, for the mail the app sends now: a test bounce that
	// came back, or a real report. Zero: never, or not since the app changed how it sends.
	Verified time.Time `json:"verified,omitzero"`
	// LastReport is when its last report arrived (zero: never).
	LastReport time.Time `json:"lastReport,omitzero"`
	// Summary is one line for a dashboard ("Amazon SES · subscription confirmed · verified Dec 5").
	Summary string `json:"summary"`
	// SetupURL is the dashboard page where it's set up and tested ("#/settings/extensions/ses").
	SetupURL string `json:"setupUrl"`
}

// Kinds of feedback.
const (
	Bounce      = "bounce"      // the message couldn't be delivered; see [Event.Permanent]
	Complaint   = "complaint"   // the recipient marked it as spam
	Unsubscribe = "unsubscribe" // the recipient asked to stop
)

// Event is one report about one address.
type Event struct {
	hook.Event
	App core.App

	Kind  string // Bounce, Complaint or Unsubscribe
	Email string
	// Permanent is true for a bounce the provider says will never succeed (the address doesn't exist). Soft and
	// undetermined bounces are raised too, with Permanent false: each handler decides what they mean.
	Permanent bool
	Source    string    // the provider's label (ses, ...)
	Time      time.Time // when the provider saw it (zero: unknown)

	// MessageID is the original message's Message-ID header (angle brackets included), when the provider returns it.
	MessageID string
	// Headers are the original message's headers, as far as the provider returns them (first value of each name, keys
	// in canonical form). Read them with [Event.Header].
	Headers map[string]string
}

// Header is the original message's header name ("" when the provider didn't return it), any case.
func (e *Event) Header(name string) string {
	return e.Headers[textproto.CanonicalMIMEHeaderKey(name)]
}

// SetHeader records one original header (the first value of a name wins), for providers building an Event.
func (e *Event) SetHeader(name, value string) {
	if e.Headers == nil {
		e.Headers = map[string]string{}
	}
	k := textproto.CanonicalMIMEHeaderKey(name)
	if _, ok := e.Headers[k]; !ok {
		e.Headers[k] = value
	}
}

const hookKey = "mail.feedback/v1.hook"

// OnEvent is the hook every feedback event goes through, for any number of handlers.
func OnEvent(app core.App) *hook.Hook[*Event] {
	return app.Store().GetOrSet(hookKey, func() any { return &hook.Hook[*Event]{} }).(*hook.Hook[*Event])
}

// Raise sends ev through [OnEvent] (providers call it for each report).
func Raise(app core.App, ev *Event) error {
	ev.App = app
	if ev.MessageID == "" {
		ev.MessageID = ev.Header("Message-ID")
	}
	return OnEvent(app).Trigger(ev)
}
