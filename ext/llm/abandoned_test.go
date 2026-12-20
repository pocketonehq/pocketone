package llm_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	textv1 "pocketone.dev/ext/contracts/llm/text/v1"

	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/llm"
)

func exported(rows []*core.Record) []map[string]any {
	out := make([]map[string]any, len(rows))
	for i, r := range rows {
		out[i] = r.PublicExport()
	}
	return out
}

// A stream its reader stops, and one whose caller goes away, still reached the provider: each gets a ledger row with
// tokens estimated from what was sent and streamed (the provider never reported usage), so limits count it.
func TestAbandonedStreamsAreRecorded(t *testing.T) {
	app, _ := setup(t)
	tx := textv1.Contract.Must(app)
	run := func(ctx context.Context, stopAfterFirst bool, cancel func()) error {
		s, err := tx.Stream(ctx, extkit.Internal, textv1.CompleteInput{Model: "fake/chat-1", Prompt: "slow"})
		if err != nil {
			return err
		}
		return s.Run(ctx, func(e any) error {
			if ch := e.(textv1.Chunk); ch.Text != "" {
				if stopAfterFirst {
					return errors.New("reader stopped")
				}
				cancel()
			}
			return nil
		})
	}

	// the reader stops after the first piece
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = run(ctx, true, nil)
	rows := ledger(t, app)
	if len(rows) != 1 || rows[0].GetInt("output") == 0 || rows[0].GetInt("input") == 0 {
		t.Fatalf("stopped stream: %d rows, %v", len(rows), exported(rows))
	}

	// the caller goes away after the first piece
	ctx2, cancel2 := context.WithCancel(context.Background())
	_ = run(ctx2, false, cancel2)
	deadline := time.Now().Add(5 * time.Second)
	for rows = ledger(t, app); len(rows) < 2 && time.Now().Before(deadline); rows = ledger(t, app) {
		time.Sleep(20 * time.Millisecond)
	}
	if len(rows) != 2 || rows[1].GetInt("output") == 0 || rows[1].GetInt("input") == 0 {
		t.Fatalf("disconnected stream: %d rows, %v", len(rows), exported(rows))
	}
}

// A provider that refuses the call outright (here a bad key) billed nothing: no ledger row.
func TestRefusedByProviderNotRecorded(t *testing.T) {
	app, _ := setup(t)
	tx := textv1.Contract.Must(app)
	st, err := llm.LoadSettings(app)
	if err != nil {
		t.Fatal(err)
	}
	st.Providers[0].Key = "bad"
	if err := llm.SaveSettings(app, st); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Complete(context.Background(), extkit.Internal, textv1.CompleteInput{Model: "fake/chat-1", Prompt: "hi"}); err == nil {
		t.Fatal("want the provider's error")
	}
	if rows := ledger(t, app); len(rows) != 0 {
		t.Fatalf("rows: %v", exported(rows))
	}
}
