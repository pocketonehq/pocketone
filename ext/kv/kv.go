// Package kv is a PocketOne extension: the app's key-value store. It provides kv/v1 (named strings in PocketBase's
// _params) and gives page code $kv. Only code in the app reaches it. Other extensions read and write through the
// contract (kvv1.GetObject, kvv1.SetObject, ...), never this package.
package kv

import (
	"context"
	"encoding/json"
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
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
	_ extkit.Migrator  = (*Extension)(nil)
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
func (x *Extension) Register(app core.App, _ extkit.Config) error {
	kvv1.Contract.ProvideDefault(app, store{app})
	// extkit runs migrations only for a set (Setup), and after some of the app's own bootstrap hooks. Values must have
	// their names before anything reads them, in every app, so the store migrates itself, before other hooks.
	migrate := func(app core.App) error {
		_, err := extkit.MigrateUp(app, Name, x.Migrations())
		return err
	}
	if app.IsBootstrapped() {
		return migrate(app)
	}
	app.OnBootstrap().Bind(&hook.Handler[*core.BootstrapEvent]{
		Id:       "__kvMigrations__",
		Priority: 1000, // innermost: its part after Next runs first
		Func: func(e *core.BootstrapEvent) error {
			if err := e.Next(); err != nil {
				return err
			}
			return migrate(e.App)
		},
	})
	return nil
}

// BindJS implements [extkit.JSBinder]: $kv in the app's page code and pb_hooks, over whatever provides kv/v1. Every
// call is local and sync (one SQLite read or write), so none needs an Async form. Inside a transaction, a call is part of it.
func (*Extension) BindJS(app core.App, rt js.Runtime) {
	n := rt.NewObject()
	// get(name): the value's text, or null when there is none
	_ = n.Set("get", js.Blocking{Funcs: func(ctx context.Context, name string) (any, error) {
		v, found, err := kvv1.GetString(extkit.AppFor(ctx, app), name)
		if err != nil || !found {
			return nil, jsErr("get", err)
		}
		return v, nil
	}})
	_ = n.Set("set", js.Blocking{Funcs: func(ctx context.Context, name, value string) error {
		return jsErr("set", kvv1.SetString(extkit.AppFor(ctx, app), name, value))
	}})
	_ = n.Set("delete", js.Blocking{Funcs: func(ctx context.Context, name string) error {
		return jsErr("delete", kvv1.Delete(extkit.AppFor(ctx, app), name))
	}})
	_ = n.Set("list", js.Blocking{Funcs: func(ctx context.Context, prefix string) (string, error) {
		entries, err := kvv1.List(extkit.AppFor(ctx, app), prefix)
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

// jsPrelude builds $kv over the Go functions, which it takes off the global scope. Values are stored as JSON text; text
// that isn't JSON (another writer's plain string) reads as that string.
const jsPrelude = `(() => {
  const n = globalThis.__pocketone_kv;
  delete globalThis.__pocketone_kv;
  const name = (op, s) => {
    if (typeof s !== "string") throw new TypeError("$kv." + op + ": the name must be a string");
    return s;
  };
  const parse = (text) => {
    try { return JSON.parse(text); } catch { return text; }
  };
  globalThis.$kv = Object.freeze({
    get: (k) => {
      const text = n.get(name("get", k));
      return text == null ? null : parse(text);
    },
    set: (k, value) => {
      const raw = JSON.stringify(value);
      if (raw === undefined) throw new TypeError("$kv.set: the value can't be stored as JSON");
      n.set(name("set", k), raw);
    },
    delete: (k) => { n.delete(name("delete", k)); },
    list: (prefix) => JSON.parse(n.list(prefix ?? "")).map((e) => ({ ...e, value: parse(e.value) })),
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
 * in PocketBase's _params, so they ride along in backups. The store is shared with the app's extensions:
 * start your names with a prefix of your own ("myapp/settings"). Values are any JSON up to
 * 1 MiB. Every call is local and sync. Inside a transaction (a $app.runInTransaction callback, a hook that runs in one) a
 * call is part of it: it reads what the transaction wrote, and a rollback undoes it.
 */
declare var $kv: {
  /**
   * The value stored under a name, parsed from its JSON.
   * @param name - the value's name, such as "myapp/settings"
   * @returns the value, or null when the name has none
   * @example
   * const settings = $kv.get("myapp/settings") ?? { theme: "light" }
   * @go kvv1.GetObject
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
   * @go kvv1.SetObject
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
  /**
   * The store as a browser's localStorage: strings under keys, kept as the values named "localStorage/<key>". For a
   * package that expects the global one, set it at the top of a hook file: globalThis.localStorage = $kv.localStorage.
   * Everyone who uses the app shares it, so never keep one visitor's data in it.
   * @example
   * $kv.localStorage.setItem("theme", "dark")
   * const theme = $kv.localStorage.getItem("theme") // null when there is none
   */
  readonly localStorage: Storage
}

/** Text kept under keys, as a browser's localStorage. */
interface Storage {
  readonly length: number
  key(index: number): string | null
  getItem(key: string): string | null
  setItem(key: string, value: string): void
  removeItem(key: string): void
  clear(): void
  [key: string]: any
}
`
