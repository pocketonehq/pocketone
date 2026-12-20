package apitokens

import (
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// pendingDevice saves a pending device row and returns a copy of it as a poll would have loaded it.
func pendingDevice(t *testing.T, e *env) *core.Record {
	t.Helper()
	col, err := e.app.FindCachedCollectionByNameOrId(CodesCollectionId)
	if err != nil {
		t.Fatal(err)
	}
	rec := core.NewRecord(col)
	rec.Set("kind", KindDevice)
	rec.Set("hash", oauthHashSecret("device-secret"))
	rec.Set("user_code", "ABCDEFGH")
	rec.Set("client_id", "cli")
	rec.Set("status", StatusPending)
	rec.Set("expires", time.Now().Add(time.Hour).UTC())
	if err := e.app.Save(rec); err != nil {
		t.Fatal(err)
	}
	stale, err := e.app.FindRecordById(CodesCollectionId, rec.Id)
	if err != nil {
		t.Fatal(err)
	}
	return stale
}

func deviceStatus(t *testing.T, e *env, id string) string {
	t.Helper()
	rec, err := e.app.FindRecordById(CodesCollectionId, id)
	if err != nil {
		t.Fatal(err)
	}
	return rec.GetString("status")
}

// A poll that loaded the row before the user approved doesn't put it back to pending when it records the poll.
func TestDevicePollKeepsApproval(t *testing.T) {
	e := newEnv(t, OAuthConfig{})
	polled := pendingDevice(t, e) // the poll's copy, still pending
	approver, _ := e.app.FindRecordById(CodesCollectionId, polled.Id)
	ok, err := e.srv.decideDevice(approver, func(r *core.Record) { r.Set("status", StatusApproved) })
	if err != nil || !ok {
		t.Fatalf("approve: %v %v", ok, err)
	}
	e.srv.notePoll(polled, time.Now())
	if st := deviceStatus(t, e, polled.Id); st != StatusApproved {
		t.Fatalf("status after a stale poll = %q, want approved", st)
	}
}

// An answer applies only to a row still pending: a second answer (another tab, a replayed form) changes nothing.
func TestDeviceDecideOnlyPending(t *testing.T) {
	e := newEnv(t, OAuthConfig{})
	first := pendingDevice(t, e)
	second, _ := e.app.FindRecordById(CodesCollectionId, first.Id)
	if ok, err := e.srv.decideDevice(first, func(r *core.Record) { r.Set("status", StatusDenied) }); err != nil || !ok {
		t.Fatalf("deny: %v %v", ok, err)
	}
	ok, err := e.srv.decideDevice(second, func(r *core.Record) { r.Set("status", StatusApproved) })
	if err != nil {
		t.Fatal(err)
	}
	if ok || deviceStatus(t, e, first.Id) != StatusDenied {
		t.Fatalf("a second answer applied: ok %v, status %q", ok, deviceStatus(t, e, first.Id))
	}
}
