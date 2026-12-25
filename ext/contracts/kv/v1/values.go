package kvv1

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

type txKey struct{}

// WithTx returns ctx for a call to the [Store] that's part of tx, the app a transaction was given
// (app.RunInTransaction). The functions here do it themselves: pass them the transaction's app.
func WithTx(ctx context.Context, tx core.App) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// TxFrom is the transaction a call is part of, for providers: ok is false when there's none. A provider that keeps its
// values in the app's database reads and writes through it.
func TxFrom(ctx context.Context) (tx core.App, ok bool) {
	tx, ok = ctx.Value(txKey{}).(core.App)
	return tx, ok
}

// provider is what provides kv/v1 on app, and the context to call it with: app's transaction, when it's in one.
func provider(app core.App) (Store, context.Context, error) {
	ctx := context.Background()
	s, ok := Contract.Of(app)
	if !ok {
		return nil, ctx, ErrNoProvider
	}
	if app.IsTransactional() {
		ctx = WithTx(ctx, app)
	}
	return s, ctx, nil
}

// GetString returns name's value; found is false when it has none.
func GetString(app core.App, name string) (value string, found bool, err error) {
	s, ctx, err := provider(app)
	if err != nil {
		return "", false, err
	}
	e, err := s.Get(ctx, extkit.Internal, Key{Name: name})
	if errors.Is(err, ErrNotFound) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return e.Value, true, nil
}

// SetString stores value under name, replacing any value it had.
func SetString(app core.App, name, value string) error {
	s, ctx, err := provider(app)
	if err != nil {
		return err
	}
	_, err = s.Set(ctx, extkit.Internal, SetInput{Name: name, Value: value})
	return err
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
	return s.Delete(ctx, extkit.Internal, Key{Name: name})
}

// List returns the values whose names start with prefix (every value when it's empty), sorted by name.
func List(app core.App, prefix string) ([]Entry, error) {
	s, ctx, err := provider(app)
	if err != nil {
		return nil, err
	}
	l, err := s.List(ctx, extkit.Internal, ListInput{Prefix: prefix})
	return l.Entries, err
}
