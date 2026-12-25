package jsvm

import (
	"context"
	"errors"
	"testing"
	"time"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/extkit/js"
)

// Go functions get the caller's transaction in their context, plain and .async, and a function Go calls back in a hook
// has the hook's $app.
func TestCallsJoinTransactions(t *testing.T) {
	app, vm, _ := pbApp(t, VMConfig{}, `
		let seen = []
		onRecordCreateExecute((e) => {
			callMe(() => { seen.push("hook " + $app.isTransactional() + inTx()) })
			e.app.runInTransaction(() => { seen.push("hook's callback " + $app.isTransactional() + inTx()) })
			e.next()
		}, "demo2")
	`)
	async := make(chan string, 1)
	if err := vm.Run(func(rt js.Runtime) error {
		return errors.Join(
			rt.Set("callMe", js.Blocking{Funcs: func(f func() error) error { return f() }}),
			rt.Set("report", func(s string) { async <- s }),
			rt.Set("inTx", func(ctx context.Context) bool { return extkit.InTx(extkit.AppFor(ctx, app)) }),
		)
	}); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`
		$app.runInTransaction((tx) => tx.save(new Record(tx.findCollectionByNameOrId("demo2"), { title: "joined" })))
		seen.push("outside " + inTx())
		$app.runInTransaction((tx) => { seen.push("callback " + $app.isTransactional() + inTx()) })
		seen.push("after " + inTx())
		const got = seen.join()
		const want = "hook truetrue,hook's callback truetrue,outside false,callback falsetrue,after false"
		if (got !== want) throw new Error(got)
	`, "x.js"); err != nil {
		t.Fatal(err)
	}
	if err := vm.Eval(`(async () => {
		const got = []
		await $app.runInTransaction.async(async () => {
			got.push(await inTx.async())
			await sleep.async(2)
			got.push(await inTx.async(), inTx())
		})
		got.push(await inTx.async())
		report(got.join())
	})().catch((err) => report(String(err)))`, "y.js"); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-async:
		if got != "true,true,true,false" {
			t.Fatal(got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("hung")
	}
}

// Every name the check looks for is a method of the app.
func TestMainWritesExist(t *testing.T) {
	_, vm, _ := pbApp(t, VMConfig{}, ``)
	for name := range mainWrites {
		if err := vm.Eval(`if (typeof $app["`+name+`"] !== "function") throw new Error("no such method")`, name+".js"); err != nil {
			t.Error(err)
		}
	}
}
