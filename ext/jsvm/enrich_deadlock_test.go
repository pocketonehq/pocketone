package jsvm

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/subscriptions"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	"pocketone.dev/ext/extkit/js"
)

// deadlockCfg has production's pumping (Register) and a WaitTimeout past the tests' own limit (answers), so a stuck
// loop fails a test rather than freeing itself.
func deadlockCfg() VMConfig {
	return VMConfig{WaitTimeout: 10 * time.Second, Blocking: PBBlocking}
}

// messagesApp has a messages collection (author: a relation to users) and a realtime client on messages/* with
// expand=author, as in the report. It returns a message's id and the client.
func messagesApp(t *testing.T, cfg VMConfig, hooks string) (*tests.TestApp, http.Handler, string, subscriptions.Client) {
	t.Helper()
	app, _, h := pbAppNoClose(t, cfg, hooks)
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	users.ViewRule = types.Pointer("")
	users.MFA.Enabled = false
	if err := app.Save(users); err != nil {
		t.Fatal(err)
	}
	col := core.NewBaseCollection("messages")
	col.ListRule, col.ViewRule = types.Pointer(""), types.Pointer("")
	col.CreateRule, col.UpdateRule, col.DeleteRule = types.Pointer(""), types.Pointer(""), types.Pointer("")
	col.Fields.Add(&core.TextField{Name: "text"}, &core.RelationField{Name: "author", CollectionId: users.Id, MaxSelect: 1})
	if err := app.Save(col); err != nil {
		t.Fatal(err)
	}
	msg := core.NewRecord(col)
	msg.Set("author", authorID)
	if err := app.Save(msg); err != nil {
		t.Fatal(err)
	}
	c := subscriptions.NewDefaultClient()
	c.Subscribe(`messages/*?options={"query":{"expand":"author"}}`)
	app.SubscriptionsBroker().Register(c)
	return app, h, msg.Id, c
}

const authorID = "4q1xlclmfloku33" // test@example.com

func send(h http.Handler, method, url, body string) (int, string) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("content-type", "application/json")
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

type answer struct {
	name string
	code int
	body string
}

// answers waits for n requests, all of which must succeed before WaitTimeout would free a stuck loop.
func answers(t *testing.T, ch chan answer, n int) {
	t.Helper()
	deadline := time.After(8 * time.Second)
	for i := 0; i < n; i++ {
		select {
		case a := <-ch:
			if a.code >= 300 {
				t.Errorf("%s: %d %s", a.name, a.code, a.body)
			}
		case <-deadline:
			t.Fatalf("deadlock: %d of %d requests answered", i, n)
		}
	}
}

func event(t *testing.T, c subscriptions.Client, want ...string) {
	t.Helper()
	select {
	case m := <-c.Channel():
		for _, w := range want {
			if !strings.Contains(string(m.Data), w) {
				t.Errorf("realtime event lacks %s: %s", w, m.Data)
			}
		}
	case <-time.After(time.Second):
		t.Error("no realtime event")
	}
}

// The report (cruz, 2026-12-22): a JS hook's e.next() runs the save, whose realtime broadcast fires onRecordEnrich
// from a goroutine of its own and waits for it.
func TestEnrichInBroadcast(t *testing.T) {
	hooks := map[string]string{
		"request hook":          `onRecordCreateRequest((e) => e.next(), "messages"); onRecordUpdateRequest((e) => e.next(), "messages"); onRecordDeleteRequest((e) => e.next(), "messages")`,
		"async request hook":    `onRecordCreateRequest(async (e) => { await sleep.async(1); e.next() }, "messages"); onRecordUpdateRequest(async (e) => { await sleep.async(1); e.next() }, "messages"); onRecordDeleteRequest(async (e) => { await sleep.async(1); e.next() }, "messages")`,
		"model hook":            `onRecordCreate((e) => e.next(), "messages"); onRecordUpdate((e) => e.next(), "messages"); onRecordDelete((e) => e.next(), "messages")`,
		"after success hook":    `onRecordAfterCreateSuccess((e) => e.next()); onRecordAfterUpdateSuccess((e) => e.next()); onRecordAfterDeleteSuccess((e) => e.next())`,
		"middleware":            `routerUse((e) => e.next())`,
		"transaction in a hook": `const tx = (e) => $app.runInTransaction((txApp) => { const app = e.app; e.app = txApp; e.next(); e.app = app }); onRecordCreateRequest(tx, "messages"); onRecordUpdateRequest(tx, "messages"); onRecordDeleteRequest(tx, "messages")`,
	}
	enrich := map[string]string{
		"sync":  `onRecordEnrich((e) => { $app.countRecords("users"); e.next(); e.record.set("name", "enriched") }, "users");`,
		"async": `onRecordEnrich(async (e) => { await sleep.async(5); e.next(); await sleep.async(5); e.record.set("name", "enriched") }, "users");`,
	}
	for name, hook := range hooks {
		for kind, en := range enrich {
			t.Run(name+"/"+kind+" enrich", func(t *testing.T) {
				{
					cfg := deadlockCfg()
					_, h, id, c := messagesApp(t, cfg, en+hook)
					for _, r := range [][3]string{
						{"POST", "/api/collections/messages/records", `{"text":"hi","author":"` + authorID + `"}`},
						{"PATCH", "/api/collections/messages/records/" + id, `{"text":"edited"}`},
						{"DELETE", "/api/collections/messages/records/" + id, ``},
					} {
						ch := make(chan answer, 1)
						go func() { code, b := send(h, r[0], r[1], r[2]); ch <- answer{r[0], code, b} }()
						answers(t, ch, 1)
						event(t, c, `"enriched"`)
					}
				}
			})
		}
	}
}

