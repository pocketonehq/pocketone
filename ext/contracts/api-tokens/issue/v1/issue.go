// Package issuev1 is the api-tokens.issue/v1 contract: another extension issues API tokens for an account and revokes
// them, in Go. An authorization server (ext/oauth-server, oauth/v1) issues its access tokens this way: each one is an
// ordinary API token, bound to the client that asked for it and the resource it's for, listed and revocable beside the
// account's other tokens. Whatever provides api-tokens/v1 provides it too.
//
// An internal contract: Go only, no operations. Clients create their own tokens through api-tokens/v1's token API.
package issuev1

import (
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	granttypesv1 "pocketone.dev/ext/contracts/types/grant/v1"
	"pocketone.dev/ext/extkit"
)

// Issuer issues and revokes an app's API tokens on an account's behalf.
type Issuer interface {
	// Issue creates a token owned by owner and returns its secret (shown once, never stored) with what it grants. The
	// provider checks the request as for any new token: owner's collection may own tokens (CanOwn), the scopes are
	// registered ones owner may hold, and the expiry is within the app's cap (the returned Expires may be earlier
	// than asked).
	Issue(owner *core.Record, opts Options) (Issued, error)

	// Revoke deletes the token with id (Grant.TokenID). A token that's already gone is sql.ErrNoRows.
	Revoke(id string) error

	// CanOwn reports whether records of c may own tokens on this app.
	CanOwn(c *core.Collection) bool

	// OnRevoke runs fn whenever a token is deleted, inside the deleting transaction (tx): revoked by its owner, by a
	// superuser, through the records API, with its owner's account, or by Revoke. Not when the app clears out a token
	// that expired. An error from fn undoes the deletion. An issuer that keeps state of its own per token (an OAuth
	// refresh token) drops it here.
	OnRevoke(fn func(tx core.App, tokenID string) error)
}

// Options describe a new token.
type Options struct {
	// Name labels the token in the dashboard ("Claude (OAuth)").
	Name string
	// Scopes limit the token: registered names, or "name=value" for a scope with values. Empty: the owner's full rights.
	Scopes []string
	// Expires is when the token stops working (zero: never, unless the app caps lifetimes).
	Expires time.Time
	// ClientID is the OAuth client the token is issued to, if any (granttypesv1.Grant.ClientID).
	ClientID string
	// Audience binds the token to a resource URL (RFC 8707): it authenticates only under that URL's path. Empty:
	// anywhere its scopes allow.
	Audience string
}

// Issued is a new token.
type Issued struct {
	Secret  string            // "pbt_...": the only time it's seen
	Grant   granttypesv1.Grant // what it grants (TokenID identifies it for Revoke)
	Expires time.Time         // zero: never
}

// Contract is api-tokens.issue/v1.
var Contract = extkit.NewContract[Issuer]("api-tokens.issue/v1", extkit.One)
