package jsvm

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// After stop, nothing pending or newly given runs: a hooks restart after terminate reopened the app being shut down.
func TestDebouncerStopIsFinal(t *testing.T) {
	var d debouncer
	var ran atomic.Int32
	d.after(5*time.Millisecond, func() { ran.Add(1) })
	d.stop()
	d.after(time.Millisecond, func() { ran.Add(1) })
	time.Sleep(30 * time.Millisecond)
	if n := ran.Load(); n != 0 {
		t.Fatalf("%d call(s) ran after stop", n)
	}
}

// Only the last of a burst runs.
func TestDebouncerRunsLast(t *testing.T) {
	var d debouncer
	var got atomic.Int32
	for i := 1; i <= 5; i++ {
		d.after(10*time.Millisecond, func() { got.Store(int32(i)) })
	}
	time.Sleep(50 * time.Millisecond)
	if got.Load() != 5 {
		t.Fatalf("ran %d, want the last (5)", got.Load())
	}
}

// The watcher goroutine and OnTerminate use it at once without racing (go test -race).
func TestDebouncerConcurrent(t *testing.T) {
	for i := 0; i < 100; i++ {
		var d debouncer
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				d.after(time.Microsecond*time.Duration(j%3), func() {})
			}
		}()
		go func() {
			defer wg.Done()
			d.stop()
		}()
		wg.Wait()
	}
}
