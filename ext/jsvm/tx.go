package jsvm

import (
	"context"
	"fmt"
	"reflect"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// The transaction the running JS is part of: a hook's, a migration's or a runInTransaction callback's, also after an
// await. Go functions that JS calls get it in their context (extkit.AppFor), so extensions' JS APIs are part of it. $app
// stays what PocketBase makes it: in a runInTransaction callback it's the app outside the transaction.

// currentTx is the app of the transaction the running JS is part of, nil when it's in none.
func (vm *VM) currentTx() core.App {
	for a := vm.app.live(); a != nil; a = a.outer.live() {
		if a.app != nil && extkit.InTx(a.app) {
			return a.app
		}
	}
	return nil
}

// txCtx is ctx for a Go call from the running JS.
func (vm *VM) txCtx(ctx context.Context) context.Context { return extkit.WithTx(ctx, vm.currentTx()) }

// inTx runs f, a call from Go with args, as part of the transaction whose app is among them (runInTransaction's
// callback), if any. Go code that a waiting JS call runs calls f as part of that call. ended says that f's transaction is
// over.
func (vm *VM) inTx(args []reflect.Value, f func()) (ended func()) {
	ended = func() {}
	from := vm.app
	if from == nil && vm.top.below != nil {
		from = vm.top.below.appOf
	}
	vm.inApp(from, func() {
		for _, v := range args {
			if !v.IsValid() || !v.CanInterface() {
				continue
			}
			if app, ok := v.Interface().(core.App); ok && extkit.InTx(app) {
				a := &handlerApp{v: vm.currentApp(), app: app, outer: vm.app.hold(), refs: 1}
				defer vm.release(a)
				ended = func() { a.over.Store(true) }
				vm.inApp(a, f)
				return
			}
		}
		f()
	})
	return ended
}

// mainWrites are the app methods that wait for the main database's one write connection, which a transaction holds until
// it ends.
var mainWrites = map[string]bool{
	"save": true, "saveNoValidate": true, "delete": true, "runInTransaction": true, "truncateCollection": true,
	"importCollections": true, "importCollectionsByMarshaledJSON": true, "syncRecordTableSchema": true,
	"saveView": true, "deleteView": true, "deleteTable": true,
}

// outsideTx is the check before a plain call of recv's method key: an error for a write through an app outside the
// transaction the calling JS is part of. The write would wait for the transaction, and the transaction for the caller.
// nil when the method needs no check.
func (vm *VM) outsideTx(recv reflect.Value, key string) func() error {
	if !mainWrites[key] || !recv.CanInterface() {
		return nil
	}
	app, ok := recv.Interface().(core.App)
	if !ok {
		return nil
	}
	return func() error {
		tx := vm.currentTx()
		if tx == nil || tx.Store() != app.Store() || extkit.InTx(app) {
			return nil
		}
		return fmt.Errorf("%s: this app is outside the transaction this code runs in, so the call would wait for it forever; "+
			"call the transaction's app instead (txApp.%[1]s in $app.runInTransaction((txApp) => ...), e.app in a hook)", key)
	}
}
