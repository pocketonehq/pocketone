package extkit

import (
	"context"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type txKey struct{}

// InTx reports whether app is part of a transaction on the app's main database. [core.App.IsTransactional] is also true
// in a transaction on the logs database alone, where writes to the main one go on as usual.
func InTx(app core.App) bool {
	db := app.NonconcurrentDB()
	if db == nil {
		return false
	}
	_, ok := db.Unwrap().(*dbx.Tx)
	return ok
}

// WithTx returns ctx for a call that's part of app's transaction, if app is in one (see [InTx]), and otherwise part of
// none, whatever ctx carried.
//
// The JS engine does this for every Go function it hands a context to, so an extension's JS API is part of the
// transaction its caller runs in. Go code that calls a contract does it itself.
func WithTx(ctx context.Context, app core.App) context.Context {
	if app != nil && InTx(app) {
		return context.WithValue(ctx, txKey{}, app)
	}
	if ctx.Value(txKey{}) != nil {
		return context.WithValue(ctx, txKey{}, nil)
	}
	return ctx
}

// AppFor is the app to read and write with in a call made with ctx: the app of the transaction the call is part of
// ([WithTx]), else app itself. It's good for the length of the call; background work uses app.
func AppFor(ctx context.Context, app core.App) core.App {
	tx, ok := ctx.Value(txKey{}).(core.App)
	if !ok || InTx(app) || tx.Store() != app.Store() { // on a multisite host, ctx may come from another app
		return app
	}
	return tx
}