// Other requests that need JS (a login with a hook) go through while creates run.
func TestLoginDuringCreate(t *testing.T) {
	app, h, _, _ := messagesApp(t, deadlockCfg(), `
		onRecordEnrich((e) => e.next(), "users")
		onRecordCreateRequest((e) => e.next(), "messages")
		onRecordAuthWithPasswordRequest((e) => e.next(), "users")
	`)
	// a cheap password hash: at the usual cost one login takes 8 s with the race detector on a busy machine
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	users.Fields.GetByName("password").(*core.PasswordField).Cost = 4
	if err := app.Save(users); err != nil {
		t.Fatal(err)
	}
	user, err := app.FindAuthRecordByEmail("users", "test@example.com")
	if err != nil {
		t.Fatal(err)
	}
	user.SetPassword("1234567890")
	if err := app.Save(user); err != nil {
		t.Fatal(err)
	}
	ch := make(chan answer, 4)
	for i := 0; i < 2; i++ {
		go func() {
			code, b := send(h, "POST", "/api/collections/messages/records", `{"author":"`+authorID+`"}`)
			ch <- answer{"create", code, b}
		}()
		go func() {
			code, b := send(h, "POST", "/api/collections/users/auth-with-password", `{"identity":"test@example.com","password":"1234567890"}`)
			ch <- answer{"login", code, b}
		}()
	}
	answers(t, ch, 4)
}

// A batch holds SQLite's write connection while its transaction waits for a JS hook; a JS hook's e.next() that writes
// waits for that connection. The loop has to serve the batch's hook during the other one's e.next().
func TestWriteLockHeldForHook(t *testing.T) {
	const next = `onRecordCreateRequest((e) => e.next(), "messages");`
	for name, hooks := range map[string]string{
		"sync":        next + `onRecordUpdate((e) => { e.app.countRecords("users"); e.next() }, "messages")`,
		"async":       next + `onRecordUpdate(async (e) => { await sleep.async(1); e.app.countRecords("users"); await e.next.async() }, "messages")`,
		"mixed":       next + `onRecordUpdate(async (e) => { await e.app.countRecords.async("users"); e.app.countRecords("users"); e.next() }, "messages")`,
		"form.submit": `onRecordCreateRequest((e) => { const f = new RecordUpsertForm(e.app, e.record); f.load({ text: "form" }); f.submit() }, "messages"); onRecordUpdate((e) => e.next(), "messages")`,
	} {
		{
			{
				t.Run(name, func(t *testing.T) {
					cfg := deadlockCfg()
					app, h, id, _ := messagesApp(t, cfg, hooks)
					app.Settings().Batch.Enabled = true
					app.Settings().Batch.MaxRequests = 10
					app.Settings().Batch.Timeout = 10
					const n = 10
					ch := make(chan answer, 2*n)
					for i := 0; i < n; i++ {
						go func() {
							one := `{"method":"PATCH","url":"/api/collections/messages/records/` + id + `","body":{"text":"b"}}`
							code, b := send(h, "POST", "/api/batch", `{"requests":[`+one+`,`+one+`,`+one+`]}`)
							ch <- answer{"batch", code, b}
						}()
						go func() {
							code, b := send(h, "POST", "/api/collections/messages/records", `{"author":"`+authorID+`"}`)
							ch <- answer{"create", code, b}
						}()
					}
					answers(t, ch, 2*n)
				})
			}
		}
	}
}

