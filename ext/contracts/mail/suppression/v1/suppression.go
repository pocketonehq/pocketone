// Package suppressionv1 is the mail.suppression/v1 contract: addresses an app must not send bulk mail to
// (unsubscribed, bounced, complained), the topics each address unsubscribed from, and the unsubscribe and preferences
// links every bulk message carries. Anything that sends to
// many people checks it; whatever provides it keeps the list.
//
// A wire contract at /api/_c/mail.suppression/v1. The unsubscribe operations are public: the link in a message is
// signed by the provider, and mail providers POST to it for one-click unsubscribes (RFC 8058).
package suppressionv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"
	"time"

	"pocketone.dev/ext/extkit"
)

// List is an app's suppression list.
//
//contract:id mail.suppression/v1
//contract:js hooks
//contract:title Blocked addresses
//contract:allows Add, check and remove addresses that bulk mail skips; removing one lets mail go again to someone who unsubscribed, bounced or complained
//contract:allows:read Check whether bulk mail skips an address, and why
type List interface {
	// Check says whether an address is suppressed, and why.
	//
	//op: GET check
	Check(ctx context.Context, a extkit.Auth, in Address) (Status, error)

	// Suppress adds an address (or changes its reason).
	//
	//op: POST suppress
	Suppress(ctx context.Context, a extkit.Auth, in SuppressInput) (Status, error)

	// Unsuppress removes an address, so it receives bulk mail again.
	//
	//op: POST unsuppress
	Unsuppress(ctx context.Context, a extkit.Auth, in Address) (Status, error)

	// UnsubscribePage is the page an unsubscribe link opens (?t=<signed token>). It never unsubscribes by itself: link
	// scanners open every URL in a message.
	//
	//op: GET unsubscribe public proof=link
	UnsubscribePage(ctx context.Context, a extkit.Auth, in Link) (extkit.RawOut, error)

	// Unsubscribe confirms the page's form, or a mail provider's one-click POST (List-Unsubscribe=One-Click).
	//
	//op: POST unsubscribe public proof=link
	Unsubscribe(ctx context.Context, a extkit.Auth, in extkit.RawIn) (extkit.RawOut, error)

	// ManagePage is the address's email preferences (?t=<signed token>): the topics it has had mail about, ticked
	// unless it unsubscribed. It names no other topic.
	// Opening it changes nothing.
	//
	//op: GET manage public proof=link
	ManagePage(ctx context.Context, a extkit.Auth, in Link) (extkit.RawOut, error)

	// Manage saves the preferences page's form: the topics kept, or unsubscribe from everything.
	//
	//op: POST manage public proof=link
	Manage(ctx context.Context, a extkit.Auth, in extkit.RawIn) (extkit.RawOut, error)
}

// Reasons an address is suppressed.
const (
	Unsubscribed = "unsubscribed"
	Bounced      = "bounced"
	Complained   = "complained"
	Manual       = "manual"
)

// Link is an unsubscribe link's signed token (?t=).
type Link struct {
	T string `json:"t"`
}

// Address is one email address; with Topic, the operation is about that topic only.
type Address struct {
	Email string `json:"email"`
	Topic string `json:"topic,omitempty"`
}

// SuppressInput suppresses an address.
type SuppressInput struct {
	Email    string `json:"email"`
	Reason   string `json:"reason"`             // Unsubscribed, Bounced, Complained or Manual
	Source   string `json:"source,omitempty"`   // where it came from: link, one-click, ses, webhook, ...
	Campaign string `json:"campaign,omitempty"` // the campaign that caused it, if any
	Topic    string `json:"topic,omitempty"`    // unsubscribe from this topic only (Reason must be Unsubscribed)
}

// Status is an address's place on the list.
type Status struct {
	Email      string     `json:"email"`
	Suppressed bool       `json:"suppressed"`
	Reason     string     `json:"reason,omitempty"`
	Since      *time.Time `json:"since,omitempty"`
	Topics     []string   `json:"topics,omitempty"` // the topics the address unsubscribed from (Check with a topic: suppressed for it)
}
