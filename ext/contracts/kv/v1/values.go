package kvv1

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// provider is what provides kv/v1 on app, and the context to call it with: app's own (its time limit, if
// app.WithContext gave it one), with its transaction when it's in one.
func provider(app core.App) (Store, context.Context, error) {
	ctx := extkit.WithTx(app.Context(), app)
	s, ok := Contract.Of(app)
	if !ok {
		return nil, ctx, ErrNoProvider
	}
	return s, ctx, nil
}

// GetString returns name's value; found is false when it has none.
func GetString(app core.App, name string) (value string, found bool, err error) {
	s, ctx, err := provider(app)
	if err != nil {
		return "", false, err
	}
	return s.Get(ctx, name)
}

// SetString stores value under name, replacing any value it had.
func SetString(app core.App, name, value string) error {
	s, ctx, err := provider(app)
	if err != nil {
		return err
	}
	return s.Set(ctx, name, value)
}

// GetInt returns name's value as a whole number; a value that isn't one is an error.
func GetInt(app core.App, name string) (value int, found bool, err error) {
	v, found, err := GetString(app, name)
	if err != nil || !found {
		return 0, false, err
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, true, fmt.Errorf("kv/v1: %s isn't a whole number", name)
	}
	return n, true, nil
}

// SetInt stores a whole number under name, replacing any value it had.
func SetInt(app core.App, name string, value int) error {
	return SetString(app, name, strconv.Itoa(value))
}

// GetObject decodes name's value, JSON text, into dst (as json.Unmarshal). found is false, and dst untouched, when it
// has none.
//
//	var s Settings
//	if _, err := kvv1.GetObject(app, "storytime/settings", &s); err != nil { ... }
func GetObject(app core.App, name string, dst any) (found bool, err error) {
	v, found, err := GetString(app, name)
	if err != nil || !found {
		return false, err
	}
	return true, json.Unmarshal([]byte(v), dst)
}

// SetObject stores v as JSON text (as json.Marshal) under name, replacing any value it had.
func SetObject(app core.App, name string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return SetString(app, name, string(raw))
}

// Delete removes name's value. Deleting a name with no value is not an error.
func Delete(app core.App, name string) error {
	s, ctx, err := provider(app)
	if err != nil {
		return err
	}
	return s.Delete(ctx, name)
}

// List returns the values whose names start with prefix (every value when it's empty), sorted by name.
func List(app core.App, prefix string) ([]Entry, error) {
	s, ctx, err := provider(app)
	if err != nil {
		return nil, err
	}
	return s.List(ctx, prefix)
}
