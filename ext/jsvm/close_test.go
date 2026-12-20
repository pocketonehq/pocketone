package jsvm

import (
	"sync"
	"testing"
)

// Close is safe to call from several goroutines at once: each returns once the loop has stopped, none panics.
func TestConcurrentClose(t *testing.T) {
	for i := 0; i < 200; i++ {
		vm := testVM(t)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for j := 0; j < 8; j++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				vm.Close()
			}()
		}
		close(start)
		wg.Wait()
	}
}
