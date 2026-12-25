package jsvm

import (
	"runtime"
	"testing"

	"pocketone.dev/ext/extkit/js"
)

// A VM closed while Go still holds JS values is freed all the same: closing doesn't wait for Go to collect them.
func TestCloseFreesHeldValues(t *testing.T) {
	if rssBytes() == 0 {
		t.Skip("can't read the process's memory here")
	}
	run := func(n int) {
		for range n {
			var held []js.Value
			vm, err := New(VMConfig{}, func(vm *VM) error {
				held = append(held, jsRuntime{vm}.NewObject())
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			vm.Close()
			runtime.KeepAlive(held)
		}
	}
	run(20) // the allocator's own pages
	before := rssBytes()
	run(300)
	if grew := (rssBytes() - before) >> 20; grew > 25 { // each VM is over 150 KB
		t.Errorf("300 closed VMs left %d MB behind", grew)
	}
}
