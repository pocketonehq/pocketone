package llm

import (
	"context"
	"sync"
	"testing"
	"time"

	"pocketone.dev/ext/contracts/types/llm/call/v1"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	llmc "pocketone.dev/ext/contracts/llm"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/kv"
)

func ledgerApp(t *testing.T) (core.App, *router) {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if _, err := extkit.Setup(app, []extkit.Extension{kv.New(), New()}, nil, nil); err != nil {
		t.Fatal(err)
	}
	return app, &router{app: app}
}

func TestPruneLedger(t *testing.T) {
	app, r := ledgerApp(t)
	for i := 0; i < 2; i++ {
		r.record(context.Background(), &call{kind: "text", model: "p/m"}, llmcalltypesv1.Usage{CostMicroUSD: 10}, "")
	}
	rows, _ := app.FindAllRecords(LedgerCollection)
	old := time.Now().Add(-ledgerKeep - 24*time.Hour).UTC().Format("2006-01-02 15:04:05.000Z")
	if _, err := app.DB().NewQuery("UPDATE {{_llm_calls}} SET [[created]] = {:old} WHERE id = {:id}").
		Bind(dbx.Params{"old": old, "id": rows[0].Id}).Execute(); err != nil {
		t.Fatal(err)
	}
	if err := pruneLedger(app); err != nil {
		t.Fatal(err)
	}
	left, _ := app.FindAllRecords(LedgerCollection)
	if len(left) != 1 || left[0].Id != rows[1].Id {
		t.Fatalf("after prune: %d rows", len(left))
	}
}

// TestSettleJob: a job's row, written at create with no cost, gets the cost once get sees the job done; a row with a
// cost already, or no row at all, is left alone.
func TestSettleJob(t *testing.T) {
	app, r := ledgerApp(t)
	ctx := context.Background()
	r.record(ctx, &call{kind: "video", model: "vultr/vid-1", job: "vultr:abc"}, llmcalltypesv1.Usage{}, "")

	running := llmcalltypesv1.Job{ID: "vultr:abc", Status: llmcalltypesv1.JobRunning, Usage: llmcalltypesv1.Usage{CostMicroUSD: 500000}}
	r.settleJob(ctx, target{}, "vultr:abc", &running)
	rec, err := app.FindFirstRecordByFilter(LedgerCollection, "job = 'vultr:abc'")
	if err != nil || rec.GetInt("cost") != 0 {
		t.Fatalf("a running job settled: %v %v", rec, err)
	}

	done := llmcalltypesv1.Job{ID: "vultr:abc", Status: llmcalltypesv1.JobDone, Usage: llmcalltypesv1.Usage{CostMicroUSD: 500000, Seconds: 8}}
	r.settleJob(ctx, target{}, "vultr:abc", &done)
	rec, _ = app.FindFirstRecordByFilter(LedgerCollection, "job = 'vultr:abc'")
	if rec.GetInt("cost") != 500000 || rec.GetFloat("seconds") != 8 {
		t.Fatalf("done job's row: cost %d, seconds %v", rec.GetInt("cost"), rec.GetFloat("seconds"))
	}

	again := llmcalltypesv1.Job{ID: "vultr:abc", Status: llmcalltypesv1.JobDone, Usage: llmcalltypesv1.Usage{CostMicroUSD: 999}}
	r.settleJob(ctx, target{}, "vultr:abc", &again)
	rec, _ = app.FindFirstRecordByFilter(LedgerCollection, "job = 'vultr:abc'")
	if rec.GetInt("cost") != 500000 {
		t.Fatalf("a settled row changed: %d", rec.GetInt("cost"))
	}

	none := llmcalltypesv1.Job{ID: "vultr:zzz", Status: llmcalltypesv1.JobDone, Usage: llmcalltypesv1.Usage{CostMicroUSD: 1}}
	r.settleJob(ctx, target{}, "vultr:zzz", &none) // no row: nothing happens, nothing panics
	if rows, _ := app.FindAllRecords(LedgerCollection); len(rows) != 1 {
		t.Fatalf("rows: %d", len(rows))
	}
}

// Concurrent gets of one finished job settle its row once: OnCallDone (which debits credits) fires once, not once per
// get that read the row before another saved it.
func TestSettleJobOnce(t *testing.T) {
	app, r := ledgerApp(t)
	ctx := context.Background()
	var mu sync.Mutex
	dones := 0
	llmc.OnCallDone(app).BindFunc(func(e *llmc.CallDoneEvent) error {
		if e.Job == "vultr:race" {
			mu.Lock()
			dones++
			mu.Unlock()
		}
		return e.Next()
	})
	r.record(ctx, &call{kind: "video", model: "vultr/vid-1", job: "vultr:race"}, llmcalltypesv1.Usage{}, "")

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			j := llmcalltypesv1.Job{ID: "vultr:race", Status: llmcalltypesv1.JobDone, Usage: llmcalltypesv1.Usage{CostMicroUSD: 500000}}
			<-start
			r.settleJob(ctx, target{}, "vultr:race", &j)
		}()
	}
	close(start)
	wg.Wait()
	if dones != 1 {
		t.Fatalf("OnCallDone fired %d times for one job", dones)
	}
	rec, _ := app.FindFirstRecordByFilter(LedgerCollection, "job = 'vultr:race'")
	if rec.GetInt("cost") != 500000 {
		t.Fatalf("cost %d", rec.GetInt("cost"))
	}
}
