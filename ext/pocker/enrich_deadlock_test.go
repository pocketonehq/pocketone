package pocker

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/subscriptions"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// A create whose hook calls e.next() while a realtime client's expand fires onRecordEnrich finishes at once, on an
// instance with a single JS slot, and the instance goes on answering.
func TestEnrichDuringCreate(t *testing.T) {
	root := t.TempDir()
	writeHooks(t, root, "chat", `
		onRecordEnrich((e) => e.next(), "authors")
		onRecordCreateRequest((e) => e.next(), "messages")
		onRecordCreate((e) => { e.app.countRecords("authors"); e.next() }, "messages")
		routerAdd("GET", "/work", (e) => e.json(200, {}))
	`)
	running, err := startApp(appOptions{Standard: testStandard, PBRoot: root, Defaults: DefaultLimits()}, Instance{
		ID: "chat", Limits: Limits{MaxJSExecution: 15 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stopApp(running)
	app := running.app
	authors := core.NewBaseCollection("authors")
	authors.ViewRule = types.Pointer("")
	if err := app.Save(authors); err != nil {
		t.Fatal(err)
	}
	author := core.NewRecord(authors)
	if err := app.Save(author); err != nil {
		t.Fatal(err)
	}
	messages := core.NewBaseCollection("messages")
	messages.ListRule, messages.CreateRule = types.Pointer(""), types.Pointer("")
	messages.Fields.Add(&core.RelationField{Name: "author", CollectionId: authors.Id, MaxSelect: 1})
	if err := app.Save(messages); err != nil {
		t.Fatal(err)
	}
	c := subscriptions.NewDefaultClient()
	c.Subscribe(`messages/*?options={"query":{"expand":"author"}}`)
	app.SubscriptionsBroker().Register(c)

	const n = 10
	codes := make(chan int, 2*n)
	for i := 0; i < n; i++ {
		for _, r := range [][3]string{
			{"POST", "/api/collections/messages/records", `{"author":"` + author.Id + `"}`}, {"GET", "/work", ""},
		} {
			go func() {
				w := httptest.NewRecorder()
				req := httptest.NewRequest(r[0], r[1], strings.NewReader(r[2]))
				req.Header.Set("content-type", "application/json")
				running.handler.ServeHTTP(w, req)
				codes <- w.Code
			}()
		}
	}
	deadline := time.After(12 * time.Second) // under MaxJSExecution, which would break a deadlock
	for i := 0; i < 2*n; i++ {
		select {
		case code := <-codes:
			if code != http.StatusOK {
				t.Errorf("status %d", code)
			}
		case <-deadline:
			t.Fatalf("deadlock: %d of %d requests answered", i, 2*n)
		}
	}
}
