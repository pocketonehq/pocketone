package jsvm

import (
	"strings"
	"testing"
	"time"
)

// A hook that only makes calls that wait is stopped at TaskWall too: it runs so little JS that the interrupt handler
// alone never gets to look at the clock. Neither catch nor finally sees it, and the app's other JS isn't affected.
func TestWallLimitOnWaitingCalls(t *testing.T) {
	cfg := deadlockCfg()
	cfg.TaskWall = 300 * time.Millisecond
	cfg.WaitTimeout = 10 * time.Second
	_, vm, h := pbAppNoClose(t, cfg, `
		let seen = ""
		routerAdd("GET", "/loop", (e) => {
			try { for (let i = 0; i < 20; i++) sleep(100) } catch (_) { seen += "catch" } finally { seen += "finally" }
			seen += "after"
			return e.string(200, "done")
		})
		// the limit passes in a callback: the transaction rolls back, and the code after it doesn't run either
		routerAdd("GET", "/tx", (e) => {
			$app.runInTransaction((tx) => {
				tx.save(new Record(tx.findCollectionByNameOrId("demo2"), { title: "wall" }))
				for (let i = 0; i < 20; i++) sleep(100)
			})
			seen += "after tx"
			return e.string(200, "done")
		})
		routerAdd("GET", "/short", (e) => { sleep(100); return e.string(200, "short") })
		// next() doesn't count
		routerAdd("GET", "/slow", (e) => { sleep(200); return e.string(200, "slow") })
		routerUse((e) => { if (e.request.url.path != "/slow") return e.next(); sleep(200); e.next(); sleep(1); e.response.header().get("x") })
	`)
	for _, url := range []string{"/loop", "/tx"} {
		start := time.Now()
		ch := make(chan answer, 1)
		go func() { code, b := send(h, "GET", url, ""); ch <- answer{url, code, b} }()
		time.Sleep(50 * time.Millisecond)
		if code, b := send(h, "GET", "/short", ""); code != 200 || b != "short" {
			t.Fatalf("a request beside %s: %d %s", url, code, b)
		}
		a := <-ch
		if took := time.Since(start); a.code == 200 || took > time.Second {
			t.Errorf("%s: got %d %s after %s, want it stopped at %s", url, a.code, a.body, took, cfg.TaskWall)
		}
	}
	if code, b := send(h, "GET", "/slow", ""); code != 200 || b != "slow" {
		t.Errorf("time in next() counted: %d %s", code, b)
	}
	r, err := vm.RunString(`seen + $app.countRecords("demo2", $dbx.hashExp({ title: "wall" }))`)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Export(); got != "0" {
		t.Errorf("code ran past the limit, or the transaction was kept: %v", got)
	}
	err = vm.Eval(`for (let i = 0; i < 20; i++) sleep(100)`, "loop.js")
	if err == nil || !strings.Contains(err.Error(), "interrupted") {
		t.Errorf("got %v, want an interrupted error", err)
	}
}
