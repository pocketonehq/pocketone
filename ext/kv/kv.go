// Package kv is a PocketOne extension: the app's key-value store. It provides kv/v1 (named JSON values in
// PocketBase's _params, served to superusers at /api/_c/kv/v1) and gives page code $kv. Other extensions use the
// contract's helpers (kvv1.Get, kvv1.Set, ...), never this package.
package kv

import (
	"context"
	"encoding/json"
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
)

// Name is the extension's name.
const Name = "kv"

// Extension provides kv/v1 and $kv.
type Extension struct{}

var (
	_ extkit.Extension = (*Extension)(nil)
	_ extkit.JSBinder  = (*Extension)(nil)
	_ js.Typer         = (*Extension)(nil)
)

// New returns the extension.
func New() *Extension { return &Extension{} }

// Name implements [extkit.Extension].
func (*Extension) Name() string { return Name }

// Contracts implements [extkit.Declarer].
func (*Extension) Contracts() extkit.Contracts {
	return extkit.Contracts{Implements: extkit.IDs("kv/v1"), Defaults: extkit.IDs("kv/v1")}
}

// Register implements [extkit.Extension].
func (*Extension) Register(app core.App, _ extkit.Config) error {
	kvv1.Contract.ProvideDefault(app, store{app})
	return nil
}

// store is kv/v1 over the contract's helpers.
type store struct{ app core.App }

// public refuses a private name: only the app's Go code reaches those.
func public(name string) error {
	if kvv1.IsPrivate(name) {
		return kvv1.ErrPrivate
	}
	return nil
}

// publicList is kvv1.List without the private names.
func publicList(app core.App, prefix string) ([]kvv1.Entry, error) {
	if err := public(prefix); err != nil {
		return nil, err
	}
	entries, err := kvv1.List(app, prefix)
	if err != nil {
		return nil, err
	}
	out := entries[:0]
	for _, e := range entries {
		if !kvv1.IsPrivate(e.Name) {
			out = append(out, e)
		}
	}
	return out, nil
}

func (s store) List(ctx context.Context, _ extkit.Auth, in kvv1.ListInput) (kvv1.Listing, error) {
	entries, err := publicList(extkit.AppFor(ctx, s.app), in.Prefix)
	if err != nil {
		return kvv1.Listing{}, err
	}
	return kvv1.Listing{Entries: entries}, nil
}

func (s store) Get(ctx context.Context, _ extkit.Auth, in kvv1.Key) (kvv1.Entry, error) {
	if err := public(in.Name); err != nil {
		return kvv1.Entry{}, err
	}
	e, found, err := kvv1.Lookup(extkit.AppFor(ctx, s.app), in.Name)
	if err == nil && !found {
		err = kvv1.ErrNotFound
	}
	return e, err
}

func (s store) Set(ctx context.Context, _ extkit.Auth, in kvv1.SetInput) (kvv1.Entry, error) {
	if err := public(in.Name); err != nil {
		return kvv1.Entry{}, err
	}
	return kvv1.SetRaw(extkit.AppFor(ctx, s.app), in.Name, in.Value)
}

func (s store) Delete(ctx context.Context, _ extkit.Auth, in kvv1.Key) error {
	if err := public(in.Name); err != nil {
		return err
	}
	return kvv1.Delete(extkit.AppFor(ctx, s.app), in.Name)
}

// BindJS implements [extkit.JSBinder]: $kv in the app's page code and pb_hooks. Every call is local and sync (one
// SQLite read or write), so none needs an Async form. Like the wire API, it never reaches private names.
// Inside a transaction, a call is part of it.
func (*Extension) BindJS(app core.App, rt js.Runtime) {
	n := rt.NewObject()
	// get(name): the value's JSON, or "" when there is none
	_ = n.Set("get", js.Blocking{Funcs: func(ctx context.Context, name string) (string, error) {
		if err := public(name); err != nil {
			return "", jsErr("get", err)
		}
		e, found, err := kvv1.Lookup(extkit.AppFor(ctx, app), name)
		if err != nil || !found {
			return "", jsErr("get", err)
		}
		return string(e.Value), nil
	}})
	_ = n.Set("set", js.Blocking{Funcs: func(ctx context.Context, name, value string) error {
		if err := public(name); err != nil {
			return jsErr("set", err)
		}
		_, err := kvv1.SetRaw(extkit.AppFor(ctx, app), name, json.RawMessage(value))
		return jsErr("set", err)
	}})
	_ = n.Set("delete", js.Blocking{Funcs: func(ctx context.Context, name string) error {
		if err := public(name); err != nil {
			return jsErr("delete", err)
		}
		return jsErr("delete", kvv1.Delete(extkit.AppFor(ctx, app), name))
	}})
	_ = n.Set("list", js.Blocking{Funcs: func(ctx context.Context, prefix string) (string, error) {
		entries, err := publicList(extkit.AppFor(ctx, app), prefix)
		if err != nil {
			return "", jsErr("list", err)
		}
		b, err := json.Marshal(entries)
		return string(b), err
	}})
	if err := rt.Set(nativeGlobal, n); err != nil {
		panic(fmt.Errorf("kv: bind JS: %w", err))
	}
	if _, err := rt.Eval(jsPrelude, "ext/kv"); err != nil {
		panic(fmt.Errorf("kv: bind JS: %w", err))
	}
}

