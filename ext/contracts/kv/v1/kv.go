// Package kvv1 is the kv/v1 contract: an app's key-value store. Named strings (an app's settings, an extension's state)
// kept without a collection or a migration.
//
// [Store] is what a provider implements; ext/kv is the default one. The typed functions ([GetString], [GetInt],
// [GetObject] and their Set halves, [Delete], [List]) call whatever provides the contract on an app and convert the
// string, so Go code reads and writes a value in one line. This package stores nothing itself.
//
// The store is flat: a name is any text, and the store gives no part of it a meaning. Start your names with a prefix of
// your own ("storytime/settings") to keep them apart from others'.
package kvv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"
	"time"

	"pocketone.dev/ext/extkit"
)

// Store reads and changes the app's key-value store.
//
//contract:id kv/v1
//contract:title Key-value store
//contract:allows Read, change and delete everything in the app's key-value store, extensions' settings and keys included
//contract:allows:read Read everything in the app's key-value store, extensions' settings and keys included
type Store interface {
	// List returns the values whose names start with prefix (all of them when it's empty), sorted by name.
	//
	//op: GET /
	List(ctx context.Context, a extkit.Auth, in ListInput) (Listing, error)

	// Get returns one value. A name with no value is a not_found error.
	//
	//op: GET get
	Get(ctx context.Context, a extkit.Auth, in Key) (Entry, error)

	// Set stores a string under a name, replacing any value it had. Settings are usually JSON text.
	//
	//op: POST set
	Set(ctx context.Context, a extkit.Auth, in SetInput) (Entry, error)

	// Delete removes a value. Deleting a name with no value is not an error.
	//
	//op: POST delete
	Delete(ctx context.Context, a extkit.Auth, in Key) error
}

// Key names a value.
type Key struct {
	Name string `json:"name"`
}

// ListInput picks the values to list.
type ListInput struct {
	Prefix string `json:"prefix,omitempty"`
}

// SetInput is a value to store.
type SetInput struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Entry is one stored value.
type Entry struct {
	Name    string    `json:"name"`
	Value   string    `json:"value"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
}

// Listing is the values [Store.List] found.
type Listing struct {
	Entries []Entry `json:"entries"`
}

// ErrNotFound: no value under that name.
var ErrNotFound = &extkit.Error{Code: "not_found", Message: "no value under that name", Status: 404}

// ErrInvalidName: the name is empty.
var ErrInvalidName = &extkit.Error{Code: "invalid_name", Message: "a value needs a name", Status: 400}

// ErrTooLarge: the value is bigger than the provider keeps (ext/kv: 1 MiB).
var ErrTooLarge = &extkit.Error{Code: "too_large", Message: "the value is too large for the key-value store", Status: 400}

// ErrNoProvider: nothing provides kv/v1 on this app. An extension that declares it in Requires never sees this.
var ErrNoProvider = &extkit.Error{Code: "not_configured", Message: "nothing provides the key-value store (kv/v1) on this app", Status: 503}
