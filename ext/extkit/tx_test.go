package extkit

import (
	"context"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func TestAppFor(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	other, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer other.Cleanup()

	bg := context.Background()
	if WithTx(bg, app) != bg || AppFor(bg, app) != core.App(app) {
		t.Fatal("no transaction: ctx and app must stay as they are")
	}
	err = app.RunInTransaction(func(tx core.App) error {
		ctx := WithTx(bg, tx)
		if AppFor(ctx, app) != tx {
			t.Error("not the transaction's app")
		}
		if AppFor(ctx, tx) != tx {
			t.Error("a transaction's app must stay as it is")
		}
		if AppFor(ctx, other) != core.App(other) {
			t.Error("another app's transaction was used")
		}
		if AppFor(WithTx(ctx, app), app) != core.App(app) {
			t.Error("WithTx with an app outside the transaction must leave it")
		}
		return tx.AuxRunInTransaction(func(both core.App) error {
			if !InTx(both) {
				t.Error("a logs transaction inside a main one is in the main one")
			}
			return nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.AuxRunInTransaction(func(aux core.App) error {
		if InTx(aux) || AppFor(WithTx(bg, aux), app) != core.App(app) {
			t.Error("a logs transaction isn't one on the main database")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
