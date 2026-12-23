package jsvm

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	lib "pocketone.dev/quickjs"
)

// The states a call, a timer, the cpu clock and a module go through, where one of them waits while others go on.

// A request isn't finished while a timer callback of it is running, even one that waits in a Go call.
func TestAnswerWaitsForTimerCallback(t *testing.T) {
	for name, js := range map[string]string{
		"timeout":                `setTimeout(() => { note("starts"); gate("g"); note("ends") }, 1)`,
		"interval":               `setInterval(() => { note("starts"); gate("g"); note("ends") }, 1)`,
		"cleared while it runs":  `const id = setInterval(() => { note("starts"); gate("g"); note("ends") }, 1); setTimeout(() => clearInterval(id), 20)`,
		"cleared by its own run": `const id = setInterval(() => { note("starts"); clearInterval(id); gate("g"); note("ends") }, 1)`,
	} {
		t.Run(name, func(t *testing.T) {
			vm, g, h := gatedApp(t, VMConfig{}, `routerAdd("GET", "/t", async (e) => { `+js+`; await sleep.async(40); return e.string(200, "ok") })`)
			v := visitURL(h, "/t")
			waitFor(t, "the callback", logIs(h, "starts"))
			select {
			case <-v.done:
				t.Fatal("the request finished while its callback was running")
			case <-time.After(100 * time.Millisecond):
			}
			g.open("g")
			v.want(t, "ok")
			if !logIs(h, "starts,ends")() {
				t.Fatal("the callback didn't end, or ran again")
			}
			if err := vm.Do(func() {
				if len(vm.timers) != 0 {
					t.Errorf("%d timers are left", len(vm.timers))
				}
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A callback that never ends holds its request up for WaitTimeout, no longer.
func TestAnswerWaitsNoLongerThanWaitTimeout(t *testing.T) {
	_, g, h := gatedApp(t, VMConfig{WaitTimeout: 300 * time.Millisecond}, `
		routerAdd("GET", "/t", async (e) => { setTimeout(() => gate("g"), 1); await sleep.async(30); return e.string(200, "ok") })`)
	start := time.Now()
	visitURL(h, "/t").want(t, "ok")
	if d := time.Since(start); d < 300*time.Millisecond {
		t.Fatalf("answered after %s", d)
	}
	g.open("g")
}

// Work a handler left behind can't set a timer once the request is answered: its callback would write to a finished
// response.
func TestTimerAfterTheAnswer(t *testing.T) {
	_, g, h := gatedApp(t, VMConfig{}, `routerAdd("GET", "/t", (e) => {
		(async () => { await gate.async("g"); try { setTimeout(() => note("ran"), 1) } catch (err) { note(err.message) } })()
		return e.string(200, "ok") })`)
	visitURL(h, "/t").want(t, "ok")
	g.open("g")
	const want = "setTimeout: the request this code served has already been answered"
	waitFor(t, "the timer refused", logIs(h, want))
	time.Sleep(20 * time.Millisecond)
	if !logIs(h, want)() {
		t.Fatal("the callback ran")
	}
}

// A handler whose client left can't start the rest of the request any more: next() throws, so its cleanup runs and
// the route doesn't.
func TestNextAfterTheClientLeft(t *testing.T) {
	for _, next := range []string{"await e.next.async()", "e.next(); await sleep.async(1)"} {
		t.Run(next, func(t *testing.T) {
			_, g, h := gatedApp(t, VMConfig{}, `
				routerAdd("GET", "/n", (e) => { note("route"); return e.string(200, "ok") }, async (e) => {
					await sleep.async(1); note("open"); gate("g")
					try { `+next+` } catch (err) { note(String(err).includes("given up")) } finally { note("close") }
				})`)
			v := visitURL(h, "/n")
			waitFor(t, "open", logIs(h, "open"))
			v.leave()
			<-v.done
			g.open("g")
			waitFor(t, "close", logIs(h, "open,true,close"))
		})
	}
}

// Whenever the client leaves, the route runs exactly when the middleware around it runs to its end.
func TestNextIsAllOrNothing(t *testing.T) {
	vm, _, h := gatedApp(t, VMConfig{}, `
		const seen = {}
		routerAdd("GET", "/{id}", (e) => { seen[e.request.pathValue("id")] = "route"; sleep(1); return e.string(200, "ok") }, async (e) => {
			await sleep.async(1); sleep(1); await e.next.async(); await sleep.async(1); seen[e.request.pathValue("id")] += " close"
		})`)
	var wg sync.WaitGroup
	for i := range 400 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v := visitURL(h, fmt.Sprintf("/%d", i))
			time.Sleep(time.Duration(rand.IntN(1000<<rand.IntN(10))) * time.Microsecond) // up to 1 ms ... 0.5 s
			v.leave()
			<-v.done
		}()
	}
	wg.Wait()
	time.Sleep(300 * time.Millisecond)
	r, err := vm.RunString(`Object.values(seen).filter((s) => s !== "route close").length + " of " + Object.keys(seen).length`)
	if err != nil {
		t.Fatal(err)
	}
	if s := fmt.Sprint(r.Export()); !strings.HasPrefix(s, "0 of ") || s == "0 of 0" {
		t.Fatalf("%s routes ran without the code after next()", s)
	}
}

// Waiting takes nothing from TaskBudget and adds nothing to it, however the waits nest; a module's own JS does count.
func TestCPUClock(t *testing.T) {
	vm, _, h := gatedApp(t, VMConfig{TaskBudget: time.Minute}, `
		const cost = (f) => { const a = budgetLeft(); f(); return a - budgetLeft() }
		const spin = (ms) => { const t = Date.now(); while (Date.now() - t < ms); }
		routerAdd("GET", "/sleep", (e) => e.string(200, cost(() => sleep(300))))
		routerAdd("GET", "/callback", (e) => e.string(200, cost(() => goCalls(async () => { await sleep.async(300) }))))
		routerAdd("GET", "/callbacks", (e) => e.string(200, cost(() => goCalls(async () => { goCalls(async () => { await sleep.async(300) }) }))))
		routerAdd("GET", "/json", (e) => e.string(200, cost(() => JSON.stringify({ a: slowJSON }))))
		routerAdd("GET", "/spin", (e) => e.string(200, cost(() => spin(300))))
		routerAdd("GET", "/module", (e) => e.string(200, cost(() => __runModule("m", () => { spin(200); sleep(300); spin(100) }))))`)
	if err := vm.Do(func() {
		vm.setNative("budgetLeft", func(vm *VM, this JSValue, args []JSValue, ctor bool) JSValue {
			return C.avm_int(vm.ctx, (vm.a.cpu-vm.a.stopped)/int64(time.Millisecond))
		})
		vm.setGo("goCalls", func(f func() error) error { return f() })
		vm.setGo("slowJSON", &slowJSON{})
	}); err != nil {
		t.Fatal(err)
	}
	if err := bindModules(vm, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int{"/sleep": 0, "/callback": 0, "/callbacks": 0, "/json": 0, "/spin": 300, "/module": 300} {
		_, b := send(h, "GET", path, "")
		if n, err := strconv.Atoi(b); err != nil || n < want-60 || n > want+150 {
			t.Errorf("%s took %q ms from the budget, want about %d", path, b, want)
		}
	}
}

// bindModules adds require() and import to a VM that has only the app.
func bindModules(vm *VM, root string) (err error) {
	if e := vm.Do(func() { vm.setGo("__hooks", root); err = bindNode(vm, root, os.ReadFile) }); e != nil {
		return e
	}
	return err
}

type slowJSON struct{}

func (*slowJSON) MarshalJSON() ([]byte, error) {
	time.Sleep(300 * time.Millisecond)
	return []byte("1"), nil
}

// The engine reads an ES module's status from QuickJS's memory. This fails if a new libquickjs moves it.
func TestModuleStatus(t *testing.T) {
	var vm *VM
	status := func(name string) string {
		s := "none"
		if err := vm.Do(func() {
			if st, known := vm.moduleStatus(filepath.Join(vm.mods.root, "lib", name)); known {
				s = map[uint32]string{
					lib.EJS_MODULE_STATUS_UNLINKED: "unlinked", lib.EJS_MODULE_STATUS_LINKED: "linked",
					lib.EJS_MODULE_STATUS_EVALUATING: "running", lib.EJS_MODULE_STATUS_EVALUATING_ASYNC: "awaiting",
					lib.EJS_MODULE_STATUS_EVALUATED: "done",
				}[st]
			}
		}); err != nil {
			t.Fatal(err)
		}
		return s
	}
	want := func(name string, is ...string) {
		t.Helper()
		got := ""
		waitFor(t, fmt.Sprintf("%s to be %v", name, is), func() bool {
			got = status(name)
			for _, s := range is {
				if got == s {
					return true
				}
			}
			return false
		})
	}
	files := map[string]string{
		"dep.mjs":    `export const v = "dep"`,
		"bad.mjs":    `import "./dep.mjs"; import "./missing.mjs"`,
		"slow.mjs":   `import "./dep.mjs"; gate("slow"); export const v = "slow"`,
		"await.mjs":  `await gate.async("await"); export const v = "awaited"`,
		"throws.mjs": `throw new Error("no")`,
	}
	dir := t.TempDir()
	all := map[string]string{}
	for name, code := range files {
		all["pb_hooks/lib/"+name] = code
	}
	writeFiles(t, dir, all)
	v, g, h := gatedApp(t, VMConfig{}, `routerAdd("GET", "/{m}", async (e) => {
		let v; try { v = (await import("./lib/" + e.request.pathValue("m") + ".mjs")).v } catch (err) { v = "threw" }
		return e.string(200, v) })`)
	vm = v
	if err := bindModules(vm, filepath.Join(dir, "pb_hooks")); err != nil {
		t.Fatal(err)
	}

	visitURL(h, "/bad").want(t, "threw")
	want("dep.mjs", "none", "unlinked", "linked") // compiled for bad.mjs, which couldn't load: it never ran
	visitURL(h, "/throws").want(t, "threw")
	want("throws.mjs", "done")
	awaits := visitURL(h, "/await")
	want("await.mjs", "awaiting")
	slow := visitURL(h, "/slow")
	want("slow.mjs", "running")
	want("dep.mjs", "done")
	visitURL(h, "/dep").want(t, "dep") // has run, so it needn't wait for slow.mjs
	g.open("slow")
	slow.want(t, "slow")
	want("slow.mjs", "done")
	g.open("await")
	awaits.want(t, "awaited")
	want("await.mjs", "done")
}
