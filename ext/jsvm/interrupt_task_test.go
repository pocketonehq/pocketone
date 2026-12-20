package jsvm

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// A Do whose wait times out stops its own task, never another one: the engine has one interrupt flag, and the
// timeout used to set it whatever was running, failing a healthy task that happened to be running then.
func TestDoTimeoutInterruptsOnlyItsTask(t *testing.T) {
	vm := newVM(t, VMConfig{WaitTimeout: 100 * time.Millisecond, TaskBudget: 5 * time.Second, TaskWall: 5 * time.Second})
	healthy := make(chan error, 1)
	// a long task nobody times out (a post): it runs 400 ms of JS
	vm.post(func() {
		healthy <- vm.Eval(`const end = Date.now() + 400; while (Date.now() < end) {}`, "busy.js")
	})
	time.Sleep(30 * time.Millisecond) // the busy task is running
	var ran atomic.Bool
	if err := vm.Do(func() { ran.Store(true) }); !errors.Is(err, ErrTimeout) {
		t.Fatalf("queued Do = %v, want ErrTimeout", err)
	}
	select {
	case err := <-healthy:
		if err != nil {
			t.Fatalf("the running task was stopped by another task's timeout: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the busy task never finished")
	}
	time.Sleep(50 * time.Millisecond)
	if ran.Load() {
		t.Fatal("the timed-out task ran after its caller gave up")
	}
	// the VM still works
	if err := vm.Eval(`1 + 1`, "after.js"); err != nil {
		t.Fatal(err)
	}
}

// A task that times out while it runs is still stopped.
func TestDoTimeoutStopsItsRunningTask(t *testing.T) {
	vm := newVM(t, VMConfig{WaitTimeout: 100 * time.Millisecond, TaskBudget: 5 * time.Second, TaskWall: 5 * time.Second})
	start := time.Now()
	err := vm.Eval(`const end = Date.now() + 2000; while (Date.now() < end) {}`, "busy.js")
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("Eval = %v, want ErrTimeout", err)
	}
	// the loop is free again soon after (the task was interrupted, not left running 2 s)
	if err := vm.Eval(`1`, "after.js"); err != nil || time.Since(start) > time.Second {
		t.Fatalf("after: %v, %s", err, time.Since(start))
	}
}
