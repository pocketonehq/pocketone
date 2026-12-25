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

import (
	"context"
	"time"

	"pocketone.dev/ext/extkit"
)

// Store keeps the app's named strings. Only code in the app calls it (no HTTP, MCP or CLI): it holds every extension's
// settings and keys, and PocketBase's own settings.
type Store interface {
	// Get returns name's value; found is false when it has none.
	Get(ctx context.Context, name string) (value string, found bool, err error)

	// Set stores value under name, replacing any value it had. Settings are usually JSON text.
	Set(ctx context.Context, name, value string) error

	// Delete removes name's value. Deleting a name with no value is not an error.
	Delete(ctx context.Context, name string) error

	// List returns the values whose names start with prefix (all of them when it's empty), sorted by name.
	List(ctx context.Context, prefix string) ([]Entry, error)
}

// Contract is kv/v1.
var Contract = extkit.NewContract[Store]("kv/v1", extkit.One)

// Entry is one stored value.
type Entry struct {
	Name    string    `json:"name"`
	Value   string    `json:"value"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
}

// ErrInvalidName: the name is empty.
var ErrInvalidName = &extkit.Error{Code: "invalid_name", Message: "a value needs a name", Status: 400}

// ErrTooLarge: the value is bigger than the provider keeps (ext/kv: 1 MiB).
var ErrTooLarge = &extkit.Error{Code: "too_large", Message: "the value is too large for the key-value store", Status: 400}

// ErrNoProvider: nothing provides kv/v1 on this app. An extension that declares it in Requires never sees this.
var ErrNoProvider = &extkit.Error{Code: "not_configured", Message: "nothing provides the key-value store (kv/v1) on this app", Status: 503}
