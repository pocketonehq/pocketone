// Package bulkmailv1 is the bulkmail/v1 contract: campaigns to many recipients, sent at a safe pace. Campaigns are
// records in the provider's collection (created and edited with PocketBase's records API); this contract runs them:
// count an audience; start, pause, resume, cancel, preview and test a campaign; and send a mail template. Unsubscribes and bounces are
// mail.suppression/v1 and mail.feedback/v1.
//
// A wire contract at /api/_c/bulkmail/v1.
package bulkmailv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"
	"encoding/json"

	"pocketone.dev/ext/extkit"
)

// BulkMail runs an app's bulk mail: its campaigns, and the mail templates code sends.
//
//contract:id bulkmail/v1
//contract:js hooks
//contract:title Bulk mail
//contract:allows Send bulk mail: preview, start, pause, resume and cancel campaigns, and send tests and mail templates to anyone
//contract:allows:read Preview campaigns and count their recipients, with a few sample addresses
type BulkMail interface {
	// Count says how many recipients an audience reaches, how many of them are suppressed, and a few sample addresses.
	//
	//op: POST count read
	Count(ctx context.Context, a extkit.Auth, in CountInput) (CountResult, error)

	// Start queues a campaign's recipients and starts sending (Limit > 0: at most that many new recipients).
	//
	//op: POST start
	Start(ctx context.Context, a extkit.Auth, in StartInput) (Campaign, error)

	// Pause stops sending a campaign; Resume carries on.
	//
	//op: POST pause
	Pause(ctx context.Context, a extkit.Auth, in Ref) (Campaign, error)

	// Resume carries on sending a paused campaign.
	//
	//op: POST resume
	Resume(ctx context.Context, a extkit.Auth, in Ref) (Campaign, error)

	// Cancel stops a campaign for good; recipients not yet sent to are dropped.
	//
	//op: POST cancel
	Cancel(ctx context.Context, a extkit.Auth, in Ref) (Campaign, error)

	// Preview renders a campaign's message for one recipient (the first in its audience when Email is empty).
	//
	//op: POST preview read
	Preview(ctx context.Context, a extkit.Auth, in PreviewInput) (Preview, error)

	// Test sends a campaign's message, marked as a test, to To, else the campaign's test address, else the caller's
	// own email.
	//
	//op: POST test
	Test(ctx context.Context, a extkit.Auth, in TestInput) (Sent, error)

	// Send queues a mail template (mail that code sends to whoever it names) for the recipients in To, Hold from
	// now. A Key makes it once per (template, key, address): a repeat queues nothing and counts as skipped.
	//
	//op: POST send
	Send(ctx context.Context, a extkit.Auth, in SendInput) (SendResult, error)
}

// SendInput sends a mail template.
type SendInput struct {
	Template string `json:"template"` // the mail template's name or record id
	// To is who gets it: an address, {"collection": "users", "id": "..."} (a record), {"collection": "users",
	// "filter": "verified = true && team = {:team}", "params": {"team": "..."}} (params are bound), or an array of these.
	To   json.RawMessage `json:"to"`
	Key  string          `json:"key,omitempty"`  // once-only key, such as the id of the record the mail is about
	Vars map[string]any  `json:"vars,omitempty"` // merged over the mail template's default vars
	Hold string          `json:"hold,omitempty"` // how long to wait before sending, such as "10m" (default: none)
}

// SendResult counts what a send did: sends queued (or held), and addresses skipped (suppressed, unsubscribed from
// the mail template's topic, or already sent with this key).
type SendResult struct {
	Queued  int `json:"queued"`
	Skipped int `json:"skipped"`
}

// CountInput is an audience, in the provider's audience shape (see its README).
type CountInput struct {
	Audience      json.RawMessage `json:"audience"`
	Transactional bool            `json:"transactional,omitempty"` // count as a transactional campaign would: unsubscribed addresses still count
	Topic         string          `json:"topic,omitempty"`         // count as a campaign about this topic would: its unsubscribes don't count
}

// CountResult is an audience's size.
type CountResult struct {
	Count      int      `json:"count"`
	Suppressed int      `json:"suppressed"`
	Sample     []string `json:"sample"`
}

// Ref names a campaign (its record id).
type Ref struct {
	Campaign string `json:"campaign"`
}

// StartInput starts a campaign.
type StartInput struct {
	Campaign string `json:"campaign"`
	Limit    int    `json:"limit,omitempty"`
}

// Campaign is the campaign's record after the action, as PocketBase's records API returns it.
type Campaign struct {
	Campaign json.RawMessage `json:"campaign"`
}

// PreviewInput picks the recipient to render for.
type PreviewInput struct {
	Campaign string `json:"campaign"`
	Email    string `json:"email,omitempty"`
}

// Preview is a rendered message.
type Preview struct {
	To      string            `json:"to"`
	From    string            `json:"from"`
	Subject string            `json:"subject"`
	HTML    string            `json:"html"`
	Text    string            `json:"text"`
	Headers map[string]string `json:"headers"`
}

// TestInput is where a test message goes.
type TestInput struct {
	Campaign string `json:"campaign"`
	To       string `json:"to"`
}

// Sent says a message went out.
type Sent struct {
	Sent bool `json:"sent"`
}