// An extension's Go function that saves ($kv.set) waits for the write connection like any other save.
func TestWriteLockExtensionFunc(t *testing.T) {
	for name, call := range map[string]string{"function": "extSave()", "map": "ext.save()"} {
		t.Run(name, func(t *testing.T) {
			app, vm, h := pbAppNoClose(t, deadlockCfg(), `
				routerAdd("POST", "/ext", (e) => { `+call+`; return e.json(200, {}) })
				onRecordCreate((e) => { e.app.countRecords("users"); e.next() }, "demo2")
			`)
			save := func() error {
				return app.RunInTransaction(func(tx core.App) error { return tx.Save(newDemo2(t, app)) })
			}
			if err := vm.Run(func(rt js.Runtime) error {
				return errors.Join(rt.Set("extSave", js.Blocking{Funcs: save}), rt.Set("ext", js.Blocking{Funcs: map[string]any{"save": save}}))
			}); err != nil {
				t.Fatal(err)
			}
			const n = 10
			ch := make(chan answer, 2*n)
			for i := 0; i < n; i++ {
				go func() { code, b := send(h, "POST", "/ext", ""); ch <- answer{"ext", code, b} }()
				go func() { // a transaction from Go whose save fires the JS hook
					if err := save(); err != nil {
						ch <- answer{"tx", 500, err.Error()}
						return
					}
					ch <- answer{"tx", 200, ""}
				}()
			}
			answers(t, ch, 2*n)
		})
	}
}

func newDemo2(t *testing.T, app core.App) *core.Record {
	col, err := app.FindCachedCollectionByNameOrId("demo2")
	if err != nil {
		t.Error(err)
	}
	r := core.NewRecord(col)
	r.Set("title", "ext"+security.RandomString(8))
	return r
}

// One app's JS calls Go that needs another app's JS, which calls back into the first (Pocker runs many VMs in one
// process): the first loop still knows the callback is its own call's.
func TestCallbackThroughAnotherVM(t *testing.T) {
	cfg := deadlockCfg()
	a, b := newVM(t, cfg), newVM(t, cfg)
	run := func(vm *VM, code string) func() (int64, error) {
		return func() (int64, error) {
			ch := make(chan error, 1)
			var res Result
			go func() { // as a broadcast does: another goroutine, waited for
				var err error
				res, err = vm.RunString(code)
				ch <- err
			}()
			if err := <-ch; err != nil {
				return 0, err
			}
			return res.Export().(int64), nil
		}
	}
	for vm, f := range map[*VM]func() (int64, error){a: run(b, "other() + 1"), b: run(a, "40 + 1")} {
		if err := vm.Run(func(rt js.Runtime) error { return rt.Set("other", js.Blocking{Funcs: f}) }); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now()
	res, err := a.RunString("other()")
	if err != nil || res.Export() != int64(42) {
		t.Fatalf("got %v, %v after %s", res.Export(), err, time.Since(start))
	}
}

// A realtime connection stays open inside a JS middleware's e.next(). Other requests' JS runs meanwhile, on wall time
// of its own, also once the connection is older than TaskWall.
func TestRequestsDuringLongNext(t *testing.T) {
	cfg := deadlockCfg()
	cfg.TaskWall = time.Second
	_, _, h := pbAppNoClose(t, cfg, `
		routerUse((e) => e.next())
		routerAdd("GET", "/hi", (e) => { let n = 0; for (let i = 0; i < 30000; i++) n += i; return e.json(200, {}) })
	`)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/realtime", nil).WithContext(ctx))
	time.Sleep(2 * cfg.TaskWall)
	ch := make(chan answer, 1)
	go func() { code, b := send(h, "GET", "/hi", ""); ch <- answer{"hi", code, b} }()
	answers(t, ch, 1)
}

// A batch runs its requests on a goroutine of its own, inside a transaction, under a JS middleware's e.next().
func TestBatchUnderMiddleware(t *testing.T) {
	app, h, id, c := messagesApp(t, deadlockCfg(), `
		routerUse((e) => e.next())
		onRecordCreate((e) => { e.app.countRecords("users"); e.next() }, "messages")
		onRecordDelete((e) => e.next(), "messages")
		onRecordEnrich((e) => e.next(), "users")
	`)
	app.Settings().Batch.Enabled = true
	app.Settings().Batch.MaxRequests = 10
	app.Settings().Batch.Timeout = 10
	ch := make(chan answer, 1)
	go func() {
		code, b := send(h, "POST", "/api/batch", `{"requests":[
			{"method":"POST","url":"/api/collections/messages/records","body":{"author":"`+authorID+`"}},
			{"method":"DELETE","url":"/api/collections/messages/records/`+id+`"}]}`)
		ch <- answer{"batch", code, b}
	}()
	answers(t, ch, 1)
	event(t, c, `"create"`)
	event(t, c, `"delete"`)
}

// A hook fired under a call that already holds a MaxConcurrent slot needs no slot of its own.
func TestNestedHookNeedsNoSlot(t *testing.T) {
	cfg := deadlockCfg()
	_, h, _, _ := messagesApp(t, cfg, `
		onRecordEnrich((e) => e.next(), "users")
		onRecordCreate((e) => e.next(), "messages")
		onRecordCreateRequest((e) => e.next(), "messages")
	`)
	ch := make(chan answer, 1)
	go func() {
		code, b := send(h, "POST", "/api/collections/messages/records", `{"author":"`+authorID+`"}`)
		ch <- answer{"create", code, b}
	}()
	answers(t, ch, 1)
}
