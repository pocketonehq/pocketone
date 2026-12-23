package jsvm

import (
	"runtime"
	"sync"
	"testing"
)

// The fast way to a goroutine's id must be in use where it's meant to be (after a Go upgrade too), and agree with the
// documented way on every goroutine, also after its stack has grown and moved.
func TestGoroutineID(t *testing.T) {
	if fast := runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64"; fast != (goidOffset != 0) {
		t.Errorf("goidOffset is %d on %s with %s: has the runtime's g changed?", goidOffset, runtime.GOARCH, runtime.Version())
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	seen := map[uint64]bool{}
	hold := make(chan struct{})
	for range 500 {
		wg.Add(1)
		go func() {
			id, want := curGoroutineID(), stackGoroutineID()
			growStack(200)
			runtime.Gosched()
			after := curGoroutineID()
			mu.Lock()
			if id == 0 || id != want || after != id || seen[id] {
				t.Errorf("id %d, then %d; want %d (seen before: %v)", id, after, want, seen[id])
			}
			seen[id] = true
			mu.Unlock()
			wg.Done()
			<-hold // alive, so no id is used twice
		}()
	}
	wg.Wait()
	close(hold)
}

// Without a known offset the engine works the slow way.
func TestGoroutineIDFallback(t *testing.T) {
	if id := goroutineIDAt(0); id == 0 || id != stackGoroutineID() {
		t.Fatal(id)
	}
}

//go:noinline
func growStack(n int) byte {
	var pad [1024]byte
	pad[n%len(pad)] = byte(n)
	if n == 0 {
		return pad[0]
	}
	return growStack(n-1) + pad[n%len(pad)]
}

func BenchmarkGoroutineID(b *testing.B) {
	b.Run("fast", func(b *testing.B) {
		for b.Loop() {
			curGoroutineID()
		}
	})
	b.Run("stack", func(b *testing.B) {
		for b.Loop() {
			stackGoroutineID()
		}
	})
}
