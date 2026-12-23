package litestream

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/contracts/instance/source/v1/sourcetest"
	"pocketone.dev/ext/pocker"
)

// Litestream writes to data.db on its own connection. A PocketBase transaction that reads and then writes must not
// fail (SQLITE_BUSY_SNAPSHOT, "database is locked (517)") or stall in PocketBase's lock retry when Litestream commits
// between its read and its write. DBConnect opens transactions with BEGIN IMMEDIATE, so they take the write lock first.
func TestReadThenWriteTransactionsWithReplication(t *testing.T) {
	var logs syncBuffer // Litestream's warnings and errors (quietLogger drops the rest)
	p := New(Config{Logger: slog.New(slog.NewTextHandler(&logs, nil))})
	defer p.Close(context.Background())

	app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir(), DBConnect: DBConnect})
	if err := p.SetupApp(app, AppConfig{}); err != nil {
		t.Fatal(err)
	}
	if err := app.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	if err := app.RunAllMigrations(); err != nil {
		t.Fatal(err)
	}
	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	// OnServe attaches the database to Litestream, which then syncs (and writes _litestream_seq) about every second
	if err := app.OnServe().Trigger(&core.ServeEvent{App: app, Router: router}, func(e *core.ServeEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = app.OnTerminate().Trigger(&core.TerminateEvent{App: app}, func(e *core.TerminateEvent) error {
			return e.App.ResetBootstrapState()
		})
	}()
	readThenWriteLoad(t, p, app, &logs)
}

// Pocker opens each instance's databases through its SQL guard (ext/sandbox), which must ask for BEGIN IMMEDIATE too.
func TestReadThenWriteTransactionsWithReplicationPocker(t *testing.T) {
	var logs syncBuffer
	p := New(Config{Logger: slog.New(slog.NewTextHandler(&logs, nil))})
	defer p.Close(context.Background())

	var app core.App
	m := pocker.NewManager(sourcetest.ScopeOf(pocker.Instance{ID: "a", Hosts: []string{"a.test"}}), pocker.ManagerOptions{
		Standard: testStandard,
		PBRoot:   t.TempDir(),
		Logger:   quiet,
		Init:     pocker.InitExtensions(p),
		Setup:    func(inst pocker.Instance, a core.App) error { app = a; return nil },
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go m.Run(ctx)
	defer m.Shutdown()
	for !m.Ready() {
		time.Sleep(10 * time.Millisecond)
	}
	if err := m.StartInstance(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	readThenWriteLoad(t, p, app, &logs)
}

// readThenWriteLoad runs read-then-write transactions on app from 4 goroutines for 3 s while Litestream replicates
// it, and fails on any failed transaction, any that took over 1 s, or any Litestream warning.
func readThenWriteLoad(t *testing.T, p *Extension, app core.App, logs *syncBuffer) {
	t.Helper()
	if p.appFor(app) == nil || p.appFor(app).db == nil {
		t.Fatal("app is not replicating")
	}
	notesCollection(t, app)
	col, err := app.FindCollectionByNameOrId("notes")
	if err != nil {
		t.Fatal(err)
	}

	const (
		workers = 4
		load    = 3 * time.Second
		slow    = time.Second // a lock-retry stall lasts ~7.4 s; a healthy transaction takes milliseconds
	)
	var (
		ok     atomic.Int64
		mu     sync.Mutex
		failed []string
		wg     sync.WaitGroup
	)
	stop := time.Now().Add(load)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; time.Now().Before(stop); i++ {
				start := time.Now()
				err := app.RunInTransaction(func(tx core.App) error {
					n, err := tx.CountRecords(col) // read: the transaction now holds a snapshot
					if err != nil {
						return err
					}
					rec := core.NewRecord(col)
					rec.Set("title", fmt.Sprintf("w%d-%d-%d", w, i, n))
					return tx.Save(rec) // write: fails with 517 if Litestream committed since the read
				})
				if took := time.Since(start); err != nil || took > slow {
					mu.Lock()
					failed = append(failed, fmt.Sprintf("worker %d: %v after %s", w, err, took.Round(time.Millisecond)))
					mu.Unlock()
					return
				}
				ok.Add(1)
			}
		}(w)
	}
	wg.Wait()
	if len(failed) > 0 {
		t.Fatalf("%d ok, %d failed or stalled:\n%v", ok.Load(), len(failed), failed)
	}
	if ok.Load() == 0 {
		t.Fatal("no transaction ran")
	}
	// Litestream's own writes still go through: a sync now succeeds, and it logged no failed sync or checkpoint
	if err := p.storeSync(app); err != nil {
		t.Fatalf("litestream sync after the load: %v", err)
	}
	if out := logs.String(); out != "" {
		t.Fatalf("litestream logged:\n%s", out)
	}
	t.Logf("%d read-then-write transactions, none failed", ok.Load())
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
