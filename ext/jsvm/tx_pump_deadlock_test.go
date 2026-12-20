package jsvm

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// The customer's hook (pocketbrain case 2026-12-19): a sync runInTransaction from a route, plus a plain sync save.
const syncTxHooksJS = `
routerAdd("POST", "/tx", (e) => {
	e.requestInfo()
	$app.runInTransaction((tx) => {
		tx.save(new Record(tx.findCollectionByNameOrId("demo2"), { title: "tx" + Math.random() }))
	})
	return e.json(200, {})
})
routerAdd("POST", "/save", (e) => {
	$app.save(new Record($app.findCollectionByNameOrId("demo2"), { title: "saved" + Math.random() }))
	return e.json(200, {})
})
`

// TestSyncTxPumpDeadlock: concurrent requests that call the sync $app.runInTransaction lock up the app's loop.
//
// Before the fix: with PumpSyncCalls (on in every app, jsvm.go), a blocking Go call made from sync JS runs on its own goroutine while
// the loop serves other tasks nested on the same stack (VM.pumped). runInTransaction is such a call, and so is every
// tx.* call its callback makes (PBBlocking: anything on an app). So request A's transaction holds SQLite's single
// write connection while its callback runs on the loop inside a pumped tx.save; that pump picks up request B, whose
// pumped runInTransaction (or $app.save) waits on the write connection. B's frame is above A's on the loop's stack:
// A's callback can't return until B's frame pops, and B's can't pop until A commits. Nothing breaks the cycle until
// the transaction goroutine's VM.Do gives up after WaitTimeout ("asyncvm: timed out waiting for JS", rolling A back).
//
// The fix: runInTransaction is exclusive (PBExclusive), so its callback runs with no pumping and nothing stacks above
// it. PocketBase (goja, a VM per request) runs these 20k+ times in 10 s with no error.
func TestSyncTxPumpDeadlock(t *testing.T) {
	for _, c := range []struct {
		mix   []string
		depth int // MaxPumpDepth; 0 = default
	}{
		{[]string{"/tx", "/tx", "/tx", "/tx"}, 0}, // 4 clients on /tx
		{[]string{"/tx", "/save"}, 0},             // /tx while another client saves
		// past MaxPumpDepth an exclusive call still pumps, serving only exclusive callbacks: blocking the loop
		// there would wait for a transaction whose callback needs the loop
		{[]string{"/tx", "/tx", "/tx", "/tx"}, 1},
	} {
		mix := c.mix
		t.Run(fmt.Sprint(mix, " depth ", c.depth), func(t *testing.T) {
			// Production settings for pumping (jsvm.go); a short WaitTimeout so a stuck loop frees itself quickly.
			cfg := VMConfig{WaitTimeout: 3 * time.Second, PumpSyncCalls: true, Blocking: PBBlocking, Exclusive: PBExclusive,
				MaxPumpDepth: c.depth}
			_, _, h := pbAppNoClose(t, cfg, syncTxHooksJS)
			const perClient = 50
			type result struct {
				path string
				i    int
				code int
				body string
			}
			results := make(chan result, len(mix)*perClient)
			var wg sync.WaitGroup
			for _, path := range mix {
				wg.Add(1)
				go func(path string) {
					defer wg.Done()
					for i := 0; i < perClient; i++ {
						c, b := get(t, h, "POST", path)
						results <- result{path, i, c, b}
						if c != 200 {
							return
						}
					}
				}(path)
			}
			finished := make(chan struct{})
			go func() { wg.Wait(); close(finished) }()
			select {
			case <-finished:
			case <-time.After(10 * time.Second):
				t.Fatalf("deadlock: %d of %d requests answered after 10s", len(results), len(mix)*perClient)
			}
			close(results)
			ok := 0
			for r := range results {
				if r.code != 200 {
					t.Errorf("%s #%d: %d %s", r.path, r.i, r.code, r.body)
					continue
				}
				ok++
			}
			t.Logf("%d requests answered 200", ok)
		})
	}
}
