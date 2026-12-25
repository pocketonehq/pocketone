package jsvm

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	kvv1 "pocketone.dev/ext/contracts/kv/v1"
)

// localStorage (std/internal/storage.js): text in the app's key-value store, whatever provides kv/v1.

// localPrefix starts the names of localStorage's items in the store, which the app's settings and extensions share.
const localPrefix = "localStorage/"

type localResult struct {
	Value         string // an item's text, or the keys as JSON
	Found         bool
	Code, Message string
}

func init() {
	stdNatives["localStorage"] = func(c *call) (any, error) { // (op, key, text)
		op, key, text := c.str(0), c.str(1), c.str(2)
		app := c.vm.currentTx() // its transaction's, inside one
		if app == nil {
			app = c.vm.App
		}
		if app == nil || !app.IsBootstrapped() {
			return &localResult{Code: "not_ready", Message: "localStorage: the app's database isn't open yet. Use localStorage in a hook, a route or a job"}, nil
		}
		r := &localResult{}
		// the store may wait for the database, and what holds that may be waiting to run its JS
		_, err := c.vm.aside(false, func() []reflect.Value {
			if err := localOp(app, op, key, text, r); err != nil {
				r.Code, r.Message = "failed", "localStorage: "+err.Error()
				switch {
				case errors.Is(err, kvv1.ErrNoProvider):
					r.Code = "no_store"
					r.Message = "localStorage keeps its items in the app's key-value store, and this app has none: nothing provides kv/v1"
				case errors.Is(err, kvv1.ErrTooLarge):
					r.Code = "too_large"
				}
			}
			return nil
		})
		return r, err
	}
}

func localOp(app core.App, op, key, text string, r *localResult) (err error) {
	switch op {
	case "get":
		r.Value, r.Found, err = kvv1.GetString(app, localPrefix+key)
		return err
	case "set":
		return kvv1.SetString(app, localPrefix+key, text)
	case "delete":
		return kvv1.Delete(app, localPrefix+key)
	}
	entries, err := kvv1.List(app, localPrefix)
	if err != nil {
		return err
	}
	if op == "clear" {
		for _, e := range entries {
			if err := kvv1.Delete(app, e.Name); err != nil {
				return err
			}
		}
		return nil
	}
	keys := make([]string, len(entries))
	for i, e := range entries {
		keys[i] = strings.TrimPrefix(e.Name, localPrefix)
	}
	b, err := json.Marshal(keys)
	r.Value = string(b)
	return err
}
