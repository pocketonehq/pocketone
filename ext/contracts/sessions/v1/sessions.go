// Package sessionsv1 is the sessions/v1 wire contract for managing one's own logins.
package sessionsv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"
	"time"

	"pocketone.dev/ext/extkit"
)

// Sessions acts on the account making the request. All operations require a verified interactive session.
//
//contract:id sessions/v1
//contract:title Sessions
//contract:title:revoke Sign out sessions
//contract:allows List your active sessions
//contract:allows:revoke End your own sessions
type Sessions interface {
	// ListSessions lists the caller's active logins, newest first.
	//
	//op: GET list
	ListSessions(ctx context.Context, a extkit.Auth) (List, error)

	// EndSession signs out the current session.
	//
	//op: POST logout perm=revoke destructive
	EndSession(ctx context.Context, a extkit.Auth) (Empty, error)

	// RevokeSession signs out one of the caller's sessions by ID.
	//
	//op: POST revoke perm=revoke owned=id destructive
	RevokeSession(ctx context.Context, a extkit.Auth, in Ref) (Empty, error)

	// OwnerOf resolves the owner of a session visible to this caller.
	OwnerOf(ctx context.Context, field, id string) (extkit.Principal, error)
}

// Ref identifies a login, including the current one.
type Ref struct {
	ID string `json:"id"`
}

// List contains only sessions belonging to the caller.
type List struct {
	Items []Session `json:"items"`
}

// Session describes a login. ExpiresAt is in Unix seconds.
type Session struct {
	ID        string    `json:"id"`
	Platform  string    `json:"platform"`
	Current   bool      `json:"current"`
	Created   time.Time `json:"created"`
	ExpiresAt int64     `json:"expiresAt"`
}

// Empty is the response to a successful sign-out.
type Empty struct{}