func jsErr(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("$kv.%s: %w", op, err)
}

const nativeGlobal = "__pocketone_kv"

// jsPrelude builds $kv over the Go functions, which it takes off the global scope: values cross as JSON text.
const jsPrelude = `(() => {
  const n = globalThis.__pocketone_kv;
  delete globalThis.__pocketone_kv;
  const name = (op, s) => {
    if (typeof s !== "string") throw new TypeError("$kv." + op + ": the name must be a string");
    return s;
  };
  globalThis.$kv = Object.freeze({
    get: (k) => {
      const raw = n.get(name("get", k));
      return raw === "" ? null : JSON.parse(raw);
    },
    set: (k, value) => {
      const raw = JSON.stringify(value);
      if (raw === undefined) throw new TypeError("$kv.set: the value can't be stored as JSON");
      n.set(name("set", k), raw);
    },
    delete: (k) => { n.delete(name("delete", k)); },
    list: (prefix) => JSON.parse(n.list(prefix ?? "")),
  });
})()`

// TypeScript implements jsvm's Typer: $kv's declarations, added to the app's types.d.ts.
func (*Extension) TypeScript() string { return typeScript }

const typeScript = `/**
 * One value in the app's key-value store.
 * @go kvv1.Entry
 */
type KvEntry = {
  /** Its name. */
  name: string
  /** The value, parsed from its JSON. */
  value: any
  /** When it was first stored (ISO 8601, UTC). */
  created: string
  /** When it last changed (ISO 8601, UTC). */
  updated: string
}

/**
 * The app's key-value store (ext/kv, the kv/v1 contract): named JSON values kept without a collection or a migration,
 * in PocketBase's _params, so they ride along in backups. Names are 1 to 128 characters: letters, digits and
 * _ - . : / , starting with a letter or digit; start yours with a prefix of your own ("myapp/settings"). Values are any
 * JSON up to 1 MiB. Every call is local and sync. Inside a transaction (a $app.runInTransaction callback, a hook that
 * runs in one) a call is part of it: it reads what the transaction wrote, and a rollback undoes it.
 */
declare var $kv: {
  /**
   * The value stored under a name, parsed from its JSON.
   * @param name - the value's name, such as "myapp/settings"
   * @returns the value, or null when the name has none
   * @example
   * const settings = $kv.get("myapp/settings") ?? { theme: "light" }
   * @go kvv1.Get
   */
  get(name: string): any
  /**
   * Stores a value under a name, replacing any value it had.
   * @param name - the value's name, such as "myapp/settings"
   * @param value - anything JSON.stringify takes, up to 1 MiB as JSON
   * @example
   * $kv.set("myapp/settings", { theme: "dark", lastRun: new Date().toISOString() })
   * @example
   * $app.runInTransaction((txApp) => {
   *   txApp.save(record)
   *   $kv.set("myapp/last", record.id) // undone if the transaction fails
   * })
   * @go kvv1.Set
   */
  set(name: string, value: any): void
  /**
   * Removes a name's value. Removing a name with no value isn't an error.
   * @param name - the value's name
   * @example
   * $kv.delete("myapp/settings")
   * @go kvv1.Delete
   */
  delete(name: string): void
  /**
   * The values whose names start with a prefix, sorted by name.
   * @param prefix - the start every name shares, such as "myapp/"; omit it for every value
   * @example
   * for (const e of $kv.list("myapp/")) console.log(e.name, e.updated)
   * @go kvv1.List
   */
  list(prefix?: string): KvEntry[]
}
`
