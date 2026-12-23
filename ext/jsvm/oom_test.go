package jsvm

import (
	"testing"
	"time"
)

// hogJS fills the VM's memory with objects that refer to each other: only the cycle collector can free them.
const hogJS = `
function hog() { const all = []; for (;;) { const a = { all, n: Math.random() }; all.push(a) } }
routerAdd("GET", "/hi", (e) => e.json(200, { hi: [1, 2, 3].map((x) => ({ x })) }))
`

const nestedJS = `
onRecordCreate((e) => hog(), "demo2")
routerAdd("GET", "/hog", (e) => {
	const r = new Record($app.findCollectionByNameOrId("demo2"))
	r.set("title", "hog")
	try { $app.save(r) } catch (_) {}
	const s = []
	for (let i = 0; i < 1000; i++) s.push({ i })
	return e.json(200, s.length)
})`

// oomCfg has little memory and much time, so that the race detector's slow JS runs out of memory, not of time.
func oomCfg(pump bool) VMConfig {
	return VMConfig{MemoryLimit: 8 << 20, TaskBudget: time.Minute, TaskWall: time.Minute, WaitTimeout: time.Minute,
		AwaitLimit: time.Minute, Blocking: PBBlocking, Shared: PBShared, PumpSyncCalls: pump}
}

// An app's JS works again after a call ran out of memory, however that call ran.
func TestRecoversFromOOM(t *testing.T) {
	for _, c := range []struct {
		name, js string
		code     int // what the call that runs out answers; 0 = either (JS that catches the error goes on with a full heap)
	}{
		{"sync", `routerAdd("GET", "/hog", (e) => hog())`, 400},
		{"async", `routerAdd("GET", "/hog", async (e) => hog())`, 400},
		{"after an await", `routerAdd("GET", "/hog", async (e) => { await sleep.async(1); hog() })`, 400},
		{"caught", `routerAdd("GET", "/hog", (e) => { try { hog() } catch (_) {} return e.string(200, "ok") })`, 0},
		// the hook runs nested in the route's call, which goes on after it
		{"nested hook", nestedJS, 200},
		{"nested hook, inline", nestedJS, 200},
		{"timer", `routerAdd("GET", "/hog", async (e) => { setTimeout(hog, 1); await sleep.async(100); return e.string(200, "ok") })`, 200},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, vm, h := pbApp(t, oomCfg(c.name != "nested hook, inline"), hogJS+c.js)
			for range 2 {
				if code, body := get(t, h, "GET", "/hog"); c.code != 0 && code != c.code {
					t.Errorf("/hog: %d %s, want %d", code, body, c.code)
				}
				for range 3 {
					if code, body := get(t, h, "GET", "/hi"); code != 200 {
						t.Fatalf("/hi after /hog: %d %s (JS heap %d KB)", code, body, vm.Stats().JSBytes>>10)
					}
				}
			}
			if kb := vm.Stats().JSBytes >> 10; kb > 2<<10 {
				t.Errorf("JS heap is %d KB after recovering", kb)
			}
		})
	}
}

// Go objects that only unreachable JS objects hold are freed when the memory limit refuses another one.
func TestRecoversFromOOMGoObjects(t *testing.T) {
	_, _, h := pbApp(t, oomCfg(true), `
		routerAdd("GET", "/hog", (e) => {
			const all = []
			for (;;) all.push({ all, b: toBytes("x".repeat(1 << 20)) })
		})
		routerAdd("GET", "/bytes", (e) => e.json(200, toBytes("x".repeat(1 << 20)).length))`)
	if code, _ := get(t, h, "GET", "/hog"); code != 400 {
		t.Fatalf("/hog: %d, want 400", code)
	}
	for range 3 {
		if code, body := get(t, h, "GET", "/bytes"); code != 200 {
			t.Fatalf("/bytes after /hog: %d %s", code, body)
		}
	}
}

// An app whose live data nearly fills its memory, with a hook that runs out of it on every call, collects now and
// then, not on every call.
func TestOOMCollectionsRest(t *testing.T) {
	vm := newVM(t, VMConfig{MemoryLimit: 32 << 20})
	if err := vm.Eval(`
		const live = []
		for (let i = 0; i < 150000; i++) live.push({ live, i })
		function big() { "x".repeat(40 << 20) + "y" }`, "live.js"); err != nil {
		t.Fatal(err)
	}
	before, start := vm.statGCs.Load(), time.Now()
	const calls = 2000
	failed := 0
	for range calls {
		if vm.Eval(`big()`, "big.js") != nil {
			failed++
		}
	}
	took, gcs := time.Since(start), vm.statGCs.Load()-before
	t.Logf("%d of %d calls failed in %s, %d collections, JS heap %d KB", failed, calls, took, gcs, vm.Stats().JSBytes>>10)
	if failed != calls {
		t.Errorf("%d of %d calls ran out of memory, want all", failed, calls)
	}
	if gcs > calls/10 {
		t.Errorf("%d collections in %d calls", gcs, calls)
	}
}
