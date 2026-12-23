package litestream

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/benbjohnson/litestream"
)

// maxSnapshots is how many apps of a process write a snapshot at the same time. Snapshots are due for every app at
// the same moment (midnight UTC by default) and each reads its whole database; the other apps wait their turn.
const maxSnapshots = 4

// appStore is the Litestream store of one app's database, with its snapshots and compactions.
//
// Apps don't share a store, and the store doesn't run its own snapshots and compactions (CompactionMonitorEnabled):
// Litestream closes a database without waiting for them (Store.UnregisterDB, as of v0.5.21), and has no limit on how
// many stores write a snapshot at once. Here close stops them first.
type appStore struct {
	*litestream.Store
	db        *litestream.DB
	snapshots chan struct{} // a slot per running snapshot, shared by the process's apps
	cancel    context.CancelFunc
	wg        sync.WaitGroup
}

// openStore starts replicating db.
func (p *Extension) openStore(db *litestream.DB, retention time.Duration) (*appStore, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, errors.New("litestream: closed")
	}
	levels := litestream.CompactionLevels{
		{Level: 0},
		{Level: 1, Interval: 10 * time.Second},
		{Level: 2, Interval: 5 * time.Minute},
	}
	s := &appStore{Store: litestream.NewStore(nil, levels), db: db, snapshots: p.snapshots}
	s.SnapshotInterval = p.cfg.SnapshotInterval
	s.SnapshotRetention = retention
	s.CompactionMonitorEnabled = false
	s.Logger = quietLogger(p.log)
	if err := s.Open(context.Background()); err != nil {
		return nil, err
	}
	if err := s.RegisterDB(db); err != nil {
		return nil, errors.Join(err, s.Store.Close(context.Background()))
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	for _, lvl := range append(levels[1:], s.SnapshotLevel()) {
		s.wg.Go(func() { s.maintain(ctx, lvl) })
	}
	p.stores[s] = true
	return s, nil
}

// closeStore stops an app's store, after a final sync.
func (p *Extension) closeStore(ctx context.Context, s *appStore) error {
	p.mu.Lock()
	open := p.stores[s]
	delete(p.stores, s)
	p.mu.Unlock()
	if !open {
		return nil // Close got to it first
	}
	return s.close(ctx)
}

// close stops the snapshots and compactions, then closes the database: they read it.
func (s *appStore) close(ctx context.Context) error {
	s.cancel()
	s.wg.Wait()
	return s.Store.Close(ctx)
}

// maintain runs one level's compactions, or the snapshots, whenever they're due.
func (s *appStore) maintain(ctx context.Context, lvl *litestream.CompactionLevel) {
	for {
		next := lvl.NextCompactionAt(time.Now()) // before compacting: a wait for a slot must not delay the next one
		err := s.compact(ctx, lvl)
		if ctx.Err() != nil {
			return
		}
		switch {
		case errors.Is(err, litestream.ErrDBNotReady): // it was just opened
			next = time.Now().Add(time.Second)
		case err != nil && !errors.Is(err, litestream.ErrNoCompaction) && !errors.Is(err, litestream.ErrCompactionTooEarly):
			s.db.Logger.Error("compaction failed", "level", lvl.Level, "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
		}
	}
}

func (s *appStore) compact(ctx context.Context, lvl *litestream.CompactionLevel) error {
	if lvl.Level != litestream.SnapshotLevel {
		_, err := s.CompactDB(ctx, s.db, lvl)
		return err
	}
	select {
	case s.snapshots <- struct{}{}:
		defer func() { <-s.snapshots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	_, err := s.CompactDB(ctx, s.db, lvl)
	if errors.Is(err, litestream.ErrDBNotReady) {
		return err
	}
	if err := s.EnforceSnapshotRetention(ctx, s.db); err != nil && ctx.Err() == nil {
		s.db.Logger.Error("retention enforcement failed", "error", err)
	}
	return err
}
